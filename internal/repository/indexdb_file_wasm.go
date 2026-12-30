//go:build wasm

package repository

import (
	"bytes"
	"context"
	"fmt"
	"syscall/js"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/storage"

	"github.com/hack-pad/go-indexeddb/idb"
)

var (
	blob       js.Value
	uint8Array js.Value
)

func init() {
	blob = js.Global().Get("Blob")
	uint8Array = js.Global().Get("Uint8Array")
}

var (
	_ bellui.URIReadCloser  = (*idbfile)(nil)
	_ bellui.URIWriteCloser = (*idbfile)(nil)
)

type idbfile struct {
	db       *idb.Database
	path     string
	parent   string
	isDir    bool
	parts    []any
	add      bool
	isAdding bool
	reader   *bytes.Reader // the content, once something has been read
}

func (f *idbfile) Close() error {
	return nil
}

func (f *idbfile) URI() bellui.URI {
	u, _ := storage.ParseURI(idbfileSchemePrefix + f.path)
	return u
}

// put stores a document's meta and content in one transaction, so that neither
// is there without the other, and waits for it. Waiting for one request and
// then the other missed the second's completion when it came first, which it
// does whenever something else is reading, and never returned (#1666).
func put(db *idb.Database, path string, meta map[string]any, content js.Value) error {
	txn, err := db.Transaction(idb.TransactionReadWrite, "meta", "data")
	if err != nil {
		return err
	}
	for store, v := range map[string]js.Value{"meta": js.ValueOf(meta), "data": content} {
		s, err := txn.ObjectStore(store)
		if err != nil {
			return err
		}
		if _, err := s.PutKey(js.ValueOf(path), v); err != nil {
			return err
		}
	}
	return txn.Await(context.Background())
}

func (f *idbfile) Write(data []byte) (int, error) {
	now := time.Now().UnixMilli()
	m := map[string]any{
		"parent": f.parent,
		"size":   0,
		"ctime":  now,
		"mtime":  now,
	}

	if f.add && !f.isAdding {
		meta, err := get(f.db, "meta", f.path)
		if err != nil {
			return 0, err
		}
		if !meta.IsUndefined() { // appending to what is not there creates it
			b, err := get(f.db, "data", f.path)
			if err != nil {
				return 0, err
			}
			stored, err := getBytes(b)
			if err != nil {
				return 0, err
			}
			f.parts = []any{stored}
			m["ctime"] = meta.Get("ctime").Int()
		}
		f.isAdding = true
	}

	a := uint8Array.New(len(data))
	n := js.CopyBytesToJS(a, data)
	f.parts = append(f.parts, a)
	b := blob.New(js.ValueOf(f.parts))

	m["size"] = b.Get("size").Int()

	if err := put(f.db, f.path, m, b); err != nil {
		return 0, err
	}
	return n, nil
}

// getBytes waits for blob's bytes, as a Uint8Array.
func getBytes(blob js.Value) (js.Value, error) {
	type result struct {
		buf js.Value
		err error
	}
	done := make(chan result, 1)
	ok := js.FuncOf(func(_ js.Value, args []js.Value) any {
		done <- result{buf: args[0]}
		return nil
	})
	defer ok.Release()
	failed := js.FuncOf(func(_ js.Value, args []js.Value) any {
		done <- result{err: js.Error{Value: args[0]}}
		return nil
	})
	defer failed.Release()

	blob.Call("arrayBuffer").Call("then", ok, failed)
	r := <-done
	if r.err != nil {
		return js.Undefined(), r.err
	}
	return uint8Array.New(r.buf), nil
}

func (f *idbfile) Read(data []byte) (int, error) {
	if f.reader == nil {
		content, err := f.content()
		if err != nil {
			return 0, err
		}
		f.reader = bytes.NewReader(content)
	}
	return f.reader.Read(data)
}

// content is the whole stored document.
func (f *idbfile) content() ([]byte, error) {
	b, err := get(f.db, "data", f.path)
	if err != nil {
		return nil, err
	}

	if b.IsUndefined() {
		return nil, fmt.Errorf("idbfile undefined")
	}

	if !b.InstanceOf(blob) {
		return nil, fmt.Errorf("returned object not of type blob")
	}

	buf, err := getBytes(b)
	if err != nil {
		return nil, err
	}
	content := make([]byte, buf.Get("length").Int())
	js.CopyBytesToGo(content, buf)
	return content, nil
}
