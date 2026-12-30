package widget

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/theme"
)

// ScrollDirection represents the directions in which a Scroll can scroll its child content.
type ScrollDirection = bellui.ScrollDirection

// Constants for valid values of ScrollDirection.
const (
	// ScrollBoth supports horizontal and vertical scrolling.
	ScrollBoth ScrollDirection = iota
	// ScrollHorizontalOnly specifies the scrolling should only happen left to right.
	ScrollHorizontalOnly
	// ScrollVerticalOnly specifies the scrolling should only happen top to bottom.
	ScrollVerticalOnly
	// ScrollNone turns off scrolling for this container.
	//
	// Since: 1.0
	ScrollNone
)

type scrollBarOrientation int

// We default to vertical as 0 due to that being the original orientation offered
const (
	scrollBarOrientationVertical   scrollBarOrientation = 0
	scrollBarOrientationHorizontal scrollBarOrientation = 1
	scrollContainerMinSize                              = float32(32) // TODO consider the smallest useful scroll view?
)

type scrollBarRenderer struct {
	BaseRenderer
	scrollBar  *scrollBar
	background *canvas.Rectangle
	minSize    geo.Size
}

func (r *scrollBarRenderer) Layout(size geo.Size) {
	if !r.scrollBar.area.expanded() {
		// The bar widget keeps the full (wide) size so a finger or pointer
		// can grab anywhere across it, but until hovered (never, on touch)
		// only a thin visual strip is drawn flush to the Scroll's outer edge:
		// the right one, or the left one under right-to-left, where the
		// vertical bar sits (#1496). This decouples the grabbable hit area from the drawn bar, so the wide
		// target neither obscures the content's edge nor needs a pixel-exact
		// approach flight to hit (pre-rebrand tracker #17, pre-rebrand tracker #449).
		thin := theme.CurrentForWidget(r.scrollBar).Size(theme.SizeNameScrollBarSmall)
		switch r.scrollBar.orientation {
		case scrollBarOrientationHorizontal:
			r.background.Move(geo.NewPos(0, size.Height-thin))
			r.background.Resize(geo.NewSize(size.Width, thin))
		default:
			x := size.Width - thin
			if lang.IsRTLDirection() {
				x = 0
			}
			r.background.Move(geo.NewPos(x, 0))
			r.background.Resize(geo.NewSize(thin, size.Height))
		}
		return
	}
	r.background.Move(geo.NewPos(0, 0))
	r.background.Resize(size)
}

func (r *scrollBarRenderer) MinSize() geo.Size {
	return r.minSize
}

func (r *scrollBarRenderer) Refresh() {
	th := theme.CurrentForWidget(r.scrollBar)
	v := bellui.CurrentApp().Settings().ThemeVariant()

	r.background.SetFillColor(th.Color(theme.ColorNameScrollBar, v))
	r.background.SetCornerRadius(th.Size(theme.SizeNameScrollBarRadius))
	// The bar widget size no longer changes on hover (the hit area is
	// permanently wide), so re-run the layout here to toggle between the
	// thin idle visual and the full-width hovered one (pre-rebrand tracker #449).
	r.Layout(r.scrollBar.Size())
	r.background.Refresh()
}

var (
	_ event.Hoverable = (*scrollBar)(nil)
	_ event.Draggable = (*scrollBar)(nil)
)

type scrollBar struct {
	Base
	area            *scrollBarArea
	draggedDistance float32
	dragStart       float32
	orientation     scrollBarOrientation
}

func (b *scrollBar) CreateRenderer() core.WidgetRenderer {
	th := theme.CurrentForWidget(b)
	v := bellui.CurrentApp().Settings().ThemeVariant()

	background := canvas.NewRectangle(th.Color(theme.ColorNameScrollBar, v))
	background.SetCornerRadius(th.Size(theme.SizeNameScrollBarRadius))
	r := &scrollBarRenderer{
		scrollBar:  b,
		background: background,
	}
	r.SetObjects([]core.CanvasObject{background})
	return r
}

func (b *scrollBar) Cursor() desktop.Cursor {
	return desktop.DefaultCursor
}

func (b *scrollBar) DragEnd() {
	b.area.isDragging = false

	if bellui.CurrentDevice().IsMobile() {
		b.area.HoverOut()
		return
	}
	b.area.Refresh()
}

func (b *scrollBar) Dragged(e *event.DragEvent) {
	if b.area.scroll.refuses() {
		return
	}
	if !b.area.isDragging {
		b.area.isDragging = true
		b.area.HoverIn(nil)

		switch b.orientation {
		case scrollBarOrientationHorizontal:
			b.dragStart = b.Position().X
		case scrollBarOrientationVertical:
			b.dragStart = b.Position().Y
		}
		b.draggedDistance = 0
	}

	switch b.orientation {
	case scrollBarOrientationHorizontal:
		b.draggedDistance += e.Dragged.DX
	case scrollBarOrientationVertical:
		b.draggedDistance += e.Dragged.DY
	}
	b.area.moveBar(b.draggedDistance+b.dragStart, b.Size())
}

func (b *scrollBar) HoverIn(e *event.HoverEvent) {
	if b.area.scroll.refuses() {
		return
	}
	b.area.HoverIn(e)
}

func (b *scrollBar) HoverMoved(*event.HoverEvent) {
}

func (b *scrollBar) HoverOut() {
	b.area.HoverOut()
}

func newScrollBar(area *scrollBarArea) *scrollBar {
	b := &scrollBar{area: area, orientation: area.orientation}
	b.ExtendBaseWidget(b)
	return b
}

// expanded reports whether the bar should draw at its full width: a pointer
// hover or an active drag. Touch devices have no hover, so their bar visual
// stays thin permanently.
//
// The *hit area* is a separate concern and is always full width on every
// device: a small (~3px) target is nearly impossible to hit with a finger
// (pre-rebrand tracker #17) and needs a pixel-exact approach with a mouse — wasm-in-browser
// especially, where the idle grab strip was ~6px before hover could grow it
// (pre-rebrand tracker #449). The renderers draw the thin idle visual inside the wide widget, so
// the wide target no longer obscures the content's edge.
func (a *scrollBarArea) expanded() bool {
	if bellui.CurrentDevice().IsMobile() {
		return false
	}
	return a.isMouseIn || a.isDragging
}

type scrollBarAreaRenderer struct {
	BaseRenderer
	area       *scrollBarArea
	bar        *scrollBar
	background *canvas.Rectangle
}

func (r *scrollBarAreaRenderer) Layout(size geo.Size) {
	r.layoutWithTheme(theme.CurrentForWidget(r.area), size)
}

func (r *scrollBarAreaRenderer) layoutWithTheme(th bellui.Theme, size geo.Size) {
	var barHeight, barWidth, barX, barY float32
	var bkgHeight, bkgWidth, bkgX, bkgY float32
	switch r.area.orientation {
	case scrollBarOrientationHorizontal:
		barWidth, barHeight, barX, barY = r.barSizeAndOffset(th, r.area.scroll.offset.X, r.area.scroll.contentSize().Width, r.area.scroll.Size().Width)
		r.area.barLeadingEdge = barX
		r.area.barTrailingEdge = barX + barWidth
		bkgWidth, bkgHeight, bkgX, bkgY = size.Width, barHeight, 0, barY
	default:
		barHeight, barWidth, barY, barX = r.barSizeAndOffset(th, r.area.scroll.offset.Y, r.area.scroll.contentSize().Height, r.area.scroll.Size().Height)
		r.area.barLeadingEdge = barY
		r.area.barTrailingEdge = barY + barHeight
		bkgWidth, bkgHeight, bkgX, bkgY = barWidth, size.Height, barX, 0
	}
	r.bar.Move(geo.NewPos(barX, barY))
	r.bar.Resize(geo.NewSize(barWidth, barHeight))
	r.background.Move(geo.NewPos(bkgX, bkgY))
	r.background.Resize(geo.NewSize(bkgWidth, bkgHeight))
}

func (r *scrollBarAreaRenderer) MinSize() geo.Size {
	// The area is permanently the full bar width: the hit target stays
	// grabbable without a hover dance, and layouts that reserve bar space
	// (Scroll.SetReserveBarSpace) no longer re-wrap when a hover used to grow
	// the area (pre-rebrand tracker #449).
	barSize := theme.CurrentForWidget(r.area).Size(theme.SizeNameScrollBar)
	return geo.NewSquareSize(barSize)
}

func (r *scrollBarAreaRenderer) Refresh() {
	th := theme.CurrentForWidget(r.area)
	r.bar.Refresh()
	r.background.SetFillColor(th.Color(theme.ColorNameScrollBarBackground, bellui.CurrentApp().Settings().ThemeVariant()))
	// The full-width track shows only while the bar draws expanded; over the
	// thin idle (and touch) visual it would re-obscure the content edge the
	// wide invisible hit area just freed (pre-rebrand tracker #17).
	ShowIf(r.background, r.area.expanded())
	r.layoutWithTheme(th, r.area.Size())
	canvas.Refresh(r.bar)
	canvas.Refresh(r.background)
}

func (r *scrollBarAreaRenderer) barSizeAndOffset(th bellui.Theme, contentOffset, contentLength, scrollLength float32) (length, width, lengthOffset, widthOffset float32) {
	scrollBarSize := th.Size(theme.SizeNameScrollBar)
	if scrollLength < contentLength {
		portion := scrollLength / contentLength
		length = float32(int(scrollLength)) * portion
		// Keep the thumb grabbable however long the content is: on a 50k-line
		// document the proportional length is sub-pixel, and platform
		// scrollbars all apply a floor (pre-rebrand tracker #449). Themes without the token fall
		// back to the historical floor of one bar width. The floor is capped
		// at half the track so a short scroll area always keeps room to drag.
		minThumb := th.Size(theme.SizeNameScrollBarMinThumb)
		if minThumb <= 0 {
			minThumb = scrollBarSize
		}
		length = geo.Max(length, geo.Min(minThumb, scrollLength/2))
	} else {
		length = scrollLength
	}
	if contentOffset != 0 {
		lengthOffset = (scrollLength - length) * (contentOffset / (contentLength - scrollLength))
	}
	// The bar widget is always full width — the wide hit target — while the
	// thin idle visual is drawn inside it by the bar's renderer (pre-rebrand tracker #449).
	width = scrollBarSize
	return length, width, lengthOffset, widthOffset
}

var (
	_ event.Hoverable = (*scrollBarArea)(nil)
	_ event.Tappable  = (*scrollBarArea)(nil)
	_ event.Draggable = (*scrollBarArea)(nil)
)

type scrollBarArea struct {
	Base

	isDragging  bool
	isMouseIn   bool
	scroll      *Scroll
	bar         *scrollBar
	orientation scrollBarOrientation

	// updated from renderer Layout
	// coordinates Y in vertical orientation, X in horizontal
	barLeadingEdge  float32
	barTrailingEdge float32
}

func (a *scrollBarArea) CreateRenderer() core.WidgetRenderer {
	th := theme.CurrentForWidget(a)
	v := bellui.CurrentApp().Settings().ThemeVariant()
	a.bar = newScrollBar(a)
	background := canvas.NewRectangle(th.Color(theme.ColorNameScrollBarBackground, v))
	ShowIf(background, a.expanded())
	return &scrollBarAreaRenderer{BaseRenderer: NewBaseRenderer([]core.CanvasObject{background, a.bar}), area: a, bar: a.bar, background: background}
}

// Tapped scrolls the content so the bar centers on the tap point ("jump to
// the spot that's clicked"). Earlier versions paged by nearly a viewport per
// click when the macOS "jump to the next page" preference was active; the
// jump is now unconditional on every platform — in large documents a page is
// a barely visible thumb movement, and paging to a distant position takes
// dozens of clicks.
func (a *scrollBarArea) Tapped(e *event.PointEvent) {
	if a.scroll.refuses() {
		return
	}
	barSize := a.bar.Size()
	switch a.orientation {
	case scrollBarOrientationHorizontal:
		if e.Position.X < a.barLeadingEdge || e.Position.X > a.barTrailingEdge {
			a.moveBar(geo.Max(0, e.Position.X-barSize.Width/2), barSize)
		}
	case scrollBarOrientationVertical:
		if e.Position.Y < a.barLeadingEdge || e.Position.Y > a.barTrailingEdge {
			a.moveBar(geo.Max(0, e.Position.Y-barSize.Height/2), barSize)
		}
	}
}

// Dragged makes a drag that starts on the track (not on the bar itself) warp
// the bar to be centered at the pointer and keep it tracking the pointer, the
// drag-through companion of the jump in Tapped. Drags that start on the bar
// are delivered to the bar widget instead and move it relatively.
func (a *scrollBarArea) Dragged(e *event.DragEvent) {
	if a.scroll.refuses() {
		return
	}
	if !a.isDragging {
		a.isDragging = true
		a.scroll.refreshBars()
	}

	barSize := a.bar.Size()
	switch a.orientation {
	case scrollBarOrientationHorizontal:
		a.moveBar(e.Position.X-barSize.Width/2, barSize)
	default:
		a.moveBar(e.Position.Y-barSize.Height/2, barSize)
	}
}

func (a *scrollBarArea) DragEnd() {
	a.isDragging = false

	if bellui.CurrentDevice().IsMobile() {
		a.HoverOut()
		return
	}
	a.Refresh()
}

func (a *scrollBarArea) HoverIn(*event.HoverEvent) {
	if a.scroll.refuses() {
		return
	}
	a.isMouseIn = true
	a.scroll.refreshBars()
}

func (a *scrollBarArea) HoverMoved(*event.HoverEvent) {
}

func (a *scrollBarArea) HoverOut() {
	a.isMouseIn = false
	if a.isDragging {
		return
	}

	a.scroll.refreshBars()
}

func (a *scrollBarArea) moveBar(offset float32, barSize geo.Size) {
	oldX := a.scroll.offset.X
	oldY := a.scroll.offset.Y
	switch a.orientation {
	case scrollBarOrientationHorizontal:
		a.scroll.offset.X = a.computeScrollOffset(barSize.Width, offset, a.scroll.Size().Width, a.scroll.contentSize().Width)
	default:
		a.scroll.offset.Y = a.computeScrollOffset(barSize.Height, offset, a.scroll.Size().Height, a.scroll.contentSize().Height)
	}
	if a.scroll.offset.X != oldX || a.scroll.offset.Y != oldY {
		a.scroll.notifyScrolled(a.scroll.offset)
	}
	a.scroll.refreshWithoutOffsetUpdate()
}

func (a *scrollBarArea) computeScrollOffset(length, offset, scrollLength, contentLength float32) float32 {
	maxOffset := scrollLength - length
	if offset < 0 {
		offset = 0
	} else if offset > maxOffset {
		offset = maxOffset
	}
	ratio := offset / maxOffset
	scrollOffset := ratio * (contentLength - scrollLength)
	return scrollOffset
}

func newScrollBarArea(scroll *Scroll, orientation scrollBarOrientation) *scrollBarArea {
	a := &scrollBarArea{scroll: scroll, orientation: orientation}
	a.ExtendBaseWidget(a)
	return a
}

type scrollContainerRenderer struct {
	BaseRenderer
	scroll                  *Scroll
	listed                  core.CanvasObject // the content in Objects, or nil
	vertArea                *scrollBarArea
	horizArea               *scrollBarArea
	leftShadow, rightShadow *Shadow
	topShadow, bottomShadow *Shadow
	oldMinSize              geo.Size
	laidOut                 scrollArrangement // what the last Layout went by
	// barStrip is the width Layout last took off the content for the
	// vertical bar (SetReserveBarSpace), or 0 (#1496).
	barStrip float32
}

// scrollArrangement is what decides, beside the sizes, how the content is laid out.
type scrollArrangement struct {
	content         core.CanvasObject
	direction       ScrollDirection
	reserveBarSpace bool
}

func (s *Scroll) arrangement() scrollArrangement {
	return scrollArrangement{s.content, s.direction, s.reserveBarSpace}
}

// syncContent lists the content that is set now, which is the first object, in front
// of the shadows and bars. A Scroll without content lists only those.
func (r *scrollContainerRenderer) syncContent() {
	if r.listed == r.scroll.content {
		return
	}
	objects := r.Objects()
	if r.listed != nil {
		objects = objects[1:]
	}
	r.listed = r.scroll.content
	if r.listed != nil {
		objects = append([]core.CanvasObject{r.listed}, objects...)
	}
	r.SetObjects(objects)
}

func (r *scrollContainerRenderer) layoutBars(size geo.Size) {
	scrollerSize := r.scroll.Size()
	if r.scroll.direction == ScrollVerticalOnly || r.scroll.direction == ScrollBoth {
		r.vertArea.Resize(geo.NewSize(r.vertArea.MinSize().Width, size.Height))
		// The vertical bar is on the right, or on the left under
		// right-to-left, as Flutter and Android place it (#1496).
		x := scrollerSize.Width - r.vertArea.Size().Width
		if lang.IsRTLDirection() {
			x = 0
		}
		r.vertArea.Move(geo.NewPos(x, 0))
		r.topShadow.Resize(geo.NewSize(size.Width, 0))
		r.bottomShadow.Resize(geo.NewSize(size.Width, 0))
		r.bottomShadow.Move(geo.NewPos(0, scrollerSize.Height))
	}

	if r.scroll.direction == ScrollHorizontalOnly || r.scroll.direction == ScrollBoth {
		r.horizArea.Resize(geo.NewSize(size.Width, r.horizArea.MinSize().Height))
		r.horizArea.Move(geo.NewPos(0, scrollerSize.Height-r.horizArea.Size().Height))
		r.leftShadow.Resize(geo.NewSize(0, size.Height))
		r.rightShadow.Resize(geo.NewSize(0, size.Height))
		r.rightShadow.Move(geo.NewPos(scrollerSize.Width, 0))
	}

	r.scroll.pinToRTLStart()    // start RTL horizontal content at its right edge
	r.scroll.updateOffset(0, 0) // clamp offset to valid range after content resize
	r.updatePosition()
}

func (r *scrollContainerRenderer) Layout(size geo.Size) {
	r.laidOut = r.scroll.arrangement()
	c := r.scroll.content
	if c == nil {
		r.barStrip = 0
		r.layoutBars(size)
		return
	}
	minWidth := c.MinSize().Width
	if f, ok := c.(core.WidthForHeighter); ok && r.scroll.direction == ScrollHorizontalOnly {
		minWidth = geo.Max(minWidth, f.WidthForHeight(size.Height)) // it has all the width it likes
	}
	// The size of the content at a width: as tall as it needs to be there.
	at := func(width float32) geo.Size { return geo.NewSize(width, c.HeightForWidth(width)) }

	// On touch devices the scrollbar overlays the content's edge (drawn
	// on top) instead of reserving layout space, so content keeps its full
	// width and text does not reflow narrower just because the bar is wide
	// enough to grab. On desktop the bar reserves space so it never overlaps
	// content.
	dir := r.scroll.direction
	var content geo.Size
	if r.scroll.reserveBarSpace && !bellui.CurrentDevice().IsMobile() &&
		(dir == ScrollVerticalOnly || dir == ScrollBoth) && minWidth <= size.Width {
		// Reserve space for the vertical scrollbar when content overflows
		// vertically but adapts to available width (e.g., wrapped text).
		// Without this, the scrollbar renders on top of content, clipping
		// its edge and causing text to wrap too late. Under right-to-left
		// the strip is on the left, and updatePosition places the content
		// after it (#1496).
		//
		// Text is wrapped anew for each width asked about, and once more if it
		// is not laid out at the last of them. So ask about the full width and
		// then, if the content does not fit there, about the narrower one.
		// Content that was much taller than the scroller is asked about the
		// narrower one alone: if it is still more than twice as tall there, it
		// does not fit at the full width either (#2161).
		narrow := geo.Max(minWidth, size.Width-r.vertArea.MinSize().Width)
		if c.Size().Height > size.Height*2 {
			content = at(narrow)
		}
		if content.Height <= size.Height*2 {
			content = at(size.Width)
			if content.Height > size.Height {
				content = at(narrow)
			}
		}
		r.barStrip = size.Width - content.Width
	} else {
		content = at(geo.Max(minWidth, size.Width))
		r.barStrip = 0
	}

	c.Resize(geo.NewSize(content.Width, geo.Max(content.Height, size.Height)))
	r.layoutBars(size)
}

func (r *scrollContainerRenderer) MinSize() geo.Size {
	return r.scroll.MinSize()
}

func (r *scrollContainerRenderer) Refresh() {
	r.horizArea.Refresh()
	r.vertArea.Refresh()
	r.leftShadow.Refresh()
	r.topShadow.Refresh()
	r.rightShadow.Refresh()
	r.bottomShadow.Refresh()

	r.syncContent()
	size := r.scroll.Size()
	newMin := r.scroll.contentMinSize()
	if r.laidOut == r.scroll.arrangement() &&
		r.oldMinSize == newMin && r.oldMinSize == r.scroll.contentSize() &&
		(size.Width <= r.oldMinSize.Width && size.Height <= r.oldMinSize.Height) {
		r.layoutBars(size)
		return
	}

	r.oldMinSize = newMin
	r.Layout(size)
}

func (r *scrollContainerRenderer) handleAreaVisibility(contentSize, scrollSize float32, area *scrollBarArea) {
	if contentSize <= scrollSize {
		area.Hide()
	} else if r.scroll.Visible() {
		area.Show()
	}
}

func (r *scrollContainerRenderer) handleShadowVisibility(offset, contentSize, scrollSize float32, shadowStart core.CanvasObject, shadowEnd core.CanvasObject) {
	if !r.scroll.Visible() {
		return
	}
	if r.scroll.hideShadows {
		shadowStart.Hide()
		shadowEnd.Hide()
		return
	}
	if offset > 0 {
		shadowStart.Show()
	} else {
		shadowStart.Hide()
	}
	if offset < contentSize-scrollSize {
		shadowEnd.Show()
	} else {
		shadowEnd.Hide()
	}
}

func (r *scrollContainerRenderer) updatePosition() {
	scrollSize := r.scroll.Size()
	contentSize := r.scroll.contentSize()

	if c := r.scroll.content; c != nil {
		c.Move(geo.NewPos(r.contentX()-r.scroll.offset.X, -r.scroll.offset.Y))
	}

	if r.scroll.direction == ScrollVerticalOnly || r.scroll.direction == ScrollBoth {
		r.handleAreaVisibility(contentSize.Height, scrollSize.Height, r.vertArea)
		r.handleShadowVisibility(r.scroll.offset.Y, contentSize.Height, scrollSize.Height, r.topShadow, r.bottomShadow)
		cache.Renderer(r.vertArea).Layout(scrollSize)
	} else {
		r.vertArea.Hide()
		r.topShadow.Hide()
		r.bottomShadow.Hide()
	}
	if r.scroll.direction == ScrollHorizontalOnly || r.scroll.direction == ScrollBoth {
		r.handleAreaVisibility(contentSize.Width, scrollSize.Width, r.horizArea)
		r.handleShadowVisibility(r.scroll.offset.X, contentSize.Width, scrollSize.Width, r.leftShadow, r.rightShadow)
		cache.Renderer(r.horizArea).Layout(scrollSize)
	} else {
		r.horizArea.Hide()
		r.leftShadow.Hide()
		r.rightShadow.Hide()
	}

	if r.scroll.direction != ScrollHorizontalOnly {
		canvas.Refresh(r.vertArea) // this is required to force the canvas to update, we have no "Redraw()"
	} else {
		canvas.Refresh(r.horizArea) // this is required like above but if we are horizontal
	}
}

// contentX is where the content's left edge sits when it is not scrolled
// horizontally. It is 0, except under right-to-left with a strip reserved for
// the vertical bar: the bar and its strip are then on the left, and the content
// starts after the strip, so it still ends at the Scroll's right edge (#1496).
// The strip is the one Layout reserved, not the difference between the two
// widths: a Scroll's owner may size its content itself, as Table does with
// its header clips, and such content stays where it is put.
func (r *scrollContainerRenderer) contentX() float32 {
	if !lang.IsRTLDirection() {
		return 0
	}
	return r.barStrip
}

// Scroll defines a container that is smaller than its content. Its offset is how far
// the content is scrolled.
type Scroll struct {
	Base
	minSize         geo.Size
	direction       ScrollDirection
	content         core.CanvasObject
	offset          geo.Position
	reserveBarSpace bool
	hideShadows     bool
	inert           func() bool

	onScrolled        func(geo.Position)
	scrolledListeners listen.List[func(geo.Position)]

	// rtlPinned records that the initial right-edge position has been applied (or
	// superseded by an explicit scroll) under a right-to-left layout, so it is
	// done at most once and never fights a later user scroll.
	rtlPinned bool
}

// DrawsDisabledLook reports that the paint walk leaves a Scroll's own drawing,
// its bars and shadows, as it is under a disabled container, as it was before
// #1393; the widgets it scrolls are dimmed or not by their own looks. A
// disabled collection stops its scrolling itself (SetInert, #1215).
//
// Since: 1.3
func (s *Scroll) DrawsDisabledLook() bool { return true }

// notifyScrolled tells the handler and then the listeners of an offset change.
// Callers invoke it only when the offset has actually moved.
func (s *Scroll) notifyScrolled(offset geo.Position) {
	if s.onScrolled != nil {
		s.onScrolled(offset)
	}
	s.scrolledListeners.Each(func(f func(geo.Position)) { f(offset) })
}

// contentMinSize is the content's MinSize, and none without content.
func (s *Scroll) contentMinSize() geo.Size {
	if s.content == nil {
		return geo.Size{}
	}
	return s.content.MinSize()
}

func (s *Scroll) contentSize() geo.Size {
	if s.content == nil {
		return geo.Size{}
	}
	return s.content.Size()
}

func (s *Scroll) contentHeight(width float32) float32 {
	if s.content == nil {
		return 0
	}
	return s.content.HeightForWidth(width)
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (s *Scroll) CreateRenderer() core.WidgetRenderer {
	scr := &scrollContainerRenderer{
		scroll: s,
	}
	scr.vertArea = newScrollBarArea(s, scrollBarOrientationVertical)
	scr.topShadow = NewShadow(ShadowBottom, SubmergedContentLevel)
	scr.bottomShadow = NewShadow(ShadowTop, SubmergedContentLevel)
	scr.horizArea = newScrollBarArea(s, scrollBarOrientationHorizontal)
	scr.leftShadow = NewShadow(ShadowRight, SubmergedContentLevel)
	scr.rightShadow = NewShadow(ShadowLeft, SubmergedContentLevel)
	scr.SetObjects([]core.CanvasObject{
		scr.topShadow, scr.bottomShadow, scr.leftShadow, scr.rightShadow,
		scr.vertArea, scr.horizArea,
	})
	scr.syncContent()
	scr.updatePosition()

	return scr
}

// ScrollToBottom will scroll content to container bottom - to show latest info which end user just added.
// Like every programmatic scroll it reports the move, as a user scroll does.
func (s *Scroll) ScrollToBottom() {
	// Past the end; moveTo clamps it to the true bottom. Only a real move
	// supersedes the RTL start pin: before the first layout there is no start
	// yet, and the horizontal offset is not the caller's to choose here.
	if s.moveTo(geo.NewPos(s.offset.X, s.contentMinSize().Height)) && !s.Size().IsZero() {
		s.rtlPinned = true
	}
}

// ScrollToTop will scroll content to container top.
// Like every programmatic scroll it reports the move, as a user scroll does.
func (s *Scroll) ScrollToTop() {
	s.ScrollToOffset(geo.Position{})
}

// MinSize returns the smallest size this widget can shrink to
func (s *Scroll) MinSize() geo.Size {
	min := geo.NewSize(scrollContainerMinSize, scrollContainerMinSize).Max(s.minSize)
	switch s.direction {
	case ScrollHorizontalOnly:
		min.Height = geo.Max(min.Height, s.contentMinSize().Height)
	case ScrollVerticalOnly:
		min.Width = geo.Max(min.Width, s.contentMinSize().Width)
	case ScrollNone:
		return s.contentMinSize()
	}
	return min
}

// HeightForWidth is the height of MinSize, or in a direction that does not
// scroll vertically, the height the content needs at width.
//
// Since: 2.0
func (s *Scroll) HeightForWidth(width float32) float32 {
	min := s.MinSize()
	if impl := s.super(); impl != nil {
		if own := impl.MinSize(); own != min {
			return own.Height // of the widget that embeds the Scroll, if one does
		}
	}
	switch s.direction {
	case ScrollNone:
		return s.contentHeight(width)
	case ScrollHorizontalOnly:
		// The content is at least as wide as it needs, as in Layout.
		height := s.contentHeight(geo.Max(width, s.contentMinSize().Width))
		return geo.Max(geo.Max(scrollContainerMinSize, s.minSize.Height), height)
	}
	return min.Height
}

// SetMinSize specifies a minimum size for this scroll container.
// If the specified size is larger than the content size then scrolling will not be enabled
// This can be helpful to appear larger than default if the layout is collapsing this widget.
func (s *Scroll) SetMinSize(size geo.Size) {
	if s.minSize != size {
		s.node.Remeasure()
	}
	s.minSize = size
}

// Refresh causes this widget to be redrawn in it's current state
func (s *Scroll) Refresh() {
	defer s.node.DoneRefreshing(s.node.Refreshing()) // the refreshes below may be quiet
	s.refreshBars()

	if s.content != nil {
		s.content.Refresh()
	}
}

// Resize is called when this scroller should change size. We refresh to ensure the scroll bars are updated.
func (s *Scroll) Resize(sz geo.Size) {
	if sz == s.Size() {
		return
	}

	defer s.node.Quiet(s.node.Quiet(s.scrollsVertically()))
	s.Base.Resize(sz)
	s.refreshBars()
}

// ScrollToOffset will update the location of the content of this scroll container.
// The offset is clamped to the content, and a resulting move is reported
// to the handler and the listeners, as a user scroll is. Before the Scroll has a
// size it keeps the offset, and clamps it once it is laid out.
//
// Since: 1.0
func (s *Scroll) ScrollToOffset(p geo.Position) {
	if s.offset == p {
		return
	}

	s.rtlPinned = true // explicit positioning supersedes the initial right-edge pin
	s.moveTo(p)
}

// moveTo sets the offset to p, clamped to the content, refreshes, and reports
// a resulting move. It returns whether the offset changed.
func (s *Scroll) moveTo(p geo.Position) bool {
	old := s.offset
	s.offset = p
	if !s.Size().IsZero() {
		s.clampOffset(0, 0)
	}
	if s.drawn() {
		s.refreshWithoutOffsetUpdate()
	}
	if s.offset == old {
		return false
	}
	s.notifyScrolled(s.offset)
	return true
}

// drawn reports whether there is anything to redraw. A Scroll that is on no canvas
// and was never drawn only keeps what is set: its renderer reads it when it is made.
func (s *Scroll) drawn() bool {
	impl := s.super()
	if impl == nil {
		return false
	}
	_, rendered := cache.CachedRenderer(impl)
	return rendered || tree.Canvas(impl) != nil
}

// stateChanged is what a setter calls after it stored a value, as that of a
// BaseWidget is.
func (s *Scroll) stateChanged(c tree.Change) {
	if !s.drawn() {
		if c > tree.Paint {
			s.node.Changed() // what it answered about its size is out of date
		}
		return
	}
	impl := s.super()
	if c > tree.Paint {
		// Its own min size may be another one, which a refresh of a Scroll doesn't
		// say, as most of them come from scrolling.
		if m, ok := tree.Canvas(impl).(interface{ MarkMinSizeDirty(core.CanvasObject) }); ok {
			m.MarkMinSizeDirty(impl)
		}
	}
	if !tree.Later(impl, c) {
		s.redrawNow(c)
	}
}

// scrollsVertically reports whether the scroller's height is its own: neither
// its bars nor how tall its content is laid out changes it.
func (s *Scroll) scrollsVertically() bool {
	return s.direction == ScrollBoth || s.direction == ScrollVerticalOnly
}

func (s *Scroll) refreshWithoutOffsetUpdate() {
	defer s.node.Quiet(s.node.Quiet(s.scrollsVertically()))
	s.Base.Refresh()
}

// refuses reports whether the scroll refuses user input now (see SetInert).
func (s *Scroll) refuses() bool {
	return s.inert != nil && s.inert()
}

// Scrolled is called when an input device triggers a scroll event
func (s *Scroll) Scrolled(ev *event.ScrollEvent) {
	if s.direction != ScrollNone && !s.refuses() {
		s.applyScroll(s.eventScrollDelta(ev))
	}
}

// eventScrollDelta resolves a ScrollEvent's delta for this scroller. Pointer
// scrolls (wheel, touchpad) get the pointer conventions — RTL flips horizontal
// input, and vertical input redirects to horizontal-only content — while a
// direct-touch scroll (#291) is direct manipulation: the content tracks the
// finger, so the raw deltas apply in both cases, exactly as on the mobile
// driver's drag path.
func (s *Scroll) eventScrollDelta(ev *event.ScrollEvent) (float32, float32) {
	if ev.Source == event.ScrollSourceTouch {
		return ev.Scrolled.DX, ev.Scrolled.DY
	}
	return s.resolveScrollDelta(ev.Scrolled.DX, ev.Scrolled.DY)
}

// TryScrolled handles a scroll event and returns true if the event was consumed
// (i.e., the content actually scrolled). Returns false if the scroll container
// is at its boundary in the scroll direction or if the content fits entirely,
// allowing the event to propagate to a parent scrollable.
func (s *Scroll) TryScrolled(ev *event.ScrollEvent) bool {
	if !s.WouldScroll(ev) {
		return false
	}
	if !s.refuses() {
		s.applyScroll(s.eventScrollDelta(ev))
	}
	return true
}

// WouldScroll reports what TryScrolled would, and scrolls nothing.
func (s *Scroll) WouldScroll(ev *event.ScrollEvent) bool {
	if s.refuses() {
		return true // swallowed: nothing scrolls over a disabled collection (#1251)
	}
	if s.direction == ScrollNone {
		return false
	}
	if s.content == nil {
		return false
	}

	size := s.Size()
	contentSize := s.contentSize()
	if contentSize.Width <= size.Width && contentSize.Height <= size.Height {
		return false
	}

	dx, dy := s.eventScrollDelta(ev)
	min := s.contentMinSize()

	newX := computeOffset(s.offset.X, -dx, size.Width, min.Width)
	newY := computeOffset(s.offset.Y, -dy, size.Height, min.Height)

	return newX != s.offset.X || newY != s.offset.Y // else at boundary, allow propagation
}

func (s *Scroll) refreshBars() {
	s.updateOffset(0, 0)
	s.refreshWithoutOffsetUpdate()
}

// pinToRTLStart positions horizontal content at its right edge the first time it
// overflows under a right-to-left layout, so a freshly shown scroller opens at
// the content's beginning (the right) rather than its left. It runs at most
// once; afterwards the user's (or an explicit) scroll position is preserved.
// Under the default left-to-right layout it is a no-op.
func (s *Scroll) pinToRTLStart() {
	if s.rtlPinned || s.content == nil {
		return
	}
	if s.direction != ScrollHorizontalOnly && s.direction != ScrollBoth {
		return
	}
	// The ambient direction, not a lookup: this runs on every layout of an
	// unpinned horizontal scroller (#696). A layout walk pushes it, and a
	// Refresh or Resize outside one runs in the scroller's own direction
	// (#749).
	if !lang.IsRTLDirection() {
		return
	}
	if s.contentMinSize().Width <= s.Size().Width {
		return // not yet overflowing; revisit on a later layout
	}
	// A value past the maximum; updateOffset clamps it to the true right edge.
	s.offset.X = s.contentMinSize().Width
	s.rtlPinned = true
}

// resolveScrollDelta maps a raw input delta to a content-space delta. It
// redirects vertical wheel input to the horizontal axis for narrow content
// (swapAxesIfNeeded) and, under a right-to-left layout, reverses the horizontal
// component so that advancing through the content — the natural forward scroll —
// moves toward the content's left edge.
func (s *Scroll) resolveScrollDelta(dx, dy float32) (float32, float32) {
	dx, dy = s.swapAxesIfNeeded(dx, dy)
	// An input event, so no layout walk is running: look the direction up
	// (#696), but only when there is a horizontal delta to flip — vertical
	// wheel scrolling is the hot path and must not walk the tree.
	if dx != 0 && driver.IsRTLAt(s.super()) {
		dx = -dx
	}
	return dx, dy
}

// swapAxesIfNeeded swaps dx/dy when content is wider than the container but
// fits vertically and the user scrolls vertically (dx==0). This redirects
// vertical scroll input to horizontal scrolling for narrow horizontal content.
func (s *Scroll) swapAxesIfNeeded(dx, dy float32) (float32, float32) {
	min := s.contentMinSize()
	size := s.Size()
	if size.Width < min.Width && size.Height >= min.Height && dx == 0 {
		return dy, dx
	}
	return dx, dy
}

// applyScroll moves the offset by an already-resolved delta.
func (s *Scroll) applyScroll(dx, dy float32) {
	if s.updateOffset(dx, dy) {
		s.rtlPinned = true // a real scroll supersedes the initial right-edge pin
		s.refreshWithoutOffsetUpdate()
	}
}

// updateOffset moves the offset by a delta, clamped to the content, and
// reports a resulting move.
func (s *Scroll) updateOffset(deltaX, deltaY float32) bool {
	moved := s.clampOffset(deltaX, deltaY)
	if moved {
		s.notifyScrolled(s.offset)
	}
	return moved
}

// clampOffset moves the offset by a delta, clamped to the content, without
// reporting it. It returns whether the offset changed.
func (s *Scroll) clampOffset(deltaX, deltaY float32) bool {
	size := s.Size()
	// The size the layout gives the content, as the limits below use its
	// MinSize: content that grew since its last layout still has its old
	// Size, and judging by that snapped a scroll into the new part back to 0
	// (#1005).
	contentSize := s.contentMinSize().Max(size)
	if contentSize.Width <= size.Width && contentSize.Height <= size.Height {
		if s.offset.X != 0 || s.offset.Y != 0 {
			s.offset.X = 0
			s.offset.Y = 0
			return true
		}
		return false
	}
	oldX := s.offset.X
	oldY := s.offset.Y
	min := s.contentMinSize()
	s.offset.X = computeOffset(s.offset.X, -deltaX, size.Width, min.Width)
	s.offset.Y = computeOffset(s.offset.Y, -deltaY, size.Height, min.Height)

	return s.offset.X != oldX || s.offset.Y != oldY
}

func computeOffset(start, delta, outerWidth, innerWidth float32) float32 {
	offset := start + delta
	if offset+outerWidth >= innerWidth {
		offset = innerWidth - outerWidth
	}

	return geo.Max(offset, 0)
}

// NewScroll creates a scrollable parent wrapping the specified content.
// Note that this may cause the MinSize to be smaller than that of the passed object.
func NewScroll(content core.CanvasObject) *Scroll {
	s := newScrollContainerWithDirection(ScrollBoth, content)
	s.ExtendBaseWidget(s)
	return s
}

// NewHScroll create a scrollable parent wrapping the specified content.
// Note that this may cause the MinSize.Width to be smaller than that of the passed object.
func NewHScroll(content core.CanvasObject) *Scroll {
	s := newScrollContainerWithDirection(ScrollHorizontalOnly, content)
	s.ExtendBaseWidget(s)
	return s
}

// NewVScroll create a scrollable parent wrapping the specified content.
// Note that this may cause the MinSize.Height to be smaller than that of the passed object.
func NewVScroll(content core.CanvasObject) *Scroll {
	s := newScrollContainerWithDirection(ScrollVerticalOnly, content)
	s.ExtendBaseWidget(s)
	return s
}

func newScrollContainerWithDirection(direction ScrollDirection, content core.CanvasObject) *Scroll {
	s := &Scroll{
		direction:       direction,
		content:         content,
		reserveBarSpace: true,
	}
	s.ExtendBaseWidget(s)
	return s
}
