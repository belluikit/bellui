package widget

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
)

// Content is what the Scroll scrolls.
//
// Since: 2.0
func (s *Scroll) Content() core.CanvasObject {
	own.Check()
	return s.content
}

// SetContent changes what the Scroll scrolls, or empties it for nil. The offset
// stays where the new content is large enough for it.
//
// Since: 2.0
func (s *Scroll) SetContent(content core.CanvasObject) {
	own.Check()
	if s.content == content {
		return
	}
	s.content = content
	s.stateChanged(tree.Layout)
}

// Direction is the direction in which the content scrolls.
//
// Since: 2.0
func (s *Scroll) Direction() ScrollDirection {
	own.Check()
	return s.direction
}

// SetDirection changes the direction in which the content scrolls. In a direction
// that doesn't scroll the Scroll is at least as large as its content.
//
// Since: 2.0
func (s *Scroll) SetDirection(direction ScrollDirection) {
	own.Check()
	if s.direction == direction {
		return
	}
	s.direction = direction
	s.stateChanged(tree.Layout)
}

// Offset is how far the content is scrolled, from its top left corner.
// [Scroll.ScrollToOffset] changes it.
//
// Since: 2.0
func (s *Scroll) Offset() geo.Position {
	own.Check()
	return s.offset
}

// ReserveBarSpace reports whether the content is narrowed by the width of the
// vertical bar: see [Scroll.SetReserveBarSpace].
//
// Since: 2.0
func (s *Scroll) ReserveBarSpace() bool {
	own.Check()
	return s.reserveBarSpace
}

// SetReserveBarSpace sets whether the content is narrowed by the vertical bar's
// width, so that the bar does not overlap it and text wraps before the bar. A new
// Scroll does this.
//
// It applies to a Scroll that scrolls vertically, when the content is taller than
// the Scroll and fits its width, and only on desktop: on a mobile device the bar
// overlays the content's edge. The horizontal bar never takes height from the
// content.
//
// The vertical bar and the strip reserved for it are at the right edge, or at the
// left edge under a right-to-left layout.
//
// Since: 2.0
func (s *Scroll) SetReserveBarSpace(reserve bool) {
	own.Check()
	if s.reserveBarSpace == reserve {
		return
	}
	s.reserveBarSpace = reserve
	s.stateChanged(tree.Layout)
}

// HideShadows reports whether the Scroll draws no shadows at its edges: see
// [Scroll.SetHideShadows].
//
// Since: 2.0
func (s *Scroll) HideShadows() bool {
	own.Check()
	return s.hideShadows
}

// SetHideShadows sets whether the shadows are left out that otherwise show at an
// edge the content goes on behind.
//
// Since: 2.0
func (s *Scroll) SetHideShadows(hide bool) {
	own.Check()
	if s.hideShadows == hide {
		return
	}
	s.hideShadows = hide
	s.stateChanged(tree.Paint)
}

// Inert is the function [Scroll.SetInert] set, or nil.
//
// Since: 2.0
func (s *Scroll) Inert() func() bool {
	own.Check()
	return s.inert
}

// SetInert sets a function that is asked at each input of the user. While it
// returns true the Scroll refuses it: a wheel or touchpad scroll, a touch drag of
// the content, and a drag or tap on its bars. A widget that owns the Scroll sets it
// to its Disabled method, so that a disabled collection does not scroll (#1215).
//
// A refused wheel scroll is consumed (TryScrolled reports true) and a refused touch
// drag is claimed, so neither reaches the scroll around it: over a disabled
// collection nothing scrolls (#1251). Scrolls from code, as with
// [Scroll.ScrollToOffset], still move it.
//
// Since: 2.0
func (s *Scroll) SetInert(inert func() bool) {
	own.Check()
	s.inert = inert
}

// OnScrolled is the handler [Scroll.SetOnScrolled] set, or nil.
//
// Since: 2.0
func (s *Scroll) OnScrolled() func(geo.Position) {
	own.Check()
	return s.onScrolled
}

// SetOnScrolled sets the one function to call with the new offset after the content
// scrolled, in place of the one it had. It belongs to whoever makes the Scroll; other
// code uses [Scroll.AddScrolledListener]. The function must not scroll it again.
//
// Since: 2.0
func (s *Scroll) SetOnScrolled(scrolled func(offset geo.Position)) {
	own.Check()
	s.onScrolled = scrolled
}

// AddScrolledListener adds a function to call with the new offset after the content
// scrolled, after the handler and the listeners added before. The function it returns
// removes it. A listener must not scroll it again.
//
// Since: 2.0
func (s *Scroll) AddScrolledListener(scrolled func(offset geo.Position)) (remove func()) {
	own.Check()
	if scrolled == nil {
		return func() {}
	}
	return s.scrolledListeners.Add(scrolled)
}

// The functions below are for Bellui's own renderers, and are no methods because
// Scroll is public. They only store: a renderer changes its scroller while an update
// runs, where a setter would redraw it at once, and refreshes it when all is in place.

// StoreScrollContent stores what s scrolls.
func StoreScrollContent(s *Scroll, content core.CanvasObject) { s.content = content }

// StoreScrollDirection stores the direction in which s scrolls.
func StoreScrollDirection(s *Scroll, direction ScrollDirection) { s.direction = direction }

// StoreScrollOffset stores how far s is scrolled, as it is: its next layout or
// refresh brings it into range.
func StoreScrollOffset(s *Scroll, offset geo.Position) { s.offset = offset }

// StoreHideScrollShadows stores whether s draws no shadows at its edges.
func StoreHideScrollShadows(s *Scroll, hide bool) { s.hideShadows = hide }
