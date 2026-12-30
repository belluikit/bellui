package widget

import (
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/data/binding"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/painter/software"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"

	"github.com/stretchr/testify/assert"
)

func TestLabel_Binding(t *testing.T) {
	label := NewLabel("Init")
	assert.Equal(t, "Init", label.text)

	str := binding.NewString()
	label.Bind(str)
	waitForBinding()
	assert.Equal(t, "", label.text)

	str.Set("Updated")
	waitForBinding()
	assert.Equal(t, "Updated", label.text)

	label.Unbind()
	waitForBinding()
	assert.Equal(t, "Updated", label.text)
}

// TestLabel_LocalizedBinding is the end-to-end scenario from pre-rebrand tracker #90: a Label whose
// text comes from a localized binding re-translates on a live SetLocale, with no
// manual rebuild.
func TestLabel_LocalizedBinding(t *testing.T) {
	test.NewApp()
	lang.SetLocale("en")
	t.Cleanup(func() { lang.SetLocale("") })

	label := NewLabelWithData(binding.NewLocalizedString("Cancel"))
	waitForBinding()
	assert.Equal(t, "Cancel", label.text)

	lang.SetLocale("fr-FR")
	waitForBinding()
	assert.Equal(t, "Annuler", label.text)

	lang.SetLocale("en")
	waitForBinding()
	assert.Equal(t, "Cancel", label.text)
}

func TestLabel_Hide(t *testing.T) {
	label := NewLabel("Test")
	label.CreateRenderer()
	label.Hide()
	label.Refresh()

	assert.False(t, label.Visible())
	assert.True(t, label.provider.Visible()) // we don't propagate hide

	label.Show()
	assert.True(t, label.Visible())
	assert.True(t, label.provider.Visible())
}

func TestLabel_MinSize(t *testing.T) {
	label := NewLabel("Test")
	minA := label.MinSize()

	assert.Less(t, theme.InnerPadding(), minA.Width)

	label.SetText("Longer")
	minB := label.MinSize()
	assert.Less(t, minA.Width, minB.Width)

	label.text = "."
	label.Refresh()
	minC := label.MinSize()
	assert.Greater(t, minB.Width, minC.Width)
}

func TestLabel_Resize(t *testing.T) {
	label := NewLabel("Test")
	label.CreateRenderer()
	size := geo.NewSize(100, 20)
	label.Resize(size)

	assert.Equal(t, size, label.Size())
	assert.Equal(t, size, label.provider.Size())

	label.SetText("Longer")
	assert.Equal(t, size, label.Size())
	assert.Equal(t, size, label.provider.Size())
}

func TestLabel_Text(t *testing.T) {
	label := &Label{text: "Test"}
	label.Refresh()

	assert.Equal(t, "Test", label.text)
	assert.Equal(t, "Test", labelTextRenderTexts(label)[0].Text())
}

func TestLabel_Text_Refresh(t *testing.T) {
	label := &Label{text: ""}

	assert.Equal(t, "", label.text)
	assert.Equal(t, "", labelTextRenderTexts(label)[0].Text())

	label.text = "Test"
	label.Refresh()
	assert.Equal(t, "Test", label.text)
	assert.Equal(t, "Test", labelTextRenderTexts(label)[0].Text())
}

func TestLabel_SetText(t *testing.T) {
	label := &Label{text: "Test"}
	label.SetText("Crashy")
	label.Refresh()
	label.SetText("New")

	assert.Equal(t, "New", label.text)
	assert.Equal(t, "New", labelTextRenderTexts(label)[0].Text())
}

func TestLabel_Alignment(t *testing.T) {
	label := &Label{text: "Test", alignment: bellui.TextAlignTrailing}
	label.Refresh()

	assert.Equal(t, bellui.TextAlignTrailing, labelTextRenderTexts(label)[0].Alignment())
}

func TestLabel_Alignment_Later(t *testing.T) {
	label := &Label{text: "Test"}
	label.Refresh()
	assert.Equal(t, bellui.TextAlignLeading, labelTextRenderTexts(label)[0].Alignment())

	label.alignment = bellui.TextAlignTrailing
	label.Refresh()
	assert.Equal(t, bellui.TextAlignTrailing, labelTextRenderTexts(label)[0].Alignment())
}

func TestText_MinSize_MultiLine(t *testing.T) {
	textOneLine := NewLabel("Break")
	min := textOneLine.MinSize()
	textMultiLine := NewLabel("Bre\nak")
	rich := test.TempWidgetRenderer(t, textMultiLine).Objects()[0].(*RichText)
	min2 := textMultiLine.MinSize()

	assert.Less(t, min2.Width, min.Width)
	assert.Greater(t, min2.Height, min.Height)

	yPos := float32(-1)
	for _, text := range test.TempWidgetRenderer(t, rich).(*textRenderer).Objects() {
		assert.Less(t, text.Size().Height, min2.Height)
		assert.Greater(t, text.Position().Y, yPos)
		yPos = text.Position().Y
	}
}

func TestText_MinSizeAdjustsWithContent(t *testing.T) {
	text := NewLabel("Line 1\nLine 2\n")
	initialMin := text.MinSize()

	text.SetText("Line 1\nLine 2\nLonger Line\n")
	assert.Greater(t, text.MinSize().Width, initialMin.Width)
	assert.Greater(t, text.MinSize().Height, initialMin.Height)

	text.SetText("Line 1\nLine 2\n")
	assert.Equal(t, initialMin, text.MinSize())
	assert.Equal(t, initialMin, text.provider.MinSize())
}

func TestLabel_ApplyTheme(t *testing.T) {
	text := NewLabel("Line 1")
	text.Hide()
	rich := test.TempWidgetRenderer(t, text).Objects()[0].(*RichText)

	render := test.TempWidgetRenderer(t, rich).(*textRenderer)
	assert.Equal(t, theme.Color(theme.ColorNameForeground), render.Objects()[0].(*canvas.Text).Color())
	text.Show()
	assert.Equal(t, theme.Color(theme.ColorNameForeground), render.Objects()[0].(*canvas.Text).Color())
}

func TestLabel_CreateRendererDoesNotAffectSize(t *testing.T) {
	text := NewLabel("Hello")
	text.Resize(text.MinSize())
	size := text.Size()
	assert.NotEqual(t, geo.NewSize(0, 0), size)
	assert.Equal(t, size, text.MinSize())

	r := text.CreateRenderer()
	assert.Equal(t, size, text.Size())
	assert.Equal(t, size, text.MinSize())
	assert.Equal(t, size, r.MinSize())
	r.Layout(size)
	assert.Equal(t, size, text.Size())
	assert.Equal(t, size, text.MinSize())
}

func TestLabel_ChangeTruncate(t *testing.T) {
	test.NewTempApp(t)

	c := test.NewCanvasWithPainter(software.NewPainter())
	c.SetPadded(false)
	text := NewLabel("Hello")
	c.SetContent(text)
	c.Resize(text.MinSize())
	test.AssertRendersToMarkup(t, "label/default.xml", c)

	truncSize := text.MinSize().Subtract(geo.NewSize(10, 0))
	text.Resize(truncSize)
	text.truncation = bellui.TextTruncateClip
	text.Refresh()
	test.AssertRendersToMarkup(t, "label/truncate.xml", c)
}

func TestLabel_Select(t *testing.T) {
	l := NewLabel("Hello")
	l.selectable = true

	assert.Empty(t, l.SelectedText())
	assert.Equal(t, 2, len(test.WidgetRenderer(l).Objects()))

	sel := test.WidgetRenderer(l).Objects()[0].(*focusSelectable)
	sel.MouseDown(&desktop.MouseEvent{
		Button:     desktop.MouseButtonPrimary,
		PointEvent: event.PointEvent{Position: geo.NewPos(15, 10)},
	})
	sel.Dragged(&event.DragEvent{
		Dragged:    geo.Delta{DX: 15, DY: 0},
		PointEvent: event.PointEvent{Position: geo.NewPos(30, 10)},
	})
	sel.DragEnd()
	sel.MouseUp(&desktop.MouseEvent{
		Button:     desktop.MouseButtonPrimary,
		PointEvent: event.PointEvent{Position: geo.NewPos(30, 10)},
	})
	assert.Equal(t, "el", l.SelectedText())

	sel.TypedShortcut(&bellui.ShortcutCopy{})
	assert.Equal(t, "el", bellui.CurrentApp().Clipboard().Content())

	l.selectable = false
	l.Refresh()
	assert.Equal(t, 1, len(test.WidgetRenderer(l).Objects()))
	assert.Empty(t, l.SelectedText())
}

func TestLabel_SelectWord(t *testing.T) {
	l := NewLabel("Hello")
	l.selectable = true

	assert.Empty(t, l.SelectedText())

	sel := test.WidgetRenderer(l).Objects()[0].(*focusSelectable)
	sel.DoubleTapped(&event.PointEvent{Position: geo.NewPos(15, 10)})
	assert.Equal(t, "Hello", l.SelectedText())
}

func TestLabel_SelectLine(t *testing.T) {
	l := NewLabel("Longer line")
	l.selectable = true

	assert.Empty(t, l.SelectedText())

	sel := test.WidgetRenderer(l).Objects()[0].(*focusSelectable)
	pointEvent := event.PointEvent{Position: geo.NewPos(15, 10)}
	tapEvent := &desktop.MouseEvent{
		Button:     desktop.MouseButtonPrimary,
		PointEvent: pointEvent,
	}
	sel.DoubleTapped(&pointEvent)
	sel.MouseDown(tapEvent)
	sel.MouseUp(tapEvent)

	assert.Equal(t, "Longer line", l.SelectedText())
}

func TestNewLabelWithData(t *testing.T) {
	str := binding.NewString()
	str.Set("Init")

	label := NewLabelWithData(str)
	waitForBinding()
	assert.Equal(t, "Init", label.text)
}

func TestLabelImportance(t *testing.T) {
	test.NewTempApp(t)
	test.ApplyTheme(t, test.Theme())

	lbl := NewLabel("hello, bellui")
	w := test.NewWindow(lbl)
	defer w.Close()

	test.AssertImageMatches(t, "label/label_importance_medium.png", w.Canvas().Capture())

	lbl.importance = LowImportance
	lbl.Refresh()
	test.AssertImageMatches(t, "label/label_importance_low.png", w.Canvas().Capture())

	lbl.importance = MediumImportance
	lbl.Refresh()
	test.AssertImageMatches(t, "label/label_importance_medium.png", w.Canvas().Capture())

	lbl.importance = HighImportance
	lbl.Refresh()
	test.AssertImageMatches(t, "label/label_importance_high.png", w.Canvas().Capture())

	lbl.importance = DangerImportance
	lbl.Refresh()
	test.AssertImageMatches(t, "label/label_importance_danger.png", w.Canvas().Capture())

	lbl.importance = WarningImportance
	lbl.Refresh()
	test.AssertImageMatches(t, "label/label_importance_warning.png", w.Canvas().Capture())

	lbl.importance = SuccessImportance
	lbl.Refresh()
	test.AssertImageMatches(t, "label/label_importance_success.png", w.Canvas().Capture())
}

func TestLabelSizeNameWithSelection(t *testing.T) {
	if bellui.CurrentDevice().IsMobile() {
		t.Skip("exercises desktop mouse-driven selection; mobile selects via long-press")
	}
	l := NewLabel("Hello")
	l.selectable = true

	w := test.NewWindow(l)
	defer w.Close()

	assert.Empty(t, l.SelectedText())
	assert.Equal(t, 2, len(test.WidgetRenderer(l).Objects()))

	sel := test.WidgetRenderer(l).Objects()[0].(*focusSelectable)
	sel.MouseDown(&desktop.MouseEvent{
		Button:     desktop.MouseButtonPrimary,
		PointEvent: event.PointEvent{Position: geo.NewPos(15, 10)},
	})
	sel.Dragged(&event.DragEvent{
		Dragged:    geo.Delta{DX: 15, DY: 0},
		PointEvent: event.PointEvent{Position: geo.NewPos(30, 10)},
	})
	sel.DragEnd()
	sel.MouseUp(&desktop.MouseEvent{
		Button:     desktop.MouseButtonPrimary,
		PointEvent: event.PointEvent{Position: geo.NewPos(30, 10)},
	})
	assert.Equal(t, "el", l.SelectedText())

	test.AssertRendersToImage(t, "label/label_selection_defaultsize.png", w.Canvas())

	l.sizeName = theme.SizeNameHeadingText
	l.Refresh()
	w.SetContent(l) // updates window size

	test.AssertRendersToImage(t, "label/label_selection_headersize.png", w.Canvas())
}

func TestLabel_SelectableMode_All(t *testing.T) {
	l := NewLabel("Hello")
	l.selectable = false

	w := test.NewWindow(l)
	defer w.Close()

	// Default mode: per-widget, so non-selectable label has 1 renderer object
	assert.Equal(t, 1, len(test.WidgetRenderer(l).Objects()))
	assert.Empty(t, l.SelectedText())

	// Set window to SelectableAll — label should now be selectable
	w.SetSelectableMode(bellui.SelectableAll)
	l.Refresh()
	assert.Equal(t, 2, len(test.WidgetRenderer(l).Objects()))
}

// TestLabel_ObjectsReusedUntilChanged pins that a label's renderer hands the
// tree walks the same slice every frame, and a new one when its objects change,
// leaving the old one as it was (#554).
func TestLabel_ObjectsReusedUntilChanged(t *testing.T) {
	l := NewLabel("Hello")
	w := test.NewWindow(l)
	defer w.Close()
	r := test.WidgetRenderer(l)

	before := r.Objects()
	assert.Len(t, before, 1)
	assert.Zero(t, testing.AllocsPerRun(100, func() { r.Objects() }))

	l.selectable = true
	l.Refresh()
	after := r.Objects()
	assert.Len(t, after, 2)
	assert.Len(t, before, 1, "the slice returned before the change")
	assert.Same(t, l.provider, before[0])
	assert.Zero(t, testing.AllocsPerRun(100, func() { r.Objects() }))
}

func TestLabel_SelectableMode_None(t *testing.T) {
	l := NewLabel("Hello")
	l.selectable = true

	w := test.NewWindow(l)
	defer w.Close()

	// Selectable=true, default mode: per-widget, so selectable label has 2 renderer objects
	assert.Equal(t, 2, len(test.WidgetRenderer(l).Objects()))

	// Set window to SelectableNone — label should now be non-selectable
	w.SetSelectableMode(bellui.SelectableNone)
	l.Refresh()
	assert.Equal(t, 1, len(test.WidgetRenderer(l).Objects()))
	assert.Empty(t, l.SelectedText())
}

func TestLabel_SelectableMode_PerWidget(t *testing.T) {
	selectable := NewLabel("Selectable")
	selectable.selectable = true
	nonSelectable := NewLabel("NonSelectable")

	w := test.NewWindow(selectable)
	defer w.Close()

	// Default mode is SelectablePerWidget
	assert.Equal(t, bellui.SelectablePerWidget, w.SelectableMode())

	assert.Equal(t, 2, len(test.WidgetRenderer(selectable).Objects()))
	assert.Equal(t, 1, len(test.WidgetRenderer(nonSelectable).Objects()))
}

func labelTextRenderTexts(p core.Widget) []*canvas.Text {
	rich := cache.Renderer(p).Objects()[0].(*RichText)
	return richTextRenderTexts(rich)
}
