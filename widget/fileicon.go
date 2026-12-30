package widget

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/repository/mime"
	"github.com/belluikit/bellui/v2/internal/same"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/storage"
	"github.com/belluikit/bellui/v2/theme"
)

const (
	ratioDown     = 0.45
	ratioTextSize = 0.22
)

// FileIcon is an adaption of widget.Icon for showing files and folders
//
// Since: 1.0
type FileIcon struct {
	BaseWidget

	uri bellui.URI
	// listable is uri as a folder, once isDir found that it is one, so that
	// storage isn't asked again.
	listable bellui.ListableURI

	resource  bellui.Resource
	extension string

	// mimeURI and mimeType are the last type looked up, and for which URI.
	// MimeType may read the file or ask a server, and every Refresh would
	// do it again for the same URI (#1817).
	mimeURI, mimeType string
}

// NewFileIcon takes a filepath and creates an icon with an overlaid label using the detected mimetype and extension
//
// Since: 1.0
func NewFileIcon(uri bellui.URI) *FileIcon {
	i := &FileIcon{uri: uri}
	i.ExtendBaseWidget(i)
	return i
}

// URI is the file or folder the icon is for.
//
// Since: 2.0
func (i *FileIcon) URI() bellui.URI {
	own.Check()
	return i.uri
}

// SetURI changes the URI and makes the icon reflect a different file. When the
// file itself changed and the URI didn't, call Refresh.
func (i *FileIcon) SetURI(uri bellui.URI) {
	own.Check()
	if same.Value(i.uri, uri) {
		return
	}
	i.uri, i.listable = uri, nil
	i.stateChanged(tree.Paint)
}

// sync finds the icon and the extension for the URI.
func (i *FileIcon) sync() {
	if i.uri == nil {
		i.resource = i.Theme().Icon(theme.IconNameFile)
		i.extension = ""
		return
	}
	i.resource = i.lookupIcon(i.uri)
	i.extension = trimmedExtension(i.uri)
}

// MinSize returns the size that this widget should not shrink below
func (i *FileIcon) MinSize() geo.Size {
	i.ExtendBaseWidget(i)
	return i.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (i *FileIcon) HeightForWidth(width float32) float32 {
	i.ExtendBaseWidget(i)
	return i.BaseWidget.HeightForWidth(width)
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (i *FileIcon) CreateRenderer() core.WidgetRenderer {
	i.ExtendBaseWidget(i)
	th := i.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	i.sync()

	s := &fileIconRenderer{file: i}
	s.img = canvas.NewImageFromResource(s.file.resource)
	s.img.SetFillMode(canvas.ImageFillContain)
	s.ext = canvas.NewText(s.file.extension, th.Color(theme.ColorNameOnSurface, v))
	s.ext.SetAlignment(bellui.TextAlignCenter)

	s.SetObjects([]core.CanvasObject{s.img, s.ext})

	return s
}

func (i *FileIcon) lookupIcon(uri bellui.URI) bellui.Resource {
	if icon, ok := uri.(bellui.URIWithIcon); ok {
		return icon.Icon()
	}
	if i.isDir(uri) {
		return theme.FolderIcon()
	}

	th := i.Theme()
	if key := uri.String(); key != i.mimeURI {
		i.mimeURI, i.mimeType = key, uri.MimeType()
	}
	mainMimeType, _ := mime.Split(i.mimeType)
	switch mainMimeType {
	case "application":
		return th.Icon(theme.IconNameFileApplication)
	case "audio":
		return th.Icon(theme.IconNameFileAudio)
	case "image":
		return th.Icon(theme.IconNameFileImage)
	case "text":
		return th.Icon(theme.IconNameFileText)
	case "video":
		return th.Icon(theme.IconNameFileVideo)
	default:
		return th.Icon(theme.IconNameFile)
	}
}

func (i *FileIcon) isDir(uri bellui.URI) bool {
	if _, ok := uri.(bellui.ListableURI); ok || i.listable != nil {
		return true
	}

	listable, err := storage.ListerForURI(uri)
	if err != nil {
		return false
	}

	i.listable = listable
	return true
}

type fileIconRenderer struct {
	widget.BaseRenderer

	file *FileIcon

	ext *canvas.Text
	img *canvas.Image
}

func (s *fileIconRenderer) MinSize() geo.Size {
	th := s.file.Theme()
	return geo.NewSquareSize(th.Size(theme.SizeNameInlineIcon))
}

func (s *fileIconRenderer) Layout(size geo.Size) {
	isize := geo.Min(size.Width, size.Height)

	xoff := float32(0)
	yoff := (size.Height - isize) / 2

	if size.Width > size.Height {
		xoff = (size.Width - isize) / 2
	}
	yoff += isize * ratioDown

	oldSize := s.ext.TextSize()
	s.ext.SetTextSize(float32(int(isize * ratioTextSize)))
	s.ext.Resize(geo.NewSize(isize, s.ext.MinSize().Height))
	s.ext.Move(geo.NewPos(xoff, yoff))
	if oldSize != s.ext.TextSize() {
		s.ext.Refresh()
	}

	s.img.Resize(size)
}

func (s *fileIconRenderer) Refresh() {
	th := s.file.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	s.file.sync()

	s.ext.SetColor(th.Color(theme.ColorNameOnSurface, v))

	if !sameResource(s.img.Resource(), s.file.resource) {
		s.img.SetResource(s.file.resource)
		s.img.Refresh()
	}
	if s.ext.Text() != s.file.extension {
		s.ext.SetText(s.file.extension)
		s.ext.Refresh()
	}

	canvas.Refresh(s.file.super())
}

func trimmedExtension(uri bellui.URI) string {
	ext := uri.Extension()
	if len(ext) > 5 {
		ext = ext[:5]
	}
	return ext
}
