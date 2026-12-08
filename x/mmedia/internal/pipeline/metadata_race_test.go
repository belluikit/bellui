package pipeline

import (
	"image"
	"sync"
	"sync/atomic"
	"testing"
)

// The getters may be called from any goroutine while SwapSource replaces
// the source's geometry and timing (#1827). The race detector is the check;
// the reader also sees one source's geometry, never a mix of two.
func TestMetadataGettersDuringSwap(t *testing.T) {
	p := newTestPipeline(t, newShapedSource(16, 16))
	defer p.Close()
	p.SetOnFrame(func(*image.RGBA) {})

	var done atomic.Bool
	var reads atomic.Int64
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for !done.Load() {
			_ = p.Duration()
			_ = p.Framerate()
			if w, h := p.VideoSize(); w != h {
				t.Errorf("VideoSize = %dx%d, a mix of two sources", w, h)
				return
			}
			reads.Add(1)
		}
	}()
	for i := range 50 {
		size := 16 + 16*(i%2)
		if err := p.SwapSource(newShapedSource(size, size)); err != nil {
			t.Fatal(err)
		}
	}
	done.Store(true)
	wg.Wait()
	if reads.Load() == 0 {
		t.Error("the reader never ran: the test measured nothing")
	}
}
