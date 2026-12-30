package dagwidget

import (
	"image/color"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/bellui/x/dag/v2/dag"
)

const portSize float32 = 12

// PortWidget represents a connection point on a node.
type PortWidget struct {
	widget.BaseWidget

	portID    dag.PortID
	direction dag.PortDirection
	typeTag   string
	connected bool
	hovered   bool
	validDrop bool
	rendered  bool // CreateRenderer has run

	dagCanvas *DAGCanvas
}

var (
	_ core.Widget            = (*PortWidget)(nil)
	_ event.Draggable        = (*PortWidget)(nil)
	_ desktop.Cursorable     = (*PortWidget)(nil)
	_ core.DragImageProvider = (*PortWidget)(nil)
)

// Cursor shows a crosshair over ports to hint that a connection can be drawn
// from here.
func (p *PortWidget) Cursor() desktop.Cursor {
	if p.dagCanvas.inert() {
		return desktop.DefaultCursor
	}
	return desktop.CrosshairCursor
}

// DragImage returns nil — the canvas already draws the ghost bezier — but
// implementing DragImageProvider makes the driver show the grabbing cursor
// for the duration of a connection drag.
func (p *PortWidget) DragImage() core.CanvasObject { return nil }

// NewPortWidget creates a new connection port.
func NewPortWidget(pid dag.PortID, dir dag.PortDirection, typeTag string, dc *DAGCanvas) *PortWidget {
	p := &PortWidget{
		portID:    pid,
		direction: dir,
		typeTag:   typeTag,
		dagCanvas: dc,
	}
	p.ExtendBaseWidget(p)
	return p
}

func (p *PortWidget) CreateRenderer() core.WidgetRenderer {
	p.rendered = true
	circle := bellui.With(canvas.NewCircle(color.Transparent), func(c *canvas.Circle) {
		c.SetStrokeColor(color.Transparent)
		c.SetStrokeWidth(2)
	})
	ring := bellui.With(canvas.NewCircle(color.Transparent), func(c *canvas.Circle) {
		c.SetStrokeColor(color.Transparent)
		c.SetStrokeWidth(2)
	})
	ring.Hide()
	r := &portRenderer{
		port:   p,
		circle: circle,
		ring:   ring,
	}
	r.applyTheme()
	return r
}

func (p *PortWidget) MinSize() geo.Size {
	return geo.NewSquareSize(portSize)
}

// Dragged initiates or continues a connection from this port.
// - Output port: starts a new connection drag.
// - Connected input port: detaches the incoming edge and reroutes from the original source.
func (p *PortWidget) Dragged(ev *event.DragEvent) {
	if p.dagCanvas == nil || !p.dagCanvas.caps().ConnectEdges {
		return
	}

	if p.dagCanvas.dragState != dragConnecting {
		if p.direction == dag.PortOutput {
			// Start a new connection from this output
			p.dagCanvas.startConnection(p.portID, p.screenCenter())
		} else if p.direction == dag.PortInput && p.connected {
			// Detach the incoming edge and reroute from the original source
			p.dagCanvas.detachAndReroute(p.portID)
		}
	}

	if p.dagCanvas.dragState == dragConnecting {
		p.dagCanvas.updatePendingConnection(ev.AbsolutePosition)
	}
}

func (p *PortWidget) DragEnd() {
	if p.dagCanvas != nil && p.dagCanvas.dragState == dragConnecting {
		p.dagCanvas.finishConnection()
	}
}

// screenCenter returns this port's center in screen coordinates relative to the DAGCanvas.
func (p *PortWidget) screenCenter() geo.Position {
	// The port's centre, mapped onto the canvas and into the DAGCanvas, so a
	// transform on either moves it with the drawing (#1010).
	centre := geo.NewPos(p.Size().Width/2, p.Size().Height/2)
	return bellui.PositionForAbsolutePoint(p.dagCanvas, bellui.AbsolutePositionForPoint(p, centre))
}

func (p *PortWidget) zoom() float32 {
	if p.dagCanvas != nil {
		return p.dagCanvas.zoom
	}
	return 1.0
}

type portRenderer struct {
	port   *PortWidget
	circle *canvas.Circle
	ring   *canvas.Circle
}

func (r *portRenderer) Layout(size geo.Size) {
	r.circle.Resize(size)
	r.circle.Move(geo.NewPos(0, 0))
	// Ring is slightly larger for highlight
	pad := float32(2) * r.port.zoom()
	r.ring.Move(geo.NewPos(-pad, -pad))
	r.ring.Resize(geo.NewSize(size.Width+pad*2, size.Height+pad*2))
}

func (r *portRenderer) MinSize() geo.Size {
	return geo.NewSquareSize(portSize)
}

func (r *portRenderer) Refresh() {
	r.applyTheme()
	canvas.Refresh(r.port)
}

func (r *portRenderer) Objects() []core.CanvasObject {
	return []core.CanvasObject{r.ring, r.circle}
}

func (r *portRenderer) Destroy() {}

func (r *portRenderer) applyTheme() {
	th := partTheme(r.port.Theme(), r.port.dagCanvas)
	v := bellui.CurrentApp().Settings().ThemeVariant()

	var strokeColor color.Color = th.Color(theme.ColorNameOutline, v)
	var fillColor color.Color = color.Transparent

	if r.port.connected {
		fillColor = th.Color(theme.ColorNamePrimary, v)
		strokeColor = fillColor
	}
	if r.port.hovered {
		fillColor = withAlpha(th.Color(theme.ColorNamePrimary, v), 80)
	}

	z := r.port.zoom()
	r.circle.SetFillColor(fillColor)
	r.circle.SetStrokeColor(strokeColor)
	r.circle.SetStrokeWidth(2 * z)
	r.circle.Refresh()

	if r.port.validDrop {
		r.ring.SetStrokeColor(th.Color(theme.ColorNamePrimary, v))
		r.ring.SetStrokeWidth(2 * z)
		r.ring.Show()
		r.ring.Refresh()
	} else {
		r.ring.Hide()
	}
}

func withAlpha(c color.Color, alpha uint8) color.Color {
	r, g, b, _ := c.RGBA()
	return color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: alpha}
}
