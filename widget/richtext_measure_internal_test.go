package widget

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/internal/cache"
	"github.com/belluikit/bellui/internal/widget"
	"github.com/belluikit/bellui/test"
	"github.com/belluikit/bellui/theme"
)

// otherFont has the sizes of the default theme and wider letters.
type otherFont struct{ bellui.Theme }

func (o *otherFont) Font(bellui.TextStyle) bellui.Resource {
	return theme.DefaultTheme().Font(bellui.TextStyle{Monospace: true})
}

// Text that kept its width was not wrapped again for another theme (#2173).
func TestRichText_WrapsAgainInAnotherTheme(t *testing.T) {
	words := strings.Repeat("ill lit willing mills ", 8)
	for name, content := range map[string]func() []RichTextSegment{
		"one segment": func() []RichTextSegment { return []RichTextSegment{&TextSegment{Text: words}} },
		"long": func() []RichTextSegment {
			return []RichTextSegment{&TextSegment{Text: strings.Repeat(words+"\n", 300)}}
		},
		"many segments": func() (segs []RichTextSegment) {
			for range 2 * denseIncrMinSegments {
				segs = append(segs, &TextSegment{Text: words, Style: RichTextStyleParagraph})
			}
			return segs
		},
	} {
		for to, th := range map[string]bellui.Theme{"sizes": test.NewTheme(), "font": &otherFont{theme.DefaultTheme()}} {
			for scroll, dir := range map[string]widget.ScrollDirection{"": widget.ScrollNone, " scrolling": widget.ScrollVerticalOnly} {
				t.Run(name+" "+to+scroll, func(t *testing.T) {
					test.NewTempApp(t)
					test.ApplyTheme(t, theme.DefaultTheme())
					made := func() *RichText {
						text := NewRichText(content()...)
						text.Wrapping = bellui.TextWrapWord
						text.Scroll = dir
						text.Resize(geo.NewSize(200, 300))
						return text
					}
					text := made()
					before := text.rows()

					test.ApplyTheme(t, th)
					text.Refresh()
					fresh := made()
					assert.Equal(t, fresh.rows(), text.rows())
					assert.Equal(t, fresh.MinSize(), text.MinSize())
					assert.NotEqual(t, before, text.rows(), "the themes wrap the same, so this tests nothing")

					built := text.rowBoundsVersion
					text.Refresh()
					assert.Equal(t, built, text.rowBoundsVersion, "wrapped again for nothing")
				})
			}
		}
	}
}

// An override is a matter of the text in it.
func TestRichText_WrapsAgainInItsOverrideOnly(t *testing.T) {
	test.NewTempApp(t)
	made := func() *RichText {
		text := NewRichTextWithText(strings.Repeat("ill lit willing mills ", 12))
		text.Wrapping = bellui.TextWrapWord
		text.Resize(geo.NewSize(200, 300))
		return text
	}
	inside, outside := made(), made()
	scope := &bellui.Container{Objects: []core.CanvasObject{inside}}
	cache.OverrideTheme(scope, theme.DefaultTheme())
	inside.Resize(geo.NewSize(200, 300))
	before, version := inside.rows(), outside.rowBoundsVersion

	cache.OverrideTheme(scope, test.NewTheme())
	inside.Refresh()
	outside.Refresh()
	assert.NotEqual(t, before, inside.rows())
	assert.Equal(t, version, outside.rowBoundsVersion, "wrapped again for an override it is not in")
}

// An edit wraps again only the segments near it, which is not enough when the
// theme changed too.
func TestRichText_WrapsAgainWhenEditedInAnotherTheme(t *testing.T) {
	test.NewTempApp(t)
	test.ApplyTheme(t, theme.DefaultTheme())
	made := func(last string) *RichText {
		text := NewRichText()
		for range 2 * denseIncrMinSegments {
			text.Segments = append(text.Segments, &TextSegment{Text: strings.Repeat("ill lit willing mills ", 8), Style: RichTextStyleParagraph})
		}
		text.Segments = append(text.Segments, &TextSegment{Text: last, Style: RichTextStyleParagraph})
		text.Wrapping = bellui.TextWrapWord
		text.Resize(geo.NewSize(200, 300))
		return text
	}
	text := made("before")

	test.ApplyTheme(t, &otherFont{theme.DefaultTheme()})
	text.Segments[len(text.Segments)-1].(*TextSegment).Text = "after"
	text.Refresh()
	fresh := made("after")
	assert.Equal(t, fresh.rows(), text.rows())
	assert.Equal(t, fresh.MinSize(), text.MinSize())
}
