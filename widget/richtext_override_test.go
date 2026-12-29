package widget_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// largeText is the app's theme with another text size.
type largeText struct{ bellui.Theme }

func (l largeText) Size(n bellui.ThemeSizeName) float32 {
	if n == theme.SizeNameText {
		return 30
	}
	return l.Theme.Size(n)
}

// A text inside a theme override is measured at the override's text size from
// the first question on, inside a paragraph and a list too.
func TestRichText_SizeInAThemeOverride(t *testing.T) {
	test.NewTempApp(t)
	large := largeText{theme.Current()}
	text := func() widget.RichTextSegment { return &widget.TextSegment{Text: "some words"} }
	for _, tc := range []struct {
		name string
		make func() *widget.RichText
	}{
		{"text", func() *widget.RichText { return widget.NewRichText(text()) }},
		{"paragraph", func() *widget.RichText {
			return widget.NewRichText(&widget.ParagraphSegment{Texts: []widget.RichTextSegment{text()}})
		}},
		{"list", func() *widget.RichText {
			return widget.NewRichText(&widget.ListSegment{Items: []widget.RichTextSegment{text(), text()}})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			small := tc.make().MinSize()

			asked, wrapped := tc.make(), tc.make()
			wrapped.SetWrapping(bellui.TextWrapWord)
			w := test.NewTempWindow(t, container.NewThemeOverride(container.NewWithoutLayout(asked, wrapped), large))
			first, height := asked.MinSize(), wrapped.HeightForWidth(500)
			assert.Greater(t, first.Width, small.Width*1.5)

			for range 2 {
				w.Content().Refresh()
				assert.Equal(t, first, asked.MinSize(), "another answer after a refresh")
				assert.Equal(t, height, wrapped.HeightForWidth(500))
			}
			wrapped.Resize(geo.NewSize(500, height))
			assert.Equal(t, height, wrapped.MinSize().Height)
		})
	}
}
