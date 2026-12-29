package widget

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/storage"
	"github.com/belluikit/bellui/v2/test"
)

// shownFileTree is a FileTree in a window, and the names of the rows it draws.
func shownFileTree(t *testing.T) (*FileTree, bellui.URI, func() []string) {
	t.Helper()
	tree, root := newTestFileTree(t)
	w := test.NewTempWindow(t, tree)
	w.Resize(geo.NewSize(300, 300))
	test.Frame(w.Canvas())
	return tree, root, func() []string {
		test.Frame(w.Canvas())
		drawn := w.Canvas().Capture()
		tree.Refresh()
		test.Frame(w.Canvas())
		assert.Equal(t, drawn, w.Canvas().Capture(), "the setter did not draw the change")
		var names []string
		tree.walkAll(func(id, _ string, _ bool, _ int) {
			if u, err := tree.toURI(id); err == nil && id != root.String() {
				names = append(names, u.Name())
			}
		})
		return names
	}
}

func TestFileTree_SameSettingListsNothing(t *testing.T) {
	test.NewTempApp(t)
	tree, _, names := shownFileTree(t)
	names()
	filter := storage.NewExtensionFileFilter([]string{".txt"})
	tree.SetFilter(filter)
	names()
	before := tree.listing
	tree.SetFilter(filter)
	tree.SetShowHidden(false)
	tree.SetSorter(nil)
	assert.Equal(t, before, tree.listing)
	assert.Empty(t, tree.stale)
}

func TestFileTree_SetShowRootPath(t *testing.T) {
	test.NewTempApp(t)
	tree, root := newTestFileTree(t)
	w := test.NewTempWindow(t, tree)
	w.Resize(geo.NewSize(300, 300))
	test.Frame(w.Canvas())
	before := w.Canvas().Capture()
	tree.SetShowRootPath(true)
	assert.True(t, tree.ShowRootPath())
	test.Frame(w.Canvas())
	assert.NotEqual(t, before, w.Canvas().Capture())
	updates := 0
	update := tree.updateNode
	tree.updateNode = func(id TreeNodeID, branch bool, o core.CanvasObject) { updates++; update(id, branch, o) }
	tree.SetShowRootPath(true)
	test.Frame(w.Canvas())
	assert.Zero(t, updates, "the same value again draws")
	assert.Equal(t, root.String(), tree.Root())
}

// A listing that began before the filter changed must not be kept: it would
// show files the new filter leaves out.
func TestFileTree_ListingFromBeforeAChangeIsDropped(t *testing.T) {
	test.NewTempApp(t)
	tree, root := newTestFileTree(t)
	tree.listSynchronously = false
	began, goOn := make(chan struct{}, 16), make(chan struct{})
	done := make(chan TreeNodeID, 16)
	tree.listDone = func(id TreeNodeID) { done <- id }
	wait := func() {
		t.Helper()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Fatal("no listing came")
		}
	}

	var ids []TreeNodeID
	bellui.DoAndWait(func() {
		tree.sorter = func(a, b bellui.URI) bool {
			select {
			case began <- struct{}{}:
			default:
			}
			<-goOn
			return a.Name() < b.Name()
		}
		tree.listed(root.String())
	})
	<-began
	bellui.DoAndWait(func() { tree.SetShowHidden(true) })
	close(goOn)
	wait()
	bellui.DoAndWait(func() { ids = tree.listed(root.String()) }) // lists again
	if len(ids) != 3 {
		wait()
		bellui.DoAndWait(func() { ids = tree.listed(root.String()) })
	}
	assert.Len(t, ids, 3, "the hidden file is missing: the old listing was kept")
}
