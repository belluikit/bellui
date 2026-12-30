package uidir

import (
	"runtime"
	"sync"
	"testing"
	"weak"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/thread"
	"github.com/belluikit/bellui/v2/internal/tree"
)

func TestCurrent_Empty(t *testing.T) {
	d, ok := Current()
	assert.False(t, ok)
	assert.Equal(t, bellui.DirectionAuto, d)
}

func TestPushPop(t *testing.T) {
	Push(bellui.DirectionRTL)
	d, ok := Current()
	assert.True(t, ok)
	assert.Equal(t, bellui.DirectionRTL, d)

	Pop(bellui.DirectionRTL)
	_, ok = Current()
	assert.False(t, ok)
}

func TestPushPop_Nested(t *testing.T) {
	Push(bellui.DirectionRTL)
	defer Pop(bellui.DirectionRTL)

	Push(bellui.DirectionLTR)
	d, ok := Current()
	assert.True(t, ok)
	assert.Equal(t, bellui.DirectionLTR, d, "innermost scope wins")
	Pop(bellui.DirectionLTR)

	d, ok = Current()
	assert.True(t, ok)
	assert.Equal(t, bellui.DirectionRTL, d, "outer scope restored")
}

func TestPushPop_AutoIsNoop(t *testing.T) {
	Push(bellui.DirectionRTL)
	defer Pop(bellui.DirectionRTL)

	Push(bellui.DirectionAuto) // must not shadow the enclosing RTL scope
	d, ok := Current()
	assert.True(t, ok)
	assert.Equal(t, bellui.DirectionRTL, d)
	Pop(bellui.DirectionAuto)

	d, ok = Current()
	assert.True(t, ok)
	assert.Equal(t, bellui.DirectionRTL, d)
}

func TestMarkRestore_DiscardsLeakedEntries(t *testing.T) {
	mark := Mark()
	assert.Equal(t, 0, mark)

	// Simulate a walk that pushed per-node scopes but panicked before the
	// matching Pops ran, leaving entries on the stack.
	Push(bellui.DirectionRTL)
	Push(bellui.DirectionLTR)
	d, ok := Current()
	assert.True(t, ok)
	assert.Equal(t, bellui.DirectionLTR, d)

	Restore(mark)
	_, ok = Current()
	assert.False(t, ok, "Restore truncates the stack back to the mark")
}

func TestMarkRestore_NestedKeepsOuter(t *testing.T) {
	Push(bellui.DirectionRTL)
	defer Pop(bellui.DirectionRTL)

	mark := Mark()
	assert.Equal(t, 1, mark)

	Push(bellui.DirectionLTR) // leaked inner scope
	Restore(mark)

	d, ok := Current()
	assert.True(t, ok)
	assert.Equal(t, bellui.DirectionRTL, d, "outer scope below the mark survives")
}

func TestRestore_BalancedIsNoop(t *testing.T) {
	mark := Mark()
	Push(bellui.DirectionRTL)
	Pop(bellui.DirectionRTL) // already balanced

	Restore(mark) // must not panic or corrupt state
	_, ok := Current()
	assert.False(t, ok)
}

func TestPerGoroutineIsolation(t *testing.T) {
	Push(bellui.DirectionRTL)
	defer Pop(bellui.DirectionRTL)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, ok := Current()
		assert.False(t, ok, "another goroutine sees no override")
	}()
	wg.Wait()
}

type overlayObj struct {
	core.CanvasObject
	name string
}

// An overlay that never leaves its stack through Remove (its window closed
// with the popup open) is not kept alive by its inherited direction (#749),
// and neither is one whose type carries no place in the object tree.
func TestSetInherited_DoesNotHoldTheOverlay(t *testing.T) {
	ov, box := &overlayObj{name: "popup"}, bellui.NewContainer(nil)
	for _, o := range []core.CanvasObject{ov, box} {
		SetInherited(o, ScopeOf(bellui.DirectionRTL))
		d, ok := Inherited(o)
		require.True(t, ok)
		require.Equal(t, bellui.DirectionRTL, d.Dir)
	}
	wp, wb := weak.Make(ov), weak.Make(box)
	ov, box = nil, nil

	tree.Settle() // a frame
	runtime.GC()
	runtime.GC()
	assert.Nil(t, wp.Value(), "the direction kept the overlay alive")
	assert.Nil(t, wb.Value(), "the direction kept the container alive")
}

// PopOwned pops what its owner pushed, even when the owner's direction
// changed in between, and nothing for an owner that pushed nothing (#749).
func TestPopOwned_PopsWhatTheOwnerPushed(t *testing.T) {
	ov, other := &overlayObj{name: "a"}, &overlayObj{name: "b"}
	Push(bellui.DirectionLTR)
	defer Pop(bellui.DirectionLTR)

	PushOwned(ScopeOf(bellui.DirectionRTL), ov, true)
	PopOwned(other, false) // pushed nothing
	d, _ := Current()
	assert.Equal(t, bellui.DirectionRTL, d, "another object's pop leaves ov's entry")
	PopOwned(ov, false)
	d, _ = Current()
	assert.Equal(t, bellui.DirectionLTR, d, "ov's pop removes its own entry only")
	assert.Zero(t, overlayPushes.Load())
}

// On the main goroutine a push and its pop allocate nothing once the stack
// exists: a Refresh outside a walk does one of each per widget (#772).
func TestPushPop_MainGoroutineDoesNotAllocate(t *testing.T) {
	if testing.AllocsPerRun(10, func() { _ = thread.GoroutineID() }) > 0 {
		// Without the runtime's goroutine record (gccgo, architectures other
		// than amd64, arm64 and wasm) the ID is parsed from a stack trace, whose buffer
		// escapes: that costs an allocation per lookup, push or pop alike.
		t.Skip("thread.GoroutineID allocates on this platform")
	}
	thread.SetMainGoroutine()
	Push(bellui.DirectionRTL)
	Pop(bellui.DirectionRTL)

	allocs := testing.AllocsPerRun(100, func() {
		Push(bellui.DirectionRTL)
		Pop(bellui.DirectionRTL)
	})
	assert.Zero(t, allocs)
}

// Another goroutine's stack is dropped once it empties, so a goroutine that
// pushed and ended leaves nothing in goroutineStacks.
func TestPushPop_OtherGoroutineLeavesNoStack(t *testing.T) {
	var id uint64
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		id = thread.GoroutineID()
		Push(bellui.DirectionRTL)
		PushOwned(ScopeOf(bellui.DirectionLTR), nil, false)
		PopTop()
		Pop(bellui.DirectionRTL)
	}()
	wg.Wait()
	_, ok := goroutineStacks.Load(id)
	assert.False(t, ok)
}

// A pushed entry combines with the one below it: a layout scope inside a
// text one keeps the text direction, and a text scope inside a layout one
// keeps the layout direction (#1733).
func TestPushScope_Combines(t *testing.T) {
	PushScope(ScopeOf(bellui.TextDirectionFirstStrong))
	_, ok := Current()
	assert.False(t, ok, "a text scope alone sets no layout direction")
	assert.Equal(t, bellui.TextDirectionFirstStrong, Text())

	Push(bellui.DirectionRTL)
	d, ok := Current()
	assert.True(t, ok)
	assert.Equal(t, bellui.DirectionRTL, d)
	assert.Equal(t, bellui.TextDirectionFirstStrong, Text(), "the layout scope dropped the text direction")

	PushScope(ScopeOf(bellui.TextDirectionFirstStrong))
	d, _ = Current()
	assert.Equal(t, bellui.DirectionRTL, d, "the text scope dropped the layout direction")
	PopScope(ScopeOf(bellui.TextDirectionFirstStrong))

	Pop(bellui.DirectionRTL)
	PopScope(ScopeOf(bellui.TextDirectionFirstStrong))
	_, ok = Ambient()
	assert.False(t, ok, "the stack did not empty")
	assert.Equal(t, bellui.DirectionAuto, Text())
}
