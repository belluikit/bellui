package glfw

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/widget"
)

// The driver says which goroutine owns the widgets before its loop runs, so a
// call from another one is reported in the browser too, and in the builds of CI,
// which open no window (#2163). A right call needs the loop: see
// TestDriver_ReportsTheWrongGoroutine.
func TestDriver_KnowsTheOwnerBeforeItsLoop(t *testing.T) {
	if !own.Enabled {
		t.Skip("this build does not check")
	}
	var label *widget.Label
	inLoop(func() { label = widget.NewLabel("text") })
	was := own.SetRule(nil) // as with a real app, whatever a test app set before
	defer func() { own.SetRule(was) }()

	reported := make(chan any, 1)
	go func() {
		defer func() { reported <- recover() }()
		label.Hide()
	}()
	select {
	case got := <-reported:
		assert.Contains(t, got, "widget.(*BaseWidget).Hide was called from the wrong goroutine")
	case <-time.After(5 * time.Second): // a call let through waits for the loop
		t.Fatal("the call was not reported")
	}
}
