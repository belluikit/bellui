//go:build !no_glfw && !ci && !mobile && !wasm

package glfw

import (
	"image"
	"image/color"
	"io"
	"log"
	"os"
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/async"
	"github.com/belluikit/bellui/v2/internal/build"
	internalTest "github.com/belluikit/bellui/v2/internal/test"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/stretchr/testify/assert"
)

func TestGlCanvas_ChildMinSizeChangeAffectsAncestorsUpToRoot(t *testing.T) {
	if onLoop(t, TestGlCanvas_ChildMinSizeChangeAffectsAncestorsUpToRoot) {
		return
	}
	w := createWindow("Test")
	c := w.Canvas()
	leftObj1 := canvas.NewRectangle(color.Black)
	leftObj1.SetMinSize(geo.NewSize(100, 50))
	leftObj2 := canvas.NewRectangle(color.Black)
	leftObj2.SetMinSize(geo.NewSize(100, 50))
	leftCol := container.NewVBox(leftObj1, leftObj2)
	rightObj1 := canvas.NewRectangle(color.Black)
	rightObj1.SetMinSize(geo.NewSize(100, 50))
	rightObj2 := canvas.NewRectangle(color.Black)
	rightObj2.SetMinSize(geo.NewSize(100, 50))
	rightCol := container.NewVBox(rightObj1, rightObj2)
	content := container.NewHBox(leftCol, rightCol)

	w.SetContent(content)
	repaintWindow(w)

	oldCanvasSize := geo.NewSize(200+3*theme.Padding(), 100+3*theme.Padding())
	assert.Equal(t, oldCanvasSize, c.Size())

	leftObj1.SetMinSize(geo.NewSize(110, 60))
	c.Refresh(leftObj1)
	repaintWindow(w)

	expectedCanvasSize := oldCanvasSize.Add(geo.NewSize(10, 10))
	assert.Equal(t, expectedCanvasSize, c.Size())
}

func TestGlCanvas_ChildMinSizeChangeAffectsAncestorsUpToScroll(t *testing.T) {
	if onLoop(t, TestGlCanvas_ChildMinSizeChangeAffectsAncestorsUpToScroll) {
		return
	}
	w := createWindow("Test")
	c := w.Canvas()
	leftObj1 := canvas.NewRectangle(color.Black)
	leftObj1.SetMinSize(geo.NewSize(50, 50))
	leftObj2 := canvas.NewRectangle(color.Black)
	leftObj2.SetMinSize(geo.NewSize(50, 50))
	leftCol := container.NewVBox(leftObj1, leftObj2)
	rightObj1 := canvas.NewRectangle(color.Black)
	rightObj1.SetMinSize(geo.NewSize(50, 50))
	rightObj2 := canvas.NewRectangle(color.Black)
	rightObj2.SetMinSize(geo.NewSize(50, 50))
	rightCol := container.NewVBox(rightObj1, rightObj2)
	rightColScroll := container.NewScroll(rightCol)
	content := container.NewHBox(leftCol, rightColScroll)

	w.SetContent(content)
	oldCanvasSize := geo.NewSize(200+3*theme.Padding(), 100+3*theme.Padding())
	w.Resize(oldCanvasSize)
	repaintWindow(w)

	// child size change affects ancestors up to scroll
	oldCanvasSize = c.Size()
	oldRightScrollSize := rightColScroll.Size()
	oldRightColSize := rightCol.Size()
	rightObj1.SetMinSize(geo.NewSize(50, 100))
	c.Refresh(rightObj1)
	repaintWindow(w)

	assert.Equal(t, oldCanvasSize, c.Size())
	assert.Equal(t, oldRightScrollSize, rightColScroll.Size())
	expectedRightColSize := oldRightColSize.Add(geo.NewSize(0, 50))
	assert.Equal(t, expectedRightColSize, rightCol.Size())
}

func TestGlCanvas_ChildMinSizeChangesInDifferentScrollAffectAncestorsUpToScroll(t *testing.T) {
	if onLoop(t, TestGlCanvas_ChildMinSizeChangesInDifferentScrollAffectAncestorsUpToScroll) {
		return
	}
	w := createWindow("Test")
	c := w.Canvas()
	leftObj1 := canvas.NewRectangle(color.Black)
	leftObj1.SetMinSize(geo.NewSize(50, 50))
	leftObj2 := canvas.NewRectangle(color.Black)
	leftObj2.SetMinSize(geo.NewSize(50, 50))
	leftCol := container.NewVBox(leftObj1, leftObj2)
	leftColScroll := container.NewScroll(leftCol)
	rightObj1 := canvas.NewRectangle(color.Black)
	rightObj1.SetMinSize(geo.NewSize(50, 50))
	rightObj2 := canvas.NewRectangle(color.Black)
	rightObj2.SetMinSize(geo.NewSize(50, 50))
	rightCol := container.NewVBox(rightObj1, rightObj2)
	rightColScroll := container.NewScroll(rightCol)
	content := container.NewHBox(leftColScroll, rightColScroll)
	w.SetContent(content)

	oldCanvasSize := geo.NewSize(
		2*leftColScroll.MinSize().Width+3*theme.Padding(),
		leftColScroll.MinSize().Height+2*theme.Padding(),
	)
	w.Resize(oldCanvasSize)
	repaintWindow(w)

	var oldLeftColSize, oldLeftScrollSize, oldRightColSize, oldRightScrollSize geo.Size
	inLoop(func() {
		oldLeftColSize = leftCol.Size()
		oldLeftScrollSize = leftColScroll.Size()
		oldRightColSize = rightCol.Size()
		oldRightScrollSize = rightColScroll.Size()
		leftObj2.SetMinSize(geo.NewSize(50, 100))
		rightObj2.SetMinSize(geo.NewSize(50, 200))
	})
	c.Refresh(leftObj2)
	c.Refresh(rightObj2)
	repaintWindow(w)

	inLoop(func() {
		assert.Equal(t, oldCanvasSize, c.Size())
		assert.Equal(t, oldLeftScrollSize, leftColScroll.Size())
		assert.Equal(t, oldRightScrollSize, rightColScroll.Size())
		expectedLeftColSize := oldLeftColSize.Add(geo.NewSize(0, 50))
		assert.Equal(t, expectedLeftColSize, leftCol.Size())
		expectedRightColSize := oldRightColSize.Add(geo.NewSize(0, 150))
		assert.Equal(t, expectedRightColSize, rightCol.Size())
	})
}

func TestGlCanvas_Content(t *testing.T) {
	if onLoop(t, TestGlCanvas_Content) {
		return
	}
	content := &canvas.Circle{}
	w := createWindow("Test")
	w.SetContent(content)

	assert.Equal(t, content, w.Content())
}

func TestGlCanvas_ContentChangeWithoutMinSizeChangeDoesNotLayout(t *testing.T) {
	if onLoop(t, TestGlCanvas_ContentChangeWithoutMinSizeChangeDoesNotLayout) {
		return
	}
	w := createWindow("Test")
	c := w.Canvas()
	leftObj1 := canvas.NewRectangle(color.Black)
	leftObj1.SetMinSize(geo.NewSize(50, 50))
	leftObj2 := canvas.NewRectangle(color.Black)
	leftObj2.SetMinSize(geo.NewSize(50, 50))
	leftCol := container.NewVBox(leftObj1, leftObj2)
	rightObj1 := canvas.NewRectangle(color.Black)
	rightObj1.SetMinSize(geo.NewSize(50, 50))
	rightObj2 := canvas.NewRectangle(color.Black)
	rightObj2.SetMinSize(geo.NewSize(50, 50))
	rightCol := container.NewVBox(rightObj1, rightObj2)
	content := container.NewWithoutLayout(leftCol, rightCol)
	layout := &recordingLayout{}
	content.SetLayout(layout)
	w.SetContent(content)

	repaintWindow(w)
	inLoop(func() {
		// clear the recorded layouts
		for layout.popLayoutEvent() != nil {
		}
		assert.Nil(t, layout.popLayoutEvent())
	})

	leftObj1.SetFillColor(color.White)
	rightObj1.SetFillColor(color.White)
	rightObj2.SetFillColor(color.White)
	c.Refresh(leftObj1)
	c.Refresh(rightObj1)
	c.Refresh(rightObj2)

	assert.Nil(t, layout.popLayoutEvent())
}

func TestGlCanvas_Focus(t *testing.T) {
	if onLoop(t, TestGlCanvas_Focus) {
		return
	}
	// Discarding log output for tests
	// The following method logs an error:
	// foreign := &focusable{id: "o2e1"}
	// c.Focus(foreign)
	log.SetOutput(io.Discard)
	afterTest(t, func() { log.SetOutput(os.Stderr) })
	w := createWindow("Test")
	w.SetPadded(false)
	c := w.Canvas()
	ce := &focusable{id: "ce1"}
	content := container.NewVBox(ce)
	me := &focusable{id: "o2e1"}
	menuOverlay := container.NewVBox(me)
	o1e := &focusable{id: "o1e1"}
	overlay1 := container.NewVBox(o1e)
	o2e := &focusable{id: "o2e1"}
	overlay2 := container.NewVBox(o2e)
	w.SetContent(content)
	c.setMenuOverlay(menuOverlay)
	inLoop(func() {
		overs := c.Overlays()
		overs.Add(overlay1)
		overs.Add(overlay2)
	})

	c.Focus(ce)
	assert.True(t, ce.focused, "focuses content object even if content is not in focus")

	c.Focus(me)
	assert.True(t, me.focused, "focuses menu object even if menu is not in focus")
	assert.True(t, ce.focused, "does not affect focus on other layer")

	c.Focus(o1e)
	assert.True(t, o1e.focused, "focuses overlay object even if menu is not in focus")
	assert.True(t, me.focused, "does not affect focus on other layer")

	c.Focus(o2e)
	assert.True(t, o2e.focused)
	assert.True(t, o1e.focused, "does not affect focus on other layer")

	foreign := &focusable{id: "o2e1"}
	c.Focus(foreign)
	assert.False(t, foreign.focused, "does not focus foreign object")
	assert.True(t, o2e.focused)
}

func TestGlCanvas_Focus_BeforeVisible(t *testing.T) {
	if onLoop(t, TestGlCanvas_Focus_BeforeVisible) {
		return
	}
	// Discarding log output for tests
	// The following method logs an error:
	// c.Focus(e)
	log.SetOutput(io.Discard)
	afterTest(t, func() { log.SetOutput(os.Stderr) })
	w := createWindow("Test")
	w.SetPadded(false)
	e := widget.NewEntry()
	c := w.Canvas()
	c.Focus(e) // this crashed in the past
}

func TestGlCanvas_Focus_SetContent(t *testing.T) {
	if onLoop(t, TestGlCanvas_Focus_SetContent) {
		return
	}
	w := createWindow("Test")
	w.SetPadded(false)
	e := widget.NewEntry()
	w.SetContent(container.NewHBox(e))
	c := w.Canvas()
	c.Focus(e)
	assert.Equal(t, e, c.Focused())

	w.SetContent(container.NewVBox(e))
	assert.Equal(t, e, c.Focused())
}

func TestGlCanvas_FocusHandlingWhenAddingAndRemovingOverlays(t *testing.T) {
	if onLoop(t, TestGlCanvas_FocusHandlingWhenAddingAndRemovingOverlays) {
		return
	}
	w := createWindow("Test")
	w.SetPadded(false)
	c := w.Canvas()

	ce1 := &focusable{id: "ce1"}
	ce2 := &focusable{id: "ce2"}
	content := container.NewVBox(ce1, ce2)
	o1e1 := &focusable{id: "o1e1"}
	o1e2 := &focusable{id: "o1e2"}
	overlay1 := container.NewVBox(o1e1, o1e2)
	o2e1 := &focusable{id: "o2e1"}
	o2e2 := &focusable{id: "o2e2"}
	overlay2 := container.NewVBox(o2e1, o2e2)
	w.SetContent(content)

	assert.Nil(t, c.Focused())

	c.FocusPrevious()
	assert.Equal(t, ce2, c.Focused())
	assert.True(t, ce2.focused)

	var overs core.OverlayStack
	inLoop(func() {
		overs = c.Overlays()
	})
	overs.Add(overlay1)
	ctxt := "adding overlay changes focus handler but does not remove focus from content"
	assert.Nil(t, c.Focused(), ctxt)
	assert.True(t, ce2.focused, ctxt)

	c.FocusNext()
	ctxt = "changing focus affects overlay instead of content"
	assert.Equal(t, o1e1, c.Focused(), ctxt)
	assert.False(t, ce1.focused, ctxt)
	assert.True(t, ce2.focused, ctxt)
	assert.True(t, o1e1.focused, ctxt)

	overs.Add(overlay2)
	ctxt = "adding overlay changes focus handler but does not remove focus from previous overlay"
	assert.Nil(t, c.Focused(), ctxt)
	assert.True(t, o1e1.focused, ctxt)

	c.FocusPrevious()
	ctxt = "changing focus affects top overlay only"
	assert.Equal(t, o2e2, c.Focused(), ctxt)
	assert.True(t, o1e1.focused, ctxt)
	assert.False(t, o1e2.focused, ctxt)
	assert.True(t, o2e2.focused, ctxt)

	c.FocusNext()
	assert.Equal(t, o2e1, c.Focused())
	assert.False(t, o2e2.focused)
	assert.True(t, o2e1.focused)

	overs.Remove(overlay2)
	ctxt = "removing overlay restores focus handler from previous overlay but does not remove focus from removed overlay"
	assert.Equal(t, o1e1, c.Focused(), ctxt)
	assert.True(t, o2e1.focused, ctxt)
	assert.False(t, o2e2.focused, ctxt)
	assert.True(t, o1e1.focused, ctxt)

	c.FocusPrevious()
	assert.Equal(t, o1e2, c.Focused())
	assert.False(t, o1e1.focused)
	assert.True(t, o1e2.focused)

	overs.Remove(overlay1)
	ctxt = "removing last overlay restores focus handler from content but does not remove focus from removed overlay"
	assert.Equal(t, ce2, c.Focused(), ctxt)
	assert.False(t, o1e1.focused, ctxt)
	assert.True(t, o1e2.focused, ctxt)
	assert.True(t, ce2.focused, ctxt)
}

func TestGlCanvas_InsufficientSizeDoesntTriggerResizeIfSizeIsAlreadyMaxedOut(t *testing.T) {
	if onLoop(t, TestGlCanvas_InsufficientSizeDoesntTriggerResizeIfSizeIsAlreadyMaxedOut) {
		return
	}
	w := createWindow("Test")
	c := w.Canvas()
	canvasSize := geo.NewSize(200, 100)
	w.Resize(canvasSize)
	ensureCanvasSize(t, w, canvasSize)
	popUpContent := canvas.NewRectangle(color.Black)
	popUpContent.SetMinSize(geo.NewSize(1000, 10))
	popUp := widget.NewPopUp(popUpContent, c)

	// This is because of a bug in PopUp size handling that will be fixed later.
	// This line will vanish then.
	popUp.Resize(popUpContent.MinSize().Add(geo.NewSize(theme.Padding()*2, theme.Padding()*2)))

	// The popup clamps itself to the canvas bounds, so the content gets the
	// canvas width minus the popup padding rather than its full min width.
	clampedContentSize := geo.NewSize(canvasSize.Width-theme.Padding()*2, 10)
	assert.Equal(t, clampedContentSize, popUpContent.Size())
	assert.Equal(t, geo.NewSize(1000, 10).Add(geo.NewSize(theme.Padding()*2, theme.Padding()*2)), popUp.MinSize())
	assert.Equal(t, canvasSize, popUp.Size())

	repaintWindow(w)

	assert.Equal(t, clampedContentSize, popUpContent.Size())
	assert.Equal(t, canvasSize, popUp.Size())
}

func TestGlCanvas_MinSizeShrinkTriggersLayout(t *testing.T) {
	if onLoop(t, TestGlCanvas_MinSizeShrinkTriggersLayout) {
		return
	}
	w := createWindow("Test")
	c := w.Canvas()
	leftObj1 := canvas.NewRectangle(color.Black)
	leftObj1.SetMinSize(geo.NewSize(100, 50))
	leftObj2 := canvas.NewRectangle(color.Black)
	leftObj2.SetMinSize(geo.NewSize(100, 50))
	leftCol := container.NewVBox(leftObj1, leftObj2)
	rightObj1 := canvas.NewRectangle(color.Black)
	rightObj1.SetMinSize(geo.NewSize(100, 50))
	rightObj2 := canvas.NewRectangle(color.Black)
	rightObj2.SetMinSize(geo.NewSize(100, 50))
	rightCol := container.NewVBox(rightObj1, rightObj2)
	content := container.NewHBox(leftCol, rightCol)
	w.SetContent(content)

	oldCanvasSize := geo.NewSize(200+3*theme.Padding(), 100+3*theme.Padding())
	inLoop(func() {
		assert.Equal(t, oldCanvasSize, c.Size())
	})
	repaintWindow(w)

	var oldRightColSize geo.Size
	inLoop(func() {
		oldRightColSize = rightCol.Size()
		leftObj1.SetMinSize(geo.NewSize(90, 40))
		rightObj1.SetMinSize(geo.NewSize(80, 30))
		rightObj2.SetMinSize(geo.NewSize(80, 20))
		c.Refresh(leftObj1)
		c.Refresh(rightObj1)
		c.Refresh(rightObj2)
	})
	repaintWindow(w)

	assert.Equal(t, oldCanvasSize, c.Size())
	expectedRightColSize := oldRightColSize.Subtract(geo.NewSize(20, 0))

	inLoop(func() {
		assert.Equal(t, expectedRightColSize, rightCol.Size())
		assert.Equal(t, geo.NewSize(100, 40), leftObj1.Size())
		assert.Equal(t, geo.NewSize(80, 30), rightObj1.Size())
		assert.Equal(t, geo.NewSize(80, 20), rightObj2.Size())
	})
}

func TestGlCanvas_NilContent(t *testing.T) {
	if onLoop(t, TestGlCanvas_NilContent) {
		return
	}
	w := createWindow("Test")

	assert.NotNil(t, w.Content()) // never a nil canvas so we have a sensible fallback
}

func TestGlCanvas_PixelCoordinateAtPosition(t *testing.T) {
	if onLoop(t, TestGlCanvas_PixelCoordinateAtPosition) {
		return
	}
	w := createWindow("Test")
	c := w.Canvas()

	pos := geo.NewPos(4, 4)
	c.SetScale(2.5)
	x, y := c.PixelCoordinateForPosition(pos)
	assert.Equal(t, int(10*c.TexScale()), x)
	assert.Equal(t, int(10*c.TexScale()), y)

	c.SetTexScale(2.0)
	x, y = c.PixelCoordinateForPosition(pos)
	assert.Equal(t, 20, x)
	assert.Equal(t, 20, y)
}

// TODO: this can be removed when pre-rebrand tracker #707 is addressed
func TestGlCanvas_ResizeWithOtherOverlay(t *testing.T) {
	if onLoop(t, TestGlCanvas_ResizeWithOtherOverlay) {
		return
	}
	w := createWindow("Test")
	w.SetPadded(false)

	content := widget.NewLabel("Content")
	over := widget.NewLabel("Over")
	w.SetContent(content)
	c := w.Canvas()
	inLoop(func() {
		c.Overlays().Add(over)
	})
	ensureCanvasSize(t, w, geo.NewSize(69, 36))
	// TODO: address pre-rebrand tracker #707; overlays should always be canvas size
	size := w.Canvas().Size()
	inLoop(func() {
		over.Resize(size)
	})

	size = geo.NewSize(200, 100)
	inLoop(func() {
		assert.NotEqual(t, size, content.Size())
	})

	w.Resize(size)
	ensureCanvasSize(t, w, size)
	inLoop(func() {
		assert.Equal(t, size, content.Size(), "canvas content is resized")
		assert.Equal(t, size, over.Size(), "canvas overlay is resized")
	})
}

func TestGlCanvas_ResizeWithOverlays(t *testing.T) {
	if onLoop(t, TestGlCanvas_ResizeWithOverlays) {
		return
	}
	w := createWindow("Test")
	w.SetPadded(false)

	content := widget.NewLabel("Content")
	o1 := widget.NewLabel("o1")
	o2 := widget.NewLabel("o2")
	o3 := widget.NewLabel("o3")
	w.SetContent(content)
	c := w.Canvas()
	inLoop(func() {
		overs := c.Overlays()
		overs.Add(o1)
		overs.Add(o2)
		overs.Add(o3)
	})
	ensureCanvasSize(t, w, geo.NewSize(69, 36))

	size := geo.NewSize(200, 100)
	assert.NotEqual(t, size, content.Size())
	assert.NotEqual(t, size, o1.Size())
	assert.NotEqual(t, size, o2.Size())
	assert.NotEqual(t, size, o3.Size())

	w.Resize(size)
	ensureCanvasSize(t, w, size)
	assert.Equal(t, size, content.Size(), "canvas content is resized")
	assert.Equal(t, size, o1.Size(), "canvas overlay 1 is resized")
	assert.Equal(t, size, o2.Size(), "canvas overlay 2 is resized")
	assert.Equal(t, size, o3.Size(), "canvas overlay 3 is resized")
}

// TODO: this can be removed when pre-rebrand tracker #707 is addressed
func TestGlCanvas_ResizeWithPopUpOverlay(t *testing.T) {
	if onLoop(t, TestGlCanvas_ResizeWithPopUpOverlay) {
		return
	}
	w := createWindow("Test")
	w.SetPadded(false)

	content := widget.NewLabel("Content")
	over := widget.NewPopUp(widget.NewLabel("Over"), w.Canvas())
	w.SetContent(content)
	inLoop(func() {
		over.Show()
	})
	ensureCanvasSize(t, w, geo.NewSize(69, 36))

	size := geo.NewSize(200, 100)
	overContentSize := over.Content().Size()
	assert.NotZero(t, overContentSize)
	assert.NotEqual(t, size, content.Size())
	assert.NotEqual(t, size, over.Size())
	assert.NotEqual(t, size, overContentSize)

	w.Resize(size)
	ensureCanvasSize(t, w, size)
	assert.Equal(t, size, content.Size(), "canvas content is resized")
	assert.Equal(t, size, over.Size(), "canvas overlay is resized")
	// The popup content was height-clamped by the original tiny canvas; once
	// the canvas offers room it returns to its natural min size — it must not
	// follow the canvas dimensions themselves.
	assert.Equal(t, over.Content().MinSize(), over.Content().Size(), "canvas overlay content is _not_ resized to the canvas")
}

func TestGlCanvas_ResizeWithModalPopUpOverlay(t *testing.T) {
	if onLoop(t, TestGlCanvas_ResizeWithModalPopUpOverlay) {
		return
	}
	w := createWindow("Test")
	w.SetPadded(false)

	content := widget.NewLabel("Content")
	w.SetContent(content)

	popup := widget.NewModalPopUp(widget.NewLabel("PopUp"), w.Canvas())
	popupBgSize := geo.NewSize(975, 575)
	inLoop(func() {
		popup.Show()
		popup.Resize(popupBgSize)
	})
	ensureCanvasSize(t, w, geo.NewSize(69, 36))

	winSize := geo.NewSize(1000, 600)
	w.Resize(winSize)
	ensureCanvasSize(t, w, winSize)

	// get popup content padding dynamically
	popupContentPadding := popup.MinSize().Subtract(popup.Content().MinSize())

	assert.Equal(t, popupBgSize.Subtract(popupContentPadding), popup.Content().Size())
	assert.Equal(t, winSize, popup.Size())
}

func TestGlCanvas_Scale(t *testing.T) {
	if onLoop(t, TestGlCanvas_Scale) {
		return
	}
	w := createWindow("Test")
	c := w.Canvas()

	c.SetScale(2.5)
	assert.Equal(t, 5, int(2*c.Scale()))
}

func TestGlCanvas_SetContent(t *testing.T) {
	if onLoop(t, TestGlCanvas_SetContent) {
		return
	}
	useTheme(t, internalTest.DarkTheme(theme.DefaultTheme()))
	var menuHeight float32
	if build.HasNativeMenu {
		menuHeight = 0
	} else {
		menuHeight = NewMenuBar(bellui.NewMainMenu(bellui.NewMenu("Test", bellui.NewMenuItem("Empty", func() {}))), nil).MinSize().Height
	}
	tests := []struct {
		name               string
		padding            bool
		menu               bool
		expectedPad        float32
		expectedMenuHeight float32
	}{
		{"window without padding", false, false, 0, 0},
		{"window with padding", true, false, theme.Padding(), 0},
		{"window with menu without padding", false, true, 0, menuHeight},
		{"window with menu and padding", true, true, theme.Padding(), menuHeight},
	}
	for _, tt := range tests {
		runOnLoop(t, tt.name, func(t *testing.T) {
			w := createWindow("Test")
			w.SetPadded(tt.padding)
			if tt.menu {
				inLoop(func() {
					w.SetMainMenu(bellui.NewMainMenu(bellui.NewMenu("Test", bellui.NewMenuItem("Test", func() {}))))
				})
			}
			// The empty window settles higher when a canvas menu is present
			// (platforms without a native menu bar).
			initSize := geo.NewSize(69, 37)
			if tt.menu && !build.HasNativeMenu {
				initSize = geo.NewSize(69, 40)
			}
			ensureCanvasSize(t, w, initSize)
			content := canvas.NewCircle(color.Black)
			canvasSize := float32(200)
			w.SetContent(content)
			w.Resize(geo.NewSize(canvasSize, canvasSize))
			ensureCanvasSize(t, w, geo.NewSize(canvasSize, canvasSize))

			newContent := canvas.NewCircle(color.White)
			assert.Equal(t, geo.NewPos(0, 0), newContent.Position())
			assert.Equal(t, geo.NewSize(0, 0), newContent.Size())
			w.SetContent(newContent)

			var newSize geo.Size
			var newPos geo.Position
			inLoop(func() {
				newSize = newContent.Size()
				newPos = newContent.Position()
			})
			assert.Equal(t, geo.NewPos(tt.expectedPad, tt.expectedPad+tt.expectedMenuHeight), newPos)
			assert.Equal(t, geo.NewSize(canvasSize-2*tt.expectedPad, canvasSize-2*tt.expectedPad-tt.expectedMenuHeight), newSize)
		})
	}
}

var _ core.Layout = (*recordingLayout)(nil)

type recordingLayout struct {
	layoutEvents []any
}

func (l *recordingLayout) Layout(objects []core.CanvasObject, size geo.Size) {
	l.layoutEvents = append(l.layoutEvents, size)
}

func (l *recordingLayout) MinSize([]core.CanvasObject) geo.Size {
	return geo.NewSize(6, 9)
}

func (l *recordingLayout) HeightForWidth(objs []core.CanvasObject, _ float32) float32 {
	return l.MinSize(objs).Height
}

func (l *recordingLayout) popLayoutEvent() (e any) {
	e, l.layoutEvents = pop(l.layoutEvents)
	return e
}

type safeCanvas struct {
	*glCanvas
}

func (s *safeCanvas) Capture() (ret image.Image) {
	inLoop(func() {
		ret = s.glCanvas.Capture()
	})

	return ret
}

func (s *safeCanvas) DismissMenu() (ret bool) {
	inLoop(func() {
		ret = s.glCanvas.DismissMenu()
	})

	return ret
}

func (s *safeCanvas) Focus(o event.Focusable) {
	inLoop(func() {
		s.glCanvas.Focus(o)
	})
}

func (s *safeCanvas) FocusNext() {
	inLoop(s.glCanvas.FocusNext)
}

func (s *safeCanvas) FocusPrevious() {
	inLoop(s.glCanvas.FocusPrevious)
}

func (s *safeCanvas) Focussed() (ret event.Focusable) {
	inLoop(func() {
		ret = s.glCanvas.Focused()
	})

	return ret
}

func (s *safeCanvas) setMenuOverlay(o core.CanvasObject) {
	inLoop(func() {
		s.glCanvas.setMenuOverlay(o)
	})
}

func (s *safeCanvas) Padded() (ret bool) {
	inLoop(func() {
		ret = s.glCanvas.Padded()
	})

	return ret
}

func (s *safeCanvas) Resize(size geo.Size) {
	inLoop(func() {
		s.glCanvas.Resize(size)
	})
}

func (s *safeCanvas) SetPadded(pad bool) {
	inLoop(func() {
		s.glCanvas.SetPadded(pad)
	})
}

func (s *safeCanvas) SetScale(scale float32) {
	inLoop(func() {
		s.glCanvas.scale = scale
	})
}

func (s *safeCanvas) SetTexScale(scale float32) {
	inLoop(func() {
		s.glCanvas.texScale = scale
	})
}

func (s *safeCanvas) Size() (ret geo.Size) {
	if async.IsMainGoroutine() {
		ret = s.glCanvas.Size()
	} else {
		inLoop(func() {
			ret = s.glCanvas.Size()
		})
	}

	return ret
}

func (s *safeCanvas) TexScale() (ret float32) {
	inLoop(func() {
		ret = s.glCanvas.texScale
	})

	return ret
}

func (s *safeCanvas) ToggleMenu() {
	inLoop(s.glCanvas.ToggleMenu)
}

// New content is laid out at the canvas's width, not at its own min width:
// rows that wrap are at their tallest at their narrowest, and the window
// grew to that height and kept it (#1349).
func TestGlCanvas_SetContentWrapsAtCanvasWidth(t *testing.T) {
	if onLoop(t, TestGlCanvas_SetContentWrapsAtCanvasWidth) {
		return
	}
	w := createWindow("Test")
	c := w.Canvas()
	w.Resize(geo.NewSize(600, 200))
	inLoop(func() {
		assert.Equal(t, geo.NewSize(600, 200), c.Size())
	})

	var items []core.CanvasObject
	for range 10 {
		r := canvas.NewRectangle(color.Black)
		r.SetMinSize(geo.NewSize(50, 20))
		items = append(items, r)
	}
	wrap := container.New(layout.NewRowWrapLayout(), items...)
	w.SetContent(container.NewVBox(wrap))

	inLoop(func() {
		// One-a-row at 50 wide is 10*20 plus padding, taller than 200;
		// at the canvas's width the ten fit in two rows or fewer.
		assert.Equal(t, geo.NewSize(600, 200), c.Size())
		assert.Less(t, wrap.MinSize().Height, float32(50))
	})
}
