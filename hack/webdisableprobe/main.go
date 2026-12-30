// Command webdisableprobe checks webview.Host's Disable (#1279): a page that
// counts every kind of input it gets, in a host that is enabled, disabled and
// enabled again, with a bellui widget under it and a bellui Scroll around it
// that count what falls through.
//
//	go run ./hack/webdisableprobe          by hand: the button toggles
//	go run ./hack/webdisableprobe -disabled
//	                                       disabled from before the page
//	                                       exists; -auto leaves out the first
//	                                       phase
//	go run ./hack/webdisableprobe -auto    three phases, with injected input
//	                                       where the probe can inject it
//
// Phones run the three phases by themselves, 12 s each from the first tap, for
// a finger or adb to drive. Every second, and at the end of each phase, it prints
//
//	webdisableprobe: <phase> disabled=B page={...} under=N scroll=Y focus=<who>
//
// PASS: in the disabled phase the page's counters of input stand still while
// "ticks" goes on (its script runs), "evals" goes on (Eval is answered), and
// under and scroll stand still too. In the enabled phases the counters move,
// which is what shows that the input was real.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/webview"
	"github.com/belluikit/bellui/v2/widget"
)

const page = `<!doctype html><meta name=viewport content="width=device-width">
<body style="margin:0;font:16px sans-serif;background:#fde;height:2000px">
<button id=b style="position:absolute;left:20px;top:20px;width:160px;height:50px">page button</button>
<input id=i autocorrect=off autocapitalize=off spellcheck=false style="position:absolute;left:20px;top:90px;width:160px;height:40px" value="">
<pre id=o style="position:absolute;left:20px;top:150px"></pre>
<script>
window.n={down:0,move:0,leave:0,click:0,wheel:0,touch:0,key:0,focusin:0,scroll:0,ticks:0,evals:0};
function c(k){return function(){n[k]++}}
addEventListener('pointerdown',c('down'),true);addEventListener('mousemove',c('move'),true);
document.documentElement.addEventListener('mouseleave',c('leave'));
addEventListener('click',c('click'),true);addEventListener('wheel',c('wheel'),{capture:true,passive:true});
addEventListener('touchstart',c('touch'),{capture:true,passive:true});addEventListener('keydown',c('key'),true);
addEventListener('focusin',c('focusin'),true);addEventListener('scroll',c('scroll'),true);
setInterval(function(){n.ticks++;o.textContent=JSON.stringify(n,null,1)},100);
</script></body>`

// under is the bellui widget behind the host: a press that falls through the
// page lands on it.
type under struct {
	widget.BaseWidget
	taps int
}

func (u *under) CreateRenderer() core.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(nil))
}
func (u *under) Tapped(*event.PointEvent)          { u.taps++ }
func (u *under) TappedSecondary(*event.PointEvent) { u.taps++ }

type probe struct {
	w      bellui.Window
	host   *webview.Host
	view   *webview.WebView
	under  *under
	scroll *container.Scroll
	entry  *widget.Entry
	toggle *widget.Button
	status *widget.Label
	phase  string
}

// counters is what the page and bellui counted.
type counters struct {
	page   map[string]int
	under  int
	scroll float32
	focus  string
}

func main() {
	auto := flag.Bool("auto", false, "run the three phases, inject input and exit")
	start := flag.Bool("disabled", false, "disable the host before it is attached, and leave it so")
	flag.Parse()

	a := app.NewWithID("com.trendvidia.webdisableprobe")
	w := a.NewWindow("webview.Host Disable probe (#1279)")
	p := &probe{w: w, phase: "by hand"}
	p.host, p.view = webview.NewHost("")
	p.host.SetMinSize(geo.NewSize(320, 300))
	p.under = &under{}
	p.under.ExtendBaseWidget(p.under)
	p.entry = widget.NewEntry()
	p.status = widget.NewLabel("")
	p.toggle = widget.NewButton("Disable", func() { p.set(!p.host.Disabled()) })
	tall := canvas.NewRectangle(nil)
	tall.SetMinSize(geo.NewSize(10, 900))
	p.scroll = container.NewVScroll(container.NewVBox(
		container.NewStack(p.under, p.host), widget.NewLabel("scroll content"), tall))
	w.SetContent(container.NewBorder(
		container.NewVBox(p.toggle, p.entry, p.status), nil, nil, nil, p.scroll))
	w.Resize(geo.NewSize(420, 620))

	if *start {
		p.set(true)
	}

	mobile := runtime.GOOS == "android" || runtime.GOOS == "ios"
	go func() {
		time.Sleep(2 * time.Second)
		bellui.DoAndWait(func() { p.view.LoadHTML(page, "") })
		time.Sleep(2 * time.Second)
		if !*auto && !mobile {
			for {
				time.Sleep(time.Second)
				p.read()
			}
		}
		ok := p.phases(*start)
		fmt.Printf("webdisableprobe: end ok=%v\n", ok)
		if *auto {
			if !ok {
				os.Exit(1)
			}
			bellui.Do(a.Quit)
		}
	}()
	bellui.ShowAndRun(w)
}

func (p *probe) set(disabled bool) {
	if disabled {
		p.host.Disable()
		p.toggle.SetText("Enable")
		return
	}
	p.host.Enable()
	p.toggle.SetText("Disable")
}

// read prints and returns the counters now.
func (p *probe) read() counters {
	res := make(chan string, 1)
	bellui.DoAndWait(func() {
		p.view.EvalResult("n.evals++, n", func(v json.RawMessage, err error) {
			if err != nil {
				v = json.RawMessage("{}")
				fmt.Println("webdisableprobe: eval:", err)
			}
			res <- string(v)
		})
	})
	raw := "{}"
	select {
	case raw = <-res:
	case <-time.After(3 * time.Second):
		fmt.Println("webdisableprobe: eval timed out")
	}
	c := counters{page: map[string]int{}}
	if err := json.Unmarshal([]byte(raw), &c.page); err != nil {
		fmt.Println("webdisableprobe: counters:", err)
	}
	bellui.DoAndWait(func() {
		c.under, c.scroll = p.under.taps, p.scroll.Offset().Y
		switch {
		case p.host.NativeViewFocused() || p.view.HasFocus():
			c.focus = "page"
		case p.w.Canvas().Focused() != nil:
			c.focus = "bellui"
		default:
			c.focus = "none"
		}
		p.status.SetText(p.phase)
	})
	// The host's own state on every line: what a phase means to be isn't
	// evidence of what it was.
	name := fmt.Sprintf("%s disabled=%v", p.phase, p.host.Disabled())
	fmt.Printf("webdisableprobe: %s page=%s under=%d scroll=%.0f focus=%s %s\n", name, raw, c.under, c.scroll, c.focus, hits())
	return c
}

// phases runs enabled, disabled and enabled again. It judges what it injected
// itself; on a phone the driver of the taps judges the printed lines.
func (p *probe) phases(startDisabled bool) bool {
	ok := true
	bellui.DoAndWait(p.toggle.Hide) // a tap on it would undo the phase
	inputs := []string{"down", "move", "click", "wheel", "touch", "key", "focusin", "scroll"}
	type phase struct {
		name     string
		disabled bool
	}
	phases := []phase{{"enabled", false}, {"disabled", true}, {"re-enabled", false}}
	if startDisabled {
		phases = phases[1:]
	}
	for _, ph := range phases {
		p.phase = ph.name
		bellui.DoAndWait(func() {
			p.set(ph.disabled)
			p.scroll.ScrollToTop()
			p.view.Eval("scrollTo(0,0); i.blur()")
		})
		time.Sleep(500 * time.Millisecond)
		before := p.read()
		var r geo.Rectangle
		bellui.DoAndWait(func() {
			d := bellui.CurrentApp().Driver()
			r = geo.Rectangle{Pos: d.AbsolutePositionForObject(p.host), Size: p.host.Size()}
		})
		fmt.Printf("webdisableprobe: phase %s host=(%.1f,%.1f %.1fx%.1f) scale=%.3f\n",
			ph.name, r.Pos.X, r.Pos.Y, r.Size.Width, r.Size.Height, p.w.Canvas().Scale())
		kinds := inject(p.w, r, p.view)
		if kinds == nil {
			// The first phase waits for the first tap, so whoever drives it
			// has time to pick the device up.
			for i := 0; i < 60 && ph.name == "enabled" && p.read().page["down"] == before.page["down"]; i++ {
				time.Sleep(time.Second)
			}
			for range 12 {
				time.Sleep(time.Second)
				p.read()
			}
		}
		time.Sleep(500 * time.Millisecond)
		after := p.read()
		fmt.Printf("webdisableprobe: done %s\n", ph.name)
		if ph.disabled {
			// Nor may the page take the keyboard itself.
			bellui.DoAndWait(func() { p.view.Eval("i.focus()") })
			time.Sleep(500 * time.Millisecond)
			if c := p.read(); c.focus == "page" || !belluiHasKeys(p.w) {
				ok = false
				fmt.Println("webdisableprobe: FAIL disabled: the page took the keyboard by script")
			}
		}
		if kinds == nil {
			ok = p.judge(ph.disabled, before, after) && ok
			continue
		}
		for _, k := range inputs {
			moved := after.page[k] - before.page[k]
			switch {
			case ph.disabled && moved != 0:
				ok = false
				fmt.Printf("webdisableprobe: FAIL disabled: the page got %d %s\n", moved, k)
			case !ph.disabled && kinds[k] && moved == 0:
				ok = false
				fmt.Printf("webdisableprobe: FAIL %s: the page got no %s\n", ph.name, k)
			}
		}
		if after.page["ticks"] <= before.page["ticks"] || after.page["evals"] <= before.page["evals"] {
			ok = false
			fmt.Printf("webdisableprobe: FAIL %s: the page's script or Eval stopped\n", ph.name)
		}
		if ph.disabled && (after.under != before.under || after.scroll != before.scroll || after.focus == "page") {
			ok = false
			fmt.Printf("webdisableprobe: FAIL disabled: under %d->%d scroll %.0f->%.0f focus=%s\n",
				before.under, after.under, before.scroll, after.scroll, after.focus)
		}
	}
	return ok
}

// judge is the verdict on input injected from outside: in a disabled phase no
// input counter moved, and in an enabled one the clicks did.
func (p *probe) judge(disabled bool, before, after counters) bool {
	ok := true
	for _, k := range []string{"down", "move", "click", "wheel", "touch", "key", "focusin"} {
		moved := after.page[k] - before.page[k]
		if disabled && moved != 0 {
			ok = false
			fmt.Printf("webdisableprobe: FAIL disabled: the page got %d %s\n", moved, k)
		}
	}
	if !disabled && after.page["click"] == before.page["click"] {
		ok = false
		fmt.Println("webdisableprobe: FAIL enabled: the page got no click")
	}
	if disabled && (after.page["scroll"] != before.page["scroll"] || after.focus == "page" ||
		after.under != before.under || after.scroll != before.scroll) {
		ok = false
		fmt.Println("webdisableprobe: FAIL disabled: scroll, focus or fall-through")
	}
	return ok
}
