package driver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/uidir"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// A walk pops what an overlay pushed at its before-children callback, even
// when the overlay's inherited direction was dropped or set while the walk was
// inside it (a popup dismissed or re-shown from a layout): the stack stays
// balanced for the siblings that follow (#749).
func TestPushPopDirectionScope_InheritanceChangedInsideTheWalk(t *testing.T) {
	root := bellui.DirectionLTR
	uidir.Push(root)
	defer uidir.Pop(root)

	dropped := canvas.NewRectangle(nil)
	uidir.SetInherited(dropped, uidir.ScopeOf(bellui.DirectionRTL))
	driver.PushDirectionScope(dropped)
	uidir.ForgetInherited(dropped)
	driver.PopDirectionScope(dropped)
	d, ok := uidir.Current()
	assert.True(t, ok, "the root push survives")
	assert.Equal(t, root, d, "the overlay's RTL does not outlive its subtree")

	set := canvas.NewRectangle(nil)
	driver.PushDirectionScope(set) // pushes nothing: no inherited direction yet
	uidir.SetInherited(set, uidir.ScopeOf(bellui.DirectionRTL))
	driver.PopDirectionScope(set)
	uidir.ForgetInherited(set)
	d, ok = uidir.Current()
	assert.True(t, ok, "the pop of an overlay that pushed nothing leaves the root push")
	assert.Equal(t, root, d)
}

// An overlay that inherited a direction lays its content out in that
// direction when refreshed under another ambient one (#749).
func TestInDirectionOf_InheritedOverlayPushesItsOwn(t *testing.T) {
	popup := canvas.NewRectangle(nil)
	uidir.SetInherited(popup, uidir.ScopeOf(bellui.DirectionRTL))
	defer uidir.ForgetInherited(popup)
	uidir.Push(bellui.DirectionLTR)
	defer uidir.Pop(bellui.DirectionLTR)

	for name, in := range map[string]func(core.CanvasObject, func()){
		"driver": driver.InDirectionOf,
		"bellui": bellui.InDirectionOf,
	} {
		inside := bellui.DirectionAuto
		in(popup, func() { inside, _ = uidir.Current() })
		assert.Equal(t, bellui.DirectionRTL, inside, name)
		after, _ := uidir.Current()
		assert.Equal(t, bellui.DirectionLTR, after, "%s: it applies to the function alone", name)
	}
}

// What a custom widget calls outside a layout: it gets the direction of the
// scope around it, in an app of the other direction (#2127).
func TestInDirectionOf_InAScope(t *testing.T) {
	test.NewTempApp(t)
	inside, outside := widget.NewLabel("in"), widget.NewLabel("out")
	test.NewTempWindow(t, container.NewVBox(container.NewDirectionScope(inside, bellui.DirectionRTL), outside))

	var in, out bool
	bellui.InDirectionOf(inside, func() { in = lang.IsRTLDirection() })
	bellui.InDirectionOf(outside, func() { out = lang.IsRTLDirection() })
	assert.True(t, in, "right to left in the scope")
	assert.False(t, out, "and left to right beside it")
	assert.False(t, lang.IsRTLDirection())
}
