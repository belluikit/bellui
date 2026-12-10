// Command multitouchprobe checks multi-finger contact tracking on a device
// (#417, #426). The whole window is one pad that is Touchable and Draggable;
// it counts touch downs, ups and cancels, drag steps and drag ends, on screen
// and on stdout ("multitouch ...").
//
// A drag belongs to its finger (#417): drag one finger across the pad, then
// land, move and lift a second finger beside it. The drag goes on with the
// first finger only, and ends once, at its release: ends rises by exactly 1.
//
// The iOS touch-id table (#426) is checked with the debug trace:
//
//	cd hack/multitouchprobe && bellui package -os ios --tags touchdebug ...
//
// That build drops UIKit's end for any touch that lifts in the red strip at
// the left edge, as if UIKit had never reported it, and logs "touchdbg" lines
// for every touchesBegan (live, cancelled) and every touch event (id). Tap in
// the strip a few times to leave stale ids, then rest fingers on the pad and
// land more: each begin must cancel only the stale ids, live= must count the
// fingers still down, and a finger still down keeps its id on every line.
package main

import (
	"fmt"
	"image/color"
	"log"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/app"
	"github.com/belluikit/bellui/canvas"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/driver/mobile"
	"github.com/belluikit/bellui/event"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/layout"
	"github.com/belluikit/bellui/widget"
)

type pad struct {
	widget.BaseWidget
	status *widget.Label

	down, up, cancel, drags, ends int
}

var (
	_ mobile.Touchable = (*pad)(nil)
	_ event.Draggable  = (*pad)(nil)
)

func (p *pad) CreateRenderer() core.WidgetRenderer {
	bg := canvas.NewRectangle(color.NRGBA{R: 0x20, G: 0x30, B: 0x40, A: 0xff})
	// The touchdebug build drops ends within 300 px of the left edge; 120 pt
	// stays inside that at any scale up to 2.5.
	strip := canvas.NewRectangle(color.NRGBA{R: 0xc0, G: 0x20, B: 0x20, A: 0xff})
	stripBox := container.NewGridWrap(geo.NewSize(120, 4000), strip)
	return widget.NewSimpleRenderer(container.NewStack(bg,
		container.NewBorder(nil, nil, stripBox, nil, container.NewVBox(layout.NewSpacer(), p.status, layout.NewSpacer()))))
}

func (p *pad) report(what string) {
	s := fmt.Sprintf("down=%d up=%d cancel=%d drags=%d ends=%d (%s)", p.down, p.up, p.cancel, p.drags, p.ends, what)
	log.Printf("multitouch %s", s)
	p.status.SetText(s)
}

func (p *pad) TouchDown(*mobile.TouchEvent)   { p.down++; p.report("down") }
func (p *pad) TouchUp(*mobile.TouchEvent)     { p.up++; p.report("up") }
func (p *pad) TouchCancel(*mobile.TouchEvent) { p.cancel++; p.report("cancel") }
func (p *pad) Dragged(e *event.DragEvent) {
	p.drags++
	p.report(fmt.Sprintf("drag %+.0f,%+.0f at %.0f,%.0f", e.Dragged.DX, e.Dragged.DY, e.Position.X, e.Position.Y))
}
func (p *pad) DragEnd() { p.ends++; p.report("drag end") }

func main() {
	a := app.New()
	w := a.NewWindow("multitouchprobe")
	p := &pad{status: widget.NewLabel("touch the pad; lift in the red strip to lose an end")}
	p.status.Alignment = bellui.TextAlignCenter
	p.ExtendBaseWidget(p)
	w.SetContent(p)
	w.SetPadded(false)
	w.Resize(geo.NewSize(800, 600))
	bellui.ShowAndRun(w)
}
