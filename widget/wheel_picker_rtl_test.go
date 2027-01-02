package widget_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// A horizontal wheel takes its direction from the app or from a scope around it, also
// when that changes while it is shown, and a scope the other way keeps it as it was.
// Increment goes to the next item in both directions (#2357).
func TestWheelPicker_DirectionFromTheAppOrAScope(t *testing.T) {
	for _, scoped := range []bool{false, true} {
		name := "app"
		if scoped {
			name = "scope"
		}
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			t.Cleanup(func() { bellui.SetLayoutDirection(bellui.DirectionAuto) })
			bellui.SetLayoutDirection(bellui.DirectionLTR)
			items := make([]core.CanvasObject, 5)
			for i := range items {
				items[i] = widget.NewLabel("Item")
			}
			wheel := widget.NewWheelPicker(items, nil)
			wheel.SetOrientation(widget.Horizontal)
			wheel.SetSelected(2)
			scope := container.NewDirectionScope(wheel, bellui.DirectionAuto)
			w := test.NewTempWindow(t, scope)
			w.Resize(geo.NewSize(400, 100))
			turn := func(dir bellui.Direction) {
				if scoped {
					scope.SetDirection(dir)
				} else {
					bellui.SetLayoutDirection(dir)
					w.Content().Refresh()
				}
				test.Frame(w.Canvas())
			}

			for _, dir := range []bellui.Direction{bellui.DirectionRTL, bellui.DirectionLTR, bellui.DirectionRTL} {
				turn(dir)
				left, right := 3, 1 // the items drawn at each side of item 2
				if dir == bellui.DirectionLTR {
					left, right = right, left
				}
				assert.Less(t, items[left].Position().X, items[2].Position().X)
				assert.Greater(t, items[right].Position().X, items[2].Position().X)

				wheel.TypedKey(&event.KeyEvent{Name: event.KeyLeft})
				assert.Equal(t, left, wheel.Selected(), "Left goes to the item at the left")
				assert.Greater(t, items[2].Position().X, items[left].Position().X, "drawn outside a layout walk")
				wheel.TypedKey(&event.KeyEvent{Name: event.KeyRight})
				assert.Equal(t, 2, wheel.Selected())
				wheel.Tapped(&event.PointEvent{Position: geo.NewPos(wheel.Size().Width*0.3, 10)})
				assert.Equal(t, left, wheel.Selected(), "a tap picks the item under it")
				wheel.SetSelected(2)
				wheel.PerformAccessibleAction(core.ActionIncrement)
				assert.Equal(t, 3, wheel.Selected())
				wheel.PerformAccessibleAction(core.ActionDecrement)
				assert.Equal(t, 2, wheel.Selected())
			}

			bellui.SetLayoutDirection(bellui.DirectionRTL)
			scope.SetDirection(bellui.DirectionLTR)
			test.Frame(w.Canvas())
			assert.Less(t, items[1].Position().X, items[2].Position().X, "a scope keeps it left to right")
			wheel.TypedKey(&event.KeyEvent{Name: event.KeyRight})
			assert.Equal(t, 3, wheel.Selected())
		})
	}
}
