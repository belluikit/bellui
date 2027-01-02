package dialog

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/storage"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// Space on a folder of the path opens it, and the focus stays on that folder although
// the path is made anew (#2335).
func TestFileDialog_PathByKeyboard(t *testing.T) {
	test.NewTempApp(t)
	win := test.NewTempWindow(t, widget.NewLabel("Content"))
	d := NewFileOpen(func(bellui.URIReadCloser, error) {}, win)
	dir := t.TempDir()
	list, err := storage.ListerForURI(storage.NewFileURI(dir))
	require.NoError(t, err)
	d.SetLocation(list)
	d.Show()
	defer d.Hide()
	c := win.Canvas()
	test.Frame(c)

	crumbs := d.dialog.breadcrumb.Objects()
	parent := crumbs[len(crumbs)-3].(*widget.Chip) // a separator is between two
	c.Focus(parent)
	require.Same(t, parent, c.Focused())
	c.Focused().TypedKey(&event.KeyEvent{Name: event.KeySpace})
	test.Frame(c)

	assert.Equal(t, filepath.Dir(dir), filepath.Clean(d.dialog.dir.Path()))
	crumbs = d.dialog.breadcrumb.Objects()
	assert.Same(t, crumbs[len(crumbs)-1], c.Focused())
	assert.NotSame(t, parent, c.Focused())
}
