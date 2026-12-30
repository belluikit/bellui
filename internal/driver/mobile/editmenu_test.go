//go:build (!windows || !ci) && !wasm

package mobile

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
	internaldriver "github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/app"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/touch"
	"github.com/belluikit/bellui/v2/internal/textinput"
)

// fakeEditMenuPlatform stands in for iOS's and Android's edit menu (#2034).
type fakeEditMenuPlatform struct {
	unavailable bool
	shown       []int // the number of each menu shown
	labels      []string
	rect        [4]int
	hides       int
}

func useFakeEditMenu(t *testing.T) *fakeEditMenuPlatform {
	t.Helper()
	f := &fakeEditMenuPlatform{}
	old := editMenuPlatform
	editMenuPlatform.available = func() bool { return !f.unavailable }
	editMenuPlatform.show = func(menu int, labels []string, x, y, w, h int) {
		f.shown = append(f.shown, menu)
		f.labels = labels
		f.rect = [4]int{x, y, w, h}
	}
	editMenuPlatform.hide = func() { f.hides++ }
	t.Cleanup(func() { editMenuPlatform = old })
	return f
}

func TestEditMenu_ShownInScreenPixels(t *testing.T) {
	f := useFakeEditMenu(t)
	d := &driver{}
	c := newCanvas(bellui.CurrentDevice()).(*canvas)
	c.scale = 2.5

	ok := d.ShowEditMenu(c, geo.NewRectangle(10, 20, 40, 8), []internaldriver.EditMenuItem{{Label: "Cut"}, {Label: "Copy"}})
	assert.True(t, ok)
	assert.Equal(t, []string{"Cut", "Copy"}, f.labels)
	assert.Equal(t, [4]int{25, 50, 100, 20}, f.rect)
}

func TestEditMenu_NoneWhereThePlatformHasNone(t *testing.T) {
	f := useFakeEditMenu(t)
	f.unavailable = true
	d := &driver{}
	c := newCanvas(bellui.CurrentDevice()).(*canvas)

	assert.False(t, d.ShowEditMenu(c, geo.Rectangle{}, []internaldriver.EditMenuItem{{Label: "Cut"}}))
	assert.Empty(t, f.shown)
	d.HideEditMenu()
	assert.Zero(t, f.hides, "nothing to close")
}

// A pick runs its item. A pick or a close from a menu that another replaced
// does nothing: Select all shows the menu again, and the platform reports the
// first one's close after that.
func TestEditMenu_PicksAndClosesByMenu(t *testing.T) {
	f := useFakeEditMenu(t)
	d := &driver{}
	c := newCanvas(bellui.CurrentDevice()).(*canvas)
	var picked []string
	item := func(l string) internaldriver.EditMenuItem {
		return internaldriver.EditMenuItem{Label: l, Action: func() { picked = append(picked, l) }}
	}

	d.ShowEditMenu(c, geo.Rectangle{}, []internaldriver.EditMenuItem{item("Cut"), item("Select all")})
	first := f.shown[0]
	d.editMenuPicked(app.EditMenuActionEvent{Menu: first, Index: 1})
	assert.Equal(t, []string{"Select all"}, picked)

	d.ShowEditMenu(c, geo.Rectangle{}, []internaldriver.EditMenuItem{item("Copy")})
	second := f.shown[1]
	assert.NotEqual(t, first, second)
	d.editMenuClosed(app.EditMenuDismissedEvent{Menu: first})
	d.editMenuPicked(app.EditMenuActionEvent{Menu: first, Index: 0})
	assert.Equal(t, []string{"Select all"}, picked, "the old menu's pick is dropped")

	d.HideEditMenu()
	assert.Equal(t, 1, f.hides, "the second menu is still up after the first's close")

	d.editMenuPicked(app.EditMenuActionEvent{Menu: second, Index: 5})
	assert.Equal(t, []string{"Select all"}, picked, "an index out of range does nothing")
}

// The platform may report the close before the pick: the pick still runs.
func TestEditMenu_PickAfterClose(t *testing.T) {
	f := useFakeEditMenu(t)
	d := &driver{}
	c := newCanvas(bellui.CurrentDevice()).(*canvas)
	ran := false
	d.ShowEditMenu(c, geo.Rectangle{}, []internaldriver.EditMenuItem{{Label: "Paste", Action: func() { ran = true }}})

	d.editMenuClosed(app.EditMenuDismissedEvent{Menu: f.shown[0]})
	d.editMenuPicked(app.EditMenuActionEvent{Menu: f.shown[0], Index: 0})
	assert.True(t, ran)
	d.HideEditMenu()
	assert.Zero(t, f.hides, "already closed")
}

// A touch anywhere in the app closes the menu, as in a native app; a touch on
// the menu itself never reaches bellui.
func TestEditMenu_TouchClosesIt(t *testing.T) {
	f := useFakeEditMenu(t)
	d := &driver{textInput: textinput.NewSession(keyboardStateBackend{})}
	w, _ := buttonWindow(t, d, "edit menu")
	closeOnCleanup(t, w)
	d.ShowEditMenu(w.canvas, geo.Rectangle{}, []internaldriver.EditMenuItem{{Label: "Copy"}})

	d.routeTouch(w, touch.Event{X: 1, Y: 1, Sequence: 0, Type: touch.TypeBegin}, false)
	assert.Equal(t, 1, f.hides)
	d.routeTouch(w, touch.Event{X: 1, Y: 1, Sequence: 0, Type: touch.TypeEnd}, false)
	assert.Equal(t, 1, f.hides, "only the touch's start")
}

// A pick closes the menu on the platform's side: closing it afterwards asks
// the platform for nothing.
func TestEditMenu_PickClosesIt(t *testing.T) {
	f := useFakeEditMenu(t)
	d := &driver{}
	c := newCanvas(bellui.CurrentDevice()).(*canvas)
	d.ShowEditMenu(c, geo.Rectangle{}, []internaldriver.EditMenuItem{{Label: "Copy", Action: func() {}}})

	d.editMenuPicked(app.EditMenuActionEvent{Menu: f.shown[0], Index: 0})
	d.HideEditMenu()
	assert.Zero(t, f.hides)
}
