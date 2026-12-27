//go:build !hints

package theme

import (
	"image/color"

	"github.com/belluikit/bellui/v2"
)

var (
	fallbackColor = color.Transparent
	fallbackIcon  = &bellui.StaticResource{}
)
