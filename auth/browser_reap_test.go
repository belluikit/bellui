//go:build !windows && !wasm

package auth

import (
	"os/exec"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// #1812: the browser launcher's process is waited for. A started command
// nobody waits for stays a zombie until the app exits, one per sign-in.
//
// The test watches the child with kill(pid, 0), which succeeds while it
// exists, zombie included, and fails with ESRCH once it has been collected.
// It must not wait for the child itself: doing so collected it before
// startAndReap's goroutine could, and read as a zombie (#1865).
func TestStartAndReap_LeavesNoZombie(t *testing.T) {
	cmd := exec.Command("true")
	require.NoError(t, startAndReap(cmd))
	pid := cmd.Process.Pid

	deadline := time.Now().Add(5 * time.Second)
	for {
		err := syscall.Kill(pid, 0)
		if err == syscall.ESRCH {
			return // collected by startAndReap's Wait
		}
		require.NoError(t, err)
		if time.Now().After(deadline) {
			t.Fatal("the child still exists after 5 s: nobody collected it, so it is a zombie")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
