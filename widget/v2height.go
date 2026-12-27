package widget

import (
	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/internal/cache"
	"github.com/belluikit/bellui/theme"
)

// HeightForWidth wraps the text at w: the Resize that follows at w reuses it.
func (t *RichText) HeightForWidth(w float32) float32 {
	if t.Wrapping != bellui.TextWrapOff && t.Size().Width != w {
		t.Resize(geo.NewSize(w, t.Size().Height))
	}
	return t.MinSize().Height
}

// HeightForWidth is [RichText.HeightForWidth] for a label.
func (l *Label) HeightForWidth(w float32) float32 {
	if l.Wrapping != bellui.TextWrapOff && l.Size().Width != w {
		l.Resize(geo.NewSize(w, l.Size().Height))
	}
	return l.MinSize().Height
}

// HeightForWidth is the card's height with its content at the width it gets.
func (c *Card) HeightForWidth(w float32) float32 {
	h := c.MinSize().Height
	if c.Content == nil {
		return h
	}
	in := w - 5*c.Theme().Size(theme.SizeNamePadding)
	h -= c.Content.MinSize().Height
	return h + core.HeightAt(c.Content, in)
}

// HeightForWidth is the accordion's height with its open details at width w.
func (a *Accordion) HeightForWidth(w float32) float32 {
	h := a.MinSize().Height // sets the headers up
	r, ok := cache.PeekRenderer(a)
	if !ok || len(r.(*accordionRenderer).headers) < len(a.Items) {
		return h
	}
	pad := a.Theme().Size(theme.SizeNamePadding)
	h = 0
	for i, it := range a.Items {
		if i != 0 {
			h += pad
		}
		h += r.(*accordionRenderer).headers[i].MinSize().Height
		if it.Open {
			h += pad + core.HeightAt(it.Detail, w)
		}
	}
	return h
}

// HeightForWidth is nothing: a selection takes no space.
func (s *focusSelectable) HeightForWidth(float32) float32 { return 0 }
