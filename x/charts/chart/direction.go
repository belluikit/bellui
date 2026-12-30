package chart

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"

	"github.com/belluikit/bellui/x/charts/v2/internal/rtl"
)

// Right to left a chart mirrors its chrome and keeps its plot (#1758, owner's
// decision B, as AG Charts, amCharts and Highcharts do): the title, the
// breadcrumb, the legend, the zoom buttons and the toolbox are their
// left-to-right layout mirrored across the chart, and each label reads in
// its own letters' direction; the tooltip box is mirrored within itself
// (component.RenderTooltip); the axes, the series and everything else drawn on the plot keep
// their left-to-right geometry, and their text reads left to right, so an
// axis label stays beside its axis and a negative number reads "-50".
//
// The chart is laid out left to right first. rtl.Mirror then moves the
// chrome, rtl.Orient gives its labels their own letters' direction, and
// pinLeftToRight undoes what the right-to-left direction would
// do to the plot's text. The chrome's hit-test layouts stay left to right:
// a pointer is mirrored before it is tested against them (chromePos).

// mirrorChrome mirrors the chrome laid out in groups across a chart width
// wide, gives its labels their own direction, and returns the set of its
// objects, which pinLeftToRight leaves alone.
func mirrorChrome(width float32, groups ...[]core.CanvasObject) map[core.CanvasObject]bool {
	var objs []core.CanvasObject
	for _, g := range groups {
		objs = append(objs, g...)
	}
	rtl.Mirror(objs, 0, width)
	rtl.Orient(objs)
	chrome := make(map[core.CanvasObject]bool, len(objs))
	for _, o := range objs {
		chrome[o] = true
	}
	return chrome
}

// pinLeftToRight makes each text of objs but the chrome read and align as it
// does left to right in a right-to-left UI: its base direction is left to right, and its
// leading and trailing alignment is swapped so the UI's swap restores it. A
// text that already has a direction of its own is left alone; the pool hands
// out its texts without one (pool.Text), so a text is never pinned twice.
func pinLeftToRight(objs []core.CanvasObject, chrome map[core.CanvasObject]bool) {
	for _, o := range objs {
		t, ok := o.(*canvas.Text)
		if !ok || chrome[o] {
			continue
		}
		style := t.TextStyle()
		if style.Direction != bellui.TextDirectionAuto {
			continue
		}
		style.Direction = bellui.TextDirectionLTR
		t.SetTextStyle(style)
		switch t.Alignment() {
		case bellui.TextAlignLeading:
			t.SetAlignment(bellui.TextAlignTrailing)
		case bellui.TextAlignTrailing:
			t.SetAlignment(bellui.TextAlignLeading)
		}
	}
}

// chromePos is pos as the chrome's left-to-right hit-test layouts see it:
// mirrored across the chart when the chart was laid out right to left.
func (s *renderState) chromePos(pos geo.Position) geo.Position {
	if !s.rtl {
		return pos
	}
	return geo.NewPos(s.width-pos.X, pos.Y)
}
