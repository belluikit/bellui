//go:build !ci && !wasm && !android && !ios && !mobile && (linux || openbsd || freebsd || netbsd) && !tinygo && !noos && !tamago

package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/belluikit/bellui/v2"
)

// A notification that closes before it is tracked is cleaned up when it is:
// its close used to be dropped, leaking its callback token and temp icon
// (#1819).
func TestNotifyClosedBeforeTracked(t *testing.T) {
	a := NewWithID("io.bellui.test1819").(*belluiApp)
	icon := filepath.Join(t.TempDir(), "icon.png")
	if err := os.WriteFile(icon, []byte("png"), 0o600); err != nil {
		t.Fatal(err)
	}
	token := a.registerNotifyCallbacks(&bellui.NotificationOptions{OnTapped: func() {}})
	if token == 0 {
		t.Fatal("no callback token registered: the test measures nothing")
	}

	a.handleNotifyClosed(4711) // the close wins the race
	a.trackNotify(4711, notifyEntry{token: token, iconPath: icon})

	notifyStateMu.Lock()
	_, tracked := notifyState[4711]
	notifyStateMu.Unlock()
	if tracked {
		t.Error("a closed notification is still tracked")
	}
	if _, err := os.Stat(icon); !os.IsNotExist(err) {
		t.Errorf("its temp icon is still there: %v", err)
	}
	a.notifyMu.Lock()
	_, registered := a.notifyHandlers[token]
	a.notifyMu.Unlock()
	if registered {
		t.Error("its callback token is still registered")
	}

	// Other apps' closes are kept only up to the bound.
	for id := uint32(1); id <= 3*maxClosedEarly; id++ {
		a.handleNotifyClosed(10000 + id)
	}
	notifyStateMu.Lock()
	kept := len(closedEarly)
	notifyStateMu.Unlock()
	if kept > maxClosedEarly {
		t.Errorf("%d early closes kept, want at most %d", kept, maxClosedEarly)
	}
}
