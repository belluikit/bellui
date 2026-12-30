package widget_test

import (
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

type (
	drawnContextMenu struct {
		widget.ContextMenu
		draws int
	}
	drawnMenu struct {
		widget.Menu
		draws int
	}
	drawnTooltip struct {
		widget.Tooltip
		draws int
	}
)

func (w *drawnContextMenu) SyncState() { w.draws++ }
func (w *drawnMenu) SyncState()        { w.draws++ }
func (w *drawnTooltip) SyncState()     { w.draws++ }

func menuItems(labels ...string) []core.CanvasObject {
	items := make([]*bellui.MenuItem, len(labels))
	for i, l := range labels {
		items[i] = bellui.NewMenuItem(l, nil)
	}
	return widget.NewMenu(bellui.NewMenu("", items...)).Items()
}

func TestMenu_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnMenu
	longer, shorter := menuItems("Open", "Save under another name", "Close"), menuItems("Go")
	withIcon := widget.NewMenu(bellui.NewMenu("", bellui.NewMenuItemWithIcon("Home", theme.HomeIcon(), nil))).Items()
	got := func(w W) any { return w.Items() }
	checkSettersIn(t, barSize, topLeft[W], []setterCase[W]{
		{"Items", func(w W) { w.SetItems(longer) }, got, longer},
		{"FewerItems", func(w W) { w.SetItems(shorter) }, got, shorter},
		{"ItemWithIcon", func(w W) { w.SetItems(withIcon) }, got, withIcon},
		{"NoItems", func(w W) { w.SetItems(nil) }, got, []core.CanvasObject(nil)},
	}, func() W {
		w := &drawnMenu{}
		w.ExtendBaseWidget(w)
		w.SetItems(menuItems("One", "Two"))
		return w
	}, func(w W) *int { return &w.draws })

	m := widget.NewMenu(bellui.NewMenu(""))
	items := menuItems("a", "b")
	first := items[0]
	m.SetItems(items)
	copied(t, "Items", append([]core.CanvasObject{}, first), items[1], func() []core.CanvasObject { return m.Items()[:1] }, m.SetItems)

	checkEvent(t, "Dismiss", m.OnDismiss, m.SetOnDismiss, m.AddDismissListener, func(say func()) func() { return say }, m.Dismiss)
}

func TestContextMenu_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnContextMenu
	other, menu := block(green, 60, 50), bellui.NewMenu("m")
	items := []*bellui.MenuItem{bellui.NewMenuItem("a", nil)}
	checkSettersIn(t, barSize, topLeft[W], []setterCase[W]{
		{"Content", func(w W) { w.SetContent(other) }, func(w W) any { return w.Content() }, other},
		{"NoContent", func(w W) { w.SetContent(nil) }, func(w W) any { return w.Content() }, nil},
		{"Menu", func(w W) { w.SetMenu(menu) }, func(w W) any { return w.Menu() }, menu},
		{"ContextItems", func(w W) { w.SetItems(items) }, func(w W) any { return w.Items() }, items},
	}, func() W {
		w := &drawnContextMenu{}
		w.ExtendBaseWidget(w)
		w.SetContent(block(red, 40, 40))
		return w
	}, func(w W) *int { return &w.draws })

	given := []*bellui.MenuItem{bellui.NewMenuItem("a", nil)}
	cm := widget.NewContextMenu(nil, given...)
	copied(t, "Items", given, bellui.NewMenuItem("b", nil), cm.Items, cm.SetItems)
}

func TestTooltip_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnTooltip
	other := block(green, 60, 50)
	checkSettersIn(t, barSize, topLeft[W], []setterCase[W]{
		{"Content", func(w W) { w.SetContent(other) }, func(w W) any { return w.Content() }, other},
		{"NoContent", func(w W) { w.SetContent(nil) }, func(w W) any { return w.Content() }, nil},
		{"TooltipText", func(w W) { w.SetText("other") }, func(w W) any { return w.Text() }, "other"},
	}, func() W {
		w := &drawnTooltip{}
		w.ExtendBaseWidget(w)
		w.SetText("tip")
		w.SetContent(block(red, 40, 40))
		return w
	}, func(w W) *int { return &w.draws })
}
