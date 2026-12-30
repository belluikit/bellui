package widget

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/driver"
)

// InheritDirection makes overlay, which is about to be shown, take the
// directions opener sits in. An overlay sits outside the content tree, so a
// container.DirectionScope around the widget that opens it does not reach
// it: called before each Show, this lays the overlay out in the scope's
// layout direction, and a scope given bellui.TextDirectionFirstStrong reaches
// its text. The widgets of this package do it for the popups they open
// (#749); a widget of another package, or an app, calls it for its own.
//
// The canvas forgets the overlay's directions when it leaves the canvas'
// overlays, so call it again before showing the overlay again. Nothing is
// recorded when opener sits in no scope; a nil opener forgets what overlay
// took before.
//
// Since: 1.11
func InheritDirection[T any, P interface {
	*T
	core.CanvasObject
}](overlay P, opener core.CanvasObject,
) {
	driver.InheritDirection(overlay, opener)
}
