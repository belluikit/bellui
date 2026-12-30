package widget_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// These count how often they are brought up to date, like drawnButton.
type (
	drawnDatePicker struct {
		widget.DatePicker
		draws int
	}
	drawnTimePicker struct {
		widget.TimePicker
		draws int
	}
	drawnDateTimePicker struct {
		widget.DateTimePicker
		draws int
	}
	drawnThemeSelector struct {
		widget.ThemeSelector
		draws int
	}
	drawnFontPicker struct {
		widget.FontPicker
		draws int
	}
)

func (w *drawnDatePicker) SyncState()     { w.draws++ }
func (w *drawnTimePicker) SyncState()     { w.draws++ }
func (w *drawnDateTimePicker) SyncState() { w.draws++ }
func (w *drawnThemeSelector) SyncState()  { w.draws++ }
func (w *drawnFontPicker) SyncState()     { w.draws++ }

var (
	pickerSize = geo.NewSize(420, 520)
	june       = time.Date(2026, time.June, 10, 9, 30, 0, 0, time.UTC)
	other      = time.Date(2027, time.March, 3, 15, 45, 0, 0, time.UTC)
)

func TestDatePicker_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnDatePicker
	checkSettersIn(t, pickerSize, filling[W], []setterCase[W]{
		{"Selected", func(d W) { d.SetSelected(other) }, func(d W) any { return d.Selected() }, other},
		{"SelectedSameMonth", func(d W) { d.SetSelected(june.AddDate(0, 0, 3)) }, func(d W) any { return d.Selected() }, june.AddDate(0, 0, 3)},
		{"SelectedSilently", func(d W) { d.SetSelectedSilently(other) }, func(d W) any { return d.Selected() }, other},
		{"Min", func(d W) { d.SetMin(june) }, func(d W) any { return d.Min() }, june},
		{"Max", func(d W) { d.SetMax(june) }, func(d W) any { return d.Max() }, june},
	}, func() W {
		d := &drawnDatePicker{}
		d.ExtendBaseWidget(d)
		d.SetSelectedSilently(june)
		return d
	}, func(d W) *int { return &d.draws })
}

func TestTimePicker_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnTimePicker
	at := func(p W) any { return [2]int{p.Hour(), p.Minute()} }
	checkSettersIn(t, pickerSize, filling[W], []setterCase[W]{
		{"Time", func(p W) { p.SetTime(15, 45) }, at, [2]int{15, 45}},
		{"Minute", func(p W) { p.SetTime(9, 45) }, at, [2]int{9, 45}},
		{"TimeSilently", func(p W) { p.SetTimeSilently(15, 45) }, at, [2]int{15, 45}},
		{"TooLate", func(p W) { p.SetTime(24, 60) }, at, [2]int{23, 59}},
		{"TooEarly", func(p W) { p.SetTime(-1, -5) }, at, [2]int{0, 0}},
		{"Use24Hour", func(p W) { p.SetUse24Hour(true) }, func(p W) any { return p.Use24Hour() }, true},
	}, func() W {
		p := &drawnTimePicker{}
		p.ExtendBaseWidget(p)
		p.SetTimeSilently(9, 30)
		return p
	}, func(p W) *int { return &p.draws })
	p := widget.NewTimePicker(30, -1, false, nil)
	assert.Equal(t, 23, p.Hour())
	assert.Equal(t, 0, p.Minute())
}

func TestDateTimePicker_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnDateTimePicker
	make := func() W {
		d := &drawnDateTimePicker{}
		d.ExtendBaseWidget(d)
		d.SetSelectedSilently(june)
		return d
	}
	checkSettersIn(t, pickerSize, filling[W], []setterCase[W]{
		{"Selected", func(d W) { d.SetSelected(other) }, func(d W) any { return d.Selected() }, other},
		{"SelectedSilently", func(d W) { d.SetSelectedSilently(other) }, func(d W) any { return d.Selected() }, other},
		{"Min", func(d W) { d.SetMin(june) }, func(d W) any { return d.Min() }, june},
		{"Max", func(d W) { d.SetMax(june) }, func(d W) any { return d.Max() }, june},
	}, make, func(d W) *int { return &d.draws })
	// These show on the second page.
	checkSettersIn(t, pickerSize, filling[W], []setterCase[W]{
		{"Time", func(d W) { d.SetSelected(other) }, func(d W) any { return d.Selected() }, other},
		{"Use24Hour", func(d W) { d.SetUse24Hour(true) }, func(d W) any { return d.Use24Hour() }, true},
	}, func() W {
		d := make()
		w := test.NewTempWindow(t, container.NewStack(d))
		w.Resize(pickerSize)
		test.Frame(w.Canvas())
		test.TapCanvas(w.Canvas(), geo.NewPos(240, 25))
		// It leaves the window, and stays on that page.
		w.SetContent(widget.NewLabel(""))
		test.Frame(w.Canvas())
		return d
	}, func(d W) *int { return &d.draws })
}

func TestThemeSelector_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnThemeSelector
	dark := widget.ThemeSelection{Variant: widget.ThemeVariantDark}
	color := widget.ThemeSelection{Primary: theme.PrimaryColorNames()[1]}
	checkSettersIn(t, pickerSize, filling[W], []setterCase[W]{
		{"Variant", func(s W) { s.SetSelection(dark) }, func(s W) any { return s.Selection() }, dark},
		{"Primary", func(s W) { s.SetSelection(color) }, func(s W) any { return s.Selection() }, color},
		{"SelectionSilently", func(s W) { s.SetSelectionSilently(dark) }, func(s W) any { return s.Selection() }, dark},
	}, func() W {
		s := &drawnThemeSelector{}
		s.ExtendBaseWidget(s)
		return s
	}, func(s W) *int { return &s.draws })
}

func TestFontPicker_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnFontPicker
	big := widget.FontPickerConfig{Family: "B", Size: 30, Bold: true}
	names := func(p W) any {
		var got []string
		for _, f := range p.Families() {
			got = append(got, f.Name)
		}
		return got
	}
	checkSettersIn(t, pickerSize, filling[W], []setterCase[W]{
		{"Config", func(p W) { p.SetConfig(big) }, func(p W) any { return p.Config() }, big},
		{"ConfigSilently", func(p W) { p.SetConfigSilently(big) }, func(p W) any { return p.Config() }, big},
		{"NoSize", func(p W) { p.SetConfig(widget.FontPickerConfig{Family: "B"}) }, func(p W) any { return p.Config().Size }, 14.0},
		{"HugeSize", func(p W) { p.SetConfig(widget.FontPickerConfig{Size: 900}) }, func(p W) any { return p.Config().Size }, 200.0},
		{"Families", func(p W) { p.SetFamilies([]widget.FontFamily{{Name: "A", Resource: theme.DefaultTextMonospaceFont()}}) }, names, []string{"A"}},
	}, func() W {
		p := &drawnFontPicker{}
		p.ExtendBaseWidget(p)
		p.SetFamilies([]widget.FontFamily{{Name: "A", Resource: theme.DefaultTextFont()}, {Name: "B", Resource: theme.DefaultTextBoldFont()}})
		p.SetConfigSilently(widget.FontPickerConfig{Family: "A", Size: 14})
		return p
	}, func(p W) *int { return &p.draws })
}

func TestFontPicker_FamiliesAreCopied(t *testing.T) {
	test.NewTempApp(t)
	given := []widget.FontFamily{{Name: "A"}}
	p := widget.NewFontPicker(widget.FontPickerConfig{}, given, nil)
	given[0].Name = "x"
	p.Families()[0].Name = "y"
	assert.Equal(t, "A", p.Families()[0].Name)
	given[0].Name = "B"
	p.SetFamilies(given)
	given[0].Name = "z"
	assert.Equal(t, "B", p.Families()[0].Name)
}

func TestPickers_Reports(t *testing.T) {
	test.NewTempApp(t)
	moment := func(as func(string, ...any)) func(time.Time) {
		return func(at time.Time) { as("%s", at.Format("2006-01-02 15:04")) }
	}

	d := widget.NewDatePicker(june, nil)
	checkReports(t, report{
		name:    "DatePicker",
		handler: func(as func(string, ...any)) { d.SetOnChanged(moment(as)) },
		listen:  func(as func(string, ...any)) func() { return d.AddChangedListener(moment(as)) },
		cause:   func() { d.SetSelected(other) },
		silent:  func() { d.SetSelectedSilently(june) },
		want:    "2027-03-03 15:45",
	})
	dt := widget.NewDateTimePicker(june, true, nil)
	checkReports(t, report{
		name:    "DateTimePicker",
		handler: func(as func(string, ...any)) { dt.SetOnChanged(moment(as)) },
		listen:  func(as func(string, ...any)) func() { return dt.AddChangedListener(moment(as)) },
		cause:   func() { dt.SetSelected(other) },
		silent:  func() { dt.SetSelectedSilently(june) },
		want:    "2027-03-03 15:45",
	})
	p := widget.NewTimePicker(9, 30, true, nil)
	clock := func(as func(string, ...any)) func(int, int) { return func(h, m int) { as("%d:%d", h, m) } }
	checkReports(t, report{
		name:    "TimePicker",
		handler: func(as func(string, ...any)) { p.SetOnChanged(clock(as)) },
		listen:  func(as func(string, ...any)) func() { return p.AddChangedListener(clock(as)) },
		cause:   func() { p.SetTime(15, 45) },
		silent:  func() { p.SetTimeSilently(9, 30) },
		want:    "15:45",
	})
	s := widget.NewThemeSelector(nil)
	choice := func(as func(string, ...any)) func(widget.ThemeSelection) {
		return func(c widget.ThemeSelection) { as("%q", c.Primary) }
	}
	checkReports(t, report{
		name:    "ThemeSelector",
		handler: func(as func(string, ...any)) { s.SetOnChanged(choice(as)) },
		listen:  func(as func(string, ...any)) func() { return s.AddChangedListener(choice(as)) },
		cause:   func() { s.SetSelection(widget.ThemeSelection{Primary: "red"}) },
		silent:  func() { s.SetSelectionSilently(widget.ThemeSelection{}) },
		want:    `"red"`,
	})
	f := widget.NewFontPicker(widget.FontPickerConfig{Size: 14}, []widget.FontFamily{{Name: "A"}}, nil)
	font := func(as func(string, ...any)) func(widget.FontPickerConfig) {
		return func(c widget.FontPickerConfig) { as("%s %v", c.Family, c.Size) }
	}
	checkReports(t, report{
		name:    "FontPicker",
		handler: func(as func(string, ...any)) { f.SetOnChanged(font(as)) },
		listen:  func(as func(string, ...any)) func() { return f.AddChangedListener(font(as)) },
		cause:   func() { f.SetConfig(widget.FontPickerConfig{Family: "A", Size: 20}) },
		silent:  func() { f.SetConfigSilently(widget.FontPickerConfig{Size: 14}) },
		want:    "A 20",
	})
}

// The user's own picks reach the listeners too.
func TestPickers_UserPicksReport(t *testing.T) {
	test.NewTempApp(t)
	key := func(name event.KeyName) *event.KeyEvent { return &event.KeyEvent{Name: name} }
	var heard []string

	d := widget.NewDatePicker(june, nil)
	d.AddChangedListener(func(at time.Time) { heard = append(heard, at.Format("01-02")) })
	d.FocusGained()
	d.TypedKey(key(event.KeyRight))
	d.TypedKey(key(event.KeyReturn))
	assert.Equal(t, []string{"06-11"}, heard)

	heard = nil
	p := widget.NewTimePicker(9, 30, true, nil)
	p.AddChangedListener(func(h, m int) { heard = append(heard, fmt.Sprint(h, ":", m)) })
	p.FocusGained()
	p.TypedKey(key(event.KeyUp))
	assert.Equal(t, []string{"10:30"}, heard)
}
