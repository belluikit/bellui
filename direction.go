package bellui

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/dirhook"
)

// InDirectionOf runs f with the layout direction obj sits in as the current
// one: that of the container.DirectionScope or the window around it, or else
// the app's. lang.IsRTLDirection reports it inside f, and the layouts mirror by
// it.
//
// Bellui calls a widget's Layout and Refresh in that direction already. A widget
// needs this only when it lays itself out at another time, such as straight from
// a tap:
//
//	func (c *Chart) Tapped(*event.PointEvent) {
//		bellui.InDirectionOf(c, func() { c.arrange(c.Size()) })
//	}
//
// Inside a layout, a direction is current already, and f runs in that one.
//
// Since: 2.0
func InDirectionOf(obj core.CanvasObject, f func()) {
	dirhook.Run(obj, f)
}
