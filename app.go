package bellui

import (
	"net/url"
	"sync/atomic"

	"github.com/belluikit/bellui/v2/internal/apphook"
)

// An App is the definition of a graphical application.
// Apps can have multiple windows, by default they will exit when all windows
// have been closed. This can be modified using SetMaster or SetCloseIntercept.
// To start an application you need to call Run somewhere in your main function.
// Alternatively use the [ShowAndRun] function for your main window.
type App interface {
	// Create a new window for the application.
	// No window is the "master" by default: the application exits when its
	// last window closes. To make closing one particular window exit the
	// application, call SetMaster on it through the [MasterWindow] optional
	// interface (desktop only; it is a no-op on web and mobile).
	//
	// How additional windows are presented depends on the platform:
	//   - Desktop: each window is a real, independent OS window; any number
	//     can be shown concurrently.
	//   - Web (wasm): the first window owns the single browser canvas;
	//     additional windows are shown as draggable in-canvas windows overlaid
	//     on it (there is one HTML canvas, so they cannot be separate OS
	//     windows).
	//   - Mobile: windows form a stack and only the topmost visible one is
	//     shown at a time. Opening a window covers the previous one; closing it
	//     reveals the previous again.
	NewWindow(title string) Window

	// Icon returns the application icon, this is used in various ways
	// depending on operating system.
	// This is also the default icon for new windows.
	Icon() Resource

	// SetIcon sets the icon resource used for this application instance.
	SetIcon(Resource)

	// Run the application - this starts the event loop and waits until [App.Quit]
	// is called or the last window closes.
	// This should be called near the end of a main() function as it will block.
	Run()

	// Calling Quit on the application will cause the application to exit
	// cleanly, closing all open windows.
	//
	// On a phone or tablet the operating system owns the app's lifecycle, so
	// Quit keeps the windows and does what the platform allows:
	//   - Android: Quit leaves the app the way Back does on its root screen.
	//     The system decides whether the process ends; brought back, the app
	//     shows its windows as they were.
	//   - iOS: an app cannot quit itself (Apple advises against exit, which
	//     looks like a crash to the user). Quit logs that and the app keeps
	//     running.
	Quit()

	// Driver returns the driver that is rendering this application.
	// Typically not needed for day to day work, mostly internal functionality.
	Driver() Driver

	// UniqueID returns the application unique identifier, if set.
	// This must be set for use of the [App.Preferences]. see [NewWithID].
	UniqueID() string

	// Settings return the globally set settings, determining theme and so on.
	Settings() Settings

	// Preferences returns the application preferences, used for storing configuration and state
	Preferences() Preferences

	// Storage returns a storage handler specific to this application.
	Storage() Storage

	// Lifecycle returns a type that allows apps to hook in to lifecycle events.
	//
	// Since: 1.0
	Lifecycle() Lifecycle

	// Metadata returns the application metadata that was set at compile time.
	// The items of metadata are available after "bellui package" or when running "go run"
	// Building with "go build" may cause this to be unavailable.
	//
	// Since: 1.0
	Metadata() AppMetadata

	// Clipboard returns the system clipboard.
	//
	// Since: 1.0
	Clipboard() Clipboard
}

// CloudApp is an optional interface that an [App] can implement to support cloud services.
type CloudApp interface {
	// CloudProvider returns the current app cloud provider,
	// if one has been registered by the developer or chosen by the user.
	CloudProvider() CloudProvider
	// SetCloudProvider allows developers to specify how this application should integrate with cloud services.
	SetCloudProvider(CloudProvider)
}

// NotifierApp is an optional interface that an [App] can implement to support system notifications.
type NotifierApp interface {
	// SendNotification sends a system notification that will be displayed in the
	// operating system's notification area.
	SendNotification(*Notification)
}

// NotifierWithOptionsApp is an optional interface that an [App] can implement to
// support rich system notifications with click activation, inline action buttons
// and a per-notification icon (see [NotificationOptions]).
//
// It is asserted from the running app like the other optional interfaces
// ([CloudApp], [BadgeApp], …). Where a capability is not available the
// implementation degrades to a plain notification rather than dropping it, and
// callbacks that the platform cannot deliver simply never fire — so a caller can
// always send the rich form and rely on at least the title and content showing.
//
// Callback delivery is on the main goroutine and session-scoped; see
// [NotificationOptions].
//
// Since: 1.0
type NotifierWithOptionsApp interface {
	// SendNotificationWithOptions sends a rich system notification.
	SendNotificationWithOptions(*NotificationOptions)
}

// BadgeApp is an optional interface that an [App] can implement to display a
// count badge on its icon in the OS launcher: the dock icon on macOS, the
// taskbar button on Windows, the launcher entry on Linux desktops that
// support the Unity LauncherEntry protocol (KDE and others), and the home-screen
// app icon on iOS.
//
// It is best-effort — desktops without a badge affordance silently ignore it.
// Android and web apps do not satisfy this interface.
//
// Since: 1.0
type BadgeApp interface {
	// SetBadge sets the numeric badge on the app icon. A count of 0 (or less)
	// clears the badge. Call on the main goroutine.
	SetBadge(count int)
}

// LaunchAtLoginApp is an optional interface that an [App] can implement to
// control whether it starts automatically when the user logs in.
//
// This is a desktop capability (macOS, Windows, Linux); mobile and web apps do
// not satisfy this interface. It applies to installed applications — an
// unpackaged binary run from a build directory (e.g. "go run") registers a
// path that changes between builds, so enabling it there is of limited use, and
// on macOS the underlying service requires a bundled app (SetLaunchAtLogin
// returns an error when that is not the case).
//
// Since: 1.0
type LaunchAtLoginApp interface {
	// SetLaunchAtLogin enables or disables starting this app at user login,
	// returning an error if the change could not be applied (for example an
	// unbundled macOS binary, or insufficient permissions).
	SetLaunchAtLogin(enabled bool) error

	// LaunchAtLogin reports whether the app is currently registered to launch at
	// login. It returns false when the state cannot be determined.
	LaunchAtLogin() bool
}

// SingleInstanceApp is an optional interface that an [App] can implement to support
// single-instance mode with argument forwarding.
//
// When enabled, at most one process per application unique ID holds the "primary"
// role. A subsequent launch of the same app detects the running primary, forwards
// its command-line arguments to it, and reports that it is not the primary so the
// caller can exit without opening a second copy. This is the building block behind
// OS file-association and URL-scheme handling on Windows and Linux, where "open
// with" relaunches the binary with the target in the arguments.
//
// Since: 1.0
type SingleInstanceApp interface {
	// SetSingleInstance enables single-instance mode, keyed on the app's UniqueID.
	//
	// It reports whether this process became the primary instance. When primary is
	// false the arguments of this launch (os.Args[1:]) have already been forwarded to
	// the running primary, and the caller should exit without calling [App.Run] - no
	// driver or window has been created at this point, so there is no window flash.
	//
	// The onOpen callback is invoked on the main goroutine, with the arguments
	// forwarded from each subsequent launch that was redirected to this primary. It
	// may be nil to enable single-instance mode without receiving forwarded arguments.
	//
	// SetSingleInstance must be called before [App.Run]. It is idempotent: repeated
	// calls report the same role without rebinding. It returns an error if the app has
	// no unique ID (see [NewWithID]). On platforms that are inherently single-instance
	// (mobile, web) it is a no-op that reports primary true.
	//
	// Since: 1.0
	SetSingleInstance(onOpen func(args []string)) (primary bool, err error)
}

// OpenHandlerApp is an optional interface that an [App] can implement to be
// notified that it was launched — or, while already running, asked — to open a
// file or a URL. This is the receive half of OS "open with" / file-association
// and custom URL-scheme handling.
//
// A payload can arrive two ways: as the reason the app was launched (buffered
// and delivered once the app is running), or while the app is already running.
// The launch case works out of the box on every desktop platform and the web.
// The already-running case is automatic on macOS (Launch Services re-activates
// the instance); on Windows and Linux it is delivered through single-instance
// argument forwarding, so an app that also opts into [SingleInstanceApp] (which
// it does anyway to avoid opening a second copy) receives already-running
// "open with" events with no extra wiring.
//
// Both callbacks are invoked on the main goroutine, matching the model of other
// driver callbacks. Register them before [App.Run]. A nil callback clears the
// handler. On platforms without a delivery mechanism the setters are accepted
// but never fire (for example [SetOnFileOpened] on the web).
//
// Since: 1.0
type OpenHandlerApp interface {
	// SetOnFileOpened registers a callback fired with the URI of a file the app
	// was asked to open.
	SetOnFileOpened(func(URI))

	// SetOnURLOpened registers a callback fired with a URL the app was asked to
	// open (a custom scheme registered to the app, or a deep link).
	SetOnURLOpened(func(*url.URL))
}

// urlOpener is an unexported interface for apps that can open URLs.
type urlOpener interface {
	OpenURL(url *url.URL) error
}

// OpenURL opens a URL in the default browser application.
func OpenURL(url *url.URL) error {
	if a := CurrentApp(); a != nil {
		if opener, ok := a.(urlOpener); ok {
			return opener.OpenURL(url)
		}
	}
	return nil
}

// SendNotification sends a system notification via the current app, if it supports notifications.
func SendNotification(n *Notification) {
	if a := CurrentApp(); a != nil {
		if notifier, ok := a.(NotifierApp); ok {
			notifier.SendNotification(n)
		}
	}
}

// SendNotificationWithOptions sends a rich system notification (click activation,
// action buttons, custom icon) via the current app if it implements
// [NotifierWithOptionsApp]. If the app supports only plain notifications the call
// falls back to a basic title-and-content notification so it is never silently
// dropped; the callbacks and actions are lost in that case. It reports whether
// the rich form was delivered.
//
// Since: 1.0
func SendNotificationWithOptions(n *NotificationOptions) bool {
	a := CurrentApp()
	if a == nil || n == nil {
		return false
	}
	if rich, ok := a.(NotifierWithOptionsApp); ok {
		rich.SendNotificationWithOptions(n)
		return true
	}
	if notifier, ok := a.(NotifierApp); ok {
		notifier.SendNotification(&Notification{Title: n.Title, Content: n.Content})
	}
	return false
}

var app atomic.Pointer[App]

// SetCurrentApp is an internal function to set the app instance currently running.
func SetCurrentApp(current App) {
	app.Store(&current)
	apphook.SetStarted(current != nil)
}

// CurrentApp returns the current application, for which there is only 1 per process.
func CurrentApp() App {
	val := app.Load()
	if val == nil {
		LogError("Attempt to access current Bellui app when none is started", nil)
		return nil
	}
	return *val
}

// AppMetadata captures the build metadata for an application.
//
// Since: 1.0
type AppMetadata struct {
	// ID is the unique ID of this application, used by many distribution platforms.
	ID string
	// Name is the human friendly name of this app.
	Name string
	// Version represents the version of this application, normally following semantic versioning.
	Version string
	// Build is the build number of this app, some times appended to the version number.
	Build int
	// Icon contains, if present, a resource of the icon that was bundled at build time.
	Icon Resource
	// Release if true this binary was build in release mode
	// Since: 1.0
	Release bool
	// Custom contain the custom metadata defined either in manifest.pxf or on the compile command line
	// Since: 1.0
	Custom map[string]string
	// Migrations allows an app to opt into features before they are standard
	// Since: 1.0
	Migrations map[string]bool
}

// Lifecycle represents the various phases that an app can transition through.
//
// The foreground hooks follow input focus, so what "background" means
// depends on the platform:
//
//   - Android: exited when the activity pauses (onPause) — another activity,
//     even a translucent one such as the share sheet, took the screen's
//     focus, or the user left the app. Entered again when the activity
//     resumes with its window intact, or else once the new window has been
//     drawn.
//   - iOS: exited when the app resigns active (an incoming call, Control
//     Center, the app switcher, going home). Entered when it becomes active
//     again. Nothing is painted while the app is off screen.
//   - Desktop and web: exited when focus moves from the app's windows to
//     another application, and on Quit; entered when one of its windows
//     gains focus again. Focus moving between the app's own windows fires
//     neither. Nothing is suspended: the app keeps running and painting
//     while unfocused. To learn that the app went out of sight, its
//     windows minimized or the app hidden, use desktop.AppVisibilityDriver.
//
// On mobile, exiting the foreground is the moment to pause sensors and save
// state: the operating system may suspend the process soon after.
//
// Since: 1.0
type Lifecycle interface {
	// SetOnEnteredForeground hooks into the app becoming foreground and
	// gaining focus. See Lifecycle for what that means on each platform.
	SetOnEnteredForeground(func())
	// SetOnExitedForeground hooks into the app losing input focus and going
	// into the background. See Lifecycle for what that means on each platform.
	SetOnExitedForeground(func())
	// SetOnStarted hooks into an event that says the app is now running.
	//
	// It fires once per app run, not once per process. On Android, Back
	// closes the app and fires OnStopped while the process often lives on;
	// opening the app again is a new run in the same process and fires
	// OnStarted again, with package-level variables still holding what the
	// last run left. Setup that must happen once belongs before Run; what
	// OnStopped releases, OnStarted acquires again. A configuration change
	// that re-creates the activity is not a new run and fires neither.
	SetOnStarted(func())
	// SetOnStopped hooks into an event that says the app is no longer running.
	// See SetOnStarted for when the next run starts.
	//
	// The function runs on the main goroutine, so it can still read widgets, to
	// save what they hold. It must not wait there for a goroutine that calls
	// DoAndWait: each would wait for the other.
	SetOnStopped(func())
}

// ObservableLifecycle is an optional capability of a [Lifecycle]: each AddOn…
// method adds a handler that runs in addition to the one handler the matching
// SetOn… setter holds. A library can follow the app's lifecycle this way
// without taking the app's handler, and an app that sets its own handler
// later does not remove the library's.
//
// The handler a setter holds runs first, then the added handlers in the order
// they were added. Each AddOn… method returns a func that removes the handler
// it added; calling it again does nothing. Handlers may be added and removed
// from any goroutine, and they run where the setter's handler runs.
//
// Find it with a type assertion on App.Lifecycle(). Every Lifecycle that
// Bellui's own apps return implements it, the test app's included:
//
//	if ol, ok := app.Lifecycle().(bellui.ObservableLifecycle); ok {
//		remove := ol.AddOnStopped(saveState)
//		defer remove()
//	}
//
// Since: 1.16
type ObservableLifecycle interface {
	Lifecycle

	// AddOnEnteredForeground adds a handler for the app becoming foreground.
	AddOnEnteredForeground(func()) (remove func())
	// AddOnExitedForeground adds a handler for the app going into the
	// background.
	AddOnExitedForeground(func()) (remove func())
	// AddOnStarted adds a handler for the app starting a run.
	AddOnStarted(func()) (remove func())
	// AddOnStopped adds a handler for the app no longer running.
	AddOnStopped(func()) (remove func())
}
