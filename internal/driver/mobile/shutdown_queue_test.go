//go:build !wasm

package mobile

import (
	"sync"
	"testing"
	"time"

	"github.com/belluikit/bellui/v2/internal/async"
)

// TestCloseQueue_WhilePosting pins #1814, the mobile half of glfw's #1021:
// work posted from other goroutines while shutdown closes the queue. A post
// that had seen the queue open sent on it after the close and panicked ("send
// on closed channel").
//
// Each round closes a driver queue of its own: TestMain's loop reads d's.
func TestCloseQueue_WhilePosting(t *testing.T) {
	for range 200 {
		dr := &driver{queuedFuncs: async.NewUnboundedChan[func()]()}
		dr.loopStarted.Store(true)
		loopDone := make(chan struct{})
		go func() { // the run loop's drain, as Run's deferred shutdown does it
			for fn := range dr.queuedFuncs.Out() {
				fn()
			}
			close(loopDone)
		}()

		// Each poster stops once it sees the queue drained, so only the posts
		// before that race the close.
		var wg sync.WaitGroup
		for i := range 8 {
			wg.Go(func() {
				for !dr.drained.Load() {
					dr.DoFromGoroutine(func() {}, i%2 == 0)
				}
			})
		}
		time.Sleep(200 * time.Microsecond)
		dr.closeQueue()

		returned := make(chan struct{})
		go func() {
			wg.Wait()
			<-loopDone
			close(returned)
		}()
		select {
		case <-returned:
		case <-time.After(5 * time.Second):
			t.Fatal("a post made while the queue closed never returned")
		}
	}
}
