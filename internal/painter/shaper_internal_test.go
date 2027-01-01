package painter

import (
	"runtime"
	"testing"
	"time"
	"weak"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/typesetting/di"
	"github.com/belluikit/typesetting/font"
	"github.com/belluikit/typesetting/language"
	"github.com/belluikit/typesetting/shaping"
)

func shaperInput(face *font.Face, s string, size float32) shaping.Input {
	runes := []rune(s)
	return shaping.Input{
		Text: runes, RunEnd: len(runes), Face: face, Size: float32ToFixed266(size),
		Language: language.NewLanguage("en"),
	}
}

// What a Shaper keeps from one text must not show in the next: a Shaper that
// has shaped everything before gives each text what a new HarfbuzzShaper does.
func TestShaperReuseShapesAsAFreshShaper(t *testing.T) {
	ClearFontCache()
	t.Cleanup(ClearFontCache)

	texts := []string{
		"1234", "office AVATAR fi", "", " ", "e\u0301a\u0308", "שלום 12", "السلام عليكم", "漢字かな",
		"mixed שלום text", "\U0001F3B5\U0001F44D\U0001F3FD", "→ ✓", "ก็ได้",
	}
	styles := []bellui.TextStyle{{}, {Bold: true}, {Italic: true}, {Monospace: true}}

	s := AcquireShaper()
	defer s.Release()
	compared := 0
	for range 2 { // the second round meets every plan already made
		for _, style := range styles {
			faces := CachedFontFace(style, nil, nil).Fonts
			for _, size := range []float32{14, 9.5, 32} {
				for _, dir := range []di.Direction{di.DirectionLTR, di.DirectionRTL} {
					for _, text := range texts {
						in := shaperInput(faces.ResolveFace(' '), text, size)
						in.Direction = dir
						for _, run := range (&shaping.Segmenter{}).Split(in, faces) {
							want := (&shaping.HarfbuzzShaper{}).Shape(run)
							require.Equal(t, want, s.Shape(run), "%q, style %+v, size %v, direction %v", text, style, size, dir)
							compared++
						}
					}
				}
			}
		}
	}
	assert.Greater(t, compared, 500, "too few runs were compared")
}

// Two weights of a variable font are two faces of one Font, which is what a
// HarfbuzzShaper looks its fonts up by: sharing one gave the second weight
// the first one's shapes.
func TestShaperKeepsWeightsOfAVariableFontApart(t *testing.T) {
	freshWeightedFaces(t)
	regular := testDevanagariVFFace(t)
	bold := weighted(regular, font.WeightBold)
	require.Same(t, regular.Font, bold.Font, "the weights should share a Font")

	shape := func(s shaping.Shaper, face *font.Face) shaping.Output {
		in := shaperInput(face, "हिन्दी", 40)
		in.Script = language.Devanagari
		return s.Shape(in)
	}
	wantRegular, wantBold := shape(&shaping.HarfbuzzShaper{}, regular), shape(&shaping.HarfbuzzShaper{}, bold)
	require.NotEqual(t, wantRegular.Glyphs, wantBold.Glyphs, "the test font's weights should shape differently")

	s := AcquireShaper()
	defer s.Release()
	assert.Equal(t, wantRegular, shape(s, regular))
	assert.Equal(t, wantBold, shape(s, bold), "bold was shaped as the regular weight")
	assert.Equal(t, wantRegular, shape(s, regular))
}

// An idle Shaper holds the faces it has shaped with. The sweep must drop it,
// or a font nothing uses any more would never be freed (#446, #1066).
func TestSweepDropsIdleShapers(t *testing.T) {
	skipWithoutBundledEmoji(t)
	ReleaseFonts() // of a test app before this
	ClearFontCache()
	t.Cleanup(ClearFontCache)

	idle := func() weak.Pointer[font.Face] {
		face := loadMeasureFont(theme.DefaultEmojiFont())
		require.NotNil(t, face)
		s := AcquireShaper()
		s.Shape(shaperInput(face, "\U0001F3B5", 14))
		s.Release()
		return weak.Make(face)
	}()
	runtime.GC()
	require.NotNil(t, idle.Value(), "the idle shaper should keep its face until the sweep")
	SweepFontCache(time.Hour)
	runtime.GC()
	assert.Nil(t, idle.Value(), "the sweep left a shaper holding its font")

	// One in use during the sweep is not kept once released.
	s := AcquireShaper()
	SweepFontCache(time.Hour)
	s.Release()
	next := AcquireShaper()
	defer next.Release()
	assert.NotSame(t, s, next, "a shaper from before the sweep was reused")
}

// A Shaper bounds the faces it holds.
func TestShaperBoundsItsFaces(t *testing.T) {
	base := testDevanagariVFFace(t)
	s := AcquireShaper()
	defer s.Release()
	for range 3 * maxShaperFaces {
		s.Shape(shaperInput(font.NewFace(base.Font), "ह", 14))
		require.LessOrEqual(t, len(s.faces), maxShaperFaces)
	}
}

// A text seen for the first time reuses the plans of the texts before it.
// Without that it took over 200 allocations (#2116).
func TestNewTextReusesShapingPlans(t *testing.T) {
	ClearFontCache()
	t.Cleanup(ClearFontCache)
	faces := CachedFontFace(bellui.TextStyle{}, nil, nil).Fonts
	MeasureString(faces, "0", 14, bellui.TextStyle{})
	allocs := testing.AllocsPerRun(100, func() { MeasureString(faces, "1234", 14, bellui.TextStyle{}) })
	t.Logf("%.0f allocations per measured string", allocs)
	assert.Less(t, allocs, 80.0)
}

// BenchmarkMeasureNewText is the cost of measuring a text no cache holds.
func BenchmarkMeasureNewText(b *testing.B) {
	faces := CachedFontFace(bellui.TextStyle{}, nil, nil).Fonts
	b.ReportAllocs()
	for b.Loop() {
		MeasureString(faces, "1234", 14, bellui.TextStyle{})
	}
}
