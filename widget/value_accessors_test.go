package widget_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/data/binding"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/flow"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// These count how often they are brought up to date. Each is an app's own widget
// that embeds one of Bellui's, made without its constructor.
type (
	drawnCheck struct {
		widget.Check
		draws int
	}
	drawnCheckGroup struct {
		widget.CheckGroup
		draws int
	}
	drawnRadioGroup struct {
		widget.RadioGroup
		draws int
	}
	drawnSwitch struct {
		widget.Switch
		draws int
	}
	drawnSlider struct {
		widget.Slider
		draws int
	}
	drawnRangeSlider struct {
		widget.RangeSlider
		draws int
	}
	drawnSelect struct {
		widget.Select
		draws int
	}
	drawnSearchSelect struct {
		widget.SearchSelect
		draws int
	}
	drawnSegmentedButton struct {
		widget.SegmentedButton
		draws int
	}
	drawnChip struct {
		widget.Chip
		draws int
	}
	drawnChipGroup struct {
		widget.ChipGroup
		draws int
	}
	drawnSpinBox struct {
		widget.SpinBox
		draws int
	}
	drawnWheelPicker struct {
		widget.WheelPicker
		draws int
	}
	drawnProgressBar struct {
		widget.ProgressBar
		draws int
	}
)

func (w *drawnCheck) SyncState()           { w.draws++ }
func (w *drawnCheckGroup) SyncState()      { w.draws++ }
func (w *drawnRadioGroup) SyncState()      { w.draws++ }
func (w *drawnSwitch) SyncState()          { w.draws++ }
func (w *drawnSlider) SyncState()          { w.draws++ }
func (w *drawnRangeSlider) SyncState()     { w.draws++ }
func (w *drawnSelect) SyncState()          { w.draws++ }
func (w *drawnSearchSelect) SyncState()    { w.draws++ }
func (w *drawnSegmentedButton) SyncState() { w.draws++ }
func (w *drawnChip) SyncState()            { w.draws++ }
func (w *drawnChipGroup) SyncState()       { w.draws++ }
func (w *drawnSpinBox) SyncState()         { w.draws++ }
func (w *drawnWheelPicker) SyncState()     { w.draws++ }
func (w *drawnProgressBar) SyncState()     { w.draws++ }

func TestCheck_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnCheck
	checkSetters(t, []setterCase[W]{
		{"Text", func(c W) { c.SetText("Other") }, func(c W) any { return c.Text() }, "Other"},
		{"Checked", func(c W) { c.SetChecked(true) }, func(c W) any { return c.Checked() }, true},
		{"CheckedSilently", func(c W) { c.SetCheckedSilently(true) }, func(c W) any { return c.Checked() }, true},
		{"Partial", func(c W) { c.SetPartial(true) }, func(c W) any { return c.Partial() }, true},
	}, func() W {
		c := &drawnCheck{}
		c.ExtendBaseWidget(c)
		c.SetText("Go")
		return c
	}, func(c W) *int { return &c.draws })
}

func TestCheckGroup_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnCheckGroup
	checkSetters(t, []setterCase[W]{
		{"Options", func(g W) { g.SetOptions([]string{"x", "y", "x"}) }, func(g W) any { return g.Options() }, []string{"x", "y"}},
		{"MoreOptions", func(g W) { g.SetOptions([]string{"a", "b", "c"}) }, func(g W) any { return g.Options() }, []string{"a", "b", "c"}},
		{"FewerOptions", func(g W) { g.SetOptions([]string{"b"}) }, func(g W) any { return g.Options() }, []string{"b"}},
		{"Selected", func(g W) { g.SetSelected([]string{"a"}) }, func(g W) any { return g.Selected() }, []string{"a"}},
		{"SelectedSilently", func(g W) { g.SetSelectedSilently([]string{"a", "b"}) }, func(g W) any { return g.Selected() }, []string{"a", "b"}},
		{"Horizontal", func(g W) { g.SetHorizontal(true) }, func(g W) any { return g.Horizontal() }, true},
		{"Required", func(g W) { g.SetRequired(true) }, func(g W) any { return g.Required() }, true},
	}, func() W {
		g := &drawnCheckGroup{}
		g.ExtendBaseWidget(g)
		g.SetOptions([]string{"a", "b"})
		g.SetSelectedSilently([]string{"b"})
		return g
	}, func(g W) *int { return &g.draws })
}

func TestRadioGroup_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnRadioGroup
	checkSetters(t, []setterCase[W]{
		{"Options", func(g W) { g.SetOptions([]string{"x", "b"}) }, func(g W) any { return g.Options() }, []string{"x", "b"}},
		{"MovedOptions", func(g W) { g.SetOptions([]string{"b", "a"}) }, func(g W) any { return g.Options() }, []string{"b", "a"}},
		{"MoreOptions", func(g W) { g.SetOptions([]string{"a", "b", "c"}) }, func(g W) any { return g.Options() }, []string{"a", "b", "c"}},
		{"FewerOptions", func(g W) { g.SetOptions([]string{"b"}) }, func(g W) any { return g.Options() }, []string{"b"}},
		{"Selected", func(g W) { g.SetSelected("a") }, func(g W) any { return g.Selected() }, "a"},
		{"SelectedSilently", func(g W) { g.SetSelectedSilently("") }, func(g W) any { return g.Selected() }, ""},
		{"Horizontal", func(g W) { g.SetHorizontal(true) }, func(g W) any { return g.Horizontal() }, true},
		{"Required", func(g W) { g.SetRequired(true) }, func(g W) any { return g.Required() }, true},
	}, func() W {
		g := &drawnRadioGroup{}
		g.ExtendBaseWidget(g)
		g.SetOptions([]string{"a", "b"})
		g.SetSelectedSilently("b")
		return g
	}, func(g W) *int { return &g.draws })
}

func TestSwitch_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnSwitch
	checkSetters(t, []setterCase[W]{
		{"On", func(s W) { s.SetOn(true) }, func(s W) any { return s.On() }, true},
		{"OnSilently", func(s W) { s.SetOnSilently(true) }, func(s W) any { return s.On() }, true},
	}, func() W {
		s := &drawnSwitch{}
		s.ExtendBaseWidget(s)
		return s
	}, func(s W) *int { return &s.draws })
}

func TestSlider_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnSlider
	made := func() W {
		s := &drawnSlider{}
		s.ExtendBaseWidget(s)
		s.SetMax(10)
		s.SetStep(2)
		s.SetValueSilently(6)
		return s
	}
	draws := func(s W) *int { return &s.draws }
	checkSetters(t, []setterCase[W]{
		{"Value", func(s W) { s.SetValue(8) }, func(s W) any { return s.Value() }, 8.0},
		{"ValueSilently", func(s W) { s.SetValueSilently(100) }, func(s W) any { return s.Value() }, 10.0},
		{"Min", func(s W) { s.SetMin(-10) }, func(s W) any { return s.Min() }, -10.0},
		{"Max", func(s W) { s.SetMax(20) }, func(s W) any { return s.Max() }, 20.0},
		{"Step", func(s W) { s.SetStep(5) }, func(s W) any { return s.Step() }, 5.0},
		{"Orientation", func(s W) { s.SetOrientation(widget.Vertical) }, func(s W) any { return s.Orientation() }, widget.Vertical},
		{"ShowValueIndicator", func(s W) { s.SetShowValueIndicator(true) }, func(s W) any { return s.ShowValueIndicator() }, true},
		{"ShowTickMarks", func(s W) { s.SetShowTickMarks(true) }, func(s W) any { return s.ShowTickMarks() }, true},
	}, made, draws)

	marked := func() W { return bellui.With(made(), func(s W) { s.SetShowTickMarks(true) }) }
	t.Run("with tick marks", func(t *testing.T) {
		checkSetters(t, []setterCase[W]{
			{"FewerMarks", func(s W) { s.SetStep(3) }, func(s W) any { return s.Step() }, 3.0},
			{"MoreMarks", func(s W) { s.SetMax(14) }, func(s W) any { return s.Max() }, 14.0},
			{"NoMarks", func(s W) { s.SetShowTickMarks(false) }, func(s W) any { return s.ShowTickMarks() }, false},
			{"NoStep", func(s W) { s.SetStep(0) }, func(s W) any { return s.Step() }, 0.0},
		}, marked, draws)
	})
}

func TestRangeSlider_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnRangeSlider
	values := func(s W) any { return []float64{s.LowValue(), s.HighValue()} }
	checkSetters(t, []setterCase[W]{
		{"Values", func(s W) { s.SetValues(8, 2) }, values, []float64{2, 8}},
		{"ValuesSilently", func(s W) { s.SetValuesSilently(5, 6) }, values, []float64{5, 6}},
		{"Min", func(s W) { s.SetMin(-10) }, func(s W) any { return s.Min() }, -10.0},
		{"Max", func(s W) { s.SetMax(20) }, func(s W) any { return s.Max() }, 20.0},
		{"Step", func(s W) { s.SetStep(5) }, func(s W) any { return s.Step() }, 5.0},
		{"Orientation", func(s W) { s.SetOrientation(widget.Vertical) }, func(s W) any { return s.Orientation() }, widget.Vertical},
	}, func() W {
		s := &drawnRangeSlider{}
		s.ExtendBaseWidget(s)
		s.SetMax(10)
		s.SetValuesSilently(3, 6)
		return s
	}, func(s W) *int { return &s.draws })
}

func TestSelect_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnSelect
	checkSetters(t, []setterCase[W]{
		{"Selected", func(s W) { s.SetSelected("b") }, func(s W) any { return s.Selected() }, "b"},
		{"SelectedSilently", func(s W) { s.SetSelectedSilently("b") }, func(s W) any { return s.Selected() }, "b"},
		{"ClearedSilently", func(s W) { s.SetSelectedSilently("") }, func(s W) any { return s.Selected() }, ""},
		{"Cleared", func(s W) { s.ClearSelected() }, func(s W) any { return s.Selected() }, ""},
		{"MenuOptions", func(s W) { s.SetOptions([]string{"c"}) }, func(s W) any { return s.Options() }, []string{"c"}},
		{"Alignment", func(s W) { s.SetAlignment(bellui.TextAlignTrailing) }, func(s W) any { return s.Alignment() }, bellui.TextAlignTrailing},
	}, func() W {
		s := &drawnSelect{}
		s.ExtendBaseWidget(s)
		s.SetOptions([]string{"a", "b"})
		s.SetSelectedSilently("a")
		return s
	}, func(s W) *int { return &s.draws })
	checkSetters(t, []setterCase[W]{
		{"PlaceHolder", func(s W) { s.SetPlaceHolder("Pick") }, func(s W) any { return s.PlaceHolder() }, "Pick"},
	}, func() W {
		s := &drawnSelect{}
		s.ExtendBaseWidget(s)
		return s
	}, func(s W) *int { return &s.draws })
}

func TestSearchSelect_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnSearchSelect
	checkSetters(t, []setterCase[W]{
		{"Selected", func(s W) { s.SetSelected("b") }, func(s W) any { return s.Selected() }, "b"},
		{"SelectedSilently", func(s W) { s.SetSelectedSilently("b") }, func(s W) any { return s.Selected() }, "b"},
		{"PlaceHolder", func(s W) { s.SetPlaceHolder("Pick") }, func(s W) any { return s.PlaceHolder() }, "Pick"},
		{"MenuOptions", func(s W) { s.SetOptions([]string{"c"}) }, func(s W) any { return s.Options() }, []string{"c"}},
		{"Preferred", func(s W) { s.SetPreferred([]string{"b"}) }, func(s W) any { return s.Preferred() }, []string{"b"}},
		{"ReadOnly", func(s W) { s.SetReadOnly(true) }, func(s W) any { return s.ReadOnly() }, true},
	}, func() W {
		s := &drawnSearchSelect{}
		s.ExtendBaseWidget(s)
		s.SetOptions([]string{"a", "b"})
		return s
	}, func(s W) *int { return &s.draws })
}

func TestSegmentedButton_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnSegmentedButton
	checkSetters(t, []setterCase[W]{
		{"Items", func(s W) { s.SetItems([]string{"a", "b", "c"}) }, func(s W) any { return s.Items() }, []string{"a", "b", "c"}},
		{"Selected", func(s W) { s.SetSelected(1) }, func(s W) any { return s.Selected() }, 1},
		{"SelectedSilently", func(s W) { s.SetSelectedSilently(-1) }, func(s W) any { return s.Selected() }, -1},
	}, func() W {
		s := &drawnSegmentedButton{}
		s.ExtendBaseWidget(s)
		s.SetItems([]string{"a", "b"})
		return s
	}, func(s W) *int { return &s.draws })
}

func TestChip_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnChip
	icon := theme.HomeIcon()
	made := func() W {
		c := &drawnChip{}
		c.ExtendBaseWidget(c)
		c.SetText("Go")
		return c
	}
	draws := func(c W) *int { return &c.draws }
	checkSetters(t, []setterCase[W]{
		{"Text", func(c W) { c.SetText("Other") }, func(c W) any { return c.Text() }, "Other"},
		{"Icon", func(c W) { c.SetIcon(icon) }, func(c W) any { return c.Icon() }, icon},
		{"Selected filter", func(c W) { c.SetStyle(widget.ChipStyleFilter); c.SetSelected(true) }, func(c W) any { return c.Selected() }, true},
	}, made, draws)

	t.Run("selected, with an icon", func(t *testing.T) {
		checkSetters(t, []setterCase[W]{
			{"NoIcon", func(c W) { c.SetStyle(widget.ChipStyleAssist); c.SetIcon(nil) }, func(c W) any { return c.Icon() }, nil},
			{"Style", func(c W) { c.SetStyle(widget.ChipStyleAssist) }, func(c W) any { return c.Style() }, widget.ChipStyleAssist},
			{"SelectedSilently", func(c W) { c.SetSelectedSilently(false) }, func(c W) any { return c.Selected() }, false},
		}, func() W {
			return bellui.With(made(), func(c W) {
				c.SetIcon(icon)
				c.SetStyle(widget.ChipStyleFilter)
				c.SetSelectedSilently(true)
			})
		}, draws)
	})

	t.Run("delete button", func(t *testing.T) {
		deleted := func() {}
		has := func(c W) any { return c.OnDeleted() != nil }
		checkSetters(t, []setterCase[W]{
			{"OnDeleted", func(c W) { c.SetStyle(widget.ChipStyleInput); c.SetOnDeleted(deleted) }, has, true},
		}, made, draws)
		checkSetters(t, []setterCase[W]{
			{"NoOnDeleted", func(c W) { c.SetOnDeleted(nil) }, has, false},
			{"Style", func(c W) { c.SetStyle(widget.ChipStyleAssist) }, func(c W) any { return c.Style() }, widget.ChipStyleAssist},
		}, func() W {
			return bellui.With(made(), func(c W) {
				c.SetStyle(widget.ChipStyleInput)
				c.SetOnDeleted(deleted)
			})
		}, draws)
	})
}

func TestChipGroup_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnChipGroup
	checkSetters(t, []setterCase[W]{
		{"Options", func(g W) { g.SetOptions([]string{"x", "b", "x"}) }, func(g W) any { return g.Options() }, []string{"x", "b"}},
		{"Selected", func(g W) { g.SetSelected([]string{"a"}) }, func(g W) any { return g.Selected() }, []string{"a"}},
		{"SelectedSilently", func(g W) { g.SetSelectedSilently([]string{"c"}) }, func(g W) any { return g.Selected() }, []string{"c"}},
		{"Excluded", func(g W) { g.SetExcluded([]string{"b"}) }, func(g W) any { return g.Excluded() }, []string{"b"}},
		{"ExcludedSilently", func(g W) { g.SetExcludedSilently([]string{"a"}) }, func(g W) any { return g.Excluded() }, []string{"a"}},
		{"Multiple", func(g W) { g.SetMultiple(false) }, func(g W) any { return g.Multiple() }, false},
		{"NotExcludable", func(g W) { g.SetExcludable(false) }, func(g W) any { return g.Excludable() }, false},
		{"Alignment", func(g W) { g.SetAlignment(bellui.TextAlignCenter) }, func(g W) any { return g.Alignment() }, bellui.TextAlignCenter},
		{"Required", func(g W) { g.SetRequired(true) }, func(g W) any { return g.Required() }, true},
	}, func() W {
		g := &drawnChipGroup{}
		g.ExtendBaseWidget(g)
		g.SetOptions([]string{"a", "b", "c"})
		g.SetMultiple(true)
		g.SetExcludable(true)
		g.SetSelectedSilently([]string{"b"})
		g.SetExcludedSilently([]string{"c"})
		return g
	}, func(g W) *int { return &g.draws })
}

func TestSpinBox_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnSpinBox
	checkSetters(t, []setterCase[W]{
		{"Value", func(s W) { s.SetValue(7) }, func(s W) any { return s.Value() }, 7.0},
		{"ValueSilently", func(s W) { s.SetValueSilently(100) }, func(s W) any { return s.Value() }, 10.0},
		{"Min", func(s W) { s.SetMin(5) }, func(s W) any { return s.Min() }, 5.0},
		{"Max", func(s W) { s.SetMax(2) }, func(s W) any { return s.Max() }, 2.0},
		{"Step", func(s W) { s.SetStep(0.25) }, func(s W) any { return s.Step() }, 0.25},
	}, func() W {
		s := &drawnSpinBox{}
		s.ExtendBaseWidget(s)
		s.SetMax(10)
		s.SetStep(1)
		s.SetValueSilently(4)
		return s
	}, func(s W) *int { return &s.draws })
}

func TestSpinBox_IsAsWideAsItsRangeNeeds(t *testing.T) {
	test.NewTempApp(t)
	s := &drawnSpinBox{}
	s.ExtendBaseWidget(s)
	s.SetMax(10)
	s.SetStep(1)
	w := test.NewTempWindow(t, container.NewVBox(s))
	narrow := s.MinSize()
	s.draws = 0
	s.SetMax(1e9)
	test.Frame(w.Canvas())
	assert.NotZero(t, s.draws, "what holds it has to give it the new width")
	assert.Greater(t, s.MinSize().Width, narrow.Width)
	s.SetMax(10)
	assert.Equal(t, narrow, s.MinSize())
	s.SetStep(0.001)
	assert.Greater(t, s.MinSize().Width, narrow.Width)
}

func TestWheelPicker_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnWheelPicker
	labels := func(texts ...string) []core.CanvasObject {
		var items []core.CanvasObject
		for _, text := range texts {
			items = append(items, widget.NewLabel(text))
		}
		return items
	}
	checkSetters(t, []setterCase[W]{
		{"Selected", func(w W) { w.SetSelected(2) }, func(w W) any { return w.Selected() }, 2},
		{"SelectedSilently", func(w W) { w.SetSelectedSilently(9) }, func(w W) any { return w.Selected() }, 3},
		{"Orientation", func(w W) { w.SetOrientation(widget.Horizontal) }, func(w W) any { return w.Orientation() }, widget.Horizontal},
		{"Wrap", func(w W) { w.SetWrap(true) }, func(w W) any { return w.Wrap() }, true},
		{"VisibleItems", func(w W) { w.SetVisibleItems(1) }, func(w W) any { return w.VisibleItems() }, 1},
		{"ShrinkTo", func(w W) { w.SetShrinkTo(0.2) }, func(w W) any { return w.ShrinkTo() }, float32(0.2)},
		{"FadeTo", func(w W) { w.SetFadeTo(1) }, func(w W) any { return w.FadeTo() }, float32(1)},
	}, func() W {
		w := &drawnWheelPicker{}
		w.ExtendBaseWidget(w)
		w.SetOrientation(widget.Vertical)
		w.SetVisibleItems(3)
		w.SetItems(labels("a", "b", "c", "d"))
		return w
	}, func(w W) *int { return &w.draws })

	w := widget.NewWheelPicker(labels("a", "b", "c"), func(int) { t.Error("reported") })
	w.SetSelectedSilently(2)
	win := test.NewTempWindow(t, w)
	before := win.Canvas().Capture()
	w.SetItems(labels("x", "y"))
	assert.Len(t, w.Items(), 2)
	assert.Equal(t, 1, w.Selected(), "the nearest item there is")
	assert.NotEqual(t, before, win.Canvas().Capture())
}

func TestProgressBar_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnProgressBar
	made := func() W {
		p := &drawnProgressBar{}
		p.ExtendBaseWidget(p)
		p.SetMax(10)
		p.SetValue(4)
		return p
	}
	checkSetters(t, []setterCase[W]{
		{"Value", func(p W) { p.SetValue(7) }, func(p W) any { return p.Value() }, 7.0},
		{"Min", func(p W) { p.SetMin(2) }, func(p W) any { return p.Min() }, 2.0},
		{"Max", func(p W) { p.SetMax(20) }, func(p W) any { return p.Max() }, 20.0},
	}, made, func(p W) *int { return &p.draws })

	p := made()
	win := test.NewTempWindow(t, container.NewVBox(p))
	small := p.MinSize()
	p.draws = 0
	p.SetTextFormatter(nil)
	test.Frame(win.Canvas())
	assert.Zero(t, p.draws)
	p.SetTextFormatter(func() string { return fmt.Sprintf("%.0f of ten million things", p.Value()) })
	test.Frame(win.Canvas())
	assert.NotZero(t, p.draws)
	assert.Greater(t, p.MinSize().Width, small.Width, "it is as wide as the new text needs")
	p.draws = 0
	p.SetValue(9)
	test.Frame(win.Canvas())
	assert.NotZero(t, p.draws, "the text has the new value")
	p.SetTextFormatter(nil)
	assert.Nil(t, p.TextFormatter())
	assert.Equal(t, small, p.MinSize())
}

// report is one event of a widget, for checkReports. say makes a function of the
// event's type that records name and what it was called with.
type report struct {
	name    string
	handler func(say func(string, ...any))
	listen  func(say func(string, ...any)) (remove func())
	cause   func() // a change by a setter that reports
	silent  func() // a change by one that doesn't
	want    string
}

// checkReports checks who hears of an event, in which order, and when nobody does.
func checkReports(t *testing.T, r report) {
	t.Helper()
	t.Run(r.name, func(t *testing.T) {
		var heard []string
		as := func(who string) func(string, ...any) {
			return func(format string, args ...any) { heard = append(heard, who+" "+fmt.Sprintf(format, args...)) }
		}
		removeA := r.listen(as("a"))
		r.listen(as("b"))
		r.handler(as("handler"))
		r.cause()
		assert.Equal(t, []string{"handler " + r.want, "a " + r.want, "b " + r.want}, heard)

		heard = nil
		r.cause()
		assert.Empty(t, heard, "the same again is no change")

		r.silent()
		assert.Empty(t, heard, "a silent setter reports nothing")

		removeA()
		r.cause()
		assert.Equal(t, []string{"handler " + r.want, "b " + r.want}, heard)
	})
}

func TestValueWidgets_Report(t *testing.T) {
	test.NewTempApp(t)
	type say = func(string, ...any)

	c := widget.NewCheck("", nil)
	onBool := func(s say) func(bool) { return func(v bool) { s("%v", v) } }
	checkReports(t, report{
		"Check", func(s say) { c.SetOnChanged(onBool(s)) }, func(s say) func() { return c.AddChangedListener(onBool(s)) },
		func() { c.SetChecked(true) }, func() { c.SetCheckedSilently(false) }, "true",
	})

	sw := widget.NewSwitch(nil)
	checkReports(t, report{
		"Switch", func(s say) { sw.SetOnChanged(onBool(s)) }, func(s say) func() { return sw.AddChangedListener(onBool(s)) },
		func() { sw.SetOn(true) }, func() { sw.SetOnSilently(false) }, "true",
	})

	onStrings := func(s say) func([]string) { return func(v []string) { s("%v", v) } }
	cg := widget.NewCheckGroup([]string{"a", "b"}, nil)
	checkReports(t, report{
		"CheckGroup", func(s say) { cg.SetOnChanged(onStrings(s)) }, func(s say) func() { return cg.AddChangedListener(onStrings(s)) },
		func() { cg.SetSelected([]string{"b"}) }, func() { cg.SetSelectedSilently(nil) }, "[b]",
	})

	chips := widget.NewChipGroup([]string{"a", "b"}, true, nil)
	checkReports(t, report{
		"ChipGroup", func(s say) { chips.SetOnChanged(onStrings(s)) }, func(s say) func() { return chips.AddChangedListener(onStrings(s)) },
		func() { chips.SetSelected([]string{"b"}) }, func() { chips.SetSelectedSilently(nil) }, "[b]",
	})
	states := widget.NewChipGroup([]string{"a", "b"}, true, nil)
	states.SetExcludable(true)
	onState := func(s say) func(string, widget.ChipState) {
		return func(o string, v widget.ChipState) { s("%s %d", o, v) }
	}
	checkReports(t, report{
		"ChipGroup state", func(s say) { states.SetOnStateChanged(onState(s)) }, func(s say) func() { return states.AddStateChangedListener(onState(s)) },
		func() { states.SetExcluded([]string{"b"}) }, func() { states.SetExcludedSilently(nil) }, "b 2",
	})

	onString := func(s say) func(string) { return func(v string) { s("%s", v) } }
	rg := widget.NewRadioGroup([]string{"a", "b"}, nil)
	checkReports(t, report{
		"RadioGroup", func(s say) { rg.SetOnChanged(onString(s)) }, func(s say) func() { return rg.AddChangedListener(onString(s)) },
		func() { rg.SetSelected("b") }, func() { rg.SetSelectedSilently("") }, "b",
	})
	sel := widget.NewSelect([]string{"a", "b"}, nil)
	checkReports(t, report{
		"Select", func(s say) { sel.SetOnChanged(onString(s)) }, func(s say) func() { return sel.AddChangedListener(onString(s)) },
		func() { sel.SetSelected("b") }, func() { sel.SetSelectedSilently("") }, "b",
	})
	search := widget.NewSearchSelect([]string{"a", "b"}, nil)
	checkReports(t, report{
		"SearchSelect", func(s say) { search.SetOnChanged(onString(s)) }, func(s say) func() { return search.AddChangedListener(onString(s)) },
		func() { search.SetSelected("b") }, func() { search.SetSelectedSilently("") }, "b",
	})

	onInt := func(s say) func(int) { return func(v int) { s("%d", v) } }
	seg := widget.NewSegmentedButton([]string{"a", "b"}, nil)
	checkReports(t, report{
		"SegmentedButton", func(s say) { seg.SetOnChanged(onInt(s)) }, func(s say) func() { return seg.AddChangedListener(onInt(s)) },
		func() { seg.SetSelected(1) }, func() { seg.SetSelectedSilently(0) }, "1",
	})
	wheel := widget.NewWheelPicker([]core.CanvasObject{widget.NewLabel("a"), widget.NewLabel("b")}, nil)
	checkReports(t, report{
		"WheelPicker", func(s say) { wheel.SetOnChanged(onInt(s)) }, func(s say) func() { return wheel.AddChangedListener(onInt(s)) },
		func() { wheel.SetSelected(1) }, func() { wheel.SetSelectedSilently(0) }, "1",
	})

	onFloat := func(s say) func(float64) { return func(v float64) { s("%v", v) } }
	spin := widget.NewSpinBox(0, 10, 1)
	checkReports(t, report{
		"SpinBox", func(s say) { spin.SetOnChanged(onFloat(s)) }, func(s say) func() { return spin.AddChangedListener(onFloat(s)) },
		func() { spin.SetValue(3) }, func() { spin.SetValueSilently(0) }, "3",
	})
	sl := widget.NewSlider(0, 10)
	checkReports(t, report{
		"Slider", func(s say) { sl.SetOnChanged(onFloat(s)) }, func(s say) func() { return sl.AddChangedListener(onFloat(s)) },
		func() { sl.SetValue(3) }, func() { sl.SetValueSilently(0) }, "3",
	})
	ended := widget.NewSlider(0, 10)
	checkReports(t, report{
		"Slider end", func(s say) { ended.SetOnChangeEnded(onFloat(s)) }, func(s say) func() { return ended.AddChangeEndedListener(onFloat(s)) },
		func() { ended.SetValue(3) }, func() { ended.SetValueSilently(0) }, "3",
	})
	onRange := func(s say) func(low, high float64) { return func(l, h float64) { s("%v-%v", l, h) } }
	rs := widget.NewRangeSlider(0, 10)
	checkReports(t, report{
		"RangeSlider", func(s say) { rs.SetOnChanged(onRange(s)) }, func(s say) func() { return rs.AddChangedListener(onRange(s)) },
		func() { rs.SetValues(3, 4) }, func() { rs.SetValuesSilently(0, 9) }, "3-4",
	})
	rsEnded := widget.NewRangeSlider(0, 10)
	checkReports(t, report{
		"RangeSlider end", func(s say) { rsEnded.SetOnChangeEnded(onRange(s)) }, func(s say) func() { return rsEnded.AddChangeEndedListener(onRange(s)) },
		func() { rsEnded.SetValues(3, 4) }, func() { rsEnded.SetValuesSilently(0, 9) }, "3-4",
	})
}

func TestSliders_HoverHandlersAndListeners(t *testing.T) {
	test.NewTempApp(t)
	at := &event.HoverEvent{PointEvent: event.PointEvent{Position: geo.NewPos(100, 5)}}
	var heard []string
	value := func(who string) func(float64) {
		return func(v float64) { heard = append(heard, fmt.Sprintf("%s %.0f", who, v)) }
	}
	end := func(who string) func() { return func() { heard = append(heard, who+" end") } }

	s := widget.NewSlider(0, 10)
	s.Resize(geo.NewSize(200, 30))
	s.SetOnHover(value("handler"))
	s.SetOnHoverEnd(end("handler"))
	remove := s.AddHoverListener(value("a"))
	removeEnd := s.AddHoverEndListener(end("a"))
	s.HoverMoved(at)
	s.HoverOut()
	assert.Equal(t, []string{"handler 5", "a 5", "handler end", "a end"}, heard)
	assert.NotNil(t, s.OnHover())
	assert.NotNil(t, s.OnHoverEnd())

	heard = nil
	s.SetOnHover(nil)
	s.SetOnHoverEnd(nil)
	s.HoverMoved(at)
	s.HoverOut()
	remove()
	removeEnd()
	s.HoverMoved(at)
	s.HoverOut()
	assert.Equal(t, []string{"a 5", "a end"}, heard)

	heard = nil
	r := widget.NewRangeSlider(0, 10)
	r.Resize(geo.NewSize(200, 30))
	r.SetOnHover(value("handler"))
	r.SetOnHoverEnd(end("handler"))
	r.AddHoverListener(value("a"))
	r.AddHoverEndListener(end("a"))
	r.HoverMoved(at)
	r.HoverOut()
	assert.Equal(t, []string{"handler 5", "a 5", "handler end", "a end"}, heard)
	assert.NotNil(t, r.OnHover())
	assert.NotNil(t, r.OnHoverEnd())
}

func TestChip_TappedAndDeleted(t *testing.T) {
	test.NewTempApp(t)
	var heard []string
	say := func(s string) func() { return func() { heard = append(heard, s) } }

	f := widget.NewFilterChip("Pop", func(on bool) { heard = append(heard, fmt.Sprint("selected ", on)) })
	test.Tap(f)
	assert.True(t, f.Selected())
	f.SetOnTapped(say("handler"))
	remove := f.AddTappedListener(say("a"))
	test.Tap(f)
	assert.False(t, f.Selected(), "a handler of the app's leaves the chip a filter chip")
	assert.Equal(t, []string{"selected true", "selected false", "handler", "a"}, heard)

	heard = nil
	remove()
	f.SetSelected(true)
	f.SetSelected(true)
	f.SetSelectedSilently(false)
	assert.Equal(t, []string{"selected true"}, heard)

	heard = nil
	in := widget.NewChip("Pop", nil)
	in.SetStyle(widget.ChipStyleInput)
	in.AddDeletedListener(say("a"))
	plain := in.MinSize()
	in.SetOnDeleted(say("handler"))
	assert.Greater(t, in.MinSize().Width, plain.Width, "there is an X now")
	in.Resize(in.MinSize())
	in.Tapped(&event.PointEvent{Position: geo.NewPos(in.Size().Width-4, 5)})
	assert.Equal(t, []string{"handler", "a"}, heard)
}

func TestValueWidgets_KeepTheirOwnSlices(t *testing.T) {
	test.NewTempApp(t)
	checks, checked := widget.NewCheckGroup(nil, nil), widget.NewCheckGroup(nil, nil)
	radio := widget.NewRadioGroup(nil, nil)
	segments := widget.NewSegmentedButton(nil, nil)
	pick, search := widget.NewSelect(nil, nil), widget.NewSearchSelect(nil, nil)
	chips, selected, excluded := widget.NewChipGroup(nil, true, nil), widget.NewChipGroup(nil, true, nil), widget.NewChipGroup(nil, true, nil)
	for _, w := range []struct {
		name string
		set  func([]string)
		get  func() []string
	}{
		{"CheckGroup.Options", checks.SetOptions, checks.Options},
		{"CheckGroup.Selected", checked.SetSelected, checked.Selected},
		{"RadioGroup.Options", radio.SetOptions, radio.Options},
		{"SegmentedButton.Items", segments.SetItems, segments.Items},
		{"Select.Options", pick.SetOptions, pick.Options},
		{"SearchSelect.Options", search.SetOptions, search.Options},
		{"SearchSelect.Preferred", search.SetPreferred, search.Preferred},
		{"ChipGroup.Options", chips.SetOptions, chips.Options},
		{"ChipGroup.Selected", selected.SetSelected, selected.Selected},
		{"ChipGroup.Excluded", excluded.SetExcluded, excluded.Excluded},
	} {
		t.Run(w.name, func(t *testing.T) {
			given := []string{"a", "b"}
			w.set(given)
			given[0] = "changed"
			w.get()[1] = "changed"
			assert.Equal(t, []string{"a", "b"}, w.get())
		})
	}
}

func TestWheelPicker_KeepsItsOwnItems(t *testing.T) {
	test.NewTempApp(t)
	a, b := widget.NewLabel("a"), widget.NewLabel("b")
	w := widget.NewWheelPicker(nil, nil)
	given := []core.CanvasObject{a, b}
	w.SetItems(given)
	given[0] = nil
	w.Items()[1] = nil
	assert.Equal(t, []core.CanvasObject{a, b}, w.Items())
}

// Checking or unchecking a box says that it isn't partly checked any more, also
// when it had that value underneath.
func TestCheck_SetCheckedEndsPartial(t *testing.T) {
	test.NewTempApp(t)
	n := 0
	c := widget.NewCheck("", func(bool) { n++ })
	c.SetPartial(true)
	assert.Zero(t, n)
	c.SetChecked(false)
	assert.False(t, c.Partial())
	assert.Equal(t, 1, n)
}

func TestChip_AListenerAloneTakesTheTap(t *testing.T) {
	test.NewTempApp(t)
	n := 0
	c := widget.NewChip("Pop", nil)
	remove := c.AddTappedListener(func() { n++ })
	test.Tap(c)
	remove()
	test.Tap(c)
	assert.Equal(t, 1, n)
}

// A handler or listener may keep or sort what it is given.
func TestGroups_HandlersGetTheirOwnCopy(t *testing.T) {
	test.NewTempApp(t)
	var heard []string
	spoil := func(s []string) {
		heard = append(heard, s[0])
		s[0] = "changed"
	}
	g := widget.NewCheckGroup([]string{"a", "b"}, spoil)
	g.AddChangedListener(spoil)
	g.AddChangedListener(spoil)
	g.SetSelected([]string{"b"})
	assert.Equal(t, []string{"b"}, g.Selected())

	c := widget.NewChipGroup([]string{"a", "b"}, true, spoil)
	c.AddChangedListener(spoil)
	c.AddChangedListener(spoil)
	c.SetSelected([]string{"b"})
	assert.Equal(t, []string{"b"}, c.Selected())
	assert.Equal(t, []string{"b", "b", "b", "b", "b", "b"}, heard)
}

func TestCheckGroup_RemoveShows(t *testing.T) {
	test.NewTempApp(t)
	g := widget.NewCheckGroup([]string{"a", "b", "c"}, nil)
	g.SetSelected([]string{"b", "c"})
	test.NewTempWindow(t, container.NewVBox(g)).Canvas().Capture()
	tall := g.MinSize()
	assert.True(t, g.Remove("b"))
	assert.False(t, g.Remove("b"))
	assert.Less(t, g.MinSize().Height, tall.Height)
	assert.Equal(t, []string{"a", "c"}, g.Options())
	assert.Equal(t, []string{"c"}, g.Selected())
}

func TestSearchSelect_ReadOnlyAsksForAFrame(t *testing.T) {
	test.NewTempApp(t)
	s := &drawnSearchSelect{}
	s.ExtendBaseWidget(s)
	w := test.NewTempWindow(t, s)
	w.Canvas().Capture()
	s.draws = 0
	s.SetReadOnly(true)
	test.Frame(w.Canvas())
	assert.NotZero(t, s.draws, "a screen reader is told with the frame")
}

// The boxes used to be compared with the option they had before.
func TestCheckGroup_SetOptionsKeepsTheRightBoxesChecked(t *testing.T) {
	test.NewTempApp(t)
	shown := func(options []string) any {
		g := widget.NewCheckGroup([]string{"a", "b"}, nil)
		g.SetSelected([]string{"b"})
		if options != nil {
			g.SetOptions(options)
		}
		w := test.NewTempWindow(t, g)
		return w.Canvas().Capture()
	}
	g := widget.NewCheckGroup([]string{"b", "a"}, nil)
	g.SetSelected([]string{"b"})
	want := test.NewTempWindow(t, g).Canvas().Capture()
	assert.Equal(t, want, shown([]string{"b", "a"}))
	assert.NotEqual(t, want, shown(nil))
}

func TestSlider_KeepsItsValueInRange(t *testing.T) {
	test.NewTempApp(t)
	s := widget.NewSlider(5, 10)
	assert.Equal(t, 5.0, s.Value())
	s.SetOnChanged(func(float64) { t.Error("a range that moves the value is not reported") })
	s.SetMax(3)
	assert.Equal(t, 3.0, s.Value())
	s.SetMin(0)
	s.SetMax(5)
	s.SetMin(4)
	assert.Equal(t, 4.0, s.Value())
	s.SetMin(0)
	s.SetMax(10.6)
	s.SetValueSilently(10.55)
	assert.Equal(t, 10.6, s.Value(), "the nearest step, 11, is out of the range")
}

// The marks are where the steps are, also in a range that no step ends.
func TestSlider_TickMarksAreAtTheSteps(t *testing.T) {
	test.NewTempApp(t)
	marks := func(max, step float64) (marks []core.CanvasObject, s *widget.Slider) {
		s = widget.NewSlider(0, max)
		s.SetStep(step)
		s.SetShowTickMarks(true)
		s.Resize(geo.NewSize(300, 40))
		for _, o := range test.TempWidgetRenderer(t, s).Objects() {
			if c, ok := o.(*canvas.Circle); ok && geo.Max(c.Size().Width, 3.1) == 3.1 {
				marks = append(marks, o)
			}
		}
		return marks, s
	}
	for _, tt := range []struct {
		max, step float64
		want      int
	}{{10, 3, 4}, {0.3, 0.1, 4}, {1, 2, 1}, {99, 1, 100}, {100, 1, 0}} {
		ticks, s := marks(tt.max, tt.step)
		if !assert.Len(t, ticks, tt.want, "%v by %v", tt.max, tt.step) {
			continue
		}
		for i, tick := range ticks {
			s.SetValueSilently(float64(i) * tt.step)
			assert.InDelta(t, s.CursorPosition().X, tick.Position().X+1.5, 0.01, "mark %d of %v by %v", i, tt.max, tt.step)
		}
	}
}

func TestSlider_ValueIndicatorGoesWhenTurnedOff(t *testing.T) {
	test.NewTempApp(t)
	s := widget.NewSlider(0, 10)
	s.SetShowValueIndicator(true)
	w := test.NewTempWindow(t, s)
	w.Resize(geo.NewSize(200, 100))
	s.Dragged(&event.DragEvent{PointEvent: event.PointEvent{Position: geo.NewPos(100, 10)}})
	assert.NotNil(t, w.Canvas().Overlays().Top())
	s.SetShowValueIndicator(false)
	assert.Nil(t, w.Canvas().Overlays().Top())
}

func TestProgressBar_Range(t *testing.T) {
	test.NewTempApp(t)
	p := widget.NewProgressBar()
	p.SetValue(5)
	assert.Equal(t, 1.0, p.Value(), "no more than there is")
	p.SetMax(10)
	assert.Equal(t, 5.0, p.Value(), "the order of the two doesn't matter")
	assert.Equal(t, "50%", p.AccessibleValue())

	p.SetMin(10)
	assert.Equal(t, "0%", p.AccessibleValue(), "nothing of an empty range is done")
	win := test.NewTempWindow(t, p)
	assert.NotPanics(t, func() { win.Canvas().Capture() })
	for _, o := range test.TempWidgetRenderer(t, p).Objects() {
		assert.False(t, math.IsNaN(float64(o.Size().Width)))
	}

	zero := &widget.ProgressBar{}
	zero.SetValue(0.5)
	assert.Equal(t, "50%", zero.AccessibleValue(), "with no range it goes from 0 to 1")
}

func TestSelect_ChoosingTheSameOptionReports(t *testing.T) {
	test.NewTempApp(t)
	n := 0
	s := widget.NewSelect([]string{"a", "b"}, func(string) { n++ })
	s.SetSelectedSilently("a")
	w := test.NewTempWindow(t, container.NewVBox(s))
	w.Resize(geo.NewSize(200, 200))
	test.Tap(s)
	test.TapCanvas(w.Canvas(), geo.NewPos(30, s.Size().Height+30))
	assert.Nil(t, w.Canvas().Overlays().Top(), "the tap hit an option")
	assert.Equal(t, 1, n)
}

func TestSearchSelect_SetOptionsShowsInTheOpenList(t *testing.T) {
	test.NewTempApp(t)
	s := widget.NewSearchSelect([]string{"alpha"}, nil)
	w := test.NewTempWindow(t, s)
	w.Resize(geo.NewSize(400, 400))
	test.Tap(s)
	before := w.Canvas().Capture()
	s.SetOptions([]string{"beta", "gamma"})
	options := w.Canvas().Capture()
	assert.NotEqual(t, before, options)
	s.SetPreferred([]string{"gamma"})
	assert.NotEqual(t, options, w.Canvas().Capture())
}

func TestBindCheckAndSlider_LeaveTheHandlerAlone(t *testing.T) {
	test.NewTempApp(t)
	n := 0
	on := flow.New(false)
	c := widget.NewCheck("", nil)
	unbind := widget.BindCheck(c, on)
	c.SetOnChanged(func(bool) {
		n++
		assert.Equal(t, c.Checked(), on.Get(), "the value is written first")
	})
	c.SetChecked(true)
	assert.True(t, on.Get())
	unbind()
	c.SetOnChanged(nil)
	c.SetChecked(false)
	assert.True(t, on.Get())
	assert.Equal(t, 1, n)

	level := flow.New(0.0)
	s := widget.NewSlider(0, 10)
	unbind = widget.BindSlider(s, level)
	s.SetOnChanged(func(float64) { n++ })
	s.SetValue(4)
	assert.Equal(t, 4.0, level.Get())
	unbind()
	s.SetValue(6)
	assert.Equal(t, 4.0, level.Get())
	assert.Equal(t, 3, n)
}

func TestValueWidgets_SilentSettersLeaveBoundDataAlone(t *testing.T) {
	test.NewTempApp(t)
	on := binding.NewBool()
	c := widget.NewCheckWithData("", on)
	c.SetCheckedSilently(true)
	got, err := on.Get()
	assert.NoError(t, err)
	assert.False(t, got)

	text := binding.NewString()
	s := widget.NewSelectWithData([]string{"a"}, text)
	s.SetSelectedSilently("a")
	str, err := text.Get()
	assert.NoError(t, err)
	assert.Empty(t, str)
}

func TestRangeSlider_TheFocusRingMovesToTheOtherThumb(t *testing.T) {
	test.NewTempApp(t)
	s := &drawnRangeSlider{}
	s.ExtendBaseWidget(s)
	s.SetMax(10)
	s.SetValuesSilently(3, 6)
	w := test.NewTempWindow(t, s)
	w.Resize(geo.NewSize(200, 60))
	w.Canvas().Focus(s)
	low := w.Canvas().Capture()
	s.TypedKey(&event.KeyEvent{Name: event.KeyUp})
	assert.NotEqual(t, low, w.Canvas().Capture())
	assert.Equal(t, 3.0, s.LowValue(), "only the focus moved")

	s.draws = 0
	s.TypedKey(&event.KeyEvent{Name: event.KeyUp})
	test.Frame(w.Canvas())
	assert.Zero(t, s.draws)
}
