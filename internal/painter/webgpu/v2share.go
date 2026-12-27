package webgpu

import "github.com/belluikit/webgpu/wgpu"

// v2web prototype: one GPU device for every canvas of a page.
var (
	ShareGPU bool
	Devices  int // made so far

	sharedGPU *gpuShare
)

type gpuShare struct {
	instance *wgpu.Instance
	adapter  *wgpu.Adapter
	device   *wgpu.Device
	queue    *wgpu.Queue
	users    int
}

func (d *Device) takeShared() bool {
	if !ShareGPU || sharedGPU == nil {
		return false
	}
	d.shared = sharedGPU
	d.shared.users++
	d.instance, d.adapter, d.device, d.queue = d.shared.instance, d.shared.adapter, d.shared.device, d.shared.queue
	return true
}

func (d *Device) share() {
	if ShareGPU {
		sharedGPU = &gpuShare{d.instance, d.adapter, d.device, d.queue, 1}
		d.shared = sharedGPU
	}
}

// leaveShared keeps Destroy from releasing what another canvas still uses.
func (d *Device) leaveShared() {
	if d.shared == nil {
		return
	}
	if d.shared.users--; d.shared.users > 0 {
		if d.surface != nil {
			d.surface.Release()
			d.surface = nil
		}
		d.instance, d.adapter, d.device, d.queue = nil, nil, nil, nil
	} else if sharedGPU == d.shared {
		sharedGPU = nil
	}
	d.shared = nil
}

// forgetShared makes the next NewDevice ask for a new device: this one is lost.
func (d *Device) forgetShared() {
	if sharedGPU == d.shared {
		sharedGPU = nil
	}
}
