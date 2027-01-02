package widget

import (
	"image/color"
	"slices"

	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	internalapp "github.com/belluikit/bellui/v2/internal/app"
	"github.com/belluikit/bellui/v2/internal/cache"
	internaltheme "github.com/belluikit/bellui/v2/internal/theme"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
)

// ThemeVariantSelection is the variant choice of a [ThemeSelection]: follow
// the system appearance, always light, or always dark.
//
// Since: 1.0
type ThemeVariantSelection int

const (
	// ThemeVariantSystem follows the operating system light/dark appearance,
	// including later changes to it (see [ThemeSelection.Apply]).
	ThemeVariantSystem ThemeVariantSelection = iota
	// ThemeVariantLight always uses the light theme variant.
	ThemeVariantLight
	// ThemeVariantDark always uses the dark theme variant.
	ThemeVariantDark
)

// String returns a stable textual form ("system", "light" or "dark"),
// also used when a selection is stored in Preferences.
func (v ThemeVariantSelection) String() string {
	switch v {
	case ThemeVariantLight:
		return "light"
	case ThemeVariantDark:
		return "dark"
	default:
		return "system"
	}
}

// ThemeSelection is the state of a [ThemeSelector]: a theme variant choice
// and a named primary color (one of [theme.PrimaryColorNames]).
//
// Since: 1.0
type ThemeSelection struct {
	Variant ThemeVariantSelection
	Primary string
}

// Apply re-themes the running app to this selection via its Settings.
// It only affects the current app — nothing is written to the system-wide
// Bellui settings. [ThemeVariantLight] and [ThemeVariantDark] pin the variant:
// later OS appearance changes leave it alone. [ThemeVariantSystem] withdraws
// any pin, so the app follows the operating system appearance live, when the
// app settings implement [bellui.ThemeVariantSettings] (the default app and
// the test app do). Other settings get the operating system appearance at
// call time instead, pinned like an explicit choice.
// The primary color is applied when the app settings implement
// [bellui.PrimaryColorSettings] (the default app and the test app do);
// an empty Primary leaves the current primary color untouched.
func (t ThemeSelection) Apply() {
	a := bellui.CurrentApp()
	if a == nil {
		return
	}
	s := a.Settings()

	if t.Primary != "" {
		if pc, ok := s.(bellui.PrimaryColorSettings); ok {
			pc.SetPrimaryColor(t.Primary)
		}
	}

	switch t.Variant {
	case ThemeVariantLight:
		s.SetThemeVariant(theme.VariantLight)
	case ThemeVariantDark:
		s.SetThemeVariant(theme.VariantDark)
	default:
		if tv, ok := s.(bellui.ThemeVariantSettings); ok {
			tv.ClearThemeVariant()
			return
		}
		// Settings that cannot withdraw a pin get a snapshot of the OS
		// appearance, the behaviour before live following existed.
		s.SetThemeVariant(internalapp.DefaultVariant())
	}
}

const (
	themeSelectionVariantKey = "bellui.themeselector.variant"
	themeSelectionPrimaryKey = "bellui.themeselector.primary"
)

// SaveThemeSelection stores sel in the given preferences, typically an app's
// own Preferences, so the appearance choice follows the app rather than the
// system-wide Bellui settings. Restore it with [LoadThemeSelection].
//
// Since: 1.0
func SaveThemeSelection(sel ThemeSelection, p bellui.Preferences) {
	bellui.SetPref(p, themeSelectionVariantKey, sel.Variant.String())
	bellui.SetPref(p, themeSelectionPrimaryKey, sel.Primary)
}

// LoadThemeSelection restores a selection stored by [SaveThemeSelection].
// The boolean reports whether a stored selection was found; call
// [ThemeSelection.Apply] on the result at startup to restore the appearance.
//
// Since: 1.0
func LoadThemeSelection(p bellui.Preferences) (ThemeSelection, bool) {
	stored := bellui.PrefOr(p, themeSelectionVariantKey, "")
	if stored == "" {
		return ThemeSelection{}, false
	}

	sel := ThemeSelection{Primary: bellui.PrefOr(p, themeSelectionPrimaryKey, "")}
	switch stored {
	case "light":
		sel.Variant = ThemeVariantLight
	case "dark":
		sel.Variant = ThemeVariantDark
	}
	return sel, true
}

// ThemeSelector is a compact appearance picker for app settings pages: a
// System/Light/Dark variant selector above the standard primary color
// swatches. It is callback-driven — a tap changes Selection and calls the
// handler of OnChanged, but nothing is applied or persisted by the widget itself.
// Use [ThemeSelection.Apply] and [SaveThemeSelection] for that.
//
// A disabled ThemeSelector keeps its place in the disabled look: its variant
// selector and swatches take no input, and Tab skips it (#1212).
// [ThemeSelector.SetSelection] still works: it is the app's call.
//
// Since: 1.0
type ThemeSelector struct {
	DisableableWidget

	selection ThemeSelection

	onChanged        func(ThemeSelection)
	changedListeners listen.List[func(ThemeSelection)]

	row focusRow[*themeSwatch]
}

// NewThemeSelector creates a theme selector. The initial selection is the
// system variant with the app's current primary color.
//
// Since: 1.0
func NewThemeSelector(changed func(ThemeSelection)) *ThemeSelector {
	t := &ThemeSelector{onChanged: changed}
	if a := bellui.CurrentApp(); a != nil {
		t.selection.Primary = a.Settings().PrimaryColor()
	}
	if t.selection.Primary == "" {
		t.selection.Primary = theme.ColorBlue
	}
	t.ExtendBaseWidget(t)
	return t
}

// Selection is the choice shown.
//
// Since: 2.0
func (t *ThemeSelector) Selection() ThemeSelection {
	own.Check()
	return t.selection
}

// SetSelection sets the choice shown. It reports the change as the user's own
// does. [ThemeSelector.SetSelectionSilently] doesn't.
//
// Since: 2.0
func (t *ThemeSelector) SetSelection(selection ThemeSelection) {
	if t.setSelection(selection) {
		t.fireChanged()
	}
}

// SetSelectionSilently is SetSelection without a report: no handler or listener is called.
//
// Since: 2.0
func (t *ThemeSelector) SetSelectionSilently(selection ThemeSelection) {
	t.setSelection(selection)
}

func (t *ThemeSelector) setSelection(selection ThemeSelection) (changed bool) {
	own.Check()
	if t.selection == selection {
		return false
	}
	t.selection = selection
	t.stateChanged(tree.Paint)
	return true
}

// OnChanged is the handler [ThemeSelector.SetOnChanged] set, or nil.
//
// Since: 2.0
func (t *ThemeSelector) OnChanged() func(ThemeSelection) {
	own.Check()
	return t.onChanged
}

// SetOnChanged sets the one function to call with the choice when it changes, in
// place of the one it had. It belongs to whoever makes the widget; other code
// uses [ThemeSelector.AddChangedListener].
//
// Since: 2.0
func (t *ThemeSelector) SetOnChanged(changed func(ThemeSelection)) {
	own.Check()
	t.onChanged = changed
}

// AddChangedListener adds a function to call with the choice when it changes,
// after the handler and the listeners added before. The function it returns
// removes it.
//
// Since: 2.0
func (t *ThemeSelector) AddChangedListener(changed func(ThemeSelection)) (remove func()) {
	own.Check()
	return t.changedListeners.Add(changed)
}

// fireChanged tells the handler and then the listeners.
func (t *ThemeSelector) fireChanged() {
	if f := t.onChanged; f != nil {
		f(t.selection)
	}
	t.changedListeners.Each(func(changed func(ThemeSelection)) { changed(t.selection) })
}

// MinSize returns the size that this widget should not shrink below.
func (t *ThemeSelector) MinSize() geo.Size {
	t.ExtendBaseWidget(t)
	return t.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (t *ThemeSelector) HeightForWidth(width float32) float32 {
	t.ExtendBaseWidget(t)
	return t.BaseWidget.HeightForWidth(width)
}

// CreateRenderer returns a new renderer for the theme selector.
func (t *ThemeSelector) CreateRenderer() core.WidgetRenderer {
	t.ExtendBaseWidget(t)

	variants := NewSegmentedButton(
		[]string{lang.L("System"), lang.L("Light"), lang.L("Dark")},
		func(index int) { t.setVariant(ThemeVariantSelection(index)) },
	)
	variants.selected = int(t.selection.Variant)
	if t.Disabled() {
		variants.Disable()
	}

	names := theme.PrimaryColorNames()
	swatches := make([]*themeSwatch, len(names))
	t.row.Shown = func() []*themeSwatch { return swatches }
	t.row.Chosen = func() (*themeSwatch, bool) {
		return itemAt(swatches, slices.Index(names, t.selection.Primary))
	}
	objects := make([]core.CanvasObject, len(names))
	for i, name := range names {
		s := &themeSwatch{name: name, owner: t}
		s.RowFocus = navFocus(&t.row, s, func() { s.pick(nil) })
		s.ExtendBaseWidget(s)
		swatches[i] = s
		objects[i] = s
	}
	row := bellui.NewContainer(layout.NewGridLayout(len(objects)), objects...)
	content := bellui.NewContainer(layout.NewVBoxLayout(), variants, row)

	return &themeSelectorRenderer{selector: t, variants: variants, swatches: swatches, content: content}
}

func (t *ThemeSelector) setVariant(v ThemeVariantSelection) {
	if t.Disabled() {
		return
	}
	t.SetSelection(ThemeSelection{Variant: v, Primary: t.selection.Primary})
}

func (t *ThemeSelector) setPrimary(name string) {
	if t.Disabled() {
		return
	}
	t.SetSelection(ThemeSelection{Variant: t.selection.Variant, Primary: name})
}

type themeSelectorRenderer struct {
	selector *ThemeSelector
	variants *SegmentedButton
	swatches []*themeSwatch
	content  *bellui.Container
}

func (r *themeSelectorRenderer) Layout(size geo.Size) {
	r.content.Resize(size)
}

func (r *themeSelectorRenderer) MinSize() geo.Size {
	return r.content.MinSize()
}

func (r *themeSelectorRenderer) Objects() []core.CanvasObject {
	return []core.CanvasObject{r.content}
}

func (r *themeSelectorRenderer) Refresh() {
	// The variant selector is a SegmentedButton of the selector's own, so it
	// follows the selector's disabled state: Tab then skips it (#1212).
	if r.selector.Disabled() {
		r.variants.Disable()
	} else {
		r.variants.Enable()
	}
	if v := int(r.selector.selection.Variant); v != r.variants.selected {
		r.variants.selected = v
		r.variants.Refresh()
	}
	for _, s := range r.swatches {
		s.Refresh()
	}
}

func (r *themeSelectorRenderer) Destroy() {
}

// themeSwatch is a single tappable primary color dot with a selected ring.
type themeSwatch struct {
	BaseWidget
	pressTarget
	widget.RowFocus[*themeSwatch]
	name  string
	owner *ThemeSelector
}

var (
	_ event.Tappable          = (*themeSwatch)(nil)
	_ core.Accessible         = (*themeSwatch)(nil)
	_ core.AccessibleStateful = (*themeSwatch)(nil)
)

// AccessibleRole returns [core.RoleRadioButton]: one of the colors is the chosen one.
func (s *themeSwatch) AccessibleRole() core.AccessibleRole { return core.RoleRadioButton }

// AccessibleLabel returns the primary color name this swatch selects.
func (s *themeSwatch) AccessibleLabel() string { return s.name }

// AccessibleState reports whether the color is the chosen one, and the swatch
// disabled while its selector is: the swatch is not itself Disableable (#1212).
func (s *themeSwatch) AccessibleState() (state core.AccessibleState) {
	if s.chosen() {
		state |= core.StateChecked
	}
	if s.owner.Disabled() {
		state |= core.StateDisabled
	}
	return state
}

// chosen reports whether the swatch's color is the selected primary color.
func (s *themeSwatch) chosen() bool { return s.owner.selection.Primary == s.name }

// Tapped makes this swatch's color the selected primary color, unless the
// selector is disabled.
func (s *themeSwatch) Tapped(ev *event.PointEvent) {
	dropFocus(s)
	s.pick(ev)
}

// pick does what a tap does. ev is nil for a press that is not a tap.
func (s *themeSwatch) pick(ev *event.PointEvent) {
	if s.owner.Disabled() {
		return
	}
	widget.TapPress(&s.pressTarget, ev)
	s.owner.setPrimary(s.name)
}

// HoverIn does nothing: the swatch is Hoverable for HoverOut.
func (s *themeSwatch) HoverIn(*event.HoverEvent) {}

// HoverMoved does nothing.
func (s *themeSwatch) HoverMoved(*event.HoverEvent) {}

// HoverOut ends a press the pointer took off the swatch: it gets no MouseUp
// for a release elsewhere.
func (s *themeSwatch) HoverOut() {
	widget.CancelPress(&s.pressTarget)
}

// pressShape is the circle of the swatch's selection ring (#1091).
func (s *themeSwatch) pressShape() (widget.PressShape, bool) {
	r, ok := cache.Renderer(s).(*themeSwatchRenderer)
	if !ok || s.owner.Disabled() {
		return widget.PressShape{}, false
	}
	return controlPressShape(s.Theme(), r.ring, false), true
}

// CreateRenderer returns a new renderer for the swatch.
func (s *themeSwatch) CreateRenderer() core.WidgetRenderer {
	dot := &canvas.Circle{}
	ring := bellui.With(canvas.NewCircle(color.Transparent), func(c *canvas.Circle) {
		c.SetStrokeWidth(2)
	})

	r := &themeSwatchRenderer{swatch: s, dot: dot, ring: ring, ripple: widget.AttachPress(&s.pressTarget, s.pressShape)}
	r.Refresh()
	return r
}

type themeSwatchRenderer struct {
	swatch    *themeSwatch
	dot, ring *canvas.Circle
	ripple    *canvas.Ripple
}

func (r *themeSwatchRenderer) MinSize() geo.Size {
	d := r.swatch.Theme().Size(theme.SizeNameIconButtonSize) * 0.8
	return geo.NewSize(d, d)
}

func (r *themeSwatchRenderer) Layout(size geo.Size) {
	outer := size.Width
	if size.Height < outer {
		outer = size.Height
	}
	r.ring.Move(geo.NewPos((size.Width-outer)/2, (size.Height-outer)/2))
	r.ring.Resize(geo.NewSize(outer, outer))

	dot := outer - 12
	if dot < 8 {
		dot = 8
	}
	r.dot.Move(geo.NewPos((size.Width-dot)/2, (size.Height-dot)/2))
	r.dot.Resize(geo.NewSize(dot, dot))
}

func (r *themeSwatchRenderer) Objects() []core.CanvasObject {
	return []core.CanvasObject{r.ripple, r.ring, r.dot}
}

func (r *themeSwatchRenderer) Refresh() {
	c := internaltheme.PrimaryColorNamed(r.swatch.name)
	if r.swatch.owner.Disabled() {
		// The swatch is its colour, so the disabled look keeps the hue at
		// MD3's disabled content opacity, 38%, rather than greying every
		// swatch alike (#1212).
		c = disabledSwatchColor(c)
	}
	r.dot.SetFillColor(c)
	if r.swatch.chosen() {
		r.ring.SetStrokeColor(c)
	} else {
		r.ring.SetStrokeColor(color.Transparent)
	}
	if r.swatch.HasFocus {
		th, v := r.swatch.Theme(), bellui.CurrentApp().Settings().ThemeVariant()
		r.ring.SetFillColor(theme.StateLayerFocus(th.Color(theme.ColorNameOnSurface, v)))
	} else {
		r.ring.SetFillColor(color.Transparent)
	}
	r.dot.Refresh()
	r.ring.Refresh()
}

func (r *themeSwatchRenderer) Destroy() {
}

// disabledSwatchColor is c at the 38% opacity of MD3's disabled content.
func disabledSwatchColor(c color.Color) color.Color {
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	n.A = uint8(float32(n.A)*0.38 + 0.5)
	return n
}
