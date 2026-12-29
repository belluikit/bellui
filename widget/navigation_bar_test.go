package widget_test

import (
	"testing"

	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/stretchr/testify/assert"
)

// tappableChildren returns the tappable objects (the per-destination item
// widgets) from a renderer's object list, in order, skipping background
// rectangles, separators and other non-interactive decoration.
func tappableChildren(objs []core.CanvasObject) []event.Tappable {
	var out []event.Tappable
	for _, o := range objs {
		if tp, ok := o.(event.Tappable); ok {
			out = append(out, tp)
		}
	}
	return out
}

func TestNavigationBar_New(t *testing.T) {
	test.NewTempApp(t)
	items := []*widget.NavigationBarItem{
		{Label: "Home", Icon: theme.HomeIcon()},
		{Label: "Search", Icon: theme.SearchIcon()},
	}
	nav := widget.NewNavigationBar(items, nil)
	assert.NotNil(t, nav)
	assert.Equal(t, 0, nav.Selected())
	assert.Len(t, nav.Items(), 2)
}

func TestNavigationBar_MinSize(t *testing.T) {
	test.NewTempApp(t)
	items := []*widget.NavigationBarItem{
		{Label: "Home", Icon: theme.HomeIcon()},
		{Label: "Settings", Icon: theme.SettingsIcon()},
	}
	nav := widget.NewNavigationBar(items, nil)
	min := nav.MinSize()
	assert.Greater(t, min.Width, float32(0))
	assert.Greater(t, min.Height, float32(0))

	// Width must scale with item count — each item contributes its own min-width.
	items5 := []*widget.NavigationBarItem{
		{Label: "A", Icon: theme.HomeIcon()},
		{Label: "B", Icon: theme.HomeIcon()},
		{Label: "C", Icon: theme.HomeIcon()},
		{Label: "D", Icon: theme.HomeIcon()},
		{Label: "E", Icon: theme.HomeIcon()},
	}
	nav5 := widget.NewNavigationBar(items5, nil)
	min5 := nav5.MinSize()
	// 5 items must be wider than 2 items.
	assert.Greater(t, min5.Width, min.Width)
	// Per-item width should be at least 60dp (MD3 minimum ~48dp, our item uses barH*0.8).
	perItem := min5.Width / 5
	assert.GreaterOrEqual(t, perItem, float32(48),
		"per-item min width should be at least 48dp for MD3 compliance")
}

func TestNavigationBar_SelectedChange(t *testing.T) {
	test.NewTempApp(t)
	var selected int
	items := []*widget.NavigationBarItem{
		{Label: "Home", Icon: theme.HomeIcon()},
		{Label: "Search", Icon: theme.SearchIcon()},
		{Label: "Profile", Icon: theme.AccountIcon()},
	}
	nav := widget.NewNavigationBar(items, func(idx int) { selected = idx })

	assert.Equal(t, 0, nav.Selected())

	nav.SetSelectedSilently(2)
	nav.Refresh()
	assert.Equal(t, 2, nav.Selected())

	// Verify callback was wired.
	assert.NotNil(t, nav.OnChanged())
	nav.OnChanged()(1)
	assert.Equal(t, 1, selected)
}

func TestNavigationBar_ItemTap(t *testing.T) {
	test.NewTempApp(t)
	var got, calls int
	items := []*widget.NavigationBarItem{
		{Label: "Home", Icon: theme.HomeIcon()},
		{Label: "Search", Icon: theme.SearchIcon()},
		{Label: "Profile", Icon: theme.AccountIcon()},
	}
	nav := widget.NewNavigationBar(items, func(idx int) { got = idx; calls++ })
	test.NewTempWindow(t, nav)

	taps := tappableChildren(test.TempWidgetRenderer(t, nav).Objects())
	assert.Len(t, taps, 3)

	// A real tap on the third destination must update Selected and fire OnChanged.
	test.Tap(taps[2])
	assert.Equal(t, 2, nav.Selected())
	assert.Equal(t, 2, got)
	assert.Equal(t, 1, calls)
}

// Items is a public slice, so a host can replace, append to or truncate it
// after the renderer exists. Refresh must re-sync the drawn destinations with
// the live slice (#203, #234).
func TestNavigationBar_RefreshResyncsItems(t *testing.T) {
	test.NewTempApp(t)
	var got int
	nav := widget.NewNavigationBar([]*widget.NavigationBarItem{
		{Label: "A", Icon: theme.HomeIcon()},
		{Label: "B", Icon: theme.SearchIcon()},
	}, func(idx int) { got = idx })
	test.NewTempWindow(t, nav)
	r := test.TempWidgetRenderer(t, nav)
	assert.Len(t, tappableChildren(r.Objects()), 2)

	// Append: the new destination must draw and select on tap.
	nav.SetItems(append(nav.Items(), &widget.NavigationBarItem{Label: "C", Icon: theme.AccountIcon()}))
	nav.Refresh()
	tree.CatchUpAll()
	taps := tappableChildren(r.Objects())
	assert.Len(t, taps, 3)
	test.Tap(taps[2])
	assert.Equal(t, 2, nav.Selected())
	assert.Equal(t, 2, got)

	// Wholesale replacement re-points the surviving widgets at the new items.
	nav.SetItems([]*widget.NavigationBarItem{
		{Label: "X", Icon: theme.HomeIcon()},
		{Label: "Y", Icon: theme.SearchIcon()},
	})
	nav.SetSelectedSilently(0)
	nav.Refresh()
	tree.CatchUpAll()
	taps = tappableChildren(r.Objects())
	assert.Len(t, taps, 2)
	assert.Equal(t, "X", taps[0].(core.Accessible).AccessibleLabel())
	assert.Equal(t, "Y", taps[1].(core.Accessible).AccessibleLabel())

	// Emptying is legal too — layout must cope with zero destinations.
	nav.SetItems(nil)
	nav.Refresh()
	tree.CatchUpAll()
	assert.Empty(t, tappableChildren(r.Objects()))
}
