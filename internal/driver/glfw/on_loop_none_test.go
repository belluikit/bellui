//go:build no_glfw || ci || mobile || wasm

package glfw

import (
	"testing"
	"time"
)

// Without a real loop, a test runs where it is.

func onLoop(*testing.T, func(*testing.T)) bool { return false }

func runOnLoop(t *testing.T, name string, test func(*testing.T)) bool {
	t.Helper()
	return t.Run(name, test)
}

func inLoop(f func()) { f() }

func afterTest(t *testing.T, f func()) { t.Cleanup(f) }

func pause(d time.Duration) { time.Sleep(d) }
