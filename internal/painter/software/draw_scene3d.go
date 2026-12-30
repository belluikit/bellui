package software

import (
	"image"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/scale"
)

func drawScene3D(c core.Canvas, scene *canvas.Scene3D, pos geo.Position, base *image.NRGBA, clip image.Rectangle) {
	scaledWidth := scale.ToScreenCoordinate(c, scene.Size().Width)
	scaledHeight := scale.ToScreenCoordinate(c, scene.Size().Height)
	scaledX := scale.ToScreenCoordinate(c, pos.X)
	scaledY := scale.ToScreenCoordinate(c, pos.Y)

	if scaledWidth <= 0 || scaledHeight <= 0 {
		return
	}

	// Render the 3D scene to an image
	rendered := scene.Render(scaledWidth, scaledHeight)

	bounds := clip.Intersect(image.Rect(scaledX, scaledY, scaledX+scaledWidth, scaledY+scaledHeight))
	drawClipped(base, bounds, rendered, scaledX, scaledY)
}
