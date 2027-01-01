package widget

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
)

// measureText is bellui.MeasureText in the font of the theme w is in (#2174).
func measureText(w core.CanvasObject, text string, size float32, style bellui.TextStyle) geo.Size {
	s, _ := cache.MeasureText(w, text, size, style, nil)
	return s
}
