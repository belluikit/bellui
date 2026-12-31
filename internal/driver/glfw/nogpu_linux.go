//go:build !gl && !wasm

package glfw

import (
	"errors"
	"os/exec"

	"github.com/godbus/dbus/v5"

	"github.com/belluikit/bellui/v2"
)

// showMessage asks a program of the desktop to show text, as Linux has no
// dialog of its own. Without one it goes to the desktop's notifications.
func showMessage(title, text string) {
	for _, c := range messageCommands(title, text) {
		err := exec.Command(c[0], c[1:]...).Run()
		var exit *exec.ExitError
		if err == nil || (errors.As(err, &exit) && exit.ExitCode() == 1) {
			return // shown; 1 is a window closed without its button
		}
	}
	if err := notifyMessage(title, text); err != nil {
		bellui.LogError(text, err)
	}
}

// messageCommands are the programs to try, in order. No text is read as markup.
func messageCommands(title, text string) [][]string {
	return [][]string{
		{"zenity", "--error", "--no-markup", "--title=" + title, "--text=" + text},
		{"kdialog", "--title", title, "--error", text},
		{"xmessage", "-center", text},
	}
}

func notifyMessage(title, text string) error {
	conn, err := dbus.SessionBus() // shared, so it isn't closed
	if err != nil {
		return err
	}
	return conn.Object("org.freedesktop.Notifications", "/org/freedesktop/Notifications").Call(
		"org.freedesktop.Notifications.Notify", 0,
		title, uint32(0), "dialog-error", title, text, []string{}, map[string]dbus.Variant{}, int32(0),
	).Err
}
