package widget_test

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// A button's corners follow its height from the first frame, and not from its
// first refresh, which a pointer over it causes (#2199).
func TestButton_CornersFollowHeight(t *testing.T) {
	test.NewTempApp(t)
	smallest := theme.Size(theme.SizeNameButtonMinHeight)
	for name, style := range map[string]widget.ButtonStyle{
		"filled": widget.ButtonStyleFilled, "outlined": widget.ButtonStyleOutlined, "elevated": widget.ButtonStyleElevated,
	} {
		t.Run(name, func(t *testing.T) {
			b := bellui.With(widget.NewButton("Go", nil), func(b *widget.Button) { b.SetStyle(style) })
			w := test.NewTempWindow(t, b)
			for _, height := range []float32{smallest + 50, smallest + 20, smallest, smallest + 30} {
				w.Resize(geo.NewSize(200, height))
				before := w.Canvas().Capture().(*image.NRGBA)
				b.Refresh()
				after := w.Canvas().Capture().(*image.NRGBA)
				assert.Equal(t, before.Pix, after.Pix, "%v tall", height)
			}
		})
	}
}
