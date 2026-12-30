//go:build !wasm

package mobile

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Windows opened and closed on the main goroutine while another reads the
// window list race on nothing. Under -race this failed when the list had no
// lock. The windows are the main goroutine's to open and close, as every
// widget is: only the list may be read from elsewhere (#2125).
// CanvasForObject is not such a read: it asks the object tree, which is the main
// goroutine's too (#2154).
func TestDriver_WindowListIsSafeAcrossGoroutines(t *testing.T) {
	drv := &driver{}
	var keep *window
	d.DoFromGoroutine(func() { keep = drv.CreateWindow("kept").(*window) }, true)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for range 50 {
			d.DoFromGoroutine(func() { drv.CreateWindow("transient").Close() }, true)
		}
	}()
	for range 200 {
		for _, w := range drv.AllWindows() {
			assert.NotNil(t, w)
		}
		_ = drv.currentWindow()
	}
	wg.Wait()
	assert.Equal(t, keep, drv.AllWindows()[0])
	assert.Len(t, drv.AllWindows(), 1)
}
