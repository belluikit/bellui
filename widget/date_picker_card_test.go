package widget

import (
	"testing"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"

	"github.com/stretchr/testify/assert"
)

// Given more room than it needs, the picker draws its card at its own size,
// centred across the width and at the top, and lays everything out inside
// it: the days are not left at one edge of a card stretched to the width
// (#1998).
func TestDatePicker_WideCardIsCentredAtItsOwnSize(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	t.Cleanup(func() { bellui.SetLayoutDirection(bellui.DirectionAuto) })

	for _, dir := range []bellui.Direction{bellui.DirectionLTR, bellui.DirectionRTL} {
		name := map[bellui.Direction]string{bellui.DirectionLTR: "left to right", bellui.DirectionRTL: "right to left"}[dir]
		t.Run(name, func(t *testing.T) {
			bellui.SetLayoutDirection(dir)
			dp := NewDatePicker(time.Date(2026, time.June, 15, 0, 0, 0, 0, time.UTC), nil)
			r := test.TempWidgetRenderer(t, dp).(*datePickerRenderer)
			natural := dp.MinSize()
			dp.Resize(natural.AddWidthHeight(200, 120))
			_, padding := r.sizes()

			// The card: its own size, 100 in from each side, at the top.
			left, right := float32(100), 100+natural.Width
			assert.Equal(t, geo.NewPos(left, 0), r.bg.Position(), "card position")
			assert.Equal(t, natural, r.bg.Size(), "card size")

			inside := func(what string, o core.CanvasObject) {
				t.Helper()
				x, y := o.Position().X, o.Position().Y
				assert.GreaterOrEqual(t, x, left+padding, what+" starts before the card's padding")
				assert.LessOrEqual(t, x+o.Size().Width, right-padding, what+" ends past the card's padding")
				assert.LessOrEqual(t, y+o.Size().Height, natural.Height, what+" is below the card")
			}
			inside("previous month", r.prevBtn)
			inside("next month", r.nextBtn)
			inside("month button", r.monthBtn)
			for _, h := range r.dayHeaders {
				inside("day header "+h.Text(), h)
			}
			for _, c := range r.dayCells {
				inside("day cell", c)
			}

			// The arrows sit at the card's edges, the leading one first.
			lead, trail := r.prevBtn, r.nextBtn
			if dir == bellui.DirectionRTL {
				lead, trail = trail, lead
			}
			assert.Equal(t, left+padding, lead.Position().X, "the left arrow is at the card's left padding")
			assert.Equal(t, right-padding, trail.Position().X+trail.Size().Width, "the right arrow is at the card's right padding")
			// The columns span the card as they do at its own size.
			first, last := r.dayHeaders[0], r.dayHeaders[len(r.dayHeaders)-1]
			if dir == bellui.DirectionRTL {
				first, last = last, first
			}
			assert.Equal(t, left+padding, first.Position().X, "the leftmost column is at the card's left padding")
			assert.Equal(t, right-padding, last.Position().X+last.Size().Width, "the rightmost column is at the card's right padding")
			mb := r.monthBtn
			assert.InDelta(t, left+natural.Width/2, mb.Position().X+mb.Size().Width/2, 0.5, "the month button is centred on the card")

			// The year list takes the card's place, not the whole width.
			dp.showYears()
			assert.Equal(t, left+padding, r.yearScroll.Position().X, "year list position")
			assert.Equal(t, natural.Width-2*padding, r.yearScroll.Size().Width, "year list width")
			assert.Equal(t, natural.Height-padding, r.yearScroll.Position().Y+r.yearScroll.Size().Height, "the year list ends at the card's bottom padding")
		})
	}
}

// At its own size, or squeezed below it, the card fills the picker as it
// always did.
func TestDatePicker_CardFillsAPickerAtOrBelowItsSize(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	dp := NewDatePicker(time.Date(2026, time.June, 15, 0, 0, 0, 0, time.UTC), nil)
	r := test.TempWidgetRenderer(t, dp).(*datePickerRenderer)
	natural := dp.MinSize()
	for _, size := range []geo.Size{natural, natural.SubtractWidthHeight(40, 40)} {
		dp.Resize(size)
		assert.Equal(t, geo.Position{}, r.bg.Position())
		assert.Equal(t, size, r.bg.Size())
	}
}

// largeIcons is the default theme with its inline icons four times the size,
// which makes the month button, with its drop-down icon, wider than the room
// between the arrows.
type largeIcons struct{ bellui.Theme }

func (l largeIcons) Size(n bellui.ThemeSizeName) float32 {
	if n == theme.SizeNameInlineIcon {
		return 4 * l.Theme.Size(n)
	}
	return l.Theme.Size(n)
}

// A month button too wide for the header is cut to the room between the
// arrows on the card, not between the edges of a wider picker (#1998).
func TestDatePicker_WideCardKeepsTheMonthButtonBetweenItsArrows(t *testing.T) {
	test.NewTempApp(t)
	test.ApplyTheme(t, largeIcons{theme.DefaultTheme()})
	lang.SetLocaleForTests(t, "en-US")
	dp := NewDatePicker(time.Date(2026, time.September, 15, 0, 0, 0, 0, time.UTC), nil)
	r := test.TempWidgetRenderer(t, dp).(*datePickerRenderer)
	natural := dp.MinSize()
	dp.Resize(natural.AddWidthHeight(400, 0))

	room := r.nextBtn.Position().X - (r.prevBtn.Position().X + r.prevBtn.Size().Width)
	if !assert.Greater(t, r.monthBtn.MinSize().Width, room, "the button fits; the test needs a wider one") {
		return
	}
	assert.GreaterOrEqual(t, r.monthBtn.Position().X, r.prevBtn.Position().X+r.prevBtn.Size().Width, "the month button runs under the previous-month arrow")
	assert.LessOrEqual(t, r.monthBtn.Position().X+r.monthBtn.Size().Width, r.nextBtn.Position().X, "the month button runs under the next-month arrow")
}
