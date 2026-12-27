package common

import (
	"image/color"
	"runtime"
	"testing"
	"time"
	"weak"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/canvas"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/internal/cache"
	"github.com/belluikit/bellui/internal/tree"
	"github.com/belluikit/bellui/internal/v2mode"
	"github.com/belluikit/bellui/test"
	"github.com/belluikit/bellui/widget"
	"github.com/stretchr/testify/require"
)

type hearer struct {
	widget.BaseWidget
	log *[]string
}

func newHearer(log *[]string) *hearer {
	h := &hearer{log: log}
	h.ExtendBaseWidget(h)
	return h
}

func (h *hearer) CreateRenderer() core.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Black))
}
func (h *hearer) Attached(core.Canvas) { *h.log = append(*h.log, "attached") }
func (h *hearer) Detached()            { *h.log = append(*h.log, "detached") }

// The questions a widget asks right after a change, before any frame. The
// same lines run in v1 and with the tree; they print what each answers.
func TestV2AskAfterChange(t *testing.T) {
	test.NewTempApp(t)
	c := walkedCanvas(container.NewVBox())
	show := func(o core.CanvasObject) {
		c.impl.(*markingCanvas).SetContent(o)
		c.SetContentTreeAndFocusMgr(o)
	}
	// The test driver reports its own canvas, so changes do not reach c: a full measure stands in.
	frame := func() { c.minSizeFull.Store(true); c.EnsureMinSize(); c.MarkFullRepaint() }
	say := func(what string, right bool) { t.Logf("V2ASK\t%v\t%s", right, what) }
	th := test.NewTheme()
	base := func(x bellui.Theme) bool { return x == nil }

	var log []string
	h := newHearer(&log)
	inner := container.NewVBox(widget.NewLabel("old"))
	over := container.NewThemeOverride(inner, th)
	outside := container.NewVBox()
	rtl := container.NewVBox()
	show(container.NewVBox(over, outside, container.NewDirectionScope(rtl, bellui.DirectionRTL)))
	say("canvas of content set this turn", cache.GetCanvasForObject(outside) != nil)
	frame()

	inner.Add(h)
	say("canvas of an added widget", cache.GetCanvasForObject(h) == c.impl)
	say("theme of a widget added under an override", !base(cache.WidgetTheme(h)))
	frame()
	say("its canvas after a frame", cache.GetCanvasForObject(h) == c.impl)
	say("the same after a frame", !base(cache.WidgetTheme(h)))
	inner.Remove(h)
	say("canvas of a removed widget is none", cache.GetCanvasForObject(h) == nil)
	outside.Add(h)
	say("theme of a widget moved out of the override", base(cache.WidgetTheme(h)))
	frame()
	say("the same after a frame", base(cache.WidgetTheme(h)))
	outside.Remove(h)
	rtl.Add(h)
	say("direction of a widget moved into a scope", container.DirectionOf(h) == bellui.DirectionRTL)
	frame()
	rtl.Remove(h)
	say("direction of a widget moved out of it", container.DirectionOf(h) == bellui.DirectionLTR)
	frame()
	say("canvas of a removed widget after a frame is none", cache.GetCanvasForObject(h) == nil)
	t.Logf("V2ASK\theard %v", log)

	// One object the app keeps from a dropped screen.
	kept := widget.NewLabel("kept")
	big := &canvas.Rectangle{}
	gone := weak.Make(big)
	show(container.NewVBox(kept, big))
	frame()
	big = nil
	show(widget.NewLabel("next"))
	frame()
	frame()
	runtime.GC()
	runtime.GC()
	say("a kept label does not keep its old screen", gone.Value() == nil)
	runtime.KeepAlive(kept)

	// Add rows and ask about each at once: the cost of a question after a change.
	for _, by := range []string{"assigned", "added"} {
		for _, n := range []int{500, 2000} {
			box := container.NewVBox()
			show(container.NewDirectionScope(container.NewThemeOverride(box, th), bellui.DirectionRTL))
			frame()
			_ = cache.WidgetTheme(box) // settles what the frame marked
			tree.Syncs, tree.Links = 0, 0
			at := time.Now()
			for range n {
				l := widget.NewLabel("row")
				box.Objects = append(box.Objects, l) // without Add's layout
				if v2mode.Tree && by == "added" {
					tree.Added(box, l)
				} else if v2mode.Tree {
					tree.Mark(box)
				}
				_ = cache.WidgetTheme(l)
				_ = cache.GetCanvasForObject(l)
			}
			t.Logf("V2ASK\t%d rows %s, asked about each: %.2f us a row, %d syncs, %d links", n, by, float64(time.Since(at).Microseconds())/float64(n), tree.Syncs, tree.Links)
			_ = cache.GetCanvasForObject(box)
		}
	}
	require.NotNil(t, c)
}
