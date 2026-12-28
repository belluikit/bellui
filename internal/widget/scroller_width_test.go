package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
)

// areaObject is as tall as it needs to be to cover an area, as text is.
type areaObject struct {
	canvas.Rectangle
	area  float32
	asked []float32
}

func (o *areaObject) HeightForWidth(width float32) float32 {
	o.asked = append(o.asked, width)
	return o.area / width
}

// Content beside a reserved bar has the height it needs there, whatever size it
// had before, and is last asked about the width it gets (#2161).
func TestScroll_ReserveBarSpace_HeightForWidth(t *testing.T) {
	if bellui.CurrentDevice().IsMobile() {
		t.Skip("the bar lies over the content there")
	}
	for name, tc := range map[string]struct {
		height float32 // of the content at the full width
		bar    bool
		asks   int
	}{
		"fits":          {height: 90, asks: 1},
		"fits just so":  {height: 100, asks: 1},
		"a little tall": {height: 101, bar: true, asks: 2},
		"tall":          {height: 1000, bar: true, asks: 2},
	} {
		for before, size := range map[string]geo.Size{"new": {}, "short": geo.NewSize(200, 50), "long": geo.NewSize(200, 5000)} {
			t.Run(name+"/"+before, func(t *testing.T) {
				content := &areaObject{area: tc.height * 200}
				s := NewVScroll(content)
				s.ReserveBarSpace = true
				s.Resize(geo.NewSize(200, 100))
				content.Resize(size)
				content.asked = nil

				r := s.CreateRenderer().(*scrollContainerRenderer)
				r.Layout(geo.NewSize(200, 100))
				width := float32(200)
				if tc.bar {
					width -= r.vertArea.MinSize().Width
				}
				assert.Equal(t, geo.NewSize(width, geo.Max(100, tc.height*200/width)), content.Size())
				assert.Equal(t, 200-width, r.barStrip)
				assert.Equal(t, width, content.asked[len(content.asked)-1])
				if before == "new" {
					assert.Len(t, content.asked, tc.asks)
				}
			})
		}
	}
}
