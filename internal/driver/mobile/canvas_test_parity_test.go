//go:build !wasm

package mobile

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	intdriver "github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/memcanvas"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// places are the size and position of each object that is shown, from the root on.
func places(root core.CanvasObject) (all [][2]any) {
	intdriver.WalkVisibleObjectTree(root, func(o core.CanvasObject, pos, _ geo.Position, _ geo.Size) bool {
		if o == root {
			pos = geo.Position{} // the status bar is above it on one of the two
		}
		all = append(all, [2]any{o.Size(), o.Position()})
		return false
	}, nil)
	all[0][1] = geo.Position{}
	return all
}

// A test canvas gives each object the size and place that this canvas does after
// the same changes and the same number of frames (#2260).
func TestTestCanvasLaysOutAsThisOne(t *testing.T) {
	const lines = "a\nb\nc\nd\ne\nf\ng\nh\ni\nj\nk"
	size := geo.NewSize(200, 100)
	for name, build := range map[string]func() (core.CanvasObject, []func()){
		"scroll": func() (core.CanvasObject, []func()) {
			l := widget.NewLabel("a")
			return container.NewVScroll(l), []func(){func() { l.SetText(lines) }, func() { l.SetText("b") }}
		},
		"added and removed": func() (core.CanvasObject, []func()) {
			box := container.NewVBox(widget.NewLabel("a"))
			more := widget.NewButton("more", nil)
			return container.NewVScroll(box), []func(){
				func() { box.Add(more) },
				func() { box.Add(widget.NewLabel(lines)) }, func() { box.Remove(more) },
			}
		},
		"hidden and shown": func() (core.CanvasObject, []func()) {
			l := widget.NewLabel("a wider label")
			return container.NewHBox(l, widget.NewLabel("b")), []func(){l.Hide, l.Show}
		},
		"a sibling makes room": func() (core.CanvasObject, []func()) {
			top, side := widget.NewLabel("a"), widget.NewLabel("b")
			return container.NewBorder(top, nil, side, nil, widget.NewLabel("c")), []func(){
				func() { top.SetText("a\nb") }, func() { side.SetText("much wider") },
			}
		},
		"wrapped text": func() (core.CanvasObject, []func()) {
			l := widget.NewLabel("some words that need more than one line here")
			return container.NewScroll(container.NewVBox(l, widget.NewLabel("b"))), []func(){
				func() { l.SetWrapping(bellui.TextWrapWord) }, func() { l.SetText("short") },
			}
		},
		"theme override": func() (core.CanvasObject, []func()) {
			l := widget.NewLabel("a")
			over := container.NewThemeOverride(container.NewVBox(l, widget.NewLabel("b")), theme.DefaultTheme())
			return container.NewVScroll(over), []func(){
				func() { l.SetText("a\nb") }, // the box keeps its size
				func() { l.SetText(lines) }, func() { over.SetContentTheme(test.NewTheme()) },
				func() { l.SetText("b\nc") },
			}
		},
		"right to left": func() (core.CanvasObject, []func()) {
			l := widget.NewLabel("a")
			row := container.NewHBox(l, widget.NewLabel("b"))
			return container.NewVScroll(container.NewDirectionScope(row, bellui.DirectionRTL)), []func(){func() { l.SetText("wider") }}
		},
		"larger than the window": func() (core.CanvasObject, []func()) {
			l := widget.NewLabel("a")
			return container.NewVBox(l, widget.NewLabel("b")), []func(){func() { l.SetText(lines) }, func() { l.SetText("c") }}
		},
	} {
		t.Run(name, func(t *testing.T) {
			was := bellui.CurrentApp()
			t.Cleanup(func() { bellui.SetCurrentApp(was) })
			// run shows what build makes, makes its changes, each followed by a frame,
			// and returns the places after each.
			run := func(c core.Canvas, show func(core.CanvasObject), frame func()) (all [][][2]any) {
				bellui.SetCurrentApp(&oneCanvasApp{was, c}) // what changes reaches c
				content, changes := build()
				show(content)
				frame()
				all = append(all, places(content))
				for _, change := range changes {
					change()
					frame()
					all = append(all, places(content))
				}
				return all
			}
			bellui.DoAndWait(func() {
				c := newCanvas(bellui.CurrentDevice()).(*canvas)
				want := run(c, func(content core.CanvasObject) {
					c.SetContent(content)
					_, area := c.InteractiveArea()
					c.Resize(size.Add(c.Size().Subtract(area)))
				}, func() { c.EnsureMinSize() })

				tested := memcanvas.New()
				tested.FixedSize = true // as a phone's screen
				got := run(tested, func(content core.CanvasObject) {
					tested.SetContent(content)
					tested.Resize(size)
				}, func() { test.Frame(tested) })

				for i := range want {
					assert.Equal(t, want[i], got[i], "after %d changes", i)
					if i > 0 {
						assert.NotEqual(t, want[i-1], want[i], "change %d moved nothing", i)
					}
				}
			})
		})
	}
}
