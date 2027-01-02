package container

import (
	"slices"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/internal/own"
	intWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/widget"
)

// MultipleWindows is a container that handles multiple `InnerWindow` containers.
// Each inner window can be dragged, resized and the stacking will change when the title bar is tapped.
//
// Since: 1.0
type MultipleWindows struct {
	widget.BaseWidget

	windows []*InnerWindow // the last one is on top

	content *bellui.Container
}

// NewMultipleWindows creates a new `MultipleWindows` container to manage many inner windows.
// The initial window list is passed optionally to this constructor function.
// You can add more windows to this container by calling `Add`, or replace them all with `SetWindows`.
//
// Since: 1.0
func NewMultipleWindows(wins ...*InnerWindow) *MultipleWindows {
	m := &MultipleWindows{windows: nonNil(wins)}
	m.ExtendBaseWidget(m)
	return m
}

// Windows returns the windows m holds, the topmost last. It is a copy: changing
// it does not change m.
//
// Since: 2.0
func (m *MultipleWindows) Windows() []*InnerWindow {
	own.Check()
	return slices.Clone(m.windows)
}

// SetWindows replaces the windows m holds, the topmost last. A window it held
// already stays where it is.
//
// Since: 2.0
func (m *MultipleWindows) SetWindows(wins ...*InnerWindow) {
	own.Check()
	wins = nonNil(wins)
	if slices.Equal(m.windows, wins) {
		return
	}
	for _, w := range m.windows {
		if w.manager == m {
			w.manager = nil
		}
	}
	m.windows = wins
	m.refreshChildren()
}

// Add puts a window on top of the others.
func (m *MultipleWindows) Add(w *InnerWindow) {
	own.Check()
	m.windows = append(m.windows, w)
	m.refreshChildren()
}

func (m *MultipleWindows) CreateRenderer() core.WidgetRenderer {
	m.content = New(&multiWinLayout{})
	m.refreshChildren()
	return widget.NewSimpleRenderer(intWidget.NewScroll(m.content))
}

func (m *MultipleWindows) Refresh() {
	m.refreshChildren()
	//	m.BaseWidget.Refresh()
}

func (m *MultipleWindows) raise(w *InnerWindow) {
	id := -1
	for i, ww := range m.windows {
		if ww == w {
			id = i
			break
		}
	}
	if id == -1 {
		return
	}

	windows := append(m.windows[:id], m.windows[id+1:]...)
	m.windows = append(windows, w)
	m.refreshChildren()
}

func (m *MultipleWindows) refreshChildren() {
	for _, w := range m.windows {
		w.manager = m
	}
	if m.content == nil {
		return
	}

	objs := make([]core.CanvasObject, len(m.windows))
	for i, w := range m.windows {
		objs[i] = w
	}
	kids.Set(m.content, objs)
	m.content.Refresh()
}

// dragged moves w with a drag of its title bar.
func (m *MultipleWindows) dragged(w *InnerWindow, ev *event.DragEvent) {
	w.Move(w.Position().Add(ev.Dragged))
}

// resized resizes w with a drag of its corner.
func (m *MultipleWindows) resized(w *InnerWindow, ev *event.DragEvent) {
	size := w.Size().Add(ev.Dragged)
	width := geo.Max(size.Width, w.MinSize().Width)
	w.Resize(geo.NewSize(width, geo.Max(size.Height, w.HeightForWidth(width))))
}

type multiWinLayout struct{}

func (m *multiWinLayout) Layout(objects []core.CanvasObject, _ geo.Size) {
	for _, w := range objects { // update the windows so they have real size
		w.Resize(w.MinSize().Max(w.Size()))
	}
}

func (m *multiWinLayout) MinSize(_ []core.CanvasObject) geo.Size {
	return geo.Size{}
}

func (m *multiWinLayout) HeightForWidth([]core.CanvasObject, float32) float32 { return 0 }
