package app

import (
	"fmt"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// scratchKey creates a key of the test's own under HKCU and returns its
// path and a handle to watch it with.
func scratchKey(t *testing.T) (string, registry.Key) {
	t.Helper()
	path := fmt.Sprintf(`Software\bellui-test-%d-%s`, os.Getpid(), t.Name())
	w, _, err := registry.CreateKey(registry.CURRENT_USER, path, registry.ALL_ACCESS)
	if err != nil {
		t.Fatal(err)
	}
	w.Close()
	t.Cleanup(func() { registry.DeleteKey(registry.CURRENT_USER, path) })
	k, err := registry.OpenKey(registry.CURRENT_USER, path, windows.KEY_NOTIFY|registry.QUERY_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	return path, k
}

func setValue(t *testing.T, path, value string) {
	t.Helper()
	w, err := registry.OpenKey(registry.CURRENT_USER, path, registry.SET_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if err := w.SetStringValue("v", value); err != nil {
		t.Fatal(err)
	}
}

func TestWatchKey_ReportsChangesUntilStopped(t *testing.T) {
	path, k := scratchKey(t)
	calls := make(chan struct{}, 16)
	stop, done, err := watchKey(k, func() { calls <- struct{}{} })
	if err != nil {
		t.Fatal(err)
	}

	for i := range 2 {
		setValue(t, path, fmt.Sprint(i))
		select {
		case <-calls:
		case <-time.After(5 * time.Second):
			t.Fatalf("change %d not reported", i)
		}
	}

	stop()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the watcher did not stop")
	}
	stop() // stopping twice is harmless
}

// A deleted key ends the watcher. RegNotifyChangeKeyValue then fails at
// once, and the loop ignored that and spun (#1820).
func TestWatchKey_EndsWhenTheKeyIsDeleted(t *testing.T) {
	path, k := scratchKey(t)
	var calls atomic.Int64
	stop, done, err := watchKey(k, func() { calls.Add(1) })
	if err != nil {
		t.Fatal(err)
	}

	select {
	case <-done:
		t.Fatal("the watcher ended before the key was deleted")
	case <-time.After(100 * time.Millisecond):
	}
	if err := registry.DeleteKey(registry.CURRENT_USER, path); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("the watcher is still running after the key was deleted (%d calls)", calls.Load())
	}
	if n := calls.Load(); n > 1 {
		t.Errorf("%d change calls for one deletion", n)
	}
	stop() // after the watcher ended: a no-op
}
