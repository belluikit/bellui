package widget

import (
	"cmp"
	"github.com/belluikit/bellui/internal/tree"
	"github.com/belluikit/bellui/internal/v2mode"
	"slices"
	"sort"
	"unicode"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/canvas"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/geo"
	paint "github.com/belluikit/bellui/internal/painter"
	"github.com/belluikit/bellui/lang"
)

// bidiRowPlacement returns where each of a row's objects is drawn, as an x from
// the row's left edge, when the row holds right-to-left text: in the row's bidi
// visual order, the order its carets, hit-testing and selection already use
// (rowVisualLayout). Laid side by side, a row's segments read in logical order
// from the left, so a Hebrew sentence split into two segments drew its second
// half first, and the carets were placed on the other half's glyphs (#1441).
// The x includes the row's alignment in lineWidth and leaves out its break
// space (rowBreakSpace), as layoutRowTrimmed does.
//
// It returns no placement, and the row keeps the side-by-side layout, for a
// row whose order cannot differ from its logical one (rowMayReorder), and a
// row the visual layout does not model (one holding a concealed segment, or
// cut short with an ellipsis). A segment whose letters and digits do not stay
// together in the visual order, as a neighbour's text is drawn between its
// runs, is drawn in pieces (frags), as one object cannot be drawn in two
// places (#1444).
func (t *RichText) bidiRowPlacement(bound *rowBoundary, objs []core.CanvasObject, align bellui.TextAlign,
	lineWidth, breakSpace float32, breakLeft bool,
) rowPlacement {
	if len(objs) < 2 || len(objs) != len(bound.segments) || !t.rowMayReorder(bound) {
		return rowPlacement{}
	}
	styled, ok := t.boundStyledRuns(bound)
	if !ok {
		return rowPlacement{}
	}
	p := t.cachedBidiPlacement(objs, styled)
	if p.rel == nil || p.frags != nil && bound.ellipsis {
		// A row cut short draws text its runs do not hold.
		return rowPlacement{}
	}

	// The glyphs span the layout less the break space, at whichever end the
	// space is drawn.
	vl, vr := float32(0), p.width
	if breakLeft {
		vl = breakSpace
	} else {
		vr -= breakSpace
	}
	var off float32
	switch bound.resolveAlign(align) {
	case bellui.TextAlignTrailing:
		off = lineWidth - vr
	case bellui.TextAlignCenter:
		off = (lineWidth - vl - vr) / 2
	default:
		off = -vl
	}
	xs := make([]float32, len(p.rel))
	for i, x := range p.rel {
		xs[i] = off + x
	}
	var frags [][]bidiFrag
	if p.frags != nil {
		frags = make([][]bidiFrag, len(p.frags))
		for i, fs := range p.frags {
			for _, f := range fs {
				f.x += off
				frags[i] = append(frags[i], f)
			}
		}
	}
	return rowPlacement{xs: xs, frags: frags}
}

// rowPlacement is where a row's objects are drawn (bidiRowPlacement): xs
// holds each object's x from the row's left edge, and frags, when not nil,
// the pieces that draw the objects whose text a neighbour's splits.
type rowPlacement struct {
	xs    []float32
	frags [][]bidiFrag
}

// bidiFrag is a piece of a segment's text that is drawn on its own, at x
// from the row's left edge, in direction rtl: one bidi level run of the row
// within the segment (paint.LineRun).
type bidiFrag struct {
	text string
	x    float32
	rtl  bool
}

// bidiFragEntry holds the texts that draw a segment object in pieces, and the
// full layout that last placed them (RichText.bidiFragGen).
type bidiFragEntry struct {
	texts []*canvas.Text
	n     int
	gen   int
}

// placeBidiFrags draws each of a row's text objects that frags splits as the
// pieces frags gives, x from left: the object is hidden, and texts styled as
// its segment draw its pieces. A row's objects stay one per segment, which
// layout, folding and the incremental refresh rely on; the pieces are drawn
// by the overlay (syncBidiOverlay).
func (t *RichText) placeBidiFrags(bound *rowBoundary, objs []core.CanvasObject, frags [][]bidiFrag, left float32) {
	for i, obj := range objs {
		orig, ok := obj.(*canvas.Text)
		if !ok {
			continue
		}
		var fs []bidiFrag
		if i < len(frags) {
			fs = frags[i]
		}
		if len(fs) == 0 {
			delete(t.bidiFrags, orig)
			continue
		}
		seg, ok := bound.segments[i].(*TextSegment)
		if !ok {
			continue
		}
		if t.bidiFrags == nil {
			t.bidiFrags = make(map[*canvas.Text]*bidiFragEntry)
		}
		e := t.bidiFrags[orig]
		if e == nil {
			e = &bidiFragEntry{}
			t.bidiFrags[orig] = e
		}
		for len(e.texts) < len(fs) {
			e.texts = append(e.texts, &canvas.Text{})
		}
		e.n, e.gen = len(fs), t.bidiFragGen
		for k, f := range fs {
			txt := e.texts[k]
			seg.apply(txt)
			txt.Text = f.text
			txt.Alignment = lang.ResolveAlign(bellui.TextAlignLeading)
			txt.TextStyle.Direction = bellui.TextDirectionLTR
			if f.rtl {
				txt.TextStyle.Direction = bellui.TextDirectionRTL
			}
			size, _ := t.measureText(txt)
			txt.Resize(size)
			txt.Move(geo.NewPos(left+f.x, orig.Position().Y))
			txt.Show()
		}
		orig.Hide()
	}
}

// bidiPlacement is a row's placement before alignment: each object's x from
// the left of the row's visual layout, width wide. rel is nil when the row
// keeps the side-by-side layout.
type bidiPlacement struct {
	rel   []float32
	width float32
	frags [][]bidiFrag
}

// bidiPlaceEntry is a row's cached placement and what it was computed from.
// Shaping the row and each segment again on every layout made laying out a
// long right-to-left document hundreds of times slower, and only the text, its
// styles and the ambient direction change a placement.
type bidiPlaceEntry struct {
	objs   []core.CanvasObject
	runs   []paint.StyledRun
	rtl    bool
	result bidiPlacement
}

// cachedBidiPlacement returns placeBidiRow's result for the row drawn by objs
// with runs, computing it only when the row's objects, runs or the ambient
// direction differ from the last time.
func (t *RichText) cachedBidiPlacement(objs []core.CanvasObject, runs []paint.StyledRun) bidiPlacement {
	rtl := lang.IsRTLDirection()
	if e, ok := t.bidiPlace[objs[0]]; ok && e.rtl == rtl && slices.Equal(e.objs, objs) &&
		slices.EqualFunc(e.runs, runs, sameStyledRun) {
		return e.result
	}
	// Rows are replaced as the text changes; drop what the old rows left
	// once the cache outgrows the rows it serves.
	if t.bidiPlace == nil || len(t.bidiPlace) > 2*len(t.rowBounds)+64 {
		t.bidiPlace = make(map[core.CanvasObject]*bidiPlaceEntry)
	}
	result := placeBidiRow(objs, runs)
	t.bidiPlace[objs[0]] = &bidiPlaceEntry{objs: slices.Clone(objs), runs: runs, rtl: rtl, result: result}
	return result
}

// sameStyledRun reports whether a and b shape alike.
func sameStyledRun(a, b paint.StyledRun) bool {
	return a.Box == b.Box && a.BoxWidth == b.BoxWidth && a.TextSize == b.TextSize &&
		a.Style == b.Style && a.FontSource == b.FontSource && a.Isolate == b.Isolate && slices.Equal(a.Runes, b.Runes)
}

// placeBidiRow lays out a row's runs in bidi visual order and places each of
// its objects there (bidiRowPlacement).
func placeBidiRow(objs []core.CanvasObject, styled []paint.StyledRun) bidiPlacement {
	layout, ok := styledVisualLayout(styled)
	if !ok {
		return bidiPlacement{}
	}

	type piece struct {
		mid float32
		seg int
	}
	var pieces []piece
	rel := make([]float32, len(objs))
	textOff, box := 0, 0
	for i, run := range styled {
		if run.Box {
			l, r, ok := layout.BoxExtent(box)
			if !ok {
				return bidiPlacement{}
			}
			box++
			pieces = append(pieces, piece{(l + r) / 2, i})
			rel[i] = l
			continue
		}
		if len(run.Runes) == 0 {
			// Nothing is drawn; keep it where its caret is.
			rel[i] = layout.CaretX(textOff)
			continue
		}
		left, anchor := float32(0), -1
		for k, ch := range run.Runes {
			l, r, ok := layout.RuneExtent(textOff + k)
			if !ok {
				return bidiPlacement{}
			}
			if k == 0 || l < left {
				left = l
			}
			if unicode.IsSpace(ch) {
				continue
			}
			pieces = append(pieces, piece{(l + r) / 2, i})
			if anchor < 0 && (unicode.IsLetter(ch) || unicode.IsDigit(ch)) {
				anchor = k
			}
		}
		x := left
		// A segment drawn on its own can put a space at its edge on the other
		// side of its glyphs than the row does: Hebrew followed by a space in
		// a left-to-right base direction ends with the space on the right, but
		// inside a right-to-left sentence it sits on the left. So the object is
		// placed by its first letter or digit, where the object draws it and
		// where the row does, and only what is not a space must stay together
		// in the row's order; a full stop the row moves away from its words
		// splits the segment (#1444).
		if anchor >= 0 {
			if own, ok := drawnRuneLeft(objs[i], run.Runes, anchor); ok {
				rowLeft, _, _ := layout.RuneExtent(textOff + anchor)
				x = rowLeft - own
			}
		}
		rel[i] = x
		textOff += len(run.Runes)
	}

	// Each segment's pieces must be consecutive in the visual order, or the
	// segment is drawn in pieces, one per bidi level run of the row (#1444).
	sort.SliceStable(pieces, func(a, b int) bool { return pieces[a].mid < pieces[b].mid })
	done := make([]bool, len(objs))
	for k, p := range pieces {
		if k > 0 && pieces[k-1].seg == p.seg {
			continue
		}
		if done[p.seg] {
			return bidiPlacement{rel: rel, width: layout.Width, frags: bidiFrags(layout, styled)}
		}
		done[p.seg] = true
	}
	return bidiPlacement{rel: rel, width: layout.Width}
}

// bidiFrags cuts each text run of a row at the row's bidi level runs
// (layout.Runs) and at its tabs, each piece placed where the row's layout puts
// its runes. A tab is not drawn but goes to a stop the layout counts from where
// the run starts, which a piece drawn on its own could not know, so no piece
// holds one.
func bidiFrags(layout paint.LineLayout, styled []paint.StyledRun) [][]bidiFrag {
	frags := make([][]bidiFrag, len(styled))
	lineRuns := layout.Runs()
	off := 0
	for i, run := range styled {
		if run.Box {
			continue
		}
		start, end := off, off+len(run.Runes)
		off = end
		for _, lr := range lineRuns {
			lo, hi := max(lr.Start, start), min(lr.End, end)
			for lo < hi {
				cut := lo
				for cut < hi && run.Runes[cut-start] != '\t' {
					cut++
				}
				if cut > lo {
					frags[i] = append(frags[i], bidiFrag{
						text: string(run.Runes[lo-start : cut-start]), x: leftmostExtent(layout, lo, cut), rtl: lr.RTL,
					})
				}
				lo = cut + 1
			}
		}
	}
	return frags
}

// leftmostExtent returns the left edge of the leftmost of runes [lo, hi) in
// layout.
func leftmostExtent(layout paint.LineLayout, lo, hi int) float32 {
	x, found := float32(0), false
	for k := lo; k < hi; k++ {
		if l, _, ok := layout.RuneExtent(k); ok && (!found || l < x) {
			x, found = l, true
		}
	}
	return x
}

// drawnRuneLeft returns the x, from obj's left edge, at which obj draws rune k
// of runes, when obj is the text object that draws exactly them.
func drawnRuneLeft(obj core.CanvasObject, runes []rune, k int) (float32, bool) {
	txt, ok := obj.(*canvas.Text)
	if !ok || txt.Text != string(runes) {
		return 0, false
	}
	face := paint.CachedFontFace(txt.TextStyle, txt.FontSource, nil)
	own := paint.LineVisualLayout(face.Fonts, runes, txt.TextSize, txt.TextStyle)
	l, _, ok := own.RuneExtent(k)
	return l, ok
}

// syncBidiOverlay sets the overlay to draw the pieces placeBidiFrags placed,
// dropping, when sweep is set, those of rows the last full layout did not lay
// out (removed, folded, or out of the virtual window). The overlay is attached
// after the rows only while it holds pieces, so a RichText with none keeps the
// object list the incremental refresh expects.
func (r *textRenderer) syncBidiOverlay(sweep bool) {
	t := r.obj
	if len(t.bidiFrags) == 0 && t.bidiOverlay == nil {
		return
	}
	if sweep {
		for orig, e := range t.bidiFrags {
			if e.gen != t.bidiFragGen {
				delete(t.bidiFrags, orig)
			}
		}
	}
	if t.bidiOverlay == nil {
		t.bidiOverlay = &bellui.Container{}
	}
	var pieces []core.CanvasObject
	for _, e := range t.bidiFrags {
		for _, txt := range e.texts[:e.n] {
			pieces = append(pieces, txt)
		}
	}
	slices.SortFunc(pieces, func(a, b core.CanvasObject) int {
		pa, pb := a.Position(), b.Position()
		if pa.Y != pb.Y {
			return cmp.Compare(pa.Y, pb.Y)
		}
		return cmp.Compare(pa.X, pb.X)
	})
	t.bidiOverlay.Objects = pieces
	if v2mode.Tree {
		tree.Mark(t.bidiOverlay)
	}
	want := len(pieces) > 0
	if t.scr != nil {
		cont, ok := t.scr.Content.(*bellui.Container)
		if !ok || len(cont.Objects) != 2 {
			return
		}
		box, ok := cont.Objects[1].(*bellui.Container)
		if !ok {
			return
		}
		box.Objects = withOverlay(box.Objects, t.bidiOverlay, want)
		if v2mode.Tree {
			tree.Mark(box)
		}
		t.bidiOverlay.Resize(box.Size())
		return
	}
	r.SetObjects(withOverlay(r.Objects(), t.bidiOverlay, want))
	if v2mode.Tree {
		tree.Mark(t)
	}
	t.bidiOverlay.Resize(t.Size())
}

// withOverlay returns objs with overlay as its last object when want, and
// without it otherwise.
func withOverlay(objs []core.CanvasObject, overlay core.CanvasObject, want bool) []core.CanvasObject {
	has := len(objs) > 0 && objs[len(objs)-1] == overlay
	switch {
	case want && !has:
		return append(slices.Clip(objs), overlay)
	case !want && has:
		return objs[:len(objs)-1]
	}
	return objs
}
