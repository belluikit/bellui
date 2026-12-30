//go:build !gl

package webgpu

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/webgpu/wgpu"
)

// The Devices here have GPU handles that are never used, only passed on.
func sharingDevice(t *testing.T) *Device {
	t.Helper()
	d := &Device{}
	if sharedGPU != nil {
		sharedGPU.join(d)
		return d
	}
	d.instance, d.adapter, d.device, d.queue = &wgpu.Instance{}, &wgpu.Adapter{}, &wgpu.Device{}, &wgpu.Queue{}
	d.offerShare()
	return d
}

func TestShare_LastToLeaveReleases(t *testing.T) {
	t.Cleanup(func() { sharedGPU = nil })
	a, b := sharingDevice(t), sharingDevice(t)
	assert.Same(t, a.device, b.device)

	a.leaveShare()
	assert.Nil(t, a.device, "Destroy would release what b draws with")
	assert.Nil(t, a.instance)
	assert.NotNil(t, b.device)
	assert.Same(t, b.device, sharingDevice(t).device, "b still offers it")
	sharedGPU.users-- // that third one goes

	b.leaveShare()
	assert.NotNil(t, b.device, "the last one releases it")
	assert.Nil(t, sharedGPU)
}

func TestShare_LostDeviceIsReplacedOnce(t *testing.T) {
	t.Cleanup(func() { sharedGPU = nil })
	a, b := sharingDevice(t), sharingDevice(t)

	a.abandonShare()
	a.leaveShare()
	a2 := sharingDevice(t)
	assert.NotSame(t, b.device, a2.device, "a got the lost device again")

	b.abandonShare() // it notices later, with the new one already there
	b.leaveShare()
	assert.Same(t, a2.device, sharingDevice(t).device, "b dropped the new device")
}

func TestShare_DeviceOfItsOwn(t *testing.T) {
	d := &Device{device: &wgpu.Device{}}
	d.leaveShare()
	d.abandonShare()
	assert.NotNil(t, d.device)
}

func TestChooseAlphaMode(t *testing.T) {
	both := []wgpu.CompositeAlphaMode{wgpu.CompositeAlphaModeOpaque, wgpu.CompositeAlphaModePremultiplied}
	assert.Equal(t, wgpu.CompositeAlphaModeOpaque, chooseAlphaMode(both, false))
	assert.Equal(t, wgpu.CompositeAlphaModePremultiplied, chooseAlphaMode(both, true))
	assert.Equal(t, wgpu.CompositeAlphaModeOpaque, chooseAlphaMode(both[:1], true), "a surface that can't")
}
