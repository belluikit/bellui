package widget

import (
	"image/color"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/same"
	internaltheme "github.com/belluikit/bellui/v2/internal/theme"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

// CardStyle determines the visual variant of a card per MD3 spec.
type CardStyle int

const (
	// CardStyleElevated uses shadow + surface fill (default).
	CardStyleElevated CardStyle = iota
	// CardStyleFilled uses SurfaceContainerHighest fill, no shadow.
	CardStyleFilled
	// CardStyleOutlined uses surface fill with border, no shadow.
	CardStyleOutlined
)

// Card widget groups title, subtitle with content and a header image
//
// Since: 1.0
type Card struct {
	BaseWidget
	title, subtitle string
	image           *canvas.Image
	content         core.CanvasObject
	style           CardStyle
}

var _ core.Accessible = (*Card)(nil)

// AccessibleRole returns [core.RoleCard].
func (c *Card) AccessibleRole() core.AccessibleRole { return core.RoleCard }

// AccessibleLabel returns the card title.
func (c *Card) AccessibleLabel() string { return c.title }

// NewCard creates a new card widget with the specified title, subtitle and content (all optional).
//
// Since: 1.0
func NewCard(title, subtitle string, content core.CanvasObject) *Card {
	card := &Card{
		title:    title,
		subtitle: subtitle,
		content:  content,
	}

	card.ExtendBaseWidget(card)
	return card
}

// Title is the main title of the card.
//
// Since: 2.0
func (c *Card) Title() string {
	own.Check()
	return c.title
}

// SetTitle updates the main title for this card.
//
// Since: 2.0
func (c *Card) SetTitle(title string) {
	own.Check()
	if c.title == title {
		return
	}
	c.title = title
	c.stateChanged(tree.Layout)
}

// Subtitle is the secondary title of the card.
//
// Since: 2.0
func (c *Card) Subtitle() string {
	own.Check()
	return c.subtitle
}

// SetSubtitle updates the secondary title for this card.
//
// Since: 2.0
func (c *Card) SetSubtitle(subtitle string) {
	own.Check()
	if c.subtitle == subtitle {
		return
	}
	c.subtitle = subtitle
	c.stateChanged(tree.Layout)
}

// Image is the image above the title, or nil if there is none.
//
// Since: 2.0
func (c *Card) Image() *canvas.Image {
	own.Check()
	return c.image
}

// SetImage changes the image displayed above the title for this card.
//
// Since: 2.0
func (c *Card) SetImage(img *canvas.Image) {
	own.Check()
	if c.image == img {
		return
	}
	c.image = img
	c.stateChanged(tree.Layout)
}

// Content is the body of the card, or nil if there is none.
//
// Since: 2.0
func (c *Card) Content() core.CanvasObject {
	own.Check()
	return c.content
}

// SetContent changes the body of this card to have the specified content.
//
// Since: 2.0
func (c *Card) SetContent(content core.CanvasObject) {
	own.Check()
	if same.Value(c.content, content) {
		return
	}
	c.content = content
	c.stateChanged(tree.Layout)
}

// Style is the MD3 visual variant of the card.
//
// Since: 2.0
func (c *Card) Style() CardStyle {
	own.Check()
	return c.style
}

// SetStyle sets the MD3 visual variant: elevated, filled or outlined.
//
// Since: 2.0
func (c *Card) SetStyle(style CardStyle) {
	own.Check()
	if c.style == style {
		return
	}
	c.style = style
	c.stateChanged(tree.Layout)
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (c *Card) CreateRenderer() core.WidgetRenderer {
	c.ExtendBaseWidget(c)
	th := c.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	header := canvas.NewText(c.title, th.Color(theme.ColorNameForeground, v))
	// MD3 Title Medium: a card's title should not compete with the page's (#494).
	header.SetTextStyle(theme.TypographyTitleMedium)
	subHeader := canvas.NewText(c.subtitle, header.Color())

	// Always create the background rect; show/hide based on render style.
	bg := canvas.NewRectangle(color.Transparent)
	bg.Hide()

	objects := []core.CanvasObject{bg, header, subHeader}
	if c.image != nil {
		objects = append(objects, c.image)
	}
	if c.content != nil {
		objects = append(objects, c.content)
	}
	r := &cardRenderer{
		ShadowingRenderer: widget.NewShadowingRenderer(objects, c.elevation()),
		header:            header,
		subHeader:         subHeader,
		bg:                bg,
		card:              c,
	}
	r.applyTheme()
	return r
}

// MinSize returns the size that this widget should not shrink below
func (c *Card) MinSize() geo.Size {
	c.ExtendBaseWidget(c)
	return c.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (c *Card) HeightForWidth(width float32) float32 {
	c.ExtendBaseWidget(c)
	return c.BaseWidget.HeightForWidth(width)
}

// elevation is the level of the shadow under the card. Only an elevated card has
// one.
func (c *Card) elevation() widget.ElevationLevel {
	if c.style == CardStyleFilled || c.style == CardStyleOutlined {
		return widget.BaseLevel
	}
	return widget.CardLevel
}

type cardRenderer struct {
	*widget.ShadowingRenderer

	header, subHeader *canvas.Text
	bg                *canvas.Rectangle // non-nil for modern render style

	card *Card
}

// RoundedClipCornerRadius implements the rounded clipping interface.
// Card content is clipped to the card's rounded corners.
func (c *cardRenderer) RoundedClipCornerRadius() float32 {
	if c.bg != nil {
		return c.bg.CornerRadius()
	}
	return 0
}

const (
	cardMediaHeight = 128
)

// Layout the components of the card container.
func (c *cardRenderer) Layout(size geo.Size) {
	padding := c.card.Theme().Size(theme.SizeNamePadding)
	pos := geo.NewSquareOffsetPos(padding / 2)
	size = size.Subtract(geo.NewSquareSize(padding))
	c.LayoutShadow(size, pos)

	if c.bg != nil {
		c.bg.Move(pos)
		c.bg.Resize(size)
	}

	if c.card.image != nil {
		c.card.image.Move(pos)
		c.card.image.Resize(geo.NewSize(size.Width, cardMediaHeight))
		pos.Y += cardMediaHeight
	}

	if c.card.title != "" || c.card.subtitle != "" {
		titlePad := padding * 2
		size.Width -= titlePad * 2
		pos.X += titlePad
		pos.Y += titlePad

		if c.card.title != "" {
			height := c.header.MinSize().Height
			c.header.Move(pos)
			c.header.Resize(geo.NewSize(size.Width, height))
			pos.Y += height + padding
		}

		if c.card.subtitle != "" {
			height := c.subHeader.MinSize().Height
			c.subHeader.Move(pos)
			c.subHeader.Resize(geo.NewSize(size.Width, height))
			pos.Y += height + padding
		}

		size.Width = size.Width + titlePad*2
		pos.X = pos.X - titlePad
		pos.Y += titlePad
	}

	// The content lines up with the title, as MD3's card padding has it (#494).
	contentPad := padding * 2
	size.Width -= contentPad * 2
	pos.X += contentPad
	if c.card.content != nil {
		height := size.Height - padding*2 - (pos.Y - padding/2) // adjust for content and initial offset
		if c.card.title != "" || c.card.subtitle != "" {
			height += padding
			pos.Y -= padding
		}
		c.card.content.Move(pos.Add(geo.NewPos(0, padding)))
		c.card.content.Resize(geo.NewSize(size.Width, height))
	}
}

// MinSize calculates the minimum size of a card.
// This is based on the contained text, image and content.
func (c *cardRenderer) MinSize() geo.Size {
	return c.sizeFor(core.CanvasObject.MinSize)
}

func (c *cardRenderer) HeightForWidth(width float32) float32 {
	inner := width - c.card.Theme().Size(theme.SizeNamePadding)*5 // as Layout gives the content
	return c.sizeFor(func(content core.CanvasObject) geo.Size {
		return geo.NewSize(0, content.HeightForWidth(inner))
	}).Height
}

// sizeFor is the smallest size for a content of the size that content answers.
func (c *cardRenderer) sizeFor(content func(core.CanvasObject) geo.Size) geo.Size {
	hasHeader := c.card.title != ""
	hasSubHeader := c.card.subtitle != ""
	hasImage := c.card.image != nil
	hasContent := c.card.content != nil

	padding := c.card.Theme().Size(theme.SizeNamePadding)
	if !hasHeader && !hasSubHeader && !hasContent { // just image, or nothing
		if c.card.image == nil {
			return geo.NewSize(padding, padding) // empty, just space for border
		}
		return geo.NewSize(c.card.image.MinSize().Width+padding, cardMediaHeight+padding)
	}

	min := geo.NewSize(padding, padding)
	if hasImage {
		min = geo.NewSize(min.Width, min.Height+cardMediaHeight)
	}

	if hasHeader || hasSubHeader {
		titlePad := padding * 2
		min = min.Add(geo.NewSize(0, titlePad*2))
		if hasHeader {
			headerMin := c.header.MinSize()
			min = geo.NewSize(geo.Max(min.Width, headerMin.Width+titlePad*2+padding),
				min.Height+headerMin.Height)
			if hasSubHeader {
				min.Height += padding
			}
		}
		if hasSubHeader {
			subHeaderMin := c.subHeader.MinSize()
			min = geo.NewSize(geo.Max(min.Width, subHeaderMin.Width+titlePad*2+padding),
				min.Height+subHeaderMin.Height)
		}
	}

	if hasContent {
		contentMin := content(c.card.content)
		min = geo.NewSize(geo.Max(min.Width, contentMin.Width+padding*5),
			min.Height+contentMin.Height+padding*2)
	}

	return min
}

func (c *cardRenderer) Refresh() {
	c.header.SetText(c.card.title)
	c.header.Refresh()
	c.subHeader.SetText(c.card.subtitle)
	c.subHeader.Refresh()

	objects := []core.CanvasObject{c.bg, c.header, c.subHeader}
	if c.card.image != nil {
		objects = append(objects, c.card.image)
	}
	if c.card.content != nil {
		objects = append(objects, c.card.content)
	}
	c.ShadowingRenderer.SetLevel(c.card.elevation())
	c.ShadowingRenderer.SetObjects(objects)

	c.applyTheme()
	c.Layout(c.card.Size())
	c.ShadowingRenderer.RefreshShadow()
	canvas.Refresh(c.card.super())
}

// applyTheme updates this card to match the current theme
func (c *cardRenderer) applyTheme() {
	th := c.card.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	style := internaltheme.RenderStyleForWidget(c.card)

	if c.bg != nil {
		radius := th.Size(theme.SizeNameCardRadius)
		c.bg.SetCornerRadius(radius)

		switch c.card.style {
		case CardStyleFilled:
			c.bg.SetFillColor(th.Color(theme.ColorNameSurfaceContainerHighest, v))
			c.bg.SetStrokeWidth(0)
			c.bg.SetStrokeColor(color.Transparent)
			c.bg.Show()
			c.bg.Refresh()
		case CardStyleOutlined:
			c.bg.SetFillColor(th.Color(theme.ColorNameSurface, v))
			c.bg.SetStrokeWidth(1)
			c.bg.SetStrokeColor(th.Color(theme.ColorNameOutlineVariant, v))
			c.bg.Show()
			c.bg.Refresh()
		default: // CardStyleElevated
			if style == internaltheme.RenderStyleModern {
				c.bg.SetFillColor(th.Color(theme.ColorNameCardBackground, v))
				c.bg.SetStrokeWidth(1)
				c.bg.SetStrokeColor(th.Color(theme.ColorNameSeparator, v))
				c.bg.Show()
				c.bg.Refresh()
			} else {
				// The shadow is filled, so without a surface over it the
				// card's interior shows the shadow itself.
				c.bg.SetFillColor(th.Color(theme.ColorNameSurface, v))
				c.bg.SetStrokeWidth(0)
				c.bg.SetStrokeColor(color.Transparent)
				c.bg.Show()
				c.bg.Refresh()
			}
		}
	}
	if c.header != nil {
		c.header.SetTextSize(th.Size(theme.SizeNameTitleMedium))
		c.header.SetColor(th.Color(theme.ColorNameForeground, v))
	}
	if c.subHeader != nil {
		c.subHeader.SetTextSize(th.Size(theme.SizeNameText))
		c.subHeader.SetColor(th.Color(theme.ColorNameForeground, v))
	}
	if c.card.content != nil {
		c.card.content.Refresh()
	}
}
