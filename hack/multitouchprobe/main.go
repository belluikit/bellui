// Command multitouchprobe checks multi-finger contact tracking on a device
// (#417, #426), with the result on screen.
//
// The whole window is one pad that is Touchable and Draggable. A drag leaves
// a trail of dots behind it, so a drag that another finger steered shows as a
// jump in the trail. The banner says "dragging" while a drag runs and "drag
// ended" once it gets its DragEnd.
//
// A drag belongs to its finger (#417): drag one finger across the pad, then
// land, move and lift a second finger beside it. The trail must stay one
// unbroken line under the first finger, and "drag ended" must appear once,
// when the first finger lifts.
//
// A palm the system rejects must not tap (#425, Android 13+): rest a finger
// on the pad, then lay a palm on it and lift both. The touch line counts
// downs, ups, cancels and taps; the palm must end in a cancel, never a tap.
// Run `adb shell getevent -lt` alongside to see whether the touchscreen
// reported the palm (ABS_MT_TOOL_TYPE MT_TOOL_PALM).
//
// The iOS touch-id table (#426) needs the debug trace:
//
//	cd hack/multitouchprobe && bellui package -os ios --tags touchdebug ...
//
// With it, every finger gets a blue circle numbered with its touch id. A
// finger that lifts in the red strip has its lift dropped, as if UIKit had
// never reported it, and leaves a grey "lost" circle behind. Each time a
// finger lands the banner gives a verdict, green or red: the lost circles
// must be cancelled (they vanish), and every finger still down must keep its
// number. The probe reads the "touchdbg" lines the driver logs, so without
// the tag (and on Android) it shows the drag checks only.
package main

import (
	"bytes"
	"fmt"
	"image/color"
	"io"
	"log"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
)

var (
	green = color.NRGBA{R: 0x30, G: 0xd0, B: 0x60, A: 0xff}
	red   = color.NRGBA{R: 0xff, G: 0x40, B: 0x40, A: 0xff}
	white = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	blue  = color.NRGBA{R: 0x30, G: 0x80, B: 0xff, A: 0xc0}
	grey  = color.NRGBA{R: 0x90, G: 0x90, B: 0x90, A: 0xa0}
)

const markerSize = 90

// marker is the circle drawn under one touch id.
type marker struct {
	box   *bellui.Container
	ring  *canvas.Circle
	label *canvas.Text
	lost  bool
}

type pad struct {
	widget.BaseWidget
	w bellui.Window

	verdict, detail, drag *canvas.Text
	markers, trail        *bellui.Container

	mu     sync.Mutex
	origin geo.Position // the pad's top left on the canvas
	ids    map[int]*marker
	ptrID  map[string]int

	landings, problems, drags, ends int
	downs, ups, cancels, taps       int
	touches                         *canvas.Text
}

var (
	_ mobile.Touchable = (*pad)(nil)
	_ event.Draggable  = (*pad)(nil)
	_ event.Tappable   = (*pad)(nil)
)

func newPad(w bellui.Window) *pad {
	big := func(s string, size float32) *canvas.Text {
		t := canvas.NewText(s, white)
		t.SetTextSize(size)
		style := t.TextStyle()
		style.Bold = true
		t.SetTextStyle(style)
		return t
	}
	p := &pad{
		w:       w,
		verdict: big("touch the pad", 34),
		detail:  big("lift a finger in the red strip to lose its lift", 20),
		drag:    big("", 22),
		touches: big("", 22),
		markers: container.NewWithoutLayout(),
		trail:   container.NewWithoutLayout(),
		ids:     map[int]*marker{},
		ptrID:   map[string]int{},
	}
	p.ExtendBaseWidget(p)
	return p
}

func (p *pad) CreateRenderer() core.WidgetRenderer {
	bg := canvas.NewRectangle(color.NRGBA{R: 0x20, G: 0x30, B: 0x40, A: 0xff})
	// The touchdebug build drops lifts within 300 px of the left edge; 120 pt
	// stays inside that at any scale up to 2.5.
	strip := canvas.NewRectangle(color.NRGBA{R: 0xc0, G: 0x20, B: 0x20, A: 0xff})
	stripText := canvas.NewText("lost-lift strip", white)
	style := stripText.TextStyle()
	style.Bold = true
	stripText.SetTextStyle(style)
	stripBox := container.NewGridWrap(geo.NewSize(120, 4000), container.NewStack(strip, container.NewVBox(stripText)))
	text := container.NewVBox(p.verdict, p.detail, p.drag, p.touches)
	return widget.NewSimpleRenderer(container.NewStack(bg,
		container.NewBorder(nil, nil, stripBox, nil, container.NewPadded(text)),
		p.trail, p.markers))
}

// TouchDown records where the pad sits on the canvas, to place the markers:
// the event gives the touch both in pad and in canvas coordinates.
func (p *pad) TouchDown(e *mobile.TouchEvent) {
	p.mu.Lock()
	p.origin = e.AbsolutePosition.Subtract(e.Position)
	p.mu.Unlock()
	log.Printf("multitouch down at %.0f,%.0f", e.Position.X, e.Position.Y)
	p.downs++
	p.showTouches("")
}

func (p *pad) TouchUp(*mobile.TouchEvent) {
	log.Print("multitouch up")
	p.ups++
	p.showTouches("")
}

// TouchCancel is what a touch the system rejects (a palm, #425) must end in:
// a cancel, never a tap.
func (p *pad) TouchCancel(*mobile.TouchEvent) {
	log.Print("multitouch cancel")
	p.cancels++
	p.showTouches("last: cancelled")
}

func (p *pad) Tapped(e *event.PointEvent) {
	log.Printf("multitouch tap at %.0f,%.0f", e.Position.X, e.Position.Y)
	p.taps++
	p.showTouches(fmt.Sprintf("last: TAP at %.0f,%.0f", e.Position.X, e.Position.Y))
}

// showTouches puts the touch counts on screen, the readout on Android, where
// there is no touchdbg trace.
func (p *pad) showTouches(last string) {
	s := fmt.Sprintf("downs %d · ups %d · cancelled %d · taps %d", p.downs, p.ups, p.cancels, p.taps)
	if last != "" {
		s += "   " + last
	}
	p.touches.SetText(s)
	p.touches.Refresh()
}

func (p *pad) Dragged(e *event.DragEvent) {
	if p.drags == 0 {
		p.trail.RemoveAll() // a new drag starts a new trail
	}
	p.drags++
	dot := canvas.NewCircle(green)
	dot.Resize(geo.NewSize(6, 6))
	dot.Move(e.Position.Subtract(geo.NewPos(3, 3)))
	p.trail.Add(dot)
	log.Printf("multitouch drag %+.0f,%+.0f at %.0f,%.0f", e.Dragged.DX, e.Dragged.DY, e.Position.X, e.Position.Y)
	p.setDrag(fmt.Sprintf("dragging: %d steps", p.drags), white)
}

func (p *pad) DragEnd() {
	p.ends++
	log.Printf("multitouch drag end after %d steps (ends %d)", p.drags, p.ends)
	p.setDrag(fmt.Sprintf("drag ended after %d steps (drag ends so far: %d)", p.drags, p.ends), green)
	p.drags = 0
}

func (p *pad) setDrag(s string, c color.Color) {
	p.drag.SetText(s)
	p.drag.SetColor(c)
	p.drag.Refresh()
}

func (p *pad) setVerdict(ok bool, head, detail string) {
	if ok {
		p.verdict.SetText("✓ " + head)
		p.verdict.SetColor(green)
	} else {
		p.problems++
		p.verdict.SetText("✗ " + head)
		p.verdict.SetColor(red)
	}
	p.detail.SetText(fmt.Sprintf("%s   (landings %d, problems %d)", detail, p.landings, p.problems))
	p.verdict.Refresh()
	p.detail.Refresh()
}

var (
	reBegin = regexp.MustCompile(`touchdbg begin live=(\d+) held-after=(\d+) cancelled=\[([\d ]*)\]`)
	reEvent = regexp.MustCompile(`touchdbg (begin|move|end|cancel) ptr=(\w+) id=(\d+) x=([-\d]+) y=([-\d]+)`)
	reLost  = regexp.MustCompile(`touchdbg \w+ dropped id=(-?\d+)`)
)

// trace handles one line the driver logged. It runs on the main goroutine.
func (p *pad) trace(line string) {
	if m := reBegin.FindStringSubmatch(line); m != nil {
		live, _ := strconv.Atoi(m[1])
		held, _ := strconv.Atoi(m[2])
		var cancelled []int
		for f := range strings.FieldsSeq(m[3]) {
			id, _ := strconv.Atoi(f)
			cancelled = append(cancelled, id)
		}
		p.landed(live, held, cancelled)
		return
	}
	if m := reLost.FindStringSubmatch(line); m != nil {
		id, _ := strconv.Atoi(m[1])
		if mk := p.ids[id]; mk != nil {
			mk.lost = true
			mk.ring.SetFillColor(grey)
			mk.label.SetText(fmt.Sprintf("%d lost", id))
			mk.box.Refresh()
		}
		return
	}
	if strings.Contains(line, "touchdbg") && strings.Contains(line, "not in the table") {
		p.setVerdict(false, "a touch's event was dropped", "the table did not hold a finger that was down")
		return
	}
	m := reEvent.FindStringSubmatch(line)
	if m == nil {
		return
	}
	id, _ := strconv.Atoi(m[3])
	x, _ := strconv.ParseFloat(m[4], 32)
	y, _ := strconv.ParseFloat(m[5], 32)
	scale := p.w.Canvas().Scale()
	p.mu.Lock()
	pos := geo.NewPos(float32(x)/scale, float32(y)/scale).Subtract(p.origin)
	p.mu.Unlock()
	switch m[1] {
	case "begin":
		p.ptrID[m[2]] = id
		mk := p.ids[id]
		if mk == nil {
			mk = newMarker()
			p.ids[id] = mk
			p.markers.Add(mk.box)
		}
		mk.lost = false
		mk.ring.SetFillColor(blue)
		mk.label.SetText(strconv.Itoa(id))
		mk.box.Refresh()
		mk.box.Move(pos.Subtract(geo.NewPos(markerSize/2, markerSize/2)))
	case "move":
		if was, ok := p.ptrID[m[2]]; ok && was != id {
			p.setVerdict(false, fmt.Sprintf("finger %d became %d", was, id), "a finger still down changed its number")
		}
		if mk := p.ids[id]; mk != nil {
			mk.box.Move(pos.Subtract(geo.NewPos(markerSize/2, markerSize/2)))
		}
	default: // end, cancel
		delete(p.ptrID, m[2])
		p.remove(id)
	}
}

// landed judges one touchesBegan: every lost circle is cancelled, nothing
// else is, and the table holds exactly the fingers UIKit says are down.
func (p *pad) landed(live, held int, cancelled []int) {
	p.landings++
	var lost, down []int
	for id, mk := range p.ids {
		if mk.lost {
			lost = append(lost, id)
		} else {
			down = append(down, id)
		}
	}
	slices.Sort(lost)
	slices.Sort(down)
	slices.Sort(cancelled)
	for _, id := range cancelled {
		p.remove(id)
	}

	switch {
	case held != live:
		p.setVerdict(false, "the table and iOS disagree",
			fmt.Sprintf("iOS says %d down, the table holds %d", live, held))
	case !slices.Equal(cancelled, lost):
		p.setVerdict(false, fmt.Sprintf("cancelled %v, lost were %v", cancelled, lost),
			"a finger still down was cancelled, or a lost one was kept")
	case len(cancelled) > 0:
		p.setVerdict(true, fmt.Sprintf("lost %v cancelled", cancelled),
			fmt.Sprintf("%d finger(s) still down kept their numbers %v", live, down))
	default:
		p.setVerdict(true, "finger landed",
			fmt.Sprintf("%d other finger(s) down, numbers kept %v", live, down))
	}
}

func (p *pad) remove(id int) {
	if mk := p.ids[id]; mk != nil {
		p.markers.Remove(mk.box)
		delete(p.ids, id)
	}
}

func newMarker() *marker {
	ring := canvas.NewCircle(blue)
	ring.SetStrokeColor(white)
	ring.SetStrokeWidth(3)
	label := canvas.NewText("", white)
	label.SetTextSize(26)
	style := label.TextStyle()
	style.Bold = true
	label.SetTextStyle(style)
	label.SetAlignment(bellui.TextAlignCenter)
	box := container.NewStack(ring, container.NewCenter(label))
	box.Resize(geo.NewSize(markerSize, markerSize))
	return &marker{box: box, ring: ring, label: label}
}

// lineTap passes each complete log line to fn, after the log's own output.
type lineTap struct {
	mu  sync.Mutex
	buf bytes.Buffer
	fn  func(string)
}

func (t *lineTap) Write(b []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.buf.Write(b)
	for {
		line, err := t.buf.ReadString('\n')
		if err != nil {
			t.buf.WriteString(line) // keep the partial line
			return len(b), nil
		}
		t.fn(line)
	}
}

func main() {
	a := app.New()
	w := a.NewWindow("multitouchprobe")
	p := newPad(w)
	// The driver's touchdbg lines go through the standard logger: read them
	// back for the markers and verdicts, and still print them.
	log.SetOutput(io.MultiWriter(os.Stderr, &lineTap{fn: func(line string) {
		if strings.Contains(line, "touchdbg") {
			bellui.Do(func() { p.trace(line) })
		}
	}}))
	w.SetContent(p)
	w.SetPadded(false)
	w.Resize(geo.NewSize(800, 600))
	bellui.ShowAndRun(w)
}
