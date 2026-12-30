package rtl

import (
	"testing"

	"github.com/belluikit/bellui/v2"
)

func TestFirstStrong(t *testing.T) {
	for text, want := range map[string]bellui.TextDirection{
		"Growth %":        bellui.TextDirectionLTR,
		"% Growth":        bellui.TextDirectionLTR,
		"النمو %":         bellui.TextDirectionRTL,
		"-50 שלום":        bellui.TextDirectionRTL,
		"(EMA 9) الإشارة": bellui.TextDirectionLTR,
		"-50":             bellui.TextDirectionAuto,
		"<":               bellui.TextDirectionAuto,
		"":                bellui.TextDirectionAuto,
	} {
		if got := FirstStrong(text); got != want {
			t.Errorf("FirstStrong(%q) = %v, want %v", text, got, want)
		}
	}
}
