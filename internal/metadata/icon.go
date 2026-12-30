package metadata

import (
	"bytes"
	"image/png"
	"strconv"

	"github.com/nfnt/resize"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/internal/colorprofile"
)

// ScaleIcon returns the icon data scaled down to size pixels square, or data
// itself when it is no larger. A scaled icon is converted to sRGB first from
// the colour profile it declares, since the PNG it is written to carries none
// (#813).
func ScaleIcon(data bellui.Resource, size int) bellui.Resource {
	img, err := colorprofile.Decode(data.Content())
	if err != nil {
		bellui.LogError("Failed to decode app icon", err)
		return data
	}

	if img.Bounds().Dx() <= size {
		return data
	}

	sized := resize.Resize(uint(size), uint(size), img, resize.Lanczos3)
	smallData := &bytes.Buffer{}
	err = png.Encode(smallData, sized)
	if err != nil {
		bellui.LogError("Failed to encode smaller app icon", err)
		return data
	}

	name := data.Name()
	nameLen := len(name)
	suffix := "-" + strconv.Itoa(size) + ".png"
	if nameLen <= 4 || name[nameLen-4] != '.' {
		name = "appicon" + suffix
	} else {
		name = name[:nameLen-4] + suffix
	}
	return bellui.NewStaticResource(name, smallData.Bytes())
}
