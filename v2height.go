package bellui

import "github.com/belluikit/bellui/core"

// HeightForWidth asks the layout, or the tallest child when there is none.
func (c *Container) HeightForWidth(w float32) float32 {
	if l, ok := c.Layout.(core.LayoutWidthAsker); ok {
		return l.HeightForWidth(c.Objects, w)
	}
	return c.MinSize().Height
}
