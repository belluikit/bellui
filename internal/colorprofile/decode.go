package colorprofile

import (
	"bytes"
	"image"
	"sync"

	"github.com/belluikit/bellui"
)

// Decode decodes an encoded image with image.Decode, so with the formats the
// program registers, and converts it to sRGB from the colour profile it
// declares. An image that declares no profile, or sRGB, is returned as
// decoded. One whose profile Bellui does not convert or cannot read is
// returned as decoded too, and the reason is logged once per kind.
//
// Every image Bellui decodes to draw goes through here: canvas.Image, images
// read from the clipboard, and window icons (#802, #813).
func Decode(data []byte) (image.Image, error) {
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

var logged sync.Map // error text -> struct{}

func logOnce(err error) {
	if _, seen := logged.LoadOrStore(err.Error(), struct{}{}); !seen {
		bellui.LogError("Image colour profile not applied, drawing the image as sRGB", err)
	}
}
