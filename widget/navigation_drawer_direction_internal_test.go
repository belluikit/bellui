package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// showDrawer shows a two-item drawer with the given Direction in a
// left-to-right window and returns its rows.
func showDrawer(t *testing.T, dir bellui.Direction) (*NavigationDrawer, []*drawerItemWidget) {
	t.Helper()
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	items := []*NavigationDrawerItem{
		{Label: "Home", Icon: theme.HomeIcon()},
		{Label: "الإعدادات", Icon: theme.SettingsIcon()},
	}
	d := NewNavigationDrawer(items, nil)
	d.direction = dir
	w := test.NewTempWindow(t, NewLabel("content"))
	w.Resize(geo.NewSize(400, 600))
	d.ShowOn(w.Canvas())
	rows := drawerRows(t, d)
	require.Len(t, rows, 2)
	return d, rows
}

// A drawer is shown on a canvas, with no opener a direction scope could
// reach it through, so it takes the direction the app gives it (#1744).
func TestNavigationDrawer_DirectionFirstStrong(t *testing.T) {
	d, rows := showDrawer(t, bellui.TextDirectionFirstStrong)
	for _, row := range rows {
		assert.Equal(t, bellui.TextDirectionFirstStrong, driver.TextDirectionOf(row.label), row.label.Text())
		assert.Equal(t, bellui.DirectionLTR, driver.ResolvedDirectionOf(row), "a text direction leaves layout as it is")
	}

	// The canvas forgets the popup's direction when the drawer closes; the
	// next Show applies it again.
	d.Hide()
	d.ShowOn(d.canvas)
	for _, row := range drawerRows(t, d) {
		assert.Equal(t, bellui.TextDirectionFirstStrong, driver.TextDirectionOf(row.label), "shown again: "+row.label.Text())
	}
}

func TestNavigationDrawer_DirectionRTL(t *testing.T) {
	_, rows := showDrawer(t, bellui.DirectionRTL)
	for _, row := range rows {
		assert.Equal(t, bellui.DirectionRTL, driver.ResolvedDirectionOf(row), row.label.Text())
		assert.Greater(t, row.icon.Position().X, row.label.Position().X, "the icon leads on the right: "+row.label.Text())
	}
}

func TestNavigationDrawer_DirectionDefault(t *testing.T) {
	_, rows := showDrawer(t, bellui.DirectionAuto)
	for _, row := range rows {
		assert.Equal(t, bellui.DirectionAuto, driver.TextDirectionOf(row.label), row.label.Text())
		assert.Equal(t, bellui.DirectionLTR, driver.ResolvedDirectionOf(row), row.label.Text())
		assert.Less(t, row.icon.Position().X, row.label.Position().X, "the icon leads on the left: "+row.label.Text())
	}
}
