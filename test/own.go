package test

import (
	"runtime"
	"strings"
	"sync"

	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/thread"
)

// testGoroutines are the goroutines found to run a test. IDs are not reused.
var testGoroutines sync.Map

// ownsWidgets reports whether the calling goroutine may use widgets under the
// test driver. That has no event loop, so the owner is the goroutine of the test
// itself, or of a program's main function, and whoever is inside bellui.Do. A
// test is run on a goroutine of its own, and so is each of its subtests while it
// waits for them, so what tells one is what started it.
func ownsWidgets() bool {
	id := thread.GoroutineID()
	owner := doOwner.Load()
	if owner == id {
		return true
	}
	if !isTestGoroutine() {
		return false
	}
	if owner != 0 {
		awaitRunning() // the test waited when that call began, and goes on now
	}
	return true
}

// isTestGoroutine reports whether the calling goroutine runs a test, or a program's
// main function.
func isTestGoroutine() bool {
	id := thread.GoroutineID()
	if _, ok := testGoroutines.Load(id); ok {
		return true
	}
	if !runsTest() {
		return false
	}
	testGoroutines.Store(id, struct{}{})
	return true
}

func runsTest() bool {
	frames := own.Stack(1)
	for {
		f, more := frames.Next()
		if startsTest(f) {
			return true
		}
		if !more {
			return false
		}
	}
}

// startsTest reports whether f is what a test, or a program's main function, is
// called by. A stack dump leaves runtime.main out.
func startsTest(f runtime.Frame) bool {
	switch f.Function {
	case "testing.tRunner", "runtime.main", "main.main":
		return true
	}
	// A benchmark's own goroutine, and not those of RunParallel.
	return strings.HasPrefix(f.Function, "testing.(*B).run")
}
