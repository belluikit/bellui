//go:build !gl

package webgpu

import (
	"errors"

	"github.com/belluikit/webgpu/wgpu"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
)

// SideSurface is one more surface a painter draws on, next to its canvas's: a
// menu that is larger than its canvas, on a web page (#2129). It is drawn with
// the painter's own device, textures and caches.
type SideSurface struct {
	sd      *wgpu.SurfaceDescriptor
	dev     *Device // the one surface is configured for
	surface *wgpu.Surface
	config  *wgpu.SurfaceConfiguration
}

// NewSideSurface makes a surface for DrawOn. Release it before the painter.
func NewSideSurface(sd *wgpu.SurfaceDescriptor) *SideSurface {
	return &SideSurface{sd: sd}
}

// Release lets go of the surface. Call it between two frames, not during one.
func (s *SideSurface) Release() {
	if s.surface != nil {
		s.surface.Release()
		s.dev.releaseSurfaceTargets() // one was as large as the surface
	}
	s.surface, s.config, s.dev = nil, nil, nil
}

// open makes the surface one of d's. It is another device after a lost one.
func (s *SideSurface) open(d *Device, width, height int) error {
	if s.dev == d {
		return nil
	}
	s.Release()
	surface := d.instance.CreateSurface(s.sd)
	see := d.config.AlphaMode == wgpu.CompositeAlphaModePremultiplied
	config, err := surfaceConfig(surface.GetCapabilities(d.adapter), width, height, d.maxSurfaceDim, d.surfaceReadable(), see, "side surface configure")
	if err != nil {
		surface.Release()
		return err
	}
	surface.Configure(d.device, config)
	s.dev, s.surface, s.config = d, surface, config
	return nil
}

// DrawOn runs draw with s, of width by height pixels, in the place of the
// painter's own surface, and shows what it drew. size is that of s in the
// canvas's units. It reports whether the surface could be drawn on. Call it
// between two frames, not during one.
//
// The frame counts as a part of the one before it: what the caches keep for as
// long as a frame uses it stays.
func (p *painter) DrawOn(s *SideSurface, width, height int, size geo.Size, draw func()) bool {
	d := p.dev
	if d == nil || p.framing || width <= 0 || height <= 0 {
		return false
	}
	if err := s.open(d, width, height); err != nil {
		bellui.LogError("webgpu: no surface for a pop-up", err)
		return false
	}

	surface, config, capture := d.surface, d.config, d.captureRequested
	d.surface, d.config, d.captureRequested = s.surface, s.config, false
	restore := func() { d.surface, d.config, d.captureRequested = surface, config, capture }
	d.Resize(width, height)

	if err := p.openFrame(); err != nil {
		restore() // before the device goes, which releases the surface it has
		if errors.Is(err, ErrDeviceLost) {
			p.dropLostDevice(err)
		}
		return false
	}
	defer restore()
	p.boundaryFrames = append(p.boundaryFrames, size) // clips are stamped in its units
	defer func() { p.boundaryFrames = p.boundaryFrames[:0] }()
	d.ClearScissor()
	draw()
	p.Present()
	if d.HasOpenFrame() { // it could not be handed over
		d.DiscardFrame()
	}
	return true
}
