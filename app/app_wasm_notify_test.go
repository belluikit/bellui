//go:build !ci && wasm

package app

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/belluikit/bellui/v2"
)

// The first notification after the user grants permission is shown. The
// browser answers requestPermission later, and the callback was released
// as SendNotification returned, so the answer was dropped (#1819).
func TestSendNotification_ShownAfterPermissionGranted(t *testing.T) {
	js.Global().Call("eval", `
		window.__shown = [];
		window.__savedNotification = window.Notification;
		window.Notification = function(title, opts) { window.__shown.push(title); };
		window.Notification.permission = "default";
		window.Notification.requestPermission = function(cb) {
			setTimeout(function() { cb("granted"); }, 10);
		};
	`)
	defer js.Global().Call("eval", `window.Notification = window.__savedNotification;`)

	a := NewWithID("io.bellui.test1819").(*belluiApp)
	a.SendNotification(bellui.NewNotification("first", "after permission"))

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && js.Global().Get("__shown").Length() == 0 {
		time.Sleep(10 * time.Millisecond) // lets the browser's event loop run
	}
	if n := js.Global().Get("__shown").Length(); n != 1 {
		t.Fatalf("%d notifications shown, want 1", n)
	}
	if got := js.Global().Get("__shown").Index(0).String(); got != "first" {
		t.Errorf("shown %q, want %q", got, "first")
	}
}
