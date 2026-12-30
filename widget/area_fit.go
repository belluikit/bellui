package widget

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
)

// fitInArea moves pos, the top-left corner of something of size size on
// canvas c, back inside the canvas's interactive area when it would run past
// the area's right or bottom edge: clear of a phone's status bar, notch and
// home indicator, and of a displacing window head. Something larger than the
// area is pinned to its top-left corner instead, to scroll inside itself. pos
// and the result count from the canvas's top-left, as events and
// Driver.AbsolutePositionForObject do (#1555); before, both counted from the
// area's top-left.
func fitInArea(c core.Canvas, pos geo.Position, size geo.Size) geo.Position {
	areaPos, areaSize := c.InteractiveArea()
	x, y := pos.X, pos.Y
	if right := areaPos.X + areaSize.Width; x+size.Width > right {
		if x = right - size.Width; x < areaPos.X {
			x = areaPos.X
		}
	}
	if bottom := areaPos.Y + areaSize.Height; y+size.Height > bottom {
		if y = bottom - size.Height; y < areaPos.Y {
			y = areaPos.Y
		}
	}
	return geo.NewPos(x, y)
}
