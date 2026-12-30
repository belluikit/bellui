package common

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	var log []string
	box.Add(newSeer(&log)) // one that is told when it appears
	c := walkedCanvas(box)
	defer func() { // or the tree goes on telling it
		showInTree(c, nil)
		treeFrame(c)
		assert.Zero(t, tree.Watching())
	}()
	frame := func() {
		tree.Settle()
		c.EnsureMinSize()
	}
	frame()
	frame()
	require.NotZero(t, tree.Watching())
	assert.Zero(t, testing.AllocsPerRun(100, tree.Settle))
	// The walk may push the canvas's direction once any was set in the process,
	// as another test may have. The push stores by the goroutine's number, which
	// takes one more from 256 up.
	want := 0.0
	if dirhook.InUse() {
		want = 4
	}
	assert.LessOrEqual(t, testing.AllocsPerRun(100, frame), want)
}
