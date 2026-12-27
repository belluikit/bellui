package common

import (
	"fmt"
	"testing"
	"time"

	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/test"
	"github.com/belluikit/bellui/widget"
)

// What tabs cost as pages are added: only one is ever shown.
func TestV2TabCost(t *testing.T) {
	test.NewTempApp(t)
	for _, pages := range []int{1, 5, 20} {
		var items []*container.TabItem
		for p := range pages {
			rows := make([]core.CanvasObject, 100)
			for i := range rows {
				rows[i] = widget.NewButton(fmt.Sprint("row ", i), nil)
			}
			items = append(items, container.NewTabItem(fmt.Sprint("t", p), container.NewVBox(rows...)))
		}
		tabs := container.NewAppTabs(items...)
		c := walkedCanvas(tabs)
		best := func(f func()) time.Duration {
			b := time.Hour
			for range 60 {
				at := time.Now()
				f()
				b = min(b, time.Since(at))
			}
			return b
		}
		static := best(func() { c.EnsureMinSize(); c.WalkTrees(nil, nil) })
		allocs := testing.AllocsPerRun(50, func() { c.EnsureMinSize(); c.WalkTrees(nil, nil) })
		full := best(func() { c.minSizeFull.Store(true); c.EnsureMinSize(); c.WalkTrees(nil, nil) })
		sel := 0
		change := best(func() { sel++; tabs.SelectIndex(sel % pages); c.minSizeFull.Store(true); c.EnsureMinSize() })
		t.Logf("TABS\t%d pages of 100 buttons: static %v (%.0f allocs), full measure %v, change tab %v", pages, static, allocs, full, change)
	}
}
