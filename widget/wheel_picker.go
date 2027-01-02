package widget

import (
	"math"
	"slices"
	"sync"
	"time"

	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/internal/paintgen"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

var (
	_ event.Draggable         = (*WheelPicker)(nil)
	_ event.Tappable          = (*WheelPicker)(nil)
	_ event.Focusable         = (*WheelPicker)(nil)
	_ core.Accessible         = (*WheelPicker)(nil)
	_ core.AccessibleValuer   = (*WheelPicker)(nil)
	_ core.AccessibleActioner = (*WheelPicker)(nil)
)

// WheelPicker is a short column, or row, of items the user spins through, as
// iOS's picker wheels and Android's NumberPicker do (#977). The item in the
// middle is the selection.
//
// A drag along the axis moves the items with the finger and a fling coasts;
// the wheel always settles with one item centred. Tapping an item off the
// centre spins it there. Items away from the centre are drawn smaller and
// fainter, down to [WheelPicker.ShrinkTo] and [WheelPicker.FadeTo] at the edge of
// the wheel.
//
// With [WheelPicker.SetWrap] the items form a ring: past the last item comes the
// first. Without it the wheel stops at both ends, and a drag past them meets
// resistance. A ring shows each item once, so one with fewer items than
// [WheelPicker.VisibleItems] leaves the rest of the wheel empty.
//
// A horizontal wheel runs from right to left where the layout does: the first item is
// at the right end, and the next one is to the left of the selected one.
//
// Tab reaches the wheel. Down spins it to the item drawn below the selected one and Up
// to the one above, Right and Left to the one on that side of a horizontal wheel, and
// Home and End to the first and the last.
//
// A change of selection is reported once, when the wheel settles, not while it
// spins. Assistive technology reads the wheel as an adjustable
// control: its value is the selected item's accessible label, and increment
// and decrement move the selection by one. Name the wheel itself with
// SetAccessibilityLabel.
type WheelPicker struct {
	DisableableWidget

	items        []core.CanvasObject
	selected     int
	orientation  Orientation
	wrap         bool
	visibleItems int
	shrinkTo     float32
	fadeTo       float32

	onChanged        func(int)
	changedListeners listen.List[func(int)]

	// pos is the wheel's position in items: selected at rest, fractional
	// while it spins. Without Wrap it may run past either end during a drag.
	pos      float32
	dragging bool
	axisLock wheelAxis
	dragFrom float32 // pos when the gesture's axis locked
	drag     float32 // finger travel along the axis, points
	speed    dragSpeed
	settling *bellui.Animation
	target   int // where it settles, which with Wrap can be past the ends
	focused  bool
}

type wheelAxis uint8

const (
	wheelAxisNone wheelAxis = iota
	wheelAxisAlong
	wheelAxisAcross
)

const (
	wheelDefaultVisible = 5
	wheelDefaultShrink  = 0.7
	wheelDefaultFade    = 0.3

	// wheelEdgeResistance divides a drag past the first or last item of a
	// wheel that does not wrap, as carouselEdgeResistance does.
	wheelEdgeResistance = 3

	// wheelCoast is how far a fling carries the wheel, as a time: the
	// release speed times wheelCoast. It is the distance UIScrollView's
	// normal deceleration (0.998 a millisecond) projects:
	// 0.998 / (1 - 0.998) ms = 0.499 s.
	wheelCoast = 499 * time.Millisecond
)

// wheelNow is the clock fling speeds are measured with; tests replace it.
var wheelNow = time.Now

// NewWheelPicker makes a vertical wheel of the given items, stopping at both
// ends, with the first item selected.
func NewWheelPicker(items []core.CanvasObject, changed func(int)) *WheelPicker {
	w := &WheelPicker{items: slices.Clone(items), onChanged: changed, orientation: Vertical}
	w.ExtendBaseWidget(w)
	return w
}

// Selected is the index of the selected item. While the wheel spins it is still
// the one from before.
//
// Since: 2.0
func (w *WheelPicker) Selected() int {
	own.Check()
	return w.selected
}

// SetSelected centres item i, and reports it as a spin of the user's is. Without
// [WheelPicker.SetWrap], an index outside the items is clamped to them; with it, the
// index is taken around the ring. [WheelPicker.SetSelectedSilently] doesn't report.
func (w *WheelPicker) SetSelected(i int) {
	if w.setSelected(i) {
		w.fireChanged()
	}
}

// SetSelectedSilently is SetSelected without a report: no handler or listener is
// called.
func (w *WheelPicker) SetSelectedSilently(i int) { w.setSelected(i) }

func (w *WheelPicker) setSelected(i int) (changed bool) {
	own.Check()
	i = w.normalise(i)
	if i == w.selected && w.settling == nil && w.pos == float32(i) {
		return false
	}
	w.stopSettle()
	changed = i != w.selected
	w.selected = i
	w.pos = float32(i)
	w.relayout()
	return changed
}

// fireChanged tells the handler and then the listeners.
func (w *WheelPicker) fireChanged() {
	if w.onChanged != nil {
		w.onChanged(w.selected)
	}
	w.changedListeners.Each(func(changed func(int)) { changed(w.selected) })
}

// Items is the items of the wheel, in order. It is a copy.
//
// Since: 2.0
func (w *WheelPicker) Items() []core.CanvasObject {
	own.Check()
	return slices.Clone(w.items)
}

// SetItems sets the items of the wheel, in order. A screen reader announces the
// selected one by its accessible label: its own, or the one SetAccessibilityLabel
// gave it.
//
// The selection keeps its index. One past the last item moves to the nearest one
// there is, which is not reported.
//
// Since: 2.0
func (w *WheelPicker) SetItems(items []core.CanvasObject) {
	own.Check()
	if slices.Equal(w.items, items) {
		return
	}
	w.items = slices.Clone(items)
	w.rest()
	w.stateChanged(tree.Layout)
}

// rest puts the wheel on an item there is, unless it is moving: it gets there itself
// then.
func (w *WheelPicker) rest() {
	if !w.dragging && w.settling == nil {
		w.selected = w.normalise(w.selected)
		w.pos = float32(w.selected)
	}
}

// Orientation is whether the wheel is a column, [Vertical], or a row,
// [Horizontal].
//
// Since: 2.0
func (w *WheelPicker) Orientation() Orientation {
	own.Check()
	return w.orientation
}

// SetOrientation makes the wheel a column, [Vertical], as [NewWheelPicker] does,
// or a row, [Horizontal].
//
// Since: 2.0
func (w *WheelPicker) SetOrientation(orientation Orientation) {
	own.Check()
	if w.orientation == orientation {
		return
	}
	w.orientation = orientation
	w.stateChanged(tree.Layout)
}

// Wrap is whether the items are a ring and not a list with two ends.
//
// Since: 2.0
func (w *WheelPicker) Wrap() bool {
	own.Check()
	return w.wrap
}

// SetWrap makes the items a ring, or a list with two ends.
//
// Since: 2.0
func (w *WheelPicker) SetWrap(wrap bool) {
	own.Check()
	if w.wrap == wrap {
		return
	}
	w.wrap = wrap
	w.stateChanged(tree.Paint)
}

// VisibleItems is how many items [WheelPicker.SetVisibleItems] asked for. 0
// stands for 5.
//
// Since: 2.0
func (w *WheelPicker) VisibleItems() int {
	own.Check()
	return w.visibleItems
}

// SetVisibleItems sets how many items the wheel shows at once, or for 0 the usual
// 5. An even number counts as the next odd one, so that one item is always in the
// middle.
//
// Since: 2.0
func (w *WheelPicker) SetVisibleItems(visibleItems int) {
	own.Check()
	if w.visibleItems == visibleItems {
		return
	}
	w.visibleItems = visibleItems
	w.stateChanged(tree.Layout)
}

// ShrinkTo is the scale of an item at the edge of the wheel. 0 stands for 0.7.
//
// Since: 2.0
func (w *WheelPicker) ShrinkTo() float32 {
	own.Check()
	return w.shrinkTo
}

// SetShrinkTo sets the scale of an item at the edge of the wheel, between 0 and
// 1, or for 0 the usual 0.7. Items nearer the middle shrink less.
//
// Since: 2.0
func (w *WheelPicker) SetShrinkTo(shrinkTo float32) {
	own.Check()
	if w.shrinkTo == shrinkTo {
		return
	}
	w.shrinkTo = shrinkTo
	w.stateChanged(tree.Paint)
}

// FadeTo is the opacity of an item at the edge of the wheel. 0 stands for 0.3.
//
// Since: 2.0
func (w *WheelPicker) FadeTo() float32 {
	own.Check()
	return w.fadeTo
}

// SetFadeTo sets the opacity of an item at the edge of the wheel, between 0 and
// 1, or for 0 the usual 0.3. Items nearer the middle fade less, and with 1 none
// does.
//
// Since: 2.0
func (w *WheelPicker) SetFadeTo(fadeTo float32) {
	own.Check()
	if w.fadeTo == fadeTo {
		return
	}
	w.fadeTo = fadeTo
	w.stateChanged(tree.Paint)
}

// OnChanged is the handler [WheelPicker.SetOnChanged] set, or nil.
//
// Since: 2.0
func (w *WheelPicker) OnChanged() func(int) {
	own.Check()
	return w.onChanged
}

// SetOnChanged sets the one function to call with the index of the selected item
// when that changes, once the wheel is at rest, in place of the one it had. It
// belongs to whoever makes the widget; other code uses
// [WheelPicker.AddChangedListener].
//
// Since: 2.0
func (w *WheelPicker) SetOnChanged(changed func(int)) {
	own.Check()
	w.onChanged = changed
}

// AddChangedListener adds a function to call with the index of the selected item
// when that changes, once the wheel is at rest, after the handler and the
// listeners added before. The function it returns removes it.
//
// Since: 2.0
func (w *WheelPicker) AddChangedListener(changed func(int)) (remove func()) {
	own.Check()
	return w.changedListeners.Add(changed)
}

// normalise maps an index onto the items: around the ring with Wrap,
// clamped without it. A wheel with no items keeps the index, so a selection
// made before the items arrive survives a Refresh in between (#984).
func (w *WheelPicker) normalise(i int) int {
	n := len(w.items)
	if n == 0 {
		return i
	}
	if w.wrap {
		return ((i % n) + n) % n
	}
	return max(0, min(n-1, i))
}

func (w *WheelPicker) visible() int {
	v := w.visibleItems
	if v <= 0 {
		v = wheelDefaultVisible
	}
	if v%2 == 0 {
		v++
	}
	return v
}

// edgeScale is the scale of an item at the edge.
func (w *WheelPicker) edgeScale() float32 {
	if w.shrinkTo <= 0 || w.shrinkTo > 1 {
		return wheelDefaultShrink
	}
	return w.shrinkTo
}

// edgeOpacity is the opacity of an item at the edge.
func (w *WheelPicker) edgeOpacity() float32 {
	if w.fadeTo <= 0 || w.fadeTo > 1 {
		return wheelDefaultFade
	}
	return w.fadeTo
}

func (w *WheelPicker) vertical() bool { return w.orientation == Vertical }

// mirrored reports whether the items run from right to left. It holds outside a layout
// too, where the events and the frames of a spin come.
func (w *WheelPicker) mirrored() bool { return !w.vertical() && isRTLAt(w.super()) }

// along and across are the components of d along and across the wheel's axis. Along is
// positive towards the later items.
func (w *WheelPicker) along(d geo.Delta) float32 {
	switch {
	case w.vertical():
		return d.DY
	case w.mirrored():
		return -d.DX
	}
	return d.DX
}

func (w *WheelPicker) across(d geo.Delta) float32 {
	if w.vertical() {
		return d.DX
	}
	return d.DY
}

// pitch is the distance between neighbouring items' centres.
func (w *WheelPicker) pitch() float32 {
	s := w.Size()
	if w.vertical() {
		return s.Height / float32(w.visible())
	}
	return s.Width / float32(w.visible())
}

// ClaimsDrag takes a touch drag along the wheel and leaves one across it to
// the scroll around the picker (event.DragClaimer, #662).
func (w *WheelPicker) ClaimsDrag(d geo.Delta) bool {
	return !w.Disabled() && len(w.items) > 0 && abs32(w.along(d)) > abs32(w.across(d))
}

// Dragged spins the wheel with the finger once the gesture has locked to the
// wheel's axis; a gesture that starts across it is left alone.
func (w *WheelPicker) Dragged(e *event.DragEvent) {
	if w.Disabled() || len(w.items) == 0 {
		return
	}
	if !w.dragging {
		w.dragging = true
		w.axisLock = wheelAxisNone
		w.drag = 0
		w.speed.reset()
	}
	along, across := abs32(w.along(e.Dragged)), abs32(w.across(e.Dragged))
	if w.axisLock == wheelAxisNone {
		switch {
		case along > across:
			w.axisLock = wheelAxisAlong
			w.stopSettle()
			w.dragFrom = w.pos
		case across > along:
			w.axisLock = wheelAxisAcross
		}
	}
	if w.axisLock != wheelAxisAlong {
		return
	}
	w.drag += w.along(e.Dragged)

	w.speed.add(wheelNow(), e.Time, w.drag)

	if p := w.pitch(); p > 0 {
		// Moving the items towards the start reveals later items.
		w.pos = w.resisted(w.dragFrom - w.drag/p)
	}
	w.relayout()
}

// resisted is where a drag that would put the wheel at raw leaves it: past
// either end of a wheel that does not wrap, it moves a wheelEdgeResistance-th
// as far.
func (w *WheelPicker) resisted(raw float32) float32 {
	if w.wrap {
		return raw
	}
	last := float32(len(w.items) - 1)
	switch {
	case raw < 0:
		return raw / wheelEdgeResistance
	case raw > last:
		return last + (raw-last)/wheelEdgeResistance
	}
	return raw
}

// DragEnd lets the wheel coast with the release speed, then settles it on the
// item nearest to where it comes to rest.
func (w *WheelPicker) DragEnd() {
	if !w.dragging {
		return
	}
	along := w.axisLock == wheelAxisAlong
	v := w.speed.at(wheelNow())
	w.dragging = false
	w.axisLock = wheelAxisNone
	w.speed.reset()
	if !along {
		return
	}
	target := w.pos
	if p := w.pitch(); p > 0 {
		target -= v * float32(wheelCoast.Seconds()) / p
	}
	w.settleTo(int(math.Round(float64(target))))
}

// Tapped spins the tapped item to the centre.
func (w *WheelPicker) Tapped(e *event.PointEvent) {
	if w.Disabled() || len(w.items) == 0 {
		return
	}
	if !w.focused {
		focusIfNotMobile(w.super())
	}
	p := w.pitch()
	if p <= 0 {
		return
	}
	s := w.Size()
	off := e.Position.Y - s.Height/2
	if !w.vertical() {
		off = w.along(geo.Delta{DX: e.Position.X - s.Width/2})
	}
	if steps := int(math.Round(float64(off / p))); steps != 0 {
		w.settleTo(w.selected + steps)
	}
}

// FocusGained is called when the wheel gains the keyboard focus.
//
// Since: 2.0
func (w *WheelPicker) FocusGained() {
	w.focused = true
	w.Refresh()
}

// FocusLost is called when the wheel loses the keyboard focus.
//
// Since: 2.0
func (w *WheelPicker) FocusLost() {
	w.focused = false
	w.Refresh()
}

// TypedRune does nothing: the wheel takes no text.
//
// Since: 2.0
func (w *WheelPicker) TypedRune(rune) {}

// TypedKey spins the wheel: an arrow key to the next item on the side it points to,
// Home to the first and End to the last. A key that comes while the wheel spins goes
// on from where it is spinning to, so a key that is held keeps it going.
//
// Since: 2.0
func (w *WheelPicker) TypedKey(ev *event.KeyEvent) {
	if w.Disabled() || w.dragging || len(w.items) == 0 {
		return
	}
	back, on := event.KeyUp, event.KeyDown
	switch {
	case w.mirrored():
		back, on = event.KeyRight, event.KeyLeft
	case !w.vertical():
		back, on = event.KeyLeft, event.KeyRight
	}
	from := w.selected
	if w.settling != nil {
		from = w.target
	}
	switch ev.Name {
	case back:
		w.settleTo(from - 1)
	case on:
		w.settleTo(from + 1)
	case event.KeyHome:
		w.settleTo(0)
	case event.KeyEnd:
		w.settleTo(len(w.items) - 1)
	}
}

// NoSoftKeyboard reports true: the wheel takes keys but never text, so a phone shows
// no on-screen keyboard for it.
//
// Since: 2.0
func (w *WheelPicker) NoSoftKeyboard() bool { return true }

// settleTo spins the wheel to item i, the index taken around the ring with
// Wrap and clamped without it, and selects it when it arrives. Animations off
// in the app settings, it moves there at once.
func (w *WheelPicker) settleTo(i int) {
	w.stopSettle()
	if !w.wrap {
		i = w.normalise(i)
	}
	w.target = i
	from, to := w.pos, float32(i)
	finish := func() {
		w.settling = nil
		w.pos = float32(w.normalise(i))
		w.relayout()
		if sel := w.normalise(i); sel != w.selected {
			w.selected = sel
			w.fireChanged()
		}
	}
	if from == to || !bellui.CurrentApp().Settings().ShowAnimations() {
		finish()
		return
	}
	d := canvas.DurationMedium2
	if abs32(to-from) > 1.5 {
		d = canvas.DurationLong2
	}
	var a *bellui.Animation
	a = bellui.NewAnimation(d, func(done float32) {
		if w.settling != a {
			return // superseded by a drag, a tap or SetSelected
		}
		if done >= 1 {
			finish()
			return
		}
		w.pos = from + (to-from)*done
		w.relayout()
	})
	a.Curve = bellui.AnimationEaseStandardDecelerate
	w.settling = a
	a.Start()
}

func (w *WheelPicker) stopSettle() {
	if a := w.settling; a != nil {
		w.settling = nil
		a.Stop()
	}
}

// relayout places the items for the wheel's position, without building a
// renderer the wheel does not have yet.
func (w *WheelPicker) relayout() {
	cr, ok := cache.CachedRenderer(w.super())
	if !ok {
		return
	}
	if r, ok := cr.(*wheelPickerRenderer); ok {
		r.layoutItems()
		canvas.Refresh(r.track)
	}
}

// AccessibleRole returns [core.RoleSpinButton]: an adjustable control whose
// value steps through the items.
func (w *WheelPicker) AccessibleRole() core.AccessibleRole { return core.RoleSpinButton }

// AccessibleLabel returns an empty string; name the wheel with
// SetAccessibilityLabel.
func (w *WheelPicker) AccessibleLabel() string { return "" }

// AccessibleValue returns the selected item's accessible label.
func (w *WheelPicker) AccessibleValue() string {
	if w.selected < 0 || w.selected >= len(w.items) {
		return ""
	}
	return accessibleLabelOf(w.items[w.selected])
}

// AccessibleRange returns the item indices: 0, the last, and the selected.
func (w *WheelPicker) AccessibleRange() (min, max, current float64) {
	return 0, float64(len(w.items) - 1), float64(w.selected)
}

// AccessibleState reports the wheel as disabled when it is.
func (w *WheelPicker) AccessibleState() core.AccessibleState {
	if w.Disabled() {
		return core.StateDisabled
	}
	return 0
}

// AccessibleActions returns the "increment" and "decrement" actions.
func (w *WheelPicker) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{
		{Name: core.ActionIncrement, Description: "Select the next item"},
		{Name: core.ActionDecrement, Description: "Select the previous item"},
	}
}

// PerformAccessibleAction moves the selection by one item.
func (w *WheelPicker) PerformAccessibleAction(name string) {
	if w.Disabled() || len(w.items) == 0 {
		return
	}
	switch name {
	case core.ActionIncrement:
		w.SetSelected(w.selected + 1)
	case core.ActionDecrement:
		w.SetSelected(w.selected - 1)
	}
}

// accessibleLabelOf is what a screen reader names o by: an app-set label
// first, then the object's own.
func accessibleLabelOf(o core.CanvasObject) string {
	if l, ok := o.(core.AccessibleLabelOverrider); ok {
		if s := l.AccessibilityLabel(); s != "" {
			return s
		}
	}
	if a, ok := o.(core.Accessible); ok {
		return a.AccessibleLabel()
	}
	return ""
}

func (w *WheelPicker) MinSize() geo.Size {
	w.ExtendBaseWidget(w)
	return w.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (w *WheelPicker) HeightForWidth(width float32) float32 {
	w.ExtendBaseWidget(w)
	return w.BaseWidget.HeightForWidth(width)
}

func (w *WheelPicker) CreateRenderer() core.WidgetRenderer {
	w.ExtendBaseWidget(w)
	w.selected = w.normalise(w.selected)
	w.pos = float32(w.selected)
	// Items moving in and out at the ends are cut at the wheel's edge.
	track := &bellui.Container{}
	track.SetClipToBounds(true)
	focus := canvas.NewRectangle(nil)
	focus.Hide()
	r := &wheelPickerRenderer{
		BaseRenderer: internalWidget.NewBaseRenderer([]core.CanvasObject{focus, track}),
		focus:        focus,
		track:        track,
		wheel:        w,
	}
	r.syncSlots()
	r.syncFocus()
	return r
}

type wheelPickerRenderer struct {
	internalWidget.BaseRenderer
	focus *canvas.Rectangle // behind the selected item, while the wheel has the focus
	track *bellui.Container
	wheel *WheelPicker
	slots []*wheelSlot
}

// syncFocus shows the focus, or hides it.
func (r *wheelPickerRenderer) syncFocus() {
	th := r.wheel.Theme()
	r.focus.SetFillColor(theme.StateLayerFocus(th.Color(theme.ColorNameForeground, bellui.CurrentApp().Settings().ThemeVariant())))
	r.focus.SetCornerRadius(th.Size(theme.SizeNameShapeSmall))
	internalWidget.ShowIf(r.focus, r.wheel.focused && !r.wheel.Disabled())
	r.focus.Refresh()
}

// syncSlots gives each item a slot, keeping the slots of items still there.
func (r *wheelPickerRenderer) syncSlots() {
	items := r.wheel.items
	same := len(r.slots) == len(items)
	for i := 0; same && i < len(items); i++ {
		same = r.slots[i].item == items[i]
	}
	if same {
		return
	}
	r.slots = make([]*wheelSlot, len(items))
	objs := make([]core.CanvasObject, len(items))
	for i, it := range items {
		r.slots[i] = newWheelSlot(it)
		objs[i] = r.slots[i]
	}
	kids.Set(r.track, objs)
}

// wheelSlot holds one item at an opacity and a scale. It covers the whole
// track and leaves the item where layoutItems puts it.
//
// The scale is a transform about the item's centre, not a smaller size: a
// resized image is drawn again from its pixels, and an SVG rasterized again,
// so shrinking the items by size rebuilt every visible item's texture on
// every frame of a spin, about half a phone's CPU (#1183).
type wheelSlot struct {
	BaseWidget
	item    core.CanvasObject
	opacity float32

	mu        sync.RWMutex // the transform is read by the painter
	transform geo.Matrix
}

var (
	_ core.OpacityGroup  = (*wheelSlot)(nil)
	_ core.Transformable = (*wheelSlot)(nil)
)

func newWheelSlot(item core.CanvasObject) *wheelSlot {
	s := &wheelSlot{item: item, opacity: 1}
	s.ExtendBaseWidget(s)
	return s
}

func (s *wheelSlot) GroupOpacity() float32 { return s.opacity }

// Transform returns the scale of the slot's item about its centre.
func (s *wheelSlot) Transform() geo.Matrix {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.transform == (geo.Matrix{}) {
		return geo.Identity()
	}
	return s.transform
}

// SetTransform sets the slot's transform; layoutItems sets it through scaleAbout.
func (s *wheelSlot) SetTransform(m geo.Matrix) {
	s.mu.Lock()
	changed := s.transform != m
	s.transform = m
	s.mu.Unlock()
	if changed {
		paintgen.Changed()
		internalWidget.Repaint(s)
	}
}

// scaleAbout scales the slot's item by scale about the point (cx, cy) of the
// track.
func (s *wheelSlot) scaleAbout(scale, cx, cy float32) {
	if scale == 1 {
		s.SetTransform(geo.Identity())
		return
	}
	s.SetTransform(geo.NewTranslation(cx, cy).
		Multiply(geo.NewScale(scale, scale)).
		Multiply(geo.NewTranslation(-cx, -cy)))
}

func (s *wheelSlot) CreateRenderer() core.WidgetRenderer {
	return &wheelSlotRenderer{objects: []core.CanvasObject{s.item}}
}

type wheelSlotRenderer struct{ objects []core.CanvasObject }

func (*wheelSlotRenderer) Destroy()                       {}
func (*wheelSlotRenderer) Layout(geo.Size)                {}
func (*wheelSlotRenderer) MinSize() geo.Size              { return geo.Size{} }
func (r *wheelSlotRenderer) Objects() []core.CanvasObject { return r.objects }
func (*wheelSlotRenderer) Refresh()                       {}

// itemSize is the largest item's MinSize, the size of the centred slot.
func (r *wheelPickerRenderer) itemSize() geo.Size {
	var s geo.Size
	for _, it := range r.wheel.items {
		s = s.Max(it.MinSize())
	}
	return s
}

func (r *wheelPickerRenderer) MinSize() geo.Size {
	w := r.wheel
	s := r.itemSize()
	pad := w.Theme().Size(theme.SizeNamePadding)
	n := float32(w.visible())
	if w.vertical() {
		return geo.NewSize(s.Width, n*(s.Height+pad))
	}
	return geo.NewSize(n*(s.Width+pad), s.Height)
}

func (r *wheelPickerRenderer) Layout(size geo.Size) {
	r.track.Resize(size)
	p := r.wheel.pitch()
	if r.wheel.vertical() {
		r.focus.Move(geo.NewPos(0, (size.Height-p)/2))
		r.focus.Resize(geo.NewSize(size.Width, p))
	} else {
		r.focus.Move(geo.NewPos((size.Width-p)/2, 0))
		r.focus.Resize(geo.NewSize(p, size.Height))
	}
	r.layoutItems()
}

// layoutItems centres each item at its distance from the wheel's position,
// scaled down with that distance, and hides the items past the wheel's ends.
// It first gives any items set since the last Refresh their slots: a
// selection change lays the wheel out without one (#984).
func (r *wheelPickerRenderer) layoutItems() {
	w := r.wheel
	r.syncSlots()
	size := r.track.Size()
	n := len(w.items)
	if n == 0 {
		return
	}
	pitch := w.pitch()
	half := float32(w.visible()) / 2
	shrink, fade := w.edgeScale(), w.edgeOpacity()
	step := pitch // from an item to the next one
	if w.mirrored() {
		step = -pitch
	}
	slot := r.itemSize()
	if w.vertical() {
		slot.Width = geo.Max(slot.Width, size.Width)
		slot.Height = pitch
	} else {
		slot.Width = pitch
		slot.Height = geo.Max(slot.Height, size.Height)
	}
	for i, it := range w.items {
		d := float32(i) - w.pos
		if w.wrap {
			// The nearest copy of the item around the ring.
			d = d - float32(n)*float32(math.Round(float64(d/float32(n))))
		}
		holder := r.slots[i]
		holder.Move(geo.Position{})
		holder.Resize(size)
		if abs32(d) > half+0.5 || size.IsZero() {
			it.Hide()
			continue
		}
		edge := geo.Min(1, abs32(d)/half)
		holder.opacity = 1 - (1-fade)*edge
		scale := 1 - (1-shrink)*edge
		// The item keeps its own size, at most the slot's, and is drawn
		// scaled about its centre.
		ms := it.MinSize()
		is := geo.NewSize(geo.Min(ms.Width, slot.Width), geo.Min(ms.Height, slot.Height))
		cx, cy := size.Width/2, size.Height/2
		if w.vertical() {
			cy += d * step
		} else {
			cx += d * step
		}
		it.Move(geo.NewPos(cx-is.Width/2, cy-is.Height/2))
		it.Resize(is)
		holder.scaleAbout(scale, cx, cy)
		it.Show()
	}
}

func (r *wheelPickerRenderer) Refresh() {
	w := r.wheel
	r.syncSlots()
	r.syncFocus()
	w.rest()
	r.Layout(w.Size())
	canvas.Refresh(w.super())
}
