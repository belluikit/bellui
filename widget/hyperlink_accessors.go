package widget

import (
	"net/url"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
)

// Text is the text of the link.
//
// Since: 2.0
func (hl *Hyperlink) Text() string {
	own.Check()
	return hl.text
}

// SetText sets the text of the link.
func (hl *Hyperlink) SetText(text string) {
	own.Check()
	if hl.text == text {
		return
	}
	hl.text = text
	hl.stateChanged(tree.Layout)
}

// URL is what the link opens, or nil. To change it, use [Hyperlink.SetURL].
//
// Since: 2.0
func (hl *Hyperlink) URL() *url.URL {
	own.Check()
	return hl.url
}

// SetURL sets what the link opens. A function set with [Hyperlink.SetOnTapped] is
// called in its place.
func (hl *Hyperlink) SetURL(url *url.URL) {
	own.Check()
	hl.url = url
}

// SetURLFromString sets what the link opens from a string. When that is no valid
// URL it returns the error and the link keeps the one it has.
func (hl *Hyperlink) SetURLFromString(str string) error {
	u, err := url.Parse(str)
	if err != nil {
		return err
	}
	hl.SetURL(u)
	return nil
}

// Alignment is where the text is in a link wider than it.
//
// Since: 2.0
func (hl *Hyperlink) Alignment() bellui.TextAlign {
	own.Check()
	return hl.alignment
}

// SetAlignment sets where the text is in a link wider than it.
//
// Since: 2.0
func (hl *Hyperlink) SetAlignment(alignment bellui.TextAlign) {
	own.Check()
	if hl.alignment == alignment {
		return
	}
	hl.alignment = alignment
	hl.stateChanged(tree.Paint)
}

// Wrapping is how text wider than the link is broken into lines.
//
// Since: 2.0
func (hl *Hyperlink) Wrapping() bellui.TextWrap {
	own.Check()
	return hl.wrapping
}

// SetWrapping sets how text wider than the link is broken into lines.
//
// Since: 2.0
func (hl *Hyperlink) SetWrapping(wrapping bellui.TextWrap) {
	own.Check()
	if hl.wrapping == wrapping {
		return
	}
	hl.wrapping = wrapping
	hl.stateChanged(tree.Layout)
}

// Truncation is how text that doesn't fit is cut off.
//
// Since: 2.0
func (hl *Hyperlink) Truncation() bellui.TextTruncation {
	own.Check()
	return hl.truncation
}

// SetTruncation sets how text that doesn't fit is cut off.
//
// Since: 2.0
func (hl *Hyperlink) SetTruncation(truncation bellui.TextTruncation) {
	own.Check()
	if hl.truncation == truncation {
		return
	}
	hl.truncation = truncation
	hl.stateChanged(tree.Layout)
}

// TextStyle is the style of the text.
//
// Since: 2.0
func (hl *Hyperlink) TextStyle() bellui.TextStyle {
	own.Check()
	return hl.textStyle
}

// SetTextStyle sets the style of the text.
//
// Since: 2.0
func (hl *Hyperlink) SetTextStyle(style bellui.TextStyle) {
	own.Check()
	if hl.textStyle == style {
		return
	}
	hl.textStyle = style
	hl.stateChanged(tree.Layout)
}

// SizeName is the theme's name for the size of the text, or empty for the normal
// size.
//
// Since: 2.0
func (hl *Hyperlink) SizeName() bellui.ThemeSizeName {
	own.Check()
	return hl.sizeName
}

// SetSizeName sets the size of the text by its name in the theme. An empty name is
// the normal size.
//
// Since: 2.0
func (hl *Hyperlink) SetSizeName(name bellui.ThemeSizeName) {
	own.Check()
	if hl.sizeName == name {
		return
	}
	hl.sizeName = name
	hl.stateChanged(tree.Layout)
}

// ColorName is the theme's name for the colour of the link, or empty for the
// primary colour.
//
// Since: 2.0
func (hl *Hyperlink) ColorName() bellui.ThemeColorName {
	own.Check()
	return hl.colorName
}

// SetColorName sets the colour of the text, of the line under it and of the focus
// ring by its name in the theme. An empty name is the primary colour.
//
// Since: 2.0
func (hl *Hyperlink) SetColorName(name bellui.ThemeColorName) {
	own.Check()
	if hl.colorName == name {
		return
	}
	hl.colorName = name
	hl.stateChanged(tree.Paint)
}

// FontSource is the font of the text, or nil for the theme's.
//
// Since: 2.0
func (hl *Hyperlink) FontSource() bellui.Resource {
	own.Check()
	return hl.fontSource
}

// SetFontSource sets the font the text is measured and drawn with. nil is the
// theme's font.
//
// Since: 2.0
func (hl *Hyperlink) SetFontSource(font bellui.Resource) {
	own.Check()
	if sameResource(hl.fontSource, font) {
		return
	}
	hl.fontSource = font
	hl.stateChanged(tree.Layout)
}

// OnTapped is the handler [Hyperlink.SetOnTapped] set, or nil.
//
// Since: 2.0
func (hl *Hyperlink) OnTapped() func() {
	own.Check()
	return hl.onTapped
}

// SetOnTapped sets the one function to call when the link is tapped, in place of
// the one it had and of opening the URL. With nil a tap opens the URL. It belongs
// to whoever makes the widget; other code uses [Hyperlink.AddTappedListener].
//
// Since: 2.0
func (hl *Hyperlink) SetOnTapped(tapped func()) {
	own.Check()
	hl.onTapped = tapped
}

// AddTappedListener adds a function to call when the link is tapped, after the
// handler or the opening of the URL, and after the listeners added before. The URL
// is opened all the same. The function it returns removes it.
//
// Since: 2.0
func (hl *Hyperlink) AddTappedListener(tapped func()) (remove func()) {
	own.Check()
	return hl.tappedListeners.Add(tapped)
}

// fireTapped does what a tap, the space key and an assistive technology's press do.
func (hl *Hyperlink) fireTapped() {
	if hl.onTapped != nil {
		hl.onTapped()
	} else {
		hl.openURL()
	}
	hl.tappedListeners.Each(func(tapped func()) { tapped() })
}
