package editor

import (
	"image/color"
	"maps"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
)

// BreakpointGutter renders breakpoint markers (colored dots) in the gutter
// for the lines of [BreakpointGutter.SetLines].
// It implements [InteractiveGutter]: tapping a row toggles its breakpoint.
type BreakpointGutter struct {
	gutterOwner
	lines    map[int]bool // by 1-based line number
	changed  callback[func(map[int]bool)]
	dotColor color.Color
	dotScale float32 // 0 = the default, 0.6
}

// NewBreakpointGutter creates a breakpoint gutter.
// onChanged is called whenever a breakpoint is toggled; it may be nil.
func NewBreakpointGutter(onChanged func(map[int]bool)) *BreakpointGutter {
	g := &BreakpointGutter{}
	g.SetOnChanged(onChanged)
	return g
}

// Lines returns the 1-based numbers of the lines that have a breakpoint.
func (g *BreakpointGutter) Lines() map[int]bool { return maps.Clone(g.lines) }

// SetLines sets the 1-based numbers of the lines that have a breakpoint. It
// doesn't call the handler of [BreakpointGutter.SetOnChanged].
func (g *BreakpointGutter) SetLines(lines map[int]bool) {
	if maps.Equal(g.lines, lines) {
		return
	}
	g.lines = maps.Clone(lines)
	g.redraw()
}

// OnChanged returns the handler of [BreakpointGutter.SetOnChanged].
func (g *BreakpointGutter) OnChanged() func(lines map[int]bool) { return g.changed.handler }

// SetOnChanged sets the handler that is called when the user toggled a breakpoint,
// with all lines that have one now.
func (g *BreakpointGutter) SetOnChanged(f func(lines map[int]bool)) { g.changed.set(f, f != nil) }

// AddChangedListener adds a function that is called after the handler of
// SetOnChanged, and returns what removes it.
func (g *BreakpointGutter) AddChangedListener(f func(lines map[int]bool)) (remove func()) {
	return g.changed.add(f)
}

// DotColor returns the color of a marker, or nil for the default, red.
func (g *BreakpointGutter) DotColor() color.Color { return g.dotColor }

// SetDotColor sets the color of a marker. With nil it is red.
func (g *BreakpointGutter) SetDotColor(c color.Color) {
	if same(g.dotColor, c) {
		return
	}
	g.dotColor = c
	g.redraw()
}

// DotScale returns the diameter of a marker as a part of the text size. 0 is the
// default, 0.6.
func (g *BreakpointGutter) DotScale() float32 { return g.dotScale }

// SetDotScale sets the diameter of a marker as a part of the text size. 0 is the
// default, 0.6.
func (g *BreakpointGutter) SetDotScale(scale float32) {
	if g.dotScale == scale {
		return
	}
	g.dotScale = scale
	g.redraw()
}

// scale returns the diameter of a marker as a part of the text size.
func (g *BreakpointGutter) scale() float32 {
	if g.dotScale > 0 {
		return g.dotScale
	}
	return 0.6
}

// GutterColumn implements [GutterColumnProvider]: breakpoints are a leading
// marker column.
func (g *BreakpointGutter) GutterColumn() GutterColumn { return GutterColumnMarker }

// Width implements [GutterProvider].
// The breakpoint column is sized to fit a dot with padding.
func (g *BreakpointGutter) Width(_ int, textSize float32) float32 {
	return textSize * g.scale() * 1.6
}

// Render implements [GutterProvider]. line is 1-based.
func (g *BreakpointGutter) Render(line int, size geo.Size, textSize float32) []core.CanvasObject {
	if !g.lines[line] {
		return nil
	}
	dotSize := textSize * g.scale()
	c := g.dotColor
	if c == nil {
		c = color.NRGBA{R: 220, G: 50, B: 50, A: 255}
	}
	dot := canvas.NewCircle(c)
	dot.Resize(geo.NewSize(dotSize, dotSize))
	dot.Move(geo.NewPos(
		(size.Width-dotSize)/2,
		(size.Height-dotSize)/2,
	))
	return []core.CanvasObject{dot}
}

// Tapped implements [InteractiveGutter]. Toggles the breakpoint at the
// given line (1-based) and reports it.
func (g *BreakpointGutter) Tapped(line int) {
	if g.lines[line] {
		delete(g.lines, line)
	} else {
		if g.lines == nil {
			g.lines = make(map[int]bool)
		}
		g.lines[line] = true
	}
	g.redraw()
	g.changed.fire(func(f func(map[int]bool)) { f(g.Lines()) })
}
