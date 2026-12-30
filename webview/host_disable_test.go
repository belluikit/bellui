package webview

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/test"
)

// TestHost_Disable pins the portable half of #1279: the state, the refusal to
// hand the page the keyboard, and that the paint does not dim the page. What
// the platform's own input does is each backend's, checked by
// hack/webdisableprobe.
func TestHost_Disable(t *testing.T) {
	test.NewTempApp(t)

	host, view := NewHost("")
	var d core.Disableable = host
	assert.False(t, d.Disabled())

	d.Disable()
	assert.True(t, d.Disabled())
	assert.True(t, view.inputOff)
	assert.False(t, host.FocusNativeView(), "a disabled page takes no keyboard")
	assert.False(t, view.TakeFocus())
	d.Disable()
	assert.True(t, d.Disabled(), "disabling twice is still disabled")

	var look core.DisabledLook = host
	assert.True(t, look.DrawsDisabledLook(), "the paint leaves a disabled page its look")

	d.Enable()
	assert.False(t, d.Disabled())
	assert.False(t, view.inputOff)
}

// A host disabled before it is attached stays disabled through it, and the
// state is the host's through a Destroy.
func TestHost_DisableBeforeAttach(t *testing.T) {
	test.NewTempApp(t)

	host, view := NewHost("")
	host.Disable()
	test.NewTempWindow(t, container.NewStack(host))
	assert.True(t, host.Disabled())
	view.Destroy()
	assert.True(t, host.Disabled())
}
