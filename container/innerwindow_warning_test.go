package container

import (
	"testing"

	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

func TestInnerWindow_NoExtendBaseWidgetWarning(t *testing.T) {
	test.NewTempApp(t)
	assertNoExtendBaseWidgetWarning(t, func() {
		test.TempWidgetRenderer(t, NewInnerWindow("Title", widget.NewLabel("x")))
	})
}
