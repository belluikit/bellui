// Package v2mode turns the v2 prototype's rules on by build tag, so one app
// can be built each way and compared. Behind docs/design/v2-foundation.md.
// Not for merge.
package v2mode

import (
	"runtime"
	"strings"
	"sync"

	"github.com/belluikit/bellui/internal/thread"
)

var (
	mu     sync.Mutex
	counts = map[string]int{}
)

// Check records a call from a goroutine that isn't the owner, by the first
// caller outside the base types.
func Check() {
	if !thread.IsMainGoroutine() {
		wrong()
	}
}

//go:noinline
func wrong() {
	var pcs [24]uintptr
	fr := runtime.CallersFrames(pcs[:runtime.Callers(3, pcs[:])])
	var path []string
	for len(path) < 3 {
		f, more := fr.Next()
		path = append(path, f.Function[strings.LastIndex(f.Function, "/")+1:])
		if !more {
			break
		}
	}
	mu.Lock()
	counts[strings.Join(path, " < ")]++
	mu.Unlock()
}

// Wrong returns the calls Check recorded.
func Wrong() map[string]int {
	mu.Lock()
	defer mu.Unlock()
	out := make(map[string]int, len(counts))
	for k, v := range counts {
		out[k] = v
	}
	return out
}

// Reset forgets them.
func Reset() { mu.Lock(); counts = map[string]int{}; mu.Unlock() }
