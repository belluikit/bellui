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
func TestStartAndReap_LeavesNoZombie(t *testing.T) {
	cmd := exec.Command("true")
	require.NoError(t, startAndReap(cmd))
	pid := cmd.Process.Pid

	deadline := time.Now().Add(5 * time.Second)
	for {
		var ws syscall.WaitStatus
		got, err := syscall.Wait4(pid, &ws, syscall.WNOHANG, nil)
		if err == syscall.ECHILD {
			return // already collected by startAndReap's Wait
		}
		require.NoError(t, err)
		if got == pid {
			t.Fatal("the child exited and nobody had collected it: a zombie")
		}
		if time.Now().After(deadline) {
			t.Fatal("the child never exited")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
