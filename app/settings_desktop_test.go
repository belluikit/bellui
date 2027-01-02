// Mirrors settings_desktop.go's own constraint — it is `!wasm` too, so without
// that term this test file joined the wasm test build and referenced symbols
// (ensureDirExists, the file-backed settings watcher) that do not exist there (#77).
//go:build !android && !ios && !mobile && !wasm && !tamago && !noos && !tinygo

package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
)

func TestEnsureDir(t *testing.T) {
	tmpDir := testPath("belluitest")

	ensureDirExists(tmpDir)
	if st, err := os.Stat(tmpDir); err != nil || !st.IsDir() {
		t.Error("Could not ensure directory exists")
	}

	os.Remove(tmpDir)
}

func TestWatchSettings(t *testing.T) {
	settings := &settings{}
	listener := make(chan bellui.Settings, 1)
	settings.AddListener(func(s bellui.Settings) {
		select {
		case listener <- s:
		default:
		}
	})

	settings.fileChanged() // simulate the settings file changing

	select {
	case <-listener:
	case <-time.After(100 * time.Millisecond):
		t.Error("Settings listener was not called")
	}
}

func TestWatchFile(t *testing.T) {
	path := testPath("bellui-temp-watch.txt")
	f, _ := os.Create(path)
	f.Close()
	defer os.Remove(path)

	called := make(chan any, 1)
	watcher := watchFile(path, func() {
		// Non-blocking: fsnotify can deliver more events than the buffer
		// holds, and the test driver serializes bellui.Do callbacks under a
		// mutex (pre-rebrand tracker #480) — a blocked send here would hold that mutex and
		// starve every later bellui.Do in the package (pre-rebrand tracker #492).
		select {
		case called <- true:
		default:
		}
	})
	if watcher == nil {
		assert.Fail(t, "Could not start watcher")
		return
	}
	// Close the watcher so its callback cannot fire into later tests that
	// reuse the same path (pre-rebrand tracker #492).
	defer watcher.Close()

	file, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	file.WriteString(" ")
	file.Close()

	select {
	case <-called:
	case <-time.After(watchTime):
		t.Error("File watcher callback was not called")
	}
}

func TestFileWatcher_FileDeleted(t *testing.T) {
	path := testPath("bellui-temp-watch.txt")
	f, err := os.Create(path)
	require.NoError(t, err)
	f.Close()
	defer os.Remove(path)

	called := make(chan any, 1)
	watcher := watchFile(path, func() {
		// Non-blocking for the same reason as in TestWatchFile: the
		// delete→recreate sequence can deliver several events, and a send
		// blocked inside bellui.Do would hold the test driver's Do mutex
		// forever (pre-rebrand tracker #492) — watcher.Close cannot unblock a channel send.
		select {
		case called <- true:
		default:
		}
	})
	if watcher == nil {
		assert.Fail(t, "Could not start watcher")
		return
	}

	defer watcher.Close()
	require.NoError(t, os.Remove(path))
	// Windows can keep a deleted file for a moment, and refuses to create one of
	// its name until then. The deletion itself makes no callback, so a refusal that
	// went unseen left nothing to wait for (#2190).
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		f, err := os.Create(path)
		if assert.NoError(c, err) {
			f.Close()
		}
	}, 5*time.Second, 10*time.Millisecond, "the deleted file could not be created again")

	select {
	case <-called:
	case <-time.After(watchTime):
		t.Error("File watcher callback was not called")
	}
}

// watchTime is how long a test waits for the watcher to report a change. It takes
// a few milliseconds, but a busy CI machine took over 100 (#2190).
const watchTime = 10 * time.Second

func testPath(child string) string {
	// TMPDIR would be more normal but fsnotify cannot watch that on macOS...
	return filepath.Join("testdata", child)
}
