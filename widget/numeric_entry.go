package widget

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/lang"
)

// NumericEntry is an Entry that only accepts numeric input.
// Text is right-aligned by default. Non-numeric keystrokes are silently rejected.
//
// Since: 1.0
type NumericEntry struct {
	Entry

	allowFloat, allowNegative, localeFormat bool

	min, max *float64 // nil is no limit

	onValueChanged        func(float64)
	valueChangedListeners listen.List[func(float64)]
	onTypedKey            func(*event.KeyEvent) bool
}

// NewNumericEntry creates a new right-aligned entry that accepts floating point numbers.
//
// Since: 1.0
func NewNumericEntry() *NumericEntry {
	return newNumericEntry(true)
}

// NewIntegerEntry creates a new right-aligned entry that accepts integers only.
//
// Since: 1.0
func NewIntegerEntry() *NumericEntry {
	return newNumericEntry(false)
}

func newNumericEntry(allowFloat bool) *NumericEntry {
	e := &NumericEntry{allowFloat: allowFloat, allowNegative: true}
	e.alignment = bellui.TextAlignTrailing
	e.validateWithBorder = true
	e.validatorOwn = e.checkNumber
	e.textHook = e.textChanged
	e.ExtendBaseWidget(e)
	return e
}

// Value returns the current numeric value, or 0 and an error if the text is not a valid number.
func (e *NumericEntry) Value() (float64, error) {
	return e.parse(e.Text())
}

// parse converts a string to a number honouring LocaleFormat, treating empty and
// intermediate states ("", "-", the bare separator) as errors.
func (e *NumericEntry) parse(s string) (float64, error) {
	dec := e.decimalSep()
	if s == "" || s == "-" || s == dec || s == "-"+dec {
		return 0, fmt.Errorf("empty or incomplete")
	}
	if e.localeFormat {
		return lang.ParseLocaleFloat(s)
	}
	return strconv.ParseFloat(s, 64)
}

// textChanged reports the value after a change of the text. A check of the text
// (Validate) doesn't come here, so it reports nothing.
func (e *NumericEntry) textChanged(silent bool) {
	if silent {
		return
	}
	if v, err := e.parse(e.text); err == nil {
		e.fireValueChanged(v)
	}
}

// SetValue sets the entry text to the string representation of the given value.
func (e *NumericEntry) SetValue(v float64) { e.SetText(e.format(v)) }

// format is v as the entry writes it.
func (e *NumericEntry) format(v float64) string {
	switch {
	case e.localeFormat:
		return lang.FormatDecimal(v, -1)
	case e.allowFloat:
		return strconv.FormatFloat(v, 'f', -1, 64)
	default:
		return strconv.FormatInt(int64(v), 10)
	}
}

// SetBounds sets both Min and Max. Pass math.Inf(-1) or math.Inf(1) to clear a bound.
func (e *NumericEntry) SetBounds(min, max float64) {
	if min == e.Min() && max == e.Max() {
		return
	}
	if math.IsInf(min, -1) {
		e.min = nil
	} else {
		e.min = &min
	}
	if math.IsInf(max, 1) {
		e.max = nil
	} else {
		e.max = &max
	}
	e.Validate()
}

// TypedKey forwards key events to OnTypedKey if set, then to the Entry.
func (e *NumericEntry) TypedKey(key *event.KeyEvent) {
	if e.onTypedKey != nil && e.onTypedKey(key) {
		return
	}
	e.Entry.TypedKey(key)
}

// TypedRune filters non-numeric characters before passing to the Entry.
func (e *NumericEntry) TypedRune(r rune) {
	if unicode.IsDigit(r) {
		e.Entry.TypedRune(r)
		return
	}
	dec := e.decimalSep()
	if decRune, ok := decimalSepRune(dec); ok && r == decRune && e.allowFloat {
		// Only allow one decimal separator.
		if !strings.Contains(e.text, dec) {
			e.Entry.TypedRune(r)
		}
		return
	}
	if e.localeFormat {
		grp := lang.GroupSeparator()
		if grp != "" && r == []rune(grp)[0] {
			e.Entry.TypedRune(r)
			return
		}
	}
	if r == '-' && e.allowNegative {
		// Only allow minus at the beginning.
		if e.cursorColumn == 0 && !strings.Contains(e.text, "-") {
			e.Entry.TypedRune(r)
		}
		return
	}
	// Reject everything else silently.
}

func (e *NumericEntry) decimalSep() string {
	if e.localeFormat {
		return lang.DecimalSeparator()
	}
	return "."
}

// decimalSepRune returns the first rune of a decimal separator string, guarding
// against an empty separator from a misconfigured locale.
func decimalSepRune(dec string) (rune, bool) {
	r := []rune(dec)
	if len(r) == 0 {
		return 0, false
	}
	return r[0], true
}

// ReplaceAccessibleSelection filters non-numeric content before applying the
// edit, so range replacements that bypass TypedRune — the accessibility text
// protocols and the mobile text-input / IME mirror (pre-rebrand tracker #771), which route
// select-and-replace and paste-like edits through this path — still respect the
// numeric constraint (pre-rebrand tracker #782). An empty replacement (a deletion) passes through;
// a replacement that filters down to nothing is dropped, matching TypedRune's
// silent rejection.
func (e *NumericEntry) ReplaceAccessibleSelection(text string) {
	if text != "" {
		text = e.filterPasteContent(text)
		if text == "" {
			return
		}
	}
	e.Entry.ReplaceAccessibleSelection(text)
}

// TypedShortcut intercepts paste to filter non-numeric content.
func (e *NumericEntry) TypedShortcut(s core.Shortcut) {
	if paste, ok := s.(*bellui.ShortcutPaste); ok {
		content := paste.Clipboard.Content()
		filtered := e.filterPasteContent(content)
		if filtered == "" {
			return
		}
		// Feed the filtered text through an in-memory clipboard rather than
		// mutating (and restoring) the system clipboard, which is racy and
		// would clobber it if the embedded paste panicked before restore.
		e.Entry.TypedShortcut(&bellui.ShortcutPaste{Clipboard: &memoryClipboard{content: filtered}})
		return
	}
	e.Entry.TypedShortcut(s)
}

// memoryClipboard is a non-system, in-memory clipboard used to deliver filtered
// paste content to the embedded Entry without touching the real clipboard.
type memoryClipboard struct {
	content string
}

func (c *memoryClipboard) Content() string     { return c.content }
func (c *memoryClipboard) SetContent(s string) { c.content = s }

func (e *NumericEntry) filterPasteContent(s string) string {
	var b strings.Builder
	dec := e.decimalSep()
	decRune, hasDecSep := decimalSepRune(dec)
	hasDec := strings.Contains(e.text, dec)
	hasMinus := strings.Contains(e.text, "-")

	var grpRune rune
	if e.localeFormat {
		grp := lang.GroupSeparator()
		if grp != "" {
			grpRune = []rune(grp)[0]
		}
	}

	for i, r := range s {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
			continue
		}
		if hasDecSep && r == decRune && e.allowFloat && !hasDec {
			hasDec = true
			b.WriteRune(r)
			continue
		}
		if grpRune != 0 && r == grpRune {
			b.WriteRune(r)
			continue
		}
		if r == '-' && e.allowNegative && !hasMinus && i == 0 && e.cursorColumn == 0 {
			hasMinus = true
			b.WriteRune(r)
			continue
		}
	}
	return b.String()
}

// checkNumber says what is wrong with a text. Nothing is, with one that can still
// become a number.
func (e *NumericEntry) checkNumber(s string) error {
	dec := e.decimalSep()
	if s == "" || s == "-" || s == dec || s == "-"+dec {
		return nil // allow intermediate states while typing
	}
	var v float64
	var err error
	if e.localeFormat {
		v, err = lang.ParseLocaleFloat(s)
	} else {
		v, err = strconv.ParseFloat(s, 64)
	}
	if err != nil {
		return fmt.Errorf("invalid number")
	}
	if !e.allowFloat && s != strconv.FormatInt(int64(v), 10) {
		// Has decimal in integer-only mode (could happen via SetText).
		return fmt.Errorf("integer required")
	}
	if e.min != nil && v < *e.min {
		return fmt.Errorf("minimum is %g", *e.min)
	}
	if e.max != nil && v > *e.max {
		return fmt.Errorf("maximum is %g", *e.max)
	}
	return nil
}
