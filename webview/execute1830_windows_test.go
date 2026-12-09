//go:build windows && !race

package webview

// !race for the same reason as webview2call_windows_test.go: the fake core
// is a Go allocation reached through raw addresses, which checkptr refuses.

import (
	"encoding/json"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

// A script the engine never runs still answers its caller: with a NUL in
// it, or with ExecuteScript failing, the callback waited until Destroy
// (#1830).
func TestExecute_AnswersWhenTheScriptDoesNotRun(t *testing.T) {
	const eFail = 0x80004005
	calls := 0
	failing := syscall.NewCallback(func(this, script, handler uintptr) uintptr {
		calls++
		return eFail
	})
	var vtbl [64]uintptr
	vtbl[coreExecuteScript] = failing
	core := &struct{ vtbl *[64]uintptr }{&vtbl}

	for _, tc := range []struct{ name, js, want string }{
		{"nul", "1\x002", "cannot pass the script"},
		{"failing engine", "1+1", "ExecuteScript failed (0x80004005)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := New("")
			w.state, w.core = winReady, comObject(uintptr(unsafe.Pointer(core)))
			defer func() { w.state, w.core = winIdle, 0 }() // nothing real to destroy
			var got error
			answered := false
			w.eval.pending = map[uint64]func(json.RawMessage, error){
				7: func(_ json.RawMessage, err error) { answered, got = true, err },
			}
			w.execute(tc.js, 7)
			if !answered {
				t.Fatal("the callback was not called")
			}
			if got == nil || !strings.Contains(got.Error(), tc.want) {
				t.Errorf("error %v, want one saying %q", got, tc.want)
			}
		})
	}
	if calls != 1 {
		t.Errorf("the engine was asked %d times, want once (never for the NUL)", calls)
	}
}
