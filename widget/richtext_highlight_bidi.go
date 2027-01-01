package widget

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	paint "github.com/belluikit/bellui/v2/internal/painter"
	"github.com/belluikit/bellui/v2/theme"
)

// hasRTLIsolate reports whether a highlighter run is a right-to-left isolate,
// which reorders a row even when its text holds no right-to-left letter.
func hasRTLIsolate(runs []StyleRun) bool {
	for _, r := range runs {
		if r.Direction == bellui.TextDirectionRTL {
			return true
		}
	}
	return false
}

// isolateHighlightRuns cuts a row's single text run where the row
// highlighter's runs change Direction, each piece an isolate of that
// direction (StyledRun.Isolate) or, for TextDirectionAuto, part of the line
// (#1760). Runs with the same Direction stay one piece: the layout puts
// consecutive runs with one Isolate in one isolate anyway, and one piece is
// shaped as one, as it was before. styled is returned as it is when the row
// has no isolate, or when the highlighter's runs do not tile its text.
func isolateHighlightRuns(styled []paint.StyledRun, hl []StyleRun) []paint.StyledRun {
	if len(styled) != 1 || styled[0].Box {
		return styled
	}
	isolated, total := false, 0
	for _, r := range hl {
		total += len([]rune(r.Text))
		isolated = isolated || r.Direction != bellui.TextDirectionAuto
	}
	base := styled[0]
	if !isolated || total != len(base.Runes) {
		return styled
	}
	var out []paint.StyledRun
	off := 0
	for _, r := range hl {
		n := len([]rune(r.Text))
		if n == 0 {
			continue
		}
		if k := len(out); k > 0 && out[k-1].Isolate == r.Direction {
			out[k-1].Runes = base.Runes[off-len(out[k-1].Runes) : off+n]
		} else {
			piece := base
			piece.Runes = base.Runes[off : off+n]
			piece.Isolate = r.Direction
			out = append(out, piece)
		}
		off += n
	}
	return out
}

// runPiece is a piece of a highlighter run to draw: run's runes as text, at x
// from the row's left edge, width w, in direction dir.
type runPiece struct {
	run  int
	text string
	x, w float32
	dir  bellui.TextDirection
}

// prefixRunPieces places each highlighter run after the logical prefix before
// it, measured in the row's style: right for a row that does not reorder.
func prefixRunPieces(o core.CanvasObject, runs []StyleRun, txtRunes []rune, textSize float32, style bellui.TextStyle, source bellui.Resource) []runPiece {
	pieces := make([]runPiece, 0, len(runs))
	idx := 0
	prefix := float32(0)
	for i, run := range runs {
		n := len([]rune(run.Text))
		if idx+n > len(txtRunes) {
			break
		}
		next, _ := cache.MeasureText(o, string(txtRunes[:idx+n]), textSize, style, source)
		pieces = append(pieces, runPiece{
			run: i, text: string(txtRunes[idx : idx+n]), x: prefix, w: next.Width - prefix, dir: style.Direction,
		})
		prefix = next.Width
		idx += n
	}
	return pieces
}

// visualRunPieces cuts each highlighter run at the row's bidi level runs
// (layout.Runs) and at its tabs, each piece placed where layout puts its
// runes and drawn in its level's direction. A tab is not drawn: the piece
// after it is placed at the stop the layout gives it, as bidiFrags does.
func visualRunPieces(runs []StyleRun, txtRunes []rune, layout paint.LineLayout) []runPiece {
	var pieces []runPiece
	lineRuns := layout.Runs()
	start := 0
	for i, run := range runs {
		end := start + len([]rune(run.Text))
		if end > len(txtRunes) {
			break
		}
		for _, lr := range lineRuns {
			lo, hi := max(lr.Start, start), min(lr.End, end)
			for lo < hi {
				cut := lo
				for cut < hi && txtRunes[cut] != '\t' {
					cut++
				}
				if cut > lo {
					left, right := runeSpan(layout, lo, cut)
					dir := bellui.TextDirectionLTR
					if lr.RTL {
						dir = bellui.TextDirectionRTL
					}
					pieces = append(pieces, runPiece{run: i, text: string(txtRunes[lo:cut]), x: left, w: right - left, dir: dir})
				}
				lo = cut + 1
			}
		}
		start = end
	}
	return pieces
}

// runeSpan returns the left edge of the leftmost and the right edge of the
// rightmost of runes [lo, hi) in layout.
func runeSpan(layout paint.LineLayout, lo, hi int) (left, right float32) {
	found := false
	for k := lo; k < hi; k++ {
		l, r, ok := layout.RuneExtent(k)
		if !ok {
			continue
		}
		if !found || l < left {
			left = l
		}
		if !found || r > right {
			right = r
		}
		found = true
	}
	return left, right
}

// runFragments draws one piece of a highlighter run over the row's text txt:
// its background, its text in the run's colour and weight, and its underline
// and strike-through.
func (r *textRenderer) runFragments(run StyleRun, p runPiece, txt *canvas.Text, textSize float32) []core.CanvasObject {
	col := theme.ColorForWidget(theme.ColorNameOnSurface, r.obj)
	if run.ForegroundColor != nil {
		col = run.ForegroundColor
	} else if run.ColorName != "" {
		c := theme.ColorForWidget(run.ColorName, r.obj)
		if _, _, _, ca := c.RGBA(); ca > 0 {
			col = c
		}
	}
	style := txt.TextStyle()
	fragStyle := style
	fragStyle.Direction = p.dir
	if run.Italic {
		fragStyle.Italic = true
	}
	if run.Bold {
		fragStyle.Bold = true
	}
	// Positions stay measured with the row's style so the pieces stay aligned
	// with the caret and selection geometry, which use it too. For the
	// monospace code-editor use case bold and italic share glyph advance, so
	// this is exact; for proportional fonts sub-line weight assumes equal
	// advance.
	size, _ := cache.MeasureText(r.obj, p.text, textSize, style, txt.FontSource())
	pos := txt.Position()
	x, w, h := pos.X+p.x, p.w, size.Height

	var out []core.CanvasObject
	// The background sits behind the text, so it goes first.
	if run.BackgroundColor != nil {
		bg := canvas.NewRectangle(run.BackgroundColor)
		bg.Move(geo.NewPos(x, pos.Y))
		bg.Resize(geo.NewSize(w, h))
		out = append(out, bg)
	}
	frag := canvas.NewText(p.text, col)
	frag.SetTextSize(textSize)
	frag.SetTextStyle(fragStyle)
	frag.SetFontSource(txt.FontSource())
	frag.Move(geo.NewPos(x, pos.Y))
	frag.Resize(geo.NewSize(w, h))
	out = append(out, frag)
	if run.Underline {
		ulColor := run.UnderlineColor
		if ulColor == nil {
			ulColor = col
		}
		out = append(out, newUnderlineDecoration(x, x+w, pos.Y+h, textSize, run.UnderlineStyle, ulColor)...)
	}
	if run.StrikeThrough {
		stColor := run.StrikeColor
		if stColor == nil {
			stColor = col
		}
		out = append(out, newStrikeDecoration(x, x+w, pos.Y+h/2, textSize, stColor)...)
	}
	return out
}
