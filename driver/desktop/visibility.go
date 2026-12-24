package desktop

// AppVisibilityDriver describes drivers that know whether the user has put the
// whole app out of sight, and can tell when that changes. It is the moment for
// an app to pause work nobody can see. Reach it from the running app via
//
//	bellui.CurrentApp().Driver().(desktop.AppVisibilityDriver)
//
// The app is hidden while none of its windows can be seen, because each one is
//
//   - minimized, or owned by a minimized window (see [ChildWindow]), or
//   - hidden with [bellui.Window.Hide], as an app that lives in the system tray
//     does,
//
// or because the user hid the app itself (Hide on macOS, Cmd-H). It is shown
// again as soon as one window can be seen.
//
// Losing the focus does not hide an app; the hooks of [bellui.Lifecycle] report
// that. Neither does a window of another app covering this one, nor switching to
// another virtual desktop, though some X11 window managers minimize the windows
// of the desktop they leave.
//
// On Linux Wayland an app is never told that a window was minimized: the
// protocol has no such event. There only [bellui.Window.Hide] hides the app.
//
// The GLFW driver implements it on macOS, Windows and Linux. Mobile and web
// drivers do not; on mobile the [bellui.Lifecycle] foreground hooks report the
// app going off screen.
//
// Since: 1.19
type AppVisibilityDriver interface {
	// AppHidden reports whether the app is hidden, as last told to the
	// listeners. It is false until the app has shown its first window. Call on
	// the main goroutine.
	AppHidden() bool

	// AddAppHiddenListener registers fn to be called on the main goroutine with
	// true when the app becomes hidden and with false when it is shown again.
	// Hiding one window and showing another in the same step reports nothing,
	// and neither does quitting. It returns a remove function; multiple
	// listeners may be registered. Call on the main goroutine.
	AddAppHiddenListener(fn func(hidden bool)) (remove func())
}
