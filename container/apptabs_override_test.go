//go:build !mobile

package container_test

import (
	"testing"

	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

func TestAppTabs_OverrideMobile(t *testing.T) {
	test.NewTempApp(t)

	item1 := &container.TabItem{Text: "Test1", Content: widget.NewLabel("Text 1")}
	item2 := &container.TabItem{Text: "Test2", Content: widget.NewLabel("Text 2")}
	item3 := &container.TabItem{Text: "Test3", Content: widget.NewLabel("Text 3")}
	tabs := container.NewAppTabs(item1, item2, item3)
	w := test.NewWindow(tabs)
	defer w.Close()
	w.SetPadded(false)
	c := w.Canvas()

	min := tabs.MinSize()
	w.Resize(min)

	test.AssertRendersToMarkup(t, "apptabs/desktop/tab_location_top.xml", c)

	override := container.NewThemeOverride(tabs, test.Theme())
	override.SetDeviceIsMobile(true)
	w.SetContent(override)
	w.Resize(min.AddWidthHeight(-4, -0))

	// Own master: desktop builds simulating a mobile device measure text a
	// fraction differently than true mobile-tagged builds, so this cannot
	// share apptabs/mobile/tab_location_top.xml with apptabs_mobile_test.go.
	test.AssertRendersToMarkup(t, "apptabs/mobile/tab_location_top_override.xml", c)
}
