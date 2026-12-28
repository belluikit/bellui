package embedded_test

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/driver/embedded"
	"github.com/belluikit/bellui/v2/geo"
	intNoos "github.com/belluikit/bellui/v2/internal/driver/embedded"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/widget"
)

// A widget method called from outside the loop is reported, and one inside Do
// is not (#2163).
func TestNoOSDriver_ReportsTheWrongGoroutine(t *testing.T) {
	if !own.Enabled {
		t.Skip("this build does not check")
	}
	was := own.SetRule(nil) // as with a real app: TestMain installs a test one
	t.Cleanup(func() { own.SetRule(was) })
	events := make(chan embedded.Event)
	size := func() geo.Size { return geo.NewSquareSize(100) }
	d := intNoos.NewNoOSDriver(func(image.Image) {}, func(f func()) { f() }, events, size)
	label := widget.NewLabel("before") // the goroutine that builds the UI owns it until the loop runs
	d.CreateWindow("main").SetContent(label)
	stopped := make(chan struct{})
	go func() {
		d.Run()
		close(stopped)
	}()
	t.Cleanup(func() {
		close(events)
		<-stopped
	})
	waitForLoop(d)

	func() {
		defer func() { assert.Contains(t, recover(), "widget.(*BaseWidget).Hide was called from the wrong goroutine") }()
		label.Hide()
	}()
	d.DoFromGoroutine(func() { assert.NotPanics(t, label.Hide) }, true)
}
