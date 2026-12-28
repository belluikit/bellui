//go:build !no_glfw && !ci && !mobile && !wasm

package glfw

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/internal/own"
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
