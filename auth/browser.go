package auth

import (
	"os/exec"
	"runtime"
)

// openBrowser opens the given URL in the user's default browser. It is a
// package variable so tests can capture the URL instead.
var openBrowser = openDefaultBrowser

func openDefaultBrowser(url string) error {
	switch runtime.GOOS {
	case "darwin":
		return startAndReap(exec.Command("open", url))
	case "windows":
		return startAndReap(exec.Command("rundll32", "url.dll,FileProtocolHandler", url))
	default:
		return startAndReap(exec.Command("xdg-open", url))
	}
}

// startAndReap starts cmd and waits for it in the background, so its exit is
// collected: a started command nobody waits for stays a zombie process until
// the app exits, one per sign-in (#1812).
func startAndReap(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
