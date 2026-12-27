package repository

import (
	"bytes"
	"errors"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/storage"
	"github.com/belluikit/bellui/v2/storage/repository"
)

var errCommit = errors.New("commit failed")

// commitOnClose is an in-memory repository whose writers fail when they
// close, as a content:// stream or a buffered writer can.
type commitOnClose struct{ *InMemoryRepository }

type failingCloseWriter struct{ bellui.URIWriteCloser }

func (w failingCloseWriter) Close() error {
	w.URIWriteCloser.Close()
	return errCommit
}

func (r commitOnClose) Writer(u bellui.URI) (bellui.URIWriteCloser, error) {
	w, err := r.InMemoryRepository.Writer(u)
	if err != nil {
		return nil, err
	}
	return failingCloseWriter{w}, nil
}

// countingReads is an in-memory repository that counts its readers' Closes.
type countingReads struct {
	*InMemoryRepository
	opened, closed *atomic.Int64
}

type countedReader struct {
	bellui.URIReadCloser
	closed *atomic.Int64
}

func (r countedReader) Close() error {
	r.closed.Add(1)
	return r.URIReadCloser.Close()
}

func (r countingReads) Reader(u bellui.URI) (bellui.URIReadCloser, error) {
	rc, err := r.InMemoryRepository.Reader(u)
	if err != nil {
		return nil, err
	}
	r.opened.Add(1)
	return countedReader{rc, r.closed}, nil
}

// refusingWriter is an in-memory repository that will not open a writer.
type refusingWriter struct{ *InMemoryRepository }

func (refusingWriter) Writer(bellui.URI) (bellui.URIWriteCloser, error) {
	return nil, errCommit
}

func mustURI(t *testing.T, s string) bellui.URI {
	t.Helper()
	u, err := storage.ParseURI(s)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// A destination that fails when it closes is not written: Copy reports it,
// and Move keeps the source. Move deleted the source before the close and
// ignored its error, losing the data (#1817).
func TestGenericCopyMove_DestinationFailingOnClose(t *testing.T) {
	src := NewInMemoryRepository("src1817")
	repository.Register("src1817", src)
	repository.Register("dst1817", commitOnClose{NewInMemoryRepository("dst1817")})
	src.Data["/a.txt"] = []byte("precious")
	from, to := mustURI(t, "src1817:///a.txt"), mustURI(t, "dst1817:///a.txt")

	if err := repository.GenericCopy(from, to); !errors.Is(err, errCommit) {
		t.Errorf("GenericCopy err = %v, want %v", err, errCommit)
	}
	if err := repository.GenericMove(from, to); !errors.Is(err, errCommit) {
		t.Errorf("GenericMove err = %v, want %v", err, errCommit)
	}
	if got, ok := src.Data["/a.txt"]; !ok || string(got) != "precious" {
		t.Errorf("source after a failed move = %q (present %v), want it kept", got, ok)
	}
}

// The source reader is closed whatever fails; Move leaked it when the
// destination's writer would not open.
func TestGenericCopyMove_ClosesTheSource(t *testing.T) {
	var opened, closed atomic.Int64
	mem := NewInMemoryRepository("rsrc1817")
	repository.Register("rsrc1817", countingReads{mem, &opened, &closed})
	repository.Register("rdst1817", refusingWriter{NewInMemoryRepository("rdst1817")})
	mem.Data["/a.txt"] = []byte("x")
	from, to := mustURI(t, "rsrc1817:///a.txt"), mustURI(t, "rdst1817:///a.txt")

	if err := repository.GenericMove(from, to); err == nil {
		t.Fatal("GenericMove to a refusing writer succeeded")
	}
	if err := repository.GenericCopy(from, to); err == nil {
		t.Fatal("GenericCopy to a refusing writer succeeded")
	}
	if o, c := opened.Load(), closed.Load(); o == 0 || o != c {
		t.Errorf("source readers opened %d, closed %d", o, c)
	}
	if _, ok := mem.Data["/a.txt"]; !ok {
		t.Error("the source was deleted by a move that failed")
	}
}

// Writes to a fresh entry grow it: the growth check read the number of
// entries, so a 1-byte write panicked (#1817).
func TestInMemoryWrite_GrowsTheEntry(t *testing.T) {
	m := NewInMemoryRepository("w1817")
	repository.Register("w1817", m)
	u := mustURI(t, "w1817:///f")
	w, err := m.Writer(u)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"a", "", "bcd", strings.Repeat("e", 1000)} {
		if n, err := w.Write([]byte(p)); err != nil || n != len(p) {
			t.Fatalf("Write(%d bytes) = %d, %v", len(p), n, err)
		}
	}
	w.Close()
	if want := "abcd" + strings.Repeat("e", 1000); !bytes.Equal(m.Data["/f"], []byte(want)) {
		t.Errorf("entry holds %d bytes, want %d", len(m.Data["/f"]), len(want))
	}
}

// A file without an extension is text only if its start is: valid UTF-8 and
// no control bytes. Only the first line was checked (#1817).
func TestMimeType_SniffsTheStart(t *testing.T) {
	m := NewInMemoryRepository("mime1817")
	repository.Register("mime1817", m)
	// A run that ends on byte 512 halfway through a rune is still text.
	cut := strings.Repeat("a", 511) + "é" + "rest"
	for body, want := range map[string]string{
		strings.Repeat("\xff", 70<<10):           "application/octet-stream",
		"ok\n" + strings.Repeat("\x00\x01", 100): "application/octet-stream",
		"ok\n\x00":                               "application/octet-stream",
		"plain text\nwith lines\tand tabs\r\n":   "text/plain",
		"héllo wörld":                            "text/plain",
		cut:                                      "text/plain",
		"":                                       "text/plain",
	} {
		m.Data["/noext"] = []byte(body)
		if got := mustURI(t, "mime1817:///noext").MimeType(); got != want {
			t.Errorf("MimeType of %q… = %q, want %q", body[:min(len(body), 12)], got, want)
		}
	}
}
