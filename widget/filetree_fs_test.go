// These drive real directory trees (t.TempDir file layouts, the fsnotify
// watcher, dot-prefix hidden detection) — the on-disk half of FileTree the
// browser does not have; the URI/widget-level tests stay on the wasm leg.
// (#77's split convention; #79 Phase B.)
//go:build !wasm

package widget

import (
	"os"
	"path"
	"testing"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/storage"
	"github.com/belluikit/bellui/v2/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewFileTree(t *testing.T) {
	test.NewTempApp(t)
	tree, root := newTestFileTree(t)

	ids := tree.childUIDs(root.String())
	branchA, _ := storage.Child(root, "A")
	branchB, _ := storage.Child(root, "B")
	assert.ElementsMatch(t, []TreeNodeID{branchA.String(), branchB.String()}, ids,
		"hidden file excluded by default")

	assert.True(t, tree.isBranch(root.String()))
	assert.True(t, tree.isBranch(branchB.String()))

	leaves := tree.childUIDs(branchB.String())
	leafC, _ := storage.Child(branchB, "C.txt")
	leafD, _ := storage.Child(branchB, "D.txt")
	assert.ElementsMatch(t, []TreeNodeID{leafC.String(), leafD.String()}, leaves)
	assert.False(t, tree.isBranch(leafC.String()))
	assert.Empty(t, tree.childUIDs(leafC.String()), "leaves have no children")
}

// TestFileTree_AsyncPlaceholder exercises the production (asynchronous)
// listing path: the first query answers with a loading placeholder row and
// the children land off the main goroutine. The test only touches the tree
// strictly between the trigger and the completion signal.
func TestFileTree_AsyncPlaceholder(t *testing.T) {
	test.NewTempApp(t)
	tree, root := newTestFileTree(t)
	tree.listSynchronously = false
	done := make(chan TreeNodeID, 16)
	tree.listDone = func(id TreeNodeID) { done <- id }

	ids := tree.childUIDs(root.String())
	require.Len(t, ids, 1)
	assert.True(t, isFileTreeLoadingID(ids[0]), "placeholder shown while listing is in flight")
	assert.False(t, tree.isBranch(ids[0]), "placeholder is a leaf")

	select {
	case id := <-done:
		assert.Equal(t, root.String(), id)
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for async listing")
	}

	ids = tree.childUIDs(root.String())
	assert.Len(t, ids, 2, "children served from cache once the listing landed")
}

// TestFileTree_AsyncListingUnderTestDriver lays out a tree whose listings
// complete through bellui.Do while the test resizes it. The test goroutine
// touches the window only through bellui.DoAndWait, which the test driver
// serializes with the listings' callbacks, so -race must stay quiet with and
// without the mobile tag (#639: on mobile both ran outside that mutex).
func TestFileTree_AsyncListingUnderTestDriver(t *testing.T) {
	test.NewTempApp(t)
	tree, _ := newTestFileTree(t)
	tree.listSynchronously = false

	var w bellui.Window
	bellui.DoAndWait(func() {
		tree.OpenAllBranches()
		w = test.NewWindow(tree)
	})
	for i := 0; i < 50; i++ {
		bellui.DoAndWait(func() {
			w.Resize(geo.NewSize(float32(100+i), 200))
			tree.Refresh()
		})
	}

	// Let the last listings land before the test app is torn down.
	inFlight := true
	for deadline := time.Now().Add(10 * time.Second); inFlight; {
		require.True(t, time.Now().Before(deadline), "listings never landed")
		bellui.DoAndWait(func() { inFlight = len(tree.pending) > 0 })
	}
	bellui.DoAndWait(func() { w.Close() })
}

func TestFileTree_ShowHidden(t *testing.T) {
	test.NewTempApp(t)
	tree, root := newTestFileTree(t)

	ids := tree.childUIDs(root.String())
	assert.Len(t, ids, 2, "hidden file excluded by default")

	tree.showHidden = true
	tree.Refresh() // marks known listings stale; next query re-lists
	ids = tree.childUIDs(root.String())
	hidden, _ := storage.Child(root, ".hidden.txt")
	assert.Contains(t, ids, hidden.String())
	assert.Len(t, ids, 3)
}

func TestFileTree_Sorter(t *testing.T) {
	test.NewTempApp(t)
	tree, root := newTestFileTree(t)
	tree.sorter = func(u1, u2 bellui.URI) bool {
		return u2.String() < u1.String() // Reverse alphabetical
	}

	ids := tree.childUIDs(root.String())
	branchA, _ := storage.Child(root, "A")
	branchB, _ := storage.Child(root, "B")
	assert.Equal(t, []TreeNodeID{branchB.String(), branchA.String()}, ids)
}

func TestFileTree_WatchLifecycle(t *testing.T) {
	test.NewTempApp(t)
	tree, root := newTestFileTree(t)
	tree.watch = true
	// The test asserts the watch bookkeeping only: swallow notifications (the
	// TempDir removal at cleanup fires events) and release the watches before
	// the test ends so nothing outlives it.
	tree.watchNotify = func(TreeNodeID) {}
	t.Cleanup(tree.stopWatching)

	require.Nil(t, tree.watchCancels, "not armed before the renderer exists")

	tree.CreateRenderer()
	require.NotNil(t, tree.watchCancels, "armed on show")
	assert.Contains(t, tree.watchCancels, root.String(), "root is watched")

	// Opening a branch adds a watch; closing removes it.
	branchB, _ := storage.Child(root, "B")
	tree.childUIDs(root.String()) // ensure children known
	tree.OpenBranch(branchB.String())
	assert.Contains(t, tree.watchCancels, branchB.String())
	tree.CloseBranch(branchB.String())
	assert.NotContains(t, tree.watchCancels, branchB.String())

	// Destroy releases everything; re-show re-arms root and open branches.
	tree.OpenBranch(branchB.String())
	cache.Renderer(tree).Destroy()
	assert.Nil(t, tree.watchCancels, "Destroy stops watching")
	tree.CreateRenderer()
	require.NotNil(t, tree.watchCancels, "re-show re-arms")
	assert.Contains(t, tree.watchCancels, root.String())
	assert.Contains(t, tree.watchCancels, branchB.String(), "open branch re-watched")
}

func TestFileTree_NoteChangedReListsBranch(t *testing.T) {
	test.NewTempApp(t)
	tree, root := newTestFileTree(t)

	id := root.String()
	assert.Len(t, tree.childUIDs(id), 2)

	// An external change arrives (relayed to the main goroutine): the cached
	// listing is marked stale and the next query re-lists.
	require.NoError(t, os.WriteFile(path.Join(root.Path(), "E.txt"), []byte("e"), os.ModePerm))
	tree.noteChanged(id)
	assert.Len(t, tree.childUIDs(id), 3, "changed branch re-lists")

	// A change for a never-listed branch is harmless.
	assert.NotPanics(t, func() { tree.noteChanged("file:///nonexistent") })
}

func TestFileTree_SetWatch(t *testing.T) {
	test.NewTempApp(t)
	tree, root := newTestFileTree(t)
	tree.watchNotify = func(TreeNodeID) {}
	t.Cleanup(tree.stopWatching)

	tree.SetWatch(true)
	assert.True(t, tree.Watch())
	assert.Nil(t, tree.watchCancels, "it watches while it is shown only")
	tree.SetWatch(false)

	w := test.NewTempWindow(t, tree)
	test.Frame(w.Canvas())
	require.Nil(t, tree.watchCancels)
	tree.SetWatch(true)
	assert.Contains(t, tree.watchCancels, root.String())
	tree.SetWatch(false)
	assert.Nil(t, tree.watchCancels)
}

// The handlers are the app's: setting one must not end the watching.
func TestFileTree_BranchHandlersKeepTheWatches(t *testing.T) {
	test.NewTempApp(t)
	tree, root := newTestFileTree(t)
	tree.watchNotify = func(TreeNodeID) {}
	t.Cleanup(tree.stopWatching)
	tree.SetWatch(true)
	w := test.NewTempWindow(t, tree)
	test.Frame(w.Canvas())

	var heard []string
	tree.SetOnBranchOpened(func(TreeNodeID) { heard = append(heard, "opened") })
	tree.SetOnBranchClosed(func(TreeNodeID) { heard = append(heard, "closed") })
	branchB, err := storage.Child(root, "B")
	require.NoError(t, err)
	tree.OpenBranch(branchB.String())
	assert.Contains(t, tree.watchCancels, branchB.String())
	tree.CloseBranch(branchB.String())
	assert.NotContains(t, tree.watchCancels, branchB.String())
	assert.Equal(t, []string{"opened", "closed"}, heard)
}

func TestFileTree_SetShowHidden(t *testing.T) {
	test.NewTempApp(t)
	tree, root, names := shownFileTree(t)
	tree.OpenBranch(root.String())
	require.Equal(t, []string{"A", "B"}, names())
	tree.SetShowHidden(true)
	assert.True(t, tree.ShowHidden())
	assert.ElementsMatch(t, []string{".hidden.txt", "A", "B"}, names())
	tree.SetShowHidden(false)
	assert.Equal(t, []string{"A", "B"}, names())
}

func TestFileTree_SettersListAgain(t *testing.T) {
	test.NewTempApp(t)
	tree, root, names := shownFileTree(t)
	branchB, err := storage.Child(root, "B")
	require.NoError(t, err)
	tree.OpenBranch(root.String())
	tree.OpenBranch(branchB.String())
	require.Equal(t, []string{"A", "B", "C.txt", "D.txt"}, names())

	png := storage.NewExtensionFileFilter([]string{".png"})
	tree.SetFilter(png)
	assert.Equal(t, png, tree.Filter())
	assert.Equal(t, []string{"A", "B"}, names())
	tree.SetFilter(nil)
	assert.Equal(t, []string{"A", "B", "C.txt", "D.txt"}, names())

	tree.SetSorter(func(a, b bellui.URI) bool { return a.Name() > b.Name() })
	assert.NotNil(t, tree.Sorter())
	assert.Equal(t, []string{"B", "D.txt", "C.txt", "A"}, names())
}
