package widget

import (
	"image/color"
	"strings"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/same"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/theme"
)

// Interactive wraps any CanvasObject and adds event handling via callbacks.
// This bridges the gap between canvas primitives (which can only draw) and
// widgets (which can handle events), without the full CreateRenderer ceremony.
//
// Usage:
//
//	rect := canvas.NewRectangle(color.NRGBA{R: 200, A: 255})
//	btn := widget.NewInteractive(rect)
//	btn.SetOnTapped(func(*event.PointEvent) {
//	    rect.FillColor = color.NRGBA{G: 200, A: 255}
//	    canvas.Refresh(rect)
//	})
//
// Interactive implements Tappable, DoubleTappable, SecondaryTappable,
// Draggable, Scrollable, event.Hoverable, and desktop.Cursorable
// — but only dispatches events when something hears them. As an
// event.DragClaimer it takes a touch drag only while a drag has a handler or a
// listener.
//
// While a tap is heard, Tab comes to it, a ring shows that it has the keyboard
// focus, and Space taps it in the middle.
type Interactive struct {
	BaseWidget
	spaceKey
	content     core.CanvasObject
	cursorStyle desktop.Cursor

	onTapped        func(*event.PointEvent)
	tappedListeners listen.List[func(*event.PointEvent)]

	onDoubleTapped        func(*event.PointEvent)
	doubleTappedListeners listen.List[func(*event.PointEvent)]

	onTappedSecondary        func(*event.PointEvent)
	tappedSecondaryListeners listen.List[func(*event.PointEvent)]

	onDragged        func(*event.DragEvent)
	draggedListeners listen.List[func(*event.DragEvent)]

	onDragEnd        func()
	dragEndListeners listen.List[func()]

	onScrolled        func(*event.ScrollEvent)
	scrolledListeners listen.List[func(*event.ScrollEvent)]

	onHoverIn        func(*event.HoverEvent)
	hoverInListeners listen.List[func(*event.HoverEvent)]

	onHoverMoved        func(*event.HoverEvent)
	hoverMovedListeners listen.List[func(*event.HoverEvent)]

	onHoverOut        func()
	hoverOutListeners listen.List[func()]
}

// NewInteractive wraps a CanvasObject to make it interactive.
func NewInteractive(content core.CanvasObject) *Interactive {
	w := &Interactive{content: content}
	w.ExtendBaseWidget(w)
	return w
}

// Content is the wrapped object.
//
// Since: 2.0
func (i *Interactive) Content() core.CanvasObject {
	own.Check()
	return i.content
}

// SetContent sets the wrapped object.
//
// Since: 2.0
func (i *Interactive) SetContent(content core.CanvasObject) {
	own.Check()
	if same.Value(i.content, content) {
		return
	}
	i.content = content
	i.stateChanged(tree.Layout)
}

// CursorStyle is the pointer shown over the object on a desktop, or nil for the
// default one.
//
// Since: 2.0
func (i *Interactive) CursorStyle() desktop.Cursor {
	own.Check()
	return i.cursorStyle
}

// SetCursorStyle sets the pointer to show over the object on a desktop. Nil is
// the default one.
//
// Since: 2.0
func (i *Interactive) SetCursorStyle(cursor desktop.Cursor) {
	own.Check()
	i.cursorStyle = cursor
}

// OnTapped is the handler [Interactive.SetOnTapped] set, or nil.
//
// Since: 2.0
func (i *Interactive) OnTapped() func(*event.PointEvent) {
	own.Check()
	return i.onTapped
}

// SetOnTapped sets the one function to call when the object is tapped, in place
// of the one it had. It belongs to whoever makes the widget; other code uses
// [Interactive.AddTappedListener].
//
// Since: 2.0
func (i *Interactive) SetOnTapped(tapped func(*event.PointEvent)) {
	own.Check()
	i.onTapped = tapped
}

// AddTappedListener adds a function to call when the object is tapped, after the
// handler and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (i *Interactive) AddTappedListener(tapped func(*event.PointEvent)) (remove func()) {
	own.Check()
	return i.tappedListeners.Add(tapped)
}

// fireTapped tells the handler and then the listeners.
func (i *Interactive) fireTapped(ev *event.PointEvent) {
	if f := i.onTapped; f != nil {
		f(ev)
	}
	i.tappedListeners.Each(func(tapped func(*event.PointEvent)) { tapped(ev) })
}

// OnDoubleTapped is the handler [Interactive.SetOnDoubleTapped] set, or nil.
//
// Since: 2.0
func (i *Interactive) OnDoubleTapped() func(*event.PointEvent) {
	own.Check()
	return i.onDoubleTapped
}

// SetOnDoubleTapped sets the one function to call when the object is
// double-tapped, in place of the one it had. It belongs to whoever makes the
// widget; other code uses [Interactive.AddDoubleTappedListener].
//
// Since: 2.0
func (i *Interactive) SetOnDoubleTapped(doubleTapped func(*event.PointEvent)) {
	own.Check()
	i.onDoubleTapped = doubleTapped
}

// AddDoubleTappedListener adds a function to call when the object is
// double-tapped, after the handler and the listeners added before. The function
// it returns removes it.
//
// Since: 2.0
func (i *Interactive) AddDoubleTappedListener(doubleTapped func(*event.PointEvent)) (remove func()) {
	own.Check()
	return i.doubleTappedListeners.Add(doubleTapped)
}

// fireDoubleTapped tells the handler and then the listeners.
func (i *Interactive) fireDoubleTapped(ev *event.PointEvent) {
	if f := i.onDoubleTapped; f != nil {
		f(ev)
	}
	i.doubleTappedListeners.Each(func(doubleTapped func(*event.PointEvent)) { doubleTapped(ev) })
}

// OnTappedSecondary is the handler [Interactive.SetOnTappedSecondary] set, or
// nil.
//
// Since: 2.0
func (i *Interactive) OnTappedSecondary() func(*event.PointEvent) {
	own.Check()
	return i.onTappedSecondary
}

// SetOnTappedSecondary sets the one function to call when the object gets a
// secondary tap, in place of the one it had. It belongs to whoever makes the
// widget; other code uses [Interactive.AddTappedSecondaryListener].
//
// Since: 2.0
func (i *Interactive) SetOnTappedSecondary(tappedSecondary func(*event.PointEvent)) {
	own.Check()
	i.onTappedSecondary = tappedSecondary
}

// AddTappedSecondaryListener adds a function to call when the object gets a
// secondary tap, after the handler and the listeners added before. The function
// it returns removes it.
//
// Since: 2.0
func (i *Interactive) AddTappedSecondaryListener(tappedSecondary func(*event.PointEvent)) (remove func()) {
	own.Check()
	return i.tappedSecondaryListeners.Add(tappedSecondary)
}

// fireTappedSecondary tells the handler and then the listeners.
func (i *Interactive) fireTappedSecondary(ev *event.PointEvent) {
	if f := i.onTappedSecondary; f != nil {
		f(ev)
	}
	i.tappedSecondaryListeners.Each(func(tappedSecondary func(*event.PointEvent)) { tappedSecondary(ev) })
}

// OnDragged is the handler [Interactive.SetOnDragged] set, or nil.
//
// Since: 2.0
func (i *Interactive) OnDragged() func(*event.DragEvent) {
	own.Check()
	return i.onDragged
}

// SetOnDragged sets the one function to call as the object is dragged, in place
// of the one it had. It belongs to whoever makes the widget; other code uses
// [Interactive.AddDraggedListener].
//
// Since: 2.0
func (i *Interactive) SetOnDragged(dragged func(*event.DragEvent)) {
	own.Check()
	i.onDragged = dragged
}

// AddDraggedListener adds a function to call as the object is dragged, after the
// handler and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (i *Interactive) AddDraggedListener(dragged func(*event.DragEvent)) (remove func()) {
	own.Check()
	return i.draggedListeners.Add(dragged)
}

// fireDragged tells the handler and then the listeners.
func (i *Interactive) fireDragged(ev *event.DragEvent) {
	if f := i.onDragged; f != nil {
		f(ev)
	}
	i.draggedListeners.Each(func(dragged func(*event.DragEvent)) { dragged(ev) })
}

// OnDragEnd is the handler [Interactive.SetOnDragEnd] set, or nil.
//
// Since: 2.0
func (i *Interactive) OnDragEnd() func() {
	own.Check()
	return i.onDragEnd
}

// SetOnDragEnd sets the one function to call when a drag ends, in place of the
// one it had. It belongs to whoever makes the widget; other code uses
// [Interactive.AddDragEndListener].
//
// Since: 2.0
func (i *Interactive) SetOnDragEnd(dragEnd func()) {
	own.Check()
	i.onDragEnd = dragEnd
}

// AddDragEndListener adds a function to call when a drag ends, after the handler
// and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (i *Interactive) AddDragEndListener(dragEnd func()) (remove func()) {
	own.Check()
	return i.dragEndListeners.Add(dragEnd)
}

// fireDragEnd tells the handler and then the listeners.
func (i *Interactive) fireDragEnd() {
	if f := i.onDragEnd; f != nil {
		f()
	}
	i.dragEndListeners.Each(func(dragEnd func()) { dragEnd() })
}

// OnScrolled is the handler [Interactive.SetOnScrolled] set, or nil.
//
// Since: 2.0
func (i *Interactive) OnScrolled() func(*event.ScrollEvent) {
	own.Check()
	return i.onScrolled
}

// SetOnScrolled sets the one function to call when the user scrolls over the
// object, in place of the one it had. It belongs to whoever makes the widget;
// other code uses [Interactive.AddScrolledListener].
//
// Since: 2.0
func (i *Interactive) SetOnScrolled(scrolled func(*event.ScrollEvent)) {
	own.Check()
	i.onScrolled = scrolled
}

// AddScrolledListener adds a function to call when the user scrolls over the
// object, after the handler and the listeners added before. The function it
// returns removes it.
//
// Since: 2.0
func (i *Interactive) AddScrolledListener(scrolled func(*event.ScrollEvent)) (remove func()) {
	own.Check()
	return i.scrolledListeners.Add(scrolled)
}

// fireScrolled tells the handler and then the listeners.
func (i *Interactive) fireScrolled(ev *event.ScrollEvent) {
	if f := i.onScrolled; f != nil {
		f(ev)
	}
	i.scrolledListeners.Each(func(scrolled func(*event.ScrollEvent)) { scrolled(ev) })
}

// OnHoverIn is the handler [Interactive.SetOnHoverIn] set, or nil.
//
// Since: 2.0
func (i *Interactive) OnHoverIn() func(*event.HoverEvent) {
	own.Check()
	return i.onHoverIn
}

// SetOnHoverIn sets the one function to call when the pointer comes over the
// object, in place of the one it had. It belongs to whoever makes the widget;
// other code uses [Interactive.AddHoverInListener].
//
// Since: 2.0
func (i *Interactive) SetOnHoverIn(hoverIn func(*event.HoverEvent)) {
	own.Check()
	i.onHoverIn = hoverIn
}

// AddHoverInListener adds a function to call when the pointer comes over the
// object, after the handler and the listeners added before. The function it
// returns removes it.
//
// Since: 2.0
func (i *Interactive) AddHoverInListener(hoverIn func(*event.HoverEvent)) (remove func()) {
	own.Check()
	return i.hoverInListeners.Add(hoverIn)
}

// fireHoverIn tells the handler and then the listeners.
func (i *Interactive) fireHoverIn(ev *event.HoverEvent) {
	if f := i.onHoverIn; f != nil {
		f(ev)
	}
	i.hoverInListeners.Each(func(hoverIn func(*event.HoverEvent)) { hoverIn(ev) })
}

// OnHoverMoved is the handler [Interactive.SetOnHoverMoved] set, or nil.
//
// Since: 2.0
func (i *Interactive) OnHoverMoved() func(*event.HoverEvent) {
	own.Check()
	return i.onHoverMoved
}

// SetOnHoverMoved sets the one function to call as the pointer moves over the
// object, in place of the one it had. It belongs to whoever makes the widget;
// other code uses [Interactive.AddHoverMovedListener].
//
// Since: 2.0
func (i *Interactive) SetOnHoverMoved(hoverMoved func(*event.HoverEvent)) {
	own.Check()
	i.onHoverMoved = hoverMoved
}

// AddHoverMovedListener adds a function to call as the pointer moves over the
// object, after the handler and the listeners added before. The function it
// returns removes it.
//
// Since: 2.0
func (i *Interactive) AddHoverMovedListener(hoverMoved func(*event.HoverEvent)) (remove func()) {
	own.Check()
	return i.hoverMovedListeners.Add(hoverMoved)
}

// fireHoverMoved tells the handler and then the listeners.
func (i *Interactive) fireHoverMoved(ev *event.HoverEvent) {
	if f := i.onHoverMoved; f != nil {
		f(ev)
	}
	i.hoverMovedListeners.Each(func(hoverMoved func(*event.HoverEvent)) { hoverMoved(ev) })
}

// OnHoverOut is the handler [Interactive.SetOnHoverOut] set, or nil.
//
// Since: 2.0
func (i *Interactive) OnHoverOut() func() {
	own.Check()
	return i.onHoverOut
}

// SetOnHoverOut sets the one function to call when the pointer leaves the object,
// in place of the one it had. It belongs to whoever makes the widget; other code
// uses [Interactive.AddHoverOutListener].
//
// Since: 2.0
func (i *Interactive) SetOnHoverOut(hoverOut func()) {
	own.Check()
	i.onHoverOut = hoverOut
}

// AddHoverOutListener adds a function to call when the pointer leaves the object,
// after the handler and the listeners added before. The function it returns
// removes it.
//
// Since: 2.0
func (i *Interactive) AddHoverOutListener(hoverOut func()) (remove func()) {
	own.Check()
	return i.hoverOutListeners.Add(hoverOut)
}

// fireHoverOut tells the handler and then the listeners.
func (i *Interactive) fireHoverOut() {
	if f := i.onHoverOut; f != nil {
		f()
	}
	i.hoverOutListeners.Each(func(hoverOut func()) { hoverOut() })
}

// CreateRenderer returns the renderer for this interactive wrapper.
func (i *Interactive) CreateRenderer() core.WidgetRenderer {
	i.ExtendBaseWidget(i)
	r := NewRenderer()
	ring := newInteractiveRing()
	show := func() {
		var objects []core.CanvasObject
		if i.content != nil {
			objects = append(objects, i.content)
		}
		if i.focused {
			drawInteractiveRing(ring, i.Theme())
			objects = append(objects, ring)
		}
		r.SetObjects(objects)
	}
	show()
	r.Refresh(func() {
		show()
		r.doLayout(i.Size())
		canvas.Refresh(i.super())
	})
	return r.Build()
}

// --- Tappable ---

func (i *Interactive) Tapped(ev *event.PointEvent) {
	if !i.NotFocusable() {
		dropFocus(i.super())
	}
	i.fireTapped(ev)
}

// --- Focusable ---

// FocusGained is called when the object gains the keyboard focus.
//
// Since: 2.0
func (i *Interactive) FocusGained() {
	i.focused = true
	i.Refresh()
}

// FocusLost is called when the object loses the keyboard focus.
//
// Since: 2.0
func (i *Interactive) FocusLost() {
	i.focused = false
	i.Refresh()
}

// TypedKey does what a tap in the middle of the object does on Space. The object
// keeps the focus.
//
// Since: 2.0
func (i *Interactive) TypedKey(ev *event.KeyEvent) {
	if ev.Name != event.KeySpace || i.NotFocusable() {
		return
	}
	size := i.Size()
	middle := geo.NewPos(size.Width/2, size.Height/2)
	i.fireTapped(&event.PointEvent{Position: middle, AbsolutePosition: bellui.AbsolutePositionForPoint(i.super(), middle)})
}

// NotFocusable reports whether the object takes no keyboard focus: nothing hears a
// tap on it.
//
// Since: 2.0
func (i *Interactive) NotFocusable() bool {
	return i.onTapped == nil && i.tappedListeners.Empty()
}

// AccessibleRole returns [core.RoleButton] while a tap is heard, and else
// [core.RoleNone].
//
// Since: 2.0
func (i *Interactive) AccessibleRole() core.AccessibleRole {
	if i.NotFocusable() {
		return core.RoleNone
	}
	return core.RoleButton
}

// AccessibleLabel returns the texts in the wrapped object while a tap is heard. Call
// SetAccessibilityLabel for another name.
//
// Since: 2.0
func (i *Interactive) AccessibleLabel() string {
	if i.NotFocusable() {
		return ""
	}
	return strings.Join(accessibleTexts(i.content, nil), " ")
}

// accessibleTexts adds to texts what a screen reader calls o, or else what it calls the
// objects in o. Controls are left out: they are read on their own.
func accessibleTexts(o core.CanvasObject, texts []string) []string {
	if _, control := o.(event.Focusable); o == nil || control || !o.Visible() {
		return texts
	}
	if text := accessibleLabelOf(o); text != "" {
		return append(texts, text)
	}
	if c, ok := o.(*bellui.Container); ok {
		for _, child := range c.Objects() {
			texts = accessibleTexts(child, texts)
		}
	}
	return texts
}

// --- DoubleTappable ---

func (i *Interactive) DoubleTapped(ev *event.PointEvent) {
	i.fireDoubleTapped(ev)
}

// --- SecondaryTappable ---

func (i *Interactive) TappedSecondary(ev *event.PointEvent) {
	i.fireTappedSecondary(ev)
}

// --- Draggable ---

func (i *Interactive) Dragged(ev *event.DragEvent) {
	i.fireDragged(ev)
}

func (i *Interactive) DragEnd() {
	i.fireDragEnd()
}

// ClaimsDrag takes every touch drag while Dragged or DragEnd is heard, and
// none otherwise, so a swipe that starts on an Interactive that hears no
// drag scrolls the page around it (event.DragClaimer, #1266).
func (i *Interactive) ClaimsDrag(geo.Delta) bool {
	return i.onDragged != nil || i.onDragEnd != nil || !i.draggedListeners.Empty() || !i.dragEndListeners.Empty()
}

// --- Scrollable ---

func (i *Interactive) Scrolled(ev *event.ScrollEvent) {
	i.fireScrolled(ev)
}

// --- event.Hoverable ---

func (i *Interactive) HoverIn(ev *event.HoverEvent) {
	i.fireHoverIn(ev)
}

func (i *Interactive) HoverMoved(ev *event.HoverEvent) {
	i.fireHoverMoved(ev)
}

func (i *Interactive) HoverOut() {
	i.fireHoverOut()
}

// --- desktop.Cursorable ---

func (i *Interactive) Cursor() desktop.Cursor {
	if i.cursorStyle != nil {
		return i.cursorStyle
	}
	return desktop.DefaultCursor
}

// Compile-time interface checks.
var (
	_ event.Tappable          = (*Interactive)(nil)
	_ event.DoubleTappable    = (*Interactive)(nil)
	_ event.SecondaryTappable = (*Interactive)(nil)
	_ event.Draggable         = (*Interactive)(nil)
	_ event.DragClaimer       = (*Interactive)(nil)
	_ event.Scrollable        = (*Interactive)(nil)
	_ event.Hoverable         = (*Interactive)(nil)
	_ desktop.Cursorable      = (*Interactive)(nil)
)

// interactiveRingWidth is the width of each of the two lines around an Interactive with
// the keyboard focus.
const interactiveRingWidth = 2

// interactiveRing lays out the two lines: one in the primary color, and one in the
// background color inside it, so that they show over content of any color.
type interactiveRing struct{}

func newInteractiveRing() *bellui.Container {
	lines := make([]core.CanvasObject, 2)
	for i := range lines {
		line := canvas.NewRectangle(color.Transparent)
		line.SetStrokeWidth(interactiveRingWidth)
		lines[i] = line
	}
	return bellui.NewContainer(interactiveRing{}, lines...)
}

// drawInteractiveRing gives the lines of ring the colors of th.
func drawInteractiveRing(ring *bellui.Container, th bellui.Theme) {
	v := bellui.CurrentApp().Settings().ThemeVariant()
	lines := ring.Objects()
	lines[0].(*canvas.Rectangle).SetStrokeColor(th.Color(theme.ColorNamePrimary, v))
	lines[1].(*canvas.Rectangle).SetStrokeColor(th.Color(theme.ColorNameBackground, v))
}

// Layout puts one line inside the other.
func (interactiveRing) Layout(lines []core.CanvasObject, size geo.Size) {
	for i, line := range lines {
		in := float32(i * interactiveRingWidth)
		line.Move(geo.NewPos(in, in))
		line.Resize(size.SubtractWidthHeight(2*in, 2*in))
	}
}

// MinSize is zero: the content decides the size.
func (interactiveRing) MinSize([]core.CanvasObject) geo.Size { return geo.Size{} }

// HeightForWidth is zero, as MinSize is.
func (interactiveRing) HeightForWidth([]core.CanvasObject, float32) float32 { return 0 }
