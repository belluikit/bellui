package editor

import (
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
)

// TestSetGutter_AfterRender installs, swaps and removes a gutter on an editor that
// has already rendered (#281).
func TestSetGutter_AfterRender(t *testing.T) {
	test.NewTempApp(t)
	e := NewEditor()
	e.SetText("one\ntwo\nthree")
	win := test.NewWindow(e)
	defer win.Close()
	win.Resize(geo.NewSize(300, 200))

	// NewEditor defaults to a line-number gutter, applied by CreateRenderer.
	if e.gutterW == nil {
		t.Fatal("default line-number gutter was not applied at first render")
	}
	if got := len(e.hbox.Objects()); got != 2 {
		t.Fatalf("hbox holds %d objects, want 2 (gutter + center)", got)
	}

	// Remove after first render.
	e.SetGutter(nil)
	if e.gutterW != nil {
		t.Error("SetGutter(nil) left a gutter widget installed")
	}
	if e.entry.SuppressGutter() {
		t.Error("entry's built-in gutter still suppressed after removing the gutter")
	}
	if got := len(e.hbox.Objects()); got != 1 {
		t.Errorf("hbox holds %d objects after removal, want 1 (center)", got)
	}

	// Install after first render — the player use case: a reconfigured
	// composite replacing whatever the editor was built with.
	comp := NewCompositeGutter(NewLineNumberGutter(), NewBreakpointGutter(nil))
	e.SetGutter(comp)
	if e.gutterW == nil {
		t.Fatal("SetGutter did not build the gutter widget")
	}
	if e.gutterW.provider != GutterProvider(comp) {
		t.Error("gutter widget does not capture the newly assigned provider")
	}
	if !e.entry.SuppressGutter() {
		t.Error("entry's built-in gutter not suppressed after installing a gutter")
	}
	if got := len(e.hbox.Objects()); got != 2 {
		t.Fatalf("hbox holds %d objects after install, want 2 (gutter + center)", got)
	}

	// Swap the provider once more.
	ln := NewLineNumberGutter()
	e.SetGutter(ln)
	if e.gutterW == nil || e.gutterW.provider != GutterProvider(ln) {
		t.Error("SetGutter did not use the swapped provider")
	}
}

// TestSetDecorators_AfterRender changes both kinds of decorators of a rendered
// editor, which rebuilds the overlay and keeps the internal decorators.
func TestSetDecorators_AfterRender(t *testing.T) {
	test.NewTempApp(t)
	e := NewEditor()
	e.SetText("one\ntwo\nthree")
	win := test.NewWindow(e)
	defer win.Close()
	win.Resize(geo.NewSize(300, 200))

	if e.decOverlay == nil {
		t.Fatal("expected the decorator overlay to exist after first render")
	}
	if got := len(e.decOverlay.decorators); got != 0 {
		t.Fatalf("bare editor overlay holds %d row decorators, want 0", got)
	}
	internalSpans := len(e.decOverlay.spanDecorators)
	if internalSpans == 0 {
		t.Fatal("expected internal span decorators (search matches etc.) on a bare editor")
	}

	cur := NewCurrentLineDecorator(1)
	spans := &StaticSpanDecorator{}
	prev := e.decOverlay
	e.SetDecorators([]RowDecorator{cur})
	e.SetSpanDecorators([]SpanDecorator{spans})

	if e.decOverlay == prev {
		t.Fatal("the setters did not rebuild the overlay")
	}
	if got := len(e.decOverlay.decorators); got != 1 {
		t.Errorf("overlay holds %d row decorators, want 1", got)
	}
	if got := len(e.decOverlay.spanDecorators); got != internalSpans+1 {
		t.Errorf("overlay holds %d span decorators, want host's 1 + the %d internal ones",
			got, internalSpans)
	}
	if e.decOverlay.spanDecorators[0] != SpanDecorator(spans) {
		t.Error("host span decorators should come first, before the internal set")
	}

	// The rebuilt overlay must actually be in the layout — the center stack the
	// hbox holds — or it would never paint.
	center, ok := e.hbox.Objects()[len(e.hbox.Objects())-1].(*bellui.Container)
	if !ok {
		t.Fatal("expected the hbox's last object to be the center stack container")
	}
	found := false
	for _, o := range center.Objects() {
		if o == core.CanvasObject(e.decOverlay) {
			found = true
			break
		}
	}
	if !found {
		t.Error("rebuilt overlay is not part of the editor's center stack")
	}
}

// TestSetGutter_BeforeRender sets a gutter before the editor is shown, which only
// keeps it until CreateRenderer.
func TestSetGutter_BeforeRender(t *testing.T) {
	test.NewTempApp(t)
	e := NewEditor()
	e.SetText("one\ntwo")
	ln := NewLineNumberGutter()
	e.SetGutter(ln)

	win := test.NewWindow(e)
	defer win.Close()
	win.Resize(geo.NewSize(300, 200))

	if e.gutterW == nil || e.gutterW.provider != GutterProvider(ln) {
		t.Error("gutter not installed after the first show")
	}
	if got := len(e.hbox.Objects()); got != 2 {
		t.Errorf("hbox holds %d objects, want 2", got)
	}
	if e.decOverlay == nil {
		t.Fatal("no decorator overlay after the first show")
	}
	if len(e.decOverlay.spanDecorators) == 0 {
		t.Error("internal span decorators missing after the first show")
	}
}

// TestApply_PreservesScrollOffset pins the offset invariant of a rebuild: the
// gutter widget and decorator overlay are new objects, and a scrolled editor
// must hand them its current offset — OnScrolled only fires on a move, so a
// widget left at 0 would draw (and hit-test) a viewport off. It drives the
// unexported helpers on purpose: the refresh chain of the setters happens
// to re-notify OnScrolled today, which would mask the invariant rather than
// test it.
func TestApply_PreservesScrollOffset(t *testing.T) {
	test.NewTempApp(t)
	e := NewEditor()
	e.SetText("one\ntwo\nthree\nfour\nfive\nsix\nseven\neight")
	win := test.NewWindow(e)
	defer win.Close()
	win.Resize(geo.NewSize(300, 100))

	const off = 42
	scrollTo(e, off)

	e.gutter = NewLineNumberGutter()
	e.applyGutter()
	if e.gutterW.scrollY != off {
		t.Errorf("re-applied gutter starts at scrollY %v, want the editor's %v",
			e.gutterW.scrollY, float32(off))
	}

	e.decorators = []RowDecorator{NewCurrentLineDecorator(1)}
	e.applyDecorators()
	if e.decOverlay.scrollY != off {
		t.Errorf("re-applied overlay starts at scrollY %v, want the editor's %v",
			e.decOverlay.scrollY, float32(off))
	}
}
