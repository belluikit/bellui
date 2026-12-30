package repository

import (
	"io"
	"syscall/js"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/storage"
	"github.com/belluikit/bellui/v2/storage/repository"
)

func idbTestURI(t *testing.T, name string) bellui.URI {
	t.Helper()
	repo, err := NewIndexDBRepository()
	require.NoError(t, err)
	repository.Register("idbfile", repo)
	u, err := storage.ParseURI("idbfile:///" + name)
	require.NoError(t, err)
	require.NoError(t, storage.Delete(u))
	t.Cleanup(func() { _ = storage.Delete(u) })
	return u
}

func appendTo(t *testing.T, u bellui.URI, content string) {
	t.Helper()
	w, err := storage.Appender(u)
	require.NoError(t, err)
	_, err = w.Write([]byte(content))
	require.NoError(t, err)
	require.NoError(t, w.Close())
}

// Appending creates a missing document and adds to one that is there (#1666).
func TestIndexDBRepository_Append(t *testing.T) {
	u := idbTestURI(t, "append")
	appendTo(t, u, "one ")
	appendTo(t, u, "two")
	r, err := storage.Reader(u)
	require.NoError(t, err)
	got, err := io.ReadAll(r)
	require.NoError(t, err)
	assert.Equal(t, "one two", string(got))
}

func TestIndexDBRepository_ReaderInSmallSteps(t *testing.T) {
	u := idbTestURI(t, "steps")
	w, err := storage.Writer(u)
	require.NoError(t, err)
	_, err = w.Write([]byte("abcdefg"))
	require.NoError(t, err)
	require.NoError(t, w.Close())
	r, err := storage.Reader(u)
	require.NoError(t, err)
	var got []byte
	for {
		step := make([]byte, 3)
		n, err := r.Read(step)
		got = append(got, step[:n]...)
		if err == io.EOF {
			break
		}
		require.NoError(t, err)
		require.Less(t, len(got), 100)
	}
	assert.Equal(t, "abcdefg", string(got))
}

func TestIndexDBRepository_ReaderOfMissing(t *testing.T) {
	_, err := storage.Reader(idbTestURI(t, "missing"))
	assert.ErrorIs(t, err, storage.ErrNotExists)
}

// A blob the browser cannot read is an error, not a read that never returns.
func TestGetBytes_Rejected(t *testing.T) {
	blob := js.Global().Get("Object").New()
	arrayBuffer := js.FuncOf(func(js.Value, []js.Value) any {
		return js.Global().Get("Promise").Call("reject", js.Global().Get("Error").New("unreadable"))
	})
	defer arrayBuffer.Release()
	blob.Set("arrayBuffer", arrayBuffer)

	done := make(chan error, 1)
	go func() {
		_, err := getBytes(blob)
		done <- err
	}()
	select {
	case err := <-done:
		assert.ErrorContains(t, err, "unreadable")
	case <-time.After(5 * time.Second):
		t.Fatal("getBytes never returned")
	}
}

// Writing returns while something else reads. Two goroutines of an app may do
// both: a background save, and a dialog that lists documents.
func TestIndexDBRepository_WriteDuringReads(t *testing.T) {
	u := idbTestURI(t, "busy")
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		for {
			select {
			case <-stop:
				return
			default:
				_, _ = storage.Exists(u)
			}
		}
	}()
	done := make(chan error, 1)
	for i := range 50 {
		go func() {
			w, err := storage.Writer(u)
			if err == nil {
				_, err = w.Write([]byte("x"))
			}
			done <- err
		}()
		select {
		case err := <-done:
			require.NoError(t, err)
		case <-time.After(5 * time.Second):
			t.Fatalf("write %d never returned", i)
		}
	}
}
