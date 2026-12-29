package common

import (
	"fmt"
	"image/color"
	"runtime"
	"testing"
	"time"
	"weak"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/painter/software"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// hearer logs what it is told, and what becomes of its renderer.
type hearer struct {
	widget.BaseWidget
	log   *[]string
	rect  *canvas.Rectangle
	where func(core.Canvas) string
}

func newHearer(log *[]string) *hearer {
	h := &hearer{log: log}
	h.ExtendBaseWidget(h)
	return h
}

func (h *hearer) say(s string) { *h.log = append(*h.log, s) }

func (h *hearer) Attached(c core.Canvas) {
	s := "attached"
	if h.where != nil {
		s += " to " + h.where(c)
	}
	h.say(s)
}
func (h *hearer) Detached() { h.say("detached") }

func (h *hearer) CreateRenderer() core.WidgetRenderer {
	h.say("renderer")
	h.rect = canvas.NewRectangle(color.Black)
	return &hearerRenderer{WidgetRenderer: widget.NewSimpleRenderer(h.rect), h: h}
}

type hearerRenderer struct {
	core.WidgetRenderer
	h *hearer
}

func (r *hearerRenderer) Destroy() { r.h.say("destroyed") }

// take returns the log so far, and empties it.
func take(log *[]string) []string {
	l := *log
	*log = nil
	return l
}

func TestAttachedAndDetached(t *testing.T) {
	test.NewTempApp(t)
	var log []string
	h := newHearer(&log)
	one, two := container.NewVBox(h), container.NewVBox()
	page := container.NewVBox(one, two)
	c := walkedCanvas(page)
	treeFrame(c)
	assert.Equal(t, "attached", log[len(log)-1])
	take(&log)

	one.Remove(h)
	two.Add(h)
	treeFrame(c)
	assert.Empty(t, take(&log), "moved within its canvas")

	two.Remove(h)
	two.Add(h)
	two.Hide()
	treeFrame(c)
	two.Show()
	treeFrame(c)
	assert.Empty(t, take(&log), "taken out and put back, then hidden and shown")

	two.Remove(h)
	assert.Empty(t, take(&log), "the update is not over")
	treeFrame(c)
	assert.Equal(t, []string{"detached", "destroyed"}, take(&log))

	one.Add(h)
	treeFrame(c)
	assert.ElementsMatch(t, []string{"attached", "renderer"}, take(&log))

	w := test.NewWindow(container.NewVBox())
	page.Remove(one)
	w.Content().(*bellui.Container).Add(one)
	w.Canvas().Capture()
	take(&log)
	w.Close()
	assert.Equal(t, []string{"detached", "destroyed"}, take(&log), "its window closed")
}

// A move from one canvas to another is told as both, and the renderer goes along.
func TestAttachedToAnotherCanvas(t *testing.T) {
	test.NewTempApp(t)
	var log []string
	h := newHearer(&log)
	from, to := container.NewVBox(h), container.NewVBox()
	a, b := walkedCanvas(from), walkedCanvas(to)
	h.where = func(c core.Canvas) string {
		return map[core.Canvas]string{a.impl: "a", b.impl: "b"}[c]
	}
	treeFrame(a)
	treeFrame(b)
	take(&log)

	from.Remove(h)
	to.Add(h)
	treeFrame(b)
	assert.Equal(t, []string{"detached", "attached to b"}, take(&log))
	treeFrame(a)
	assert.Empty(t, take(&log))
}

// A widget that takes itself out when it is told it joined, and back in when
// told it left, does not hold up a frame.
type restless struct {
	hearer
	box  *bellui.Container
	rest bool // it does no more, or each later test would settle it again
}

func (r *restless) Attached(core.Canvas) {
	if !r.rest {
		r.say("attached")
		r.box.Remove(r)
	}
}

func (r *restless) Detached() {
	if !r.rest {
		r.say("detached")
		r.box.Add(r)
	}
}

func TestAttachedChangesTheTree(t *testing.T) {
	test.NewTempApp(t)
	var log []string
	box := container.NewVBox()
	r := &restless{box: box}
	defer func() { r.rest = true }()
	r.log = &log
	r.ExtendBaseWidget(r)
	c := walkedCanvas(box)
	box.Add(r)
	treeFrame(c)
	n := len(take(&log))
	assert.Positive(t, n)
	assert.Less(t, n, 200)
}

// A widget measured but never shown lets go of its renderer.
func TestMeasuredWidgetIsReleased(t *testing.T) {
	test.NewTempApp(t)
	var log []string
	c := walkedCanvas(container.NewVBox())
	h := newHearer(&log)
	h.MinSize()
	treeFrame(c)
	assert.Equal(t, []string{"renderer", "destroyed"}, take(&log))
	big := widget.NewLabel("dropped")
	big.MinSize()
	gone := weak.Make(big)
	big = nil
	treeFrame(c)
	runtime.GC()
	runtime.GC()
	assert.Nil(t, gone.Value(), "a widget only measured is held")
	runtime.KeepAlive(c)
}

// A widget back on a canvas at the size it had is laid out again: its new
// renderer knows no size, and a Resize to the same one does nothing. A window's
// frame lays out what is new to it, but a test canvas has no such frame.
func TestWidgetBackIsLaidOut(t *testing.T) {
	test.NewTempApp(t)
	for name, frame := range map[string]func(core.CanvasObject) func(){
		"window": func(box core.CanvasObject) func() {
			c := walkedCanvas(box)
			return func() { treeFrame(c) }
		},
		"test canvas": func(box core.CanvasObject) func() {
			c := test.NewCanvasWithPainter(software.NewPainter())
			c.SetContent(box)
			return func() { c.Capture() }
		},
	} {
		t.Run(name, func(t *testing.T) {
			var log []string
			h := newHearer(&log)
			h.Resize(geo.NewSize(120, 80))
			inner := container.NewWithoutLayout(h)
			box := container.NewStack(inner)
			show := frame(box)
			show()
			require.Equal(t, geo.NewSize(120, 80), h.rect.Size())
			was := h.rect

			box.Remove(inner)
			show()
			box.Add(inner)
			show()
			require.NotSame(t, was, h.rect, "precondition: a new renderer")
			assert.Equal(t, geo.NewSize(120, 80), h.rect.Size())
		})
	}
}

// Rows a collection keeps to use again stay attached to it: scrolling makes
// and destroys no renderer, and tells the rows nothing. They go with it.
func TestPooledRowsStayAttached(t *testing.T) {
	const n = 300
	var log []string
	newRow := func() core.CanvasObject { return container.NewVBox(newHearer(&log)) }
	all := make([]string, n)
	for i := range all {
		all[i] = fmt.Sprint(i)
	}
	ids := func(id string) []string {
		if id == "" {
			return all
		}
		return nil
	}
	for name, mk := range map[string]func() (core.CanvasObject, func(), func()){
		"List": func() (core.CanvasObject, func(), func()) {
			l := widget.NewList(func() int { return n }, newRow, func(int, core.CanvasObject) {})
			return l, l.ScrollToBottom, l.ScrollToTop
		},
		"GridWrap": func() (core.CanvasObject, func(), func()) {
			l := widget.NewGridWrap(func() int { return n }, newRow, func(int, core.CanvasObject) {})
			return l, l.ScrollToBottom, l.ScrollToTop
		},
		"Table": func() (core.CanvasObject, func(), func()) {
			l := widget.NewTableWithHeaders(func() (int, int) { return n, 3 }, newRow, func(widget.TableCellID, core.CanvasObject) {})
			l.SetCreateHeader(newRow)
			l.SetUpdateHeader(func(widget.TableCellID, core.CanvasObject) {})
			return l, l.ScrollToBottom, l.ScrollToTop
		},
		"Tree": func() (core.CanvasObject, func(), func()) {
			l := widget.NewTree(ids, func(id string) bool { return id == "" }, func(bool) core.CanvasObject { return newRow() }, func(string, bool, core.CanvasObject) {})
			return l, l.ScrollToBottom, l.ScrollToTop
		},
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			o, down, up := mk()
			box := container.NewStack(o)
			c := walkedCanvas(box)
			box.Resize(geo.NewSize(200, 200))
			treeFrame(c)
			for range 3 { // makes all the rows it needs
				down()
				treeFrame(c)
				up()
				treeFrame(c)
			}
			made := 0
			for _, s := range take(&log) {
				switch s {
				case "attached":
					made++
				case "detached": // dropped by a refresh of all the rows
					made--
				}
			}
			require.Positive(t, made, "no row was attached")
			for range 5 {
				down()
				treeFrame(c)
				runtime.GC() // a sync.Pool would drop its rows
				runtime.GC()
				up()
				treeFrame(c)
			}
			told := map[string]int{}
			for _, s := range take(&log) {
				told[s]++
			}
			assert.Zero(t, told["attached"]+told["detached"], "scrolling")
			if name != "Table" { // which measures a new template each time
				assert.Zero(t, told["renderer"], "scrolling")
			}
			assert.Equal(t, told["renderer"], told["destroyed"], "scrolling")

			box.RemoveAll()
			treeFrame(c)
			gone := map[string]int{}
			for _, s := range take(&log) {
				gone[s]++
			}
			assert.Equal(t, made, gone["detached"], "%v", gone)
			assert.Equal(t, gone["detached"], gone["destroyed"], "%v", gone)
			assert.Zero(t, gone["attached"]+gone["renderer"], "%v", gone)
		})
	}
}

// A widget and its parts keep the renderers they got for as long as they are on
// a canvas, and leave none behind.
func TestNoRendererIsMadeTwice(t *testing.T) {
	test.NewTempApp(t)
	selectable := widget.NewLabel("text to select")
	selectable.SetSelectable(true)
	for name, o := range map[string]core.CanvasObject{
		"Label":           widget.NewLabel("a label"),
		"SelectableLabel": selectable,
		"Entry":           widget.NewEntry(),
		"MultiLine":       widget.NewMultiLineEntry(),
		"RichEntry":       widget.NewRichEntry(),
		"RichText":        widget.NewRichTextFromMarkdown("# One\n\n* two\n* three\n\n|a|b|\n|-|-|\n|c|d|"),
		"TextGrid":        widget.NewTextGridFromString("one\ntwo\nthree"),
		"AppTabs":         container.NewAppTabs(container.NewTabItem("One", widget.NewLabel("1")), container.NewTabItem("Two", widget.NewLabel("2"))),
		"DocTabs":         container.NewDocTabs(container.NewTabItem("One", widget.NewLabel("1")), container.NewTabItem("Two", widget.NewLabel("2"))),
		"Select":          widget.NewSelect([]string{"a", "b"}, nil),
		"Slider":          widget.NewSlider(0, 1),
		"Accordion":       widget.NewAccordion(widget.NewAccordionItem("a", widget.NewLabel("b"))),
		"Form":            widget.NewForm(widget.NewFormItem("a", widget.NewEntry())),
		"Card":            widget.NewCard("a", "b", widget.NewLabel("c")),
		"Calendar":        widget.NewDatePicker(time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC), func(time.Time) {}),
	} {
		t.Run(name, func(t *testing.T) {
			before := cache.RenderedWidgets()
			box := container.NewStack(o)
			c := walkedCanvas(box)
			box.Resize(geo.NewSize(300, 300))
			treeFrame(c)
			treeFrame(c)
			first := map[core.Widget]core.WidgetRenderer{}
			for w := range cache.RenderedWidgets() {
				if _, was := before[w]; !was {
					first[w], _ = cache.CachedRenderer(w)
				}
			}
			for i := range 4 {
				o.Refresh()
				box.Resize(geo.NewSize(300-float32(i%2)*60, 300))
				for w := range cache.RenderedWidgets() { // what the frame lets go of counts too
					if _, was := before[w]; !was && first[w] == nil {
						first[w], _ = cache.CachedRenderer(w)
					}
				}
				treeFrame(c)
			}
			for w, r := range first {
				now, _ := cache.CachedRenderer(w)
				assert.Same(t, r, now, "%T lost its renderer", w)
			}
			box.RemoveAll()
			treeFrame(c)
			for w := range cache.RenderedWidgets() {
				if _, was := before[w]; !was {
					t.Errorf("%T kept its renderer after the page left", w)
				}
			}
		})
	}
}

// wrapped stands in the tree for the widget it embeds, which was extended by the
// widget itself: the shape of #1146.
type wrapped struct{ *hearer }

// A wrapper and its widget each have a renderer, and keep it while shown. In v1
// the widget's own went after a minute, with a video's playback (#1146).
func TestWrappedWidgetKeepsItsRenderer(t *testing.T) {
	test.NewTempApp(t)
	var log []string
	w := wrapped{newHearer(&log)}
	c := walkedCanvas(container.NewStack(w))
	w.hearer.Refresh() // makes the widget's own
	treeFrame(c)
	drawn, own := cache.Renderer(w), cache.Renderer(w.hearer)
	require.NotSame(t, drawn, own, "precondition: two renderers")
	take(&log)
	for range 3 {
		w.hearer.Refresh()
		treeFrame(c)
	}
	assert.Empty(t, take(&log))
	assert.Same(t, drawn, cache.Renderer(w))
	assert.Same(t, own, cache.Renderer(w.hearer))
}

// A widget put back goes on as the app left it, though its first renderer
// stopped its animation.
func TestAnimationGoesOnWhenPutBack(t *testing.T) {
	test.NewTempApp(t)
	box := container.NewVBox()
	c := walkedCanvas(box)
	swap := func(o core.CanvasObject) {
		box.Remove(o)
		treeFrame(c)
		box.Add(o)
		treeFrame(c)
	}

	bar := widget.NewProgressBarInfinite()
	swap(bar)
	assert.True(t, bar.Running())
	swap(bar)
	assert.True(t, bar.Running(), "running before")
	bar.Stop()
	swap(bar)
	assert.False(t, bar.Running(), "stopped before")
	bar.Start()
	swap(bar)
	assert.True(t, bar.Running(), "started again")
}

// told calls does when it is told it left.
type told struct {
	hearer
	does func()
}

func (o *told) Detached() { o.does(); o.say("detached") }

// What a widget does when it is told it left counts for its renderer, which
// goes after the call.
func TestDetachedDecidesForTheRenderer(t *testing.T) {
	for name, tt := range map[string]struct {
		does func(o *told, box *bellui.Container)
		want []string
	}{
		"nothing":        {func(*told, *bellui.Container) {}, []string{"detached", "destroyed"}},
		"starts a frame": {func(*told, *bellui.Container) { tree.Settle() }, []string{"detached", "destroyed"}},
		"goes back":      {func(o *told, box *bellui.Container) { box.Add(o) }, []string{"detached", "attached"}},
		"is kept":        {func(o *told, box *bellui.Container) { tree.Keep(o, box) }, []string{"detached"}},
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			var log []string
			box := container.NewVBox()
			o := &told{}
			o.log, o.does = &log, func() { tt.does(o, box) }
			o.ExtendBaseWidget(o)
			c := walkedCanvas(box)
			box.Add(o)
			treeFrame(c)
			take(&log)
			box.Remove(o)
			treeFrame(c)
			assert.Equal(t, tt.want, take(&log))
		})
	}
}

// bareWidget is a widget with no BaseWidget, so the tree has no place in it for
// a node and keeps one in a map.
type bareWidget struct{ canvas.Rectangle }

func (b *bareWidget) CreateRenderer() core.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Black))
}

func TestForeignWidgetIsForgotten(t *testing.T) {
	test.NewTempApp(t)
	for name, use := range map[string]func(*bellui.Container, *bareWidget){
		"shown":    func(box *bellui.Container, b *bareWidget) { box.Add(b); cache.Renderer(b) },
		"measured": func(_ *bellui.Container, b *bareWidget) { cache.Renderer(b).MinSize() },
	} {
		t.Run(name, func(t *testing.T) {
			box := container.NewVBox()
			c := walkedCanvas(box)
			gone := func() weak.Pointer[bareWidget] {
				b := &bareWidget{}
				use(box, b)
				require.True(t, cache.IsRendered(b))
				treeFrame(c)
				box.RemoveAll()
				treeFrame(c)
				treeFrame(c)
				return weak.Make(b)
			}()
			runtime.GC()
			runtime.GC()
			assert.Nil(t, gone.Value())
			runtime.KeepAlive(c)
		})
	}
}
