package textdir

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/internal/uidir"
	"github.com/belluikit/bellui/v2/lang"
)

func TestFirstStrong(t *testing.T) {
	for _, tc := range []struct {
		text    string
		rtl, ok bool
	}{
		{"هذا يومي!", true, true},
		{"שלום world", true, true},
		{"Hello עולם", false, true},
		{"123 ،!", false, false},
		{"", false, false},
		{"« 42 » שלום", true, true},
		// An isolate's letters do not count (P2).
		{"\u2067abc\u2069 שלום", true, true},
		{"\u2068שלום\u2069 abc", false, true},
		// Nor does the next paragraph's.
		{"12\nשלום", false, false},
	} {
		rtl, ok := FirstStrong(tc.text)
		assert.Equal(t, tc.ok, ok, "%q found", tc.text)
		assert.Equal(t, tc.rtl, rtl, "%q rtl", tc.text)
		rtl, ok = FirstStrongRunes([]rune(tc.text))
		assert.Equal(t, tc.ok, ok, "%q found, runes", tc.text)
		assert.Equal(t, tc.rtl, rtl, "%q rtl, runes", tc.text)
	}
}

func TestScannerAcrossPieces(t *testing.T) {
	var s Scanner
	assert.False(t, s.Scan("12 "))
	assert.False(t, s.Scan("\u2067abc"))
	assert.False(t, s.Scan("\u2069 "))
	assert.True(t, s.Scan("ש"))
	assert.Equal(t, bellui.TextDirectionRTL, s.Direction())

	s = Scanner{}
	assert.True(t, s.Scan("12\n"), "the paragraph ended")
	assert.Equal(t, bellui.TextDirectionAuto, s.Direction(), "no letter: ambient (P3)")
}

func TestRTLAndAlign(t *testing.T) {
	defer bellui.SetLayoutDirection(bellui.DirectionAuto)
	for _, ui := range []bellui.Direction{bellui.DirectionLTR, bellui.DirectionRTL} {
		bellui.SetLayoutDirection(ui)
		uiRTL := ui == bellui.DirectionRTL
		fs := bellui.TextDirectionFirstStrong

		assert.True(t, RTL(fs, "هذا يومي!"), "ui %v", ui)
		assert.False(t, RTL(fs, "Hello!"), "ui %v", ui)
		assert.Equal(t, uiRTL, RTL(fs, "123!"), "no letter: the UI's, ui %v", ui)
		assert.Equal(t, uiRTL, RTL(bellui.TextDirectionAuto, "هذا"), "Auto is the UI's, ui %v", ui)
		assert.False(t, RTL(bellui.TextDirectionLTR, "هذا"))
		assert.True(t, RTLRunes(fs, []rune("שלום")))

		assert.Equal(t, bellui.TextAlignTrailing, ResolveAlign(bellui.TextAlignLeading, fs, "هذا"), "ui %v", ui)
		assert.Equal(t, bellui.TextAlignLeading, ResolveAlign(bellui.TextAlignLeading, fs, "Hello"), "ui %v", ui)
		assert.Equal(t, bellui.TextAlignCenter, ResolveAlign(bellui.TextAlignCenter, fs, "هذا"))
		want := bellui.TextAlignLeading
		if uiRTL {
			want = bellui.TextAlignTrailing
		}
		assert.Equal(t, want, ResolveAlign(bellui.TextAlignLeading, bellui.TextDirectionAuto, "Hello"), "ui %v", ui)
	}
}

// A text direction is not a layout one: set as the UI's, it is Auto.
func TestFirstStrongIsAutoForLayout(t *testing.T) {
	defer bellui.SetLayoutDirection(bellui.DirectionAuto)
	bellui.SetLayoutDirection(bellui.DirectionRTL)
	bellui.SetLayoutDirection(bellui.TextDirectionFirstStrong)
	assert.Equal(t, bellui.DirectionAuto, bellui.CurrentLayoutDirection())

	// A scope given it pushes nothing: inside, the UI's direction holds.
	bellui.SetLayoutDirection(bellui.DirectionRTL)
	uidir.Push(bellui.TextDirectionFirstStrong)
	assert.True(t, lang.IsRTLDirection(), "the UI's RTL holds inside")
	uidir.Pop(bellui.TextDirectionFirstStrong)
	uidir.Push(bellui.DirectionLTR)
	uidir.Push(bellui.TextDirectionFirstStrong)
	uidir.Pop(bellui.TextDirectionFirstStrong)
	assert.False(t, lang.IsRTLDirection(), "popping it pops nothing")
	uidir.Pop(bellui.DirectionLTR)
	assert.True(t, lang.IsRTLDirection())
}
