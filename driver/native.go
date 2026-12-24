package driver

// NativeWindow is an extension interface for `bellui.Window` that gives access
// to platform-native features of application windows.
//
// Since: 1.0
type NativeWindow interface {
	// RunNative  provides a way to execute code within the platform-specific runtime context for a window.
	// The context types are defined in the `driver` package and the specific context passed will differ by platform.
	//
	// On a desktop it can be called from any goroutine, and the function runs on the one that called.
	// On Wayland a call from another goroutine than the main one waits for the main one,
	// so the main goroutine must not be waiting for the caller.
	RunNative(func(context any))
}

// AndroidContext is passed to the RunNative callback when it is executed on an Android device.
// The VM, Env and Ctx pointers are required to make various calls into JVM methods.
//
// Since: 1.0
type AndroidContext struct {
	VM, Env, Ctx uintptr
}

// AndroidWindowContext is passed to the NativeWindow.RunNative callback when it is executed
// on an Android device. The NativeWindow field is of type `*C.ANativeWindow`.
// The VM, Env and Ctx pointers are required to make various calls into JVM methods.
//
// Since: 1.0
type AndroidWindowContext struct {
	AndroidContext
	NativeWindow uintptr
}

// UnknownContext is passed to the RunNative callback when it is executed
// on devices or windows without special native context.
//
// Since: 1.0
type UnknownContext struct{}

// WindowsWindowContext is passed to the NativeWindow.RunNative callback
// when it is executed on a Microsoft Windows device.
//
// Since: 1.0
type WindowsWindowContext struct {
	// HWND is the window handle for the native window.
	HWND uintptr
}

// MacWindowContext is passed to the NativeWindow.RunNative callback
// when it is executed on a macOS device.
//
// Since: 1.0
type MacWindowContext struct {
	// NSWindow is the window handle for the native window.
	NSWindow uintptr
}

// X11WindowContext is passed to the NativeWindow.RunNative callback
// when it is executed on a device with the X11 windowing system.
//
// Since: 1.0
type X11WindowContext struct {
	// WindowHandle is the window handle for the native X11 window.
	WindowHandle uintptr
}

// WaylandWindowContext is passed to the NativeWindow.RunNative callback
// when it is executed on a device with the Wayland windowing system.
//
// Since: 1.0
type WaylandWindowContext struct {
	// WaylandSurface is the handle to the native Wayland surface.
	WaylandSurface uintptr

	// ExportedHandle is an xdg-foreign export handle for the window's toplevel
	// (empty when the compositor does not support xdg-foreign). It is suitable as
	// an xdg-foreign parent reference, e.g. an XDG portal parent_window of the
	// form "wayland:<ExportedHandle>". Computing it exports the toplevel and is
	// cached for the window's lifetime.
	//
	// Since: 1.0
	ExportedHandle string
}
