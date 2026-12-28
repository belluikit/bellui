package common

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/internal/dirhook"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// TestStaticScreenAllocatesNothing pins that bringing everything up to date,
// which each frame does first, costs a screen where nothing changed nothing.
func TestStaticScreenAllocatesNothing(t *testing.T) {
	if raceEnabled {
		t.Skip("the race detector allocates")
	}
	test.NewTempApp(t)
	box := container.NewVBox()
	for range 50 {
		box.Add(container.NewHBox(widget.NewLabel("a"), widget.NewButton("b", nil)))
	}
	c := walkedCanvas(box)
	frame := func() {
		tree.Settle()
		c.EnsureMinSize()
	}
	frame()
	frame()
	assert.Zero(t, testing.AllocsPerRun(100, tree.Settle))
	// The walk pushes the canvas's direction once any was set in the process,
	// as another test may have.
	want := 0.0
	if dirhook.InUse() {
		want = 3
	}
	assert.Equal(t, want, testing.AllocsPerRun(100, frame))
}
