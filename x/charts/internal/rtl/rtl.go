// Package rtl holds what a chart needs to lay its chrome out right to left
// (#1758): mirroring objects laid out left to right, and giving a label the
// direction of its own letters.
package rtl

import (
	"golang.org/x/text/unicode/bidi"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
)

// Mirror moves each of objs to where its mirror image across the band
// [x0, x0+width] would be. A text keeps its alignment, which a right-to-left
// direction flips, so it mirrors within its box too: an unsized text is drawn
// ending at its position instead of starting there.
func Mirror(objs []core.CanvasObject, x0, width float32) {
	axis := 2*x0 + width
	for _, o := range objs {
		if l, ok := o.(*canvas.Line); ok {
			p1, p2 := l.Position1(), l.Position2()
			l.SetPosition1(geo.NewPos(axis-p1.X, p1.Y))
			l.SetPosition2(geo.NewPos(axis-p2.X, p2.Y))
			continue
		}
		p := o.Position()
		o.Move(geo.NewPos(axis-p.X-o.Size().Width, p.Y))
	}
}

// Orient gives each text of objs that has no direction of its own the
// direction of its first strong letter (UAX #9 P2), so a series named
// "Growth %" reads so in a right-to-left legend rather than "% Growth", and
// an Arabic or Hebrew name still reads right to left. A text with no strong
// letter (a "<" or a number) keeps the UI's direction. Its alignment still
// follows the UI, as for any text with an explicit direction.
func Orient(objs []core.CanvasObject) {
	for _, o := range objs {
		t, ok := o.(*canvas.Text)
		if !ok {
			continue
		}
		if style := t.TextStyle(); style.Direction == bellui.TextDirectionAuto {
			style.Direction = FirstStrong(t.Text())
			t.SetTextStyle(style)
		}
	}
}

// FirstStrong is the direction of text's first strong letter, or
// TextDirectionAuto when it has none.
func FirstStrong(text string) bellui.TextDirection {
	for _, r := range text {
		p, _ := bidi.LookupRune(r)
		switch p.Class() {
		case bidi.L:
			return bellui.TextDirectionLTR
		case bidi.R, bidi.AL:
			return bellui.TextDirectionRTL
		}
	}
	return bellui.TextDirectionAuto
}
