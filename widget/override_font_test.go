package widget_test

import (
	"image"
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
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// monoFont is the default theme with its monospace font for all text, as an app's
// theme and as an override.
type monoFont struct{ bellui.Theme }

func (monoFont) Font(s bellui.TextStyle) bellui.Resource {
	s.Monospace = true
	return theme.DefaultTheme().Font(s)
}

const narrowLetters = "ill lit willing mills ill lit willing mills ill lit willing mills ill lit willing mills"

// textKinds makes one of each kind of object that shows text, by name.
func textKinds() map[string]func() core.CanvasObject {
	wrapped := func(o interface{ SetWrapping(bellui.TextWrap) }) { o.SetWrapping(bellui.TextWrapWord) }
	return map[string]func() core.CanvasObject{
		"label":         func() core.CanvasObject { return widget.NewLabel(narrowLetters) },
		"wrapped label": func() core.CanvasObject { l := widget.NewLabel(narrowLetters); wrapped(l); return l },
		"label cut off": func() core.CanvasObject {
			l := widget.NewLabel(narrowLetters)
			l.SetTruncation(bellui.TextTruncateEllipsis)
			return l
		},
		"highlighted": func() core.CanvasObject {
			r := widget.NewRichTextWithText("ill lit willing\nill שלום lit")
			r.SetRowHighlighter(func(row int) []widget.StyleRun {
				if row == 0 {
					return []widget.StyleRun{{Text: "ill "}, {Text: "lit", Underline: true}, {Text: " willing"}}
				}
				return []widget.StyleRun{{Text: "ill "}, {Text: "שלום", Underline: true}, {Text: " lit"}}
			})
			r.SetShowLineNumbers(true)
			return r
		},
		"app bar": func() core.CanvasObject { return widget.NewTopAppBar(narrowLetters, nil, nil) },
		"rich text": func() core.CanvasObject {
			r := widget.NewRichTextFromMarkdown("# ill lit\n\nwilling **mills** ill `lit`\n\n- ill\n- lit")
			wrapped(r)
			return r
		},
		"right to left": func() core.CanvasObject {
			l := widget.NewLabel("ill שלום lit willing mills ill lit")
			wrapped(l)
			return l
		},
		"right to left, at the end": func() core.CanvasObject {
			l := widget.NewLabel("ill שלום lit")
			l.SetAlignment(bellui.TextAlignTrailing)
			return l
		},
		"styles right to left, at the end": func() core.CanvasObject {
			var segs []widget.RichTextSegment
			for i, text := range []string{"ill ", "שלום", " lit"} {
				style := widget.RichTextStyleInline
				style.Alignment, style.TextStyle.Bold = bellui.TextAlignTrailing, i == 2
				segs = append(segs, &widget.TextSegment{Text: text, Style: style})
			}
			return widget.NewRichText(segs...)
		},
		"entry": func() core.CanvasObject {
			e := widget.NewMultiLineEntry()
			wrapped(e)
			e.SetText(narrowLetters)
			return e
		},
		"button": func() core.CanvasObject { return widget.NewButton("ill lit willing mills", nil) },
		"check":  func() core.CanvasObject { return widget.NewCheck("ill lit willing mills", nil) },
		"select": func() core.CanvasObject {
			s := widget.NewSelect([]string{"ill lit"}, nil)
			s.SetPlaceHolder("ill lit willing")
			return s
		},
		"hyperlink": func() core.CanvasObject { return widget.NewHyperlink("ill lit willing mills", nil) },
		"progress":  func() core.CanvasObject { return widget.NewProgressBar() },
		"text grid": func() core.CanvasObject { return widget.NewTextGridFromString("ill lit") },
		"text":      func() core.CanvasObject { return canvas.NewText("ill lit willing mills", color.Black) },
		"styled text": func() core.CanvasObject {
			return canvas.NewStyledText([]canvas.TextRun{{Text: "ill lit ", TextSize: 14}, {Text: "willing", TextSize: 20}}, color.Black)
		},
		"text on a path": func() core.CanvasObject {
			return canvas.NewTextOnPath("ill lit willing mills", color.Black, func(p *canvas.TextOnPath) { p.MoveTo(0, 20); p.LineTo(400, 20) })
		},
	}
}

// What is in an override with another font is as big as in an app whose theme has
// that font: it was measured in the app's font, and cut off (#2174).
func TestThemeOverride_TextIsMeasuredInItsFont(t *testing.T) {
	shown := func(t *testing.T, o, root core.CanvasObject) (min geo.Size, tall float32, drawn image.Image) {
		// The window's own padding and background are the app's.
		back := canvas.NewRectangle(color.White)
		w := test.NewTempWindow(t, container.NewWithoutLayout(back, root))
		w.SetPadded(false)
		w.SetFixedSize(true) // or it grows past the background
		w.Resize(geo.NewSize(400, 400))
		back.Resize(geo.NewSize(400, 400))
		root.Resize(geo.NewSize(200, 400))
		test.Frame(w.Canvas())
		return o.MinSize(), o.HeightForWidth(200), w.Canvas().Capture()
	}
	for name, made := range textKinds() {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			o := made()
			appMin, appTall, _ := shown(t, o, o)

			o = made()
			min, tall, drawn := shown(t, o, container.NewThemeOverride(o, monoFont{theme.DefaultTheme()}))

			test.ApplyTheme(t, monoFont{theme.DefaultTheme()})
			o = made()
			wantMin, wantTall, wantDrawn := shown(t, o, o)
			assert.Equal(t, wantMin, min)
			assert.Equal(t, wantTall, tall)
			assert.True(t, reflect.DeepEqual(wantDrawn, drawn), "it is drawn another way")
			if name != "text grid" && name != "app bar" { // monospace either way; as big in any font
				assert.NotEqual(t, [2]any{appMin, appTall}, [2]any{wantMin, wantTall}, "the font makes no difference, so this tests nothing")
			}
		})
	}
}

// The same text in and out of an override, in one window, and moved from one to
// the other: what is kept of a measurement is of one font.
func TestThemeOverride_EachTextKeepsToItsFont(t *testing.T) {
	kinds := map[string]func() core.CanvasObject{
		"text":     func() core.CanvasObject { return canvas.NewText(narrowLetters, color.Black) },
		"progress": func() core.CanvasObject { return widget.NewProgressBar() },
		"label": func() core.CanvasObject {
			l := widget.NewLabel(narrowLetters)
			l.SetWrapping(bellui.TextWrapWord)
			return l
		},
	}
	for name, made := range kinds {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			out, in, moved := made(), made(), made()
			inside := container.NewWithoutLayout(in)
			override := container.NewThemeOverride(inside, monoFont{theme.DefaultTheme()})
			holder := container.NewWithoutLayout(out, override, moved)
			w := test.NewTempWindow(t, holder)
			show := func(objs ...core.CanvasObject) {
				for _, o := range objs {
					o.Resize(geo.NewSize(200, 400))
				}
				test.Frame(w.Canvas())
			}
			show(out, in, moved)
			plain, mono := out.MinSize(), in.MinSize()
			require.NotEqual(t, plain, mono)
			require.Equal(t, plain, moved.MinSize())

			holder.Remove(moved)
			inside.Add(moved)
			if name != "label" { // a text keeps the rows it drew until the next frame
				assert.Equal(t, mono, moved.MinSize(), "before it is drawn there")
			}
			show(moved)
			assert.Equal(t, mono, moved.MinSize())
			assert.Equal(t, plain, out.MinSize())
		})
	}
}

// An override whose theme changes its font shows each kind as one that had that
// font from the start.
func TestThemeOverride_AnotherFontIsDrawnAnew(t *testing.T) {
	for name, made := range textKinds() {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			w := test.NewTempWindow(t, container.NewWithoutLayout())
			w.SetPadded(false)
			w.Resize(geo.NewSize(400, 400))
			show := func(th bellui.Theme) (*container.ThemeOverride, core.CanvasObject) {
				o := made()
				override := container.NewThemeOverride(o, th)
				w.SetContent(container.NewWithoutLayout(override))
				override.Resize(geo.NewSize(200, 400))
				test.Frame(w.Canvas())
				o.Refresh() // a button takes its corners from its size only then (#2199)
				test.Frame(w.Canvas())
				return override, o
			}
			_, o := show(monoFont{theme.DefaultTheme()})
			wantSize, want := o.MinSize(), w.Canvas().Capture()

			override, o := show(theme.DefaultTheme())
			w.Canvas().Capture()
			override.SetContentTheme(monoFont{theme.DefaultTheme()})
			override.Refresh()
			test.Frame(w.Canvas())
			assert.Equal(t, wantSize, o.MinSize())
			assert.True(t, reflect.DeepEqual(want, w.Canvas().Capture()), "it is drawn another way")
		})
	}
}

// A text whose override changes its font, wraps anew.
func TestThemeOverride_AnotherFontWrapsAnew(t *testing.T) {
	test.NewTempApp(t)
	l := widget.NewLabel(narrowLetters)
	l.SetWrapping(bellui.TextWrapWord)
	o := container.NewThemeOverride(l, theme.DefaultTheme())
	w := test.NewTempWindow(t, container.NewWithoutLayout(o))
	o.Resize(geo.NewSize(200, 400))
	test.Frame(w.Canvas())
	plain := l.MinSize().Height

	o.SetContentTheme(monoFont{theme.DefaultTheme()})
	o.Refresh()
	test.Frame(w.Canvas())
	require.Greater(t, l.MinSize().Height, plain)

	o.SetContentTheme(theme.DefaultTheme())
	o.Refresh()
	test.Frame(w.Canvas())
	assert.Equal(t, plain, l.MinSize().Height)
}
