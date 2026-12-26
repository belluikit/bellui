package widget

import (
	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/geo"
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
