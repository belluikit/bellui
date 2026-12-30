package colorprofile

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"sync"

	"github.com/belluikit/bellui/v2"
)

// Decode decodes an encoded image with image.Decode, so with the formats the
// program registers, and converts it to sRGB from the colour profile it
// declares. An image that declares no profile, or sRGB, is returned as
// decoded. One whose profile Bellui does not convert or cannot read is
// returned as decoded too, and the reason is logged once per kind.
//
// Every image Bellui decodes to draw goes through here: canvas.Image, images
// read from the clipboard, and window icons (#802, #813).
//
// An image that declares more than MaxDecodePixels pixels is refused with
// ErrImageTooLarge before it is decoded (#1816).
func Decode(data []byte) (image.Image, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if px := int64(cfg.Width) * int64(cfg.Height); px > MaxDecodePixels {
		return nil, fmt.Errorf("%w: %dx%d is %d pixels, over %d", ErrImageTooLarge, cfg.Width, cfg.Height, px, MaxDecodePixels)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	p, ok, perr := FromImageFile(data)
	if perr != nil {
		logOnce(perr)
	}
	if !ok {
		return img, nil
	}
	return ToSRGB(img, p), nil
}

// MaxDecodePixels is the most pixels Decode decodes: 2^28, a 16384x16384
// image, which is 1 GiB as 8-bit RGBA. image.Decode allocates the whole image
// from the dimensions the file declares, so without a cap a few dozen bytes of
// untrusted PNG declaring 20000x20000 allocated 1.5 GB before failing (#1816).
// The cap is above the largest phone and camera photos (200 megapixels).
const MaxDecodePixels = 1 << 28

// ErrImageTooLarge is returned by Decode for an image that declares more than
// MaxDecodePixels pixels.
var ErrImageTooLarge = errors.New("image too large to decode")

var logged sync.Map // error text -> struct{}

func logOnce(err error) {
	if _, seen := logged.LoadOrStore(err.Error(), struct{}{}); !seen {
		bellui.LogError("Image colour profile not applied, drawing the image as sRGB", err)
	}
}
