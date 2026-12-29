package container

import (
	"testing"

	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/stretchr/testify/assert"
)

func TestNavigation_RootWithTitle(t *testing.T) {
	l := widget.NewLabel("something")
	nav := NewNavigationWithTitle(l, "Title")
	tr := test.TempWidgetRenderer(t, nav)
	r := tr.(*navigatorRenderer)

	assert.Equal(t, true, r.back.Disabled())
	assert.Equal(t, 1, len(nav.stack.Objects()))
	assert.Equal(t, 1, len(nav.titles))

	assert.Nil(t, nav.Back())
	assert.Nil(t, nav.Forward())

	assert.Equal(t, "Title", r.title.Text())

	nav.SetCurrentTitle("Testing")
	assert.Equal(t, "Title", r.title.Text())
	assert.Len(t, nav.titles, 1)

	a := widget.NewLabel("a")
	nav.PushWithTitle(a, "A")
	assert.Equal(t, "A", r.title.Text())
	assert.Len(t, nav.titles, 2)

	nav.SetCurrentTitle("Testing")
	assert.Equal(t, "Testing", r.title.Text())

	nav.SetTitle("Meep")
	assert.Equal(t, "Meep", nav.title)
	b := widget.NewLabel("b")
	nav.Push(b)
	assert.Equal(t, "Meep", r.title.Text())
	assert.Len(t, nav.titles, 3)
}

func TestNavigation_EmptyPushWithTitle(t *testing.T) {
	a := widget.NewLabel("a")
	b := widget.NewLabel("b")
	c := widget.NewLabel("c")
	nav := NewNavigationWithTitle(nil, "Title")
	tr := test.TempWidgetRenderer(t, nav)
	r := tr.(*navigatorRenderer)

	assert.Equal(t, true, r.back.Disabled())
	assert.Equal(t, 0, len(nav.stack.Objects()))
	assert.Equal(t, 0, len(nav.titles))
	assert.Equal(t, 0, nav.level)

	nav.PushWithTitle(a, "A")
	assert.Equal(t, 1, len(nav.stack.Objects()))
	assert.Equal(t, 1, nav.level)
	assert.Equal(t, "A", r.title.Text())
	assert.Equal(t, false, r.back.Disabled())

	nav.PushWithTitle(b, "B")
	assert.Equal(t, 2, len(nav.stack.Objects()))
	assert.Equal(t, 2, nav.level)
	assert.Equal(t, "B", r.title.Text())
	assert.Equal(t, false, r.back.Disabled())

	assert.Equal(t, b, nav.Back())
	assert.Equal(t, 1, nav.level)
	assert.Equal(t, b, nav.Forward())
	assert.Equal(t, 2, nav.level)

	nav.PushWithTitle(c, "C")
	assert.Equal(t, 3, len(nav.stack.Objects()))
	assert.Equal(t, 3, nav.level)
	assert.Equal(t, "C", r.title.Text())
	assert.Equal(t, false, r.back.Disabled())

	assert.Equal(t, 3, len(nav.titles))

	assert.Equal(t, c, nav.Back())
	assert.Equal(t, 3, len(nav.stack.Objects()))
	assert.Equal(t, 2, nav.level)
	assert.Equal(t, "B", r.title.Text())
	assert.Equal(t, false, r.back.Disabled())

	assert.Equal(t, b, nav.Back())
	assert.Equal(t, "A", r.title.Text())
	assert.Equal(t, 3, len(nav.stack.Objects()))
	assert.Equal(t, 3, len(nav.titles))
	assert.Equal(t, 1, nav.level)
	assert.Equal(t, false, r.back.Disabled())

	assert.Equal(t, a, nav.Back())
	assert.Equal(t, "Title", r.title.Text())
	assert.Equal(t, 3, len(nav.stack.Objects()))
	assert.Equal(t, 3, len(nav.titles))
	assert.Equal(t, 0, nav.level)
	assert.Equal(t, true, r.back.Disabled())

	assert.Nil(t, nav.Back())
	assert.Equal(t, "Title", r.title.Text())
	assert.Equal(t, 3, len(nav.stack.Objects()))
	assert.Equal(t, 3, len(nav.titles))
	assert.Equal(t, 0, nav.level)
	assert.Equal(t, true, r.back.Disabled())
}

func TestNavigation_Empty(t *testing.T) {
	nav := NewNavigationWithTitle(nil, "Title")
	tr := test.TempWidgetRenderer(t, nav)
	r := tr.(*navigatorRenderer)

	assert.Equal(t, true, r.back.Disabled())
	assert.Equal(t, 0, len(nav.stack.Objects()))
	assert.Equal(t, 0, len(nav.titles))

	assert.Nil(t, nav.Back())

	assert.Equal(t, "Title", r.title.Text())
}

func TestNavigation_WithoutConstructor(t *testing.T) {
	nav := &Navigation{title: "Nav Test"}
	_ = test.TempWidgetRenderer(t, nav)

	assert.Equal(t, 0, len(nav.stack.Objects()))
	assert.Equal(t, 0, len(nav.titles))

	assert.Nil(t, nav.Back())

	assert.Equal(t, "Nav Test", nav.title)
}

func TestNavigation_StructWithRootAndTitle(t *testing.T) {
	nav := &Navigation{
		title: "Nav Test",
		root:  widget.NewLabel("Something"),
	}

	assert.Equal(t, 0, len(nav.stack.Objects()))
	assert.Equal(t, 0, len(nav.titles))

	tr := test.TempWidgetRenderer(t, nav)
	r := tr.(*navigatorRenderer)

	assert.Equal(t, 1, len(nav.stack.Objects()))
	assert.Equal(t, 1, len(nav.titles))

	assert.Nil(t, nav.Back())

	assert.Equal(t, "Nav Test", nav.title)
	assert.Equal(t, "Nav Test", r.title.Text())
}

func TestNavigation_ForwardRefresh(t *testing.T) {
	vbox := NewVBox()
	nav := NewNavigationWithTitle(vbox, "Root")

	secVb := NewVBox()
	secVb.Add(widget.NewLabel("Second"))
	secVb.Add(widget.NewProgressBarInfinite())

	secTit := "Progressbar"
	secBtn := widget.NewButton("NextPage", func() {
		nav.PushWithTitle(secVb, secTit)
	})

	vbox.Add(secBtn)

	thrVb := NewVBox()
	thrVb.Add(widget.NewLabel("Third"))
	thrVb.Add(widget.NewSlider(1, 100))

	thrTit := "Third layout"
	thrBtn := widget.NewButton("toThird", func() {
		nav.PushWithTitle(thrVb, thrTit)
	})

	secVb.Add(thrBtn)

	tr := test.TempWidgetRenderer(t, nav)
	r := tr.(*navigatorRenderer)

	secBtn.Tapped(&event.PointEvent{})
	thrBtn.Tapped(&event.PointEvent{})

	nav.Back()
	nav.Back()

	nav.Forward()
	assert.Equal(t, secTit, r.title.Text())
	nav.Forward()
	assert.Equal(t, thrTit, r.title.Text())
}

// Navigation's renderer holds its back/forward buttons and title by value and
// disabled the buttons before extending them, so every app that showed a
// Navigation logged the ExtendBaseWidget warning (#1425).
func TestNavigation_NoExtendBaseWidgetWarning(t *testing.T) {
	test.NewTempApp(t)
	assertNoExtendBaseWidgetWarning(t, func() {
		nav := NewNavigationWithTitle(widget.NewLabel("root"), "Title")
		w := test.NewWindow(nav)
		defer w.Close()
		nav.PushWithTitle(widget.NewLabel("a"), "A")
		nav.Back()
		nav.Forward()
	})
}
