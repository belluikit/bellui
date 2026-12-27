package painter

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/theme"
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

// freshWeightedFaces gives the test an empty store of weighted faces.
func freshWeightedFaces(t *testing.T) {
	t.Helper()
	weightedMu.Lock()
	old := weightedFaces
	weightedFaces = map[weightedKey]*font.Face{}
	weightedMu.Unlock()
	t.Cleanup(func() {
		weightedMu.Lock()
		weightedFaces = old
		weightedMu.Unlock()
	})
}

// useSystemFonts makes the given font the only system font for the test.
func useSystemFonts(t *testing.T, fonts ...[]byte) {
	t.Helper()
	freshWeightedFaces(t)
	fontScanLock.Lock()
	oldMap, oldLoaded := fm, loaded
	m := fontscan.NewFontMap(noopLogger{})
	for i, b := range fonts {
		require.NoError(t, m.AddFont(bytes.NewReader(b), "test"+string(rune('0'+i)), ""))
	}
	fm, loaded = m, true
	fontScanLock.Unlock()
	t.Cleanup(func() {
		fontScanLock.Lock()
		fm, loaded = oldMap, oldLoaded
		fontScanLock.Unlock()
	})
}

// A variable font's weight is set on a face of its own, made once per
// weight, and the face fontscan shares is left as it was (#1741).
func TestWeighted_SetsAVariableFontsWeight(t *testing.T) {
	freshWeightedFaces(t)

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
	freshWeightedFaces(t)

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

//go:embed testdata/NotoDevanagariRegulartest.ttf
var testDevanagariRegular []byte

//go:embed testdata/NotoDevanagariBoldtest.ttf
var testDevanagariBold []byte

//go:embed testdata/NotoDevanagariLighttest.ttf
var testDevanagariLight []byte

//go:embed testdata/NotoDevanagariSemiCondSemiBoldtest.ttf
var testDevanagariSemiCondensedSemiBold []byte

// testDevanagariItalic is testDevanagariRegular marked italic (its glyphs
// are upright): Noto Sans Devanagari has no italic.
//
//go:embed testdata/NotoDevanagariItalictest.ttf
var testDevanagariItalic []byte

// testOtherDevanagariBold is testDevanagariBold renamed to the family
// "Other Devanagari".
//
//go:embed testdata/OtherDevanagariBoldtest.ttf
var testOtherDevanagariBold []byte

// registerFallbacks registers fonts as the test's only fallbacks, in order.
func registerFallbacks(t *testing.T, fonts ...[]byte) []*font.Face {
	t.Helper()
	resetFallbacks()
	t.Cleanup(resetFallbacks)
	freshWeightedFaces(t)
	for i, b := range fonts {
		registerFallback(&bellui.StaticResource{StaticName: fmt.Sprintf("fallback%d.ttf", i), StaticContent: b})
	}
	fallbackMu.RLock()
	defer fallbackMu.RUnlock()
	require.Len(t, fallbackFaces, len(fonts), "every test font registers")
	faces := make([]*font.Face, len(fonts))
	for i, f := range fallbackFaces {
		faces[i] = f.face
	}
	return faces
}

func weight(w font.Weight) font.Aspect { return font.Aspect{Style: font.StyleNormal, Weight: w} }

// Of a registered family, the face whose weight best matches the text's draws
// it, by the CSS rule; before #1741 the first registered face drew every
// weight.
func TestResolveFallback_PicksTheClosestWeight(t *testing.T) {
	// Bold first, so registration order alone would answer wrong for regular.
	faces := registerFallbacks(t, testDevanagariBold, testDevanagariRegular, testDevanagariLight)
	bold, regular, light := faces[0], faces[1], faces[2]

	for _, c := range []struct {
		ask  font.Weight
		want *font.Face
		why  string
	}{
		{0, regular, "no weight is regular"},
		{font.WeightNormal, regular, "exact"},
		{font.WeightBold, bold, "exact"},
		{font.WeightLight, light, "exact"},
		{font.WeightSemibold, bold, "above 500: heavier first"},
		{font.WeightBlack, bold, "above 500: nothing heavier, so lighter"},
		{font.WeightMedium, regular, "400 to 500: nothing heavier up to 500, so lighter"},
		{350, light, "below 400: lighter first"},
		{font.WeightExtraLight, light, "below 400: nothing lighter, so heavier"},
	} {
		assert.Same(t, c.want, resolveFallback('ह', weight(c.ask)), "weight %v: %s", c.ask, c.why)
	}
}

// Width comes before weight, as in CSS: SemiBold text gets the normal-width
// Bold, not the condensed SemiBold that matches its weight exactly.
func TestResolveFallback_NormalWidthBeforeWeight(t *testing.T) {
	faces := registerFallbacks(t, testDevanagariSemiCondensedSemiBold, testDevanagariRegular, testDevanagariBold)
	assert.Same(t, faces[2], resolveFallback('ह', weight(font.WeightSemibold)))
}

// The style asked for comes before weight: italic text gets the italic face
// and upright text the upright one, whichever was registered first.
func TestResolveFallback_MatchesTheStyle(t *testing.T) {
	faces := registerFallbacks(t, testDevanagariItalic, testDevanagariRegular)
	italic, regular := faces[0], faces[1]
	assert.Same(t, regular, resolveFallback('ह', weight(font.WeightNormal)))
	assert.Same(t, italic, resolveFallback('ह', font.Aspect{Style: font.StyleItalic, Weight: font.WeightNormal}))
}

// Registration order decides the family: a later family does not win only
// because it has the weight asked for.
func TestResolveFallback_FirstFamilyWins(t *testing.T) {
	faces := registerFallbacks(t, testDevanagariRegular, testOtherDevanagariBold)
	assert.Same(t, faces[0], resolveFallback('ह', weight(font.WeightBold)))
}

// A registered variable font is drawn at the weight asked for.
func TestResolveFallback_WeighsAVariableFont(t *testing.T) {
	faces := registerFallbacks(t, testDevanagariVF)
	assert.Same(t, faces[0], resolveFallback('ह', weight(font.WeightNormal)))
	bold := resolveFallback('ह', weight(font.WeightBold))
	require.NotNil(t, bold)
	assert.NotEmpty(t, bold.Coords(), "bold sets the weight axis")
}

// Bold text in a script only registered fallbacks cover draws with the bold
// face: the chain's weight reaches the registry.
func TestDrawString_RegisteredFallbackDrawsTheTextsWeight(t *testing.T) {
	registerFallbacks(t, testDevanagariRegular, testDevanagariBold)

	latin := loadMeasureFont(theme.DefaultTextFont())
	require.NotNil(t, latin)
	if _, ok := latin.NominalGlyph('ह'); ok {
		t.Skip("default font covers Devanagari")
	}

	ink := func(w font.Weight) int {
		faces := &dynamicFontMap{family: fontscan.SansSerif, faces: []*font.Face{latin}, localeAspect: weight(w)}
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
	assert.Greater(t, float64(bold), 1.25*float64(regular), "bold should draw clearly heavier")
}

// The store of weighted faces stays bounded however many weights are asked
// for, as an animated weight asks for one a frame, and ClearFontCache empties
// it (#1831).
func TestWeighted_StoreIsBounded(t *testing.T) {
	freshWeightedFaces(t)
	vf := testDevanagariVFFace(t)
	for i := 0; i < 4*maxWeightedFaces; i++ {
		f := weighted(vf, font.Weight(100+float32(i)*800/(4*maxWeightedFaces)))
		require.NotNil(t, f)
	}
	weightedMu.Lock()
	n := len(weightedFaces)
	weightedMu.Unlock()
	assert.LessOrEqual(t, n, maxWeightedFaces, "the store holds %d faces", n)
	assert.Positive(t, n)

	ClearFontCache()
	weightedMu.Lock()
	n = len(weightedFaces)
	weightedMu.Unlock()
	assert.Zero(t, n, "ClearFontCache leaves %d weighted faces", n)
}
