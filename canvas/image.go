package canvas

import (
	"bytes"
	"errors"
	"image"
	_ "image/jpeg" // avoid users having to import when using image widget
	_ "image/png"  // avoid the same for PNG images
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/colorprofile"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/same"
	"github.com/belluikit/bellui/v2/internal/scale"
	"github.com/belluikit/bellui/v2/internal/svg"
	"github.com/belluikit/bellui/v2/storage"
)

// ImageFill defines the different type of ways an image can stretch to fill its space.
type ImageFill int

const (
	// ImageFillStretch will scale the image to match the Size() values.
	// This is the default and does not maintain aspect ratio.
	ImageFillStretch ImageFill = iota
	// ImageFillContain makes the image fit within the object Size(),
	// centrally and maintaining aspect ratio.
	// There may be transparent sections top and bottom or left and right.
	ImageFillContain // (Fit)
	// ImageFillOriginal ensures that the container grows to the pixel dimensions
	// required to fit the original image. The aspect of the image will be maintained so,
	// as with ImageFillContain there may be transparent areas around the image.
	// Note that the minSize may be smaller than the image dimensions if scale > 1.
	ImageFillOriginal

	// ImageFillCover maintains the image aspect ratio whilst filling the space.
	// The image content will be centered on the available space meaning that an equal amount of top and bottom
	// or left and right will be clipped if the output aspect ratio does not match the source image.
	// Since: 1.0
	ImageFillCover
)

// ImageScale defines the different scaling filters used to scaling images
type ImageScale int32

const (
	// ImageScaleSmooth will scale the image using ApproxBiLinear filter (or GL equivalent)
	ImageScaleSmooth ImageScale = iota
	// ImageScalePixels will scale the image using NearestNeighbor filter (or GL equivalent)
	ImageScalePixels
	// ImageScaleFastest will scale the image using hardware GPU if available
	//
	// Since: 1.0
	ImageScaleFastest
)

// Declare conformity with CanvasObject interface
var _ core.CanvasObject = (*Image)(nil)

// Image describes a drawable image area that can render in a Bellui canvas
// The image may be a vector or a bitmap representation, it will fill the area.
// The fill mode can be changed with [Image.SetFillMode].
type Image struct {
	baseObject

	aspect float32
	icon   *svg.Decoder
	// iconFile and iconRes are the source icon was parsed from: while file
	// and resource still name it, a resize draws from icon without reading
	// and parsing the source again (#1183).
	iconFile       string
	iconRes        bellui.Resource
	isSVG          bool
	previousRender bool // did we successfully draw before? if so a nil content will need a reset
	// svgDeferred is set when Refresh put off rasterizing the SVG because the
	// image was not on screen: it is rasterized when first drawn (#1137).
	svgDeferred bool
	// sawSource is set once Refresh has run with a file or resource. A source
	// set without a Refresh after it, as the setters do,
	// is loaded when the image is first drawn instead (#1298).
	sawSource bool

	// The picture comes from one of these three. With a file or a resource, image
	// holds the pixels read from it once they are, see Image.
	file     string
	resource bellui.Resource
	image    image.Image

	pixels image.Point // the size of the picture itself, once aspect is known
	// original is the minimum size ImageFillOriginal set, so that it goes with it.
	original geo.Size

	translucency float64
	fillMode     ImageFill
	scaleMode    ImageScale
	cornerRadius float32
}

// Alpha is a convenience function that returns the alpha value for an image
// based on its translucency. The result is 1.0 - [Image.Translucency].
func (i *Image) Alpha() float64 {
	return 1.0 - i.translucency
}

// Aspect will return the original content aspect after it was last refreshed.
//
// Since: 1.0
func (i *Image) Aspect() float32 {
	own.Check()
	if i.aspect == 0 {
		i.Refresh()
	}
	return i.aspect
}

// Hide will set this image to not be visible
func (i *Image) Hide() {
	i.baseObject.Hide()

	repaint(i)
}

// MinSize returns the specified minimum size, if set, or {1, 1} otherwise.
func (i *Image) MinSize() geo.Size {
	own.Check()
	// Only while the aspect is unknown: a file or resource image is decoded
	// only once it has a size, so a hidden one keeps a nil Image, and
	// refreshing it here would reopen its file on every call (#1062).
	if i.hasSource() {
		if i.aspect == 0 {
			i.Refresh()
		}
	} else if i.image != nil && i.fillMode == ImageFillOriginal && i.min == i.original {
		i.pixels = i.image.Bounds().Size()
		i.fitOriginal()
	}
	return i.baseObject.MinSize()
}

// HeightForWidth is the height of MinSize, at every width.
//
// Since: 2.0
func (i *Image) HeightForWidth(float32) float32 { return i.MinSize().Height }

// WidthForHeight is the width at which the image fills height in its own shape,
// for one that keeps the shape ([ImageFillContain]) and was given no size with
// SetMinSize: see [core.WidthForHeighter]. Any other image asks for no width.
//
// Since: 2.0
func (i *Image) WidthForHeight(height float32) float32 {
	own.Check()
	sized := !i.min.IsZero()
	if sized || i.fillMode != ImageFillContain {
		return 0
	}
	if img := i.image; img != nil && i.file == "" && i.resource == nil {
		if s := img.Bounds().Size(); s.Y > 0 {
			return height * float32(s.X) / float32(s.Y)
		}
		return 0
	}
	i.MinSize() // reads the source, if that was not done yet
	a := i.aspect
	if !(a > 0) || math.IsInf(float64(a), 0) {
		return 0
	}
	return height * a
}

// Move the image object to a new position, relative to its parent top, left corner.
func (i *Image) Move(pos geo.Position) {
	if i.Position() == pos {
		return
	}

	i.baseObject.Move(pos)

	repaint(i)
}

// Refresh causes this image to be redrawn with its configured state.
func (i *Image) Refresh() {
	own.Check()
	if i.load() {
		Refresh(i)
	}
}

// load reads the image's source into Image at its current size, and reports
// whether the canvas should be told to draw it again.
func (i *Image) load() bool {
	file := i.file
	res := i.resource
	img := i.image
	if file != "" || res != nil {
		i.sawSource = true
	}

	rc, err := i.updateReader(file, res)
	if err != nil {
		bellui.LogError("Failed to load image", err)
		return false
	}
	if rc != nil {
		rcMem := rc
		defer rcMem.Close()
	}

	if file != "" || res != nil || img != nil {
		r, err := i.updateAspectAndMinSize(rc)
		if err != nil {
			bellui.LogError("Failed to load image", err)
			return false
		}
		// A streaming resource can open to no reader at all; keep rc nil
		// then, so the check below sees it. A NopCloser around nil is not
		// nil, and decoding it panicked (#1888).
		rc = nil
		if r != nil {
			rc = io.NopCloser(r)
		}
		if i.isSVG {
			i.iconFile, i.iconRes = file, res
		} else {
			i.icon, i.iconFile, i.iconRes = nil, "", nil
		}
	} else {
		if i.previousRender {
			i.previousRender = false
			return true
		}
		return false
	}

	if file != "" || res != nil {
		size := i.Size()
		width := size.Width
		height := size.Height

		if width == 0 || height == 0 {
			return false
		}

		if i.isSVG {
			if !i.drawSVG(width, height) {
				return false
			}
		} else {
			if rc == nil {
				return false
			}

			decoded, err := decodeImage(rc)
			if err != nil {
				bellui.LogError("Failed to render image", err)
				return false
			}
			i.image = decoded
		}
	}

	i.previousRender = true
	return true
}

// Resize on an image will scale the content or reposition it according to FillMode.
// It will normally cause a Refresh to ensure the pixels are recalculated.
func (i *Image) Resize(s geo.Size) {
	if s == i.Size() {
		return
	}
	i.baseObject.Resize(s)
	// Refresh can return without telling the canvas, when there is nothing to
	// draw or it fails to: tell it here, as Move and Hide do (#599).
	defer repaint(i)
	// An undecoded image falls through to decode at its new size: MinSize
	// no longer refreshes one once its aspect is known (#1062).
	if i.fillMode == ImageFillOriginal && i.Size().Height > 2 && i.image != nil { // we can just ask for a GPU redraw to align
		redraw(i)
		return
	}

	if i.isSVG && i.parsedSVGCurrent() {
		i.redrawSVG() // rasterise the parsed SVG at the new size (#1183)
	} else if i.isSVG || i.image == nil {
		i.Refresh() // we need to rasterise at the new size
	} else {
		// The decoded pixels stay, but this frees the texture: the painter
		// builds a new one at the new size, scaling the pixels on the CPU.
		redraw(i)
	}
}

// NewImageFromFile creates a new image from a local file.
// Images returned from this method will scale to fit the canvas object.
// The method for scaling can be set with [Image.SetFillMode].
func NewImageFromFile(file string) *Image {
	return &Image{file: file}
}

// NewImageFromURI creates a new image from named resource.
// File URIs will read the file path and other schemes will download the data into a resource.
// HTTP and HTTPs URIs will use the GET method by default to request the resource.
// Images returned from this method will scale to fit the canvas object.
// The method for scaling can be set with [Image.SetFillMode].
//
// Since: 1.0
func NewImageFromURI(uri bellui.URI) *Image {
	if uri.Scheme() == "file" && len(uri.String()) > 7 {
		return NewImageFromFile(uri.Path())
	}

	var read io.ReadCloser

	read, err := storage.Reader(uri) // attempt unknown / http file type
	if err != nil {
		bellui.LogError("Failed to open image URI", err)
		return &Image{}
	}

	defer read.Close()
	return NewImageFromReader(read, filepath.Base(uri.String()))
}

// NewImageFromReader creates a new image from a data stream.
// The name parameter is required to uniquely identify this image (for caching etc.).
// If the image in this io.Reader is an SVG, the name should end ".svg".
// Images returned from this method will scale to fit the canvas object.
// The method for scaling can be set with [Image.SetFillMode].
//
// Since: 1.0
func NewImageFromReader(read io.Reader, name string) *Image {
	data, err := io.ReadAll(read)
	if err != nil {
		bellui.LogError("Unable to read image data", err)
		return nil
	}

	res := &bellui.StaticResource{
		StaticName:    name,
		StaticContent: data,
	}

	return NewImageFromResource(res)
}

// NewImageFromResource creates a new image by loading the specified resource.
// Images returned from this method will scale to fit the canvas object.
// The method for scaling can be set with [Image.SetFillMode].
func NewImageFromResource(res bellui.Resource) *Image {
	return &Image{resource: res}
}

// NewImageFromImage returns a new Image instance that is rendered from the Go
// image.Image passed in.
// Images returned from this method will scale to fit the canvas object.
// The method for scaling can be set with [Image.SetFillMode].
func NewImageFromImage(img image.Image) *Image {
	return &Image{image: img}
}

func (i *Image) name() string {
	if i.resource != nil {
		return i.resource.Name()
	} else if i.file != "" {
		return i.file
	}
	return ""
}

func (i *Image) updateReader(file string, res bellui.Resource) (io.ReadCloser, error) {
	i.isSVG = false
	if res != nil {
		resSVG := svg.IsResourceSVG(res)
		i.isSVG = resSVG

		// For non-SVG streaming resources, use Open() to avoid loading
		// all bytes into memory. SVGs need Content() for colorization.
		if sr, ok := res.(bellui.StreamingResource); ok && !resSVG {
			return sr.Open()
		}

		content := res.Content()
		if r, ok := res.(bellui.ThemedResource); resSVG && ok {
			th := cache.WidgetTheme(i)
			if th != nil {
				col := th.Color(r.ThemeColorName(), bellui.CurrentApp().Settings().ThemeVariant())
				var err error
				content, err = svg.Colorize(content, col)
				if err != nil {
					bellui.LogError("", err)
				}
			}
		}
		return io.NopCloser(bytes.NewReader(content)), nil
	} else if file != "" {
		fd, err := os.Open(file)
		if err != nil {
			return nil, err
		}
		i.isSVG = svg.IsFileSVG(file)
		return fd, nil
	}
	return nil, nil
}

func (i *Image) updateAspectAndMinSize(reader io.Reader) (io.Reader, error) {
	var pixWidth, pixHeight int

	if reader != nil {
		r, width, height, aspect, err := i.imageDetailsFromReader(reader)
		if err != nil {
			return nil, err
		}
		reader = r
		i.aspect = aspect
		pixWidth, pixHeight = width, height
	} else if i.image != nil {
		original := i.image.Bounds().Size()
		i.aspect = float32(original.X) / float32(original.Y)
		pixWidth, pixHeight = original.X, original.Y
	} else {
		return nil, errors.New("no matching image source")
	}

	i.pixels = image.Pt(pixWidth, pixHeight)
	if i.fillMode == ImageFillOriginal {
		i.fitOriginal()
	}
	return reader, nil
}

func (i *Image) imageDetailsFromReader(source io.Reader) (reader io.Reader, width, height int, aspect float32, err error) {
	if source == nil {
		return nil, 0, 0, 0, errors.New("no matching reading reader")
	}

	if i.isSVG {
		icon, err := svg.NewDecoder(source)
		if err != nil {
			return nil, 0, 0, 0, err
		}
		i.icon = icon
		config := icon.Config()
		width, height = config.Width, config.Height
		aspect = config.Aspect
	} else {
		var buf bytes.Buffer
		tee := io.TeeReader(source, &buf)
		reader = io.MultiReader(&buf, source)

		config, _, err := image.DecodeConfig(tee)
		if err != nil {
			return nil, 0, 0, 0, err
		}
		width, height = config.Width, config.Height
		aspect = float32(width) / float32(height)
	}
	return reader, width, height, aspect, err
}

// drawSVG rasterizes the parsed SVG at width by height into Image, and
// reports whether it did. An SVG out of sight, under a hidden container or
// before the first frame that draws it, is rasterized when it is drawn
// instead: rasterizing costs every pixel of it, on the main goroutine, at
// every size it is laid out at (#1137).
func (i *Image) drawSVG(width, height float32) bool {
	if !bellui.IsOnScreen(i) {
		i.svgDeferred = true
		Refresh(i)
		return false
	}
	i.svgDeferred = false
	tex, err := i.renderSVG(width, height)
	if err != nil {
		bellui.LogError("Failed to render SVG", err)
		return false
	}
	i.image = tex
	return true
}

// parsedSVGCurrent reports whether the parsed SVG was read from the source
// File and Resource still name. Only a Resource of a comparable type can be
// matched; any other is read again.
func (i *Image) parsedSVGCurrent() bool {
	if i.icon == nil || i.file != i.iconFile {
		return false
	}
	if i.resource == nil || i.iconRes == nil {
		return i.resource == nil && i.iconRes == nil
	}
	if !reflect.TypeOf(i.resource).Comparable() || !reflect.TypeOf(i.iconRes).Comparable() {
		return false
	}
	return i.resource == i.iconRes
}

// redrawSVG rasterizes the parsed SVG at the image's size, as Refresh does
// without reading and parsing the source again: an SVG resized on every
// frame, as a WheelPicker scales its items, did both every frame (#1183).
func (i *Image) redrawSVG() {
	size := i.Size()
	if size.Width == 0 || size.Height == 0 {
		return
	}
	if !i.drawSVG(size.Width, size.Height) {
		return
	}
	i.previousRender = true
	Refresh(i)
}

func (i *Image) renderSVG(width, height float32) (image.Image, error) {
	c := bellui.CurrentApp().Driver().CanvasForObject(i)
	screenWidth, screenHeight := int(width), int(height)
	if c != nil {
		// We want real output pixel count not just the screen coordinate space (i.e. macOS Retina)
		screenWidth, screenHeight = c.PixelCoordinateForPosition(geo.Position{X: width, Y: height})
	} else { // no canvas info, assume HiDPI
		screenWidth *= 2
		screenHeight *= 2
	}

	tex := cache.GetSvg(i.name(), i, screenWidth, screenHeight)
	if tex != nil {
		return tex, nil
	}

	tex, err := i.icon.Draw(screenWidth, screenHeight)
	if err != nil {
		return nil, err
	}
	cache.SetSvg(i.name(), i, tex, screenWidth, screenHeight)
	return tex, nil
}

func init() {
	cache.RenderDeferredImage = renderDeferredImage
}

// renderDeferredImage draws what an Image put off, now that a painter draws
// it: the SVG its Refresh did not rasterize while it was out of sight
// (#1137), or a File or Resource set with no Refresh after it (#1298). A
// widget that sized an image before giving it a Resource, and set the
// Resource last, had an image nothing ever drew. The canvas is not told:
// the painter reads the pixels straight after this.
func renderDeferredImage(o core.CanvasObject) {
	i, ok := o.(*Image)
	if !ok {
		return
	}
	unseen := !i.sawSource && (i.file != "" || i.resource != nil)
	if unseen {
		// An SVG the painter is asked to draw while bellui reckons it out of
		// sight, as a capture of an object off any canvas, is deferred by
		// load and rasterized just below.
		i.load()
	}
	deferred := i.svgDeferred
	i.svgDeferred = false
	size := i.Size()
	if !deferred || size.Width == 0 || size.Height == 0 {
		return
	}
	tex, err := i.renderSVG(size.Width, size.Height)
	if err != nil {
		bellui.LogError("Failed to render SVG", err)
		return
	}
	i.image = tex
	i.previousRender = true
}

// decodeImage decodes an encoded image and converts it to sRGB from the colour
// profile it declares, so a Display P3 or Adobe RGB photo is drawn in its own
// colours rather than as if it were sRGB (#802, #813). colorprofile.Decode
// says which images are drawn as decoded.
func decodeImage(r io.Reader) (image.Image, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return colorprofile.Decode(data)
}

// File is the file the picture is read from, or "".
//
// Since: 2.0
func (i *Image) File() string {
	own.Check()
	return i.file
}

// SetFile makes the picture that of a file, in place of the one there was from
// any source. It is read when the image is next measured or drawn. "" takes the
// picture away if it came from a file.
//
// For a file with other contents than before call [Image.Refresh].
//
// Since: 2.0
func (i *Image) SetFile(file string) {
	own.Check()
	if i.file != file {
		i.setSource(file, nil, nil)
	}
}

// Resource is the resource the picture is read from, or nil.
//
// Since: 2.0
func (i *Image) Resource() bellui.Resource {
	own.Check()
	return i.resource
}

// SetResource makes the picture that of a resource, in place of the one there was
// from any source. It is read when the image is next measured or drawn. Nil takes
// the picture away if it came from a resource.
//
// Since: 2.0
func (i *Image) SetResource(resource bellui.Resource) {
	own.Check()
	if !same.Value(i.resource, resource) {
		i.setSource("", resource, nil)
	}
}

// Image is the picture that is drawn. For a file or a resource it is what was
// read from it, and nil until then: an SVG is made into pixels only once it is
// on the screen.
//
// Since: 2.0
func (i *Image) Image() image.Image {
	own.Check()
	return i.image
}

// SetImage makes img the picture, in place of the one there was from any source.
// Nil takes the picture away if it was set here, and not one from a file or a
// resource.
//
// For an img whose pixels have changed call [Image.Refresh].
//
// Since: 2.0
func (i *Image) SetImage(img image.Image) {
	own.Check()
	if img == nil && i.hasSource() || !i.hasSource() && same.Value(i.image, img) {
		return
	}
	i.setSource("", nil, img)
}

func (i *Image) hasSource() bool { return i.file != "" || i.resource != nil }

// setSource leaves nothing of the picture before. It reads nothing, since the
// image may be out of sight, or get another picture before the next frame.
func (i *Image) setSource(file string, resource bellui.Resource, img image.Image) {
	i.file, i.resource, i.image = file, resource, img
	i.icon, i.iconFile, i.iconRes, i.isSVG = nil, "", nil, false
	i.aspect, i.sawSource, i.svgDeferred = 0, false, false
	i.dropOriginal()
	changed(&i.node, i)
}

// fitOriginal makes the minimum size that of the picture itself.
func (i *Image) fitOriginal() {
	i.original = scale.ToBelluiSize(i, i.pixels.X, i.pixels.Y)
	i.SetMinSize(i.original)
}

// dropOriginal takes back the minimum size of fitOriginal, unless there has been
// another one since.
func (i *Image) dropOriginal() {
	if i.min == i.original {
		i.SetMinSize(geo.Size{})
	}
	i.original = geo.Size{}
}

// Translucency is how much of what is under the image shows through, from 0 to 1.
//
// Since: 2.0
func (i *Image) Translucency() float64 {
	own.Check()
	return i.translucency
}

// SetTranslucency changes [Image.Translucency] and draws the shape again.
//
// Since: 2.0
func (i *Image) SetTranslucency(translucency float64) {
	own.Check()
	if i.translucency == translucency {
		return
	}
	i.translucency = translucency
	changed(&i.node, i)
}

// FillMode is how the picture fills the image when their shapes differ.
//
// Since: 2.0
func (i *Image) FillMode() ImageFill {
	own.Check()
	return i.fillMode
}

// SetFillMode changes [Image.FillMode] and draws the shape again.
//
// Since: 2.0
func (i *Image) SetFillMode(mode ImageFill) {
	own.Check()
	if i.fillMode == mode {
		return
	}
	i.fillMode = mode
	i.dropOriginal()
	if mode == ImageFillOriginal && i.aspect != 0 {
		i.fitOriginal() // else MinSize does, once it has read the picture
	}
	changed(&i.node, i)
}

// ScaleMode is how a picture of another size than the image is scaled.
//
// Since: 2.0
func (i *Image) ScaleMode() ImageScale {
	own.Check()
	return i.scaleMode
}

// SetScaleMode changes [Image.ScaleMode] and draws the shape again.
//
// Since: 2.0
func (i *Image) SetScaleMode(mode ImageScale) {
	own.Check()
	if i.scaleMode == mode {
		return
	}
	i.scaleMode = mode
	changed(&i.node, i)
}

// CornerRadius is the radius of the corners of the picture.
//
// Since: 2.0
func (i *Image) CornerRadius() float32 {
	own.Check()
	return i.cornerRadius
}

// SetCornerRadius changes [Image.CornerRadius] and draws the shape again.
//
// Since: 2.0
func (i *Image) SetCornerRadius(radius float32) {
	own.Check()
	if i.cornerRadius == radius {
		return
	}
	i.cornerRadius = radius
	changed(&i.node, i)
}
