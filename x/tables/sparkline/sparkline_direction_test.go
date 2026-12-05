package sparkline

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/internal/driver"
	"github.com/belluikit/bellui/lang"
	"github.com/belluikit/bellui/test"
)

// The value tooltip sits in the window's overlays, outside any direction
// scope around the sparkline, so it takes the sparkline's directions as it
// opens (#1744).
func TestSparkline_TooltipFollowsScope(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	s := NewLine([]float64{10, 20, 30})
	inner := container.NewDirectionScope(container.NewVBox(s), bellui.TextDirectionFirstStrong)
	w := test.NewTempWindow(t, container.NewDirectionScope(inner, bellui.DirectionRTL))
	w.Resize(geo.NewSize(300, 200))

	s.showTooltip(1, geo.NewPos(20, 10))
	require.NotNil(t, s.tooltipPopup, "the tooltip is open")
	content := s.tooltipPopup.Content
	assert.Equal(t, bellui.DirectionRTL, container.DirectionOf(content), "the sparkline's layout direction")
	assert.Equal(t, bellui.TextDirectionFirstStrong, driver.TextDirectionOf(content), "and its text direction")
}
