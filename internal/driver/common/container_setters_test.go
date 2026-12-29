package common

import (
	"image/color"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/build"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// containerSetter is a container and one of its setters. set sets the same value
// each time.
type containerSetter struct {
	obj       core.CanvasObject
	set       func()
	got, want func() any
	looksSame bool // the change can't be seen in a picture
}

func setterCase[W core.CanvasObject, V any](w W, set func(W, V), get func(W) V, v V) containerSetter {
	return containerSetter{
		obj: w, set: func() { set(w, v) },
		got: func() any { return get(w) }, want: func() any { return v },
	}
}

func unseen(c containerSetter) containerSetter {
	c.looksSame = true
	return c
}

func colourBlock(c color.Color, w, h float32) *canvas.Rectangle {
	r := canvas.NewRectangle(c)
	r.SetMinSize(geo.NewSize(w, h))
	return r
}

var (
	red, green = color.NRGBA{R: 0xff, A: 0xff}, color.NRGBA{G: 0xff, A: 0xff}

	containerSetters = map[string]func() containerSetter{
		"AppTabs.SetItems": func() containerSetter {
			return setterCase(someAppTabs(), (*container.AppTabs).SetItems, (*container.AppTabs).Items,
				[]*container.TabItem{container.NewTabItem("Three", colourBlock(green, 20, 20))})
		},
		"AppTabs.SetHideTabBar": func() containerSetter {
			return setterCase(someAppTabs(), (*container.AppTabs).SetHideTabBar, (*container.AppTabs).HideTabBar, true)
		},
		"AppTabs.SetDragToSelect": func() containerSetter {
			return unseen(setterCase(someAppTabs(), (*container.AppTabs).SetDragToSelect, (*container.AppTabs).DragToSelect, true))
		},
		"DocTabs.SetItems": func() containerSetter {
			return setterCase(someDocTabs(), (*container.DocTabs).SetItems, (*container.DocTabs).Items,
				[]*container.TabItem{container.NewTabItem("Three", colourBlock(green, 20, 20))})
		},
		"DocTabs.SetCreateTab": func() containerSetter {
			d := someDocTabs()
			return containerSetter{
				obj: d, set: func() { d.SetCreateTab(func() *container.TabItem { return nil }) },
				got: func() any { return d.CreateTab() != nil }, want: func() any { return true },
			}
		},
		"Split.SetOffset": func() containerSetter {
			return setterCase(someSplit(), (*container.Split).SetOffset, (*container.Split).Offset, 0.7)
		},
		"Split.SetHorizontal": func() containerSetter {
			return setterCase(someSplit(), (*container.Split).SetHorizontal, (*container.Split).Horizontal, false)
		},
		"Split.SetLeading": func() containerSetter {
			return setterCase[*container.Split, core.CanvasObject](someSplit(), (*container.Split).SetLeading, (*container.Split).Leading, widget.NewLabel("new"))
		},
		"Split.SetTrailing": func() containerSetter {
			return setterCase[*container.Split, core.CanvasObject](someSplit(), (*container.Split).SetTrailing, (*container.Split).Trailing, widget.NewLabel("new"))
		},
		"Paned.SetHorizontal": func() containerSetter {
			return setterCase(somePaned(), (*container.Paned).SetHorizontal, (*container.Paned).Horizontal, false)
		},
		"Paned.SetPanels": func() containerSetter {
			return setterCase(somePaned(), func(p *container.Paned, v []core.CanvasObject) { p.SetPanels(v...) }, (*container.Paned).Panels,
				[]core.CanvasObject{colourBlock(green, 5, 5), colourBlock(red, 5, 5)})
		},
		"Paned.SetWeights": func() containerSetter {
			return setterCase(somePaned(), func(p *container.Paned, v []float64) { p.SetWeights(v...) }, (*container.Paned).Weights,
				[]float64{0.7, 1.1, 2.3})
		},
		"InnerWindow.SetIcon": func() containerSetter {
			w := container.NewInnerWindow("A title that takes all the room of the bar and more", colourBlock(red, 90, 20))
			return setterCase(w, (*container.InnerWindow).SetIcon, (*container.InnerWindow).Icon, theme.HomeIcon())
		},
		"InnerWindow.SetAlignment leading": func() containerSetter {
			// The platform decides which side they start on.
			w := someInnerWindow()
			w.SetAlignment(widget.ButtonAlignTrailing)
			return setterCase(w, (*container.InnerWindow).SetAlignment, (*container.InnerWindow).Alignment, widget.ButtonAlignLeading)
		},
		"InnerWindow.SetTitle": func() containerSetter {
			w := someInnerWindow()
			return containerSetter{obj: w, set: func() { w.SetTitle("Other") }}
		},
		"InnerWindow.SetMaximized": func() containerSetter {
			w := someInnerWindow()
			w.SetOnMaximized(func() {}) // a phone hides the button without
			return containerSetter{obj: w, set: func() { w.SetMaximized(true) }}
		},
		"InnerWindow.SetOnMinimized": func() containerSetter {
			w := someInnerWindow()
			return containerSetter{
				obj: w, set: func() { w.SetOnMinimized(func() {}) },
				got: func() any { return w.OnMinimized() != nil }, want: func() any { return true },
			}
		},
		"InnerWindow.SetOnMaximized": func() containerSetter {
			w := someInnerWindow()
			return containerSetter{
				obj: w, set: func() { w.SetOnMaximized(func() {}) },
				got: func() any { return w.OnMaximized() != nil }, want: func() any { return true },
			}
		},
		"InnerWindow.SetOnTappedIcon": func() containerSetter {
			w := someInnerWindow()
			w.SetIcon(theme.HomeIcon())
			return containerSetter{
				obj: w, set: func() { w.SetOnTappedIcon(func() {}) },
				got: func() any { return w.OnTappedIcon() != nil }, want: func() any { return true },
			}
		},
		"MultipleWindows.SetWindows": func() containerSetter {
			return setterCase(container.NewMultipleWindows(someInnerWindow()),
				func(m *container.MultipleWindows, v []*container.InnerWindow) { m.SetWindows(v...) }, (*container.MultipleWindows).Windows,
				[]*container.InnerWindow{container.NewInnerWindow("Other", colourBlock(green, 80, 40))})
		},
		"Navigation.SetRoot": func() containerSetter {
			return setterCase[*container.Navigation, core.CanvasObject](container.NewNavigationWithTitle(colourBlock(red, 20, 20), "Root"),
				(*container.Navigation).SetRoot, (*container.Navigation).Root, colourBlock(green, 30, 30))
		},
		"Navigation.SetTitle": func() containerSetter {
			return setterCase(container.NewNavigationWithTitle(colourBlock(red, 20, 20), "Root"),
				(*container.Navigation).SetTitle, (*container.Navigation).Title, "Other")
		},
		"Clip.SetContent": func() containerSetter {
			return setterCase[*container.Clip, core.CanvasObject](container.NewClip(colourBlock(red, 20, 20)),
				(*container.Clip).SetContent, (*container.Clip).Content, colourBlock(green, 30, 30))
		},
		"PathClip.SetContent": func() containerSetter {
			return setterCase[*container.PathClip, core.CanvasObject](container.NewPathClip(square(20), colourBlock(red, 40, 40)),
				(*container.PathClip).SetContent, (*container.PathClip).Content, colourBlock(green, 40, 40))
		},
		"PathClip.SetClipPath": func() containerSetter {
			// The software painter, which makes the pictures, clips to no path.
			return unseen(setterCase(container.NewPathClip(square(20), colourBlock(red, 40, 40)),
				(*container.PathClip).SetClipPath, (*container.PathClip).ClipPath, square(30)))
		},
		"DirectionScope.SetContent": func() containerSetter {
			return setterCase[*container.DirectionScope, core.CanvasObject](container.NewDirectionScope(widget.NewLabel("old"), bellui.DirectionRTL),
				(*container.DirectionScope).SetContent, (*container.DirectionScope).Content, widget.NewLabel("new"))
		},
		"DirectionScope.SetDirection": func() containerSetter {
			return setterCase(container.NewDirectionScope(container.NewHBox(widget.NewLabel("a"), widget.NewLabel("b")), bellui.DirectionLTR),
				(*container.DirectionScope).SetDirection, (*container.DirectionScope).Direction, bellui.DirectionRTL)
		},
		"Opacity.SetContent": func() containerSetter {
			return setterCase[*container.Opacity, core.CanvasObject](container.NewOpacity(colourBlock(red, 20, 20), 0.5),
				(*container.Opacity).SetContent, (*container.Opacity).Content, colourBlock(green, 30, 30))
		},
		"Opacity.SetOpacity": func() containerSetter {
			return setterCase(container.NewOpacity(colourBlock(red, 20, 20), 1),
				(*container.Opacity).SetOpacity, (*container.Opacity).Opacity, 0.3)
		},
		"RepaintBoundary.SetContent": func() containerSetter {
			return setterCase[*container.RepaintBoundary, core.CanvasObject](container.NewRepaintBoundary(colourBlock(red, 20, 20)),
				(*container.RepaintBoundary).SetContent, (*container.RepaintBoundary).Content, colourBlock(green, 30, 30))
		},
		"ThemeOverride.SetContent": func() containerSetter {
			return setterCase[*container.ThemeOverride, core.CanvasObject](container.NewThemeOverride(widget.NewLabel("old"), test.NewTheme()),
				(*container.ThemeOverride).SetContent, (*container.ThemeOverride).Content, widget.NewLabel("new"))
		},
		"ThemeOverride.SetContentTheme": func() containerSetter {
			return setterCase(container.NewThemeOverride(widget.NewLabel("Go"), test.Theme()),
				(*container.ThemeOverride).SetContentTheme, (*container.ThemeOverride).ContentTheme, test.NewTheme())
		},
	}
)

func square(size float32) *canvas.Path {
	return canvas.NewPath(func(p *canvas.Path) {
		p.MoveTo(0, 0)
		p.LineTo(size, 0)
		p.LineTo(size, size)
		p.LineTo(0, size)
		p.Close()
	})
}

func someItems() []*container.TabItem {
	return []*container.TabItem{
		container.NewTabItem("One", colourBlock(red, 20, 20)),
		container.NewTabItem("Two", colourBlock(color.Black, 20, 20)),
	}
}

func someAppTabs() *container.AppTabs { return container.NewAppTabs(someItems()...) }
func someDocTabs() *container.DocTabs { return container.NewDocTabs(someItems()...) }

func someSplit() *container.Split {
	return container.NewHSplit(colourBlock(red, 5, 5), colourBlock(color.Black, 5, 5))
}

func somePaned() *container.Paned {
	return container.NewHPaned(colourBlock(red, 5, 5), colourBlock(color.Black, 5, 5), colourBlock(green, 5, 5))
}

func someInnerWindow() *container.InnerWindow {
	return container.NewInnerWindow("Title", colourBlock(red, 90, 20))
}

// Each setter, called on a container that is drawn already, has to look like one
// that had the value from the start, with no Refresh call.
func TestContainerSetters_ShowTheChange(t *testing.T) {
	for name, make := range containerSetters {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			show := func(o core.CanvasObject) core.Canvas {
				w := test.NewTempWindow(t, container.NewStack(o))
				w.Resize(geo.NewSize(260, 180))
				test.Frame(w.Canvas())
				return w.Canvas()
			}
			fresh := make()
			fresh.set()
			want := show(fresh.obj).Capture()

			drawn := make()
			c := show(drawn.obj)
			before := c.Capture()
			drawn.set()
			if drawn.got != nil {
				assert.Equal(t, drawn.want(), drawn.got())
			}
			test.Frame(c)
			after := c.Capture()
			assert.True(t, reflect.DeepEqual(want, after), "the change is not shown")
			if !drawn.looksSame {
				assert.False(t, reflect.DeepEqual(before, after), "the case proves nothing: nothing changed")
			}
		})
	}
}

// drawingCanvas tells its Canvas all a driver's canvas does.
type drawingCanvas struct{ markingCanvas }

func (d *drawingCanvas) SetDirty()                              { d.c.SetDirty() }
func (d *drawingCanvas) Refresh(o core.CanvasObject)            { d.c.noteRefreshed(o); d.c.SetDirty() }
func (d *drawingCanvas) MarkPlacementDirty(o core.CanvasObject) { d.c.MarkPlacementDirty(o) }

func drawnCanvas(content core.CanvasObject) *Canvas {
	content.Resize(geo.NewSize(260, 180))
	c := &Canvas{}
	impl := &drawingCanvas{markingCanvas{sizedCanvas: sizedCanvas{Canvas: test.NewCanvas()}, c: c}}
	impl.SetContent(content)
	c.Initialize(impl, func() {})
	c.SetContentTreeAndFocusMgr(content)
	return c
}

// On a driver's canvas each setter asks for a frame that draws something, and the
// same value again asks for none.
func TestContainerSetters_DrawOnce(t *testing.T) {
	for name, make := range containerSetters {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			s := make()
			c := drawnCanvas(container.NewStack(s.obj))
			frame := func() (asked, draws bool) {
				asked = c.CheckDirtyAndClear()
				for range 4 { // a change of a size takes two (#2188)
					c.EnsureMinSize()
					_, _, set := c.PartialDirtyRegion()
					draws = draws || set
					c.CheckDirtyAndClear()
				}
				return asked, draws
			}
			frame()
			asked, draws := frame()
			require.False(t, asked || draws, "it does not come to rest")

			s.set()
			asked, draws = frame()
			assert.True(t, asked, "the change asks for no frame")
			if build.PartialRepaint { // others don't ask for a region
				assert.True(t, draws, "the change draws nothing")
			}

			s.set()
			asked, draws = frame()
			assert.False(t, asked, "the same value again asks for a frame")
			assert.False(t, draws, "the same value again draws")
		})
	}
}

// Setting up a container nobody has drawn makes no renderer.
func TestContainerSetters_BeforeItIsDrawn(t *testing.T) {
	test.NewTempApp(t)
	tabs := &undrawnTabs{}
	tabs.ExtendBaseWidget(tabs)
	tabs.SetHideTabBar(true)
	tabs.SetDragToSelect(true)
	tabs.SetOnSelected(func(*container.TabItem) {})
	assert.Zero(t, tabs.made)
	assert.NotPanics(t, func() {
		s := &container.Split{} // not extended either
		s.SetLeading(widget.NewLabel("a"))
		s.SetTrailing(widget.NewLabel("b"))
		s.SetHorizontal(true)
		s.SetOffset(0.3)
	})
}

type undrawnTabs struct {
	container.AppTabs
	made int
}

func (u *undrawnTabs) CreateRenderer() core.WidgetRenderer {
	u.made++
	return u.AppTabs.CreateRenderer()
}
