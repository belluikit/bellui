// The file repository is local files only off wasm; there file:// is
// IndexedDB (see file_test.go).
//go:build !wasm

package repository

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/belluikit/bellui/v2/storage"
	"github.com/belluikit/bellui/v2/storage/repository"
)

// Copy and Move from a file to another scheme write through that scheme's
// repository. They wrote a local file at the destination's path, and left
// the destination empty (#1817).
func TestFileRepository_CopyMoveToAnotherScheme(t *testing.T) {
	repository.Register("file", NewFileRepository())
	mem := NewInMemoryRepository("fmem1817")
	repository.Register("fmem1817", mem)
	dir := t.TempDir()

	for _, op := range []string{"copy", "move"} {
		srcPath := filepath.Join(dir, op+".txt")
		if err := os.WriteFile(srcPath, []byte(op+" me"), 0o644); err != nil {
			t.Fatal(err)
		}
		dstPath := filepath.ToSlash(filepath.Join(dir, op+"-dst.txt"))
		from := storage.NewFileURI(srcPath)
		to := mustURI(t, "fmem1817://"+dstPath)
		var err error
		if op == "copy" {
			err = storage.Copy(from, to)
		} else {
			err = storage.Move(from, to)
		}
		if err != nil {
			t.Fatalf("%s: %v", op, err)
		}
		if got := mem.Data[to.Path()]; string(got) != op+" me" {
			t.Errorf("%s: destination holds %q, want %q", op, got, op+" me")
		}
		if _, err := os.Stat(filepath.FromSlash(to.Path())); err == nil {
			t.Errorf("%s wrote a local file at the destination's path", op)
		}
		_, err = os.Stat(srcPath)
		if op == "move" && err == nil {
			t.Error("move left the source in place")
		}
		if op == "copy" && err != nil {
			t.Errorf("copy removed the source: %v", err)
		}
	}
}
