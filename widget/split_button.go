package widget

import (
	"image/color"
	"slices"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

var (
	_ event.Tappable          = (*SplitButton)(nil)
	_ event.Hoverable         = (*SplitButton)(nil)
	_ event.Activatable       = (*SplitButton)(nil)
	_ core.Accessible         = (*SplitButton)(nil)
	_ core.AccessibleActioner = (*SplitButton)(nil)
)

// AccessibleRole returns [core.RoleButton].
func (s *SplitButton) AccessibleRole() core.AccessibleRole { return core.RoleButton }

// AccessibleLabel returns the button text.
func (s *SplitButton) AccessibleLabel() string { return s.text }

// AccessibleActions returns the "press" action of the primary half and, with a menu,
// "expand", which opens it (#2335).
func (s *SplitButton) AccessibleActions() []core.AccessibleAction {
	actions := []core.AccessibleAction{{Name: core.ActionPress, Description: "Activate the button"}}
	if len(s.menuItems) > 0 {
		actions = append(actions, core.AccessibleAction{Name: core.ActionExpand, Description: "Show the menu"})
	}
	return actions
}

// PerformAccessibleAction does what a tap on the primary half does for "press", and
// one on the dropdown half for "expand", pressed state included.
func (s *SplitButton) PerformAccessibleAction(name string) {
	switch name {
	case core.ActionPress:
		s.activate(nil, false)
	case core.ActionExpand:
		s.activate(nil, true)
	}
}

// SplitButton is an MD3 button with a primary action and a dropdown arrow
// that opens a menu of secondary actions.
//
// It is one stop for Tab. Space presses the primary action, and Down opens the menu.
type SplitButton struct {
	DisableableWidget
	text      string
	icon      bellui.Resource
	menuItems []*bellui.MenuItem

	onTapped        func()
	tappedListeners listen.List[func()]

	spaceKey
	pressTarget
	pressDrop bool // the press began on the dropdown half
	hovered   bool
	popUp     *PopUpMenu
}

// splitDropWidth is the width of the dropdown half, at the trailing end.
const splitDropWidth = float32(36)

// NewSplitButton creates a split button with a primary action and menu items.
func NewSplitButton(text string, tapped func(), items []*bellui.MenuItem) *SplitButton {
	s := &SplitButton{text: text, onTapped: tapped, menuItems: slices.Clone(items)}
	s.ExtendBaseWidget(s)
	return s
}

// Text is the label of the button.
//
// Since: 2.0
func (s *SplitButton) Text() string {
	own.Check()
	return s.text
}

// SetText sets the label.
//
// Since: 2.0
func (s *SplitButton) SetText(text string) {
	own.Check()
	if s.text == text {
		return
	}
	s.text = text
	s.stateChanged(tree.Layout)
}

// Icon is the icon beside the label, or nil if there is none.
//
// Since: 2.0
func (s *SplitButton) Icon() bellui.Resource {
	own.Check()
	return s.icon
}

// SetIcon sets the icon beside the label, or none with nil.
//
// Since: 2.0
func (s *SplitButton) SetIcon(icon bellui.Resource) {
	own.Check()
	if sameResource(s.icon, icon) {
		return
	}
	s.icon = icon
	s.stateChanged(tree.Layout)
}

// MenuItems is the list of secondary actions. It is a copy.
//
// Since: 2.0
func (s *SplitButton) MenuItems() []*bellui.MenuItem {
	own.Check()
	return slices.Clone(s.menuItems)
}

// SetMenuItems replaces the secondary actions. The menu shows them the next time
// it opens.
//
// Since: 2.0
func (s *SplitButton) SetMenuItems(items []*bellui.MenuItem) {
	own.Check()
	s.menuItems = slices.Clone(items)
}

// OnTapped is the handler [SplitButton.SetOnTapped] set, or nil.
//
// Since: 2.0
func (s *SplitButton) OnTapped() func() {
	own.Check()
	return s.onTapped
}

// SetOnTapped sets the one function to call when the primary half is tapped, in
// place of the one it had. It belongs to whoever makes the widget; other code
// uses [SplitButton.AddTappedListener].
//
// Since: 2.0
func (s *SplitButton) SetOnTapped(tapped func()) {
	own.Check()
	s.onTapped = tapped
}

// AddTappedListener adds a function to call when the primary half is tapped,
// after the handler and the listeners added before. The function it returns
// removes it.
//
// Since: 2.0
func (s *SplitButton) AddTappedListener(tapped func()) (remove func()) {
	own.Check()
	return s.tappedListeners.Add(tapped)
}

// fireTapped tells the handler and then the listeners.
func (s *SplitButton) fireTapped() {
	if f := s.onTapped; f != nil {
		f()
	}
	s.tappedListeners.Each(func(tapped func()) { tapped() })
}

// Tapped is called when the button is tapped: on the primary half it calls the
// handler and the listeners, and on the dropdown half it opens the menu.
func (s *SplitButton) Tapped(e *event.PointEvent) {
	dropFocus(s.super())
	s.activate(e, e != nil && s.onDropAt(e.Position))
}

// FocusGained is called when the button gains the keyboard focus.
//
// Since: 2.0
func (s *SplitButton) FocusGained() {
	s.focused = true
	s.Refresh()
}

// FocusLost is called when the button loses the keyboard focus.
//
// Since: 2.0
func (s *SplitButton) FocusLost() {
	s.focused = false
	s.Refresh()
}

// TypedKey presses the primary action on Space and opens the menu on Down. The
// button keeps the focus, and has it again when the menu closes.
//
// Since: 2.0
func (s *SplitButton) TypedKey(ev *event.KeyEvent) {
	switch ev.Name {
	case event.KeySpace:
		s.activate(nil, false)
	case event.KeyDown:
		s.activate(nil, true)
	}
}

// activate shows a press on one half and does what that half does, unless the button
// is disabled. e is nil for a press that is not a pointer's.
func (s *SplitButton) activate(e *event.PointEvent, onDrop bool) {
	if s.Disabled() {
		return
	}
	s.pressDrop = onDrop
	internalWidget.TapPress(&s.pressTarget, e)
	if onDrop {
		s.showMenu()
		return
	}
	s.fireTapped()
}

// onDropAt reports whether pos is on the dropdown half: the trailing end,
// which the layout mirrors to the left under RTL (#835).
func (s *SplitButton) onDropAt(pos geo.Position) bool {
	if isRTLAt(s.super()) {
		return pos.X < splitDropWidth
	}
	return pos.X > s.Size().Width-splitDropWidth
}

// MouseDown shows the pressed state on the half the button went down on.
func (s *SplitButton) MouseDown(ev *desktop.MouseEvent) {
	s.pressDrop = s.onDropAt(ev.Position)
	s.pressTarget.MouseDown(ev)
}

// TouchDown shows the pressed state on the half the finger went down on.
func (s *SplitButton) TouchDown(ev *mobile.TouchEvent) {
	s.pressDrop = s.onDropAt(ev.Position)
	s.pressTarget.TouchDown(ev)
}

// pressShape is the half the press began on, rounded on its outer side only
// as MD3 gives each half its own state layer (#1156), in the label's colour.
func (s *SplitButton) pressShape() (internalWidget.PressShape, bool) {
	r, ok := cache.Renderer(s.super()).(*splitButtonRenderer)
	if s.Disabled() || !ok {
		return internalWidget.PressShape{}, false
	}
	size, radius := s.Size(), r.bg.CornerRadius()
	shape := internalWidget.PressShape{
		Size:    geo.NewSize(size.Width-splitDropWidth, size.Height),
		Content: r.label.Color(),
	}
	if s.pressDrop {
		shape.Size.Width = splitDropWidth
	}
	// The half at the left edge is rounded on its left, the other on its right.
	atLeft := s.pressDrop == isRTLAt(s.super())
	if atLeft {
		shape.TopLeftCornerRadius, shape.BottomLeftCornerRadius = radius, radius
	} else {
		shape.Pos.X = size.Width - shape.Size.Width
		shape.TopRightCornerRadius, shape.BottomRightCornerRadius = radius, radius
	}
	return shape, true
}

func (s *SplitButton) HoverIn(*event.HoverEvent)    { s.hovered = true; s.Refresh() }
func (s *SplitButton) HoverMoved(*event.HoverEvent) {}

// HoverOut also ends a press the pointer took off the button: it gets no
// MouseUp for a release elsewhere.
func (s *SplitButton) HoverOut() {
	internalWidget.CancelPress(&s.pressTarget)
	s.hovered = false
	s.Refresh()
}

func (s *SplitButton) MinSize() geo.Size {
	s.ExtendBaseWidget(s)
	return s.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (s *SplitButton) HeightForWidth(width float32) float32 {
	s.ExtendBaseWidget(s)
	return s.BaseWidget.HeightForWidth(width)
}

func (s *SplitButton) showMenu() {
	c := bellui.CurrentApp().Driver().CanvasForObject(s.super())
	if c == nil || len(s.menuItems) == 0 {
		return
	}
	menu := bellui.NewMenu("", s.menuItems...)
	s.popUp = NewPopUpMenu(menu, c)
	InheritDirection(s.popUp, s.super()) // #749
	// The menu lines up with the button's start edge: the right one under
	// RTL, kept on the canvas when the menu is wider than the room (#835).
	// The corner is where a transform draws it (#1003).
	if isRTLAt(s.super()) {
		corner := bellui.AbsolutePositionForPoint(s.super(), geo.NewPos(s.Size().Width, s.Size().Height))
		s.popUp.ShowAtPosition(geo.NewPos(max(0, corner.X-s.popUp.MinSize().Width), corner.Y))
		return
	}
	s.popUp.ShowAtPosition(bellui.AbsolutePositionForPoint(s.super(), geo.NewPos(0, s.Size().Height)))
}

func (s *SplitButton) CreateRenderer() core.WidgetRenderer {
	s.ExtendBaseWidget(s)
	bg := canvas.NewRectangle(color.Transparent)
	divider := canvas.NewRectangle(color.Transparent)
	label := canvas.NewText(s.text, color.White)
	style := label.TextStyle()
	style.Bold = true
	label.SetTextStyle(style)
	label.SetTextSize(14)

	dropIcon := canvas.NewImageFromResource(theme.MenuDropDownIcon())
	dropIcon.SetFillMode(canvas.ImageFillContain)

	r := &splitButtonRenderer{
		bg:       bg,
		ripple:   internalWidget.AttachPress(&s.pressTarget, s.pressShape),
		divider:  divider,
		label:    label,
		dropIcon: dropIcon,
		btn:      s,
	}
	r.Refresh()
	return r
}

type splitButtonRenderer struct {
	internalWidget.BaseRenderer
	bg       *canvas.Rectangle
	ripple   core.CanvasObject
	divider  *canvas.Rectangle
	label    *canvas.Text
	icon     *canvas.Image // nil without an icon
	dropIcon *canvas.Image
	btn      *SplitButton
	mirrored []core.CanvasObject // the objects but the ripple
}

func (r *splitButtonRenderer) MinSize() geo.Size {
	textW := measureText(r.btn, r.btn.text, 14, bellui.TextStyle{Bold: true}).Width
	w := float32(16) + textW + 16 + 1 + 36 // pad + text + pad + divider + dropdown
	if r.btn.icon != nil {
		w += 24 + 8 // icon + gap
	}
	return geo.NewSize(w, 40)
}

func (r *splitButtonRenderer) Layout(size geo.Size) {
	r.bg.Resize(size)

	dropW := splitDropWidth
	dividerX := size.Width - dropW
	x := float32(16)

	if r.icon != nil {
		r.icon.Resize(geo.NewSize(18, 18))
		r.icon.Move(geo.NewPos(x, (size.Height-18)/2))
		x += 26
	}

	labelSize := r.label.MinSize()
	r.label.Move(geo.NewPos(x, (size.Height-labelSize.Height)/2))
	r.label.Resize(labelSize) // tight box so the RTL reflection lands correctly

	r.divider.Resize(geo.NewSize(1, size.Height*0.6))
	r.divider.Move(geo.NewPos(dividerX, size.Height*0.2))

	r.dropIcon.Resize(geo.NewSize(20, 20))
	r.dropIcon.Move(geo.NewPos(dividerX+(dropW-20)/2, (size.Height-20)/2))

	// Under RTL reflect the row so the dropdown section moves to the leading
	// (left) edge and the primary label/icon to the trailing (right) edge.
	mirrorIfRTL(r.mirrored, size.Width)
}

// syncIcon makes the icon, or drops it, and lists the objects.
func (r *splitButtonRenderer) syncIcon() {
	if r.btn.icon == nil {
		r.icon = nil
	} else if r.icon == nil {
		r.icon = canvas.NewImageFromResource(r.btn.icon)
		r.icon.SetFillMode(canvas.ImageFillContain)
	}
	// The ripple is not mirrored with the rest under RTL: pressShape places
	// it on the half that was pressed, where it shows.
	r.mirrored = []core.CanvasObject{r.bg, r.label, r.divider, r.dropIcon}
	if r.icon != nil {
		r.mirrored = append(r.mirrored, r.icon)
	}
	r.SetObjects(append([]core.CanvasObject{r.bg, r.ripple}, r.mirrored[1:]...))
}

func (r *splitButtonRenderer) Refresh() {
	th := r.btn.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	bgColor := th.Color(theme.ColorNamePrimary, v)
	if r.btn.focused {
		bgColor = blendColor(bgColor, theme.StateLayerFocus(th.Color(theme.ColorNameForegroundOnPrimary, v)))
	} else if r.btn.hovered {
		bgColor = blendColor(bgColor, theme.StateLayerHover(th.Color(theme.ColorNameForegroundOnPrimary, v)))
	}
	if r.btn.Disabled() {
		bgColor = th.Color(theme.ColorNameDisabledButton, v)
	}

	r.bg.SetFillColor(bgColor)
	r.bg.SetCornerRadius(20) // pill shape
	r.bg.Refresh()

	r.divider.SetFillColor(th.Color(theme.ColorNameForegroundOnPrimary, v))
	r.divider.Refresh()

	fgName := theme.ColorNameForegroundOnPrimary
	if r.btn.Disabled() {
		fgName = theme.ColorNameDisabled
	}

	r.label.SetText(r.btn.text)
	r.label.SetColor(th.Color(fgName, v))
	r.label.Refresh()

	r.syncIcon()
	if r.icon != nil {
		setColoredIcon(r.icon, r.btn.icon, fgName)
	}

	r.dropIcon.SetResource(theme.NewColoredResource(theme.MenuDropDownIcon(), fgName))
	r.dropIcon.Refresh()

	r.Layout(r.btn.Size())
	canvas.Refresh(r.btn.super())
}
