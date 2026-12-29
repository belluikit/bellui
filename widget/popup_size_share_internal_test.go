package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
)

// modalBox is the size a modal pop-up's frame takes, padding included: what
// Resize, SetSizeShare and SetMaxSize talk about.
func modalBox(t *testing.T, pop *PopUp) geo.Size {
	t.Helper()
	return test.TempWidgetRenderer(t, pop).(*modalPopUpRenderer).background.Size()
}

// share is the size a share asks for of c's usable area. A test window's
// canvas is a little smaller than the window.
func share(c interface {
	InteractiveArea() (geo.Position, geo.Size)
}, w, h float32,
) geo.Size {
	_, area := c.InteractiveArea()
	return geo.NewSize(w*area.Width, h*area.Height)
}

// A share is worked out again when the window changes size, so a dialog keeps
// its proportion through a rotation or a desktop window resize (#1697).
func TestModalPopUp_SizeShareFollowsTheWindow(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, NewLabel("content"))
	w.Resize(geo.NewSize(400, 600))

	pop := NewModalPopUp(NewLabel("dialog"), w.Canvas())
	pop.SetSizeShare(geo.NewSize(0.9, 0.5))
	pop.Show()
	defer pop.Hide()
	small := share(w.Canvas(), 0.9, 0.5)
	assert.Equal(t, small, modalBox(t, pop))

	w.Resize(geo.NewSize(800, 1000))
	assert.Equal(t, share(w.Canvas(), 0.9, 0.5), modalBox(t, pop), "the share did not follow the window")
	assert.Greater(t, modalBox(t, pop).Width, small.Width*1.9)

	w.Resize(geo.NewSize(400, 600))
	assert.Equal(t, small, modalBox(t, pop), "the share did not follow the window back")
}

// An axis without a share keeps the size Resize gave it.
func TestModalPopUp_SizeShareOnOneAxis(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, NewLabel("content"))
	w.Resize(geo.NewSize(400, 600))

	pop := NewModalPopUp(NewLabel("dialog"), w.Canvas())
	pop.Resize(geo.NewSize(200, 250))
	pop.SetSizeShare(geo.NewSize(0.5, 0))
	pop.Show()
	defer pop.Hide()
	assert.Equal(t, geo.NewSize(share(w.Canvas(), 0.5, 0).Width, 250), modalBox(t, pop))

	w.Resize(geo.NewSize(600, 600))
	assert.Equal(t, geo.NewSize(share(w.Canvas(), 0.5, 0).Width, 250), modalBox(t, pop))
}

// The cap holds against the share, against a fixed size, and against the
// content's own minimum size, as the window's edge already does.
func TestModalPopUp_MaxSizeCaps(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, NewLabel("content"))
	w.Resize(geo.NewSize(1000, 1000))

	pop := NewModalPopUp(NewLabel("dialog"), w.Canvas())
	pop.SetSizeShare(geo.NewSize(0.9, 0.9))
	pop.SetMaxSize(geo.NewSize(560, 0))
	pop.Show()
	defer pop.Hide()
	assert.Equal(t, geo.NewSize(560, share(w.Canvas(), 0, 0.9).Height), modalBox(t, pop), "the cap did not hold against the share")

	w.Resize(geo.NewSize(400, 1000))
	assert.Equal(t, share(w.Canvas(), 0.9, 0.9), modalBox(t, pop), "below the cap the share applies")

	pop.SetSizeShare(geo.Size{})
	pop.Resize(geo.NewSize(380, 300))
	pop.SetMaxSize(geo.NewSize(200, 100))
	assert.Equal(t, geo.NewSize(200, 100), modalBox(t, pop), "the cap did not hold against Resize")

	wide := NewLabel("a label far wider than the cap it is held to")
	pop.content = wide
	pop.Refresh()
	assert.Greater(t, wide.MinSize().Width, float32(200), "the test's content must be wider than the cap")
	assert.Equal(t, float32(200), modalBox(t, pop).Width, "the cap did not hold against the content's minimum size")
}

// A share is of the usable area, inside the system bars, so a dialog asking
// for all of it still clears them.
func TestModalPopUp_SizeShareIsOfTheUsableArea(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, NewLabel("content"))
	w.Resize(geo.NewSize(400, 600))
	c := &insetCanvas{Canvas: w.Canvas(), top: 24, bottom: 16}

	pop := NewModalPopUp(NewLabel("dialog"), c)
	pop.SetSizeShare(geo.NewSize(0.5, 0.5))
	pop.Show()
	defer pop.Hide()
	_, area := c.InteractiveArea()
	whole := w.Canvas().Size()
	assert.Equal(t, whole.Height-40, area.Height, "the insets must shrink the area")
	assert.Equal(t, share(c, 0.5, 0.5), modalBox(t, pop), "the share is not of the usable area")
}

// A pop-up that is not modal, a menu or a tooltip, takes a share and a cap
// the same way.
func TestPopUp_SizeShareAndCap(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, NewLabel("content"))
	w.Resize(geo.NewSize(400, 600))

	pop := NewPopUp(NewLabel("menu"), w.Canvas())
	pop.SetSizeShare(geo.NewSize(0.5, 0.25))
	pop.SetMaxSize(geo.NewSize(0, 100))
	pop.Show()
	defer pop.Hide()
	r := test.TempWidgetRenderer(t, pop).(*popUpRenderer)
	assert.Equal(t, geo.NewSize(share(w.Canvas(), 0.5, 0).Width, 100), r.background.Size())

	w.Resize(geo.NewSize(800, 600))
	assert.Equal(t, geo.NewSize(share(w.Canvas(), 0.5, 0).Width, 100), r.background.Size())
}
