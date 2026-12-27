//go:build !wasm

package mobile

import (
	"strings"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/textedit"
	"github.com/belluikit/bellui/v2/internal/textinput"
	"github.com/belluikit/bellui/v2/lang"
)

// spokenCaretMove is what a screen reader should say after a hardware arrow key
// changed the selection from before to after (#1940), in the words a native text
// field uses: the text the caret went past, the line an up or down key took it
// to, or the text a Shift+arrow added to or took off the selection. It is empty
// when nothing changed.
//
// It reads the accessible text, so a password field gives its mask characters.
func spokenCaretMove(before, after textinput.View, arrow textedit.Arrow, lines core.AccessibleTextLayouter) string {
	if before.SelStart == after.SelStart && before.SelEnd == after.SelEnd {
		return ""
	}
	text := []rune(after.Text)
	if after.SelStart != after.SelEnd {
		if said, ok := rangeLess(text, after, before); ok {
			return lang.LocalizeKey("selection.added", "{Text}, selected", map[string]any{"Text": said})
		}
		said, _ := rangeLess(text, before, after)
		return lang.LocalizeKey("selection.removed", "{Text}, unselected", map[string]any{"Text": said})
	}
	if arrow == textedit.ArrowLine && lines != nil {
		if start, end, ok := lines.AccessibleLineRange(lines.AccessibleLineForOffset(after.Caret)); ok {
			return spokenText(text, start, end)
		}
	}
	if before.SelStart != before.SelEnd {
		said := spokenText(text, before.SelStart, before.SelEnd)
		return lang.LocalizeKey("selection.removed", "{Text}, unselected", map[string]any{"Text": said})
	}
	return spokenText(text, min(before.Caret, after.Caret), max(before.Caret, after.Caret))
}

// rangeLess is the spoken form of the part of a's selection that b's does not
// cover; ok is false when there is none.
func rangeLess(text []rune, a, b textinput.View) (said string, ok bool) {
	if b.SelStart == b.SelEnd || b.SelEnd <= a.SelStart || b.SelStart >= a.SelEnd {
		return spokenText(text, a.SelStart, a.SelEnd), true
	}
	if a.SelStart < b.SelStart {
		return spokenText(text, a.SelStart, b.SelStart), true
	}
	if a.SelEnd > b.SelEnd {
		return spokenText(text, b.SelEnd, a.SelEnd), true
	}
	return "", false
}

// spokenText is text[start:end], with white space standing alone put into
// words: announced as it is, it says nothing.
func spokenText(text []rune, start, end int) string {
	start = min(max(start, 0), len(text))
	end = min(max(end, start), len(text))
	s := string(text[start:end])
	if strings.TrimSpace(s) != "" {
		return strings.TrimRight(s, "\r\n") // a line's own break goes unsaid
	}
	switch {
	case s == "" || strings.ContainsAny(s, "\r\n"):
		return lang.L("new line")
	case strings.Contains(s, "\t"):
		return lang.L("tab")
	default:
		return lang.L("space")
	}
}

// focusedTextLayout is the focused editor's visual lines, nil when it has none.
func (d *driver) focusedTextLayout() core.AccessibleTextLayouter {
	w := d.currentWindow()
	if w == nil || w.canvas == nil {
		return nil
	}
	lines, _ := w.canvas.Focused().(core.AccessibleTextLayouter)
	return lines
}
