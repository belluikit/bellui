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
	box *bellui.Container
}

func (r *restless) Attached(core.Canvas) { r.say("attached"); r.box.Remove(r) }
func (r *restless) Detached()            { r.say("detached"); r.box.Add(r) }

func TestAttachedChangesTheTree(t *testing.T) {
	test.NewTempApp(t)
	var log []string
	box := container.NewVBox()
	r := &restless{box: box}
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
// renderer knows no size, and a Resize to the same one does nothing.
func TestWidgetBackIsLaidOut(t *testing.T) {
	test.NewTempApp(t)
	var log []string
	h := newHearer(&log)
	box := container.NewStack(h)
	c := walkedCanvas(box)
	box.Resize(geo.NewSize(120, 80))
	treeFrame(c)
	require.Equal(t, geo.NewSize(120, 80), h.rect.Size())
	was := h.rect

	box.Remove(h)
	treeFrame(c)
	box.Add(h)
	treeFrame(c)
	require.NotSame(t, was, h.rect, "precondition: a new renderer")
	assert.Equal(t, geo.NewSize(120, 80), h.rect.Size())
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
			l.CreateHeader = newRow
			l.UpdateHeader = func(widget.TableCellID, core.CanvasObject) {}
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
	for name, o := range map[string]core.CanvasObject{
		"Label":     widget.NewLabel("a label"),
		"Entry":     widget.NewEntry(),
		"MultiLine": widget.NewMultiLineEntry(),
		"RichEntry": widget.NewRichEntry(),
		"RichText":  widget.NewRichTextFromMarkdown("# One\n\n* two\n* three\n\n|a|b|\n|-|-|\n|c|d|"),
		"TextGrid":  widget.NewTextGridFromString("one\ntwo\nthree"),
		"AppTabs":   container.NewAppTabs(container.NewTabItem("One", widget.NewLabel("1")), container.NewTabItem("Two", widget.NewLabel("2"))),
		"DocTabs":   container.NewDocTabs(container.NewTabItem("One", widget.NewLabel("1")), container.NewTabItem("Two", widget.NewLabel("2"))),
		"Select":    widget.NewSelect([]string{"a", "b"}, nil),
		"Slider":    widget.NewSlider(0, 1),
		"Accordion": widget.NewAccordion(widget.NewAccordionItem("a", widget.NewLabel("b"))),
		"Form":      widget.NewForm(widget.NewFormItem("a", widget.NewEntry())),
		"Card":      widget.NewCard("a", "b", widget.NewLabel("c")),
		"Calendar":  widget.NewDatePicker(time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC), func(time.Time) {}),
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
				treeFrame(c)
				box.Resize(geo.NewSize(300-float32(i%2)*60, 300))
				treeFrame(c)
			}
			for w, r := range first {
				if now, ok := cache.CachedRenderer(w); ok {
					assert.Same(t, r, now, "%T got a second renderer", w)
				} else if tree.Canvas(w) != nil {
					t.Errorf("%T is on the canvas with no renderer", w)
				}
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
