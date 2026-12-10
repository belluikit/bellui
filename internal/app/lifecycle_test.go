package app

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLifecycle(t *testing.T) {
	life := &Lifecycle{}

	// Not setting anything should not panic.
	assert.Nil(t, life.OnEnteredForeground())
	assert.Nil(t, life.OnExitedForeground())
	assert.Nil(t, life.OnStarted())
	assert.Nil(t, life.OnStopped())

	var entered, exited, start, stop, hookedStop, called bool
	life.InitEventQueue()
	go life.RunEventQueue(func(fn func(), _ bool) {
		fn()
	})
	life.QueueEvent(func() { called = true })
	life.SetOnEnteredForeground(func() { entered = true })
	life.OnEnteredForeground()()
	assert.True(t, entered)

	life.SetOnExitedForeground(func() { exited = true })
	life.OnExitedForeground()()
	assert.True(t, exited)

	life.SetOnStarted(func() { start = true })
	life.OnStarted()()
	assert.True(t, start)

	life.SetOnStopped(func() { stop = true })
	life.OnStopped()()
	assert.True(t, stop)

	stop = false
	life.SetOnStoppedHookExecuted(func() { hookedStop = true })
	life.OnStopped()()
	assert.True(t, stop && hookedStop)

	// Setting back to nil should not panic.
	life.SetOnEnteredForeground(nil)
	life.SetOnExitedForeground(nil)
	life.SetOnStarted(nil)
	life.SetOnStopped(nil)
	life.SetOnStoppedHookExecuted(nil)

	assert.Nil(t, life.OnEnteredForeground())
	assert.Nil(t, life.OnExitedForeground())
	assert.Nil(t, life.OnStarted())
	assert.Nil(t, life.OnStopped())

	life.WaitForEvents()
	life.DestroyEventQueue()
	assert.True(t, called)
}

// TestLifecycle_ShutdownWithoutQueue pins the pre-rebrand tracker #470 hardening: a Lifecycle
// whose event queue was never initialized (driver init failed before the
// queue existed) must shut down cleanly instead of panicking — the CI-runner
// failure mode was a SIGSEGV in WaitForEvents on top of the real error.
func TestLifecycle_ShutdownWithoutQueue(t *testing.T) {
	l := &Lifecycle{}
	assert.NotPanics(t, func() {
		l.WaitForEvents()
		l.DestroyEventQueue()
	})
}

// TestLifecycle_AddedHandlers pins #1863: handlers added through
// bellui.ObservableLifecycle run with the setter's single handler, whichever
// is set first, and each remove func takes away only its own handler.
func TestLifecycle_AddedHandlers(t *testing.T) {
	type hooks struct {
		name string
		set  func(*Lifecycle, func())
		add  func(*Lifecycle, func()) func()
		get  func(*Lifecycle) func()
	}
	for _, h := range []hooks{
		{"EnteredForeground", (*Lifecycle).SetOnEnteredForeground, (*Lifecycle).AddOnEnteredForeground, (*Lifecycle).OnEnteredForeground},
		{"ExitedForeground", (*Lifecycle).SetOnExitedForeground, (*Lifecycle).AddOnExitedForeground, (*Lifecycle).OnExitedForeground},
		{"Started", (*Lifecycle).SetOnStarted, (*Lifecycle).AddOnStarted, (*Lifecycle).OnStarted},
		{"Stopped", (*Lifecycle).SetOnStopped, (*Lifecycle).AddOnStopped, (*Lifecycle).OnStopped},
	} {
		t.Run(h.name, func(t *testing.T) {
			l := &Lifecycle{}
			var ran []string
			record := func(s string) func() { return func() { ran = append(ran, s) } }
			fire := func() []string {
				ran = nil
				if f := h.get(l); f != nil {
					f()
				}
				return ran
			}

			assert.Nil(t, h.get(l), "nothing registered")
			assert.NotNil(t, h.add(l, nil), "adding nil returns a usable remove")
			assert.Nil(t, h.get(l), "adding nil registers nothing")

			h.set(l, record("app-before"))
			removeA := h.add(l, record("a"))
			removeB := h.add(l, record("b"))
			assert.Equal(t, []string{"app-before", "a", "b"}, fire(), "added handlers keep the app's")

			h.set(l, record("app-after"))
			assert.Equal(t, []string{"app-after", "a", "b"}, fire(), "a later setter keeps the added ones")

			removeA()
			assert.Equal(t, []string{"app-after", "b"}, fire())
			removeA() // a second call does nothing, and does not remove b
			assert.Equal(t, []string{"app-after", "b"}, fire())

			h.set(l, nil)
			assert.Equal(t, []string{"b"}, fire(), "added handlers run with no app handler")
			removeB()
			assert.Nil(t, h.get(l), "nil once nothing is left")
		})
	}
}

func TestLifecycle_AddedStoppedRunsBeforeCleanup(t *testing.T) {
	l := &Lifecycle{}
	var ran []string
	l.SetOnStoppedHookExecuted(func() { ran = append(ran, "cleanup") })
	l.AddOnStopped(func() { ran = append(ran, "added") })
	l.SetOnStopped(func() { ran = append(ran, "app") })
	l.OnStopped()()
	assert.Equal(t, []string{"app", "added", "cleanup"}, ran)
}

func TestLifecycle_SameFuncAddedTwice(t *testing.T) {
	l := &Lifecycle{}
	n := 0
	f := func() { n++ }
	remove1 := l.AddOnStarted(f)
	l.AddOnStarted(f)
	remove1()
	l.OnStarted()()
	assert.Equal(t, 1, n, "removing one registration keeps the other")
}

func TestLifecycle_RemoveWhileRunning(t *testing.T) {
	l := &Lifecycle{}
	var ran []string
	var removeSecond func()
	l.AddOnStopped(func() { ran = append(ran, "first"); removeSecond() })
	removeSecond = l.AddOnStopped(func() { ran = append(ran, "second") })
	l.AddOnStopped(func() { ran = append(ran, "third") })
	l.OnStopped()()
	assert.Equal(t, []string{"first", "second", "third"}, ran,
		"a removal during a run takes effect next time, not under the running one")
	ran = nil
	l.OnStopped()()
	assert.Equal(t, []string{"first", "third"}, ran)
}

func TestLifecycle_AddFromManyGoroutines(t *testing.T) {
	l := &Lifecycle{}
	var wg sync.WaitGroup
	var n atomic.Int32
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			remove := l.AddOnExitedForeground(func() { n.Add(1) })
			if f := l.OnExitedForeground(); f == nil {
				t.Error("OnExitedForeground is nil with a handler added")
			}
			if i%2 == 0 {
				remove()
			}
		}()
	}
	wg.Wait()
	l.OnExitedForeground()()
	assert.Equal(t, int32(25), n.Load())
}
