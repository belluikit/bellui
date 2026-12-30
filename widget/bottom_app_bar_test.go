package widget_test

import (
	"testing"

	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/stretchr/testify/assert"
)

func TestBottomAppBar_New(t *testing.T) {
	test.NewTempApp(t)
	actions := []*widget.BottomAppBarAction{
		{Icon: theme.SearchIcon(), OnTapped: func() {}},
	}
	bar := widget.NewBottomAppBar(actions, nil)
	assert.NotNil(t, bar)
	assert.Len(t, bar.Actions(), 1)
	assert.Nil(t, bar.FAB())
}

func TestBottomAppBar_MinSize(t *testing.T) {
	test.NewTempApp(t)
	bar := widget.NewBottomAppBar(nil, nil)
	min := bar.MinSize()
	assert.GreaterOrEqual(t, min.Width, float32(200))
	assert.GreaterOrEqual(t, min.Height, float32(80))
}

func TestBottomAppBar_WithFAB(t *testing.T) {
	test.NewTempApp(t)
	fab := widget.NewFAB(theme.ContentAddIcon(), nil)
	bar := widget.NewBottomAppBar(nil, fab)
	assert.Equal(t, fab, bar.FAB())
	assert.NotPanics(t, func() { test.TempWidgetRenderer(t, bar) })
}

func TestBottomAppBar_Renderer(t *testing.T) {
	test.NewTempApp(t)
	actions := []*widget.BottomAppBarAction{
		{Icon: theme.SearchIcon()},
		{Icon: theme.MoreVerticalIcon()},
	}
	bar := widget.NewBottomAppBar(actions, nil)
	assert.NotPanics(t, func() { test.TempWidgetRenderer(t, bar) })
}

// Actions and FAB are public fields, so a host can replace, append to or
// truncate them after the renderer exists. Refresh must re-sync what is drawn
// with the live fields (#203, #234).
func TestBottomAppBar_RefreshResyncsActionsAndFAB(t *testing.T) {
	test.NewTempApp(t)
	var tapped string
	bar := widget.NewBottomAppBar([]*widget.BottomAppBarAction{
		{Icon: theme.SearchIcon(), OnTapped: func() { tapped = "search" }},
	}, nil)
	test.NewTempWindow(t, bar)
	r := test.TempWidgetRenderer(t, bar)
	assert.Len(t, r.Objects(), 2) // bg + one action button

	// Append an action: a new button must draw and fire the new handler.
	bar.SetActions(append(bar.Actions(), &widget.BottomAppBarAction{
		Icon: theme.MoreVerticalIcon(), OnTapped: func() { tapped = "more" },
	}))
	bar.Refresh()
	tree.CatchUpAll()
	taps := tappableChildren(r.Objects())
	assert.Len(t, taps, 2)
	test.Tap(taps[1])
	assert.Equal(t, "more", tapped)

	// A FAB set after construction must draw too...
	fab := widget.NewFAB(theme.ContentAddIcon(), nil)
	bar.SetFAB(fab)
	bar.Refresh()
	tree.CatchUpAll()
	assert.Contains(t, r.Objects(), core.CanvasObject(fab))

	// ...and clearing it must remove it.
	bar.SetFAB(nil)
	bar.Refresh()
	tree.CatchUpAll()
	assert.NotContains(t, r.Objects(), core.CanvasObject(fab))

	// Truncate — a removed action must not linger in the object list.
	bar.SetActions(bar.Actions()[:1])
	bar.Refresh()
	tree.CatchUpAll()
	assert.Len(t, r.Objects(), 2)
}
