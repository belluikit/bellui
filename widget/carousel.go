package widget

import (
	"math"
	"slices"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/theme"
)

var (
	_ event.Draggable  = (*Carousel)(nil)
	_ core.Disableable = (*Carousel)(nil)
)

// Carousel is a pager: it shows one item at a time, and the user moves to the
// neighbouring item with its previous/next buttons or a horizontal swipe.
//
// During a horizontal drag the current item follows the finger and the
// neighbour on the side being revealed slides in beside it. On release the
// content animates, with the MD3 standard easing and medium duration, to the
// neighbouring item when the swipe was longer than a fifth of the width or was a
// flick of at least 400 points per second (and 24 points long), and back to the
// current item otherwise; a flick back towards the current item returns to it
// however far the content was moved. With animations turned off in the app settings
// it snaps instantly. Past the first or last item the drag meets resistance and
// always snaps back. While a finger drags sideways the finger decides: Next,
// Previous and the buttons do nothing until it lifts. Under a right-to-left
// layout the order, buttons and swipe direction are mirrored.
//
// It does not implement MD3's carousel layouts (multi-browse, hero,
// uncontained, keylines); see #744.
//
// A disabled Carousel does not page: a swipe moves nothing and its
// previous/next buttons are disabled. The buttons and the page dots show in
// the disabled colours. The items are the app's and are left
// as they are. Next and Previous, called from code, still page.
type Carousel struct {
	DisableableWidget
	items       []core.CanvasObject
	currentItem int

	onChanged        func(int)
	changedListeners listen.List[func(int)]

	dragging bool
	axis     carouselAxis // the current gesture's locked axis
	dragBase float32      // finger travel, before edge resistance, the offset started from
	drag     geo.Delta    // accumulated over the current drag gesture
	speed    dragSpeed

	// offset is how far, in points and in screen terms (positive is to the
	// right), the content sits from its resting place on CurrentItem.
	offset   float32
	settling *bellui.Animation
	rtl      bool // see isRTL
}

type carouselAxis uint8

const (
	carouselAxisNone carouselAxis = iota
	carouselAxisHorizontal
	carouselAxisVertical
)

// NewCarousel creates a carousel with the given items.
func NewCarousel(items ...core.CanvasObject) *Carousel {
	c := &Carousel{items: slices.Clone(items)}
	c.ExtendBaseWidget(c)
	return c
}

// Items is the list of items the user pages through. It is a copy.
//
// Since: 2.0
func (c *Carousel) Items() []core.CanvasObject {
	own.Check()
	return slices.Clone(c.items)
}

// SetItems replaces the items. When there are fewer than before and the current
// one is gone, the last one becomes current, without a report.
//
// Since: 2.0
func (c *Carousel) SetItems(items []core.CanvasObject) {
	own.Check()
	if slices.EqualFunc(c.items, items, sameObject) {
		return
	}
	c.items = slices.Clone(items)
	c.currentItem = c.inRange(c.currentItem)
	c.stateChanged(tree.Layout)
}

// CurrentItem is the index of the item shown, or 0 without items.
//
// Since: 2.0
func (c *Carousel) CurrentItem() int {
	own.Check()
	return c.currentItem
}

// SetCurrentItem shows the item at index, or the nearest one there is, without
// an animation. So set the items first. It reports the change as the user's own
// does. [Carousel.SetCurrentItemSilently] doesn't.
//
// Since: 2.0
func (c *Carousel) SetCurrentItem(index int) {
	if c.setCurrentItem(index) {
		c.fireChanged()
	}
}

// SetCurrentItemSilently is SetCurrentItem without a report: no handler or
// listener is called.
//
// Since: 2.0
func (c *Carousel) SetCurrentItemSilently(index int) {
	c.setCurrentItem(index)
}

func (c *Carousel) setCurrentItem(index int) (changed bool) {
	own.Check()
	index = c.inRange(index)
	if c.currentItem == index {
		return false
	}
	c.currentItem = index
	if !c.dragging { // else the finger goes on with the new item
		c.stopSettle()
		c.offset = 0
	}
	c.stateChanged(tree.Paint)
	return true
}

// inRange is index, or the nearest one that has an item.
func (c *Carousel) inRange(index int) int {
	return max(0, min(index, len(c.items)-1))
}

// OnChanged is the handler [Carousel.SetOnChanged] set, or nil.
//
// Since: 2.0
func (c *Carousel) OnChanged() func(int) {
	own.Check()
	return c.onChanged
}

// SetOnChanged sets the one function to call with the index of the item the
// carousel went to, in place of the one it had. It belongs to whoever makes the
// widget; other code uses [Carousel.AddChangedListener].
//
// Since: 2.0
func (c *Carousel) SetOnChanged(changed func(int)) {
	own.Check()
	c.onChanged = changed
}

// AddChangedListener adds a function to call with the index of the item the
// carousel went to, after the handler and the listeners added before. The
// function it returns removes it.
//
// Since: 2.0
func (c *Carousel) AddChangedListener(changed func(int)) (remove func()) {
	own.Check()
	return c.changedListeners.Add(changed)
}

// fireChanged tells the handler and then the listeners.
func (c *Carousel) fireChanged() {
	if f := c.onChanged; f != nil {
		f(c.currentItem)
	}
	c.changedListeners.Each(func(changed func(int)) { changed(c.currentItem) })
}

// AccessibleRole returns [core.RoleGroup]; the navigation buttons and item
// content inside provide their own semantics.
func (c *Carousel) AccessibleRole() core.AccessibleRole { return core.RoleGroup }

// AccessibleLabel returns an empty string; use SetAccessibilityLabel to
// name the pager.
func (c *Carousel) AccessibleLabel() string { return "" }

// Disable stops the carousel paging (see [Carousel]). A swipe in progress
// ends, and the content settles back on the current item.
func (c *Carousel) Disable() {
	onMain(func() {
		if c.Disabled() {
			return
		}
		if c.dragging {
			c.dragging = false
			c.axis = carouselAxisNone
			c.speed.reset()
			c.settle()
		}
		c.DisableableWidget.Disable()
	})
}

// Next advances to the next item. It does nothing while a finger drags the
// carousel sideways.
func (c *Carousel) Next() { c.page(1) }

// Previous goes to the previous item. It does nothing while a finger drags the
// carousel sideways.
func (c *Carousel) Previous() { c.page(-1) }

// page moves CurrentItem by one. While the content is in motion (a release or
// an earlier tap still settling) the offset is rebased onto the new item, so the
// settle animation retargets from where the content is rather than jumping.
//
// While a finger drags the content sideways the finger decides, and a page
// does nothing (#762). Moving the item under a held finger pushed the content
// past the drag's one-pitch clamp, so the finger's next move snapped it back
// by the overshoot, and the release then paged back to the held item anyway.
func (c *Carousel) page(by int) {
	if c.dragging && c.axis == carouselAxisHorizontal {
		return
	}
	to := c.currentItem + by
	if to < 0 || to >= len(c.items) {
		return
	}
	c.currentItem = to
	if c.offset != 0 {
		c.offset += float32(by) * c.dirSign() * c.pitch()
		c.settle()
	}
	c.fireChanged()
	c.Refresh()
}

const (
	// minSwipe is the shortest horizontal swipe, in points, that pages the
	// carousel however narrow it is, flick or not. It matches the 25dp
	// minimum fling distance of Android's ViewPager.
	minSwipe = 24

	// carouselFlickVelocity is the release speed, in points per second, from
	// which a swipe pages even when it is shorter than a fifth of the width.
	// 400 is the pager convention on Android: ViewPager's MIN_FLING_VELOCITY
	// and Compose's pager snap threshold (MinFlingVelocityDp) are both
	// 400dp/s, and a point here is a dp there.
	carouselFlickVelocity = 400

	// carouselVelocityWindow is how far back from the release the drag
	// samples that measure the flick speed reach, and carouselStoppedAfter is
	// how long without movement before the release counts as a stop (zero
	// speed). Both follow Android's VelocityTracker (100ms horizon,
	// 40ms ASSUME_POINTER_STOPPED_TIME).
	carouselVelocityWindow = 100 * time.Millisecond
	carouselStoppedAfter   = 40 * time.Millisecond

	// carouselEdgeResistance divides the drag past the first or last item.
	carouselEdgeResistance = 3
)

// carouselNow is the clock the flick speed is measured with; tests replace it.
// Events are stamped when handled, as event.DragEvent carries no time (#752).
var carouselNow = time.Now

// isRTL reports whether the carousel is laid out right to left. Every
// direction read in this file goes through it. It returns the direction cached
// by the last layout (which runs in the carousel's own direction, #696) or
// looked up at the start of the current gesture, so the per-frame paths — drag
// tracking and the settle animation — never walk the tree for it.
func (c *Carousel) isRTL() bool { return c.rtl }

// dirSign is +1 when later items sit to the right of the current one, -1 under RTL.
func (c *Carousel) dirSign() float32 {
	if c.isRTL() {
		return -1
	}
	return 1
}

// ClaimsDrag takes a touch drag that starts mostly sideways and leaves one that
// starts mostly up or down to the scroll around the carousel
// (event.DragClaimer, #662).
//
// A disabled carousel claims no drag, so a swipe on it reaches the scroll
// around it, as a disabled slider's does.
func (c *Carousel) ClaimsDrag(d geo.Delta) bool {
	return !c.Disabled() && abs32(d.DX) > abs32(d.DY)
}

// Dragged moves the content with the finger once the gesture has locked to the
// horizontal axis; a gesture that starts vertical is ignored. On touch a
// vertical one never arrives (ClaimsDrag); a mouse drag still can.
func (c *Carousel) Dragged(e *event.DragEvent) {
	if c.Disabled() {
		return
	}
	if !c.dragging {
		c.dragging = true
		c.rtl = isRTLAt(c.super()) // once per gesture: a DirectionScope may hold it (#696)
		c.axis = carouselAxisNone
		c.drag = geo.Delta{}
		c.speed.reset()
	}
	c.drag.DX += e.Dragged.DX
	c.drag.DY += e.Dragged.DY
	if c.axis == carouselAxisNone {
		dx, dy := abs32(c.drag.DX), abs32(c.drag.DY)
		switch {
		case dx > dy:
			c.axis = carouselAxisHorizontal
			c.stopSettle()
			c.dragBase = c.unresisted(c.offset)
		case dy > dx:
			c.axis = carouselAxisVertical
		}
	}
	if c.axis != carouselAxisHorizontal {
		return
	}

	c.speed.add(carouselNow(), e.Time, c.drag.DX)

	c.followFinger()
}

// followFinger places the content at the gesture's finger travel, with the
// edge resistance applied.
func (c *Carousel) followFinger() {
	pitch := c.pitch()
	c.offset = geo.Max(-pitch, geo.Min(pitch, c.resisted(c.dragBase+c.drag.DX)))
	c.relayoutTrack()
}

// resisted is the offset a finger travel of raw moves the content to: past the
// first or last item it moves a carouselEdgeResistance-th as far.
func (c *Carousel) resisted(raw float32) float32 {
	if !c.hasItemRevealedBy(raw) {
		return raw / carouselEdgeResistance
	}
	return raw
}

// unresisted is the inverse of resisted: the finger travel that puts the
// content at offset off. A drag that catches content in motion starts from it,
// so a snap-back caught past the edge does not jump.
func (c *Carousel) unresisted(off float32) float32 {
	if !c.hasItemRevealedBy(off) {
		return off * carouselEdgeResistance
	}
	return off
}

// DragEnd settles a horizontal gesture. A flick (at least minSwipe long) pages
// towards the side the content was moved to reveal when it was flicked that
// way, and animates back to the current item when it was flicked back. A
// release that is not a flick pages towards that side when the content sits
// more than a fifth of the width from rest, and otherwise animates back.
func (c *Carousel) DragEnd() {
	if !c.dragging {
		return
	}
	c.release()
}

func (c *Carousel) release() {
	horizontal := c.axis == carouselAxisHorizontal
	v := c.speed.at(carouselNow())
	c.dragging = false
	c.axis = carouselAxisNone
	c.speed.reset()
	if !horizontal {
		return
	}

	off := c.offset
	var paging bool
	if abs32(c.drag.DX) >= minSwipe && abs32(v) >= carouselFlickVelocity {
		// A flick goes the way it was flicked: on to the side the content
		// was moved to reveal, or back to the current item. The offset can
		// point the other way from the finger's travel when the drag caught
		// content still settling.
		paging = off != 0 && (v < 0) == (off < 0)
	} else {
		dist := abs32(off)
		paging = dist >= minSwipe && dist > c.Size().Width/5
	}
	if !paging || !c.hasItemRevealedBy(off) {
		c.settle()
		return
	}
	forward := off < 0 // the content moves left to reveal the item on the right
	if c.isRTL() {
		forward = !forward
	}
	if forward {
		c.Next()
	} else {
		c.Previous()
	}
}

// hasItemRevealedBy reports whether an item exists on the side the content
// uncovers when it sits at offset off.
func (c *Carousel) hasItemRevealedBy(off float32) bool {
	if off == 0 {
		return true
	}
	forward := off < 0
	if c.isRTL() {
		forward = !forward
	}
	if forward {
		return c.currentItem < len(c.items)-1
	}
	return c.currentItem > 0
}

// pitch is the distance between neighbouring items' origins.
func (c *Carousel) pitch() float32 {
	return geo.Max(0, c.Size().Width-carouselControlsWidth) + c.Theme().Size(theme.SizeNamePadding)
}

// settle animates the offset back to zero, the resting place on CurrentItem,
// or snaps there when animations are off.
func (c *Carousel) settle() {
	c.stopSettle()
	if c.offset == 0 || !bellui.CurrentApp().Settings().ShowAnimations() {
		c.offset = 0
		c.relayoutTrack()
		return
	}
	from := c.offset
	var a *bellui.Animation
	a = bellui.NewAnimation(canvas.DurationMedium2, func(done float32) {
		if c.settling != a {
			return // superseded by a drag or a retarget
		}
		if done >= 1 {
			c.offset = 0
			c.settling = nil
		} else {
			c.offset = from * (1 - done)
		}
		c.relayoutTrack()
	})
	a.Curve = bellui.AnimationEaseStandard
	c.settling = a
	a.Start()
}

func (c *Carousel) stopSettle() {
	if a := c.settling; a != nil {
		c.settling = nil
		a.Stop()
	}
}

// relayoutTrack repositions the items for the current offset without
// refreshing the controls.
func (c *Carousel) relayoutTrack() {
	// A settle can outlive the renderer (the carousel removed); do not build one for it.
	cr, ok := cache.CachedRenderer(c.super())
	if !ok {
		return
	}
	r, ok := cr.(*carouselRenderer)
	if !ok {
		return
	}
	r.layoutTrack()
	canvas.Refresh(r.track)
}

func abs32(f float32) float32 { return float32(math.Abs(float64(f))) }

func (c *Carousel) MinSize() geo.Size {
	c.ExtendBaseWidget(c)
	return c.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (c *Carousel) HeightForWidth(width float32) float32 {
	c.ExtendBaseWidget(c)
	return c.BaseWidget.HeightForWidth(width)
}

// carouselControlsWidth is the horizontal space the navigation buttons take,
// split evenly between the two sides of the item track.
const carouselControlsWidth = 80

func (c *Carousel) CreateRenderer() core.WidgetRenderer {
	c.ExtendBaseWidget(c)
	// The items sit on a clipped track so a neighbour sliding in during a
	// drag is cut at the track's edge rather than drawn over the buttons.
	track := bellui.NewContainer(nil, c.items...)
	track.SetClipToBounds(true)
	objects := []core.CanvasObject{track}

	dots := newCarouselDots(len(c.items))
	for _, dot := range dots {
		objects = append(objects, dot)
	}

	// Navigation buttons.
	var prevBtn, nextBtn *IconButton
	prevBtn = NewIconButton(theme.NavigateBackIcon(), func() {
		c.Previous()
		if c.currentItem == 0 {
			passFocus(prevBtn, nextBtn)
		}
	})
	prevBtn.style = IconButtonStyleFilledTonal
	prevBtn.SetAccessibilityLabel(lang.L("Previous"))
	nextBtn = NewIconButton(theme.NavigateNextIcon(), func() {
		c.Next()
		if c.currentItem >= len(c.items)-1 {
			passFocus(nextBtn, prevBtn)
		}
	})
	nextBtn.style = IconButtonStyleFilledTonal
	nextBtn.SetAccessibilityLabel(lang.L("Next"))
	objects = append(objects, prevBtn, nextBtn)

	r := &carouselRenderer{
		BaseRenderer: internalWidget.NewBaseRenderer(objects),
		track:        track,
		dots:         dots,
		prevBtn:      prevBtn,
		nextBtn:      nextBtn,
		carousel:     c,
	}
	r.Refresh()
	return r
}

// passFocus moves the keyboard focus from a button that is about to hide, at the
// first or last item, to the other one. A hidden button would keep it, and the
// next Tab would start again at the top of the window.
func passFocus(from, to *IconButton) {
	c := bellui.CurrentApp().Driver().CanvasForObject(from)
	if c == nil || c.Focused() != event.Focusable(from) {
		return
	}
	c.Focus(to)
}

type carouselRenderer struct {
	internalWidget.BaseRenderer
	track    *bellui.Container
	dots     []*canvas.Circle
	prevBtn  *IconButton
	nextBtn  *IconButton
	carousel *Carousel
}

func (r *carouselRenderer) MinSize() geo.Size {
	if len(r.carousel.items) == 0 {
		return geo.NewSize(200, 150)
	}
	max := r.carousel.items[0].MinSize()
	for _, item := range r.carousel.items[1:] {
		min := item.MinSize()
		if min.Width > max.Width {
			max.Width = min.Width
		}
		if min.Height > max.Height {
			max.Height = min.Height
		}
	}
	return geo.NewSize(max.Width+carouselControlsWidth, max.Height+32) // nav buttons + dots
}

func (r *carouselRenderer) HeightForWidth(width float32) float32 {
	if len(r.carousel.items) == 0 {
		return r.MinSize().Height
	}
	height := float32(0)
	for _, item := range r.carousel.items {
		height = geo.Max(height, item.HeightForWidth(geo.Max(0, width-carouselControlsWidth)))
	}
	return height + 32 // dots
}

func (r *carouselRenderer) Layout(size geo.Size) {
	// Layout runs in the carousel's direction (a layout walk, or Refresh's
	// inDirectionOf), so the ambient direction is the right one to cache.
	r.carousel.rtl = lang.IsRTLDirection()
	contentH := size.Height - 32 // space for dots

	r.track.Move(geo.NewPos(carouselControlsWidth/2, 0))
	r.track.Resize(geo.NewSize(geo.Max(0, size.Width-carouselControlsWidth), contentH))
	r.layoutTrack()

	// Nav buttons.
	r.prevBtn.Resize(geo.NewSize(32, 32))
	r.prevBtn.Move(geo.NewPos(4, contentH/2-16))
	r.nextBtn.Resize(geo.NewSize(32, 32))
	r.nextBtn.Move(geo.NewPos(size.Width-36, contentH/2-16))

	// Dots.
	dotSize := float32(8)
	dotGap := float32(8)
	totalDotsW := float32(len(r.dots))*(dotSize+dotGap) - dotGap
	startX := (size.Width - totalDotsW) / 2
	for i, dot := range r.dots {
		dot.Resize(geo.NewSize(dotSize, dotSize))
		dot.Move(geo.NewPos(startX+float32(i)*(dotSize+dotGap), contentH+12))
	}

	// Under RTL reflect the controls: prev/next swap sides and the dots reverse.
	// The centred track maps onto itself; the items inside it are placed in
	// reading order by layoutTrack.
	mirrorIfRTL(r.Objects(), size.Width)
}

// layoutTrack places each item on the track, one pitch apart in reading order
// and shifted by the carousel's drag/settle offset, and shows only the items
// that overlap the track: at rest the current one, during a drag or settle
// also the neighbour sliding in.
func (r *carouselRenderer) layoutTrack() {
	c := r.carousel
	size := r.track.Size()
	pitch := c.pitch()
	sign := c.dirSign()
	for i, item := range c.items {
		x := sign*float32(i-c.currentItem)*pitch + c.offset
		visible := i == c.currentItem // before the first layout the track has no width
		if size.Width > 0 {
			visible = x < size.Width && x+size.Width > 0
		}
		if !visible {
			item.Hide()
			continue
		}
		item.Move(geo.NewPos(x, 0))
		item.Resize(size)
		item.Show()
	}
}

// newCarouselDots makes the page indicator, one dot per item.
func newCarouselDots(n int) []*canvas.Circle {
	dots := make([]*canvas.Circle, n)
	for i := range dots {
		dots[i] = &canvas.Circle{}
	}
	return dots
}

// syncItems puts the items the carousel has now on the track (#761), and makes
// new dots when there are more or fewer.
func (r *carouselRenderer) syncItems() {
	c := r.carousel
	kids.Set(r.track, c.items)
	if len(r.dots) == len(c.items) {
		return
	}
	r.dots = newCarouselDots(len(c.items))
	objects := []core.CanvasObject{r.track}
	for _, dot := range r.dots {
		objects = append(objects, dot)
	}
	r.SetObjects(append(objects, r.prevBtn, r.nextBtn))
}

func (r *carouselRenderer) Refresh() {
	r.syncItems()
	th := r.carousel.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	disabled := r.carousel.Disabled()
	current, other := theme.ColorNamePrimary, theme.ColorNameOutlineVariant
	if disabled {
		current, other = theme.ColorNameDisabled, theme.ColorNameDisabledButton
	}
	for i, dot := range r.dots {
		if i == r.carousel.currentItem {
			dot.SetFillColor(th.Color(current, v))
		} else {
			dot.SetFillColor(th.Color(other, v))
		}
		dot.Refresh()
	}

	// The buttons are the carousel's own: they go with it.
	for _, b := range []*IconButton{r.prevBtn, r.nextBtn} {
		if disabled && !b.Disabled() {
			b.Disable()
		} else if !disabled && b.Disabled() {
			b.Enable()
		}
	}

	// Hide prev/next at boundaries.
	if r.carousel.currentItem == 0 {
		r.prevBtn.Hide()
	} else {
		r.prevBtn.Show()
	}
	if r.carousel.currentItem >= len(r.carousel.items)-1 {
		r.nextBtn.Hide()
	} else {
		r.nextBtn.Show()
	}

	// Outside a layout walk (Next, Previous, a swipe), so lay out in the
	// carousel's own direction, not the global one (#696).
	inDirectionOf(r.carousel.super(), func() { r.Layout(r.carousel.Size()) })
	canvas.Refresh(r.carousel.super())
}
