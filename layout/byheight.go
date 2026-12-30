package layout

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
)

// widthAt is the width o would like at height, or 0 when it asks for none: see
// [core.WidthForHeighter].
func widthAt(o core.CanvasObject, height float32) float32 {
	if f, ok := o.(core.WidthForHeighter); ok && height > 0 {
		if w := f.WidthForHeight(height); w > 0 && w > o.MinSize().Width {
			return w
		}
	}
	return 0
}

// widestAt is the most width any visible object would like at height, or 0.
func widestAt(objects []core.CanvasObject, height float32) float32 {
	width := float32(0)
	for _, o := range objects {
		if o.Visible() {
			width = geo.Max(width, widthAt(o, height))
		}
	}
	return width
}

// asked says how high the child at i of a row is, 0 when it is not to be asked
// for a width, and the most width it may have, 0 for any.
type asked func(i int) (height, most float32)

// all asks every child of a row that stretches them to height.
func all(height float32) asked { return func(int) (float32, float32) { return height, 0 } }

// width is the width o, the child at i, would like in the row, or 0.
func (a asked) width(o core.CanvasObject, i int) float32 {
	height, most := a(i)
	want := widthAt(o, height)
	if most > 0 {
		want = min(want, most)
	}
	return want
}

// wishes are what the children of a row would like beyond the widths they have
// in it, nil when none asks.
func wishes(objects []core.CanvasObject, widths []float32, ask asked) []float32 {
	var more []float32
	for i, o := range objects {
		if !o.Visible() {
			continue
		}
		want := ask.width(o, i)
		if want > widths[i] {
			if more == nil {
				more = make([]float32, len(objects))
			}
			more[i] = want - widths[i]
		}
	}
	return more
}

// grant returns the widths of a row's children when those that ask, by more,
// get as large a share of it as leaves the others all right. widths are those
// without any of it, and at works them out with some of it, or returns nil if
// the row can't hold that.
func grant(objects []core.CanvasObject, height float32, widths, more []float32, at func(more []float32) []float32) []float32 {
	if more == nil {
		return widths
	}
	most := float32(0)
	for _, m := range more {
		most = max(most, m)
	}
	try := func(share float32) []float32 {
		part := make([]float32, len(more))
		for i, m := range more {
			part[i] = m * share
		}
		if got := at(part); got != nil && allRight(objects, height, widths, got) {
			return got
		}
		return nil
	}
	if got := try(1); got != nil {
		return got
	}
	// Text is wrapped anew at each try, so stop at a pixel.
	best, lo, hi := widths, float32(0), float32(1)
	for (hi-lo)*most > 1 {
		mid := (lo + hi) / 2
		if got := try(mid); got != nil {
			best, lo = got, mid
		} else {
			hi = mid
		}
	}
	return best
}

// allRight reports whether no child of a row that is height high is worse off
// with the widths got than with those it had: too tall for the row, below its
// MinSize, or cut.
func allRight(objects []core.CanvasObject, height float32, had, got []float32) bool {
	const slack = 0.01
	for i, o := range objects {
		if !o.Visible() || got[i] == had[i] {
			continue
		}
		tall := o.HeightForWidth(got[i])
		if tall > height+slack && tall > o.HeightForWidth(had[i])+slack {
			return false
		}
		if got[i] >= had[i] {
			continue
		}
		if got[i] < min(had[i], o.MinSize().Width)-slack {
			return false
		}
		// Text that wraps is taller below the width of its one line. Text that
		// is no taller there is cut.
		if f, ok := o.(core.FitWidther); ok {
			if line := f.FitWidth(); got[i] < line-slack && tall <= o.HeightForWidth(line)+slack {
				return false
			}
		}
	}
	return true
}

// rowWidthAt is the width of a row in which every child gets the width it would
// like, or 0 when none asks for one. least is the least a child gets.
func rowWidthAt(objects []core.CanvasObject, padding float32, least func(i int) float32, ask asked) float32 {
	var wants []float32 // most rows have none, and end here
	for i, o := range objects {
		if !o.Visible() {
			continue
		}
		if want := ask.width(o, i); want > 0 {
			if wants == nil {
				wants = make([]float32, len(objects))
			}
			wants[i] = want
		}
	}
	if wants == nil {
		return 0
	}
	width, n := float32(0), 0
	for i, o := range objects {
		if !o.Visible() || isHorizontalSpacer(o) {
			continue
		}
		w := geo.Max(o.MinSize().Width, least(i))
		_, most := ask(i)
		width += geo.Max(w+fitGive(o, w, most), wants[i])
		n++
	}
	return width + padding*float32(n-1)
}
