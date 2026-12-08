package render

import (
	"image"
	"image/draw"
	"math"

	"github.com/belluikit/typesetting/font/opentype/tables"
)

// composite draws the source paint onto the backdrop paint with the table's
// composite mode, then the result over dst.
func (p *colrPainter) composite(pt tables.PaintComposite, m affine, dst *image.RGBA) {
	backdrop := image.NewRGBA(p.bounds)
	p.paint(pt.BackdropPaint, m, backdrop)
	source := image.NewRGBA(p.bounds)
	p.paint(pt.SourcePaint, m, source)
	for i := 0; i < len(backdrop.Pix); i += 4 {
		var s, d premul
		for k := range 4 {
			s[k] = float64(source.Pix[i+k]) / 255
			d[k] = float64(backdrop.Pix[i+k]) / 255
		}
		out := compositePixel(pt.CompositeMode, s, d)
		for k := range 4 {
			backdrop.Pix[i+k] = uint8(math.Round(math.Max(0, math.Min(1, out[k])) * 255))
		}
	}
	draw.Draw(dst, p.bounds, backdrop, p.bounds.Min, draw.Over)
}

// compositePixel composes source s onto backdrop d, both premultiplied, with
// mode, following W3C Compositing and Blending Level 1, the reference the
// COLR specification names. An unknown mode draws the source over.
func compositePixel(mode tables.CompositeMode, s, d premul) premul {
	sa, da := s[3], d[3]
	porterDuff := func(fs, fd float64) (out premul) {
		for k := range out {
			out[k] = s[k]*fs + d[k]*fd
		}
		return out
	}
	switch mode {
	case tables.CompositeClear:
		return premul{}
	case tables.CompositeSrc:
		return s
	case tables.CompositeDest:
		return d
	case tables.CompositeSrcOver:
		return porterDuff(1, 1-sa)
	case tables.CompositeDestOver:
		return porterDuff(1-da, 1)
	case tables.CompositeSrcIn:
		return porterDuff(da, 0)
	case tables.CompositeDestIn:
		return porterDuff(0, sa)
	case tables.CompositeSrcOut:
		return porterDuff(1-da, 0)
	case tables.CompositeDestOut:
		return porterDuff(0, 1-sa)
	case tables.CompositeSrcAtop:
		return porterDuff(da, 1-sa)
	case tables.CompositeDestAtop:
		return porterDuff(1-da, sa)
	case tables.CompositeXor:
		return porterDuff(1-da, 1-sa)
	case tables.CompositePlus:
		out := porterDuff(1, 1)
		for k := range out {
			out[k] = math.Min(1, out[k])
		}
		return out
	}

	blend, separable := separableBlend(mode)
	var nonSeparable func(cb, cs [3]float64) [3]float64
	if !separable {
		nonSeparable = hslBlend(mode)
		if nonSeparable == nil {
			return porterDuff(1, 1-sa) // unknown mode
		}
	}
	// Un-premultiplied colours, for the blend function.
	var cs, cb [3]float64
	for k := range 3 {
		if sa > 0 {
			cs[k] = s[k] / sa
		}
		if da > 0 {
			cb[k] = d[k] / da
		}
	}
	var mixed [3]float64
	if separable {
		for k := range 3 {
			mixed[k] = blend(cb[k], cs[k])
		}
	} else {
		mixed = nonSeparable(cb, cs)
	}
	// co = cs·(1 - αb) + cb·(1 - αs) + αs·αb·B(Cb, Cs), αo = αs + αb·(1 - αs)
	var out premul
	for k := range 3 {
		out[k] = s[k]*(1-da) + d[k]*(1-sa) + sa*da*mixed[k]
	}
	out[3] = sa + da*(1-sa)
	return out
}

// separableBlend returns the blend function B(Cb, Cs) of a separable mode.
func separableBlend(mode tables.CompositeMode) (func(cb, cs float64) float64, bool) {
	switch mode {
	case tables.CompositeMultiply:
		return func(cb, cs float64) float64 { return cb * cs }, true
	case tables.CompositeScreen:
		return screen, true
	case tables.CompositeOverlay:
		return func(cb, cs float64) float64 { return hardLight(cs, cb) }, true
	case tables.CompositeDarken:
		return math.Min, true
	case tables.CompositeLighten:
		return math.Max, true
	case tables.CompositeColorDodge:
		return func(cb, cs float64) float64 {
			switch {
			case cb == 0:
				return 0
			case cs >= 1:
				return 1
			}
			return math.Min(1, cb/(1-cs))
		}, true
	case tables.CompositeColorBurn:
		return func(cb, cs float64) float64 {
			switch {
			case cb >= 1:
				return 1
			case cs == 0:
				return 0
			}
			return 1 - math.Min(1, (1-cb)/cs)
		}, true
	case tables.CompositeHardLight:
		return hardLight, true
	case tables.CompositeSoftLight:
		return softLight, true
	case tables.CompositeDifference:
		return func(cb, cs float64) float64 { return math.Abs(cb - cs) }, true
	case tables.CompositeExclusion:
		return func(cb, cs float64) float64 { return cb + cs - 2*cb*cs }, true
	}
	return nil, false
}

func screen(cb, cs float64) float64 { return cb + cs - cb*cs }

func hardLight(cb, cs float64) float64 {
	if cs <= 0.5 {
		return cb * 2 * cs
	}
	return screen(cb, 2*cs-1)
}

func softLight(cb, cs float64) float64 {
	if cs <= 0.5 {
		return cb - (1-2*cs)*cb*(1-cb)
	}
	var d float64
	if cb <= 0.25 {
		d = ((16*cb-12)*cb + 4) * cb
	} else {
		d = math.Sqrt(cb)
	}
	return cb + (2*cs-1)*(d-cb)
}

// hslBlend returns the blend function of a non-separable mode, or nil.
func hslBlend(mode tables.CompositeMode) func(cb, cs [3]float64) [3]float64 {
	switch mode {
	case tables.CompositeHslHue:
		return func(cb, cs [3]float64) [3]float64 { return setLum(setSat(cs, sat(cb)), lum(cb)) }
	case tables.CompositeHslSaturation:
		return func(cb, cs [3]float64) [3]float64 { return setLum(setSat(cb, sat(cs)), lum(cb)) }
	case tables.CompositeHslColor:
		return func(cb, cs [3]float64) [3]float64 { return setLum(cs, lum(cb)) }
	case tables.CompositeHslLuminosity:
		return func(cb, cs [3]float64) [3]float64 { return setLum(cb, lum(cs)) }
	}
	return nil
}

func lum(c [3]float64) float64 { return 0.3*c[0] + 0.59*c[1] + 0.11*c[2] }

func clipColor(c [3]float64) [3]float64 {
	l := lum(c)
	n := math.Min(c[0], math.Min(c[1], c[2]))
	x := math.Max(c[0], math.Max(c[1], c[2]))
	for k := range c {
		if n < 0 {
			c[k] = l + (c[k]-l)*l/(l-n)
		}
		if x > 1 {
			c[k] = l + (c[k]-l)*(1-l)/(x-l)
		}
	}
	return c
}

func setLum(c [3]float64, l float64) [3]float64 {
	d := l - lum(c)
	return clipColor([3]float64{c[0] + d, c[1] + d, c[2] + d})
}

func sat(c [3]float64) float64 {
	return math.Max(c[0], math.Max(c[1], c[2])) - math.Min(c[0], math.Min(c[1], c[2]))
}

func setSat(c [3]float64, s float64) [3]float64 {
	maxI, minI := 0, 0
	for k := range c {
		if c[k] > c[maxI] {
			maxI = k
		}
		if c[k] < c[minI] {
			minI = k
		}
	}
	if maxI == minI {
		return [3]float64{}
	}
	midI := 3 - maxI - minI
	var out [3]float64
	out[midI] = (c[midI] - c[minI]) * s / (c[maxI] - c[minI])
	out[maxI] = s
	return out
}
