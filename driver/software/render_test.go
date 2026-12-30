package software

import (
	"image/color"
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/internal/painter"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

func TestRender(t *testing.T) {
	obj := widget.NewLabel("Hi")
	test.AssertImageMatches(t, "label.png", Render(obj, test.Theme()))
	painter.ClearFontCache() // avoid side effects of the cause of pre-rebrand tracker #4937
	test.AssertImageMatches(t, "label_ugly_theme.png", Render(obj, test.NewTheme()))
	painter.ClearFontCache() // avoid side effects of the cause of pre-rebrand tracker #4937
}

func TestRender_State(t *testing.T) {
	obj := widget.NewButtonWithIcon("Cancel", theme.CancelIcon(), func() {})
	test.AssertImageMatches(t, "button.png", Render(obj, test.Theme()))

	obj.SetImportance(widget.HighImportance)
	obj.Refresh()
	test.AssertImageMatches(t, "button_important.png", Render(obj, test.Theme()))
}

func TestRender_Focus(t *testing.T) {
	obj := widget.NewEntry()
	test.AssertImageMatches(t, "entry.png", Render(obj, test.Theme()))

	obj.FocusGained()
	test.AssertImageMatches(t, "entry_focus.png", Render(obj, test.Theme()))
}

func TestRenderCanvas(t *testing.T) {
	obj := container.NewAppTabs(
		container.NewTabItem("Tab 1", container.NewVBox(
			widget.NewLabel("Label"),
			widget.NewButton("Button", func() {}),
		)),
	)

	c := NewCanvas()
	c.SetContent(obj)

	if bellui.CurrentDevice().IsMobile() {
		test.AssertImageMatches(t, "canvas_mobile.png", RenderCanvas(c, test.Theme()))
	} else {
		test.AssertImageMatches(t, "canvas.png", RenderCanvas(c, test.Theme()))
	}
}

func TestRender_ImageSize(t *testing.T) {
	image := canvas.NewImageFromFile("../../theme/testdata/bellui.png")
	image.SetFillMode(canvas.ImageFillOriginal)
	bg := canvas.NewCircle(color.NRGBA{255, 0, 0, 128})
	bg.SetStrokeColor(color.White)
	bg.SetStrokeWidth(5)

	c := container.NewStack(image, bg)

	test.AssertImageMatches(t, "image_size.png", Render(c, test.Theme()))
}
