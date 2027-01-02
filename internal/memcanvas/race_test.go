package memcanvas_test

import (
	"testing"

	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/memcanvas"
)

// still is content with no state of its own, so that only the canvas can race.
type still struct{}

func (*still) MinSize() geo.Size              { return geo.NewSquareSize(10) }
func (*still) HeightForWidth(float32) float32 { return 10 }
func (*still) Move(geo.Position)              {}
func (*still) Position() geo.Position         { return geo.Position{} }
func (*still) Resize(geo.Size)                {}
func (*still) Size() geo.Size                 { return geo.NewSquareSize(10) }
func (*still) Hide()                          {}
func (*still) Visible() bool                  { return true }
func (*still) Show()                          {}
func (*still) Refresh()                       {}

// Test_canvas_readsUnderItsLock calls each pair from two goroutines. It can only
// fail under -race, as CI runs it: what it looks for is a read of a field that
// another method writes under the canvas's lock.
func Test_canvas_readsUnderItsLock(t *testing.T) {
	for name, pair := range map[string]struct{ write, read func(*memcanvas.Canvas) }{
		"ObjectTrees reads the content": {
			write: func(c *memcanvas.Canvas) { c.SetContent(&still{}) },
			read:  func(c *memcanvas.Canvas) { c.ObjectTrees() },
		},
		"PixelCoordinateForPosition reads the scale": {
			write: func(c *memcanvas.Canvas) { c.SetScale(2) },
			read:  func(c *memcanvas.Canvas) { c.PixelCoordinateForPosition(geo.NewPos(4, 4)) },
		},
		"SetContent reads the padding": {
			write: func(c *memcanvas.Canvas) { c.SetPadded(true) },
			read:  func(c *memcanvas.Canvas) { c.SetContent(&still{}) },
		},
	} {
		t.Run(name, func(t *testing.T) {
			c := memcanvas.New()
			done := make(chan struct{})
			go func() {
				defer close(done)
				for range 200 {
					pair.write(c)
				}
			}()
			for range 200 {
				pair.read(c)
			}
			<-done
		})
	}
}
