package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/auth"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// backgroundOf is the background that shows the focus.
func backgroundOf(t *testing.T, w core.Widget) *canvas.Rectangle {
	switch r := cache.Renderer(w).(type) {
	case *fabRenderer:
		return r.bg
	case *chipRenderer:
		return r.bg
	case *authButtonRenderer:
		return r.bg
	case *splitButtonRenderer:
		return r.bg
	}
	t.Fatalf("no background known for %T", w)
	return nil
}

func typeKey(c core.Canvas, k event.KeyName) core.CanvasObject {
	c.Focused().TypedKey(&event.KeyEvent{Name: k})
	o, _ := c.Focused().(core.CanvasObject)
	return o
}

// Tab reaches each of these, the focus shows, also under the pointer, and Space does
// what a tap does and keeps the focus. A click takes the focus away (#2335).
func TestSpacePressedWidgets(t *testing.T) {
	test.NewTempApp(t)
	taps := 0
	tapped := func() { taps++ }

	started := make(chan struct{}, 10)
	prev := authenticate
	t.Cleanup(func() { authenticate = prev })
	authenticate = func(auth.OIDCConfig) (*auth.OIDCResult, error) {
		started <- struct{}{}
		return nil, assert.AnError
	}

	excluded := NewChip("Excluded", tapped)
	excluded.style, excluded.excluded = ChipStyleFilter, true
	selected := NewFilterChip("Selected", func(bool) { taps++ })
	selected.SetSelected(true)
	taps = 0
	for name, o := range map[string]core.Widget{
		"FAB":           NewFAB(theme.HomeIcon(), tapped),
		"extended FAB":  NewExtendedFAB("New", theme.HomeIcon(), tapped),
		"chip":          NewChip("Chip", tapped),
		"selected chip": selected,
		"excluded chip": excluded,
		"split button":  NewSplitButton("Split", tapped, []*bellui.MenuItem{bellui.NewMenuItem("A", nil)}),
		"auth button":   NewAuthButton("google", "id", nil),
	} {
		t.Run(name, func(t *testing.T) {
			isAuth := name == "auth button"
			c, before, after := disableHarness(t, o)
			test.Frame(c)
			fill := func() any {
				test.Frame(c)
				return backgroundOf(t, o).FillColor()
			}
			f := o.(event.Focusable)
			plain := fill()

			c.Focus(before)
			c.FocusNext()
			require.Same(t, o, c.Focused())
			focused := fill()
			assert.NotEqual(t, plain, focused, "the focus does not show")
			o.(event.Hoverable).HoverIn(&event.HoverEvent{})
			assert.Equal(t, focused, fill(), "the pointer hides the focus")
			o.(event.Hoverable).HoverOut()

			if !isAuth {
				taps = 0
				typeKey(c, event.KeySpace)
				typeKey(c, event.KeySpace)
				typeKey(c, event.KeyReturn)
				assert.Equal(t, 2, taps)
			} else {
				typeKey(c, event.KeyReturn)
				assert.Zero(t, o.(*AuthButton).attempt)
				typeKey(c, event.KeySpace)
				assert.Equal(t, 1, o.(*AuthButton).attempt)
				<-started
				o.(*AuthButton).CancelAuth()
			}
			assert.Same(t, o, c.Focused(), "Space dropped the focus")
			assert.True(t, o.(event.Activatable).ActivatedByKey(&event.KeyEvent{Name: event.KeySpace}))
			assert.False(t, o.(event.Activatable).ActivatedByKey(&event.KeyEvent{Name: event.KeyReturn}))
			assert.True(t, o.(interface{ NoSoftKeyboard() bool }).NoSoftKeyboard())

			c.FocusNext()
			assert.Same(t, after, c.Focused())
			if !isAuth && name != "selected chip" {
				assert.Equal(t, plain, fill(), "the focus still shows")
			}

			c.Focus(f)
			test.TapCanvas(c, centreOf(o))
			assert.Nil(t, c.Focused(), "a click left the focus")
			if isAuth {
				assert.Equal(t, 2, o.(*AuthButton).attempt)
				<-started
				o.(*AuthButton).CancelAuth()
			} else {
				assert.Equal(t, 3, taps)
			}

			o.(core.Disableable).Disable()
			f.TypedKey(&event.KeyEvent{Name: event.KeySpace})
			if isAuth {
				assert.Equal(t, 2, o.(*AuthButton).attempt, "Space pressed it while disabled")
			} else {
				assert.Equal(t, 3, taps, "Space pressed it while disabled")
			}
			c.Focus(before)
			c.FocusNext()
			assert.Same(t, after, c.Focused(), "Tab stopped on a disabled widget")
		})
	}
}

// What does nothing for a tap is no stop, and a click on it leaves the focus.
func TestChipAndFAB_WithoutHandler(t *testing.T) {
	test.NewTempApp(t)
	for name, o := range map[string]core.Widget{"chip": NewChip("Text", nil), "FAB": NewFAB(theme.HomeIcon(), nil)} {
		t.Run(name, func(t *testing.T) {
			c, before, after := disableHarness(t, o)
			test.Frame(c)
			c.Focus(before)
			c.FocusNext()
			assert.Same(t, after, c.Focused())
			o.(event.Tappable).Tapped(&event.PointEvent{})
			assert.Same(t, after, c.Focused())

			switch o := o.(type) {
			case *Chip:
				o.AddTappedListener(func() {})
			case *FAB:
				o.AddTappedListener(func() {})
			}
			c.Focus(before)
			c.FocusNext()
			assert.Same(t, o, c.Focused(), "with a listener")
		})
	}
}

// Delete and Backspace press the X of an input chip, and of no other.
func TestChip_DeleteKey(t *testing.T) {
	test.NewTempApp(t)
	deleted, heard := 0, 0
	chip := NewChip("Input", nil)
	chip.SetStyle(ChipStyleInput)
	chip.SetOnDeleted(func() { deleted++ })
	chip.AddDeletedListener(func() { heard++ })
	c, before, _ := disableHarness(t, chip)
	test.Frame(c)
	c.Focus(before)
	c.FocusNext()
	require.Same(t, chip, c.Focused())
	typeKey(c, event.KeySpace)
	assert.Zero(t, deleted)
	typeKey(c, event.KeyDelete)
	typeKey(c, event.KeyBackspace)
	assert.Equal(t, 2, deleted)
	assert.Equal(t, 2, heard)

	chip.SetStyle(ChipStyleAssist)
	chip.TypedKey(&event.KeyEvent{Name: event.KeyDelete})
	assert.Equal(t, 2, deleted, "a chip without an X was deleted")
	chip.SetStyle(ChipStyleInput)
	chip.Disable()
	chip.TypedKey(&event.KeyEvent{Name: event.KeyDelete})
	assert.Equal(t, 2, deleted, "a disabled chip was deleted")
}

// Down opens the menu, which takes the keys, and the button has the focus again once
// the menu closes. A screen reader opens it with "expand".
func TestSplitButton_MenuByKeyboard(t *testing.T) {
	test.NewTempApp(t)
	primary, picked := 0, 0
	s := NewSplitButton("Go", func() { primary++ }, []*bellui.MenuItem{bellui.NewMenuItem("A", func() { picked++ })})
	c, _, _ := disableHarness(t, s)
	test.Frame(c)
	c.Focus(s)
	typeKey(c, event.KeyDown)
	test.Frame(c)
	require.Len(t, c.Overlays().List(), 1)
	if bellui.CurrentDevice().IsMobile() {
		c.Overlays().Top().Hide() // a menu takes no focus on a phone
	} else {
		require.NotSame(t, s, c.Focused())
		typeKey(c, event.KeyDown)
		typeKey(c, event.KeySpace)
		assert.Equal(t, 1, picked)
	}
	assert.Empty(t, c.Overlays().List())
	assert.Same(t, s, c.Focused())
	assert.Zero(t, primary)

	names := func() (names []string) {
		for _, a := range s.AccessibleActions() {
			names = append(names, a.Name)
		}
		return names
	}
	assert.Equal(t, []string{core.ActionPress, core.ActionExpand}, names())
	s.PerformAccessibleAction(core.ActionExpand)
	require.Len(t, c.Overlays().List(), 1)
	assert.Zero(t, primary)
	c.Overlays().Top().Hide()
	s.PerformAccessibleAction(core.ActionPress)
	assert.Equal(t, 1, primary)

	s.Disable()
	s.PerformAccessibleAction(core.ActionExpand)
	assert.Empty(t, c.Overlays().List())
	s.SetMenuItems(nil)
	assert.Equal(t, []string{core.ActionPress}, names())
}

// A group of chips is one stop. The arrows move the focus in it, Up and Down to the
// nearest chip of the next row, and Space selects.
func TestChipGroup_Keyboard(t *testing.T) {
	test.NewTempApp(t)
	for _, rtl := range []bool{false, true} {
		t.Run(map[bool]string{false: "left to right", true: "right to left"}[rtl], func(t *testing.T) {
			g := NewChipGroup([]string{"One", "Two", "Three", "Four", "Five", "Six", "Seven"}, true, nil)
			c, before, after := disableHarness(t, g)
			w := bellui.CurrentApp().Driver().AllWindows()
			w[len(w)-1].Resize(geo.NewSize(180, 400))
			if rtl {
				c.(interface{ SetDirection(bellui.Direction) }).SetDirection(bellui.DirectionRTL)
			}
			test.Frame(c)
			rows := map[float32][]*Chip{}
			for _, chip := range g.chips {
				rows[chip.Position().Y] = append(rows[chip.Position().Y], chip)
			}
			require.Greater(t, len(rows), 2, "the chips are to take three rows")
			on, back := event.KeyRight, event.KeyLeft
			if rtl {
				on, back = back, on
			}
			chips, last := g.chips, len(g.chips)-1

			c.Focus(before)
			c.FocusNext()
			require.Same(t, chips[0], c.Focused())
			assert.Same(t, chips[0], typeKey(c, back))
			assert.Same(t, chips[0], typeKey(c, event.KeyUp), "no row above")
			for _, chip := range chips[1:] {
				assert.Same(t, chip, typeKey(c, on), "on to the next, also in the next row")
			}
			assert.Same(t, chips[last], typeKey(c, on))
			assert.Same(t, chips[last], typeKey(c, event.KeyDown), "no row below")
			assert.Same(t, chips[0], typeKey(c, event.KeyHome))
			assert.Same(t, chips[last], typeKey(c, event.KeyEnd))

			middle := func(o core.CanvasObject) float32 { return o.Position().X + o.Size().Width/2 }
			for _, chip := range chips {
				for key, dir := range map[event.KeyName]float32{event.KeyDown: 1, event.KeyUp: -1} {
					var line float32
					for y := range rows {
						if d := (y - chip.Position().Y) * dir; d > 0 && (line == 0 || d < line) {
							line = d
						}
					}
					c.Focus(chip)
					got := typeKey(c, key)
					assert.Equal(t, chip.Position().Y+line*dir, got.Position().Y)
					if line == 0 {
						assert.Same(t, chip, got)
						continue
					}
					for _, other := range rows[got.Position().Y] {
						assert.LessOrEqual(t, abs32(middle(got)-middle(chip)), abs32(middle(other)-middle(chip)))
					}
				}
			}

			c.Focus(chips[1])
			assert.Same(t, chips[1], typeKey(c, event.KeySpace))
			assert.Equal(t, []string{"Two"}, g.Selected())
			test.Frame(c)
			assert.Same(t, chips[1], c.Focused())
			c.FocusNext()
			assert.Same(t, after, c.Focused(), "Tab stopped twice")
			c.FocusPrevious()
			assert.Same(t, chips[1], c.Focused())
			c.FocusPrevious()
			assert.Same(t, before, c.Focused())

			g.Disable()
			c.FocusNext()
			assert.Same(t, after, c.Focused(), "disabled")
		})
	}
}

// Space takes a chip through the excluded state too, and the focus stays on it.
func TestChipGroup_ExcludeByKeyboard(t *testing.T) {
	test.NewTempApp(t)
	g := NewChipGroup([]string{"One", "Two"}, true, nil)
	g.SetExcludable(true)
	c, _, _ := disableHarness(t, g)
	test.Frame(c)
	c.Focus(g.chips[1])
	typeKey(c, event.KeySpace)
	typeKey(c, event.KeySpace)
	assert.Equal(t, []string{"Two"}, g.Excluded())
	assert.Empty(t, g.Selected())
	typeKey(c, event.KeySpace)
	assert.Empty(t, g.Excluded())
	assert.Same(t, g.chips[1], c.Focused())
}

// The focus does not stay on a chip whose option is gone.
func TestChipGroup_OptionsChangeUnderTheFocus(t *testing.T) {
	test.NewTempApp(t)
	g := NewChipGroup([]string{"One", "Two", "Three"}, false, nil)
	c, _, _ := disableHarness(t, g)
	test.Frame(c)
	c.Focus(g.chips[2])
	g.SetOptions([]string{"One", "Two"})
	test.Frame(c)
	assert.Same(t, g.chips[1], c.Focused())
	typeKey(c, event.KeySpace)
	assert.Equal(t, []string{"Two"}, g.Selected())
	g.SetOptions(nil)
	test.Frame(c)
	assert.Nil(t, c.Focused())
}

// Tab stops at the actions of a BottomAppBar once, and then at its FAB.
func TestBottomAppBar_FABIsAStop(t *testing.T) {
	test.NewTempApp(t)
	taps := 0
	fab := NewFAB(theme.HomeIcon(), func() { taps++ })
	bar := NewBottomAppBar([]*BottomAppBarAction{{Icon: theme.MenuIcon()}, {Icon: theme.SearchIcon()}}, fab)
	c, before, after := disableHarness(t, bar)
	test.Frame(c)
	c.Focus(before)
	c.FocusNext()
	assert.Same(t, rowButtonsOf(bar)[0], c.Focused())
	assert.Same(t, rowButtonsOf(bar)[1], typeKey(c, event.KeyEnd), "the arrows reached the FAB")
	c.FocusNext()
	assert.Same(t, fab, c.Focused())
	typeKey(c, event.KeySpace)
	assert.Equal(t, 1, taps)
	c.FocusNext()
	assert.Same(t, after, c.Focused())
}

// The actions of an open FABMenu are reached by Tab and pressed by Space, and the
// focus is back on the FAB once the menu closes.
func TestFABMenu_Keyboard(t *testing.T) {
	test.NewTempApp(t)
	picked := ""
	menu := NewFABMenu(theme.HomeIcon(), []*FABMenuItem{
		{Label: "A", Icon: theme.HomeIcon(), OnTapped: func() { picked += "a" }},
		{Label: "B", Icon: theme.HomeIcon(), OnTapped: func() { picked += "b" }},
	})
	var c core.Canvas
	fab := NewFAB(theme.HomeIcon(), func() { menu.ShowOn(c, geo.NewPos(300, 300)) })
	c, _, _ = disableHarness(t, fab)
	test.Frame(c)
	c.Focus(fab)
	typeKey(c, event.KeySpace)
	test.Frame(c)
	require.True(t, menu.IsOpen())
	c.FocusNext()
	c.FocusNext()
	typeKey(c, event.KeySpace)
	assert.Equal(t, "b", picked)
	assert.False(t, menu.IsOpen())
	assert.Same(t, fab, c.Focused())
}

// An arrow key goes to the next item on the side it points to, in both directions, and
// Home and End to the ends.
func TestWheelPicker_Keyboard(t *testing.T) {
	test.NewTempApp(t) // runs an animation to its end as it starts
	for _, rtl := range []bool{false, true} {
		for _, o := range []Orientation{Vertical, Horizontal} {
			items := make([]core.CanvasObject, 5)
			for i := range items {
				items[i] = NewLabel("Item")
			}
			var changes []int
			w := NewWheelPicker(items, func(i int) { changes = append(changes, i) })
			w.SetOrientation(o)
			c, before, after := disableHarness(t, w)
			if rtl {
				c.(interface{ SetDirection(bellui.Direction) }).SetDirection(bellui.DirectionRTL)
			}
			test.Frame(c)
			back, on, other := event.KeyUp, event.KeyDown, event.KeyRight
			if o == Horizontal {
				back, on, other = event.KeyLeft, event.KeyRight, event.KeyDown
				if rtl {
					back, on = on, back
				}
				assert.Equal(t, rtl, items[1].Position().X < items[0].Position().X, "where the next item is")
			}
			mark := cache.Renderer(w).(*wheelPickerRenderer).focus

			c.Focus(before)
			assert.False(t, mark.Visible())
			c.FocusNext()
			require.Same(t, w, c.Focused())
			test.Frame(c)
			assert.True(t, mark.Visible(), "the focus does not show")
			centre := mark.Position().AddXY(mark.Size().Width/2, mark.Size().Height/2)
			assert.InDelta(t, w.Size().Width/2, centre.X, 0.01)
			assert.InDelta(t, w.Size().Height/2, centre.Y, 0.01)

			typeKey(c, back)
			typeKey(c, other)
			assert.Empty(t, changes)
			typeKey(c, on)
			typeKey(c, on)
			typeKey(c, back)
			typeKey(c, event.KeyEnd)
			typeKey(c, on)
			typeKey(c, event.KeyHome)
			assert.Equal(t, []int{1, 2, 1, 4, 0}, changes)
			assert.True(t, w.NoSoftKeyboard())

			w.SetWrap(true)
			typeKey(c, back)
			typeKey(c, on)
			assert.Equal(t, []int{1, 2, 1, 4, 0, 4, 0}, changes, "a ring goes round")

			c.FocusNext()
			assert.Same(t, after, c.Focused())
			test.Frame(c)
			assert.False(t, mark.Visible(), "the focus still shows")
			w.Disable()
			w.TypedKey(&event.KeyEvent{Name: on})
			assert.Len(t, changes, 7, "a key spun a disabled wheel")
			c.FocusPrevious()
			assert.Same(t, before, c.Focused())
		}
	}
}

// Keys that come while the wheel spins add up.
func TestWheelPicker_KeysWhileSpinning(t *testing.T) {
	w, changes, _ := newWheelBench(t, 9, Vertical, false)
	w.settling = bellui.NewAnimation(0, func(float32) {}) // spins on, until the next key
	w.target = 3
	w.TypedKey(&event.KeyEvent{Name: event.KeyDown})
	assert.Equal(t, 4, w.target)
	w.settling = bellui.NewAnimation(0, func(float32) {})
	w.TypedKey(&event.KeyEvent{Name: event.KeyUp})
	assert.Equal(t, 3, w.target)
	assert.Equal(t, 3, (*changes)[len(*changes)-1])
}
