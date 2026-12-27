package widget

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/driver"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// newDisableDrawer is a two-destination drawer on a 400x600 window, counting
// OnChanged calls.
func newDisableDrawer(t *testing.T) (*NavigationDrawer, core.Canvas, *[]int) {
	t.Helper()
	test.NewTempApp(t)
	var changed []int
	items := []*NavigationDrawerItem{{Label: "Home", Icon: theme.HomeIcon()}, {Label: "Account", Icon: theme.AccountIcon()}}
	d := NewNavigationDrawer(items, func(i int) { changed = append(changed, i) })
	w := test.NewTempWindow(t, NewLabel("content"))
	w.Resize(geo.NewSize(400, 600))
	return d, w.Canvas(), &changed
}

// requireRowsRefuse checks that no destination takes a tap or an
// accessibility action: OnChanged does not fire, the selection stays, and the
// drawer stays open.
func requireRowsRefuse(t *testing.T, d *NavigationDrawer, changed *[]int, when string) {
	t.Helper()
	rows := drawerRows(t, d)
	require.Len(t, rows, 2)
	for i, row := range rows {
		assert.True(t, row.Disabled(), "%s: row %d enabled", when, i)
		assert.True(t, row.AccessibleState().Has(core.StateDisabled), "%s: row %d doesn't report disabled", when, i)
		_, pressable := row.pressShape()
		assert.False(t, pressable, "%s: row %d still draws a press", when, i)
		row.Tapped(&event.PointEvent{})
		row.PerformAccessibleAction(core.ActionSelect)
		test.Tap(row)
	}
	assert.Empty(t, *changed, "%s: OnChanged fired from input", when)
	assert.Equal(t, 0, d.Selected, "%s: the selection moved", when)
	assert.True(t, d.IsOpen(), "%s: a refused tap closed the drawer", when)
}

// A drawer disabled before it is first shown, or while it is open, takes no
// destination tap, and Enable restores the taps (#1277).
func TestNavigationDrawer_DisableRefusesDestinations(t *testing.T) {
	for _, tc := range []struct {
		name string
		// disable disables the drawer at the moment the case is about.
		disable func(d *NavigationDrawer, c core.Canvas)
	}{
		{"before the first Show", func(d *NavigationDrawer, c core.Canvas) { d.Disable(); d.Show(c) }},
		{"while open", func(d *NavigationDrawer, c core.Canvas) { d.Show(c); d.Disable() }},
		{"then shown again", func(d *NavigationDrawer, c core.Canvas) { d.Show(c); d.Disable(); d.Hide(); d.Show(c) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, c, changed := newDisableDrawer(t)
			require.False(t, d.Disabled())
			tc.disable(d, c)
			require.True(t, d.Disabled())
			requireRowsRefuse(t, d, changed, "disabled "+tc.name)

			d.Enable()
			require.False(t, d.Disabled())
			rows := drawerRows(t, d)
			for i, row := range rows {
				assert.False(t, row.Disabled(), "row %d still disabled after Enable", i)
				assert.False(t, row.AccessibleState().Has(core.StateDisabled), "row %d still reports disabled", i)
			}
			rows[1].Tapped(&event.PointEvent{})
			assert.Equal(t, []int{1}, *changed, "a tap after Enable must select")
			assert.Equal(t, 1, d.Selected)
			assert.False(t, d.IsOpen(), "a destination tap closes the drawer")
		})
	}
}

// A disabled drawer can still be shown, toggled and hidden from code, and the
// user can still close it from the scrim or with Escape, so it never traps
// them (owner decision on #1277).
func TestNavigationDrawer_DisabledStillOpensAndCloses(t *testing.T) {
	d, c, changed := newDisableDrawer(t)
	d.Disable()

	d.Show(c)
	require.True(t, d.IsOpen(), "Show on a disabled drawer")
	d.popUp.dismiss() // a tap on the scrim
	assert.False(t, d.IsOpen(), "the scrim must close a disabled drawer")

	d.Toggle(c)
	require.True(t, d.IsOpen(), "Toggle opens a disabled drawer")
	require.True(t, d.popUp.DismissOnEscape(), "Escape must be taken by the disabled drawer")
	assert.False(t, d.IsOpen(), "Escape must close a disabled drawer")

	d.Show(c)
	d.Hide()
	assert.False(t, d.IsOpen(), "Hide closes a disabled drawer")
	assert.Empty(t, *changed, "closing chooses no destination")
}

// A disabled drawer's destination list does not scroll; enabled, it does.
func TestNavigationDrawer_DisabledListDoesNotScroll(t *testing.T) {
	test.NewTempApp(t)
	items := make([]*NavigationDrawerItem, 30)
	for i := range items {
		items[i] = &NavigationDrawerItem{Label: fmt.Sprintf("Item %d", i)}
	}
	w := test.NewTempWindow(t, NewLabel("content"))
	w.Resize(geo.NewSize(400, 300))
	d := NewNavigationDrawer(items, nil)
	d.Show(w.Canvas())
	scroll := d.popUp.Content.(*internalWidget.Scroll)
	require.Greater(t, scroll.Content.MinSize().Height, w.Canvas().Size().Height, "the list must overflow for the test to mean anything")

	wheel := &event.ScrollEvent{Scrolled: geo.NewDelta(0, -50)}
	d.Disable()
	scroll.Scrolled(wheel)
	assert.Zero(t, scroll.Offset.Y, "a disabled drawer's list scrolled")

	d.Enable()
	scroll.Scrolled(wheel)
	assert.Greater(t, scroll.Offset.Y, float32(0), "an enabled drawer's list must scroll")
}

// The Header is the app's content: the drawer disables its disableable
// widgets with the drawer and enables only those again, so a widget the app
// disabled itself stays disabled, and a Header replaced while disabled
// releases the widgets of the old one (belluikit/player#641's rule).
func TestNavigationDrawer_DisableCascadesIntoHeader(t *testing.T) {
	d, c, _ := newDisableDrawer(t)
	live := NewButton("Profile", nil)
	appDisabled := NewButton("Sign out", nil)
	appDisabled.Disable()
	d.Header = &bellui.Container{Layout: layout.NewVBoxLayout(), Objects: []core.CanvasObject{
		NewCard("", "", &bellui.Container{Layout: layout.NewVBoxLayout(), Objects: []core.CanvasObject{live}}),
		appDisabled,
	}}

	d.Disable() // before the first Show: Player disables while it builds
	assert.True(t, live.Disabled(), "a button in the Header (inside a Card) is disabled with the drawer")
	d.Show(c)
	assert.True(t, live.Disabled())

	live.Enable() // the app enables it while the drawer is disabled
	d.Hide()
	d.Show(c)
	assert.True(t, live.Disabled(), "showing a disabled drawer disables its Header's widgets again")

	d.Enable()
	assert.False(t, live.Disabled(), "Enable brings back what the drawer disabled")
	assert.True(t, appDisabled.Disabled(), "Enable must not enable a widget the app disabled")

	d.Disable()
	replacement := NewButton("Other", nil)
	d.Header = replacement
	d.Show(c)
	assert.False(t, live.Disabled(), "the old Header's button is released when the Header is replaced")
	assert.True(t, replacement.Disabled(), "the new Header's button is disabled")
}

// nopPainter stands in for a painter under the paint walk's opacity stack.
type nopPainter struct{}

func (nopPainter) SetGroupOpacity(float32) {}
func (nopPainter) ClearGroupOpacity()      {}

// appContent is a widget an app puts in the Header, drawing a rectangle: the
// paint walk's "widget with no disabled look of its own" (#1393).
type appContent struct {
	BaseWidget
	rect *canvas.Rectangle
}

func newAppContent() *appContent {
	a := &appContent{rect: canvas.NewRectangle(theme.Color(theme.ColorNamePrimary))}
	a.ExtendBaseWidget(a)
	return a
}

func (a *appContent) CreateRenderer() core.WidgetRenderer { return NewSimpleRenderer(a.rect) }

// The paint walk's own rule dims a disabled drawer's rows and what the widgets
// in its Header draw to MD3's 38%, and leaves a Header widget that draws its
// own disabled look, a Button, undimmed (#1223, #1393). The paths are the
// drawer's real tree, from the row or the header box down.
func TestNavigationDrawer_DisabledLook(t *testing.T) {
	d, c, _ := newDisableDrawer(t)
	content := newAppContent()
	button := NewButton("Profile", nil)
	header := &bellui.Container{Layout: layout.NewVBoxLayout(), Objects: []core.CanvasObject{content, button}}
	d.Header = header
	d.Show(c)

	opacityUnder := func(path ...core.CanvasObject) float32 {
		var s driver.OpacityStack
		for _, o := range path {
			s.Push(nopPainter{}, o)
		}
		return s.Current()
	}
	row := drawerRows(t, d)[0]
	require.Same(t, header, cache.Renderer(d.header).Objects()[0], "the header box holds the Header")
	headerDraw := func() float32 { return opacityUnder(d.header, header, content, content.rect) }
	assert.InDelta(t, 1, opacityUnder(row, row.label), 0.001, "an enabled row is at full opacity")
	assert.InDelta(t, 1, headerDraw(), 0.001, "an enabled header is at full opacity")

	d.Disable()
	assert.InDelta(t, 0.38, opacityUnder(row, row.label), 0.001, "a disabled drawer's row label")
	assert.InDelta(t, 0.38, opacityUnder(row, row.bg), 0.001, "a disabled drawer's row pill")
	assert.InDelta(t, 0.38, headerDraw(), 0.001, "what an app widget in the Header draws")
	assert.InDelta(t, 1, opacityUnder(d.header, header, button), 0.001, "a header Button draws its own disabled look and is not dimmed again")
	assert.True(t, button.Disabled())

	d.Enable()
	assert.InDelta(t, 1, opacityUnder(row, row.label), 0.001, "Enable restores the row")
	assert.InDelta(t, 1, headerDraw(), 0.001, "Enable restores the header")
}
