package main

import (
	"bufio"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/hack/releasecheck/settle"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// The probe moves the real mouse pointer while it runs (see probeMouse), so
// leave the mouse alone until it quits.
//
// The probe (go run ./hack/releasecheck/app -probe DIR) walks the release
// checks a script can drive on the macOS desktop, with input posted to the
// window through AppKit so that it takes the path a real click or key does:
// GLFW, then the driver's hit test, focus manager and gestures. It asserts
// what it can read back (status lines, states, focus, positions, pixel widths)
// and saves real-painter captures for the checks judged by eye. It writes
// DIR/report.md and DIR/*.png, then quits. It does not replace a person for
// the screen reader, sound, the OS appearance switch or dragging the window.
//
// "releasecheck web" runs the same scenarios in a browser, with the browser's
// own mouse and key events and its screenshots (probe_host_js.go).

type mouseKind int

const (
	mouseMove mouseKind = iota
	mouseDown
	mouseDrag
	mouseUp
)

type probeKey struct {
	name  string // what a browser calls it
	code  uint16 // macOS virtual key code
	chars string
	ctrl  bool // with Control held; the desktop only
}

var (
	keyTab    = probeKey{name: "Tab", code: 48, chars: "\t"}
	keyReturn = probeKey{name: "Enter", code: 36, chars: "\r"}
	keyEscape = probeKey{name: "Escape", code: 53, chars: "\x1b"}
	keyLeft   = probeKey{name: "ArrowLeft", code: 123, chars: ""}
	keyA      = probeKey{name: "a", chars: "a"}
	keyLeave  = probeKey{name: "Tab", code: 48, chars: "\t", ctrl: true}
)

type probeInput interface {
	contentWidth() (float32, error)
	mouse(k mouseKind, x, y float32) // points from the content's top-left
	// clicks clicks each point, a gap apart, without waiting for the app.
	clicks(at [][2]float32, gap time.Duration)
	key(k probeKey)
}

// probing is set while the probe runs, so a link the probe reaches reports
// its tap instead of opening a browser.
var probing bool

type probe struct {
	a     bellui.App
	w     bellui.Window
	tabs  *container.AppTabs
	in    probeInput
	dir   string
	scale float32 // points per dp
	out   *bufio.Writer
	fails int
	shots int
	// grab takes one capture. Nil means the window's own Capture; a test
	// sets it to stand in for a window that gives no frame.
	grab func() image.Image
}

// runProbe runs every scenario, writes the report and quits the app.
func runProbe(a bellui.App, w bellui.Window, tabs *container.AppTabs, dir string) {
	probing = true
	f, err := probeFile(dir, "report.md")
	if err != nil {
		fmt.Fprintln(os.Stderr, "probe:", err)
		probeExit(2)
	}
	p := &probe{a: a, w: w, tabs: tabs, dir: dir, out: bufio.NewWriter(f), grab: probeGrab}
	defer func() {
		if r := recover(); r != nil {
			p.logf("\n**PROBE ABORTED:** %v\n\n```\n%s```\n", r, debug.Stack())
			p.fails++
		}
		p.logf("\n%d failed assertion(s), %d capture(s).\n", p.fails, p.shots)
		p.out.Flush()
		if err := f.Close(); err != nil {
			fmt.Fprintln(os.Stderr, "probe:", err)
			p.fails++
		}
		fmt.Printf("probe: %d failed, report %s\n", p.fails, filepath.Join(dir, "report.md"))
		code := 0
		if p.fails > 0 {
			code = 1
		}
		probeExit(code)
	}()

	time.Sleep(1500 * time.Millisecond) // first frames
	in, err := newProbeInput()
	if err != nil {
		panic(err)
	}
	p.in = in
	cw, err := in.contentWidth()
	if err != nil {
		panic(err)
	}
	var canvasW float32
	bellui.DoAndWait(func() { canvasW = w.Canvas().Size().Width })
	p.scale = cw / canvasW
	p.logf("# Release check probe, %s\n\nbellui companion app, %s. Window content %.0f pt wide, canvas %.0f dp: %.3f pt per dp.\n",
		probeTitle, time.Now().Format(time.RFC3339), cw, canvasW, p.scale)

	for _, s := range []struct {
		name string
		run  func()
	}{
		{"Input reaches the driver (control)", p.control},
		{"WG-01 / WG-02 / WG-03 Disabled", p.disabled},
		{"WG-07 Chips", p.chips},
		{"RTL-04 Slider in a right-to-left scope", p.scopeSlider},
		{"RTL-07 Chip rows and layouts", p.layouts},
		{"SM-08 SVG strokes", p.strokes},
		{"TK-13 Swipe cards", p.swipes},
		{"TK-03 Carousel", p.carousel},
		{"TK-06 Key target", p.keys},
		{"TK-08 Leaving a widget that keeps Tab", p.leaveTab},
		{"I18N-01 / 03 / 04 Locale", p.locales},
		{"WG-05 Drawer", p.drawer},
		{"SM-06 Theme override", p.override},
		{"SM-09 Theme padding", p.padding},
		{"WG-09 Bottom sheet", p.sheet},
		{"SM-07 Window size", p.windowSize},
		{"ED-05 Fast repeated input", p.fast},
	} {
		p.logf("\n## %s\n\n", s.name)
		s.run()
		p.out.Flush()
	}
}

func (p *probe) logf(format string, args ...any) { fmt.Fprintf(p.out, format, args...) }

// expect records an assertion: what was checked and what was read.
func (p *probe) expect(ok bool, what, got string) {
	mark := "PASS"
	if !ok {
		mark = "FAIL"
		p.fails++
	}
	p.logf("- %s: %s (read: %s)\n", mark, what, got)
}

// settle lets the main loop handle what was posted and finish short
// animations.
func (p *probe) settle(d time.Duration) {
	time.Sleep(d)
	bellui.DoAndWait(func() {})
}

// capture returns a capture of the window, or nil after recording a failure.
// Capture returns nil when the frame painted for it never began: on macOS a
// window something else covers gets none (#631), and the first frame after a
// theme change can be late. It asks again a few times, a frame apart, and
// then fails this capture rather than abort the run (#1415). It waits until the
// window stops changing, so a tap highlight has faded and two runs of one build
// give the same picture (#2068).
func (p *probe) capture(name string) image.Image {
	grab := p.grab
	if grab == nil {
		grab = func() (img image.Image) {
			bellui.DoAndWait(func() { img = p.w.Canvas().Capture() })
			return img
		}
	}
	img, moving := settle.Frame(grab)
	if img == nil {
		p.expect(false, "capture "+name+": the window gave a frame",
			fmt.Sprintf("no frame in %d tries; is something covering the window?", settle.NilTries))
		return nil
	}
	if moving > 0 {
		p.logf("- STILL MOVING `%s.png`: %.1f%% of it never stops and is painted grey\n", name, 100*moving)
	}
	return img
}

func (p *probe) shot(name, note string) {
	img := p.capture(name)
	if img == nil {
		return
	}
	f, err := probeFile(p.dir, name+".png")
	if err == nil {
		err = errors.Join(png.Encode(f, img), f.Close())
	}
	if err != nil {
		p.logf("- capture %s failed: %v\n", name, err)
		return
	}
	p.shots++
	p.logf("- LOOK `%s.png`: %s\n", name, note)
}

func (p *probe) selectTab(name string) {
	bellui.DoAndWait(func() {
		for i, it := range p.tabs.Items() {
			if it.Text == name {
				p.tabs.SelectIndex(i)
			}
		}
	})
	p.settle(300 * time.Millisecond)
}

// found is a visible object and where the walk put it on the canvas.
type found struct {
	obj    core.CanvasObject
	pos    geo.Position
	scroll *container.Scroll // the nearest scroll around it, if any
}

// find returns the first visible object, in the content and then the
// overlays, that match accepts.
func (p *probe) find(match func(core.CanvasObject) bool) (found, bool) {
	var res found
	var ok bool
	bellui.DoAndWait(func() {
		roots := []core.CanvasObject{p.w.Canvas().Content()}
		roots = append(roots, p.w.Canvas().Overlays().List()...)
		for _, root := range roots {
			var scrolls []*container.Scroll
			driver.WalkVisibleObjectTree(root, func(o core.CanvasObject, pos, _ geo.Position, _ geo.Size) bool {
				if s, isScroll := o.(*container.Scroll); isScroll {
					scrolls = append(scrolls, s)
				}
				if match(o) {
					res = found{obj: o, pos: pos}
					if len(scrolls) > 0 {
						res.scroll = scrolls[len(scrolls)-1]
					}
					ok = true
					return true
				}
				return false
			}, func(o core.CanvasObject, _ geo.Position, _ core.CanvasObject) {
				if s, isScroll := o.(*container.Scroll); isScroll && len(scrolls) > 0 && scrolls[len(scrolls)-1] == s {
					scrolls = scrolls[:len(scrolls)-1]
				}
			})
			if ok {
				return
			}
		}
	})
	return res, ok
}

func (p *probe) must(what string, match func(core.CanvasObject) bool) found {
	f, ok := p.find(match)
	if !ok {
		panic("not on screen: " + what)
	}
	return f
}

// reveal scrolls f's object into the window and finds it again.
func (p *probe) reveal(what string, match func(core.CanvasObject) bool) found {
	f := p.must(what, match)
	var h float32
	bellui.DoAndWait(func() { h = p.w.Canvas().Size().Height })
	size := f.obj.Size()
	if f.scroll != nil && (f.pos.Y < 0 || f.pos.Y+size.Height > h) {
		bellui.DoAndWait(func() {
			off := f.scroll.Offset()
			off.Y += f.pos.Y - h/3
			f.scroll.ScrollToOffset(off)
		})
		p.settle(200 * time.Millisecond)
		f = p.must(what, match)
	}
	return f
}

func (p *probe) moveTo(x, y float32) {
	p.in.mouse(mouseMove, x*p.scale, y*p.scale)
	p.settle(60 * time.Millisecond)
}

func (p *probe) clickAt(x, y float32) {
	p.moveTo(x, y)
	p.in.mouse(mouseDown, x*p.scale, y*p.scale)
	p.settle(40 * time.Millisecond)
	p.in.mouse(mouseUp, x*p.scale, y*p.scale)
	p.settle(250 * time.Millisecond)
}

// centre is where to click f: its middle, or a Check's box, or the middle of
// a Hyperlink's text, since both are laid out across their row and take a
// click only on their box, label or text.
func centre(f found) (float32, float32) {
	s := f.obj.Size()
	switch o := f.obj.(type) {
	case *widget.Check:
		return f.pos.X + s.Height/2, f.pos.Y + s.Height/2
	case *widget.Hyperlink:
		return f.pos.X + o.MinSize().Width/2, f.pos.Y + s.Height/2
	}
	return f.pos.X + s.Width/2, f.pos.Y + s.Height/2
}

// click clicks the middle of the first visible object match accepts,
// scrolling it into view first.
func (p *probe) click(what string, match func(core.CanvasObject) bool) {
	x, y := centre(p.reveal(what, match))
	p.clickAt(x, y)
}

// drag presses at (x, y), moves by (dx, dy) in steps and releases.
func (p *probe) drag(x, y, dx, dy float32) { p.dragIn(x, y, dx, dy, 12, 16*time.Millisecond, 0) }

// dragIn drags in the given number of steps, a pause after each, and holds
// still before letting go.
func (p *probe) dragIn(x, y, dx, dy float32, steps int, pause, hold time.Duration) {
	p.moveTo(x, y)
	p.in.mouse(mouseDown, x*p.scale, y*p.scale)
	p.settle(30 * time.Millisecond)
	for i := 1; i <= steps; i++ {
		done := float32(i) / float32(steps)
		fx, fy := x+dx*done, y+dy*done
		p.in.mouse(mouseDrag, fx*p.scale, fy*p.scale)
		time.Sleep(pause)
	}
	time.Sleep(hold)
	p.in.mouse(mouseUp, (x+dx)*p.scale, (y+dy)*p.scale)
	p.settle(900 * time.Millisecond)
}

// furthest is how far right of its place o gets while do runs. A card that is
// thrown and one that springs back both end up in place, so only the way there
// tells them apart.
func (p *probe) furthest(o core.CanvasObject, do func()) float32 {
	_, right := p.travel(o, do)
	return right
}

// travel is how far left and right of its place o gets while do runs.
func (p *probe) travel(o core.CanvasObject, do func()) (left, right float32) {
	done := make(chan struct{})
	go func() { do(); close(done) }()
	is := func(x core.CanvasObject) bool { return x == o }
	start := p.must("what moves", is).pos.X
	for {
		select {
		case <-done:
			return left, right
		case <-time.After(8 * time.Millisecond):
			if f, ok := p.find(is); ok { // a card in flight is drawn elsewhere on the canvas
				left, right = max(left, start-f.pos.X), max(right, f.pos.X-start)
			}
		}
	}
}

func (p *probe) press(k probeKey) {
	p.in.key(k)
	p.settle(150 * time.Millisecond)
}

// Matchers.

func button(text string) func(core.CanvasObject) bool {
	return func(o core.CanvasObject) bool { b, ok := o.(*widget.Button); return ok && b.Text() == text }
}

func check(text string) func(core.CanvasObject) bool {
	return func(o core.CanvasObject) bool { c, ok := o.(*widget.Check); return ok && c.Text() == text }
}

func chip(text string) func(core.CanvasObject) bool {
	return func(o core.CanvasObject) bool { c, ok := o.(*widget.Chip); return ok && c.Text() == text }
}

func labelPrefix(prefix string) func(core.CanvasObject) bool {
	return func(o core.CanvasObject) bool {
		l, ok := o.(*widget.Label)
		return ok && strings.HasPrefix(l.Text(), prefix)
	}
}

// tab matches a tab bar's button by what a screen reader hears.
func tab(text string) func(core.CanvasObject) bool {
	return func(o core.CanvasObject) bool {
		a, ok := o.(core.Accessible)
		return ok && a.AccessibleRole() == core.RoleTab && a.AccessibleLabel() == text
	}
}

func card(title string) func(core.CanvasObject) bool {
	return func(o core.CanvasObject) bool { c, ok := o.(*widget.Card); return ok && c.Title() == title }
}

func ofType[T any]() func(core.CanvasObject) bool {
	return func(o core.CanvasObject) bool { _, ok := o.(T); return ok }
}

func (p *probe) text(what string, match func(core.CanvasObject) bool) string {
	f := p.must(what, match)
	var s string
	bellui.DoAndWait(func() { s = f.obj.(*widget.Label).Text() })
	return s
}

func (p *probe) variant(v bellui.ThemeVariant) {
	bellui.DoAndWait(func() { p.a.Settings().SetThemeVariant(v) })
	p.settle(400 * time.Millisecond)
}

// Scenarios.

// control proves the input path: a click on an enabled button through
// AppKit, GLFW and the driver runs its tap handler. Without this, a check that
// expects nothing to happen would pass for the wrong reason.
func (p *probe) control() {
	p.selectTab("Disabled")
	status := labelPrefix("Everything below")
	p.click("Button", button("Button"))
	got := p.text("status", func(o core.CanvasObject) bool {
		l, ok := o.(*widget.Label)
		return ok && (strings.HasPrefix(l.Text(), "Everything below") || strings.Contains(l.Text(), "tapped at"))
	})
	p.expect(strings.HasPrefix(got, "Button tapped"), "a posted click on an enabled Button runs its tap", got)
	if !strings.HasPrefix(got, "Button tapped") {
		panic("posted input does not reach the app; every later result would be meaningless")
	}
	_ = status
}

func statusLabel(o core.CanvasObject) bool {
	l, ok := o.(*widget.Label)
	return ok && (strings.HasPrefix(l.Text(), "Everything below") || strings.Contains(l.Text(), "tapped at") ||
		strings.HasPrefix(l.Text(), "Disabling in"))
}

func (p *probe) disabled() {
	p.selectTab("Disabled")
	p.variant(theme.VariantLight)
	p.shot("wg01-enabled-light", "the Disabled tab, enabled, light")

	p.click("the disable box", check("Disable everything below"))
	got := p.text("status", statusLabel)
	p.expect(got == "Everything below is disabled.", "ticking the box disables the page", got)
	p.shot("wg01-disabled-light", "WG-01: every control in the disabled look (about 38% text colour), light")
	p.variant(theme.VariantDark)
	p.shot("wg01-disabled-dark", "WG-01: the disabled look, dark; a disabled Button's label as readable as the entry's text")
	p.variant(theme.VariantLight)

	for _, b := range []string{"Button", "Icon button"} {
		p.click(b, button(b))
	}
	p.click("Assist chip", chip("Assist chip"))
	p.click("Filter chip", chip("Filter chip"))
	got = p.text("status", statusLabel)
	p.expect(got == "Everything below is disabled.", "WG-01: clicks on disabled buttons and chips report nothing", got)

	// WG-02 / #1378: the link inside the disabled tabs.
	link := func(o core.CanvasObject) bool { _, ok := o.(*widget.Hyperlink); return ok }
	f := p.reveal("the link in the first tab", link)
	x, y := centre(f)
	p.moveTo(x, y) // hover
	p.shot("wg02-link-hover-disabled", "WG-02: the pointer is over the link in the disabled first tab; no hover underline")
	p.clickAt(x, y)
	got = p.text("status", statusLabel)
	p.expect(got == "Everything below is disabled.", "WG-02 (#1378): a click on a link inside a disabled container reaches nothing", got)

	// WG-01 / #1404: the disabled search field's clear button.
	searchText := func() (t string) { bellui.DoAndWait(func() { t = disabledSearch.Text() }); return t }
	var clear core.CanvasObject // read once: find runs its matcher on the main goroutine
	bellui.DoAndWait(func() { clear = disabledSearch.ActionItem() })
	clearButton := func(o core.CanvasObject) bool { return clear != nil && o == clear }
	p.reveal("the form", func(o core.CanvasObject) bool { _, ok := o.(*widget.Form); return ok })
	p.shot("wg01-form-disabled", "WG-01 (#1403): the form's labels, hint, error, fields and buttons all disabled; the search field and date entry too")
	p.click("the disabled search field's clear button", clearButton)
	got = searchText()
	p.expect(got == "clear me with the ✕", "WG-01 (#1404): a click on a disabled search field's ✕ leaves its text", got)

	var before string
	tabs := ofType[*container.AppTabs]()
	inner := p.must("the inner tabs", func(o core.CanvasObject) bool {
		t, ok := o.(*container.AppTabs)
		return ok && t != p.tabs
	})
	bellui.DoAndWait(func() { before = inner.obj.(*container.AppTabs).Selected().Text })
	_ = tabs
	p.click("Second tab", tab("Second tab"))
	var after string
	bellui.DoAndWait(func() { after = inner.obj.(*container.AppTabs).Selected().Text })
	p.expect(after == before, "WG-02: a click on \"Second tab\" switches nothing while disabled", after)

	// WG-03 / #1288: Tab reaches only the two controls above the page.
	p.clickAt(4, 4)
	seen := p.tabWalk(60)
	allowed := true
	for _, s := range seen {
		if s != "Check:Disable everything below" && s != "Button:Disable everything in 3 seconds" {
			allowed = false
		}
	}
	p.expect(allowed && len(seen) > 0, "WG-03 (#1288): Tab stops only on the box and the 3-second button", strings.Join(seen, ", "))

	// Enabled again: the link takes the click and Tab, the control for both.
	p.click("the disable box", check("Disable everything below"))
	f = p.reveal("the link in the first tab", link)
	x, y = centre(f)
	p.clickAt(x, y)
	got = p.text("status", statusLabel)
	p.expect(strings.HasPrefix(got, "Link tapped"), "control: enabled, the same click reaches the link", got)
	seen = p.tabWalk(120)
	reached := false
	for _, s := range seen {
		if strings.HasPrefix(s, "Hyperlink") {
			reached = true
		}
	}
	p.expect(reached, "control: enabled, Tab reaches the link", fmt.Sprintf("%d stops", len(seen)))

	p.click("the search field's clear button", clearButton)
	got = searchText()
	p.expect(got == "", "control: enabled, the same click on the ✕ clears the search field", got)
	bellui.DoAndWait(func() { disabledSearch.SetText("clear me with the ✕") })
}

// tabWalk presses Tab n times and returns each newly focused object,
// described by type and text.
func (p *probe) tabWalk(n int) []string {
	var seen []string
	for i := 0; i < n; i++ {
		p.in.key(keyTab)
		p.settle(40 * time.Millisecond)
		var d string
		bellui.DoAndWait(func() {
			switch o := p.w.Canvas().Focused().(type) {
			case nil:
			case *widget.Check:
				d = "Check:" + o.Text()
			case *widget.Button:
				d = "Button:" + o.Text()
			case *widget.Hyperlink:
				d = "Hyperlink:" + o.Text()
			default:
				d = fmt.Sprintf("%T", o)
			}
		})
		if d != "" && !slices.Contains(seen, d) {
			seen = append(seen, d)
		}
	}
	return seen
}

func (p *probe) chips() {
	p.selectTab("Chips & layout")
	p.variant(theme.VariantLight)
	status := labelPrefix("Selected:")
	p.shot("wg07-off-light", "WG-07: all chips off")
	p.click("Rock", chip("Rock"))
	got := p.text("status", status)
	p.expect(strings.Contains(got, "Rock is now selected"), "WG-07: the first tap selects Rock", got)
	p.shot("wg07-rock-selected-light", "WG-07: Rock selected: filled, a check mark in front")
	p.click("Rock", chip("Rock"))
	got = p.text("status", status)
	p.expect(strings.Contains(got, "Rock is now excluded") && strings.Contains(got, "Excluded: Rock"), "WG-07: the second tap excludes Rock", got)
	p.shot("wg07-rock-excluded-light", "WG-07: Rock excluded: a cross in front, a red outline, label struck through")
	var label string
	f := p.must("Rock", chip("Rock"))
	bellui.DoAndWait(func() { label = f.obj.(*widget.Chip).AccessibleLabel() })
	p.expect(label == "Rock, excluded", "A11Y-08: the excluded chip's accessible label", label)
	p.click("Rock", chip("Rock"))
	got = p.text("status", status)
	p.expect(strings.Contains(got, "Rock is now off") && strings.Contains(got, "Selected: none"), "WG-07: the third tap turns Rock off", got)

	for _, s := range []string{"Jazz", "Pop", "Folk"} {
		p.click(s, chip(s))
		p.click(s, chip(s))
	}
	p.click("Rock", chip("Rock"))
	p.click("Rock", chip("Rock"))
	got = p.text("status", status)
	p.expect(strings.Contains(got, "cannot be excluded") && strings.Contains(got, "Selected: Rock"), "WG-07: the last style cannot be excluded", got)
	p.shot("wg07-mixed-light", "WG-07: Rock selected, Jazz, Pop and Folk excluded, light")
	p.variant(theme.VariantDark)
	p.shot("wg07-mixed-dark", "WG-07: the same, dark: the three states still easy to tell apart")
	p.click("the disable box", check("Disable the group"))
	p.shot("wg07-mixed-disabled-dark", "WG-07: disabled: check mark, crosses and strike-through kept in the disabled colours")
	p.click("Jazz", chip("Jazz"))
	got = p.text("status", status)
	p.expect(strings.Contains(got, "Excluded: Jazz, Pop, Folk"), "WG-07: a disabled group takes no tap", got)
	p.click("the disable box", check("Disable the group"))
	p.variant(theme.VariantLight)

	p.click("Medium", chip("Medium"))
	p.click("Medium", chip("Medium"))
	var sel []string
	g := p.must("the single group", func(o core.CanvasObject) bool {
		c, ok := o.(*widget.ChipGroup)
		return ok && len(c.Options()) > 0 && c.Options()[0] == "Small"
	})
	bellui.DoAndWait(func() { sel = g.obj.(*widget.ChipGroup).Selected() })
	p.expect(len(sel) == 0, "WG-07: in the one-at-a-time group a second tap deselects, never excludes", fmt.Sprint(sel))
}

func (p *probe) layouts() {
	p.selectTab("Chips & layout")
	group := func(o core.CanvasObject) bool {
		c, ok := o.(*widget.ChipGroup)
		return ok && len(c.Options()) > 0 && c.Options()[0] == "Ocean"
	}
	radio := p.must("the alignment choice", func(o core.CanvasObject) bool {
		r, ok := o.(*widget.RadioGroup)
		return ok && len(r.Options()) == 3 && r.Options()[0] == "Start"
	})
	for _, rtl := range []bool{false, true} {
		if rtl {
			p.click("the direction switch", button("Toggle the app's direction (RTL / auto)"))
		}
		dir := "ltr"
		if rtl {
			dir = "rtl"
		}
		for _, a := range []string{"Start", "Center", "End"} {
			bellui.DoAndWait(func() { radio.obj.(*widget.RadioGroup).SetSelected(a) })
			p.settle(250 * time.Millisecond)
			p.reveal("the chip rows", group)
			p.shot("rtl07-chips-"+strings.ToLower(a)+"-"+dir, fmt.Sprintf("RTL-07: chip rows at %s, %s; the radio row above them mirrored too (#1392)", a, dir))
		}
		// The alignment choice is a horizontal RadioGroup: its options run
		// right-to-left too (#1392).
		text := func(t string) func(core.CanvasObject) bool {
			return func(o core.CanvasObject) bool { c, ok := o.(*canvas.Text); return ok && c.Text() == t }
		}
		st := p.must("the Start option", text("Start"))
		en := p.must("the End option", text("End"))
		if rtl {
			p.expect(st.pos.X > en.pos.X, "RTL-07 (#1392): right-to-left, the radio options run from the right", fmt.Sprintf("Start x=%.0f End x=%.0f", st.pos.X, en.pos.X))
		} else {
			p.expect(st.pos.X < en.pos.X, "RTL-07: left-to-right, the radio options run from the left", fmt.Sprintf("Start x=%.0f End x=%.0f", st.pos.X, en.pos.X))
		}
		one := p.reveal("flow button 1", button("1"))
		two := p.must("flow button 2", button("2"))
		first := p.must("flex 1", button("1 first"))
		last := p.must("flex 3", button("3 last"))
		if rtl {
			p.expect(one.pos.X > two.pos.X, "RTL-07: right-to-left, the flow's 1 is right of 2", fmt.Sprintf("x1=%.0f x2=%.0f", one.pos.X, two.pos.X))
			p.expect(first.pos.X > last.pos.X, "RTL-07: right-to-left, the flex row starts at the right", fmt.Sprintf("first=%.0f last=%.0f", first.pos.X, last.pos.X))
		} else {
			p.expect(one.pos.X < two.pos.X, "RTL-07: left-to-right, the flow's 1 is left of 2", fmt.Sprintf("x1=%.0f x2=%.0f", one.pos.X, two.pos.X))
			p.expect(first.pos.X < last.pos.X, "RTL-07: left-to-right, the flex row starts at the left", fmt.Sprintf("first=%.0f last=%.0f", first.pos.X, last.pos.X))
		}
		p.shot("rtl07-layouts-"+dir, "RTL-07: the row-wrap flow, flex row and CrossStart flex column, "+dir)
	}
	p.click("the direction switch", button("Toggle the app's direction (RTL / auto)"))
	bellui.DoAndWait(func() { radio.obj.(*widget.RadioGroup).SetSelected("Start") })
}

// strokes measures the ring's orange stroke across its middle row at both
// sizes, in captured pixels.
// scopeSlider drives the slider inside the Direction tab's right-to-left
// scope: its minimum is at the right end, and Left raises it (#779).
func (p *probe) scopeSlider() {
	p.selectTab("Direction")
	f := p.reveal("the scope's slider", func(o core.CanvasObject) bool {
		s, ok := o.(*widget.Slider)
		return ok && s.Max() == 10
	})
	slider := f.obj.(*widget.Slider)
	value := func() (v float64) {
		bellui.DoAndWait(func() { v = slider.Value() })
		return v
	}
	size := f.obj.Size()
	y := f.pos.Y + size.Height/2
	p.clickAt(f.pos.X+size.Width-2, y)
	got := value()
	p.expect(got == 0, "RTL-04 (#779): a click at the right end of a right-to-left slider sets its minimum", fmt.Sprint(got))
	p.clickAt(f.pos.X+size.Width/4, y)
	quarter := value()
	p.expect(quarter >= 7 && quarter <= 8, "RTL-04 (#779): a quarter from the left is three quarters up", fmt.Sprint(quarter))
	p.press(keyLeft)
	got = value()
	p.expect(got == quarter+1, "RTL-04 (#779): Left moves the thumb left, which raises the value", fmt.Sprintf("%v after %v", got, quarter))
	p.shot("rtl04-scope-slider", "RTL-04: the scope's slider runs from the right, its thumb three quarters up")
	bellui.DoAndWait(func() { slider.SetValue(3) })
}

func (p *probe) strokes() {
	p.selectTab("Chips & layout")
	f := p.reveal("the stroke card", card("SVG strokes scale"))
	img := p.capture("for SM-08")
	if img == nil {
		return
	}
	var canvasW float32
	bellui.DoAndWait(func() { canvasW = p.w.Canvas().Size().Width })
	px := float32(img.Bounds().Dx()) / canvasW // pixels per dp
	p.logf("- capture %d px wide for %.0f dp: %.2f px per dp\n", img.Bounds().Dx(), canvasW, px)

	var widths []float32
	for _, size := range []float32{40, 240} {
		sz := size
		img2, ok := p.find(func(o core.CanvasObject) bool {
			i, isImg := o.(*canvas.Image)
			return isImg && i.Resource() != nil && i.Resource().Name() == "stroke.svg" && i.Size().Width == sz
		})
		if !ok {
			p.expect(false, fmt.Sprintf("SM-08: the %v dp ring is on screen", size), "not found")
			return
		}
		cy := int((img2.pos.Y + sz/2) * px)
		x0, x1 := int(img2.pos.X*px), int((img2.pos.X+sz)*px)
		run, best := 0, 0
		for x := x0; x < x1; x++ {
			r, g, b, _ := img.At(x, cy).RGBA()
			if r>>8 > 170 && g>>8 > 40 && g>>8 < 140 && b>>8 < 90 {
				run++
				if run > best {
					best = run
				}
			} else if best > 0 && run > 0 {
				break // the first stroke, the ring's left side, is enough
			} else {
				run = 0
			}
		}
		want := 7.0 / 120 * sz * px
		widths = append(widths, float32(best))
		p.expect(float32(best) >= want*0.7 && float32(best) <= want*1.3+1,
			fmt.Sprintf("SM-08 (#1292): the %v dp ring's stroke is about %.1f px (7/120 of its size)", size, want), fmt.Sprintf("%d px", best))
	}
	if len(widths) == 2 && widths[0] > 0 {
		p.logf("- stroke ratio large/small: %.2f (the sizes' ratio is 6)\n", widths[1]/widths[0])
	}
	_ = f
	p.shot("sm08-strokes", "SM-08: the small ring is the large one shrunk, its stroke not filling it in")
}

func (p *probe) swipes() {
	p.selectTab("Swipes")
	cardMatch := func(o core.CanvasObject) bool {
		s, ok := o.(*widget.SwipeArea)
		if !ok {
			return false
		}
		c, isCard := s.Content().(*widget.Card)
		return ok && isCard && c.Title() == "Swipe card"
	}
	f := p.reveal("the swipe card", cardMatch)
	x, y := centre(f)
	p.drag(x, y, -260, 0)
	got := p.text("card status", labelPrefix("Card:"))
	p.expect(got == "Card: swiped left", "TK-13: a long drag left throws the card", got)

	modes := func(o core.CanvasObject) bool { s, ok := o.(*widget.SwipeArea); return ok && s.Directions() != nil }
	f = p.reveal("the directions card", modes)
	x, y = centre(f)
	var before core.CanvasObject
	bellui.DoAndWait(func() { before = f.obj.(*widget.SwipeArea).Content() })
	const pull = 260
	furthest := p.furthest(before, func() { p.drag(x, y, pull, 0) })
	got = p.text("directions status", labelPrefix("Directions card:"))
	p.expect(furthest > pull/2 && furthest <= pull+1, "TK-13 (#1103): let go to the right, the card goes no further that way",
		fmt.Sprintf("pulled %d, went %.0f", pull, furthest))
	var after core.CanvasObject
	bellui.DoAndWait(func() { after = f.obj.(*widget.SwipeArea).Content() })
	p.expect(got == "Directions card: swiped right (1 so far)" && after == before,
		"TK-13 (#1103): right springs the card back, reported once, no new card", got)
	p.drag(x, y, 0, -120)
	p.drag(x, y, 0, 120)
	got = p.text("directions status", labelPrefix("Directions card:"))
	p.expect(got == "Directions card: swiped right (1 so far)", "TK-13 (#1103): up and down report nothing", got)
	p.drag(x, y, -260, 0)
	got = p.text("directions status", labelPrefix("Directions card:"))
	bellui.DoAndWait(func() { after = f.obj.(*widget.SwipeArea).Content() })
	p.expect(got == "Directions card: swiped left (2 so far)" && after != before, "TK-13 (#1103): left throws it and a new card comes", got)
}

func (p *probe) carousel() {
	p.selectTab("Touch & keys")
	label := labelPrefix("Carousel page")
	page := func(n int) (o core.CanvasObject, x, y float32) {
		f := p.reveal("a carousel page", card(fmt.Sprintf("Page %d", n)))
		x, y = centre(f)
		return f.obj, x, y
	}
	at := func(o core.CanvasObject) float32 {
		return p.must("a carousel page", func(x core.CanvasObject) bool { return x == o }).pos.X
	}
	flick := func(n int) { // too short to page by its length, so only its speed can
		_, x, y := page(n)
		p.dragIn(x, y, -50, 0, 4, 8*time.Millisecond, 0)
	}

	first, x, y := page(1)
	rest := at(first)
	const quarter = 55 // of a page, and under the fifth of the carousel that pages
	left, _ := p.travel(first, func() { p.dragIn(x, y, -quarter, 0, 11, 30*time.Millisecond, 200*time.Millisecond) })
	p.expect(left > quarter/2 && left <= quarter+1, "TK-03: the page follows a slow drag", fmt.Sprintf("dragged %d, went %.0f", quarter, left))
	got := p.text("carousel page", label)
	p.expect(got == "Carousel page 1 of 3" && at(first) == rest, "TK-03: let go, it goes back to page 1",
		fmt.Sprintf("%s, %.1f from its place", got, at(first)-rest))

	flick(1)
	got = p.text("carousel page", label)
	p.expect(got == "Carousel page 2 of 3", "TK-03 (#751): a flick no longer than that pages", got)

	p.click("the add button", button("Add a carousel page"))
	p.click("the add button", button("Add a carousel page"))
	for n := 2; n < 5; n++ {
		flick(n)
	}
	got = p.text("carousel page", label)
	p.expect(got == "Carousel page 5 of 5", "TK-03 (#761): the added pages can be reached", got)

	last, x, y := page(5)
	rest = at(last)
	const past = 90
	left, _ = p.travel(last, func() { p.drag(x, y, -past, 0) })
	got = p.text("carousel page", label)
	p.expect(left > 5 && left < past/2, "TK-03: past the last page it resists", fmt.Sprintf("dragged %d, went %.0f", past, left))
	p.expect(got == "Carousel page 5 of 5" && at(last) == rest, "TK-03: it springs back and does not wrap round",
		fmt.Sprintf("%s, %.1f from its place", got, at(last)-rest))
}

// leaveTab checks the ways out of an entry that types a tab (#340, #357).
func (p *probe) leaveTab() {
	p.selectTab("Swipes")
	multi := func(o core.CanvasObject) bool { e, ok := o.(*widget.Entry); return ok && e.MultiLine() }
	entry := p.reveal("the multi-line entry", multi).obj.(*widget.Entry)
	tabs := func() (n int, focused bool) {
		bellui.DoAndWait(func() {
			n = strings.Count(entry.Text(), "\t")
			focused = p.w.Canvas().Focused() == event.Focusable(entry)
		})
		return n, focused
	}
	leaves := func(how string, keys ...probeKey) {
		p.click("the multi-line entry", multi)
		before, focused := tabs()
		p.expect(focused, "TK-08: a click focuses the entry", fmt.Sprintf("focused %v", focused))
		p.press(keyTab)
		n, focused := tabs()
		p.expect(n == before+1 && focused, "TK-08: Tab types a tab and stays", fmt.Sprintf("%d typed, focused %v", n-before, focused))
		for _, k := range keys {
			p.press(k)
		}
		after, focused := tabs()
		var next string
		bellui.DoAndWait(func() { next = fmt.Sprintf("%T", p.w.Canvas().Focused()) })
		p.expect(after == n && !focused && next != "<nil>", "TK-08: "+how+" moves on to the next control",
			fmt.Sprintf("%d typed, focus on %s", after-n, next))
	}
	leaves("Escape, then Tab", keyEscape, keyTab)
	if ctrlTabLeaves {
		leaves("Ctrl+Tab", keyLeave)
	}
}

func (p *probe) keys() {
	p.selectTab("Touch & keys")
	target := card("Key target")
	p.click("the key target", target)
	label := labelPrefix("Key target:")
	got := p.text("key target", label)
	p.expect(got == "Key target: focused, press a key", "TK-06: a click focuses the key target", got)
	p.press(keyReturn)
	got = p.text("key target", label)
	p.expect(got == "Key target: key Return", "TK-06: Return reaches it", got)
	p.press(keyLeft)
	got = p.text("key target", label)
	p.expect(got == "Key target: key Left", "TK-06: the left arrow reaches it", got)
	p.press(keyA)
	got = p.text("key target", label)
	p.expect(got == "Key target: rune 'a'", "TK-06: a letter arrives as a rune", got)
}

func (p *probe) locales() {
	p.selectTab("Locale")
	info := labelPrefix("Locale:")
	for _, c := range []struct {
		loc  string
		want []string
		id   string
	}{
		{"en-US", []string{"Cancel", "03/09/2026", "1,234,567.89", "red, green, and blue"}, "I18N-01"},
		{"de-DE", []string{"Abbrechen", "09.03.2026", "1.234.567,89", "red, green und blue"}, "I18N-01"},
		{"ja-JP", []string{"キャンセル", "2026/03/09", "red、green、blue"}, "I18N-01"},
		{"fa-IR", []string{"Right-to-left: true", "Hello Ada"}, "I18N-03"},
		{"ar-EG", []string{"Right-to-left: true", "مرحبا Ada"}, "I18N-03"},
		{"sr-RS", []string{"\"Cancel\": Cancel", "09.03.2026"}, "I18N-04"},
		{"he-IL", []string{"Right-to-left: true", "\"Cancel\": Cancel"}, "I18N-04"},
		{"pt-BR", []string{"Cancelar", "red, green e blue"}, "I18N-04"},
	} {
		p.click(c.loc, button(c.loc))
		got := p.text("locale info", info)
		missing := []string{}
		for _, w := range c.want {
			if !strings.Contains(got, w) {
				missing = append(missing, w)
			}
		}
		p.expect(len(missing) == 0, fmt.Sprintf("%s: %s shows %s", c.id, c.loc, strings.Join(c.want, " · ")),
			strings.ReplaceAll(got, "\n", " | "))
		if c.loc == "fa-IR" {
			p.shot("i18n03-fa-ir", "I18N-03: the whole window right-to-left, English greeting")
		}
	}
	p.click("System", button("System"))
}

func (p *probe) drawer() {
	p.selectTab("Drawer")
	state := labelPrefix("Drawer:")
	p.click("Show", button("Show"))
	p.settle(400 * time.Millisecond)
	got := p.text("drawer state", state)
	p.expect(got == "Drawer: open. OnOpenChanged has fired 1 times.", "WG-05: Show opens it, reported once", got)
	p.shot("wg05-start-open", "WG-05: the drawer at the start (left) edge, the rest dimmed")
	var w, h float32
	bellui.DoAndWait(func() { s := p.w.Canvas().Size(); w, h = s.Width, s.Height })
	p.clickAt(w-30, h/2)
	p.settle(400 * time.Millisecond)
	got = p.text("drawer state", state)
	p.expect(got == "Drawer: closed. OnOpenChanged has fired 2 times.", "WG-05: a click on the dimmed area closes it", got)
	p.click("Show", button("Show"))
	p.settle(400 * time.Millisecond)
	p.press(keyEscape)
	p.settle(400 * time.Millisecond)
	got = p.text("drawer state", state)
	p.expect(got == "Drawer: closed. OnOpenChanged has fired 4 times.", "WG-05: Escape closes it", got)

	side := p.must("the edge choice", func(o core.CanvasObject) bool {
		r, ok := o.(*widget.RadioGroup)
		return ok && len(r.Options()) == 2 && r.Options()[0] == "Start edge"
	})
	bellui.DoAndWait(func() { side.obj.(*widget.RadioGroup).SetSelected("End edge") })
	p.click("Show", button("Show"))
	p.settle(400 * time.Millisecond)
	p.shot("wg05-end-open", "WG-05: the drawer at the end (right) edge")
	p.press(keyEscape)
	p.settle(400 * time.Millisecond)
	bellui.DoAndWait(func() { side.obj.(*widget.RadioGroup).SetSelected("Start edge") })
}

func (p *probe) override() {
	p.selectTab("Theme override")
	for _, v := range []bellui.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		p.variant(v)
		name := map[bellui.ThemeVariant]string{theme.VariantLight: "light", theme.VariantDark: "dark"}[v]
		p.shot("sm06-list-"+name, "SM-06: list rows yellow, separators and the tab accent orange, "+name+" app theme")
	}
	p.variant(theme.VariantLight)
}

// padding switches to a theme with another padding and back, and checks that
// the content fits the window each time with no resize (#2030).
func (p *probe) padding() {
	p.selectTab("Fit")
	fits := func(what string) {
		at := p.must("the content", func(o core.CanvasObject) bool { return o == core.CanvasObject(p.tabs) }).pos
		var canvasSize, size geo.Size
		var pad float32
		bellui.DoAndWait(func() {
			canvasSize, size, pad = p.w.Canvas().Size(), p.tabs.Size(), theme.Padding()
		})
		// Above it there may be a menu bar, where the system has none of its own.
		right, bottom := canvasSize.Width-at.X-size.Width, canvasSize.Height-at.Y-size.Height
		near := func(a, b float32) bool { return a-b < 0.5 && b-a < 0.5 }
		p.expect(near(at.X, pad) && near(right, pad) && near(bottom, pad) && at.Y >= pad-0.5 && at.Y < pad+40,
			"SM-09 (#2030): the content fills the window less the padding, "+what,
			fmt.Sprintf("padding %.0f, distances left %.0f, top %.0f, right %.0f, bottom %.0f", pad, at.X, at.Y, right, bottom))
	}
	fits("before")
	wide := check("Use a theme with wide padding")
	p.click("the padding box", wide)
	p.expect(theme.Padding() == widePadding, "control: the theme's padding changed", fmt.Sprint(theme.Padding()))
	fits("after a theme with wide padding")
	p.shot("sm09-wide-padding", "SM-09: the tab bar and card end the same distance from every edge of the window")
	p.click("the padding box", wide)
	fits("back with the default theme")
}

// sheet opens a bottom sheet with a label that wraps, and checks that its last
// button is all in the window (#2055).
func (p *probe) sheet() {
	p.selectTab("Fit")
	p.click("the sheet button", button("Open a bottom sheet"))
	p.settle(500 * time.Millisecond)
	f := p.must("the sheet's last button", button("Close the sheet"))
	var bottom, height float32
	bellui.DoAndWait(func() {
		bottom, height = f.pos.Y+f.obj.Size().Height, p.w.Canvas().Size().Height
	})
	p.expect(bottom <= height, "WG-09 (#2055): the sheet is tall enough for its wrapped text, so its last button is in the window",
		fmt.Sprintf("the button ends at %.1f of %.1f", bottom, height))
	p.shot("wg09-sheet", "WG-09: the text on several lines, the whole button under it")
	bellui.DoAndWait(func() { f.obj.(*widget.Button).OnTapped()() })
	p.settle(500 * time.Millisecond)
}

// windowSize checks the window keeps its size when the tabs with wrapping
// content open, and can be made smaller again.
func (p *probe) windowSize() {
	if noResize {
		p.logf("- NOT RUN: the app cannot size its window here\n")
		return
	}
	var start, after geo.Size
	bellui.DoAndWait(func() { start = p.w.Canvas().Size() })
	for _, t := range []string{"Chips & layout", "Text"} {
		p.selectTab(t)
	}
	p.settle(300 * time.Millisecond)
	bellui.DoAndWait(func() { after = p.w.Canvas().Size() })
	p.expect(after.Height <= start.Height+1, "SM-07 (#1349): opening the wrapping tabs does not make the window taller",
		fmt.Sprintf("%.0fx%.0f then %.0fx%.0f", start.Width, start.Height, after.Width, after.Height))
	// The smallest the window goes before and after widening: #1346 made
	// widening raise the floor to the widest row.
	smallest := func() geo.Size {
		bellui.DoAndWait(func() { p.w.Resize(geo.NewSize(300, 300)) })
		p.settle(500 * time.Millisecond)
		var s geo.Size
		bellui.DoAndWait(func() { s = p.w.Canvas().Size() })
		return s
	}
	floor := smallest()
	bellui.DoAndWait(func() { p.w.Resize(geo.NewSize(start.Width+300, start.Height)) })
	p.settle(500 * time.Millisecond)
	var wide geo.Size
	bellui.DoAndWait(func() { wide = p.w.Canvas().Size() })
	small := smallest()
	p.expect(wide.Width > start.Width && small.Width <= floor.Width+1 && small.Height <= floor.Height+1,
		"SM-07 (#1346): after widening, the window goes back down to the same smallest size",
		fmt.Sprintf("smallest %.0fx%.0f, widened to %.0f, then smallest %.0fx%.0f", floor.Width, floor.Height, wide.Width, small.Width, small.Height))
	p.shot("sm07-small-text", "SM-07: the Text tab at its smallest; the flow re-wrapped to fit")
	bellui.DoAndWait(func() { p.w.Resize(start) })
	p.settle(400 * time.Millisecond)
}

// fastRecord writes what ED-05's clicks reached: the locale each press set,
// in order, the Locale tab's scroll offset before and after, the window's
// direction and how many overlays are open. A failing run then says which
// click went where (#1431).
func (p *probe) fastRecord(scroll *container.Scroll, offStart float32) {
	var presses []string
	var offEnd float32
	var rtl bool
	var overlays int
	bellui.DoAndWait(func() {
		presses = append(presses, localePresses...)
		if scroll != nil {
			offEnd = scroll.Offset().Y
		}
		rtl = lang.IsRTL()
		overlays = len(p.w.Canvas().Overlays().List())
	})
	p.logf("- INFO: ED-05 record: %d presses, scroll offset %.1f then %.1f, right-to-left %v, %d overlay(s) open: %s\n",
		len(presses), offStart, offEnd, rtl, overlays, strings.Join(presses, " "))
}

func (p *probe) fast() {
	p.selectTab("Locale")
	locs := []string{"en-US", "de-DE", "ar-EG", "ja-JP", "fa-IR", "pt-BR"}
	pos := map[string][2]float32{}
	var scroll *container.Scroll
	for _, l := range locs {
		f := p.reveal(l, button(l))
		x, y := centre(f)
		pos[l] = [2]float32{x, y}
		scroll = f.scroll
	}
	var offStart float32
	bellui.DoAndWait(func() {
		localePresses = nil
		if scroll != nil {
			offStart = scroll.Offset().Y
		}
	})
	var at [][2]float32
	for i := range 60 {
		c := pos[locs[i%len(locs)]]
		at = append(at, [2]float32{c[0] * p.scale, c[1] * p.scale})
	}
	startT := time.Now()
	p.in.clicks(at, 15*time.Millisecond)
	// AppKit takes each click in turn, so on a Mac this follows the app's pace.
	p.logf("- INFO: ED-05: %d clicks posted in %v\n", len(at), time.Since(startT).Round(time.Millisecond))
	done := make(chan struct{})
	go func() { bellui.DoAndWait(func() {}); close(done) }()
	select {
	case <-done:
	case <-time.After(fastLimit):
		p.expect(false, "ED-05: the app keeps up with 60 clicks in about a second", fmt.Sprintf("the main loop did not answer in %v", fastLimit))
		return
	}
	p.settle(800 * time.Millisecond)
	p.fastRecord(scroll, offStart)
	var presses []string
	bellui.DoAndWait(func() { presses = append(presses, localePresses...) })
	p.expect(len(presses) == len(at), "ED-05: every fast click presses a button", fmt.Sprintf("%d of %d", len(presses), len(at)))
	// A right-to-left locale mirrors the row, so the buttons are not locs in
	// turn. But each round starts from the same locale, so it is like the first.
	inTurn := 0
	for i, l := range presses {
		if l == presses[i%len(locs)] {
			inTurn++
		}
	}
	p.expect(inTurn == len(at), "ED-05 (#2105): every round of fast clicks presses the same buttons", fmt.Sprintf("%d of %d", inTurn, len(at)))
	last := locs[(60-1)%len(locs)]
	got := p.text("locale info", labelPrefix("Locale:"))
	p.expect(strings.HasPrefix(got, "Locale: "+last[:2]), fmt.Sprintf("ED-05: after 60 fast clicks it ends on the last one, %s", last),
		fmt.Sprintf("%s in %v", strings.SplitN(got, "\n", 2)[0], time.Since(startT).Round(time.Millisecond)))
	p.click("System", button("System"))
	_ = lang.CurrentLocale
}
