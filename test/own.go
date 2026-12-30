package test

import (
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
	if doOwner.Load() == id {
		return true
	}
	if _, ok := testGoroutines.Load(id); ok {
		if doOwner.Load() != 0 {
			switch probe {
			case "2":
				panic("bellui/test: the test uses a widget while another goroutine is inside bellui.Do: put the test's own calls inside bellui.DoAndWait")
			case "4", "5":
				doMutex.Lock() // until that call is done
				doMutex.Unlock() //nolint:staticcheck
			}
		}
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
		switch f.Function {
		case "testing.tRunner", "runtime.main":
			return true
		}
		// A benchmark's own goroutine, and not those of RunParallel.
		if strings.HasPrefix(f.Function, "testing.(*B).run") {
			return true
		}
		if !more {
			return false
		}
	}
}
