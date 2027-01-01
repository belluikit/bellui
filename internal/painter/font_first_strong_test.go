package painter

import (
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
)

// firstStrongLines pairs text with the direction its first strong letter
// gives it (UAX #9 P2); "" has none.
var firstStrongLines = []struct {
	text string
	rtl  bool
}{
	{"هذا يومي!", true},
	{"«שלום» world.", true},
	{"Hello, عالم!", false},
	{"123 أغنية Daysong", true},
}

// Text that takes its direction from its letters lays out, draws and
// measures as the same text with that direction given, in either UI
// direction (#1721).
func TestFirstStrongTextIsItsLettersDirection(t *testing.T) {
	defer bellui.SetLayoutDirection(bellui.DirectionAuto)
	for _, ui := range []bellui.Direction{bellui.DirectionLTR, bellui.DirectionRTL} {
		bellui.SetLayoutDirection(ui)
		for _, l := range firstStrongLines {
			want := bellui.TextStyle{Direction: bellui.TextDirectionLTR}
			if l.rtl {
				want.Direction = bellui.TextDirectionRTL
			}
			fs := bellui.TextStyle{Direction: bellui.TextDirectionFirstStrong}
			assert.Equal(t, drawnRuneSpans(t, l.text, want), drawnRuneSpans(t, l.text, fs), "%q drawn, ui %v", l.text, ui)

			face := CachedFontFace(fs, nil, nil)
			rs := []rune(l.text)
			assert.Equal(t, LineVisualLayout(face.Fonts, rs, 14, want).Carets, LineVisualLayout(face.Fonts, rs, 14, fs).Carets,
				"%q carets, ui %v", l.text, ui)
			assert.Equal(t, StyledLineVisualLayout([]StyledRun{{Runes: rs, TextSize: 14, Style: want}}).Carets,
				StyledLineVisualLayout([]StyledRun{{Runes: rs, TextSize: 14, Style: fs}}).Carets, "%q styled carets, ui %v", l.text, ui)
		}
	}
}

// A paragraph of digits and punctuation has no strong letter, so it follows
// the UI (P3).
func TestFirstStrongTextWithoutLettersFollowsTheUI(t *testing.T) {
	defer bellui.SetLayoutDirection(bellui.DirectionAuto)
	for _, ui := range []bellui.Direction{bellui.DirectionLTR, bellui.DirectionRTL} {
		bellui.SetLayoutDirection(ui)
		s := "(123) 456!"
		assert.Equal(t, drawnRuneSpans(t, s, bellui.TextStyle{Direction: ui}),
			drawnRuneSpans(t, s, bellui.TextStyle{Direction: bellui.TextDirectionFirstStrong}), "ui %v", ui)
	}
}

// Leading and trailing follow the text's own direction.
func TestFirstStrongTextAlign(t *testing.T) {
	defer bellui.SetLayoutDirection(bellui.DirectionAuto)
	for _, ui := range []bellui.Direction{bellui.DirectionLTR, bellui.DirectionRTL} {
		bellui.SetLayoutDirection(ui)
		for _, l := range firstStrongLines {
			txt := canvas.NewText(l.text, nil)
			txt.SetAlignment(bellui.TextAlignLeading)
			style := txt.TextStyle()
			style.Direction = bellui.TextDirectionFirstStrong
			txt.SetTextStyle(style)
			want := bellui.TextAlignLeading
			if l.rtl {
				want = bellui.TextAlignTrailing
			}
			assert.Equal(t, want, TextAlign(txt), "%q, ui %v", l.text, ui)

			// A styled text's runs are one paragraph: the first run's
			// letters need not decide it.
			fs := bellui.TextStyle{Direction: bellui.TextDirectionFirstStrong}
			st := canvas.NewStyledText([]canvas.TextRun{
				{Text: "12 ", TextStyle: fs}, {Text: l.text, TextStyle: fs},
			}, nil)
			st.SetAlignment(bellui.TextAlignLeading)
			assert.Equal(t, want, StyledTextAlign(st), "styled %q, ui %v", l.text, ui)
		}
		auto := canvas.NewText("هذا", nil)
		auto.SetAlignment(bellui.TextAlignLeading)
		assert.Equal(t, bellui.TextAlignLeading == TextAlign(auto), ui == bellui.DirectionLTR, "Auto follows the UI")
	}
}

// Styled runs take one direction, from the first strong letter of all their
// text: "12 " + "שלום" is a right-to-left paragraph, though its first run
// has no letter.
func TestFirstStrongStyledRunsAreOneParagraph(t *testing.T) {
	defer bellui.SetLayoutDirection(bellui.DirectionAuto)
	bellui.SetLayoutDirection(bellui.DirectionLTR)
	draw := func(dir bellui.TextDirection) *image.NRGBA {
		img := image.NewNRGBA(image.Rect(0, 0, 160, 24))
		style := bellui.TextStyle{Direction: dir}
		DrawStyledRuns(img, []canvas.TextRun{
			{Text: "12 ", TextStyle: style}, {Text: "שלום", TextStyle: style},
		}, color.Black, 14, 1, nil)
		return img
	}
	fs, rtl, ltr := draw(bellui.TextDirectionFirstStrong), draw(bellui.TextDirectionRTL), draw(bellui.TextDirectionLTR)
	assert.Equal(t, rtl.Pix, fs.Pix, "drawn as a right-to-left paragraph")
	assert.NotEqual(t, ltr.Pix, fs.Pix, "the oracle tells the two apart")
}
