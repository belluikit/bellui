package common

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// seer is a hearer that is told of its sight too.
type seer struct {
	hearer
	onScreen bool // as last told
	then     func(appeared bool)
}

func newSeer(log *[]string) *seer {
	s := &seer{hearer: hearer{log: log}}
	s.ExtendBaseWidget(s)
	return s
}

func (s *seer) Appeared()    { s.told(true, "appeared") }
func (s *seer) Disappeared() { s.told(false, "disappeared") }

func (s *seer) told(on bool, what string) {
	s.onScreen = on
	s.say(what)
	if s.then != nil {
		s.then(on)
	}
}

// sightRig is a window of the test driver holding a seer that is on screen.
type sightRig struct {
	t   *testing.T
	w   bellui.Window
	s   *seer
	log []string
}

func newSightRig(t *testing.T, content func(s *seer) core.CanvasObject) *sightRig {
	test.NewTempApp(t)
	r := &sightRig{t: t}
	r.s = newSeer(&r.log)
	r.w = test.NewWindow(content(r.s))
	t.Cleanup(r.w.Close)
	r.w.Resize(geo.NewSize(300, 200))
	assert.Equal(t, "appeared", r.log[len(r.log)-1], "in a window shown")
	r.told()
	return r
}

// told ends the update and returns what the seer heard in it, which agrees
// with bellui.IsOnScreen.
func (r *sightRig) told() []string {
	r.t.Helper()
	r.w.Canvas().Capture()
	require.Equal(r.t, bellui.IsOnScreen(r.s), r.s.onScreen, "what it was told, and IsOnScreen")
	return take(&r.log)
}

func TestAppeared_HiddenParent(t *testing.T) {
	var box *bellui.Container
	r := newSightRig(t, func(s *seer) core.CanvasObject {
		box = container.NewVBox(s)
		return container.NewVBox(box)
	})
	box.Hide()
	assert.Empty(t, r.log, "the update is not over")
	assert.Equal(t, []string{"disappeared"}, r.told())
	assert.Empty(t, r.told(), "told once")
	r.s.Hide()
	assert.Empty(t, r.told(), "hidden itself under a hidden parent")
	box.Show()
	assert.Empty(t, r.told(), "still hidden itself")
	r.s.Show()
	assert.Equal(t, []string{"appeared"}, r.told())
	box.Hide()
	box.Show()
	assert.Empty(t, r.told(), "hidden and shown in one update")
}

func TestAppeared_Tab(t *testing.T) {
	var tabs *container.AppTabs
	r := newSightRig(t, func(s *seer) core.CanvasObject {
		tabs = container.NewAppTabs(container.NewTabItem("A", s), container.NewTabItem("B", widget.NewLabel("b")))
		return tabs
	})
	tabs.SelectIndex(1)
	assert.Equal(t, []string{"disappeared"}, r.told())
	tabs.SelectIndex(0)
	assert.Equal(t, []string{"appeared"}, r.told())
}

func TestAppeared_ScrolledOutOfView(t *testing.T) {
	var scroll *container.Scroll
	r := newSightRig(t, func(s *seer) core.CanvasObject {
		rows := container.NewVBox(s)
		for range 100 {
			rows.Add(widget.NewLabel("row"))
		}
		scroll = container.NewVScroll(rows)
		return scroll
	})
	scroll.ScrollToBottom()
	require.Positive(t, scroll.Offset().Y)
	assert.Empty(t, r.told())
	assert.True(t, bellui.IsOnScreen(r.s))
}

func TestAppeared_Window(t *testing.T) {
	r := newSightRig(t, func(s *seer) core.CanvasObject { return s })
	r.w.Hide()
	assert.Equal(t, []string{"disappeared"}, take(&r.log), "without a frame")
	assert.False(t, bellui.IsOnScreen(r.s))
	r.w.Show()
	assert.Equal(t, []string{"appeared"}, take(&r.log), "without a frame")
	assert.True(t, bellui.IsOnScreen(r.s))
}

func TestAppeared_MovedAndTakenOut(t *testing.T) {
	// A ci build works every kept height out again, which makes renderers that an
	// app doesn't get.
	defer tree.CheckHeights(tree.CheckHeights(false))

	var one, two *bellui.Container
	r := newSightRig(t, func(s *seer) core.CanvasObject {
		one, two = container.NewVBox(s), container.NewVBox()
		return container.NewVBox(one, two)
	})
	one.Remove(r.s)
	two.Add(r.s)
	assert.Empty(t, r.told(), "moved within its window")

	two.Remove(r.s)
	assert.Equal(t, []string{"disappeared", "detached", "destroyed"}, r.told())
	two.Hide()
	two.Add(r.s)
	assert.Equal(t, []string{"attached"}, r.told(), "put in a hidden box, which still knows its height")
	two.Show()
	assert.Equal(t, []string{"renderer", "appeared"}, r.told())
	fresh := newSeer(&r.log)
	two.Hide()
	two.Add(fresh)
	assert.ElementsMatch(t, []string{"disappeared", "attached", "renderer"}, r.told(), "a new one, whose height a hidden box asks for")
	two.Remove(fresh)
	two.Show()
	assert.ElementsMatch(t, []string{"detached", "destroyed", "appeared"}, r.told())

	other := test.NewWindow(container.NewVBox())
	two.Remove(r.s)
	other.Content().(*bellui.Container).Add(r.s)
	assert.Equal(t, []string{"disappeared", "detached", "attached", "appeared"}, r.told(), "moved to another window")
	other.Close()
	assert.Equal(t, []string{"disappeared", "detached", "destroyed"}, r.told(), "its window closed")
}

// An object may change the tree from the call.
func TestAppeared_ChangesTheTree(t *testing.T) {
	var log []string
	test.NewTempApp(t)
	first, second := newSeer(&log), newSeer(&log)
	box := container.NewVBox(first, second)
	w := test.NewWindow(box)
	defer w.Close()
	w.Canvas().Capture()
	take(&log)

	first.then = func(appeared bool) {
		if !appeared {
			box.Remove(second)
		}
	}
	first.Hide()
	w.Canvas().Capture()
	assert.Equal(t, []string{"disappeared", "disappeared", "detached", "destroyed"}, take(&log))

	first.then = func(appeared bool) { // never settles
		if appeared {
			first.Hide()
		} else {
			first.Show()
		}
	}
	first.Show()
	w.Canvas().Capture()
	assert.LessOrEqual(t, len(take(&log)), 20, "calls in one update")
}

// Nothing of an object that left is kept.
func TestAppeared_LetsGo(t *testing.T) {
	r := newSightRig(t, func(s *seer) core.CanvasObject { return container.NewVBox(s) })
	r.w.SetContent(container.NewVBox())
	assert.Equal(t, []string{"disappeared", "detached", "destroyed"}, take(&r.log))
	assert.Zero(t, tree.Watching())
}
