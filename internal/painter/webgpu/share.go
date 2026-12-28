//go:build !gl

package webgpu

import (
	"github.com/belluikit/webgpu/wgpu"
)

// deviceOptions is how a painter's Device differs from that of a window that
// has its screen to itself.
type deviceOptions struct {
	// shared makes the Device use the GPU device of the others that share,
	// so a web page of many canvases has one (#2129).
	shared bool
	// seeThrough blends the surface with what is behind it.
	seeThrough bool
}

// gpuShare is a GPU device several Devices draw with, each on a surface of its
// own. Only the driver's goroutine touches it, as with any Device.
type gpuShare struct {
	instance *wgpu.Instance
	adapter  *wgpu.Adapter
	device   *wgpu.Device
	queue    *wgpu.Queue
	users    int
}

// sharedGPU is the one a new sharing Device joins: nil before the first, after
// the last, and once it is lost.
var sharedGPU *gpuShare

// join makes d use s.
func (s *gpuShare) join(d *Device) {
	s.users++
	d.share = s
	d.instance, d.adapter, d.device, d.queue = s.instance, s.adapter, s.device, s.queue
}

// offerShare lets the Devices made after d use its GPU device.
func (d *Device) offerShare() {
	sharedGPU = &gpuShare{instance: d.instance, adapter: d.adapter, device: d.device, queue: d.queue, users: 1}
	d.share = sharedGPU
}

// leaveShare is Destroy's: it keeps d from releasing what another Device still
// draws with. The last one to leave releases it.
func (d *Device) leaveShare() {
	s := d.share
	if s == nil {
		return
	}
	d.share = nil
	if s.users--; s.users > 0 {
		d.instance, d.adapter, d.device, d.queue = nil, nil, nil, nil
		return
	}
	if sharedGPU == s {
		sharedGPU = nil
	}
}

// abandonShare makes the next sharing Device ask for a new GPU device, as the
// one d uses is lost. The first to notice does; the others that used it then
// find the new one.
func (d *Device) abandonShare() {
	if d.share != nil && sharedGPU == d.share {
		sharedGPU = nil
	}
}

// chooseAlphaMode picks how a surface blends with what is behind it: not at
// all, unless seeThrough asks for it and the surface can.
func chooseAlphaMode(modes []wgpu.CompositeAlphaMode, seeThrough bool) wgpu.CompositeAlphaMode {
	if seeThrough {
		for _, m := range modes {
			if m == wgpu.CompositeAlphaModePremultiplied {
				return m
			}
		}
	}
	return modes[0]
}

// ShareGPU makes the painter draw with the GPU device of the others it was
// called on. Call it before Init.
func (p *painter) ShareGPU() { p.options.shared = true }

// SeeThrough makes the painter draw on nothing instead of the theme's
// background, so that what is behind the surface shows. Call it before Init.
func (p *painter) SeeThrough() { p.options.seeThrough = true }

// clearColor is what a frame starts with, as straight RGBA in 0..1.
func (p *painter) clearColor() [4]float32 {
	if p.options.seeThrough {
		return [4]float32{}
	}
	return backgroundColor()
}
