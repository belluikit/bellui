package widget

import (
	"image/color"
	"strconv"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

// The calendar's earliest and latest date when an app sets none (#1963).
const (
	defaultMinYear = 1900
	defaultMaxYear = 2100
)

// yearCols is how many years a row of the year list holds, and
// yearChipWidth how wide a year's pill is at most, as Material 3's.
const (
	yearCols      = 3
	yearChipWidth = 72
)

// dateLimits returns the earliest and latest day of min and max, at midnight
// in loc. A zero min is 1 January 1900 and a zero max 31 December 2100; a max
// before min is min.
func dateLimits(min, max time.Time, loc *time.Location) (lo, hi time.Time) {
	lo = time.Date(defaultMinYear, time.January, 1, 0, 0, 0, 0, loc)
	if !min.IsZero() {
		lo = dayOf(min, loc)
	}
	hi = time.Date(defaultMaxYear, time.December, 31, 0, 0, 0, 0, loc)
	if !max.IsZero() {
		hi = dayOf(max, loc)
	}
	if hi.Before(lo) {
		hi = lo
	}
	return lo, hi
}

// dayOf returns t's date at midnight in loc.
func dayOf(t time.Time, loc *time.Location) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
}

// monthIndex numbers t's month, so that months compare as numbers.
func monthIndex(t time.Time) int { return t.Year()*12 + int(t.Month()) - 1 }

// clampDate returns t, or lo or hi when t's date is before or after them.
func clampDate(t, lo, hi time.Time) time.Time {
	d := dayOf(t, lo.Location())
	switch {
	case d.Before(lo):
		return lo
	case d.After(hi):
		return hi
	}
	return t
}

// withYear returns t in year y, on the last day of the month when t's day
// is past it: 29 February becomes 28 February in a year that is not a leap
// year.
func withYear(t time.Time, y int) time.Time {
	day := min(t.Day(), daysIn(t.Month(), y))
	return time.Date(y, t.Month(), day, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())
}

// outsideLimits reports whether t's date is before min or after max. A zero
// limit is no limit: a typed date is checked only against the limits an app
// set, so an entry still takes a date before 1900 unless the app says
// otherwise (#1963).
func outsideLimits(t, min, max time.Time) bool {
	loc := t.Location()
	d := dayOf(t, loc)
	return (!min.IsZero() && d.Before(dayOf(min, loc))) || (!max.IsZero() && d.After(dayOf(max, loc)))
}

// dateYearCell is one year in the calendar's year list: a tappable,
// accessible widget, like a day, so a screen reader hears and picks it.
type dateYearCell struct {
	BaseWidget
	pressTarget
	bg    *canvas.Rectangle
	label *canvas.Text

	year     int
	selected bool // the year the calendar shows
	focused  bool // the picker's keyboard cursor is on it
	onTap    func(year int)
}

func newDateYearCell(onTap func(int)) *dateYearCell {
	c := &dateYearCell{onTap: onTap}
	c.bg = &canvas.Rectangle{}
	c.label = canvas.NewText("", color.White)
	c.label.SetAlignment(bellui.TextAlignCenter)
	c.ExtendBaseWidget(c)
	return c
}

func (c *dateYearCell) setYear(y int) {
	c.year = y
	c.label.SetText(strconv.Itoa(y))
}

func (c *dateYearCell) CreateRenderer() core.WidgetRenderer {
	c.ExtendBaseWidget(c)
	return &dateYearCellRenderer{
		BaseRenderer: internalWidget.NewBaseRenderer([]core.CanvasObject{c.bg, internalWidget.AttachPress(&c.pressTarget, c.pressShape), c.label}),
		cell:         c,
	}
}

func (c *dateYearCell) Tapped(ev *event.PointEvent) {
	if c.onTap == nil {
		return
	}
	internalWidget.TapPress(&c.pressTarget, ev)
	c.onTap(c.year)
}

// HoverIn does nothing: the year is Hoverable for HoverOut.
func (c *dateYearCell) HoverIn(*event.HoverEvent) {}

// HoverMoved does nothing.
func (c *dateYearCell) HoverMoved(*event.HoverEvent) {}

// HoverOut ends a press the pointer took off the year.
func (c *dateYearCell) HoverOut() {
	internalWidget.CancelPress(&c.pressTarget)
}

func (c *dateYearCell) pressShape() (internalWidget.PressShape, bool) {
	if c.onTap == nil {
		return internalWidget.PressShape{}, false
	}
	return internalWidget.PressShape{
		Pos:          c.bg.Position(),
		Size:         c.bg.Size(),
		CornerRadius: c.bg.CornerRadius(),
		Content:      c.label.Color(),
		FromCenter:   true,
	}, true
}

// AccessibleRole returns [core.RoleButton].
func (c *dateYearCell) AccessibleRole() core.AccessibleRole { return core.RoleButton }

// AccessibleLabel returns the year.
func (c *dateYearCell) AccessibleLabel() string { return c.label.Text() }

// AccessibleState reports whether this is the year shown, and the cursor.
func (c *dateYearCell) AccessibleState() core.AccessibleState {
	var state core.AccessibleState
	if c.selected {
		state |= core.StateSelected
	}
	if c.focused {
		state |= core.StateFocused
	}
	return state
}

// AccessibleActions returns the "press" action.
func (c *dateYearCell) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionPress, Description: "Show this year"}}
}

// PerformAccessibleAction picks the year like a tap would.
func (c *dateYearCell) PerformAccessibleAction(name string) {
	if name == core.ActionPress {
		c.Tapped(nil)
	}
}

type dateYearCellRenderer struct {
	internalWidget.BaseRenderer
	cell *dateYearCell
}

func (r *dateYearCellRenderer) MinSize() geo.Size { return geo.Size{} }

func (r *dateYearCellRenderer) Layout(size geo.Size) {
	// A pill centred in the cell, as Material 3's year chips.
	h := size.Height - 8
	w := geo.Min(size.Width-8, yearChipWidth)
	r.cell.bg.Move(geo.NewPos((size.Width-w)/2, 4))
	r.cell.bg.Resize(geo.NewSize(w, h))
	r.cell.bg.SetCornerRadius(h / 2)

	labelH := r.cell.label.MinSize().Height
	r.cell.label.Move(geo.NewPos(0, (size.Height-labelH)/2))
	r.cell.label.Resize(geo.NewSize(size.Width, labelH))
}

func (r *dateYearCellRenderer) Refresh() {
	r.cell.bg.Refresh()
	r.cell.label.Refresh()
}

// styleYearCell colours a year: the year shown is filled, this year is
// outlined, and the keyboard cursor adds a focus ring.
func styleYearCell(c *dateYearCell, th bellui.Theme, v bellui.ThemeVariant, thisYear bool) {
	switch {
	case c.selected:
		c.bg.SetFillColor(th.Color(theme.ColorNamePrimary, v))
		c.bg.SetStrokeWidth(0)
		c.label.SetColor(th.Color(theme.ColorNameForegroundOnPrimary, v))
	case thisYear:
		c.bg.SetFillColor(color.Transparent)
		c.bg.SetStrokeWidth(1)
		c.bg.SetStrokeColor(th.Color(theme.ColorNamePrimary, v))
		c.label.SetColor(th.Color(theme.ColorNamePrimary, v))
	default:
		c.bg.SetFillColor(color.Transparent)
		c.bg.SetStrokeWidth(0)
		c.label.SetColor(th.Color(theme.ColorNameOnSurfaceVariant, v))
	}
	if c.focused {
		c.bg.SetStrokeWidth(2)
		c.bg.SetStrokeColor(th.Color(theme.ColorNameFocus, v))
	}
}

// yearGridLayout lays the year cells out in rows of yearCols, mirrored
// right to left.
type yearGridLayout struct {
	cellHeight func() float32
	rtl        func() bool
}

func (l *yearGridLayout) Layout(objects []core.CanvasObject, size geo.Size) {
	w := size.Width / yearCols
	h := l.cellHeight()
	rtl := l.rtl()
	for i, o := range objects {
		col, row := i%yearCols, i/yearCols
		x := float32(col) * w
		if rtl {
			x = size.Width - x - w
		}
		o.Move(geo.NewPos(x, float32(row)*h))
		o.Resize(geo.NewSize(w, h))
	}
}

func (l *yearGridLayout) MinSize(objects []core.CanvasObject) geo.Size {
	rows := (len(objects) + yearCols - 1) / yearCols
	return geo.NewSize(0, float32(rows)*l.cellHeight())
}

func (l *yearGridLayout) HeightForWidth(objects []core.CanvasObject, _ float32) float32 {
	return l.MinSize(objects).Height
}
