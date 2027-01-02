package dialog

import (
	"fmt"
	"image/color"
	"math"
	"math/cmplx"
	"slices"
	"strings"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	col "github.com/belluikit/bellui/v2/internal/color"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/internal/own"
	internalwidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

const (
	checkeredBoxSize       = 8
	checkeredNumberOfRings = 12

	preferenceRecents    = "color_recents"
	preferenceMaxRecents = 7
)

// ColorPickerDialog is a simple dialog window that displays a color picker.
//
// Since: 1.0
type ColorPickerDialog struct {
	*dialog
	advanced  bool
	color     color.Color
	callback  func(c color.Color)
	accordion *widget.Accordion    // nil unless the content is that of the advanced mode
	picker    *colorAdvancedPicker // likewise
}

// NewColorPicker creates a color dialog and returns the handle.
// Using the returned type you should call Show() and then set its color through SetColor().
// The callback is triggered when the user selects a color.
//
// Since: 1.0
func NewColorPicker(title, message string, callback func(c color.Color), parent bellui.Window) *ColorPickerDialog {
	return &ColorPickerDialog{
		dialog:   newDialog(title, message, theme.ColorPaletteIcon(), nil /*cancel?*/, parent),
		color:    theme.Color(theme.ColorNamePrimary),
		callback: callback,
	}
}

// ShowColorPicker creates and shows a color dialog.
// The callback is triggered when the user selects a color.
//
// Since: 1.0
func ShowColorPicker(title, message string, callback func(c color.Color), parent bellui.Window) {
	NewColorPicker(title, message, callback, parent).Show()
}

// Refresh causes this dialog to be updated
func (p *ColorPickerDialog) Refresh() {
	if !p.showing() {
		p.updateUI()
		return
	}
	content, buttons := p.build()
	p.dialog.content = content
	kids.SetAt(p.body, 2, content)
	p.setButtons(buttons)
}

// showing reports whether the dialog is open, over its parent or in a window of its own.
func (p *ColorPickerDialog) showing() bool {
	return p.hostWin != nil ||
		p.win != nil && slices.Contains(p.parent.Canvas().Overlays().List(), core.CanvasObject(p.win))
}

// Advanced reports whether the dialog offers all colors: see
// [ColorPickerDialog.SetAdvanced].
//
// Since: 2.0
func (p *ColorPickerDialog) Advanced() bool {
	own.Check()
	return p.advanced
}

// SetAdvanced sets whether the dialog also has a section to choose any color in, below
// the ones it proposes. The user then confirms the color with a button. An open dialog
// changes at once.
//
// Since: 2.0
func (p *ColorPickerDialog) SetAdvanced(advanced bool) {
	own.Check()
	if p.advanced == advanced {
		return
	}
	p.advanced = advanced
	if p.showing() {
		p.Refresh()
	}
}

// SetColor updates the color of the color picker.
func (p *ColorPickerDialog) SetColor(c color.Color) {
	if p.picker == nil && p.advanced {
		p.updateUI()
	} else if !p.advanced {
		bellui.LogError("Advanced mode needs to be enabled to use SetColor", nil)
		return
	}
	p.picker.SetColor(c)
}

// Show causes this dialog to be displayed
func (p *ColorPickerDialog) Show() {
	if p.win == nil || p.advanced != (p.accordion != nil) {
		p.updateUI()
	}
	p.dialog.Show()
}

func (p *ColorPickerDialog) createSimplePickers() (contents []core.CanvasObject) {
	contents = append(contents, newColorBasicPicker(p.selectColor), newColorGreyscalePicker(p.selectColor))
	if recent := newColorRecentPicker(p.selectColor); len(kids.Of(recent.(*bellui.Container))) > 0 {
		// Add divider and recents if there are any,
		contents = append(contents, canvas.NewLine(theme.Color(theme.ColorNameShadow)), recent)
	}
	return contents
}

func (p *ColorPickerDialog) selectColor(c color.Color) {
	writeRecentColor(colorToString(c))
	if p.picker != nil {
		p.picker.SetColor(c)
	}
	if f := p.callback; f != nil {
		f(c)
	}
	p.dialog.Hide()
	p.updateUI()
}

// updateUI builds the dialog anew, closed.
func (p *ColorPickerDialog) updateUI() {
	if w := p.win; w != nil {
		w.Hide()
	}
	content, buttons := p.build()
	p.dialog.content = content
	p.dialog.create(buttons)
}

func (p *ColorPickerDialog) build() (content, buttons core.CanvasObject) {
	p.dialog.dismiss = widget.NewButtonWithIcon(lang.L("Cancel"), theme.CancelIcon(), p.dialog.Hide)
	if !p.advanced {
		p.accordion, p.picker = nil, nil
		return container.NewVBox(p.createSimplePickers()...), newButtonRow(p.dialog.dismiss)
	}

	p.picker = newColorAdvancedPicker(p.color, func(c color.Color) {
		p.color = c
	})
	advancedItem := widget.NewAccordionItem(lang.L("Advanced"), p.picker)
	if p.accordion != nil {
		advancedItem.Open = p.accordion.Items()[0].Open
	}
	p.accordion = widget.NewAccordion(advancedItem)

	confirm := bellui.With(widget.NewButtonWithIcon(lang.L("Confirm"), theme.ConfirmIcon(), func() {
		p.selectColor(p.color)
	}), func(b *widget.Button) {
		b.SetImportance(widget.HighImportance)
	})
	return container.NewVBox(
		container.NewCenter(
			container.NewVBox(
				p.createSimplePickers()...,
			),
		),
		widget.NewSeparator(),
		p.accordion,
	), newButtonRow(p.dialog.dismiss, confirm)
}

func clamp(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

func wrapHue(hue int) int {
	for hue < 0 {
		hue += 360
	}
	for hue > 360 {
		hue -= 360
	}
	return hue
}

// newColorButtonBox returns a row of buttons for colors. It is one stop for Tab: the
// arrow keys move between the colors, and Space picks one (#2352).
func newColorButtonBox(colors []color.Color, icon bellui.Resource, callback func(color.Color)) core.CanvasObject {
	var objects []core.CanvasObject
	if icon != nil && len(colors) > 0 {
		objects = append(objects, widget.NewIcon(icon))
	}
	row := &internalwidget.FocusRow[*colorButton]{}
	var buttons []*colorButton
	row.Shown = func() []*colorButton { return buttons }
	for _, c := range colors {
		b := newColorButton(c, callback)
		b.Row = row
		buttons = append(buttons, b)
		objects = append(objects, b)
	}
	return container.NewGridWithColumns(8, objects...)
}

func newCheckeredBackground(radial bool) *canvas.Raster {
	f := func(x, y, _, _ int) color.Color {
		if (x/checkeredBoxSize)%2 == (y/checkeredBoxSize)%2 {
			return color.Gray{Y: 58}
		}

		return color.Gray{Y: 84}
	}

	if radial {
		rect := f
		f = func(x, y, w, h int) color.Color {
			r, t := cmplx.Polar(complex(float64(x)-float64(w)/2, float64(y)-float64(h)/2))
			limit := math.Min(float64(w), float64(h)) / 2.0
			if r > limit {
				// Out of bounds
				return &color.NRGBA{A: 0}
			}

			x = int((t + math.Pi) / (2 * math.Pi) * checkeredNumberOfRings * checkeredBoxSize)
			y = int(r)
			return rect(x, y, 0, 0)
		}
	}

	return canvas.NewRasterWithPixels(f)
}

func readRecentColors() (recents []string) {
	for _, r := range strings.Split(bellui.PrefOr(bellui.CurrentApp().Preferences(), preferenceRecents, ""), ",") {
		if r != "" {
			recents = append(recents, r)
		}
	}
	return recents
}

func writeRecentColor(color string) {
	recents := []string{color}
	for _, r := range readRecentColors() {
		if r == color {
			continue // Color already in recents
		}
		recents = append(recents, r)
	}
	if len(recents) > preferenceMaxRecents {
		recents = recents[:preferenceMaxRecents]
	}
	bellui.SetPref(bellui.CurrentApp().Preferences(), preferenceRecents, strings.Join(recents, ","))
}

func colorToString(c color.Color) string {
	red, green, blue, alpha := col.ToNRGBA(c)
	if alpha == 0xff {
		return fmt.Sprintf("#%02x%02x%02x", red, green, blue)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", red, green, blue, alpha)
}

func stringToColor(s string) (color.Color, error) {
	var c color.NRGBA
	var err error
	if len(s) == 7 {
		c.A = 0xFF
		_, err = fmt.Sscanf(s, "#%02x%02x%02x", &c.R, &c.G, &c.B)
	} else {
		_, err = fmt.Sscanf(s, "#%02x%02x%02x%02x", &c.R, &c.G, &c.B, &c.A)
	}
	return c, err
}

func stringsToColors(ss ...string) (colors []color.Color) {
	for _, s := range ss {
		if s == "" {
			continue
		}
		c, err := stringToColor(s)
		if err != nil {
			bellui.LogError("Couldn't parse color:", err)
		} else {
			colors = append(colors, c)
		}
	}
	return colors
}

func colorToHSLA(c color.Color) (int, int, int, int) {
	r, g, b, a := col.ToNRGBA(c)
	h, s, l := rgbToHsl(r, g, b)
	return h, s, l, a
}

// https://www.niwa.nu/2013/05/math-behind-colorspace-conversions-rgb-hsl/

func rgbToHsl(r, g, b int) (int, int, int) {
	red := float64(r) / 255.0
	green := float64(g) / 255.0
	blue := float64(b) / 255.0

	min := math.Min(red, math.Min(green, blue))
	max := math.Max(red, math.Max(green, blue))

	lightness := (max + min) / 2.0

	delta := max - min

	if delta == 0.0 {
		// Achromatic
		return 0, 0, int(lightness * 100.0)
	}

	// Chromatic

	var saturation float64

	if lightness < 0.5 {
		saturation = (max - min) / (max + min)
	} else {
		saturation = (max - min) / (2.0 - max - min)
	}

	var hue float64

	if red == max {
		hue = (green - blue) / delta
	} else if green == max {
		hue = 2.0 + (blue-red)/delta
	} else if blue == max {
		hue = 4.0 + (red-green)/delta
	}

	h := wrapHue(int(hue * 60.0))
	s := int(saturation * 100.0)
	l := int(lightness * 100.0)
	return h, s, l
}

func hslToRgb(h, s, l int) (int, int, int) {
	hue := float64(h) / 360.0
	saturation := float64(s) / 100.0
	lightness := float64(l) / 100.0

	if saturation == 0.0 {
		// Greyscale
		g := int(lightness * 255.0)
		return g, g, g
	}

	var v1 float64
	if lightness < 0.5 {
		v1 = lightness * (1.0 + saturation)
	} else {
		v1 = (lightness + saturation) - (lightness * saturation)
	}

	v2 := 2.0*lightness - v1

	red := hueToChannel(hue+(1.0/3.0), v1, v2)
	green := hueToChannel(hue, v1, v2)
	blue := hueToChannel(hue-(1.0/3.0), v1, v2)

	r := int(math.Round(255.0 * red))
	g := int(math.Round(255.0 * green))
	b := int(math.Round(255.0 * blue))

	return r, g, b
}

func hueToChannel(h, v1, v2 float64) float64 {
	for h < 0.0 {
		h += 1.0
	}
	for h > 1.0 {
		h -= 1.0
	}
	if 6.0*h < 1.0 {
		return v2 + (v1-v2)*6*h
	}
	if 2.0*h < 1.0 {
		return v1
	}
	if 3.0*h < 2.0 {
		return v2 + (v1-v2)*6*((2.0/3.0)-h)
	}
	return v2
}
