// Package textdir resolves the base direction of a paragraph of text:
// [bellui.TextDirectionFirstStrong] from the text's own letters (UAX #9 rules
// P2 and P3), the other directions as the UI resolves them.
package textdir

import (
	"unicode/utf8"

	"golang.org/x/text/unicode/bidi"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/internal/uidir"
	"github.com/belluikit/bellui/v2/lang"
)

// scanner finds a paragraph's first strong letter, one rune at a time (UAX #9
// rule P2): a letter inside an isolate (LRI, RLI or FSI up to its PDI) does
// not count, and a paragraph separator ends the paragraph.
type scanner struct {
	isolates int
}

// next takes the next rune: done is set when the paragraph's direction is
// known (found, and rtl then) or it ended without a strong letter.
func (s *scanner) next(r rune) (rtl, found, done bool) {
	p, _ := bidi.LookupRune(r)
	switch p.Class() {
	case bidi.LRI, bidi.RLI, bidi.FSI:
		s.isolates++
	case bidi.PDI:
		if s.isolates > 0 {
			s.isolates--
		}
	case bidi.B:
		return false, false, true
	case bidi.L:
		if s.isolates == 0 {
			return false, true, true
		}
	case bidi.R, bidi.AL:
		if s.isolates == 0 {
			return true, true, true
		}
	}
	return false, false, false
}

// FirstStrong reports whether the first strong letter of the paragraph text
// starts is right-to-left; ok is false when it has none.
func FirstStrong(text string) (rtl, ok bool) {
	var s scanner
	for len(text) > 0 {
		r, size := utf8.DecodeRuneInString(text)
		text = text[size:]
		if rtl, found, done := s.next(r); done {
			return rtl, found
		}
	}
	return false, false
}

// FirstStrongRunes is FirstStrong for runes.
func FirstStrongRunes(text []rune) (rtl, ok bool) {
	var s scanner
	for _, r := range text {
		if rtl, found, done := s.next(r); done {
			return rtl, found
		}
	}
	return false, false
}

// Scanner finds the first strong letter of a paragraph whose text comes in
// pieces, as a RichText's segments and rows hold it.
type Scanner struct {
	s          scanner
	rtl, found bool
	done       bool
}

// Scan takes the next piece of the paragraph and reports whether its
// direction is known: from a strong letter, or as the paragraph ended
// without one.
func (s *Scanner) Scan(text string) bool {
	for len(text) > 0 && !s.done {
		r, size := utf8.DecodeRuneInString(text)
		text = text[size:]
		s.rtl, s.found, s.done = s.s.next(r)
	}
	return s.done
}

// ScanRunes is Scan for runes.
func (s *Scanner) ScanRunes(text []rune) bool {
	for _, r := range text {
		if s.done {
			break
		}
		s.rtl, s.found, s.done = s.s.next(r)
	}
	return s.done
}

// Direction returns the paragraph's direction from what Scan found:
// [bellui.TextDirectionLTR] or [bellui.TextDirectionRTL], or
// [bellui.TextDirectionAuto] (the ambient direction, rule P3) when no strong
// letter was found.
func (s *Scanner) Direction() bellui.TextDirection {
	switch {
	case !s.found:
		return bellui.TextDirectionAuto
	case s.rtl:
		return bellui.TextDirectionRTL
	}
	return bellui.TextDirectionLTR
}

// Effective is the base direction text with dir is laid out in: dir, or for
// TextDirectionAuto inside a direction scope that makes text take its
// direction from its letters, [bellui.TextDirectionFirstStrong] (#1733).
func Effective(dir bellui.TextDirection) bellui.TextDirection {
	if dir == bellui.TextDirectionAuto {
		return uidir.Text()
	}
	return dir
}

// RTL reports whether a paragraph of text with base direction dir is
// right-to-left: by its first strong letter for
// [bellui.TextDirectionFirstStrong], falling back to the UI direction.
func RTL(dir bellui.TextDirection, text string) bool {
	switch Effective(dir) {
	case bellui.TextDirectionLTR:
		return false
	case bellui.TextDirectionRTL:
		return true
	case bellui.TextDirectionFirstStrong:
		if rtl, ok := FirstStrong(text); ok {
			return rtl
		}
	}
	return lang.IsRTLDirection()
}

// RTLRunes is RTL for runes.
func RTLRunes(dir bellui.TextDirection, text []rune) bool {
	if Effective(dir) == bellui.TextDirectionFirstStrong {
		if rtl, ok := FirstStrongRunes(text); ok {
			return rtl
		}
		return lang.IsRTLDirection()
	}
	return RTL(dir, "")
}

// ResolveAlign is lang.ResolveAlign for text with base direction dir: text
// that takes its direction from its letters has leading and trailing at the
// edges its own direction gives, whatever the UI's.
func ResolveAlign(a bellui.TextAlign, dir bellui.TextDirection, text string) bellui.TextAlign {
	if Effective(dir) != bellui.TextDirectionFirstStrong {
		return lang.ResolveAlign(a)
	}
	return Align(a, RTL(dir, text))
}

// Align returns a as an edge: leading and trailing swapped when rtl.
func Align(a bellui.TextAlign, rtl bool) bellui.TextAlign {
	if !rtl {
		return a
	}
	switch a {
	case bellui.TextAlignLeading:
		return bellui.TextAlignTrailing
	case bellui.TextAlignTrailing:
		return bellui.TextAlignLeading
	}
	return a
}
