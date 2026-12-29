//go:build !wasm

package mobile

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/internal/driver/mobile/app"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/thread"
	"github.com/belluikit/bellui/v2/widget"
)

// A widget method called from outside the loop is reported, and one inside Do
// is not (#2163).
func TestDriver_ReportsTheWrongGoroutine(t *testing.T) {
	if !own.Enabled {
		t.Skip("this build does not check")
	}
	was := own.SetRule(nil) // as with a real app, whatever a test app set before
	defer func() { own.SetRule(was) }()
	var label *widget.Label
	d.DoFromGoroutine(func() { label = widget.NewLabel("text") }, true)

	func() {
		defer func() { assert.Contains(t, recover(), "widget.(*BaseWidget).Hide was called from the wrong goroutine") }()
		label.Hide()
	}()
	d.DoFromGoroutine(func() { assert.NotPanics(t, label.Hide) }, true)
}

// runTestLoop runs d's loop on a goroutine that owns the widgets, beside the
// one of TestMain's loop. before runs there first. ended waits for the loop, once
// a closed its events.
func runTestLoop(d *driver, a app.App, before ...func()) (ended func()) {
	done, loop, owns := make(chan struct{}), make(chan uint64), make(chan struct{})
	go func() {
		defer close(done)
		for _, f := range before {
			f()
		}
		loop <- thread.GoroutineID()
		<-owns // before it handles anything
		d.runLoop(a)
	}()
	id := <-loop
	was := own.SetRule(nil) // known before the new rule, which asks it, is in use
	own.SetRule(func() bool { return thread.GoroutineID() == id || was != nil && was() })
	close(owns)
	return func() {
		<-done
		own.SetRule(was)
	}
}
