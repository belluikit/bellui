//go:build !ci && wasm

package app

import (
	"syscall/js"
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/stretchr/testify/assert"
)

// postingDriver keeps what is posted to the main goroutine.
type postingDriver struct {
	bellui.Driver
	posted []func()
}

func (d *postingDriver) DoFromGoroutine(f func(), _ bool) { d.posted = append(d.posted, f) }

type postingApp struct {
	settingsOnlyApp
	drv *postingDriver
}

func (a *postingApp) Driver() bellui.Driver     { return a.drv }
func (a *postingApp) Settings() bellui.Settings { return a.set }

// The browser waits for the callback that tells of a light or dark change, so
// the callback must only post the work: a listener that waits for the main
// loop inside it froze the page for good (#2149).
func TestThemeChange_IsPostedNotRunInTheCallback(t *testing.T) {
	set, applied := &settings{}, 0
	set.AddListener(func(bellui.Settings) { applied++ })
	a := &postingApp{settingsOnlyApp{set: set}, &postingDriver{}}
	prev := bellui.CurrentApp()
	bellui.SetCurrentApp(a)
	t.Cleanup(func() { bellui.SetCurrentApp(prev) })

	themeChanged.Invoke(js.Global().Get("Object").New())
	assert.Zero(t, applied, "the change was applied inside the browser's callback")
	if assert.Len(t, a.drv.posted, 1) {
		a.drv.posted[0]()
		assert.Equal(t, 1, applied)
	}
}
