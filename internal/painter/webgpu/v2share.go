package webgpu

import (
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/internal/gpu"
	"github.com/belluikit/webgpu/wgpu"
)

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

// seeThrough makes the next surface configured blend with the page under it.
var seeThrough bool

func alphaMode(modes []wgpu.CompositeAlphaMode) wgpu.CompositeAlphaMode {
	if seeThrough {
		for _, m := range modes {
			if m == wgpu.CompositeAlphaModePremultiplied {
				return m
			}
		}
	}
	return modes[0]
}

var popUpTexID uint32 = 1 << 31

// V2Textures is how many textures g holds.
func V2Textures(g gpu.Painter) int { return len(g.(*painter).textures) }

// NewPopUpPainter makes a painter for a second, see-through surface showing
// objects of the canvas base paints. Both use the same textures, so whichever
// frees an object's frees it for both. It needs ShareGPU.
func NewPopUpPainter(base gpu.Painter, sd *wgpu.SurfaceDescriptor) gpu.Painter {
	b := base.(*painter)
	if b.textures == nil {
		b.textures = map[uint32]*Texture{}
	}
	p := NewPainter(b.canvas, b.contextProvider).(*painter)
	p.clearSurface, p.sd, p.textures = true, sd, b.textures
	p.nextTexID = popUpTexID // apart from the numbers base and earlier pop-ups gave
	return p
}

// SizePopUpPainter tells g how big its surface is, in the canvas's units.
func SizePopUpPainter(g gpu.Painter, size geo.Size) { g.(*painter).popUpFrame = size }

// ReleasePopUpPainter lets go of the surface and leaves the shared textures.
func ReleasePopUpPainter(g gpu.Painter) {
	p := g.(*painter)
	shared := p.textures
	p.textures = nil
	p.Release()
	p.textures = shared // a cached text drawn here is freed through p, later
	popUpTexID = p.nextTexID
}

// SeeThrough makes g draw on nothing, so the page shows behind it. Call it
// before the painter is initialised.
func SeeThrough(g gpu.Painter) { g.(*painter).clearSurface = true }
