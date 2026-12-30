package embedded_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/driver/embedded"
	"github.com/belluikit/bellui/v2/geo"
	intNoos "github.com/belluikit/bellui/v2/internal/driver/embedded"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// driverApp is the test app running on the driver under test.
type driverApp struct {
	bellui.App
	driver   bellui.Driver
	settings *plainSettings
}

func (a *driverApp) Driver() bellui.Driver     { return a.driver }
func (a *driverApp) Settings() bellui.Settings { return a.settings }

// plainSettings calls its listeners on a theme change and does no more, as a
// real app's settings do. The test app's clear the theme caches themselves,
// which would hide a driver that does not.
type plainSettings struct {
	bellui.Settings
	theme     bellui.Theme
	listeners []func(bellui.Settings)
}

func (s *plainSettings) Theme() bellui.Theme                 { return s.theme }
func (s *plainSettings) ShowAnimations() bool                { return false } // as build.NoAnimations has it here
func (s *plainSettings) AddListener(f func(bellui.Settings)) { s.listeners = append(s.listeners, f) }

func (s *plainSettings) SetTheme(t bellui.Theme) {
	s.theme = t
	for _, f := range s.listeners {
		f(s)
	}
}

// runOn makes d the driver of the current app until the test ends.
func runOn(t *testing.T, d bellui.Driver) bellui.Settings {
	a := test.NewTempApp(t)
	s := &plainSettings{Settings: a.Settings(), theme: theme.DefaultTheme()}
	bellui.SetCurrentApp(&driverApp{App: a, driver: d, settings: s})
	return s
}

// paintTheme is a theme with a padding, a font, a background and a button
// colour of its own.
type paintTheme struct {
	bellui.Theme
	font               bellui.Resource
	padding            float32
	background, button color.NRGBA
}

func (p *paintTheme) Color(n bellui.ThemeColorName, v bellui.ThemeVariant) color.Color {
	switch n {
	case theme.ColorNameBackground:
		return p.background
	case theme.ColorNameSecondaryContainer: // fills a button of the default style
		return p.button
	}
	return p.Theme.Color(n, v)
}

func (p *paintTheme) Font(bellui.TextStyle) bellui.Resource { return p.font }

func (p *paintTheme) Size(n bellui.ThemeSizeName) float32 {
	if n == theme.SizeNamePadding {
		return p.padding
	}
	return p.Theme.Size(n)
}

// A theme change in a running app shows in the next frame, and the content of
// every window fills its canvas less the new padding (#2060).
func TestNoOSDriver_ThemeChangeReachesOpenWindows(t *testing.T) {
	red := color.NRGBA{R: 0xff, A: 0xff}
	green := color.NRGBA{G: 0xff, A: 0xff}
	blue := color.NRGBA{B: 0xff, A: 0xff}
	white := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}

	var frames []image.Image // written on the loop, read after a wait on it
	events := make(chan embedded.Event)
	d := intNoos.NewNoOSDriver(func(img image.Image) { frames = append(frames, img) },
		func(f func()) { f() }, events, func() geo.Size { return geo.NewSquareSize(100) })
	settings := runOn(t, d)

	sans, mono := theme.DefaultTextFont(), theme.DefaultTextMonospaceFont()
	set := func(pad float32, font bellui.Resource, background, button color.NRGBA) {
		settings.SetTheme(&paintTheme{
			Theme: theme.DefaultTheme(), padding: pad, font: font, background: background, button: button,
		})
	}
	set(6, sans, red, green)
	text := canvas.NewText("iiii", color.Black)
	narrow := text.MinSize().Width
	behind, bare, front := widget.NewButton("", nil), widget.NewButton("", nil), widget.NewButton("", nil)
	d.CreateWindow("behind").SetContent(behind)
	w := d.CreateWindow("not padded")
	w.SetPadded(false)
	w.SetContent(bare)
	d.CreateWindow("front").SetContent(front)

	stopped := make(chan struct{})
	go func() {
		d.Run()
		close(stopped)
	}()
	defer func() {
		close(events)
		<-stopped
	}()
	waitForLoop(d)

	for _, step := range []struct {
		name               string
		padding            float32
		font               bellui.Resource
		background, button color.NRGBA
	}{
		{"colours only", 6, sans, blue, white},
		{"less padding", 2, sans, blue, white},
		{"more padding, other colours and font", 10, mono, red, green},
	} {
		d.DoFromGoroutine(func() {
			frames = nil
			set(step.padding, step.font, step.background, step.button)
		}, true)

		require.Len(t, frames, 1, step.name)
		img := frames[0]
		assert.Equal(t, step.background, color.NRGBAModel.Convert(img.At(0, 0)), step.name)
		assert.Equal(t, step.button, color.NRGBAModel.Convert(img.At(50, 50)), step.name)

		for _, b := range []*widget.Button{behind, front} {
			assert.Equal(t, geo.NewSquareSize(100-2*step.padding), b.Size(), step.name)
			assert.Equal(t, geo.NewSquareOffsetPos(step.padding), b.Position(), step.name)
		}
		assert.Equal(t, geo.NewSquareSize(100), bare.Size(), step.name)
		assert.Equal(t, geo.Position{}, bare.Position(), step.name)
	}
	assert.Greater(t, text.MinSize().Width, narrow, "text is measured in the new, wider font")
}

// A theme change with no window open draws nothing and does not panic.
func TestNoOSDriver_ThemeChangeWithoutWindows(t *testing.T) {
	frames := 0
	events := make(chan embedded.Event)
	d := intNoos.NewNoOSDriver(func(image.Image) { frames++ },
		func(f func()) { f() }, events, func() geo.Size { return geo.NewSquareSize(100) })
	settings := runOn(t, d)

	stopped := make(chan struct{})
	go func() {
		d.Run()
		close(stopped)
	}()
	waitForLoop(d)
	d.DoFromGoroutine(func() { settings.SetTheme(theme.DefaultTheme()) }, true)
	close(events)
	<-stopped
	assert.Zero(t, frames)
}
