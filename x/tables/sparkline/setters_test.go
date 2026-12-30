package sparkline

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
)

// Each setter, called on a sparkline that is on screen, makes it look as one that had
// the value from the start, with no Refresh. The same value again draws nothing.
func TestSparkline_Setters(t *testing.T) {
	test.NewTempApp(t)
	data := []float64{1, 5, 2, 4}
	looks := New(Line, nil).Opts()
	looks.Padding, looks.DomainMax = 6, new(9.0)
	for _, tt := range []struct {
		name string
		set  func(*Sparkline)
		got  func(*Sparkline) any
		want any
	}{
		{"ChartType", func(s *Sparkline) { s.SetChartType(Column) }, func(s *Sparkline) any { return s.ChartType() }, Column},
		{"Data", func(s *Sparkline) { s.SetData([]float64{3, 1}) }, func(s *Sparkline) any { return s.Data() }, []float64{3, 1}},
		{"Opts", func(s *Sparkline) { s.SetOpts(looks) }, func(s *Sparkline) any { return s.Opts() }, looks},
		{"Highlight", func(s *Sparkline) { s.SetHighlight(2) }, func(s *Sparkline) any { return s.Opts().HighlightIndex }, 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			show := func(s *Sparkline) func() image.Image {
				w := test.NewTempWindow(t, s)
				w.Resize(geo.NewSize(120, 60))
				return func() image.Image { test.Frame(w.Canvas()); return w.Canvas().Capture() }
			}
			fresh := NewLine(data)
			tt.set(fresh)
			want := show(fresh)()
			s := NewLine(data)
			picture := show(s)
			before := picture()
			tt.set(s)
			assert.Equal(t, tt.want, tt.got(s))
			after := picture()
			assert.Equal(t, want, after)
			assert.NotEqual(t, before, after, "the case proves nothing: nothing changed")

			assert.False(t, s.dirty)
			tt.set(s)
			assert.False(t, s.dirty, "the same value again draws")
		})
	}
}

// The values and the limits are the sparkline's own.
func TestSparkline_Copies(t *testing.T) {
	test.NewTempApp(t)
	data, limit := []float64{1, 2}, 5.0
	s := NewLine(data, func(o *Options) { o.DomainMin, o.DomainMax = &limit, &limit })
	data[0], limit = 7, 8
	s.Data()[1] = 9
	*s.Opts().DomainMin = 9
	assert.Equal(t, []float64{1, 2}, s.Data())
	assert.Equal(t, []float64{5, 5}, []float64{*s.Opts().DomainMin, *s.Opts().DomainMax})
	s.SetData(data)
	assert.Equal(t, data, s.Data(), "a list changed in place is another one")
	data[0] = 11
	assert.NotEqual(t, data, s.Data())
}
