package canvas_test

import (
	"image"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
)

// nilStream is a StreamingResource whose Open hands back no reader and no
// error.
type nilStream struct{}

func (nilStream) Name() string                 { return "nil.png" }
func (nilStream) Content() []byte              { return nil }
func (nilStream) Open() (io.ReadCloser, error) { return nil, nil }

// An image whose streaming resource opens to nothing draws nothing; it must
// not decode from a reader that is not there (#1888: the guard for this
// compared a wrapper that is never nil).
func TestImage_StreamingResourceWithNoReader(t *testing.T) {
	test.NewTempApp(t)
	img := canvas.NewImageFromResource(nilStream{})
	img.SetImage(image.NewRGBA(image.Rect(0, 0, 4, 4)))
	img.Resize(geo.NewSize(10, 10))

	assert.NotPanics(t, img.Refresh)
}
