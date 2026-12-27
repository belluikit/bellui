package container

import (
	"fmt"
	"testing"
	"time"

	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/test"
	"github.com/belluikit/bellui/widget"
)

// A resize that changes how many of 8 tabs fit on every step, and one that doesn't.
func TestV2BarResizeCost(t *testing.T) {
	test.NewTempApp(t)
	tabs := NewAppTabs()
	for i := range 8 {
		tabs.Append(NewTabItem(fmt.Sprint("Tab ", i), widget.NewLabel("x")))
	}
	w := test.NewTempWindow(t, tabs)
	w.Resize(geo.NewSize(900, 300))
	for _, c := range []struct {
		name string
		a, b float32
	}{{"count changes", 200, 420}, {"count stays", 300, 302}} {
		best := time.Hour
		for range 400 {
			at := time.Now()
			tabs.Resize(geo.NewSize(c.a, 280))
			tabs.Resize(geo.NewSize(c.b, 280))
			best = min(best, time.Since(at)/2)
		}
		t.Logf("BAR\t%s: %v a resize", c.name, best)
	}
}
