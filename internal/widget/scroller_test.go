package widget_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"

	"github.com/stretchr/testify/assert"
)

func TestScrollContainer_Theme(t *testing.T) {
	rect := canvas.NewRectangle(color.Transparent)
	rect.SetMinSize(geo.NewSize(250, 250))
	scroll := widget.NewScroll(rect)

	w := test.NewTempWindow(t, scroll)
	w.SetPadded(false)
	w.Resize(geo.NewSize(100, 100))
	test.AssertImageMatches(t, "scroll/theme_initial.png", w.Canvas().Capture())

	test.WithTestTheme(t, func() {
		time.Sleep(100 * time.Millisecond)
		scroll.Refresh()
		test.AssertImageMatches(t, "scroll/theme_changed.png", w.Canvas().Capture())
	})
}

func TestScrollContainer_ThemeOverride(t *testing.T) {
	rect := canvas.NewRectangle(color.Transparent)
	rect.SetMinSize(geo.NewSize(250, 250))
	scroll := widget.NewScroll(rect)
	scroll.Resize(geo.NewSize(100, 100))

	w := test.NewTempWindow(t, scroll)
	w.SetPadded(false)
	w.Resize(geo.NewSize(100, 100))
	test.ApplyTheme(t, test.NewTheme())
	test.AssertImageMatches(t, "scroll/theme_changed.png", w.Canvas().Capture())

	normal := test.Theme()
	bg := canvas.NewRectangle(normal.Color(theme.ColorNameBackground, theme.VariantDark))
	w.SetContent(container.NewStack(bg, container.NewThemeOverride(scroll, normal)))
	w.Resize(geo.NewSize(100, 100))
	// TODO why is this off by a 1bit RGB difference?
	// test.AssertImageMatches(t, "scroll/theme_initial.png", w.Canvas().Capture())
}

func TestScroll_TryScrolled_ContentFits(t *testing.T) {
	// When content fits entirely within the scroll container, TryScrolled should return false.
	rect := canvas.NewRectangle(color.Transparent)
	rect.SetMinSize(geo.NewSize(50, 50))
	scroll := widget.NewScroll(rect)
	scroll.Resize(geo.NewSize(100, 100)) // bigger than content

	ev := &event.ScrollEvent{Scrolled: geo.NewDelta(0, -10)}
	assert.False(t, scroll.TryScrolled(ev), "should not consume scroll when content fits")
}

func TestScroll_TryScrolled_AtBoundary(t *testing.T) {
	rect := canvas.NewRectangle(color.Transparent)
	rect.SetMinSize(geo.NewSize(100, 300))
	scroll := widget.NewScroll(rect)
	scroll.Resize(geo.NewSize(100, 100))

	// At top, scrolling up (positive DY means scroll up) should not be consumed.
	ev := &event.ScrollEvent{Scrolled: geo.NewDelta(0, 10)}
	assert.False(t, scroll.TryScrolled(ev), "should not consume scroll up when at top")

	// Scrolling down (negative DY) should be consumed when not at bottom.
	ev = &event.ScrollEvent{Scrolled: geo.NewDelta(0, -10)}
	assert.True(t, scroll.TryScrolled(ev), "should consume scroll down when not at bottom")

	// Scroll to the very bottom.
	scroll.ScrollToBottom()
	ev = &event.ScrollEvent{Scrolled: geo.NewDelta(0, -10)}
	assert.False(t, scroll.TryScrolled(ev), "should not consume scroll down when at bottom")

	// At bottom, scrolling up should be consumed.
	ev = &event.ScrollEvent{Scrolled: geo.NewDelta(0, 10)}
	assert.True(t, scroll.TryScrolled(ev), "should consume scroll up when at bottom")
}

// WouldScroll answers as TryScrolled does, and leaves the content where it is.
func TestScroll_WouldScroll(t *testing.T) {
	rect := canvas.NewRectangle(color.Transparent)
	rect.SetMinSize(geo.NewSize(100, 300))
	scroll := widget.NewScroll(rect)
	scroll.Resize(geo.NewSize(100, 100))
	up := &event.ScrollEvent{Scrolled: geo.NewDelta(0, 10)}
	down := &event.ScrollEvent{Scrolled: geo.NewDelta(0, -10)}

	assert.False(t, scroll.WouldScroll(up), "at the top")
	assert.True(t, scroll.WouldScroll(down))
	assert.Zero(t, scroll.Offset().Y, "asking scrolled it")

	scroll.ScrollToBottom()
	assert.False(t, scroll.WouldScroll(down), "at the bottom")
	assert.True(t, scroll.WouldScroll(up))
	assert.Equal(t, float32(200), scroll.Offset().Y, "asking scrolled it")

	scroll.SetDirection(widget.ScrollNone)
	assert.False(t, scroll.WouldScroll(up))
}

func TestScroll_TryScrolled_DirectionNone(t *testing.T) {
	rect := canvas.NewRectangle(color.Transparent)
	rect.SetMinSize(geo.NewSize(100, 300))
	scroll := widget.NewScroll(rect)
	scroll.SetDirection(widget.ScrollNone)
	scroll.Resize(geo.NewSize(100, 100))

	ev := &event.ScrollEvent{Scrolled: geo.NewDelta(0, -10)}
	assert.False(t, scroll.TryScrolled(ev), "ScrollNone should never consume scroll events")
}

func TestScroll_TryScrolled_NilContent(t *testing.T) {
	// Create a scroll with content, then remove it (as Entry does when scroll is disabled).
	rect := canvas.NewRectangle(color.Transparent)
	rect.SetMinSize(geo.NewSize(100, 300))
	scroll := widget.NewScroll(rect)
	scroll.Resize(geo.NewSize(100, 100))
	scroll.SetContent(nil)

	ev := &event.ScrollEvent{Scrolled: geo.NewDelta(0, -10)}
	assert.False(t, scroll.TryScrolled(ev), "nil content should not consume scroll events")
}

func TestScroll_TryScrolled_HorizontalOnly(t *testing.T) {
	rect := canvas.NewRectangle(color.Transparent)
	rect.SetMinSize(geo.NewSize(300, 50))
	scroll := widget.NewHScroll(rect)
	scroll.Resize(geo.NewSize(100, 100))

	// Horizontal scroll should be consumed.
	ev := &event.ScrollEvent{Scrolled: geo.NewDelta(-10, 0)}
	assert.True(t, scroll.TryScrolled(ev), "should consume horizontal scroll")

	// Vertical-only input on horizontal-only scroller: content is wider than
	// container and fits vertically, so the axis swap redirects vertical to horizontal.
	ev = &event.ScrollEvent{Scrolled: geo.NewDelta(0, -10)}
	assert.True(t, scroll.TryScrolled(ev), "vertical input should be swapped to horizontal for wide content")
}

func TestScroll_TryScrolled_VerticalOnly(t *testing.T) {
	rect := canvas.NewRectangle(color.Transparent)
	rect.SetMinSize(geo.NewSize(50, 300))
	scroll := widget.NewVScroll(rect)
	scroll.Resize(geo.NewSize(100, 100))

	// Vertical scroll should be consumed.
	ev := &event.ScrollEvent{Scrolled: geo.NewDelta(0, -10)}
	assert.True(t, scroll.TryScrolled(ev), "should consume vertical scroll")

	// Horizontal input on vertical-only scroller: content fits horizontally,
	// no axis swap applies, and horizontal scrolling has no effect.
	ev = &event.ScrollEvent{Scrolled: geo.NewDelta(-10, 0)}
	assert.False(t, scroll.TryScrolled(ev), "horizontal input should not be consumed by vertical-only scroller")
}

func TestScroll_TryScrolled_ReserveBarSpaceFalse(t *testing.T) {
	rect := canvas.NewRectangle(color.Transparent)
	rect.SetMinSize(geo.NewSize(100, 300))
	scroll := widget.NewScroll(rect)
	scroll.SetReserveBarSpace(false)
	scroll.Resize(geo.NewSize(100, 100))

	// Should still scroll normally with ReserveBarSpace disabled.
	ev := &event.ScrollEvent{Scrolled: geo.NewDelta(0, -10)}
	assert.True(t, scroll.TryScrolled(ev), "should consume scroll even with ReserveBarSpace=false")

	scroll.ScrollToBottom()
	ev = &event.ScrollEvent{Scrolled: geo.NewDelta(0, -10)}
	assert.False(t, scroll.TryScrolled(ev), "should propagate at bottom boundary")
}

func TestScroll_ReserveBarSpace_Layout(t *testing.T) {
	if bellui.CurrentDevice().IsMobile() {
		t.Skip("on touch the scrollbar overlays content instead of reserving layout space")
	}
	rect := canvas.NewRectangle(color.Transparent)
	rect.SetMinSize(geo.NewSize(50, 300))
	scroll := widget.NewScroll(rect)
	scroll.Resize(geo.NewSize(100, 100))

	// With ReserveBarSpace=true (default), content should be narrower than scroll container.
	contentWidth := scroll.Content().Size().Width
	assert.Less(t, contentWidth, float32(100), "content should be narrower than container with ReserveBarSpace")

	// With ReserveBarSpace=false, content gets full width.
	scroll2 := widget.NewScroll(rect)
	scroll2.SetReserveBarSpace(false)
	scroll2.Resize(geo.NewSize(100, 100))
	contentWidth2 := scroll2.Content().Size().Width
	assert.Equal(t, float32(100), contentWidth2, "content should get full width with ReserveBarSpace=false")
}

// Content that grew since it was last laid out can be scrolled into at once
// (#1005). The content's size is still the old one until the
// next layout, but its MinSize is already the new one, and the offset must be
// judged against what the layout will give it: when the old size fit the
// view, the scroll used to snap back to 0.
func TestScroll_ScrollToOffsetIntoGrownContent(t *testing.T) {
	test.NewTempApp(t)
	rect := canvas.NewRectangle(color.Black)
	rect.SetMinSize(geo.NewSize(50, 50)) // fits the 100×100 view
	scroll := widget.NewScroll(rect)
	scroll.Resize(geo.NewSize(100, 100))

	rect.SetMinSize(geo.NewSize(50, 500)) // grown, not laid out again yet
	scroll.ScrollToOffset(geo.NewPos(0, 300))
	assert.Equal(t, float32(300), scroll.Offset().Y, "the offset into the grown content")

	scroll.Refresh()
	assert.Equal(t, float32(300), scroll.Offset().Y, "a refresh keeps it")
}
