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
	"github.com/belluikit/bellui/v2/internal/cache"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

var _ core.Accessible = (*SegmentedButton)(nil)

// AccessibleRole returns [core.RoleTabList].
func (s *SegmentedButton) AccessibleRole() core.AccessibleRole { return core.RoleTabList }

// AccessibleLabel returns an empty string.
func (s *SegmentedButton) AccessibleLabel() string { return "" }

// SegmentedButton is an MD3 group of 2-5 mutually exclusive toggle buttons.
type SegmentedButton struct {
	DisableableWidget
	items    []string
	selected int // index of selected item; -1 or out of range selects none

	onChanged        func(int)
	changedListeners listen.List[func(int)]

	focused bool
}

var _ event.Focusable = (*SegmentedButton)(nil)

// FocusGained is called when this SegmentedButton gains keyboard focus.
func (s *SegmentedButton) FocusGained() {
	s.focused = true
	s.Refresh()
}

// FocusLost is called when this SegmentedButton loses keyboard focus.
func (s *SegmentedButton) FocusLost() {
	s.focused = false
	s.Refresh()
}

// TypedRune is called if a text event happens while this SegmentedButton is
// focused. It is intentionally a no-op.
func (s *SegmentedButton) TypedRune(rune) {}

// TypedKey moves the selection between segments with the left/right arrows. Under
// a right-to-left layout the visual order is reversed, so the right arrow steps
// to the previous segment and the left arrow to the next, matching the mirrored
// pixels.
func (s *SegmentedButton) TypedKey(ev *event.KeyEvent) {
	if s.Disabled() {
		return
	}
	switch ev.Name {
	case event.KeyRight:
		if isRTLAt(s.super()) {
			s.cycleSelection(-1)
		} else {
			s.cycleSelection(1)
		}
	case event.KeyLeft:
		if isRTLAt(s.super()) {
			s.cycleSelection(1)
		} else {
			s.cycleSelection(-1)
		}
	}
}

// cycleSelection moves the selection by step, clamped to the item range, and
// reports it when it changes.
func (s *SegmentedButton) cycleSelection(step int) {
	if len(s.items) == 0 {
		return
	}
	next := s.selected + step
	if next < 0 {
		next = 0
	} else if next >= len(s.items) {
		next = len(s.items) - 1
	}
	if next == s.selected {
		return
	}
	s.SetSelected(next)
}

// NewSegmentedButton creates a segmented button group.
func NewSegmentedButton(items []string, changed func(int)) *SegmentedButton {
	s := &SegmentedButton{items: slices.Clone(items), selected: 0, onChanged: changed}
	s.ExtendBaseWidget(s)
	return s
}

// Selected is the index of the selected item. When there is no item with that
// index, none is selected.
//
// Since: 2.0
func (s *SegmentedButton) Selected() int {
	own.Check()
	return s.selected
}

// SetSelected selects the item with that index, or none when there is no such item,
// as for -1. It is reported as a tap is. [SegmentedButton.SetSelectedSilently]
// doesn't report.
//
// Since: 2.0
func (s *SegmentedButton) SetSelected(index int) {
	if s.setSelected(index) {
		s.fireChanged()
	}
}

// SetSelectedSilently is SetSelected without a report: no handler or listener is
// called.
//
// Since: 2.0
func (s *SegmentedButton) SetSelectedSilently(index int) {
	s.setSelected(index)
}

func (s *SegmentedButton) setSelected(index int) (changed bool) {
	own.Check()
	if s.selected == index {
		return false
	}
	s.selected = index
	s.stateChanged(tree.Paint)
	return true
}

// fireChanged tells the handler and then the listeners.
func (s *SegmentedButton) fireChanged() {
	if s.onChanged != nil {
		s.onChanged(s.selected)
	}
	s.changedListeners.Each(func(changed func(int)) { changed(s.selected) })
}

// Items is the labels of the segments, in order. It is a copy.
//
// Since: 2.0
func (s *SegmentedButton) Items() []string {
	own.Check()
	return slices.Clone(s.items)
}

// SetItems sets the labels of the segments, in order. It leaves
// [SegmentedButton.Selected] alone.
//
// Since: 2.0
func (s *SegmentedButton) SetItems(items []string) {
	own.Check()
	if slices.Equal(s.items, items) {
		return
	}
	s.items = slices.Clone(items)
	s.stateChanged(tree.Layout)
}

// OnChanged is the handler [SegmentedButton.SetOnChanged] set, or nil.
//
// Since: 2.0
func (s *SegmentedButton) OnChanged() func(int) {
	own.Check()
	return s.onChanged
}

// SetOnChanged sets the one function to call with the index of the selected item
// when the user taps one or the selection changes, in place of the one it had. It
// belongs to whoever makes the widget; other code uses
// [SegmentedButton.AddChangedListener].
//
// Since: 2.0
func (s *SegmentedButton) SetOnChanged(changed func(int)) {
	own.Check()
	s.onChanged = changed
}

// AddChangedListener adds a function to call with the index of the selected item
// when the user taps one or the selection changes, after the handler and the
// listeners added before. The function it returns removes it.
//
// Since: 2.0
func (s *SegmentedButton) AddChangedListener(changed func(int)) (remove func()) {
	own.Check()
	return s.changedListeners.Add(changed)
}

func (s *SegmentedButton) MinSize() geo.Size {
	s.ExtendBaseWidget(s)
	return s.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (s *SegmentedButton) HeightForWidth(width float32) float32 {
	s.ExtendBaseWidget(s)
	return s.BaseWidget.HeightForWidth(width)
}

func (s *SegmentedButton) CreateRenderer() core.WidgetRenderer {
	s.ExtendBaseWidget(s)

	r := &segButtonRenderer{
		BaseRenderer: internalWidget.NewBaseRenderer(nil),
		btn:          s,
	}
	r.Refresh() // populates the segments
	return r
}

type segmentWidget struct {
	BaseWidget
	pressTarget
	text     string
	selected bool
	focused  bool
	first    bool
	last     bool
	onTap    func()
	group    *SegmentedButton // the owner; a segment of a disabled group takes no tap
}

// active reports whether the segment takes a tap: it has a handler and its
// group is not disabled.
func (w *segmentWidget) active() bool {
	return w.onTap != nil && (w.group == nil || !w.group.Disabled())
}

func (w *segmentWidget) Tapped(ev *event.PointEvent) {
	if w.active() {
		internalWidget.TapPress(&w.pressTarget, ev)
		w.onTap()
	}
}

// HoverIn does nothing: the segment is Hoverable for HoverOut.
func (w *segmentWidget) HoverIn(*event.HoverEvent) {}

// HoverMoved does nothing.
func (w *segmentWidget) HoverMoved(*event.HoverEvent) {}

// HoverOut ends a press the pointer took off the segment: it gets no MouseUp
// for a release elsewhere.
func (w *segmentWidget) HoverOut() {
	internalWidget.CancelPress(&w.pressTarget)
}

// pressShape is the whole segment in the shape of its background, rounded on
// the outer side only for an end segment (#1156), in its label's colour.
func (w *segmentWidget) pressShape() (internalWidget.PressShape, bool) {
	r, ok := cache.Renderer(w).(*segmentRenderer)
	if !w.active() || !ok {
		return internalWidget.PressShape{}, false
	}
	return internalWidget.PressShape{
		Size:                    w.Size(),
		TopLeftCornerRadius:     r.bg.TopLeftCornerRadius(),
		TopRightCornerRadius:    r.bg.TopRightCornerRadius(),
		BottomRightCornerRadius: r.bg.BottomRightCornerRadius(),
		BottomLeftCornerRadius:  r.bg.BottomLeftCornerRadius(),
		Content:                 r.label.Color(),
	}, true
}

// AccessibleRole returns [core.RoleTab]; the parent SegmentedButton is the tab list.
func (w *segmentWidget) AccessibleRole() core.AccessibleRole { return core.RoleTab }

// AccessibleLabel returns the segment's text.
func (w *segmentWidget) AccessibleLabel() string { return w.text }

// AccessibleState reports the selected and focused states, and the disabled
// state of its group: the segment is not itself Disableable, so the bit is
// not derived for it (#1212).
func (w *segmentWidget) AccessibleState() core.AccessibleState {
	var state core.AccessibleState
	if w.group != nil && w.group.Disabled() {
		state |= core.StateDisabled
	}
	if w.selected {
		state |= core.StateSelected
	}
	if w.focused {
		state |= core.StateFocused
	}
	return state
}

// AccessibleActions returns the "select" action.
func (w *segmentWidget) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionSelect, Description: "Select this segment"}}
}

// PerformAccessibleAction selects the segment like a tap would.
func (w *segmentWidget) PerformAccessibleAction(name string) {
	if name == core.ActionSelect {
		w.Tapped(nil)
	}
}

func (w *segmentWidget) CreateRenderer() core.WidgetRenderer {
	w.ExtendBaseWidget(w)
	th := w.Theme()
	bg := canvas.NewRectangle(color.Transparent)
	label := canvas.NewText(w.text, color.White)
	label.SetTextSize(th.Size(theme.SizeNameLabelLarge))
	label.SetAlignment(bellui.TextAlignCenter)

	r := &segmentRenderer{
		BaseRenderer: internalWidget.NewBaseRenderer([]core.CanvasObject{bg, internalWidget.AttachPress(&w.pressTarget, w.pressShape), label}),
		bg:           bg,
		label:        label,
		seg:          w,
	}
	r.Refresh()
	return r
}

type segmentRenderer struct {
	internalWidget.BaseRenderer
	bg    *canvas.Rectangle
	label *canvas.Text
	seg   *segmentWidget
}

func (r *segmentRenderer) MinSize() geo.Size {
	th := r.seg.Theme()
	h := th.Size(theme.SizeNameButtonMinHeight)
	textSize := th.Size(theme.SizeNameLabelLarge)
	textW := measureText(r.seg, r.seg.text, textSize, bellui.TextStyle{}).Width
	return geo.NewSize(textW+h*0.8, h)
}

func (r *segmentRenderer) Layout(size geo.Size) {
	r.bg.Resize(size)
	labelH := r.label.MinSize().Height
	r.label.Move(geo.NewPos(0, (size.Height-labelH)/2))
	r.label.Resize(geo.NewSize(size.Width, labelH))
}

func (r *segmentRenderer) Refresh() {
	th := r.seg.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	// The segment's text may have been re-synced from the button's items by
	// segButtonRenderer.updateSegments.
	r.label.SetText(r.seg.text)

	// Corner radius: pill on outer ends, flat on inner edges. Under RTL the
	// segment row is reflected (see segButtonRenderer.Layout), so the logical
	// first segment sits on the right and the logical last on the left; swap
	// which side is rounded so the pill ends stay on the visual outer edges.
	radius := th.Size(theme.SizeNameButtonMinHeight) / 2
	roundLeft, roundRight := r.seg.first, r.seg.last
	if isRTLAt(r.seg.super()) { // Refresh runs outside a layout walk (#696)
		roundLeft, roundRight = r.seg.last, r.seg.first
	}
	if roundLeft {
		r.bg.SetTopLeftCornerRadius(radius)
		r.bg.SetBottomLeftCornerRadius(radius)
	} else {
		r.bg.SetTopLeftCornerRadius(0)
		r.bg.SetBottomLeftCornerRadius(0)
	}
	if roundRight {
		r.bg.SetTopRightCornerRadius(radius)
		r.bg.SetBottomRightCornerRadius(radius)
	} else {
		r.bg.SetTopRightCornerRadius(0)
		r.bg.SetBottomRightCornerRadius(0)
	}

	// A focused segment shows a thicker primary-coloured ring so keyboard
	// navigation is visible.
	if r.seg.focused {
		r.bg.SetStrokeWidth(2)
		r.bg.SetStrokeColor(th.Color(theme.ColorNamePrimary, v))
	} else {
		r.bg.SetStrokeWidth(1)
		r.bg.SetStrokeColor(th.Color(theme.ColorNameOutline, v))
	}

	if r.seg.selected {
		r.bg.SetFillColor(th.Color(theme.ColorNameSecondaryContainer, v))
		r.label.SetColor(th.Color(theme.ColorNameOnSecondaryContainer, v))
	} else {
		r.bg.SetFillColor(th.Color(theme.ColorNameSurface, v))
		r.label.SetColor(th.Color(theme.ColorNameOnSurface, v))
	}

	// A segment of a disabled group draws its text and outline in the
	// disabled colour and its selection in the disabled container colour, as
	// Button does (#1213).
	if r.seg.group != nil && r.seg.group.Disabled() {
		r.bg.SetStrokeWidth(1)
		r.bg.SetStrokeColor(th.Color(theme.ColorNameDisabled, v))
		r.label.SetColor(th.Color(theme.ColorNameDisabled, v))
		if r.seg.selected {
			r.bg.SetFillColor(th.Color(theme.ColorNameDisabledButton, v))
		}
	}

	r.bg.Refresh()
	r.label.Refresh()
	r.Layout(r.seg.Size())
	canvas.Refresh(r.seg.super())
}

type segButtonRenderer struct {
	internalWidget.BaseRenderer
	segments []*segmentWidget
	btn      *SegmentedButton
}

func (r *segButtonRenderer) MinSize() geo.Size {
	w := float32(0)
	h := r.btn.Theme().Size(theme.SizeNameButtonMinHeight)
	for _, seg := range r.segments {
		min := seg.MinSize()
		w += min.Width
		if min.Height > h {
			h = min.Height
		}
	}
	return geo.NewSize(w, h)
}

func (r *segButtonRenderer) Layout(size geo.Size) {
	if len(r.segments) == 0 {
		return
	}
	segW := size.Width / float32(len(r.segments))
	for i, seg := range r.segments {
		seg.Move(geo.NewPos(float32(i)*segW, 0))
		seg.Resize(geo.NewSize(segW, size.Height))
	}

	// Under RTL reflect the segment row so the first item sits on the right. The
	// per-segment corner rounding is swapped in segmentRenderer.Refresh so the
	// pill ends stay on the outer edges.
	mirrorIfRTL(r.Objects(), size.Width)
}

func (r *segButtonRenderer) Refresh() {
	r.updateSegments()
	// Outside a layout walk (a tap, an arrow key, a binding), so refresh and
	// lay out in the button's own direction (#696); the segments' Refresh then
	// reads it without a lookup of their own.
	inDirectionOf(r.btn.super(), func() {
		for i, seg := range r.segments {
			seg.selected = i == r.btn.selected
			seg.focused = r.btn.focused && i == r.btn.selected
			seg.Refresh()
		}
		r.Layout(r.btn.Size())
	})
	canvas.Refresh(r.btn.super())
}

// updateSegments re-syncs the drawn segments with the button's current items,
// the radioGroupRenderer.updateItems pattern (#203, #234). Surviving segments
// keep their tap closure (it captures the index, which never moves) and get
// their text re-synced; first/last are recomputed for the whole row because an
// append or truncate moves the pill's outer corners.
func (r *segButtonRenderer) updateSegments() {
	if len(r.segments) > len(r.btn.items) {
		clear(r.segments[len(r.btn.items):]) // drop the tail's references too
		r.segments = r.segments[:len(r.btn.items)]
	}
	for i, item := range r.btn.items {
		if i == len(r.segments) {
			btn, idx := r.btn, i
			seg := &segmentWidget{
				text:  item,
				group: btn,
				onTap: func() {
					btn.setSelected(idx)
					// Move keyboard focus to the parent group so that
					// click-then-arrow navigation works without first Tabbing to
					// it (#174). Mirrors widget.Select.Tapped.
					if !btn.focused {
						focusIfNotMobile(btn.super())
					}
					btn.fireChanged() // for the one it had too, as the user tapped it
				},
			}
			seg.ExtendBaseWidget(seg)
			r.segments = append(r.segments, seg)
			continue
		}
		r.segments[i].text = item
	}

	objects := make([]core.CanvasObject, len(r.segments))
	for i, seg := range r.segments {
		seg.first = i == 0
		seg.last = i == len(r.segments)-1
		objects[i] = seg
	}
	r.SetObjects(objects)
}
