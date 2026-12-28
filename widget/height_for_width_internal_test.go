package widget

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

func widthTexts() map[string]func() *RichText {
	long := strings.Repeat("plenty of words, that go over rows ", 6)
	inline := func(text string, style bellui.TextStyle) *TextSegment {
		return &TextSegment{Text: text, Style: RichTextStyle{Inline: true, TextStyle: style, SizeName: theme.SizeNameText}}
	}
	return map[string]func() *RichText{
		"plain": func() *RichText { return NewRichTextWithText(long) },
		"empty": func() *RichText { return NewRichTextWithText("") },
		"inset": func() *RichText { // as in a Select, or an Entry
			rt := NewRichTextWithText("one\n\n" + long)
			rt.inset = geo.NewSize(3, 2)
			return rt
		},
		"none":      func() *RichText { return NewRichText() },
		"lines":     func() *RichText { return NewRichTextWithText("one\n\n" + long + "\nlast\n") },
		"long word": func() *RichText { return NewRichTextWithText(strings.Repeat("unbroken", 30)) },
		// a fallback font, taller than the other, on some of the rows
		"other script": func() *RichText { return NewRichTextWithText(long + "漢字かな שלום ★ 😀 " + long) },
		"runs": func() *RichText {
			return NewRichText(inline(long, bellui.TextStyle{}), inline("bold "+long, bellui.TextStyle{Bold: true}), inline("end", bellui.TextStyle{Italic: true}))
		},
		"markdown": func() *RichText {
			return NewRichTextFromMarkdown("# " + long + "\n\n" + long + "\n\n> " + long + "\n\n1. " + long + "\n2. two\n   - " + long + "\n\n---\n\n[link](https://example.com) after\n\n```\ncode\nlines\n```\n")
		},
		"first strong": func() *RichText {
			return NewRichText(inline(long+"\nשלום "+long, bellui.TextStyle{Direction: bellui.TextDirectionFirstStrong}))
		},
		"many": func() *RichText { // takes the build that records checkpoints
			segs := make([]RichTextSegment, 3*denseIncrMinSegments)
			for i := range segs {
				segs[i] = inline(fmt.Sprintf("part %d of it ", i), bellui.TextStyle{Bold: i%3 == 0})
			}
			return NewRichText(segs...)
		},
	}
}

// Text answers the height it then has, whatever it holds, and stays as it is.
func TestRichText_HeightForWidth(t *testing.T) {
	test.NewTempApp(t)
	for name, build := range widthTexts() {
		for _, wrap := range []bellui.TextWrap{bellui.TextWrapOff, bellui.TextWrapWord, bellui.TextWrapBreak} {
			t.Run(fmt.Sprintf("%s/%v", name, wrap), func(t *testing.T) {
				for _, width := range []float32{500, 221.5, 90, 20} {
					rt := build()
					rt.Wrapping = wrap
					rt.Resize(geo.NewSize(333, 400))
					rows, min := len(rt.rowBounds), rt.MinSize()

					height := rt.HeightForWidth(width)
					require.Equal(t, geo.NewSize(333, 400), rt.Size())
					require.Len(t, rt.rowBounds, rows, "asking wrapped the text on screen")
					require.Equal(t, min, rt.MinSize())

					rt.Resize(geo.NewSize(width, 400))
					require.InDelta(t, rt.MinSize().Height, height, 0.01, "at %v, once resized", width)

					fresh := build()
					fresh.Wrapping = wrap
					fresh.Resize(geo.NewSize(width, 400))
					fresh.Refresh()
					require.Equal(t, fresh.MinSize().Height, rt.MinSize().Height, "at %v, never asked", width)
					require.Equal(t, len(fresh.rowBounds), len(rt.rowBounds))
					for i := range fresh.rowBounds {
						require.Equal(t, fresh.rowBounds[i].dir, rt.rowBounds[i].dir, "direction of row %d", i)
					}
				}
			})
		}
	}
}

// The resize that follows a question uses its wrap: a second one nearly doubles
// what resizing wrapped text costs.
func TestRichText_HeightForWidth_WrapIsReused(t *testing.T) {
	test.NewTempApp(t)
	for name, build := range widthTexts() {
		t.Run(name, func(t *testing.T) {
			rt := build()
			if len(rt.Segments) == 0 {
				t.Skip("no rows")
			}
			rt.Wrapping = bellui.TextWrapWord
			rt.Resize(geo.NewSize(333, 400))
			height := rt.HeightForWidth(200)
			require.NotNil(t, rt.asked)
			asked := rt.asked
			require.Equal(t, height, rt.HeightForWidth(200))
			require.Same(t, asked, rt.asked, "wrapped again for the same question")

			rt.Resize(geo.NewSize(200, 400))
			require.Same(t, &asked.build.bounds[0], &rt.rowBounds[0], "wrapped again by the resize")
			require.Nil(t, rt.asked, "a wrap in use must not be answered from: it is edited in place")
		})
	}
}

// monoTheme has a wider font, and the same sizes.
type monoTheme struct{ bellui.Theme }

func (m *monoTheme) Font(bellui.TextStyle) bellui.Resource {
	return theme.DefaultTheme().Font(bellui.TextStyle{Monospace: true})
}

// A wrap is not used for content it was not made from.
func TestRichText_HeightForWidth_WrapIsNotStale(t *testing.T) {
	long := strings.Repeat("iiii ", 40)
	wide := strings.Repeat("WWWW ", 40) // as many letters
	for name, change := range map[string]func(*RichText){
		"new text":         func(rt *RichText) { rt.Segments[0].(*TextSegment).Text = long + long },
		"same length":      func(rt *RichText) { rt.Segments[0].(*TextSegment).Text = wide },
		"style":            func(rt *RichText) { rt.Segments[0].(*TextSegment).Style.TextStyle.Bold = true },
		"size":             func(rt *RichText) { rt.Segments[0].(*TextSegment).Style.SizeName = theme.SizeNameHeadingText },
		"another segment":  func(rt *RichText) { rt.Segments = append(rt.Segments, &TextSegment{Text: wide}) },
		"replaced segment": func(rt *RichText) { rt.Segments = []RichTextSegment{&TextSegment{Text: wide}} },
		"inside a list": func(rt *RichText) {
			rt.Segments[1].(*ListSegment).Items[0].(*TextSegment).Text = wide
		},
		"wrapping": func(rt *RichText) { rt.Wrapping = bellui.TextWrapBreak },
		"font of the theme": func(*RichText) {
			bellui.CurrentApp().Settings().SetTheme(&monoTheme{Theme: bellui.CurrentApp().Settings().Theme()})
		},
		"theme": func(*RichText) {
			bellui.CurrentApp().Settings().SetTheme(test.NewTheme())
		},
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			build := func() *RichText {
				rt := NewRichText(
					&TextSegment{Text: long, Style: RichTextStyleParagraph},
					&ListSegment{Items: []RichTextSegment{&TextSegment{Text: long}}},
				)
				rt.Wrapping = bellui.TextWrapWord
				rt.Resize(geo.NewSize(333, 400))
				return rt
			}
			asked, not := build(), build()
			asked.HeightForWidth(180)
			change(asked)
			change(not)
			assert.Equal(t, func() float32 { not.Resize(geo.NewSize(180, 400)); return not.MinSize().Height }(), asked.HeightForWidth(180), "asked again")
			asked = build()
			asked.HeightForWidth(180)
			change(asked)
			asked.Resize(geo.NewSize(180, 400))
			assert.Equal(t, not.MinSize(), asked.MinSize(), "resized")
			assert.Equal(t, len(not.rowBounds), len(asked.rowBounds))
		})
	}
}

// ownMin is an app's widget of a fixed size, over a renderer that knows widths.
type ownMin struct {
	BaseWidget
	min geo.Size
}

func (w *ownMin) CreateRenderer() core.WidgetRenderer {
	return NewSimpleRenderer(canvas.NewRectangle(color.Black))
}
func (w *ownMin) MinSize() geo.Size { return w.min }

// bigLabel has a MinSize of its own over a Label's, which answers by width.
type bigLabel struct{ Label }

func (l *bigLabel) MinSize() geo.Size { return geo.NewSize(10, 200) }

// extended changes nothing of the Label.
type extended struct{ Label }

// holder lays out a text through its renderer alone.
type holder struct {
	BaseWidget
	text *Label
}

func (h *holder) CreateRenderer() core.WidgetRenderer { return NewSimpleRenderer(h.text) }

func TestBaseWidget_HeightForWidth(t *testing.T) {
	test.NewTempApp(t)
	text := strings.Repeat("some words ", 20)

	own := &ownMin{min: geo.NewSize(40, 40)}
	own.ExtendBaseWidget(own)
	assert.Equal(t, float32(40), own.HeightForWidth(500))
	own.min = geo.NewSize(40, 60)
	assert.Equal(t, float32(60), own.HeightForWidth(500))
	own.Refresh()
	assert.Equal(t, float32(60), own.HeightForWidth(500))

	big := &bigLabel{}
	big.ExtendBaseWidget(big)
	big.Text, big.Wrapping = text, bellui.TextWrapWord
	assert.Equal(t, float32(200), big.HeightForWidth(100))

	label := NewLabelWithStyle(text, bellui.TextAlignLeading, bellui.TextStyle{})
	label.Wrapping = bellui.TextWrapWord
	want := label.HeightForWidth(100)
	assert.Greater(t, want, label.HeightForWidth(1000)*2)

	ext := &extended{}
	ext.ExtendBaseWidget(ext)
	ext.Text, ext.Wrapping = text, bellui.TextWrapWord
	assert.Equal(t, want, ext.HeightForWidth(100))

	h := &holder{text: label}
	h.ExtendBaseWidget(h)
	assert.Equal(t, want, h.HeightForWidth(100))
	h.Refresh()
	assert.Equal(t, want, h.HeightForWidth(100))

	assert.Equal(t, NewButton("OK", nil).MinSize().Height, (&Button{Text: "OK"}).HeightForWidth(100), "a literal")
}

func TestRenderer_HeightForWidth(t *testing.T) {
	test.NewTempApp(t)
	text := NewLabel(strings.Repeat("some words ", 20))
	text.Wrapping = bellui.TextWrapWord
	answer := func(r *Renderer) float32 { return r.Build().(core.WidthRenderer).HeightForWidth(100) }

	assert.Equal(t, text.HeightForWidth(100), answer(NewRenderer(text, canvas.NewRectangle(color.Black))))
	assert.Equal(t, float32(7), answer(NewRenderer(text).MinSizeFunc(func() geo.Size { return geo.NewSize(5, 7) })))
	assert.Equal(t, float32(50), answer(NewRenderer(text).HeightForWidthFunc(func(w float32) float32 { return w / 2 })))
}
