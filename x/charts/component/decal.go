package component

import (
	"image/color"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"

	"github.com/belluikit/bellui/x/charts/v2/internal/decal"
)

// DecalPattern defines a pattern type for accessibility overlays.
type DecalPattern int

const (
	DecalNone     DecalPattern = iota
	DecalStripe                // diagonal stripes
	DecalDot                   // dot grid
	DecalCross                 // cross-hatch
	DecalDiagonal              // single diagonal
)

// DecalConfig configures accessibility decal patterns: bars, the slices of a
// pie and the swatches of bar series in the legend are drawn with a pattern, so
// that they can be told apart without their colours.
type DecalConfig struct {
	Enabled bool
	// Patterns are one per series, or per slice of a pie. They start over when
	// there are fewer. With none, nothing is drawn.
	Patterns []DecalPattern
}

// PatternForSeries returns the decal pattern for a given series index.
func (d *DecalConfig) PatternForSeries(idx int) DecalPattern {
	if d == nil || !d.Enabled || len(d.Patterns) == 0 {
		return DecalNone
	}
	return d.Patterns[idx%len(d.Patterns)]
}

// RenderDecalOverlay creates a semi-transparent decal pattern raster over a rectangular area.
func RenderDecalOverlay(pattern DecalPattern, pos geo.Position, size geo.Size, c color.Color) core.CanvasObject {
	if over := decal.Rect(decal.Pattern(pattern), pos, size, 0, c); over != nil {
		return over
	}
	return nil
}
