package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
)

// ShowInPlace puts a sheet or a drawer where Show's slide ends, fully drawn,
// with no animation to run (#2089). The driver here only records animations,
// so what is seen is the first frame.
func TestShowInPlace(t *testing.T) {
	type surface struct {
		show, inPlace func(core.Canvas)
		popUp         func() *PopUp
		slide         func() *bellui.Animation
	}
	for name, make := range map[string]func(modal bool) surface{
		"bottom sheet": func(modal bool) surface {
			s := NewBottomSheet(NewLabel("Details"))
			s.modal = modal
			return surface{s.ShowOn, s.ShowInPlace, func() *PopUp { return s.popUp }, func() *bellui.Animation { return s.slide }}
		},
		"side sheet": func(modal bool) surface {
			s := NewSideSheet(NewLabel("Details"))
			s.modal = modal
			return surface{s.ShowOn, s.ShowInPlace, func() *PopUp { return s.popUp }, func() *bellui.Animation { return s.slide }}
		},
		"start drawer": func(modal bool) surface {
			d := NewNavigationDrawer([]*NavigationDrawerItem{{Label: "Home"}}, nil)
			d.modal = modal
			return surface{d.ShowOn, d.ShowInPlace, func() *PopUp { return d.popUp }, func() *bellui.Animation { return d.slide }}
		},
		"end drawer below a header": func(modal bool) surface {
			d := NewNavigationDrawer([]*NavigationDrawerItem{{Label: "Home"}}, nil)
			d.modal, d.side, d.top = modal, DrawerSideEnd, 56
			return surface{d.ShowOn, d.ShowInPlace, func() *PopUp { return d.popUp }, func() *bellui.Animation { return d.slide }}
		},
	} {
		for _, modal := range []bool{false, true} {
			t.Run(name+map[bool]string{false: "", true: ", modal"}[modal], func(t *testing.T) {
				a := test.NewTempApp(t)
				drv := &carouselAnimDriver{Driver: a.Driver()}
				bellui.SetCurrentApp(&carouselAnimApp{App: a, drv: drv})
				t.Cleanup(func() { bellui.SetCurrentApp(a) })
				w := test.NewTempWindow(t, NewLabel("content"))
				w.Resize(geo.NewSize(1000, 800))

				old := make(modal)
				old.show(w.Canvas())
				require.NotNil(t, old.slide(), "Show slides in")
				begin := old.popUp().innerPos
				old.slide().Tick(1)
				rest, size := old.popUp().innerPos, old.popUp().innerSize
				require.NotEqual(t, begin, rest)

				s := make(modal)
				s.inPlace(w.Canvas())
				p := s.popUp()
				assert.Nil(t, s.slide())
				assert.Equal(t, rest, p.innerPos)
				assert.Equal(t, size, p.innerSize)
				assert.Equal(t, float32(1), p.opacity, "it fades in")
				assert.Nil(t, p.showAnim)
				assert.True(t, p.Visible())

				s.show(w.Canvas())
				assert.NotNil(t, s.slide(), "a later Show slides in again")
			})
		}
	}
}

// A drawer shown in place is open, tells OnOpenChanged, and slides out.
func TestNavigationDrawer_ShowInPlaceOpens(t *testing.T) {
	a := test.NewTempApp(t)
	drv := &carouselAnimDriver{Driver: a.Driver()}
	bellui.SetCurrentApp(&carouselAnimApp{App: a, drv: drv})
	t.Cleanup(func() { bellui.SetCurrentApp(a) })
	w := test.NewTempWindow(t, NewLabel("content"))
	w.Resize(geo.NewSize(1000, 800))

	d := NewNavigationDrawer([]*NavigationDrawerItem{{Label: "Home"}}, nil)
	var told []bool
	d.onOpenChanged = func(open bool) { told = append(told, open) }
	d.ShowInPlace(w.Canvas())
	assert.True(t, d.IsOpen())
	d.Hide()
	assert.NotNil(t, d.slide, "it slides out")
	assert.False(t, d.IsOpen())
	assert.Equal(t, []bool{true, false}, told)
}
