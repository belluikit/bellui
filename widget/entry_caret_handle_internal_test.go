//go:build !mobile

package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
)

// The caret drag-handle is touch-gated like the selection handles (pre-rebrand tracker #943): off
// mobile a touch event summons no overlay, keeping desktop behavior and the
// shared render masters unchanged.
func TestEntry_CaretHandle_NotShownOffMobile(t *testing.T) {
	test.NewTempApp(t)
	e := NewMultiLineEntry()
	w := test.NewTempWindow(t, e)
	w.Resize(geo.NewSize(200, 100))
	e.SetText("hello world")
	w.Canvas().Focus(e)

	e.TouchDown(&mobile.TouchEvent{PointEvent: event.PointEvent{Position: geo.NewPos(10, 10)}})
	assert.Nil(t, e.caretHandle, "no caret handle is created on a non-mobile device")
	assert.Empty(t, w.Canvas().Overlays().List())
}
