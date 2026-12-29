package embedded_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/embedded"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/widget"
)

// tapOn taps the middle of obj, where the driver says it is.
func (r *closeRig) tapOn(obj core.CanvasObject) {
	var at geo.Position
	r.on(func() {
		at = r.AbsolutePositionForObject(obj).AddXY(obj.Size().Width/2, obj.Size().Height/2)
	})
	r.events <- &embedded.TouchDownEvent{Position: at}
	r.events <- &embedded.TouchUpEvent{Position: at}
}

// The driver knows the canvas of an object in a window's content or in an
// overlay, until its window closes (#2063).
func TestNoOSDriver_CanvasForObject(t *testing.T) {
	r := newCloseRig(t)
	front := r.wins[2]
	over := widget.NewLabel("over")
	r.on(func() {
		front.Canvas().Overlays().Add(container.NewStack(over))
		assert.Same(t, front.Canvas(), r.CanvasForObject(over), "before a frame has drawn it")
		front.Show()

		assert.Same(t, front.Canvas(), r.CanvasForObject(over), "in an overlay")
		for i, p := range r.pads {
			assert.Same(t, r.wins[i].Canvas(), r.CanvasForObject(p), "in the content of window %d", i)
		}

		front.Close()
		assert.Nil(t, r.CanvasForObject(over), "in an overlay of a closed window")
		assert.Nil(t, r.CanvasForObject(r.pads[2]), "in the content of a closed window")
		assert.Same(t, r.wins[1].Canvas(), r.CanvasForObject(r.pads[1]), "the other windows are open")

		front.Show()
		assert.Nil(t, r.CanvasForObject(r.pads[2]), "a closed window that is drawn stays closed")
	})
}

// The map forgets what no frame reports for a minute. The windows behind the
// current one are not drawn, and keep their objects' canvas all the same.
func TestNoOSDriver_CanvasForObjectOutlivesTheCache(t *testing.T) {
	r := newCloseRig(t)
	r.on(func() {
		now := time.Now()
		cache.SetClockForTests(t, func() time.Time { return now })
		for range 5 {
			now = now.Add(cache.ValidDuration * 2 / 3)
			r.wins[2].Show()
		}
		for i, p := range r.pads {
			assert.Same(t, r.wins[i].Canvas(), r.CanvasForObject(p), "window %d", i)
		}
	})
}

// Tapping a Select opens its list below it, a tap on an option picks it, and
// a tap beside the list closes it and presses nothing beneath (#2063).
func TestNoOSDriver_SelectOpensItsList(t *testing.T) {
	for _, in := range []string{"content", "overlay"} {
		t.Run(in, func(t *testing.T) {
			r := newCloseRig(t)
			front := r.wins[2]
			sel := widget.NewSelect([]string{"one", "two"}, nil)
			beneath := newPad(color.NRGBA{B: 0xff, A: 0xff})
			page := container.NewBorder(sel, nil, nil, nil, beneath)
			r.on(func() {
				front.Resize(geo.NewSize(200, 300))
				if in == "content" {
					front.SetContent(page)
				} else {
					page.Resize(geo.NewSize(200, 300))
					front.Canvas().Overlays().Add(page)
				}
				front.Show()
			})
			under := len(front.Canvas().Overlays().List())
			overlays := func() int { return len(front.Canvas().Overlays().List()) - under }

			var list *widget.PopUpMenu
			open := func() {
				r.tapOn(sel)
				r.on(func() {
					list = nil
					if assert.Equal(t, 1, overlays(), "the list is open") {
						list, _ = front.Canvas().Focused().(*widget.PopUpMenu)
						if assert.NotNil(t, list) {
							below := r.AbsolutePositionForObject(sel).Y + sel.Size().Height
							assert.InDelta(t, below, r.AbsolutePositionForObject(list).Y, 2)
						}
					}
				})
			}

			open()
			if list == nil {
				return
			}
			r.tapOn(list.Items()[1])
			r.on(func() {
				assert.Equal(t, "two", sel.Selected())
				assert.Zero(t, overlays(), "the list closed")
			})

			open()
			r.events <- &embedded.TouchDownEvent{Position: geo.NewPos(100, 290)}
			r.events <- &embedded.TouchUpEvent{Position: geo.NewPos(100, 290)}
			r.on(func() {
				assert.Zero(t, overlays(), "a tap beside the list closed it")
				assert.Empty(t, beneath.log)
			})

			r.on(func() { sel.Tapped(&event.PointEvent{}) })
			r.events <- &embedded.KeyEvent{Name: event.KeyEscape}
			r.on(func() { assert.Zero(t, overlays(), "Escape closed the list") })
		})
	}
}

// A pop-up is drawn at once, takes the touches while it is open, and leaves
// the content to them when it closes.
func TestNoOSDriver_PopUpTakesTouches(t *testing.T) {
	r := newCloseRig(t)
	front, beneath := r.wins[2], r.pads[2]
	inside := newPad(color.NRGBA{R: 0xff, A: 0xff}) // drawn as window A is
	var pop *widget.PopUp
	r.on(func() {
		pop = widget.NewModalPopUp(inside, front.Canvas())
		pop.Resize(geo.NewSquareSize(60))
		inside.onTap = pop.Hide
		pop.Show()
		r.shown = nil
		front.Show()
		assert.Equal(t, []string{"A"}, r.shown, "the pop-up shows")
	})

	r.tap()
	r.on(func() {
		assert.Equal(t, []string{"tap"}, inside.log)
		assert.Empty(t, beneath.log)
		assert.Empty(t, front.Canvas().Overlays().List(), "the pop-up closed")
		assert.Equal(t, "C", r.shown[len(r.shown)-1])
	})

	r.tap()
	r.on(func() { assert.Equal(t, []string{"tap"}, beneath.log) })
}
