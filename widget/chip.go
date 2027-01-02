package widget

import (
	"image/color"

	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/theme"
)

// ChipStyle determines the type of chip.
type ChipStyle int

const (
	ChipStyleAssist     ChipStyle = iota // Outlined, icon+label
	ChipStyleFilter                      // Selectable; when selected, secondary-container fill and a leading check mark
	ChipStyleInput                       // Label + delete button
	ChipStyleSuggestion                  // Outlined, label only
)

var (
	_ event.Tappable          = (*Chip)(nil)
	_ event.Hoverable         = (*Chip)(nil)
	_ event.Activatable       = (*Chip)(nil)
	_ core.Accessible         = (*Chip)(nil)
	_ core.AccessibleStateful = (*Chip)(nil)
	_ core.Disableable        = (*Chip)(nil)
)

// AccessibleRole returns [core.RoleCheckbox] for a filter chip, or
// [core.RoleRadioButton] for one in a [ChipGroup] where only one can be selected,
// as screen readers don't say it when a button under them is selected (#2022). Any
// other chip is a [core.RoleButton].
func (c *Chip) AccessibleRole() core.AccessibleRole {
	switch {
	case c.style != ChipStyleFilter:
		return core.RoleButton
	case c.oneOf:
		return core.RoleRadioButton
	default:
		return core.RoleCheckbox
	}
}

// AccessibleLabel returns the chip text. An excluded chip in a ChipGroup
// adds that it is excluded ("Rock, excluded"): core.AccessibleState has no
// state for it, and the label is what every screen reader reads (#1383).
func (c *Chip) AccessibleLabel() string {
	if c.isExcluded() {
		return lang.LocalizeKey("chip.excluded", "{Label}, excluded", map[string]any{"Label": c.text})
	}
	return c.text
}

// AccessibleState reports a selected filter chip as checked, so a screen
// reader can tell it from an unselected one (#1348). The tree adds the
// disabled state itself.
func (c *Chip) AccessibleState() core.AccessibleState {
	if c.style == ChipStyleFilter && c.selected {
		return core.StateChecked
	}
	return 0
}

// isExcluded reports whether the chip shows the excluded state: a filter
// chip a ChipGroup has excluded, and not selected.
func (c *Chip) isExcluded() bool {
	return c.style == ChipStyleFilter && c.excluded && !c.selected
}

// Chip is a compact MD3 element for selections, filters, or actions.
//
// Tab reaches it and Space does what a tap does. Delete and Backspace press the X of
// an input chip. A chip that does nothing for a tap is passed over.
//
// A disabled chip keeps its place in the disabled look and takes no tap, on
// the chip or on its delete X, and shows no hover or pressed state (#1212).
type Chip struct {
	DisableableWidget
	text     string
	icon     bellui.Resource
	style    ChipStyle
	selected bool // for filter chips

	// tapHook is what a tap does for Bellui itself: it selects a chip of
	// NewFilterChip and tells a ChipGroup of a tap on one of its chips. It is not
	// the app's handler, and runs before it.
	tapHook          func()
	onTapped         func()
	tappedListeners  listen.List[func()]
	onDeleted        func()
	deletedListeners listen.List[func()]
	// onSelected is the function given to NewFilterChip.
	onSelected func(bool)

	spaceKey
	// row is the group of chips this one is in, or nil.
	row *focusRow[*Chip]

	pressTarget
	deletePress internalWidget.PressTarget // the delete X's own, on an input chip

	hovered bool
	// excluded is set by an excludable ChipGroup for an option it excludes
	// (#1383).
	excluded bool
	// oneOf is set by a ChipGroup where only one option can be selected.
	oneOf bool
}

// NewChip creates an assist/suggestion chip.
func NewChip(text string, tapped func()) *Chip {
	c := &Chip{text: text, onTapped: tapped}
	c.ExtendBaseWidget(c)
	return c
}

// NewFilterChip creates a filter chip that a tap selects, or deselects. It calls
// changed, which may be nil, with whether the chip is selected.
func NewFilterChip(text string, changed func(bool)) *Chip {
	c := &Chip{text: text, style: ChipStyleFilter, onSelected: changed}
	c.tapHook = func() { c.SetSelected(!c.selected) }
	c.ExtendBaseWidget(c)
	return c
}

// Text is the chip's label.
//
// Since: 2.0
func (c *Chip) Text() string {
	own.Check()
	return c.text
}

// SetText sets the chip's label.
//
// Since: 2.0
func (c *Chip) SetText(text string) {
	own.Check()
	if c.text == text {
		return
	}
	c.text = text
	c.stateChanged(tree.Layout)
}

// Icon is the icon before the label, or nil.
//
// Since: 2.0
func (c *Chip) Icon() bellui.Resource {
	own.Check()
	return c.icon
}

// SetIcon puts an icon before the label, or takes it away with nil. The check
// mark of a selected filter chip takes its place.
//
// Since: 2.0
func (c *Chip) SetIcon(icon bellui.Resource) {
	own.Check()
	if sameResource(c.icon, icon) {
		return
	}
	c.icon = icon
	c.stateChanged(tree.Layout)
}

// Style is the kind of chip this is.
//
// Since: 2.0
func (c *Chip) Style() ChipStyle {
	own.Check()
	return c.style
}

// SetStyle sets the kind of chip this is. It changes what the chip looks like,
// and not what a tap does: only a chip of [NewFilterChip] is selected by one.
//
// Since: 2.0
func (c *Chip) SetStyle(style ChipStyle) {
	own.Check()
	if c.style == style {
		return
	}
	c.style = style
	c.stateChanged(tree.Layout)
}

// Selected is whether a filter chip is selected. The other styles don't show it.
//
// Since: 2.0
func (c *Chip) Selected() bool {
	own.Check()
	return c.selected
}

// SetSelected selects a filter chip, or deselects it, and calls the function given
// to [NewFilterChip], as a tap does. [Chip.SetSelectedSilently] doesn't call it.
//
// Since: 2.0
func (c *Chip) SetSelected(selected bool) {
	if c.setSelected(selected) && c.onSelected != nil {
		c.onSelected(selected)
	}
}

// SetSelectedSilently is SetSelected without a report: no function is called.
//
// Since: 2.0
func (c *Chip) SetSelectedSilently(selected bool) {
	c.setSelected(selected)
}

func (c *Chip) setSelected(selected bool) (changed bool) {
	own.Check()
	if c.selected == selected {
		return false
	}
	c.selected = selected
	c.stateChanged(tree.Layout) // for the check mark
	return true
}

// OnTapped is the handler [Chip.SetOnTapped] set, or nil.
//
// Since: 2.0
func (c *Chip) OnTapped() func() {
	own.Check()
	return c.onTapped
}

// SetOnTapped sets the one function to call when the chip is tapped, in place of
// the one it had. It belongs to whoever makes the widget; other code uses
// [Chip.AddTappedListener]. A tap still selects a chip of [NewFilterChip], before
// this is called.
//
// Since: 2.0
func (c *Chip) SetOnTapped(tapped func()) {
	own.Check()
	c.onTapped = tapped
}

// AddTappedListener adds a function to call when the chip is tapped, after the
// handler and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (c *Chip) AddTappedListener(tapped func()) (remove func()) {
	own.Check()
	return c.tappedListeners.Add(tapped)
}

// OnDeleted is the handler [Chip.SetOnDeleted] set, or nil.
//
// Since: 2.0
func (c *Chip) OnDeleted() func() {
	own.Check()
	return c.onDeleted
}

// SetOnDeleted sets the one function to call when the X of an input chip is
// tapped, in place of the one it had. It belongs to whoever makes the widget;
// other code uses [Chip.AddDeletedListener]. The X is there while the chip has
// this handler, so nil takes it away. A listener alone doesn't show it.
//
// Since: 2.0
func (c *Chip) SetOnDeleted(deleted func()) {
	own.Check()
	shown := c.onDeleted != nil
	c.onDeleted = deleted
	if shown != (deleted != nil) {
		c.stateChanged(tree.Layout)
	}
}

// AddDeletedListener adds a function to call when the X of an input chip is
// tapped, after the handler and the listeners added before. The function it
// returns removes it.
//
// Since: 2.0
func (c *Chip) AddDeletedListener(deleted func()) (remove func()) {
	own.Check()
	return c.deletedListeners.Add(deleted)
}

// Tapped is called for a tap on the chip, or on the X of an input chip. It does
// nothing while the chip is disabled.
func (c *Chip) Tapped(e *event.PointEvent) {
	if !c.NotFocusable() {
		dropFocus(c.super())
	}
	if c.Disabled() {
		return
	}
	// On an input chip a tap landing on the trailing delete (X) button fires
	// a deletion rather than a tap; otherwise the X would be inert (pre-rebrand tracker #291).
	if c.hasDelete() && e != nil && c.inDeleteRegion(e.Position.X) {
		c.delete()
		return
	}
	c.activate(e)
}

// delete presses the X of an input chip.
func (c *Chip) delete() {
	internalWidget.TapPress(&c.deletePress, nil)
	c.onDeleted()
	c.deletedListeners.Each(func(deleted func()) { deleted() })
}

// activate shows a press on the chip and does what a tap on it does. e is nil for a
// press of a key.
func (c *Chip) activate(e *event.PointEvent) {
	if c.takesTap() {
		internalWidget.TapPress(&c.pressTarget, e)
		c.fireTapped()
	}
}

// FocusGained is called when the chip gains the keyboard focus.
//
// Since: 2.0
func (c *Chip) FocusGained() {
	if c.row != nil {
		c.row.Gained(c)
	}
	c.focused = true
	c.Refresh()
}

// FocusLost is called when the chip loses the keyboard focus.
//
// Since: 2.0
func (c *Chip) FocusLost() {
	if c.row != nil {
		c.row.Lost(c)
	}
	c.focused = false
	c.Refresh()
}

// TypedKey does what a tap does on Space, and presses the X of an input chip on
// Delete and Backspace. The chip keeps the focus. In a [ChipGroup] the arrow keys,
// Home and End move the focus between the chips.
//
// Since: 2.0
func (c *Chip) TypedKey(ev *event.KeyEvent) {
	if c.Disabled() {
		return
	}
	switch ev.Name {
	case event.KeySpace:
		c.activate(nil)
	case event.KeyDelete, event.KeyBackspace:
		if c.hasDelete() {
			c.delete()
		}
	default:
		if c.row != nil {
			c.row.TypedKey(c, ev.Name)
		}
	}
}

// NotFocusable reports whether the chip takes no keyboard focus, as one that only
// shows a text.
//
// Since: 2.0
func (c *Chip) NotFocusable() bool { return !c.takesTap() && !c.hasDelete() }

// SkippedByTab reports whether Tab passes the chip although it can have the keyboard
// focus: a [ChipGroup] is one stop, and the arrow keys move the focus to its other
// chips.
//
// Since: 2.0
func (c *Chip) SkippedByTab() bool { return c.row != nil && c.row.Skips(c) }

// takesTap reports whether a tap does anything.
func (c *Chip) takesTap() bool {
	return c.tapHook != nil || c.onTapped != nil || !c.tappedListeners.Empty()
}

// fireTapped does what a tap does for Bellui, then tells the handler and the
// listeners.
func (c *Chip) fireTapped() {
	if c.tapHook != nil {
		c.tapHook()
	}
	if c.onTapped != nil {
		c.onTapped()
	}
	c.tappedListeners.Each(func(tapped func()) { tapped() })
}

// hasDelete reports whether the chip shows a delete X.
func (c *Chip) hasDelete() bool { return c.style == ChipStyleInput && c.onDeleted != nil }

// TouchDown shows the pressed state of the chip, or of its delete X for a
// touch on the X (#1091).
func (c *Chip) TouchDown(ev *mobile.TouchEvent) {
	if c.hasDelete() && c.inDeleteRegion(ev.Position.X) {
		c.deletePress.TouchDown(ev)
		return
	}
	c.pressTarget.TouchDown(ev)
}

// TouchUp ends the pressed state.
func (c *Chip) TouchUp(ev *mobile.TouchEvent) {
	c.deletePress.TouchUp(ev)
	c.pressTarget.TouchUp(ev)
}

// TouchCancel ends the pressed state with no feedback left.
func (c *Chip) TouchCancel(ev *mobile.TouchEvent) {
	c.deletePress.TouchCancel(ev)
	c.pressTarget.TouchCancel(ev)
}

// MouseDown shows the pressed state of the chip, or of its delete X for a
// press on the X.
func (c *Chip) MouseDown(ev *desktop.MouseEvent) {
	if c.hasDelete() && c.inDeleteRegion(ev.Position.X) {
		c.deletePress.MouseDown(ev)
		return
	}
	c.pressTarget.MouseDown(ev)
}

// MouseUp ends the pressed state.
func (c *Chip) MouseUp(ev *desktop.MouseEvent) {
	c.deletePress.MouseUp(ev)
	c.pressTarget.MouseUp(ev)
}

// pressShape is the whole chip, in its label's colour, while a tap does anything
// and it is enabled.
func (c *Chip) pressShape() (internalWidget.PressShape, bool) {
	if !c.takesTap() || c.Disabled() {
		return internalWidget.PressShape{}, false
	}
	th := c.Theme()
	content := theme.ColorNameOnSurface
	switch {
	case c.style == ChipStyleFilter && c.selected:
		content = theme.ColorNameOnSecondaryContainer
	case c.isExcluded():
		content = theme.ColorNameError
	}
	return internalWidget.PressShape{
		Size:         c.Size(),
		CornerRadius: th.Size(theme.SizeNameShapeSmall),
		Content:      th.Color(content, bellui.CurrentApp().Settings().ThemeVariant()),
	}, true
}

// deletePressShape is a circle around the delete X, as for an icon button.
func (c *Chip) deletePressShape() (internalWidget.PressShape, bool) {
	if c.Disabled() {
		return internalWidget.PressShape{}, false
	}
	r, ok := cache.Renderer(c.super()).(*chipRenderer)
	if !ok || r.deleteBtn == nil {
		return internalWidget.PressShape{}, false
	}
	th := c.Theme()
	x := r.deleteBtn.Size()
	d := geo.Min(c.Size().Height, x.Width+12)
	centre := r.deleteBtn.Position().Add(geo.NewPos(x.Width/2, x.Height/2))
	return internalWidget.PressShape{
		Pos:          centre.SubtractXY(d/2, d/2),
		Size:         geo.NewSquareSize(d),
		CornerRadius: d / 2,
		Content:      th.Color(theme.ColorNameOnSurfaceVariant, bellui.CurrentApp().Settings().ThemeVariant()),
		FromCenter:   true,
	}, true
}

// inDeleteRegion reports whether x falls on the delete button, which sits on
// the trailing edge of the chip (mirrored to the leading edge under RTL).
func (c *Chip) inDeleteRegion(x float32) bool {
	iconSz := c.Theme().Size(theme.SizeNameIconSize) * 0.75
	region := iconSz + 12 // button width plus surrounding padding
	if isRTLAt(c.super()) {
		return x < region
	}
	return x > c.Size().Width-region
}

// HoverIn shows the hover state layer, unless the chip is disabled.
func (c *Chip) HoverIn(*event.HoverEvent) {
	if c.Disabled() {
		return
	}
	c.hovered = true
	c.Refresh()
}

// HoverMoved does nothing.
func (c *Chip) HoverMoved(*event.HoverEvent) {}

// HoverOut ends the hover state and any press the pointer took off the chip.
// It runs while disabled too, so a chip disabled under the pointer does not
// show a hover when it is enabled again.
func (c *Chip) HoverOut() {
	internalWidget.CancelPress(&c.deletePress)
	internalWidget.CancelPress(&c.pressTarget)
	c.hovered = false
	c.Refresh()
}

// Disable makes the chip inert: no tap on it or on its delete X, no hover or
// pressed state, and the disabled look (#1212).
func (c *Chip) Disable() {
	internalWidget.CancelPress(&c.deletePress)
	internalWidget.CancelPress(&c.pressTarget)
	c.hovered = false
	c.DisableableWidget.Disable()
}

func (c *Chip) MinSize() geo.Size {
	c.ExtendBaseWidget(c)
	return c.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (c *Chip) HeightForWidth(width float32) float32 {
	c.ExtendBaseWidget(c)
	return c.BaseWidget.HeightForWidth(width)
}

func (c *Chip) CreateRenderer() core.WidgetRenderer {
	c.ExtendBaseWidget(c)
	r := &chipRenderer{
		bg:     canvas.NewRectangle(color.Transparent),
		ripple: internalWidget.AttachPress(&c.pressTarget, c.pressShape),
		label:  canvas.NewText(c.text, color.White),
		chip:   c,
	}
	r.Refresh()
	return r
}

type chipRenderer struct {
	internalWidget.BaseRenderer
	bg     *canvas.Rectangle
	ripple *canvas.Ripple
	label  *canvas.Text
	chip   *Chip

	// The parts below are nil until the chip first needs them.
	icon         *canvas.Image
	check        *canvas.Image // a filter chip's check mark, shown while selected
	cross        *canvas.Image // a filter chip's cross, shown while excluded
	deleteBtn    *canvas.Image
	deleteRipple *canvas.Ripple
}

// syncParts makes the parts that the chip's kind needs and that it does not have
// yet, and shows those that are to be seen now.
func (r *chipRenderer) syncParts() {
	c := r.chip
	part := func(img **canvas.Image, needed, shown bool) {
		if *img == nil && needed {
			*img = &canvas.Image{}
			(*img).SetFillMode(canvas.ImageFillContain)
		}
		if *img != nil {
			internalWidget.ShowIf(*img, shown)
		}
	}
	filter := c.style == ChipStyleFilter
	// MD3's filter chip shows a check mark while selected, in the leading
	// icon's place (#1364): the fill alone was hard to tell from unselected.
	// An excluded chip shows a cross in the same place (#1383).
	part(&r.icon, c.icon != nil, c.icon != nil && !r.checked() && !r.crossed())
	part(&r.check, filter, r.checked())
	part(&r.cross, filter, r.crossed())
	part(&r.deleteBtn, c.hasDelete(), c.hasDelete())
	if c.hasDelete() && r.deleteRipple == nil {
		r.deleteRipple = internalWidget.AttachPress(&c.deletePress, c.deletePressShape)
	}

	objects := []core.CanvasObject{r.bg, r.ripple}
	if r.deleteRipple != nil {
		objects = append(objects, r.deleteRipple)
	}
	objects = append(objects, r.label)
	for _, img := range []*canvas.Image{r.icon, r.check, r.cross, r.deleteBtn} {
		if img != nil {
			objects = append(objects, img)
		}
	}
	if len(objects) != len(r.Objects()) { // parts are only ever added
		r.SetObjects(objects)
	}
}

// checked is whether the chip shows its check mark: a selected filter chip.
func (r *chipRenderer) checked() bool {
	return r.chip.style == ChipStyleFilter && r.chip.selected
}

// crossed is whether the chip shows its cross: an excluded filter chip.
func (r *chipRenderer) crossed() bool {
	return r.chip.isExcluded()
}

// leading is the icon at the chip's start: the check mark while checked or
// the cross while crossed, in place of the chip's own icon, else that icon,
// or nil.
func (r *chipRenderer) leading() *canvas.Image {
	switch {
	case r.checked():
		return r.check
	case r.crossed():
		return r.cross
	case r.chip.icon != nil:
		return r.icon
	}
	return nil
}

func (r *chipRenderer) MinSize() geo.Size {
	th := r.chip.Theme()
	chipH := th.Size(theme.SizeNameChipHeight)
	textSize := th.Size(theme.SizeNameLabelLarge)
	iconSz := th.Size(theme.SizeNameIconSize) * 0.75
	hPad := chipH * 0.375 // horizontal padding derived from chip height

	textWidth := measureText(r.chip, r.chip.text, textSize, bellui.TextStyle{}).Width
	w := hPad + textWidth + hPad // left pad + text + right pad
	if r.chip.icon != nil || r.checked() || r.crossed() {
		w += iconSz + 8 // leading icon, check mark or cross + gap
	}
	if r.chip.hasDelete() {
		w += iconSz + 4 // delete + gap
	}
	return geo.NewSize(w, chipH)
}

func (r *chipRenderer) Layout(size geo.Size) {
	th := r.chip.Theme()
	chipH := th.Size(theme.SizeNameChipHeight)
	iconSz := th.Size(theme.SizeNameIconSize) * 0.75
	hPad := chipH * 0.375

	r.bg.Resize(size)
	x := hPad

	if lead := r.leading(); lead != nil {
		lead.Resize(geo.NewSize(iconSz, iconSz))
		lead.Move(geo.NewPos(x, (size.Height-iconSz)/2))
		x += iconSz + 8
	}

	labelSize := r.label.MinSize()
	r.label.Move(geo.NewPos(x, (size.Height-labelSize.Height)/2))
	r.label.Resize(labelSize) // tight box so the RTL reflection lands correctly
	x += labelSize.Width + 4

	if r.deleteBtn != nil {
		r.deleteBtn.Resize(geo.NewSize(iconSz, iconSz))
		r.deleteBtn.Move(geo.NewPos(size.Width-iconSz-8, (size.Height-iconSz)/2))
	}

	// Under RTL the element row (icon | label | delete) reflects so the leading
	// icon sits on the right; the full-width bg maps onto itself. The press
	// ripples are left out: a press places them.
	mirrored := []core.CanvasObject{r.bg, r.label}
	if lead := r.leading(); lead != nil {
		mirrored = append(mirrored, lead)
	}
	if r.deleteBtn != nil {
		mirrored = append(mirrored, r.deleteBtn)
	}
	mirrorIfRTL(mirrored, size.Width)
}

func (r *chipRenderer) Refresh() {
	th := r.chip.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	r.syncParts()
	r.bg.SetCornerRadius(th.Size(theme.SizeNameShapeSmall)) // MD3: small shape for chips
	r.label.SetText(r.chip.text)
	r.label.SetTextSize(th.Size(theme.SizeNameLabelLarge))
	// Struck through while excluded, so the state does not rest on colour
	// alone (#1383).
	style := r.label.TextStyle()
	style.Strikethrough = r.crossed()
	r.label.SetTextStyle(style)

	if r.chip.Disabled() {
		r.refreshDisabled(th, v)
		return
	}

	if r.chip.style == ChipStyleFilter && r.chip.selected {
		bgColor := th.Color(theme.ColorNameSecondaryContainer, v)
		if layer := r.stateLayer(th.Color(theme.ColorNameOnSecondaryContainer, v)); layer != nil {
			bgColor = blendColor(bgColor, layer)
		}
		r.bg.SetFillColor(bgColor)
		r.bg.SetStrokeWidth(0)
		r.label.SetColor(th.Color(theme.ColorNameOnSecondaryContainer, v))
	} else if r.crossed() {
		// BellUI's own look: MD3 has no excluded filter chip. An
		// error-coloured outline and cross around the struck-through label.
		errColor := th.Color(theme.ColorNameError, v)
		r.bg.SetFillColor(color.Transparent)
		if layer := r.stateLayer(errColor); layer != nil {
			r.bg.SetFillColor(layer)
		}
		r.bg.SetStrokeWidth(1)
		r.bg.SetStrokeColor(errColor)
		r.label.SetColor(th.Color(theme.ColorNameOnSurface, v))
	} else {
		r.bg.SetFillColor(color.Transparent)
		r.bg.SetStrokeWidth(1)
		r.bg.SetStrokeColor(th.Color(theme.ColorNameOutline, v))
		r.label.SetColor(th.Color(theme.ColorNameOnSurface, v))
		if layer := r.stateLayer(th.Color(theme.ColorNameOnSurface, v)); layer != nil {
			r.bg.SetFillColor(layer)
		}
	}

	r.bg.Refresh()
	r.label.Refresh()

	if r.chip.icon != nil {
		showPart(r.icon, theme.NewColoredResource(r.chip.icon, theme.ColorNamePrimary))
	}
	showPart(r.check, theme.NewColoredResource(theme.ConfirmIcon(), theme.ColorNameOnSecondaryContainer))
	showPart(r.cross, theme.NewColoredResource(theme.CancelIcon(), theme.ColorNameError))
	showPart(r.deleteBtn, theme.NewColoredResource(theme.CancelIcon(), theme.ColorNameOnSurfaceVariant))
	r.relayout()
}

// stateLayer is the layer in the colour content that shows that the chip has the
// keyboard focus or is under the pointer, or nil.
func (r *chipRenderer) stateLayer(content color.Color) color.Color {
	switch {
	case r.chip.focused:
		return theme.StateLayerFocus(content)
	case r.chip.hovered:
		return theme.StateLayerHover(content)
	}
	return nil
}

// refreshDisabled draws the MD3 disabled chip: label and icons in the
// disabled content colour, a selected filter chip's fill and the others'
// outline in the disabled container colour, and no state layer (#1212).
func (r *chipRenderer) refreshDisabled(th bellui.Theme, v bellui.ThemeVariant) {
	container := th.Color(theme.ColorNameDisabledButton, v)
	if r.chip.style == ChipStyleFilter && r.chip.selected {
		r.bg.SetFillColor(container)
		r.bg.SetStrokeWidth(0)
	} else {
		r.bg.SetFillColor(color.Transparent)
		r.bg.SetStrokeWidth(1)
		r.bg.SetStrokeColor(container)
	}
	r.label.SetColor(th.Color(theme.ColorNameDisabled, v))
	r.bg.Refresh()
	r.label.Refresh()

	if r.chip.icon != nil {
		showPart(r.icon, theme.NewDisabledResource(r.chip.icon))
	}
	showPart(r.check, theme.NewDisabledResource(theme.ConfirmIcon()))
	showPart(r.cross, theme.NewDisabledResource(theme.CancelIcon()))
	showPart(r.deleteBtn, theme.NewDisabledResource(theme.CancelIcon()))
	r.relayout()
}

// showPart draws img, a part of the chip or nil, as res, unless it is hidden.
func showPart(img *canvas.Image, res bellui.Resource) {
	if img != nil && img.Visible() {
		img.SetResource(res)
		img.Refresh()
	}
}

func (r *chipRenderer) relayout() {
	// Outside a layout walk (hover, SetText), so lay out in the chip's own
	// direction (#696).
	inDirectionOf(r.chip.super(), func() { r.Layout(r.chip.Size()) })
	canvas.Refresh(r.chip.super())
}
