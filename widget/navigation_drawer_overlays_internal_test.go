package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// endDrawerClose runs a closing drawer to its end: the slide out, then the
// fade of its pop-up.
func endDrawerClose(t *testing.T, d *NavigationDrawer, p *PopUp) {
	t.Helper()
	require.NotNil(t, d.slide, "the drawer slides out")
	d.slide.Tick(1)
	require.NotNil(t, p.hideAnim, "then its pop-up fades")
	p.hideAnim.Tick(1)
}

// A drawer that closes takes with it the overlays that were above it when it
// began to, and no others. It used to look when its slide out ended, so a
// dialog opened during the slide vanished with it, unannounced (#2084).
func TestNavigationDrawer_ClosingKeepsOverlaysOpenedMeanwhile(t *testing.T) {
	overlay := func(c core.Canvas, text string) *PopUp {
		p := NewModalPopUp(NewLabel(text), c)
		p.Show()
		return p
	}
	open := func(t *testing.T) (*NavigationDrawer, *PopUp, core.Canvas) {
		c := holdAnimations(t)
		d := NewNavigationDrawer([]*NavigationDrawerItem{{Label: "Home", Icon: theme.HomeIcon()}}, nil)
		d.ShowOn(c)
		d.slide.Tick(1)
		return d, d.popUp, c
	}

	t.Run("opened during the slide stays, already above goes", func(t *testing.T) {
		d, p, c := open(t)
		above := overlay(c, "Already above")
		d.Hide()
		during := overlay(c, "Opened during the slide")
		require.Equal(t, []core.CanvasObject{p, above, during}, c.Overlays().List())
		endDrawerClose(t, d, p)
		assert.Equal(t, []core.CanvasObject{during}, c.Overlays().List())
	})

	t.Run("opened during the fade after the slide stays", func(t *testing.T) {
		d, p, c := open(t)
		d.Hide()
		d.slide.Tick(1)
		during := overlay(c, "Opened during the fade")
		p.hideAnim.Tick(1)
		assert.Equal(t, []core.CanvasObject{during}, c.Overlays().List())
	})

	t.Run("a second drawer shown during the slide stays", func(t *testing.T) {
		d, p, c := open(t)
		d.Hide()
		second := NewNavigationDrawer(d.items, nil)
		second.ShowOn(c)
		endDrawerClose(t, d, p)
		assert.Equal(t, []core.CanvasObject{second.popUp}, c.Overlays().List())
	})

	// Show cuts the slide short; the pop-up still fades out.
	t.Run("reopened during the slide keeps what opened since", func(t *testing.T) {
		d, p, c := open(t)
		d.Hide()
		during := overlay(c, "Opened during the slide")
		d.ShowOn(c)
		p.hideAnim.Tick(1)
		assert.Equal(t, []core.CanvasObject{during, d.popUp}, c.Overlays().List())
	})

	t.Run("opened by OnOpenChanged stays", func(t *testing.T) {
		d, p, c := open(t)
		var opened *PopUp
		d.onOpenChanged = func(bool) { opened = overlay(c, "Opened on close") }
		d.Hide()
		endDrawerClose(t, d, p)
		assert.Equal(t, []core.CanvasObject{opened}, c.Overlays().List())
	})

	// A tap runs OnChanged before the drawer hides, so what the handler opens
	// is above the drawer by then, whether or not the handler hides it too.
	handlers := map[string]func(d *NavigationDrawer, show func()){
		"opened by the tapped destination stays":           func(_ *NavigationDrawer, show func()) { show() },
		"opened by a destination that then hides it stays": func(d *NavigationDrawer, show func()) { show(); d.Hide() },
		"opened by a destination that has hidden it stays": func(d *NavigationDrawer, show func()) { d.Hide(); show() },
	}
	for name, handler := range handlers {
		t.Run(name, func(t *testing.T) {
			d, p, c := open(t)
			var opened *PopUp
			d.onChanged = func(int) { handler(d, func() { opened = overlay(c, "Opened by the tap") }) }
			drawerRows(t, d)[0].Tapped(&event.PointEvent{})
			endDrawerClose(t, d, p)
			assert.Equal(t, []core.CanvasObject{opened}, c.Overlays().List())
		})
	}
}

// With animations off the drawer goes at once, and what the tapped
// destination opened stays there too (#2084).
func TestNavigationDrawer_DestinationOpensOverlayWithoutAnimations(t *testing.T) {
	a := test.NewTempApp(t)
	bellui.SetCurrentApp(&carouselAnimApp{App: a, drv: &carouselAnimDriver{Driver: a.Driver()}, noAnim: true})
	t.Cleanup(func() { bellui.SetCurrentApp(a) })
	w := test.NewTempWindow(t, NewLabel("content"))
	w.Resize(geo.NewSize(400, 300))
	c := w.Canvas()

	var opened *PopUp
	d := NewNavigationDrawer([]*NavigationDrawerItem{{Label: "Home"}}, func(int) {
		opened = NewModalPopUp(NewLabel("Opened by the tap"), c)
		opened.Show()
	})
	d.ShowOn(c)
	drawerRows(t, d)[0].Tapped(&event.PointEvent{})
	assert.Equal(t, []core.CanvasObject{opened}, c.Overlays().List())

	d.ShowOn(c)
	above := NewModalPopUp(NewLabel("Above the drawer"), c)
	above.Show()
	d.Hide()
	assert.Equal(t, []core.CanvasObject{opened}, c.Overlays().List(), "one above it still goes")
}
