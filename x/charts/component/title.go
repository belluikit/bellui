// Package component provides a chart's UI components: the title, legend,
// tooltip, toolbox, data zoom, visual map, breadcrumb, zoom buttons, timeline
// playback and its controls, drawings, overlays and decals.
package component

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"

	"github.com/belluikit/bellui/x/charts/v2/style"
)

// TitleConfig configures the chart title.
type TitleConfig struct {
	Text    string
	SubText string
}

// RenderTitle produces canvas objects for the chart title and optional subtitle.
// Returns the objects and the total height consumed.
func RenderTitle(cfg *TitleConfig, resolver *style.Resolver, x, y, maxWidth float32) ([]core.CanvasObject, float32) {
	if cfg == nil || cfg.Text == "" {
		return nil, 0
	}

	var objects []core.CanvasObject
	padding := resolver.Padding()
	currentY := y + padding

	// Main title
	title := canvas.NewText(cfg.Text, resolver.TitleColor())
	title.SetTextSize(resolver.TitleTextSize())
	title.SetTextStyle(bellui.TextStyle{Bold: true})
	title.Move(geo.NewPos(x, currentY))
	title.Resize(geo.NewSize(maxWidth, title.TextSize()+4))
	objects = append(objects, title)
	currentY += title.TextSize() + 2

	// Subtitle
	if cfg.SubText != "" {
		sub := canvas.NewText(cfg.SubText, resolver.AxisLabelColor())
		sub.SetTextSize(resolver.LabelTextSize())
		sub.Move(geo.NewPos(x, currentY))
		sub.Resize(geo.NewSize(maxWidth, sub.TextSize()+4))
		objects = append(objects, sub)
		currentY += sub.TextSize() + 2
	}

	totalHeight := currentY - y + padding
	return objects, totalHeight
}
