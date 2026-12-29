package container_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

func item(name string) *container.TabItem {
	return container.NewTabItem(name, widget.NewLabel(name))
}

func showing(t *testing.T, o core.CanvasObject) core.Canvas {
	t.Helper()
	w := test.NewTempWindow(t, o)
	w.Resize(geo.NewSize(400, 300))
	test.Frame(w.Canvas())
	return w.Canvas()
}

// find returns the object under o, or o itself, that is a W and that is accepts.
func find[W core.CanvasObject](o core.CanvasObject, is func(W) bool) (found W, ok bool) {
	if w, is1 := o.(W); is1 && is(w) {
		return w, true
	}
	var under []core.CanvasObject
	switch x := o.(type) {
	case *bellui.Container:
		under = x.Objects()
	case core.Widget:
		under = test.WidgetRenderer(x).Objects()
	}
	for _, u := range under {
		if found, ok = find(u, is); ok {
			return found, true
		}
	}
	return found, false
}

func tapIcon(t *testing.T, o core.CanvasObject, icon bellui.Resource) {
	t.Helper()
	b, ok := find(o, func(b *widget.Button) bool { return b.Icon() != nil && b.Icon().Name() == icon.Name() })
	require.True(t, ok, "no button with the icon %s", icon.Name())
	test.Tap(b)
}

func TestTabs_SelectedHandlersAndListeners(t *testing.T) {
	test.NewTempApp(t)
	type tabs interface {
		core.Widget
		SelectIndex(int)
		SetOnSelected(func(*container.TabItem))
		SetOnUnselected(func(*container.TabItem))
		OnSelected() func(*container.TabItem)
		OnUnselected() func(*container.TabItem)
		AddSelectedListener(func(*container.TabItem)) func()
		AddUnselectedListener(func(*container.TabItem)) func()
	}
	for name, w := range map[string]tabs{
		"AppTabs": container.NewAppTabs(item("A"), item("B")),
		"DocTabs": container.NewDocTabs(item("A"), item("B")),
	} {
		t.Run(name, func(t *testing.T) {
			showing(t, w)
			var got []string
			say := func(s string) func(*container.TabItem) {
				return func(i *container.TabItem) { got = append(got, s+" "+i.Text) }
			}
			assert.Nil(t, w.OnSelected())
			removeIn, removeOut := w.AddSelectedListener(say("heard in")), w.AddUnselectedListener(say("heard out"))
			w.SelectIndex(1)
			assert.Equal(t, []string{"heard out A", "heard in B"}, got, "with no handler")

			got = nil
			w.SetOnSelected(say("in"))
			w.SetOnUnselected(say("out"))
			assert.NotNil(t, w.OnSelected())
			assert.NotNil(t, w.OnUnselected())
			w.SelectIndex(0)
			assert.Equal(t, []string{"out B", "heard out B", "in A", "heard in A"}, got)

			got = nil
			removeIn()
			removeOut()
			w.SelectIndex(1)
			assert.Equal(t, []string{"out A", "in B"}, got)
		})
	}
}

func TestDocTabs_ClosedHandlerAndListeners(t *testing.T) {
	test.NewTempApp(t)
	d := container.NewDocTabs(item("A"), item("B"))
	showing(t, d)
	var got []string
	say := func(s string) func(*container.TabItem) {
		return func(i *container.TabItem) { got = append(got, s+" "+i.Text) }
	}
	closeFirst := func() {
		b, ok := find(d, func(o interface {
			core.CanvasObject
			event.Tappable
		},
		) bool {
			_, tab := o.(event.Hoverable)
			size := o.Size()
			return tab && size.Width == size.Height && size.Width == theme.IconInlineSize()
		})
		require.True(t, ok)
		b.Tapped(&event.PointEvent{})
	}
	d.SetOnClosed(say("closed"))
	remove := d.AddClosedListener(say("heard"))

	d.SetCloseIntercept(say("intercepted"))
	closeFirst()
	assert.Equal(t, []string{"intercepted A"}, got)
	assert.Len(t, d.Items(), 2)

	got = nil
	d.SetCloseIntercept(nil)
	assert.Nil(t, d.CloseIntercept())
	closeFirst()
	assert.Equal(t, []string{"closed A", "heard A"}, got)

	got = nil
	remove()
	closeFirst()
	assert.Equal(t, []string{"closed B"}, got)
	assert.NotNil(t, d.OnClosed())
}

func TestTabs_ItemsIsACopy(t *testing.T) {
	test.NewTempApp(t)
	given := []*container.TabItem{item("A"), item("B")}
	a, d := container.NewAppTabs(given...), container.NewDocTabs(item("A"), item("B"))
	given[0] = nil
	a.Items()[0], d.Items()[0] = nil, nil
	assert.NotNil(t, a.Items()[0])
	assert.NotNil(t, d.Items()[0])

	set := []*container.TabItem{item("C"), item("D")}
	a.SetItems(set)
	d.SetItems(set)
	a.RemoveIndex(0) // moves the others up in the list
	d.RemoveIndex(0)
	assert.Equal(t, "C", set[0].Text)
	assert.Equal(t, "D", a.Items()[0].Text)
}

// All the changes since the last frame share one refresh, so the quick one for a
// new offset must not swallow the others.
func TestSplit_OffsetAndAnotherChangeInOneFrame(t *testing.T) {
	test.NewTempApp(t)
	for name, change := range map[string]func(*container.Split, core.CanvasObject){
		"offset first": func(s *container.Split, o core.CanvasObject) { s.SetOffset(0.3); s.SetLeading(o) },
		"offset last":  func(s *container.Split, o core.CanvasObject) { s.SetLeading(o); s.SetOffset(0.3) },
	} {
		t.Run(name, func(t *testing.T) {
			s := container.NewHSplit(widget.NewLabel("a"), widget.NewLabel("b"))
			c := showing(t, s)
			added := widget.NewLabel("new")
			change(s, added)
			test.Frame(c)
			assert.Same(t, added, test.WidgetRenderer(s).Objects()[0])
			assert.NotZero(t, added.Size().Width)
			assert.NotNil(t, tree.Canvas(added), "it is not in the window")
		})
	}
	t.Run("Refresh", func(t *testing.T) {
		l := &refreshed{}
		l.ExtendBaseWidget(l)
		s := container.NewHSplit(l, widget.NewLabel("b"))
		c := showing(t, s)
		l.times = 0
		s.SetOffset(0.3)
		s.Refresh()
		test.Frame(c)
		assert.NotZero(t, l.times, "an app that asks for a refresh gets one of what is inside")

		l.times = 0
		s.SetOffset(0.4)
		test.Frame(c)
		assert.Zero(t, l.times, "an offset alone moves and resizes")
	})
}

type refreshed struct {
	widget.Label
	times int
}

func (r *refreshed) SyncState() { r.times++; r.Label.SyncState() }

func TestPaned_Weights(t *testing.T) {
	test.NewTempApp(t)
	a, b, c := widget.NewLabel("a"), widget.NewLabel("b"), widget.NewLabel("c")
	p := container.NewHPaned(a, b, c)
	p.SetWeights(1, 2, 3)
	showing(t, p)
	assert.Equal(t, []float64{1, 2, 3}, p.Weights(), "a layout, the first one of which is a small one, changes no weight")

	p.Weights()[0] = 9
	p.Panels()[0] = nil
	assert.Equal(t, []float64{1, 2, 3}, p.Weights())
	assert.Same(t, a, p.Panels()[0])

	p.SetWeights(4, -1)
	assert.Equal(t, []float64{4, 0, 3}, p.Weights())
	p.SetWeights(1, 2, 3, 4)
	assert.Equal(t, []float64{1, 2, 3}, p.Weights())

	d := widget.NewLabel("d")
	p.SetPanels(c, d, a)
	assert.Equal(t, []float64{3, 1, 1}, p.Weights(), "a panel that stays keeps its weight")
	p.SetPanels()
	assert.Empty(t, p.Weights())
}

// A panel that needs more than its weight gives it is dragged from where it is.
func TestPaned_DragStartsFromWhatShows(t *testing.T) {
	test.NewTempApp(t)
	wide := widget.NewLabel("a label that needs some room")
	p := container.NewHPaned(wide, widget.NewLabel("b"))
	p.SetWeights(0, 1)
	c := showing(t, p)
	before := wide.Size().Width
	assert.Equal(t, wide.MinSize().Width, before)
	last := p.Panels()[1]
	assert.InDelta(t, p.Size().Width, last.Position().X+last.Size().Width, 0.5, "the other panel gives the room")

	divider := test.WidgetRenderer(p).Objects()[1].(event.Draggable)
	divider.Dragged(&event.DragEvent{Dragged: geo.NewDelta(20, 0)})
	divider.DragEnd()
	test.Frame(c)
	assert.InDelta(t, before+20, wide.Size().Width, 0.5)
}

func TestInnerWindow_HandlersAndListeners(t *testing.T) {
	test.NewTempApp(t)
	w := container.NewInnerWindow("Title", widget.NewLabel("Inside"))
	w.SetIcon(theme.HomeIcon())
	c := showing(t, w)
	var got []string
	say := func(s string) func() { return func() { got = append(got, s) } }
	saw := func(s string) func(*event.DragEvent) { return func(*event.DragEvent) { got = append(got, s) } }

	bar, ok := find(w, func(o interface {
		core.CanvasObject
		event.Draggable
		event.Tappable
	},
	) bool {
		return true
	})
	require.True(t, ok)
	objs := test.WidgetRenderer(w).Objects()
	corner := objs[len(objs)-1].(event.Draggable)

	for _, tt := range []struct {
		name   string
		set    func()
		unset  func()
		listen func() func()
		do     func()
		isSet  func() bool
		button bool // without a handler it takes no tap
	}{
		{"dragged", func() { w.SetOnDragged(saw("handler")) }, func() { w.SetOnDragged(nil) }, func() func() { return w.AddDraggedListener(saw("listener")) }, func() { bar.Dragged(&event.DragEvent{}) }, func() bool { return w.OnDragged() != nil }, false},
		{"resized", func() { w.SetOnResized(saw("handler")) }, func() { w.SetOnResized(nil) }, func() func() { return w.AddResizedListener(saw("listener")) }, func() { corner.Dragged(&event.DragEvent{}) }, func() bool { return w.OnResized() != nil }, false},
		{"bar", func() { w.SetOnTappedBar(say("handler")) }, func() { w.SetOnTappedBar(nil) }, func() func() { return w.AddTappedBarListener(say("listener")) }, func() { bar.Tapped(&event.PointEvent{}) }, func() bool { return w.OnTappedBar() != nil }, false},
		{"icon", func() { w.SetOnTappedIcon(say("handler")) }, func() { w.SetOnTappedIcon(nil) }, func() func() { return w.AddTappedIconListener(say("listener")) }, func() { tapIcon(t, w, theme.HomeIcon()) }, func() bool { return w.OnTappedIcon() != nil }, true},
		{"minimized", func() { w.SetOnMinimized(say("handler")) }, func() { w.SetOnMinimized(nil) }, func() func() { return w.AddMinimizedListener(say("listener")) }, func() { tapIcon(t, w, theme.WindowMinimizeIcon()) }, func() bool { return w.OnMinimized() != nil }, true},
		{"maximized", func() { w.SetOnMaximized(say("handler")) }, func() { w.SetOnMaximized(nil) }, func() func() { return w.AddMaximizedListener(say("listener")) }, func() { tapIcon(t, w, theme.WindowMaximizeIcon()) }, func() bool { return w.OnMaximized() != nil }, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got = nil
			remove := tt.listen()
			tt.do()
			if tt.button {
				assert.Empty(t, got, "a listener does not enable the button")
			} else {
				assert.Equal(t, []string{"listener"}, got)
			}

			got = nil
			assert.False(t, tt.isSet())
			tt.set()
			assert.True(t, tt.isSet())
			test.Frame(c)
			tt.do()
			assert.Equal(t, []string{"handler", "listener"}, got)

			got = nil
			remove()
			tt.do()
			assert.Equal(t, []string{"handler"}, got)

			got = nil
			tt.unset()
			test.Frame(c)
			tt.do()
			assert.Empty(t, got)
		})
	}

	w.SetCloseIntercept(say("intercepted"))
	got = nil
	tapIcon(t, w, theme.WindowCloseIcon())
	assert.Equal(t, []string{"intercepted"}, got)
	assert.True(t, w.Visible())
	w.SetCloseIntercept(nil)
	assert.Nil(t, w.CloseIntercept())
	tapIcon(t, w, theme.WindowCloseIcon())
	assert.False(t, w.Visible())
}

// MultipleWindows moves, resizes and raises its windows without taking the
// handlers an app set on them.
func TestMultipleWindows_LeavesTheHandlersToTheApp(t *testing.T) {
	test.NewTempApp(t)
	first, second := container.NewInnerWindow("1", widget.NewLabel("one")), container.NewInnerWindow("2", widget.NewLabel("two"))
	var at geo.Position
	tapped := 0
	first.SetOnDragged(func(*event.DragEvent) { at = first.Position() })
	first.SetOnTappedBar(func() { tapped++ })
	m := container.NewMultipleWindows(first, second)
	showing(t, m)
	assert.Nil(t, second.OnDragged())

	bar, ok := find(first, func(o interface {
		core.CanvasObject
		event.Draggable
		event.Tappable
	},
	) bool {
		return true
	})
	require.True(t, ok)
	bar.Dragged(&event.DragEvent{Dragged: geo.NewDelta(10, 5)})
	assert.Equal(t, geo.NewPos(10, 5), first.Position())
	assert.Equal(t, first.Position(), at, "the handler sees where the window is now")

	bar.Tapped(&event.PointEvent{})
	assert.Equal(t, 1, tapped)
	assert.Equal(t, []*container.InnerWindow{second, first}, m.Windows(), "the tapped window is on top")

	m.Windows()[0] = nil
	assert.NotNil(t, m.Windows()[0])

	m.SetWindows(second)
	bar.Dragged(&event.DragEvent{Dragged: geo.NewDelta(10, 5)})
	assert.Equal(t, geo.NewPos(10, 5), first.Position(), "a window that was taken out is not moved any more")
}

func TestNavigation_HandlersAndListeners(t *testing.T) {
	test.NewTempApp(t)
	root, page := widget.NewLabel("root"), widget.NewLabel("page")
	nav := container.NewNavigation(root)
	c := showing(t, nav)
	nav.Push(page)
	test.Frame(c)
	var got []string
	say := func(s string) func() { return func() { got = append(got, s) } }

	removeBack, removeForward := nav.AddBackListener(say("heard back")), nav.AddForwardListener(say("heard forward"))
	tapIcon(t, nav, theme.NavigateBackIcon())
	test.Frame(c)
	assert.True(t, root.Visible(), "the handler a Navigation comes with goes back")
	tapIcon(t, nav, theme.NavigateNextIcon())
	test.Frame(c)
	assert.True(t, page.Visible())
	assert.Equal(t, []string{"heard back", "heard forward"}, got)

	got = nil
	goBack := nav.OnBack()
	nav.SetOnBack(say("back")) // after it was drawn
	nav.SetOnForward(say("forward"))
	assert.NotNil(t, nav.OnForward())
	tapIcon(t, nav, theme.NavigateBackIcon())
	assert.Equal(t, []string{"back", "heard back"}, got)
	assert.True(t, page.Visible(), "the new handler replaces the one that goes back")

	removeBack()
	removeForward()
	got = nil
	goBack()
	test.Frame(c)
	tapIcon(t, nav, theme.NavigateNextIcon())
	assert.Equal(t, []string{"forward"}, got)
	nav.SetOnForward(nil)
	assert.NotPanics(t, func() { tapIcon(t, nav, theme.NavigateNextIcon()) })
}

// The stack is the Navigation's, and not its renderer's, which goes when the
// Navigation leaves its window.
func TestNavigation_KeepsItsStack(t *testing.T) {
	test.NewTempApp(t)
	page := widget.NewLabel("page")
	hasTitle := func(nav *container.Navigation, title string) bool {
		_, ok := find(nav, func(l *widget.Label) bool { return l.Text() == title })
		return ok
	}

	t.Run("shown again", func(t *testing.T) {
		nav := container.NewNavigationWithTitle(widget.NewLabel("root"), "Root")
		w := test.NewTempWindow(t, nav)
		test.Frame(w.Canvas())
		nav.PushWithTitle(page, "Page")
		test.Frame(w.Canvas())
		w.SetContent(widget.NewLabel("something else"))
		test.Frame(w.Canvas())
		w.SetContent(nav)
		test.Frame(w.Canvas())
		assert.True(t, hasTitle(nav, "Page"))
		assert.Same(t, page, nav.Back())
	})
	t.Run("pushed before it is drawn", func(t *testing.T) {
		root := widget.NewLabel("root")
		nav := container.NewNavigationWithTitle(root, "Root")
		nav.PushWithTitle(page, "Page")
		showing(t, nav)
		assert.True(t, hasTitle(nav, "Page"))
		assert.False(t, root.Visible())
		assert.Same(t, page, nav.Back())
		assert.True(t, root.Visible())
	})
}

func TestNavigation_SetRoot(t *testing.T) {
	test.NewTempApp(t)
	old, other, page := widget.NewLabel("old"), widget.NewLabel("other"), widget.NewLabel("page")
	nav := container.NewNavigationWithTitle(old, "Root")
	c := showing(t, nav)

	nav.PushWithTitle(page, "Page")
	nav.SetRoot(other)
	test.Frame(c)
	assert.True(t, page.Visible(), "what was pushed stays on top")
	assert.False(t, other.Visible())
	assert.True(t, old.Visible(), "the old root is given back as it came")
	assert.Same(t, page, nav.Back())
	assert.True(t, other.Visible())
	assert.Nil(t, nav.Back())

	nav.Forward()
	nav.SetRoot(nil)
	test.Frame(c)
	assert.Same(t, page, nav.Back(), "with no root the stack can be empty")
	assert.False(t, page.Visible())

	nav.SetRoot(old)
	test.Frame(c)
	assert.True(t, old.Visible())
	assert.Nil(t, nav.Back())
	assert.Same(t, page, nav.Forward())
	assert.False(t, old.Visible())
}

func TestNavigation_WithoutARoot(t *testing.T) {
	test.NewTempApp(t)
	nav := container.NewNavigationWithTitle(nil, "Empty")
	showing(t, nav)
	page := widget.NewLabel("page")
	nav.PushWithTitle(page, "Page")
	nav.SetTitle("Still empty")
	_, ok := find(nav, func(l *widget.Label) bool { return l.Text() == "Page" })
	assert.True(t, ok, "the page keeps its own title")
	nav.Back()
	assert.NotPanics(t, func() { assert.Same(t, page, nav.Forward()) }, "from an empty stack")
}

// Theme is a method of every widget. Where v1 had a field of that name, it
// answers another question now.
func TestThemeOverride_ContentThemeIsNotTheme(t *testing.T) {
	test.NewTempApp(t)
	outer := bellui.CurrentApp().Settings().Theme()
	inner := test.NewTheme()
	require.NotSame(t, outer, inner)
	l := widget.NewLabel("Inside")
	o := container.NewThemeOverride(l, inner)
	showing(t, o)

	assert.Same(t, inner, o.ContentTheme())
	name := theme.ColorNamePrimary
	v := bellui.CurrentApp().Settings().ThemeVariant()
	assert.Equal(t, outer.Color(name, v), o.Theme().Color(name, v), "Theme is the one around the override")
	assert.NotEqual(t, inner.Color(name, v), o.Theme().Color(name, v))
	assert.Equal(t, inner.Color(name, v), l.Theme().Color(name, v))

	next := widget.NewLabel("Next")
	o.SetContent(next)
	assert.Equal(t, inner.Color(name, v), next.Theme().Color(name, v), "new content takes the theme")
	assert.Equal(t, outer.Color(name, v), l.Theme().Color(name, v), "and what it replaces loses it")
}

type listTheme struct {
	bellui.Theme
	_ []int
}

func TestThemeOverride_AThemeThatCannotBeCompared(t *testing.T) {
	test.NewTempApp(t)
	th := listTheme{Theme: test.NewTheme()}
	o := container.NewThemeOverride(widget.NewLabel("Inside"), th)
	assert.NotPanics(t, func() { o.SetContentTheme(th) })
}
