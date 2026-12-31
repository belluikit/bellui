package embedded_test

import (
	"image"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/belluikit/bellui/v2/driver/embedded"
	"github.com/belluikit/bellui/v2/geo"
	intNoos "github.com/belluikit/bellui/v2/internal/driver/embedded"
)

// Work posted while the app quits, and after, runs, one function at a time: ran
// is not guarded, so -race reports it if two overlap. Work left in the queue
// never ran, and a wait for it never returned (#2265).
func TestNoOSDriver_QuitWhilePosting(t *testing.T) {
	for range 50 {
		d := intNoos.NewNoOSDriver(func(image.Image) {}, func(f func()) { f() }, make(chan embedded.Event),
			func() geo.Size { return geo.NewSquareSize(100) })
		runOn(t, d)
		stopped := make(chan struct{})
		go func() {
			d.Run()
			close(stopped)
		}()
		waitForLoop(d)

		var wg sync.WaitGroup
		var posted atomic.Int64
		ran := 0
		for i := range 8 {
			wg.Go(func() {
				for ended := false; !ended; {
					select {
					case <-stopped:
						ended = true // and one more, after the end
					default:
					}
					posted.Add(1)
					d.DoFromGoroutine(func() { ran++ }, i%2 == 0)
					runtime.Gosched() // on wasm nothing else lets the loop go on
				}
			})
		}
		time.Sleep(200 * time.Microsecond)
		d.DoFromGoroutine(d.Quit, false)

		returned := make(chan struct{})
		go func() {
			wg.Wait()
			close(returned)
		}()
		select {
		case <-returned:
		case <-time.After(5 * time.Second):
			t.Fatal("a post made while the app quit never returned")
		}
		d.DoFromGoroutine(func() { // after all the others
			if int64(ran) != posted.Load() {
				t.Errorf("%d of %d posts ran", ran, posted.Load())
			}
		}, true)
	}
}
