//go:build linux || freebsd || openbsd || netbsd

package glfw

import "C"

import (
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/belluikit/bellui/v2"
)

var inhibitCookie uint32

func setDisableScreenBlank(disable bool) {
	conn, err := dbus.SessionBus() // shared connection, don't close
	if err != nil {
		bellui.LogError("Unable to connect to session D-Bus", err)
		return
	}

	if !disable {
		if inhibitCookie != 0 {
			obj := conn.Object("org.freedesktop.ScreenSaver", "/org/freedesktop/ScreenSaver")
			call := obj.Call("org.freedesktop.ScreenSaver.UnInhibit", 0, inhibitCookie)
			if call.Err != nil {
				bellui.LogError("Failed to send message to bus", call.Err)
			}
			inhibitCookie = 0
		}
		return
	}

	if inhibitCookie != 0 {
		return
	}
	obj := conn.Object("org.freedesktop.ScreenSaver", "/org/freedesktop/ScreenSaver")
	call := obj.Call("org.freedesktop.ScreenSaver.Inhibit", 0, bellui.CurrentApp().Metadata().ID,
		"App disabled screensaver")
	if call.Err == nil {
		inhibitCookie = call.Body[0].(uint32)
	} else {
		bellui.LogError("Failed to send message to bus", call.Err)
	}
}

func (d *gLDriver) DoubleTapDelay() time.Duration {
	return desktopDefaultDoubleTapDelay
}
