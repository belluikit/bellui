package bellui

import "github.com/belluikit/bellui/v2/internal/thread"

// IsMainGoroutine reports whether the caller is running on the main (GUI) goroutine.
//
// The desktop and mobile drivers register the main goroutine during app
// initialization, so this is meaningful in the real run path. When no main
// goroutine has been registered, as under the test driver, it reports true for
// every goroutine in a mobile build and false in any other: a test can't use it
// to check that its work ran on main (see [RunOnMain]).
//
// Use this to branch between running work inline and marshalling it onto the main
// goroutine with [Do] or [DoAndWait]. [RunOnMain] composes the two for the common
// "run on main, inline if already there" case.
//
// Since: 1.0
func IsMainGoroutine() bool {
	return thread.IsMainGoroutine()
}

// RunOnMain runs fn on the main (GUI) goroutine and waits for it to complete.
// If the caller is already on the main goroutine — or no running app/driver is
// available (e.g. in unit tests) — fn runs inline. Otherwise it is dispatched via
// [DoAndWait].
//
// This is the safe primitive for code that may already be on the main goroutine:
// unlike calling [DoAndWait] directly, it never logs a "called from main goroutine"
// diagnostic or re-runs fn on a fresh goroutine. Prefer it when a single entry point
// is reached both from UI event handlers (already on main) and from background
// goroutines.
//
// Under the test driver fn runs on the goroutine that called, serialized with
// every other [Do], [DoAndWait] and RunOnMain, as there is no main goroutine to
// run it on. So a test can't assert which goroutine fn ran on. Assert what fn
// did, and run the tests with -race: a change made outside fn then shows as a
// race.
//
// Since: 1.0
func RunOnMain(fn func()) {
	if thread.IsMainGoroutine() {
		fn()
		return
	}
	a := CurrentApp()
	if a == nil || a.Driver() == nil {
		fn()
		return
	}
	DoAndWait(fn)
}

// DoAndWait is used to execute a specified function in the main Bellui runtime context.
// This is required when a background process wishes to adjust graphical elements of a running app.
// Developers should use this only from within goroutines they have created.
//
// One goroutine, the event loop, owns every widget and canvas object. Any other
// has to make its calls inside fn, getters and constructors included, and what
// one fn does is drawn together. Before [App.Run] the goroutine that builds the
// UI is the owner. A call from another goroutine can corrupt the UI, so an app
// built with the race detector or with the debug tag panics on it, and the
// message names the method and the line that called it. Other builds don't check.
//
// On macOS 26 and later each call can wait several milliseconds for the main
// loop to wake: AppKit delivers a wake posted from another thread late, on a
// grid of about 7 ms (macOS 15 wakes in under half a millisecond). Back-to-back
// calls from one goroutine then run at about 145 a second, so batch work into
// one call rather than making many in a row. See #1033.
//
// fn also runs while the app quits and after [App.Run] has returned, so what it
// reads or saves is not lost. What was asked for before the event loop ended runs
// on it. Later there is no loop, so fn runs on the goroutine that called, one such
// call at a time, and that goroutine owns the widgets meanwhile. No window is left
// by then. Code that follows App.Run and uses widgets does so beside such calls,
// so an app that has some ends its goroutines first.
//
// Since: 1.0
func DoAndWait(fn func()) {
	CurrentApp().Driver().DoFromGoroutine(fn, true)
}

// Do is used to execute a specified function in the main Bellui runtime context without waiting.
// This is required when a background process wishes to adjust graphical elements of a running app.
// Developers should use this only from within goroutines they have created and when the result does not have to
// be waited for.
//
// See [DoAndWait] for which calls need it and how a missing one is reported. On
// macOS 26 and later the function can run several milliseconds after the call.
// DoAndWait also says what happens to a call made while the app quits or later.
//
// Since: 1.0
func Do(fn func()) {
	CurrentApp().Driver().DoFromGoroutine(fn, false)
}
