package painter

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/theme"
	"github.com/belluikit/typesetting/font"
	"github.com/belluikit/typesetting/fontscan"
	"github.com/belluikit/typesetting/language"
)

// testDevanagariVF is Noto Sans Devanagari as a variable font with only its
// weight axis (100 to 900, default 400), cut down to the letters of "हिन्दी".
//
//go:embed testdata/NotoDevanagariVFtest.ttf
var testDevanagariVF []byte

func testDevanagariVFFace(t *testing.T) *font.Face {
	t.Helper()
	f := loadMeasureFont(&bellui.StaticResource{StaticName: "NotoDevanagariVFtest.ttf", StaticContent: testDevanagariVF})
	require.NotNil(t, f, "variable test font should parse")
	return f
}

// useSystemFonts makes the given font the only system font for the test.
func useSystemFonts(t *testing.T, fonts ...[]byte) {
	t.Helper()
	fontScanLock.Lock()
	oldMap, oldLoaded, oldWeighted := fm, loaded, weightedFaces
	m := fontscan.NewFontMap(noopLogger{})
	for i, b := range fonts {
		require.NoError(t, m.AddFont(bytes.NewReader(b), "test"+string(rune('0'+i)), ""))
	}
	fm, loaded, weightedFaces = m, true, map[weightedKey]*font.Face{}
	fontScanLock.Unlock()
	t.Cleanup(func() {
		fontScanLock.Lock()
		fm, loaded, weightedFaces = oldMap, oldLoaded, oldWeighted
		fontScanLock.Unlock()
	})
}

// A variable font's weight is set on a face of its own, made once per
// weight, and the face fontscan shares is left as it was (#1741).
func TestWeighted_SetsAVariableFontsWeight(t *testing.T) {
	fontScanLock.Lock()
	defer fontScanLock.Unlock()
	old := weightedFaces
	weightedFaces = map[weightedKey]*font.Face{}
	defer func() { weightedFaces = old }()

	vf := testDevanagariVFFace(t)

	bold := weighted(vf, font.WeightBold)
	require.NotSame(t, vf, bold, "bold is a face of its own")
	assert.NotEmpty(t, bold.Coords(), "bold sets the weight axis")
	assert.Empty(t, vf.Coords(), "the shared face is unchanged")
	assert.Same(t, bold, weighted(vf, font.WeightBold), "each weight is made once")

	assert.Same(t, vf, weighted(vf, 0), "no weight asked for")
	assert.Same(t, vf, weighted(vf, font.WeightNormal), "the font's default weight")

	static := loadMeasureFont(theme.DefaultTextFont())
	require.NotNil(t, static)
	assert.Same(t, static, weighted(static, font.WeightBold), "a font with no weight axis")
	assert.Nil(t, weighted(nil, font.WeightBold))
}

// Bold text in a script only a system font covers draws bold. The weight
// reaches the system lookup, and the variable font it finds is drawn at that
// weight: before #1741, both lines drew with the same ink.
func TestDrawString_SystemFallbackDrawsTheTextsWeight(t *testing.T) {
	useSystemFonts(t, testDevanagariVF)

	latin := loadMeasureFont(theme.DefaultTextFont())
	require.NotNil(t, latin)
	if _, ok := latin.NominalGlyph('ह'); ok {
		t.Skip("default font covers Devanagari")
	}

	ink := func(w font.Weight) int {
		faces := &dynamicFontMap{
			family:       fontscan.SansSerif,
			faces:        []*font.Face{latin},
			localeAspect: font.Aspect{Style: font.StyleNormal, Weight: w},
		}
		dst := image.NewNRGBA(image.Rect(0, 0, 300, 80))
		DrawString(dst, "हिन्दी", color.Black, faces, 40, 1, bellui.TextStyle{})
		sum := 0
		for i := 3; i < len(dst.Pix); i += 4 {
			sum += int(dst.Pix[i])
		}
		return sum
	}

	regular, bold := ink(font.WeightNormal), ink(font.WeightBold)
	t.Logf("ink: regular %d, bold %d", regular, bold)
	require.NotZero(t, regular, "the test font drew nothing")
	assert.Greater(t, float64(bold), 1.25*float64(regular),
		"bold drew %d ink, regular %d: bold should draw clearly heavier", bold, regular)
}

// The host locale's face is drawn at the text's weight too: on a phone set
// to Hindi, it is the first system face bold Hindi meets.
func TestResolveLangFace_DrawsTheTextsWeight(t *testing.T) {
	fontScanLock.Lock()
	defer fontScanLock.Unlock()
	old := weightedFaces
	weightedFaces = map[weightedKey]*font.Face{}
	defer func() { weightedFaces = old }()

	m := langRecorder{face: testDevanagariVFFace(t)}
	hindi, _ := language.NewLangID("hi")

	regular := resolveLangFace(m, hindi, fontscan.SansSerif, font.Aspect{Style: font.StyleNormal, Weight: font.WeightNormal})
	assert.Same(t, m.face, regular)

	bold := resolveLangFace(m, hindi, fontscan.SansSerif, font.Aspect{Style: font.StyleNormal, Weight: font.WeightBold})
	require.NotNil(t, bold)
	assert.NotEmpty(t, bold.Coords(), "bold sets the weight axis")
}

// langRecorder answers every language with face.
type langRecorder struct{ face *font.Face }

func (langRecorder) SetQuery(fontscan.Query) {}

func (m langRecorder) ResolveFaceForLang(language.LangID) *font.Face { return m.face }
