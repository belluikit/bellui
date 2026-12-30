package widget

import (
	"image/color"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

func emptyCanvas(t *testing.T) core.Canvas {
	t.Helper()
	w := test.NewTempWindow(t, canvas.NewRectangle(color.White))
	w.Resize(geo.NewSize(300, 260))
	test.Frame(w.Canvas())
	return w.Canvas()
}

func colored(c color.Color, w, h float32) core.CanvasObject {
	r := canvas.NewRectangle(c)
	r.SetMinSize(geo.NewSize(w, h))
	return r
}

func TestPopUp_SetContent(t *testing.T) {
	test.NewTempApp(t)
	blue := color.NRGBA{B: 200, A: 255}
	sized := colored(blue, 40, 40)
	at := geo.NewPos(60, 60) // well inside, so that nothing moves it
	for name, make := range map[string]func(core.CanvasObject, core.Canvas) *PopUp{"pop-up": NewPopUp, "modal": NewModalPopUp} {
		for size, other := range map[string]core.CanvasObject{
			"larger": colored(blue, 90, 70), "smaller": colored(blue, 10, 12), "same size": sized, "none": nil,
		} {
			t.Run(name+" "+size, func(t *testing.T) {
				c := emptyCanvas(t)
				fresh := make(other, c)
				fresh.ShowAtPosition(at)
				test.Frame(c)
				want := c.Capture()
				fresh.removeNow()
				sized.Resize(sized.MinSize()) // so its size alone doesn't show that it needs a place
				sized.Move(geo.NewPos(0, 0))

				p := make(colored(color.Black, 40, 40), c)
				assert.Equal(t, c, p.Canvas())
				p.ShowAtPosition(at)
				test.Frame(c)
				assert.NotEqual(t, want, c.Capture())
				p.SetContent(other)
				assert.Equal(t, other, p.Content())
				test.Frame(c)
				assert.Equal(t, want, c.Capture())
			})
		}
	}
}

// Each shows on an open pop-up as on one that was given it before it opened, and the
// same value again draws nothing.
func TestPopUp_SettersWhileOpen(t *testing.T) {
	test.NewTempApp(t)
	content, other := blocks()
	sets := map[string]func(*PopUp){
		"content":    func(p *PopUp) { p.SetContent(other) },
		"size share": func(p *PopUp) { p.SetSizeShare(geo.NewSize(0.5, 0.6)) },
		"max size":   func(p *PopUp) { p.SetMaxSize(geo.NewSize(80, 70)) },
		"not padded": func(p *PopUp) { p.SetPadded(false) },
	}
	for kind, make := range map[string]func(core.CanvasObject, core.Canvas) *PopUp{"pop-up": NewPopUp, "modal": NewModalPopUp} {
		for name, set := range sets {
			t.Run(kind+" "+name, func(t *testing.T) {
				open := func(set func(*PopUp)) (*PopUp, core.Canvas) {
					c := emptyCanvas(t)
					p := make(content, c)
					p.Resize(geo.NewSize(120, 110))
					set(p)
					p.ShowAtPosition(geo.NewPos(60, 60))
					t.Cleanup(p.Hide)
					test.Frame(c)
					return p, c
				}
				_, c := open(set)
				want := c.Capture()

				p, c := open(func(*PopUp) {})
				before := c.Capture()
				assert.NotEqual(t, before, want, "the case proves nothing: nothing changed")
				set(p)
				test.Frame(c)
				assert.Equal(t, want, c.Capture(), "the change is not shown")

				drawn := 0
				p.onRefresh = func() { drawn++ }
				set(p)
				test.Frame(c)
				assert.Zero(t, drawn, "the same value again draws")
				p.Refresh()
				test.Frame(c)
				assert.NotZero(t, drawn, "a draw is counted")
			})
		}
	}
	p := NewPopUp(content, emptyCanvas(t))
	p.SetPadded(false)
	p.SetPadded(true)
	assert.False(t, p.noPadding)
}

func TestPopUp_DismissedEvent(t *testing.T) {
	test.NewTempApp(t)
	c := emptyCanvas(t)
	p := NewPopUp(NewLabel("a"), c)
	var heard []string
	say := func(s string) func() { return func() { heard = append(heard, s) } }
	assert.Nil(t, p.OnDismissed())
	remove := p.AddDismissedListener(say("a"))
	p.AddDismissedListener(say("b"))

	p.Show()
	assert.True(t, p.DismissOnEscape())
	assert.False(t, p.Visible(), "a listener leaves the hiding to the pop-up")
	assert.Equal(t, []string{"a", "b"}, heard)

	heard = nil
	p.SetOnDismissed(say("handler"))
	assert.NotNil(t, p.OnDismissed())
	p.Show()
	assert.True(t, p.DismissOnEscape())
	assert.True(t, p.Visible())
	assert.Equal(t, []string{"handler", "a", "b"}, heard)

	heard = nil
	remove()
	p.SetOnDismissed(nil)
	p.DismissOnEscape()
	assert.False(t, p.Visible())
	assert.Equal(t, []string{"b"}, heard)

	heard = nil
	p.Show()
	p.Hide()
	assert.Empty(t, heard, "hidden from code")
}

func menuWithSubmenu() *bellui.Menu {
	more := bellui.NewMenuItem("More", nil)
	more.ChildMenu = bellui.NewMenu("", bellui.NewMenuItem("Deep", func() {}))
	return bellui.NewMenu("", bellui.NewMenuItem("One", func() {}), more)
}

func TestMenu_IsDismissedOnce(t *testing.T) {
	test.NewTempApp(t)
	for name, dismiss := range map[string]func(*PopUpMenu){
		"from the menu":  func(m *PopUpMenu) { m.Dismiss() },
		"from a submenu": func(m *PopUpMenu) { m.TriggerLast() },
	} {
		t.Run(name, func(t *testing.T) {
			c := emptyCanvas(t)
			m := NewPopUpMenu(menuWithSubmenu(), c)
			m.Show()
			m.ActivatePrevious()
			require.True(t, m.ActivateLastSubmenu())
			sub := m.activeItem.Child()
			assert.Nil(t, sub.OnDismiss(), "the app set none")
			told, subTold := 0, 0
			m.SetOnDismiss(func() {
				told++
				assert.False(t, m.Visible(), "hidden before the handler")
			})
			sub.SetOnDismiss(func() { subTold++ })
			dismiss(m)
			assert.Equal(t, 1, told)
			assert.Equal(t, 1, subTold)
			assert.False(t, m.Visible())
			assert.False(t, sub.Visible())
			assert.Empty(t, c.Overlays().List())

			m.Show()
			m.Dismiss()
			assert.Equal(t, 2, told, "and again the next time")
		})
	}
}

func TestPopUpMenu_HidesWithAHandler(t *testing.T) {
	test.NewTempApp(t)
	m := NewPopUpMenu(menuWithSubmenu(), emptyCanvas(t))
	assert.Nil(t, m.OnDismiss())
	m.Show()
	m.SetOnDismiss(func() {})
	m.Dismiss()
	assert.False(t, m.Visible())
	m.Show()
	m.SetOnDismiss(nil)
	m.Dismiss()
	assert.False(t, m.Visible())
}

func TestPopUpMenu_SetItemsWhileOpen(t *testing.T) {
	test.NewTempApp(t)
	for name, menu := range map[string]*bellui.Menu{
		"more": bellui.NewMenu("", bellui.NewMenuItem("A longer label than before", nil), bellui.NewMenuItem("b", nil), bellui.NewMenuItem("c", nil)),
		"one":  bellui.NewMenu("", bellui.NewMenuItem("One", nil)),
	} {
		t.Run(name, func(t *testing.T) {
			c := emptyCanvas(t)
			fresh := NewPopUpMenu(menu, c)
			m := NewPopUpMenu(menuWithSubmenu(), c)
			m.ShowAtPosition(geo.NewPos(20, 20))
			m.ActivatePrevious()
			require.True(t, m.ActivateLastSubmenu())
			sub := m.activeItem.Child()
			test.Frame(c)

			m.SetItems(fresh.Items())
			assert.Nil(t, m.activeItem)
			assert.False(t, sub.Visible())
			test.Frame(c)
			assert.Equal(t, fresh.MinSize().Height, m.Size().Height)
			assert.GreaterOrEqual(t, m.Size().Width, fresh.MinSize().Width)
			for _, i := range m.items {
				assert.False(t, i.Size().IsZero())
			}
		})
	}
}

// The menu keeps its size, so only a refresh lays out what is new.
func TestPopUpMenu_SetItemsOfTheSameSize(t *testing.T) {
	test.NewTempApp(t)
	c := emptyCanvas(t)
	m := NewPopUpMenu(menuWithSubmenu(), c)
	m.ShowAtPosition(geo.NewPos(20, 20))
	test.Frame(c)
	size, want := m.Size(), c.Capture()

	m.SetItems(NewMenu(menuWithSubmenu()).Items())
	test.Frame(c)
	assert.Equal(t, size, m.Size())
	assert.Equal(t, want, c.Capture())

	m.ActivatePrevious()
	require.True(t, m.ActivateLastSubmenu())
	test.Frame(c)
	sub := m.activeItem.Child()
	assert.Equal(t, c, bellui.CurrentApp().Driver().CanvasForObject(sub), "the submenu of a new item is shown")
}

// The holder is no larger than before, so only a refresh lays out what is new.
func TestNewContentIsLaidOutWithoutAResize(t *testing.T) {
	test.NewTempApp(t)
	cm, tt := NewContextMenu(NewLabel("a")), NewTooltip(NewLabel("a"), "tip")
	w := test.NewTempWindow(t, bellui.NewContainer(layout.NewGridLayoutWithRows(2), cm, tt))
	w.Resize(geo.NewSize(300, 200))
	test.Frame(w.Canvas())
	a, b := NewLabel("b"), NewLabel("b")
	cm.SetContent(a)
	tt.SetContent(b)
	test.Frame(w.Canvas())
	assert.Equal(t, cm.Size(), a.Size())
	assert.Equal(t, tt.Size(), b.Size())
}

func TestMenu_SetItemsKeepsTheActiveOne(t *testing.T) {
	test.NewTempApp(t)
	m := NewMenu(menuWithSubmenu())
	test.NewTempWindow(t, m)
	m.ActivateNext()
	active := m.activeItem
	m.SetItems(m.Items()[:1])
	assert.Equal(t, active, m.activeItem)
	checked := bellui.NewMenuItem("c", nil)
	checked.Checked = true
	m.SetItems(append(m.Items(), newMenuItem(checked, m)))
	assert.True(t, m.containsCheck)
}

func TestContextMenu_ShowsWhatWasSetLast(t *testing.T) {
	test.NewTempApp(t)
	cm := NewContextMenu(NewLabel("a"))
	w := test.NewTempWindow(t, cm)
	w.Resize(geo.NewSize(200, 200))
	test.Frame(w.Canvas())
	shown := func() string {
		cm.popUp = nil
		cm.TappedSecondary(&event.PointEvent{Position: geo.NewPos(5, 5)})
		if cm.popUp == nil {
			return ""
		}
		defer cm.popUp.Hide()
		return cm.popUp.items[0].(*menuItem).Item.Label
	}
	assert.Empty(t, shown())
	cm.SetItems([]*bellui.MenuItem{bellui.NewMenuItem("item", nil)})
	assert.Equal(t, "item", shown())
	cm.SetMenu(bellui.NewMenu("", bellui.NewMenuItem("menu", nil)))
	assert.Equal(t, "menu", shown())
	cm.SetMenu(nil)
	assert.Equal(t, "item", shown())
}

func TestTooltip_SetTextWhileShowing(t *testing.T) {
	test.NewTempApp(t)
	tt := NewTooltip(NewLabel("a"), "before")
	w := test.NewTempWindow(t, tt)
	w.Resize(geo.NewSize(200, 200))
	c := w.Canvas()
	test.Frame(c)
	text := func() string {
		require.Len(t, c.Overlays().List(), 1)
		return tt.tip.content.(*bellui.Container).Objects()[1].(*RichText).String()
	}
	tt.SetText("still hidden")
	assert.Empty(t, c.Overlays().List())
	tt.showPopUp()
	assert.Equal(t, "still hidden", text())
	tt.SetText("after")
	assert.Equal(t, "after", text())
	tt.SetText("")
	assert.Empty(t, c.Overlays().List())
}

func TestToast_Setters(t *testing.T) {
	test.NewTempApp(t)
	look := func(c core.Canvas, change func(*Toast)) (*Toast, any) {
		toast := newToast("Saved", MediumImportance, c)
		change(toast)
		toast.Show()
		t.Cleanup(toast.Dismiss)
		test.Frame(c)
		return toast, c.Capture()
	}
	for name, set := range map[string]func(*Toast){
		"longer":     func(toast *Toast) { toast.SetText("Saved to the list of songs") },
		"shorter":    func(toast *Toast) { toast.SetText("OK") },
		"importance": func(toast *Toast) { toast.SetImportance(DangerImportance) },
	} {
		t.Run(name, func(t *testing.T) {
			_, want := look(emptyCanvas(t), set)
			c := emptyCanvas(t)
			toast, before := look(c, func(*Toast) {})
			assert.NotEqual(t, want, before)
			set(toast)
			test.Frame(c)
			assert.Equal(t, want, c.Capture())
		})
	}
	toast := newToast("a", MediumImportance, nil)
	toast.SetText("b")
	toast.SetImportance(SuccessImportance)
	toast.SetDuration(time.Minute)
	toast.SetDirection(bellui.DirectionRTL)
	assert.Equal(t, "b", toast.Text())
	assert.Equal(t, SuccessImportance, toast.Importance())
	assert.Equal(t, time.Minute, toast.Duration())
	assert.Equal(t, bellui.DirectionRTL, toast.Direction())
}

func TestToast_SameValueDrawsNothing(t *testing.T) {
	test.NewTempApp(t)
	c := emptyCanvas(t)
	toast := newToast("Saved", MediumImportance, c)
	toast.Show()
	t.Cleanup(toast.Dismiss)
	test.Frame(c)
	refreshed := 0
	before := toast.popUp.onRefresh
	toast.popUp.onRefresh = func() { refreshed++; before() }
	timer := toast.timer
	toast.SetText("Saved")
	toast.SetImportance(MediumImportance)
	toast.SetDuration(defaultToastDuration)
	toast.SetDirection(bellui.DirectionAuto)
	test.Frame(c)
	assert.Zero(t, refreshed)
	assert.Same(t, timer, toast.timer)
	toast.SetText("Other")
	test.Frame(c)
	assert.NotZero(t, refreshed)
}

func TestToast_SetDurationWhileShowing(t *testing.T) {
	test.NewTempApp(t)
	toast := newToast("a", MediumImportance, emptyCanvas(t))
	toast.SetDuration(time.Hour)
	toast.Show()
	before := toast.timer
	toast.SetDuration(2 * time.Hour)
	assert.False(t, before.Stop(), "the timer for the old duration still runs")

	toast.shownAt = time.Now().Add(-time.Minute)
	toast.SetDuration(time.Minute + 20*time.Millisecond) // counted from when it was shown
	assert.Eventually(t, func() bool {
		// The timer dismisses it on a goroutine of its own here. This waits for
		// that to be over, and not only begun.
		gone := false
		bellui.DoAndWait(func() { gone = toast.showing() == nil })
		return gone
	}, 5*time.Second, 5*time.Millisecond)
}

func TestToast_NoDurationIsTheDefault(t *testing.T) {
	test.NewTempApp(t)
	toast := newToast("a", MediumImportance, emptyCanvas(t))
	toast.Show()
	toast.SetDuration(0)
	time.Sleep(60 * time.Millisecond)
	assert.NotNil(t, toast.showing())
	toast.Dismiss()
}

func TestToast_AnOldTimerLeavesTheNewOne(t *testing.T) {
	test.NewTempApp(t)
	toast := newToast("a", MediumImportance, emptyCanvas(t))
	toast.Show()
	old := toast.showing()
	toast.Show()
	toast.timeOver(old)
	assert.NotNil(t, toast.showing())
	toast.timeOver(toast.showing())
	assert.Nil(t, toast.showing())
}

func TestToast_ShowAgain(t *testing.T) {
	test.NewTempApp(t)
	c := emptyCanvas(t)
	toast := newToast("a", MediumImportance, c)
	toast.SetDuration(time.Hour)
	toast.Show()
	toast.Show()
	assert.Len(t, c.Overlays().List(), 1, "one that shows starts again")
	toast.Dismiss()
	assert.Empty(t, c.Overlays().List())
	toast.Show()
	assert.Len(t, c.Overlays().List(), 1)
	toast.Dismiss()
	assert.Empty(t, c.Overlays().List(), "a toast shown again can be dismissed again")
}

func TestToast_FollowsTheTheme(t *testing.T) {
	a := test.NewTempApp(t)
	toast := newToast("a", MediumImportance, emptyCanvas(t))
	toast.Show()
	t.Cleanup(toast.Dismiss)
	label := toast.popUp.content.(*bellui.Container).Objects()[1].(*canvas.Text)
	before := label.Color()
	a.Settings().SetTheme(test.NewTheme())
	toast.popUp.Refresh()
	assert.NotEqual(t, before, label.Color())
	assert.Equal(t, theme.Current().Color(theme.ColorNameForeground, a.Settings().ThemeVariant()), label.Color())
}
