package app

import (
	"bytes"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStore_RootURI(t *testing.T) {
	id := "io.bellui.test"
	a := &belluiApp{uniqueID: id}
	// The app constructor normally does this; a bare literal skips it. On
	// desktop-ci it is the no-op (the test driver registers file://), but on
	// wasm it registers the idbfile scheme — which makes this test the
	// genuine in-browser IndexedDB counterpart (#79): Create/Close/Remove
	// below run against a real browser's IndexedDB under wasmbrowsertest.
	a.registerRepositories()
	d := makeStoreDocs(id, &store{a: a})

	w, err := d.Create("test")
	assert.NoError(t, err)
	err = w.Close()
	assert.NoError(t, err)
	err = d.Remove("test")
	assert.NoError(t, err)
}

// A document longer than one read is read back whole. In the browser it ended
// after the first buffer, 512 bytes for io.ReadAll (#1666).
func TestStore_ReadsBackWholeDocument(t *testing.T) {
	a := &belluiApp{uniqueID: "io.bellui.test.read"}
	a.registerRepositories()
	d := makeStoreDocs(a.uniqueID, &store{a: a})
	_ = d.Remove("doc")
	want := bytes.Repeat([]byte("0123456789abcdef"), 400) // past io.ReadAll's first buffer
	w, err := d.Create("doc")
	require.NoError(t, err)
	n, err := w.Write(want)
	require.NoError(t, err)
	assert.Equal(t, len(want), n)
	require.NoError(t, w.Close())

	r, err := d.Open("doc")
	require.NoError(t, err)
	got, err := io.ReadAll(r)
	require.NoError(t, err)
	assert.Equal(t, len(want), len(got))
	require.NoError(t, r.Close())
	require.NoError(t, d.Remove("doc"))
}

func TestStore_OpenMissingDocument(t *testing.T) {
	a := &belluiApp{uniqueID: "io.bellui.test.missing"}
	a.registerRepositories()
	d := makeStoreDocs(a.uniqueID, &store{a: a})
	_ = d.Remove("missing")
	_, err := d.Open("missing")
	assert.Error(t, err, "opening a missing document fails on every platform (#1666)")
}
