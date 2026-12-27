package async_test

import (
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/belluikit/bellui/v2/internal/async"
)

// #1814: Close with values still waiting for a reader leaves them for one,
// parked rather than spinning, and a second Close is harmless.
func TestUnboundedChan_close(t *testing.T) {
	const n = 100

	t.Run("any", func(t *testing.T) {
		ch := async.NewUnboundedChan[int]()
		for i := 0; i < n; i++ {
			ch.In() <- i
		}
		ch.Close()
		assertParkedInClosed(t, "UnboundedChan")

		got := 0
		for v := range ch.Out() {
			if v != got {
				t.Fatalf("value %d came out as %d", got, v)
			}
			got++
		}
		if got != n {
			t.Fatalf("a reader after Close got %d values, want %d", got, n)
		}
	})

	t.Run("struct{}", func(t *testing.T) {
		ch := async.NewUnboundedStructChan()
		for i := 0; i < n; i++ {
			ch.In() <- struct{}{}
		}
		ch.Close()
		assertParkedInClosed(t, "UnboundedStructChan")

		got := 0
		for range ch.Out() {
			got++
		}
		if got != n {
			t.Fatalf("a reader after Close got %d tokens, want %d", got, n)
		}
	})
}

// #1814: a second Close neither blocks nor panics. The first one's goroutine
// stops listening for Close and then closes the channel Close sends on, so a
// second blocked forever before that and panicked after it.
func TestUnboundedChan_closeTwice(t *testing.T) {
	t.Run("any", func(t *testing.T) {
		ch := async.NewUnboundedChan[int]()
		ch.In() <- 1
		ch.Close()
		closeAgain(t, ch.Close)
		for range ch.Out() {
		}
		closeAgain(t, ch.Close)
	})
	t.Run("struct{}", func(t *testing.T) {
		ch := async.NewUnboundedStructChan()
		ch.In() <- struct{}{}
		ch.Close()
		closeAgain(t, ch.Close)
		for range ch.Out() {
		}
		closeAgain(t, ch.Close)
	})
}

func closeAgain(t *testing.T, close func()) {
	t.Helper()
	done := make(chan any, 1)
	go func() {
		defer func() { done <- recover() }()
		close()
	}()
	select {
	case r := <-done:
		if r != nil {
			t.Fatalf("a second Close panicked: %v", r)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("a second Close blocked")
	}
}

// assertParkedInClosed waits for the goroutine of a closed channel of the
// named type to reach closed, and fails unless it waits there on a send. One
// that loops on a select with a default stays running or runnable, and keeps
// a core busy until a reader comes.
func assertParkedInClosed(t *testing.T, typ string) {
	t.Helper()
	frame := "async.(*" + typ
	var state string
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		buf := make([]byte, 1<<20)
		buf = buf[:runtime.Stack(buf, true)]
		state = ""
		for _, g := range strings.Split(string(buf), "\n\n") {
			// The frame is the type's own, not its generic instantiation's
			// shape, so match the method name after it.
			if i := strings.Index(g, frame); i >= 0 && strings.Contains(g[i:], ").closed(") {
				state = g[:strings.Index(g, "\n")]
				break
			}
		}
		if strings.Contains(state, "[chan send") {
			return
		}
	}
	t.Fatalf("the %s goroutine never parked in closed; last seen as %q", typ, state)
}
