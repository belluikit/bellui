package layout

import (
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/theme"
)

func (v vBoxLayout) HeightForWidth(objs []core.CanvasObject, w float32) float32 {
	h, pad := float32(0), v.paddingFunc()
	first := true
	for _, o := range objs {
		if !o.Visible() || isVerticalSpacer(o) {
			continue
		}
		if !first {
			h += pad
		}
		first = false
		h += core.HeightAt(o, w)
	}
	return h
}

func (stackLayout) HeightForWidth(objs []core.CanvasObject, w float32) float32 {
	h := float32(0)
	for _, o := range objs {
		if o.Visible() {
			h = geo.Max(h, core.HeightAt(o, w))
		}
	}
	return h
}

func (l paddedLayout) HeightForWidth(objs []core.CanvasObject, w float32) float32 {
	p := theme.Padding() * 2
	return stackLayout{}.HeightForWidth(objs, w-p) + p
}

func (g hBoxLayout) HeightForWidth(objs []core.CanvasObject, w float32) float32 {
	// the widths Layout gives, then the tallest at its width
	give := make([]float32, len(objs))
	total, totalGive, n := float32(0), float32(0), 0
	for i, o := range objs {
		if !o.Visible() || isHorizontalSpacer(o) {
			continue
		}
		n++
		m := o.MinSize().Width
		total += m
		give[i] = fitGive(o, m, 0)
		totalGive += give[i]
	}
	keep := fitKeep(total+totalGive+g.paddingFunc()*float32(n-1)-w, totalGive)
	h := float32(0)
	for i, o := range objs {
		if !o.Visible() || isHorizontalSpacer(o) {
			continue
		}
		h = geo.Max(h, core.HeightAt(o, o.MinSize().Width+give[i]*keep))
	}
	return h
}

func (b *borderLayout) HeightForWidth(objs []core.CanvasObject, w float32) float32 {
	pad := theme.Padding()
	ends, side, mid := float32(0), float32(0), float32(0)
	for _, o := range []core.CanvasObject{b.top, b.bottom} {
		if o != nil && o.Visible() {
			ends += core.HeightAt(o, w) + pad
		}
	}
	for _, o := range []core.CanvasObject{b.left, b.right} {
		if o != nil && o.Visible() {
			m := o.MinSize()
			w -= m.Width + pad
			side = geo.Max(side, m.Height)
		}
	}
	for _, o := range objs {
		if o.Visible() && o != b.top && o != b.bottom && o != b.left && o != b.right {
			mid = geo.Max(mid, core.HeightAt(o, w))
		}
	}
	return ends + geo.Max(side, mid)
}
