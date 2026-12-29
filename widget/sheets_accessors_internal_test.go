package widget

import (
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// shownOver is a widget that is shown over a canvas.
type shownOver interface {
	core.Widget
	ShowOn(core.Canvas)
}

// fabMenuAt is a FAB menu with the corner of its FAB.
type fabMenuAt struct{ *FABMenu }

func (f fabMenuAt) ShowOn(c core.Canvas) { f.FABMenu.ShowOn(c, geo.NewPos(280, 240)) }

type openCase[W any] struct {
	name   string
	set    func(W)
	got    func(W) any
	want   any
	unseen bool
}

// checkOpenSetters sets each value on a widget that is open. The canvas then has to
// look as one the widget was opened on with that value, with no Refresh call, and
// setting the value again must not draw. A closed one keeps the value.
func checkOpenSetters[W shownOver](t *testing.T, make func() W, popUp func(W) *PopUp, cases []openCase[W]) {
	t.Helper()
	open := func(t *testing.T, w W) core.Canvas {
		c := emptyCanvas(t)
		w.ShowOn(c)
		t.Cleanup(w.Hide)
		test.Frame(c)
		return c
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			fresh := make()
			tt.set(fresh)
			assert.Equal(t, tt.want, tt.got(fresh), "before it is shown")
			want := open(t, fresh).Capture()

			w := make()
			c := open(t, w)
			before, p := c.Capture(), popUp(w)
			tt.set(w)
			assert.Equal(t, tt.want, tt.got(w))
			test.Frame(c)
			assert.Same(t, p, popUp(w), "it stays open")
			assert.Equal(t, want, c.Capture(), "the change is not shown")
			if !tt.unseen {
				assert.NotEqual(t, before, want, "the case proves nothing: nothing changed")
			}

			refreshed := 0
			last := p.onRefresh
			p.onRefresh = func() {
				refreshed++
				if last != nil {
					last()
				}
			}
			tt.set(w)
			test.Frame(c)
			assert.Zero(t, refreshed, "the same value again draws")
		})
	}
}

func blocks() (small, large core.CanvasObject) {
	return colored(color.NRGBA{R: 200, A: 255}, 40, 30), colored(color.NRGBA{B: 200, A: 255}, 60, 90)
}

func TestBottomSheet_Setters(t *testing.T) {
	test.NewTempApp(t)
	small, large := blocks()
	row, _, _ := sheetRow()
	type W = *BottomSheet
	content := func(w W) any { return w.Content() }
	popUp := func(w W) *PopUp { return w.popUp }
	checkOpenSetters(t, func() W { return NewBottomSheet(small) }, popUp, []openCase[W]{
		{name: "Content", set: func(w W) { w.SetContent(large) }, got: content, want: large},
		{name: "NoContent", set: func(w W) { w.SetContent(nil) }, got: content, want: nil},
		{name: "Modal", set: func(w W) { w.SetModal(true) }, got: func(w W) any { return w.Modal() }, want: true},
	})
	checkOpenSetters(t, func() W { return modalOf(NewBottomSheet(small)) }, popUp, []openCase[W]{
		{name: "modal Content", set: func(w W) { w.SetContent(large) }, got: content, want: large},
		{name: "NotModal", set: func(w W) { w.SetModal(false) }, got: func(w W) any { return w.Modal() }, want: false},
	})
	checkOpenSetters(t, func() W { return NewBottomSheet(row) }, popUp, []openCase[W]{
		{name: "Direction", set: func(w W) { w.SetDirection(bellui.DirectionRTL) }, got: func(w W) any { return w.Direction() }, want: bellui.DirectionRTL},
	})
}

func modalOf[W interface{ SetModal(bool) }](w W) W {
	w.SetModal(true)
	return w
}

func TestSideSheet_Setters(t *testing.T) {
	test.NewTempApp(t)
	small, large := blocks()
	wide := colored(color.Black, 280, 30) // wider than the sheet
	row, _, _ := sheetRow()
	type W = *SideSheet
	content := func(w W) any { return w.Content() }
	popUp := func(w W) *PopUp { return w.popUp }
	checkOpenSetters(t, func() W { return NewSideSheet(small) }, popUp, []openCase[W]{
		{name: "Content", set: func(w W) { w.SetContent(large) }, got: content, want: large},
		{name: "WideContent", set: func(w W) { w.SetContent(wide) }, got: content, want: wide},
		{name: "NoContent", set: func(w W) { w.SetContent(nil) }, got: content, want: nil},
		{name: "Modal", set: func(w W) { w.SetModal(true) }, got: func(w W) any { return w.Modal() }, want: true},
	})
	checkOpenSetters(t, func() W { return modalOf(NewSideSheet(small)) }, popUp, []openCase[W]{
		{name: "modal Content", set: func(w W) { w.SetContent(large) }, got: content, want: large},
		{name: "NotModal", set: func(w W) { w.SetModal(false) }, got: func(w W) any { return w.Modal() }, want: false},
	})
	checkOpenSetters(t, func() W { return NewSideSheet(row) }, popUp, []openCase[W]{
		{name: "Direction", set: func(w W) { w.SetDirection(bellui.DirectionRTL) }, got: func(w W) any { return w.Direction() }, want: bellui.DirectionRTL},
	})
}

func drawerItems(labels ...string) []*NavigationDrawerItem {
	items := make([]*NavigationDrawerItem, len(labels))
	for i, l := range labels {
		items[i] = &NavigationDrawerItem{Label: l, Icon: theme.HomeIcon(), IsDivider: l == "-"}
	}
	return items
}

func TestNavigationDrawer_Setters(t *testing.T) {
	test.NewTempApp(t)
	small, large := blocks()
	tall := colored(color.Black, 300, 400) // larger than the drawer
	other, none := drawerItems("Songs", "-", "Artists"), []*NavigationDrawerItem(nil)
	type W = *NavigationDrawer
	items := func(w W) any { return w.Items() }
	header := func(w W) any { return w.Header() }
	selected := func(w W) any { return w.Selected() }
	modal := func(w W) any { return w.Modal() }
	cases := []openCase[W]{
		{name: "Items", set: func(w W) { w.SetItems(other) }, got: items, want: other},
		{name: "NoItems", set: func(w W) { w.SetItems(nil) }, got: items, want: none},
		{name: "Header", set: func(w W) { w.SetHeader(large) }, got: header, want: large},
		{name: "TallHeader", set: func(w W) { w.SetHeader(tall) }, got: header, want: tall},
		{name: "NoHeader", set: func(w W) { w.SetHeader(nil) }, got: header, want: nil},
		{name: "Selected", set: func(w W) { w.SetSelected(1) }, got: selected, want: 1},
		{name: "SelectedSilently", set: func(w W) { w.SetSelectedSilently(1) }, got: selected, want: 1},
		{name: "NoneSelected", set: func(w W) { w.SetSelected(-1) }, got: selected, want: -1},
		{name: "Side", set: func(w W) { w.SetSide(DrawerSideEnd) }, got: func(w W) any { return w.Side() }, want: DrawerSideEnd},
		{name: "Top", set: func(w W) { w.SetTop(50) }, got: func(w W) any { return w.Top() }, want: float32(50)},
		{name: "Direction", set: func(w W) { w.SetDirection(bellui.DirectionRTL) }, got: func(w W) any { return w.Direction() }, want: bellui.DirectionRTL},
	}
	for name, isModal := range map[string]bool{"modal": true, "standard": false} {
		t.Run(name, func(t *testing.T) {
			checkOpenSetters(t, func() W {
				d := NewNavigationDrawer(drawerItems("Home", "Mail"), nil)
				d.SetHeader(small)
				d.SetModal(isModal)
				return d
			}, func(w W) *PopUp { return w.popUp }, append(slices.Clone(cases),
				openCase[W]{name: "Modal", set: func(w W) { w.SetModal(!isModal) }, got: modal, want: !isModal}))
		})
	}
}

func TestSnackbar_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *Snackbar
	text := func(w W) any { return w.Text() }
	action := func(w W) any { return w.ActionText() }
	long := "A message that is too long for one line at the bottom of this canvas"
	checkOpenSetters(t, func() W { return NewSnackbar("Saved", "Undo", nil) }, func(w W) *PopUp { return w.popUp }, []openCase[W]{
		{name: "Text", set: func(w W) { w.SetText("Saved to the list") }, got: text, want: "Saved to the list"},
		{name: "ShorterText", set: func(w W) { w.SetText("OK") }, got: text, want: "OK"},
		{name: "WrappedText", set: func(w W) { w.SetText(long) }, got: text, want: long},
		{name: "ActionText", set: func(w W) { w.SetActionText("Try it again") }, got: action, want: "Try it again"},
		{name: "NoAction", set: func(w W) { w.SetActionText("") }, got: action, want: ""},
		{name: "BottomInset", set: func(w W) { w.SetBottomInset(40) }, got: func(w W) any { return w.BottomInset() }, want: float32(40)},
		{name: "Duration", set: func(w W) { w.SetDuration(time.Hour) }, got: func(w W) any { return w.Duration() }, want: time.Hour, unseen: true},
	})
}

func TestFABMenu_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = fabMenuAt
	actions := func(labels ...string) (items []*FABMenuItem) {
		for _, l := range labels {
			items = append(items, &FABMenuItem{Label: l, Icon: theme.HomeIcon()})
		}
		return items
	}
	other, one := actions("Add a new song", "Edit", "Share"), actions("Go")
	icon := theme.InfoIcon()
	items := func(w W) any { return w.Items() }
	checkOpenSetters(t, func() W { return W{NewFABMenu(theme.HomeIcon(), actions("Add", "Edit"))} }, func(w W) *PopUp { return w.popUp }, []openCase[W]{
		{name: "Items", set: func(w W) { w.SetItems(other) }, got: items, want: other},
		{name: "FewerItems", set: func(w W) { w.SetItems(one) }, got: items, want: one},
		{name: "NoItems", set: func(w W) { w.SetItems(nil) }, got: items, want: []*FABMenuItem(nil)},
		{name: "Icon", set: func(w W) { w.SetIcon(icon) }, got: func(w W) any { return w.Icon() }, want: icon, unseen: true},
	})
}

// surfaces are the five widgets that are shown over a canvas.
func surfaces() map[string]shownOver {
	return map[string]shownOver{
		"bottom sheet":       NewBottomSheet(NewLabel("a")),
		"modal bottom sheet": modalOf(NewBottomSheet(NewLabel("a"))),
		"side sheet":         NewSideSheet(NewLabel("a")),
		"modal side sheet":   modalOf(NewSideSheet(NewLabel("a"))),
		"drawer":             NewNavigationDrawer(drawerItems("Home"), nil),
		"snackbar":           NewSnackbar("Saved", "Undo", nil),
		"FAB menu":           fabMenuAt{NewFABMenu(nil, []*FABMenuItem{{Label: "Add"}})},
	}
}

// Show is every widget's. Here it is that of a widget shown over a canvas: on the
// last one, and on none before there is one.
func TestShowOn_ShowShowsItAgain(t *testing.T) {
	test.NewTempApp(t)
	for name, w := range surfaces() {
		t.Run(name, func(t *testing.T) {
			assert.NotPanics(t, w.Show)
			assert.False(t, w.Visible(), "before it has a canvas")

			c := emptyCanvas(t)
			w.ShowOn(c)
			t.Cleanup(w.Hide)
			test.Frame(c)
			assert.True(t, w.Visible())
			want := c.Capture()
			w.Show()
			test.Frame(c)
			assert.Len(t, c.Overlays().List(), 1, "it is there once")
			assert.Equal(t, want, c.Capture())

			w.Hide()
			assert.False(t, w.Visible())
			assert.Empty(t, c.Overlays().List())
			w.Show()
			test.Frame(c)
			assert.True(t, w.Visible())
			assert.Equal(t, want, c.Capture(), "it is where it was")
		})
	}
}

func TestShowOn_AnOpenSheetIsNotShownAgain(t *testing.T) {
	test.NewTempApp(t)
	for name, w := range surfaces() {
		if name == "snackbar" { // starts again
			continue
		}
		t.Run(name, func(t *testing.T) {
			c := emptyCanvas(t)
			w.ShowOn(c)
			t.Cleanup(w.Hide)
			p := c.Overlays().Top()
			w.Show()
			assert.Same(t, p, c.Overlays().Top())
		})
	}
}

// Put into a container by mistake, it takes no room and draws nothing there.
func TestShowOn_DrawsNothingInPlace(t *testing.T) {
	test.NewTempApp(t)
	for name, w := range surfaces() {
		t.Run(name, func(t *testing.T) {
			c, white := emptyCanvas(t), colored(color.White, 20, 20)
			c.SetContent(bellui.NewContainer(layout.NewVBoxLayout(), white))
			test.Frame(c)
			want := c.Capture()
			box := bellui.NewContainer(layout.NewVBoxLayout(), white, w)
			c.SetContent(box)
			test.Frame(c)
			assert.Equal(t, want, c.Capture())
			w.ShowOn(emptyCanvas(t))
			t.Cleanup(w.Hide)
			box.Refresh()
			test.Frame(c)
			assert.Equal(t, want, c.Capture(), "while it is open elsewhere")
			assert.True(t, w.MinSize().IsZero())
		})
	}
}

// swapped is a theme with other colors, and otherwise the same.
type swapped struct{ bellui.Theme }

func (s swapped) Color(n bellui.ThemeColorName, v bellui.ThemeVariant) color.Color {
	r, g, b, a := s.Theme.Color(n, v).RGBA()
	return color.NRGBA64{R: uint16(b), G: uint16(r / 2), B: uint16(g), A: uint16(a)}
}

func TestShowOn_FollowsTheTheme(t *testing.T) {
	for name := range surfaces() {
		t.Run(name, func(t *testing.T) {
			a := test.NewTempApp(t)
			w := surfaces()[name]
			c := emptyCanvas(t)
			w.ShowOn(c)
			t.Cleanup(w.Hide)
			test.Frame(c)
			before := c.Capture()
			a.Settings().SetTheme(swapped{a.Settings().Theme()})
			c.Overlays().Top().Refresh()
			test.Frame(c)
			got := c.Capture()
			assert.NotEqual(t, before, got)

			fresh := surfaces()[name]
			c = emptyCanvas(t)
			fresh.ShowOn(c)
			t.Cleanup(fresh.Hide)
			test.Frame(c)
			assert.Equal(t, c.Capture(), got)
		})
	}
}

// Content that grew ran out of the bottom of the canvas. The canvas of a real window
// lays the pop-up out then, and doesn't refresh it. The test driver does neither.
func TestBottomSheet_GrowsUpWithItsContent(t *testing.T) {
	test.NewTempApp(t)
	for name, again := range map[string]func(*PopUp){
		"laid out":  func(p *PopUp) { cache.Renderer(p).Layout(p.Size()) },
		"refreshed": func(p *PopUp) { p.Refresh() },
	} {
		for _, modal := range []bool{false, true} {
			t.Run(name, func(t *testing.T) {
				c := emptyCanvas(t)
				label := NewLabel("one")
				s := NewBottomSheet(label)
				s.SetModal(modal)
				s.ShowOn(c)
				test.Frame(c)
				before := s.popUp.drawnPos.Y
				label.SetText("one\ntwo\nthree")
				test.Frame(c)
				again(s.popUp)
				test.Frame(c)
				assert.Less(t, s.popUp.drawnPos.Y, before)
				assert.Equal(t, c.Size().Height, s.popUp.drawnPos.Y+s.popUp.drawnSize.Height)
				s.Hide()
			})
		}
	}
}

// Modal is changed on the pop-up that is there, so what was opened over the sheet,
// and the focus in it, stay.
func TestShowOn_SetModalKeepsWhatIsOver(t *testing.T) {
	test.NewTempApp(t)
	entry := NewEntry()
	for name, w := range map[string]interface {
		shownOver
		SetModal(bool)
		Modal() bool
	}{"bottom": NewBottomSheet(entry), "side": NewSideSheet(entry), "drawer": NewNavigationDrawer(nil, nil)} {
		t.Run(name, func(t *testing.T) {
			if d, ok := w.(*NavigationDrawer); ok {
				d.SetHeader(entry)
			}
			c := emptyCanvas(t)
			w.SetModal(false)
			w.ShowOn(c)
			t.Cleanup(w.Hide)
			c.Focus(entry)
			sheet := c.Overlays().Top().(*PopUp)
			over := NewPopUp(NewLabel("over"), c)
			over.Show()
			for range 2 {
				w.SetModal(!w.Modal())
				test.Frame(c)
				assert.Equal(t, []core.CanvasObject{sheet, over}, c.Overlays().List())
				assert.Equal(t, w.Modal(), sheet.AccessibleRole() == core.RoleDialog)
			}
			over.Hide()
			assert.Equal(t, entry, c.Focused())

			// A tap on the scrim closes a drawer always, and a sheet that is not modal.
			w.SetModal(true)
			test.Frame(c)
			sheet.Tapped(&event.PointEvent{Position: geo.NewPos(299, 1)})
			if name != "side" { // that corner is the side sheet's
				assert.Equal(t, name != "drawer", w.Visible(), "modal")
			}
		})
	}
}

func TestNavigationDrawer_Events(t *testing.T) {
	test.NewTempApp(t)
	c := emptyCanvas(t)
	d := NewNavigationDrawer(drawerItems("Home", "-", "Mail"), nil)
	var heard []any
	assert.Nil(t, d.OnChanged())
	assert.Nil(t, d.OnOpenChanged())
	removeA := d.AddChangedListener(func(i int) { heard = append(heard, "a", i) })
	removeB := d.AddOpenChangedListener(func(open bool) { heard = append(heard, "b", open) })
	d.SetOnChanged(func(i int) { heard = append(heard, "changed", i) })
	d.SetOnOpenChanged(func(open bool) { heard = append(heard, "open", open) })
	assert.NotNil(t, d.OnChanged())
	assert.NotNil(t, d.OnOpenChanged())

	expect := func(what string, want ...any) {
		t.Helper()
		assert.Equal(t, want, heard, what)
		heard = nil
	}
	d.ShowOn(c)
	expect("shown", "open", true, "b", true)
	d.SetSelected(2)
	expect("from code", "changed", 2, "a", 2)
	assert.True(t, d.IsOpen(), "it stays open")
	d.SetSelected(2)
	d.SetSelectedSilently(0)
	expect("nothing to tell")
	test.Tap(d.rows[0])
	expect("a tap, on the selected one too", "changed", 0, "a", 0, "open", false, "b", false)
	d.ShowOn(c)
	heard = nil
	test.Tap(d.rows[1])
	assert.Equal(t, 2, d.Selected())
	expect("a tap", "changed", 2, "a", 2, "open", false, "b", false)

	removeA()
	removeB()
	d.SetOnChanged(nil)
	d.SetOnOpenChanged(nil)
	d.ShowOn(c)
	test.Tap(d.rows[0])
	expect("nobody listens")
}

// The rest of the drawer stays when a part of it changes.
func TestNavigationDrawer_KeepsItsHeader(t *testing.T) {
	test.NewTempApp(t)
	c := emptyCanvas(t)
	d := NewNavigationDrawer(drawerItems("Home"), nil)
	entry := NewEntry()
	d.SetHeader(entry)
	d.ShowOn(c)
	t.Cleanup(d.Hide)
	c.Focus(entry)
	box := d.headerBox
	d.SetItems(drawerItems("a", "b"))
	test.Frame(c)
	assert.Same(t, box, d.headerBox)
	assert.Equal(t, entry, c.Focused())
	assert.Len(t, d.rows, 2)
}

func TestNavigationDrawer_ASetHeaderIsDisabledWithIt(t *testing.T) {
	test.NewTempApp(t)
	first, second := NewButton("a", nil), NewButton("b", nil)
	for _, open := range []bool{false, true} {
		d := NewNavigationDrawer(drawerItems("Home"), nil)
		if open {
			d.ShowOn(emptyCanvas(t))
			t.Cleanup(d.Hide)
		}
		d.SetHeader(first)
		d.Disable()
		assert.True(t, first.Disabled())
		d.SetHeader(second)
		assert.False(t, first.Disabled(), "one that left")
		assert.True(t, second.Disabled())
		d.SetItems(drawerItems("x", "y"))
		for _, row := range d.rows {
			assert.True(t, row.Disabled())
		}
		d.SetHeader(nil)
		assert.False(t, second.Disabled())
	}
}

// An item is the app's: it changes one in place and calls Refresh.
func TestRefresh_AfterAnItemChanged(t *testing.T) {
	test.NewTempApp(t)
	drawer := drawerItems("Home", "Mail")
	actions := []*FABMenuItem{{Label: "Add"}}
	for name, tt := range map[string]struct {
		w      shownOver
		change func()
	}{
		"drawer":   {NewNavigationDrawer(drawer, nil), func() { drawer[0].Label, drawer[0].Icon = "House", theme.InfoIcon() }},
		"divider":  {NewNavigationDrawer(drawer, nil), func() { drawer[1].IsDivider = true }},
		"no icon":  {NewNavigationDrawer(drawer, nil), func() { drawer[0].Icon = nil }},
		"FAB menu": {fabMenuAt{NewFABMenu(nil, actions)}, func() { actions[0].Label = "Add a new one" }},
	} {
		t.Run(name, func(t *testing.T) {
			c := emptyCanvas(t)
			tt.w.ShowOn(c)
			t.Cleanup(tt.w.Hide)
			test.Frame(c)
			before := c.Capture()
			tt.change()
			tt.w.Refresh()
			test.Frame(c)
			got := c.Capture()
			assert.NotEqual(t, before, got)
			tt.w.Hide()
			tt.w.Show()
			test.Frame(c)
			assert.Equal(t, c.Capture(), got)
		})
	}
}

func TestLists_AreCopied(t *testing.T) {
	test.NewTempApp(t)
	a, b := drawerItems("a"), drawerItems("b")
	d := NewNavigationDrawer(a, nil)
	first := a[0]
	a[0] = b[0]
	assert.Same(t, first, d.Items()[0])
	d.Items()[0] = b[0]
	assert.Same(t, first, d.Items()[0])
	d.SetItems(b)
	given := b[0]
	b[0] = first
	assert.Same(t, given, d.Items()[0])

	x, y := &FABMenuItem{Label: "x"}, &FABMenuItem{Label: "y"}
	items := []*FABMenuItem{x}
	f := NewFABMenu(nil, items)
	items[0] = y
	assert.Same(t, x, f.Items()[0])
	f.Items()[0] = y
	assert.Same(t, x, f.Items()[0])
	f.SetItems(items)
	items[0] = x
	assert.Same(t, y, f.Items()[0])
}

// A menu the user closed by a tap beside it was still open to IsOpen, and Toggle
// had to be called twice.
func TestFABMenu_IsClosedByATapBeside(t *testing.T) {
	test.NewTempApp(t)
	c := emptyCanvas(t)
	pos := geo.NewPos(280, 240)
	f := NewFABMenu(nil, []*FABMenuItem{{Label: "Add"}})
	f.Toggle(c, pos)
	assert.True(t, f.IsOpen())
	f.popUp.Tapped(&event.PointEvent{Position: geo.NewPos(1, 1)})
	assert.False(t, f.IsOpen())
	f.Toggle(c, pos)
	assert.True(t, f.IsOpen())
	f.Toggle(c, pos)
	assert.False(t, f.IsOpen())
}

func TestFABMenu_ActionOfASetItem(t *testing.T) {
	test.NewTempApp(t)
	f := NewFABMenu(nil, nil)
	f.ShowOn(emptyCanvas(t), geo.NewPos(280, 240))
	tapped := false
	f.SetItems([]*FABMenuItem{{Label: "none"}, {Label: "Add", OnTapped: func() { tapped = !f.IsOpen() }}})
	test.Tap(f.box.Objects()[1].(*FAB))
	assert.True(t, tapped, "the menu is closed first")
}

func TestSnackbar_ActionEvent(t *testing.T) {
	test.NewTempApp(t)
	c := emptyCanvas(t)
	s := NewSnackbar("Deleted", "Undo", nil)
	assert.Nil(t, s.OnAction())
	heard := make(chan string, 10)
	press := func(want ...string) {
		t.Helper()
		s.ShowOn(c)
		test.Tap(findButtonIn(s.popUp.content))
		assert.False(t, s.Visible())
		for _, w := range want {
			select {
			case got := <-heard:
				assert.Equal(t, w, got)
			case <-time.After(5 * time.Second):
				t.Fatal("not told: ", w)
			}
		}
	}
	remove := s.AddActionListener(func() { heard <- "a" })
	press("a")
	s.AddActionListener(func() { heard <- "b" })
	s.SetOnAction(func() { heard <- "handler" })
	assert.NotNil(t, s.OnAction())
	press("handler", "a", "b")
	remove()
	s.SetOnAction(nil)
	press("b")
	assert.Empty(t, heard)
}

func TestSnackbar_SetDurationWhileShowing(t *testing.T) {
	test.NewTempApp(t)
	s := NewSnackbar("a", "", nil)
	s.SetDuration(time.Hour)
	s.ShowOn(emptyCanvas(t))
	before := s.timer
	s.SetDuration(2 * time.Hour)
	assert.False(t, before.Stop(), "the timer for the old duration still runs")
	s.SetDuration(0) // the default
	time.Sleep(60 * time.Millisecond)
	assert.True(t, s.Visible())

	s.shownAt = time.Now().Add(-time.Minute)
	s.SetDuration(time.Minute + 20*time.Millisecond) // counted from when it was shown
	assert.Eventually(t, func() bool {
		gone := false // the timer hides it on a goroutine of its own here
		bellui.DoAndWait(func() { gone = !s.Visible() })
		return gone
	}, 5*time.Second, 5*time.Millisecond)
}

func TestSnackbar_AnOldTimerLeavesTheNewOne(t *testing.T) {
	test.NewTempApp(t)
	s := NewSnackbar("a", "", nil)
	s.ShowOn(emptyCanvas(t))
	old := s.showing()
	s.Show()
	assert.NotSame(t, old, s.showing(), "one that shows starts again")
	s.timeOver(old)
	assert.True(t, s.Visible())
	s.timeOver(s.showing())
	assert.False(t, s.Visible())
}

// The message kept the width it had on the canvas it was shown on, and ran under the
// action button and out of the snackbar on a narrower one.
func TestSnackbar_WrapsAgainOnANarrowerCanvas(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, canvas.NewRectangle(color.White))
	w.Resize(geo.NewSize(700, 300))
	s := NewSnackbar("A message that fits on one line of a wide canvas", "Undo", nil)
	s.ShowOn(w.Canvas())
	t.Cleanup(s.Hide)
	test.Frame(w.Canvas())
	w.Resize(geo.NewSize(260, 300))
	test.Frame(w.Canvas())
	right := s.msg.text.Position().X + s.msg.text.Size().Width - s.msg.outset
	assert.LessOrEqual(t, right, s.msg.action.Position().X)
	assert.LessOrEqual(t, s.popUp.drawnPos.X+s.box.Size().Width, w.Canvas().Size().Width)
	assert.InDelta(t, 300, s.popUp.drawnPos.Y+s.box.Size().Height+s.msg.pad*2, 0.5, "at the bottom, higher than before")
}

// A slide in under way goes on when the change leaves the place alone, and ends at
// the new place when it doesn't.
func TestShowOn_SettersWhileSlidingIn(t *testing.T) {
	a := test.NewTempApp(t)
	drv := &carouselAnimDriver{Driver: a.Driver()}
	bellui.SetCurrentApp(&carouselAnimApp{App: a, drv: drv})
	t.Cleanup(func() { bellui.SetCurrentApp(a) })
	small, large := blocks()

	sheet := NewBottomSheet(small)
	drawer := NewNavigationDrawer(drawerItems("Home"), nil)
	snackbar := NewSnackbar("Saved", "", nil)
	for name, tt := range map[string]struct {
		w      shownOver
		popUp  func() *PopUp
		slide  func() *bellui.Animation
		stays  func()
		change func()
	}{
		"sheet":    {sheet, func() *PopUp { return sheet.popUp }, func() *bellui.Animation { return sheet.slide }, sheet.Refresh, func() { sheet.SetContent(large) }},
		"drawer":   {drawer, func() *PopUp { return drawer.popUp }, func() *bellui.Animation { return drawer.slide }, func() { drawer.SetItems(drawerItems("a", "b")) }, func() { drawer.SetSide(DrawerSideEnd) }},
		"snackbar": {snackbar, func() *PopUp { return snackbar.popUp }, func() *bellui.Animation { return snackbar.slide }, snackbar.Refresh, func() { snackbar.SetBottomInset(30) }},
	} {
		t.Run(name, func(t *testing.T) {
			c := emptyCanvas(t)
			t.Cleanup(tt.w.Hide) // a snackbar's timer would run into a later test
			tt.w.ShowOn(c)
			slide := tt.slide()
			require.NotNil(t, slide)
			slide.Tick(0.5)
			at := tt.popUp().innerPos
			tt.stays()
			test.Frame(c)
			assert.Same(t, slide, tt.slide())
			assert.Equal(t, at, tt.popUp().innerPos)
			tt.change()
			test.Frame(c)
			assert.Nil(t, tt.slide())
			got := tt.popUp().innerPos
			assert.NotEqual(t, at, got)
			tt.w.ShowOn(c)
			tt.slide().Tick(1)
			assert.Equal(t, tt.popUp().innerPos, got)
		})
	}
}

// A place that is taken again was taken for one it never left.
func TestShowOn_MovesThereAndBack(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, canvas.NewRectangle(color.White))
	w.Resize(geo.NewSize(700, 300))
	sheet := NewBottomSheet(NewLabel("a")) // as wide as a sheet gets, so its size stays
	sheet.ShowOn(w.Canvas())
	t.Cleanup(sheet.Hide)
	snackbar := NewSnackbar("a", "", nil)
	snackbar.ShowOn(w.Canvas())
	t.Cleanup(snackbar.Hide)
	test.Frame(w.Canvas())
	sheetAt, snackbarAt := sheet.popUp.drawnPos, snackbar.popUp.drawnPos
	w.Resize(geo.NewSize(900, 300))
	snackbar.SetBottomInset(30)
	test.Frame(w.Canvas())
	assert.NotEqual(t, sheetAt, sheet.popUp.drawnPos)
	assert.NotEqual(t, snackbarAt, snackbar.popUp.drawnPos)
	w.Resize(geo.NewSize(700, 300))
	snackbar.SetBottomInset(0)
	test.Frame(w.Canvas())
	assert.Equal(t, sheetAt, sheet.popUp.drawnPos)
	assert.Equal(t, snackbarAt, snackbar.popUp.drawnPos)
}

// One that fades out is closed already, and stays where it is.
func TestShowOn_WhileItFadesOut(t *testing.T) {
	a := test.NewTempApp(t)
	bellui.SetCurrentApp(&carouselAnimApp{App: a, drv: &carouselAnimDriver{Driver: a.Driver()}})
	t.Cleanup(func() { bellui.SetCurrentApp(a) })
	c := emptyCanvas(t)
	sheet := NewBottomSheet(NewLabel("a"))
	sheet.ShowInPlace(c)
	p := sheet.popUp
	p.Tapped(&event.PointEvent{Position: geo.NewPos(1, 1)})
	require.True(t, p.isHiding)
	assert.False(t, sheet.Visible())

	snackbar := NewSnackbar("a", "", nil)
	snackbar.ShowOn(c)
	p = snackbar.popUp
	snackbar.slide.Tick(1)
	at := p.innerPos
	snackbar.Hide()
	snackbar.SetBottomInset(40)
	p.Refresh()
	test.Frame(c)
	assert.Equal(t, at, p.innerPos)
}

func TestSnackbar_ActionIsTheOneAtThePress(t *testing.T) {
	test.NewTempApp(t)
	heard := make(chan string, 2)
	s := NewSnackbar("Deleted", "Undo", func() { heard <- "at the press" })
	s.ShowOn(emptyCanvas(t))
	button := findButtonIn(s.popUp.content)
	bellui.DoAndWait(func() {
		test.Tap(button)
		s.SetOnAction(func() { heard <- "later" })
	})
	select {
	case got := <-heard:
		assert.Equal(t, "at the press", got)
	case <-time.After(5 * time.Second):
		t.Fatal("not told")
	}
}

// oneColor is a theme in which only one role is red.
type oneColor struct {
	bellui.Theme
	red bellui.ThemeColorName
}

func (o oneColor) Color(n bellui.ThemeColorName, _ bellui.ThemeVariant) color.Color {
	if n == o.red {
		return color.NRGBA{R: 255, A: 255}
	}
	return color.Black
}

func TestShowOn_Background(t *testing.T) {
	a := test.NewTempApp(t)
	red := color.NRGBA{R: 255, A: 255}
	for name, w := range surfaces() {
		role := map[string]bellui.ThemeColorName{"snackbar": theme.ColorNameInverseSurface, "FAB menu": theme.ColorNameSurface}[name]
		if role == "" {
			role = theme.ColorNameSurfaceContainerLow
		}
		c := emptyCanvas(t)
		w.ShowOn(c)
		assert.Equal(t, red, c.Overlays().Top().(*PopUp).background(oneColor{a.Settings().Theme(), role}, theme.VariantLight), name)
		w.Hide()
	}
}

func TestToolbarActions_Accessors(t *testing.T) {
	test.NewTempApp(t)
	home, info := theme.HomeIcon(), theme.InfoIcon()
	var heard []any
	a := NewToolbarAction(home, nil)
	two := NewTwoStateToolbarAction(home, info, nil)
	bar := NewToolbar(a, two)
	w := test.NewTempWindow(t, bar)
	test.Frame(w.Canvas())
	button := a.ToolbarObject().(*Button)
	assert.Equal(t, LowImportance, button.Importance())

	assert.Equal(t, home, a.Icon())
	before := w.Canvas().Capture()
	a.SetIcon(info)
	assert.Equal(t, info, a.Icon())
	test.Frame(w.Canvas())
	assert.NotEqual(t, before, w.Canvas().Capture(), "shown with no refresh of the toolbar")
	assert.Equal(t, info, button.Icon())

	assert.Nil(t, a.OnActivated())
	remove := a.AddActivatedListener(func() { heard = append(heard, "a") })
	a.SetOnActivated(func() { heard = append(heard, "handler") })
	assert.NotNil(t, a.OnActivated())
	test.Tap(button)
	assert.Equal(t, []any{"handler", "a"}, heard, "with no refresh of the toolbar")
	heard = nil
	remove()
	a.SetOnActivated(nil)
	test.Tap(button)
	assert.Empty(t, heard)

	assert.Equal(t, home, two.OffIcon())
	assert.Equal(t, info, two.OnIcon())
	button = two.ToolbarObject().(*Button)
	assert.Equal(t, LowImportance, button.Importance())
	two.SetOffIcon(theme.SearchIcon())
	assert.Equal(t, theme.SearchIcon(), two.OffIcon())
	assert.Equal(t, theme.SearchIcon(), button.Icon())
	two.SetOnIcon(home)
	assert.Equal(t, home, two.OnIcon())
	assert.Nil(t, two.OnActivated())
	remove = two.AddActivatedListener(func(on bool) { heard = append(heard, "a", on) })
	two.SetOnActivated(func(on bool) { heard = append(heard, "handler", on) })
	assert.NotNil(t, two.OnActivated())
	test.Tap(button)
	assert.Equal(t, home, button.Icon())
	two.SetOn(true)
	two.SetOn(false)
	assert.Equal(t, []any{"handler", true, "a", true, "handler", false, "a", false}, heard)
	remove()
}

// The canvas forgets the direction when the sheet closes, and a set one is applied
// to what is open.
func TestShowOn_SetDirectionAndBack(t *testing.T) {
	test.NewTempApp(t)
	content, _, label := sheetRow()
	s := NewBottomSheet(content)
	s.ShowOn(emptyCanvas(t))
	t.Cleanup(s.Hide)
	s.SetDirection(bellui.DirectionRTL)
	assert.Equal(t, bellui.DirectionRTL, driver.ResolvedDirectionOf(label))
	s.SetDirection(bellui.DirectionAuto)
	assert.Equal(t, bellui.DirectionLTR, driver.ResolvedDirectionOf(label))
}
