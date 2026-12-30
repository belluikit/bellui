package sparkline

import (
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/test"
)

// The value tooltip sits in the window's overlays, outside any direction
// scope around the sparkline, so it takes the sparkline's directions as it
// opens (#1744).
func TestSparkline_TooltipFollowsScope(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	// tooltip opens one under a scope and draws it with a text of the test's in
	// it, as its own has only digits. Where the text takes its direction from the
	// scope and not from its letters, its "!" is on the other side.
	tooltip := func(firstStrong bool) image.Image {
		s := NewLine([]float64{10, 20, 30})
		var inner core.CanvasObject = container.NewVBox(s)
		if firstStrong {
			inner = container.NewDirectionScope(inner, bellui.TextDirectionFirstStrong)
		}
		w := test.NewTempWindow(t, container.NewDirectionScope(inner, bellui.DirectionRTL))
		w.Resize(geo.NewSize(300, 200))

		s.showTooltip(1, geo.NewPos(20, 10))
		require.NotNil(t, s.tooltipPopup, "the tooltip is open")
		content := s.tooltipPopup.Content().(*bellui.Container)
		assert.Equal(t, bellui.DirectionRTL, container.DirectionOf(content), "the sparkline's layout direction")
		text := canvas.NewText("Hello!", color.White)
		text.Resize(content.Size())
		content.Add(text)
		return w.Canvas().Capture()
	}
	assert.NotEqual(t, tooltip(false), tooltip(true), "the tooltip took no text direction from the scope")
	assert.Equal(t, tooltip(true), tooltip(true), "and nothing else tells the two apart")
}
