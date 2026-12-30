package widget

import (
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/same"
	"github.com/belluikit/bellui/v2/theme"
)

// sameResource reports whether a and b are the same resource, so that setting it
// again changes nothing. A resource of a type that can't be compared never is.
func sameResource(a, b bellui.Resource) bool {
	return same.Value(a, b)
}

// sameTime reports whether a and b are the same moment in the same place, so
// that they are the same date and time of day too.
func sameTime(a, b time.Time) bool {
	return a.Equal(b) && a.Location().String() == b.Location().String()
}

// sameObject reports whether a and b are the same object.
func sameObject(a, b core.CanvasObject) bool {
	return same.Value(a, b)
}

// setColoredIcon makes img show icon in the theme's color, or nothing when icon
// is nil.
func setColoredIcon(img *canvas.Image, icon bellui.Resource, color bellui.ThemeColorName) {
	if icon == nil {
		img.SetResource(nil)
		img.SetImage(nil) // what it drew before
	} else {
		img.SetResource(theme.NewColoredResource(icon, color))
	}
	img.Refresh()
}
