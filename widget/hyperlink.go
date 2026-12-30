package widget

import (
	"image/color"
	"net/url"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

var (
	_ event.Focusable         = (*Hyperlink)(nil)
	_ event.Activatable       = (*Hyperlink)(nil)
	_ core.Widget             = (*Hyperlink)(nil)
	_ core.Accessible         = (*Hyperlink)(nil)
	_ core.AccessibleActioner = (*Hyperlink)(nil)
)

// Hyperlink widget is a text component with appropriate padding and layout.
// When clicked, the default web browser should open with a URL
type Hyperlink struct {
	BaseWidget
	pressTarget
	text       string
	url        *url.URL
	alignment  bellui.TextAlign
	wrapping   bellui.TextWrap
	textStyle  bellui.TextStyle
	truncation bellui.TextTruncation
	sizeName   bellui.ThemeSizeName
	colorName  bellui.ThemeColorName // empty for the primary colour
	fontSource bellui.Resource       // nil for the theme's font

	onTapped        func() // nil to open url
	tappedListeners listen.List[func()]

	textSize         geo.Size // updated in syncSegments
	focused, hovered bool
	provider         RichText
}

// NewHyperlink creates a new hyperlink widget with the set text content
func NewHyperlink(text string, url *url.URL) *Hyperlink {
	return NewHyperlinkWithStyle(text, url, bellui.TextAlignLeading, bellui.TextStyle{})
}

// NewHyperlinkWithStyle creates a new hyperlink widget with the set text content
func NewHyperlinkWithStyle(text string, url *url.URL, alignment bellui.TextAlign, style bellui.TextStyle) *Hyperlink {
	hl := &Hyperlink{
		text:      text,
		url:       url,
		alignment: alignment,
		textStyle: style,
	}
	hl.ExtendBaseWidget(hl)
	return hl
}

// AccessibleRole returns [core.RoleLink].
func (hl *Hyperlink) AccessibleRole() core.AccessibleRole { return core.RoleLink }

// AccessibleLabel returns the hyperlink text.
func (hl *Hyperlink) AccessibleLabel() string { return hl.text }

// AccessibleActions returns the "press" action.
func (hl *Hyperlink) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionPress, Description: "Open the link"}}
}

// PerformAccessibleAction does what a tap does.
func (hl *Hyperlink) PerformAccessibleAction(name string) {
	if name == core.ActionPress {
		widget.TapPress(&hl.pressTarget, nil)
		hl.fireTapped()
	}
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (hl *Hyperlink) CreateRenderer() core.WidgetRenderer {
	hl.ExtendBaseWidget(hl)
	hl.provider.ExtendBaseWidget(&hl.provider)
	hl.syncSegments()

	th := hl.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	focus := canvas.NewRectangle(color.Transparent)
	focus.SetStrokeColor(th.Color(theme.ColorNamePrimary, v))
	focus.SetStrokeWidth(2)
	focus.Hide()
	under := canvas.NewRectangle(th.Color(theme.ColorNamePrimary, v))
	under.Hide()
	ripple := widget.AttachPress(&hl.pressTarget, hl.pressShape)
	return &hyperlinkRenderer{hl: hl, objects: []core.CanvasObject{ripple, &hl.provider, focus, under}, focus: focus, under: under}
}

// Cursor returns the cursor type of this widget
func (hl *Hyperlink) Cursor() desktop.Cursor {
	if hl.hovered {
		return desktop.PointerCursor
	}
	return desktop.DefaultCursor
}

// FocusGained is a hook called by the focus handling logic after this object gained the focus.
func (hl *Hyperlink) FocusGained() {
	hl.focused = true
	hl.BaseWidget.Refresh()
}

// FocusLost is a hook called by the focus handling logic after this object lost the focus.
func (hl *Hyperlink) FocusLost() {
	hl.focused = false
	hl.BaseWidget.Refresh()
}

// HoverIn is a hook that is called if the pointer enters the element.
func (hl *Hyperlink) HoverIn(e *event.HoverEvent) {
	hl.HoverMoved(e)
}

// HoverMoved is a hook that is called if the pointer moved over the element.
func (hl *Hyperlink) HoverMoved(e *event.HoverEvent) {
	oldHovered := hl.hovered
	hl.hovered = hl.isPosOverText(e.Position)
	if hl.hovered != oldHovered {
		hl.BaseWidget.Refresh()
	}
}

// HoverOut is a hook that is called if the pointer leaves the element.
func (hl *Hyperlink) HoverOut() {
	widget.CancelPress(&hl.pressTarget)
	changed := hl.hovered
	hl.hovered = false
	if changed {
		hl.BaseWidget.Refresh()
	}
}

func (hl *Hyperlink) focusWidth() float32 {
	th := hl.Theme()

	innerPad := th.Size(theme.SizeNameInnerPadding)
	return geo.Min(hl.Size().Width, hl.textSize.Width+innerPad+th.Size(theme.SizeNamePadding)*2) - innerPad
}

func (hl *Hyperlink) focusXPos() float32 {
	innerPad := hl.Theme().Size(theme.SizeNameInnerPadding)

	// Resolve as the text's row does so the focus box tracks the text edge:
	// against the UI's direction, or the text's own for text that takes it
	// from its letters (#1721).
	switch hl.provider.rowResolveAlign(0, hl.alignment) {
	case bellui.TextAlignLeading:
		return innerPad / 2
	case bellui.TextAlignCenter:
		return (hl.Size().Width - hl.focusWidth()) / 2
	case bellui.TextAlignTrailing:
		return (hl.Size().Width - hl.focusWidth()) - innerPad/2
	default:
		return 0 // unreached
	}
}

func (hl *Hyperlink) isPosOverText(pos geo.Position) bool {
	th := hl.Theme()
	innerPad := th.Size(theme.SizeNameInnerPadding)
	pad := th.Size(theme.SizeNamePadding)
	lineCount := geo.Max(1, float32(len(hl.provider.rowBounds)))

	xpos := hl.focusXPos()
	return pos.X >= xpos && pos.X <= xpos+hl.focusWidth() &&
		pos.Y >= innerPad/2 && pos.Y <= hl.textSize.Height*lineCount+pad*2+innerPad/2
}

// MinSize returns the smallest size this widget can shrink to
func (hl *Hyperlink) MinSize() geo.Size {
	hl.ExtendBaseWidget(hl)
	return hl.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (hl *Hyperlink) HeightForWidth(width float32) float32 {
	hl.ExtendBaseWidget(hl)
	return hl.BaseWidget.HeightForWidth(width)
}

// Resize sets a new size for the hyperlink.
// Note this should not be used if the widget is being managed by a Layout within a Container.
func (hl *Hyperlink) Resize(size geo.Size) {
	hl.BaseWidget.Resize(size)

	if len(hl.provider.segments) == 0 {
		return // Not initialized yet.
	}
	hl.provider.Resize(size)
}

// Tapped is called when a pointer tapped event is captured and triggers any change handler
func (hl *Hyperlink) Tapped(e *event.PointEvent) {
	if len(hl.provider.segments) != 0 && !hl.isPosOverText(e.Position) {
		return // tapped outside text area
	}
	widget.TapPress(&hl.pressTarget, e)
	hl.fireTapped()
}

// TouchDown shows the pressed state for a touch on the link's text (#1091).
func (hl *Hyperlink) TouchDown(ev *mobile.TouchEvent) {
	if hl.isPosOverText(ev.Position) {
		hl.pressTarget.TouchDown(ev)
	}
}

// MouseDown shows the pressed state for a press on the link's text.
func (hl *Hyperlink) MouseDown(ev *desktop.MouseEvent) {
	if hl.isPosOverText(ev.Position) {
		hl.pressTarget.MouseDown(ev)
	}
}

// pressShape is the box the focus ring draws round the text, in the link's
// colour.
func (hl *Hyperlink) pressShape() (widget.PressShape, bool) {
	r, ok := cache.Renderer(hl.super()).(*hyperlinkRenderer)
	if !ok {
		return widget.PressShape{}, false
	}
	th := hl.Theme()
	return widget.PressShape{
		Pos:          r.focus.Position(),
		Size:         r.focus.Size(),
		CornerRadius: th.Size(theme.SizeNameSelectionRadius),
		Content:      th.Color(hl.linkColorName(), bellui.CurrentApp().Settings().ThemeVariant()),
	}, true
}

// TypedRune is a hook called by the input handling logic on text input events if this object is focused.
func (hl *Hyperlink) TypedRune(rune) {
}

// TypedKey is a hook called by the input handling logic on key events if this object is focused.
func (hl *Hyperlink) TypedKey(ev *event.KeyEvent) {
	if ev.Name == event.KeySpace {
		widget.TapPress(&hl.pressTarget, nil)
		hl.fireTapped()
	}
}

// ActivatedByKey reports that Space activates the link, so the driver fires the
// keyboard-activation signal in parity with a pointer tap (pre-rebrand tracker #700).
func (hl *Hyperlink) ActivatedByKey(ev *event.KeyEvent) bool {
	return ev.Name == event.KeySpace
}

func (hl *Hyperlink) openURL() {
	url := hl.url

	if url != nil {
		err := bellui.OpenURL(url)
		if err != nil {
			bellui.LogError("Failed to open url", err)
		}
	}
}

func (hl *Hyperlink) syncSegments() {
	th := hl.Theme()

	hl.provider.wrapping = hl.wrapping
	hl.provider.truncation = hl.truncation

	if len(hl.provider.segments) == 0 {
		hl.provider.scroll = widget.ScrollNone
		hl.provider.segments = []RichTextSegment{
			&TextSegment{
				Style: RichTextStyle{
					Alignment:  hl.alignment,
					ColorName:  hl.linkColorName(),
					Inline:     true,
					TextStyle:  hl.textStyle,
					FontSource: hl.fontSource,
				},
				Text: hl.text,
			},
		}
	} else {
		segment := hl.provider.segments[0].(*TextSegment)
		oldText, oldStyle := segment.Text, segment.Style
		defer func() { hl.provider.segmentEdited(segment, oldText, oldStyle) }()
		segment.Style.Alignment = hl.alignment
		segment.Style.ColorName = hl.linkColorName()
		segment.Style.TextStyle = hl.textStyle
		segment.Style.FontSource = hl.fontSource
		segment.Text = hl.text
	}

	sizeName := hl.sizeName
	if sizeName == "" {
		sizeName = theme.SizeNameText
	}
	hl.provider.segments[0].(*TextSegment).Style.SizeName = sizeName
	hl.textSize, _ = bellui.MeasureTextFull(hl.text, th.Size(sizeName), hl.textStyle, hl.fontSource)
}

// linkColorName is the theme color used for the link text, hover underline and
// focus ring — the explicit colour name when set, else the theme's
// primary color (the historical default).
func (hl *Hyperlink) linkColorName() bellui.ThemeColorName {
	if hl.colorName != "" {
		return hl.colorName
	}
	return theme.ColorNamePrimary
}

var _ core.WidgetRenderer = (*hyperlinkRenderer)(nil)

type hyperlinkRenderer struct {
	hl    *Hyperlink
	focus *canvas.Rectangle
	under *canvas.Rectangle

	objects []core.CanvasObject
}

func (r *hyperlinkRenderer) Destroy() {
}

func (r *hyperlinkRenderer) Layout(s geo.Size) {
	th := r.hl.Theme()
	textSize := r.hl.textSize
	innerPad := th.Size(theme.SizeNameInnerPadding)
	w := r.hl.focusWidth()
	xposFocus := r.hl.focusXPos()

	xposUnderline := xposFocus + innerPad/2
	lineCount := float32(len(r.hl.provider.rowBounds))

	r.hl.provider.Resize(s)
	r.focus.Move(geo.NewPos(xposFocus, innerPad/2))
	r.focus.Resize(geo.NewSize(w, textSize.Height*lineCount+innerPad))
	r.under.Move(geo.NewPos(xposUnderline, textSize.Height*lineCount+th.Size(theme.SizeNamePadding)*2))
	r.under.Resize(geo.NewSize(w-innerPad, 1))
}

func (r *hyperlinkRenderer) MinSize() geo.Size {
	return r.hl.provider.MinSize()
}

func (r *hyperlinkRenderer) HeightForWidth(width float32) float32 {
	return r.hl.provider.HeightForWidth(width)
}

func (r *hyperlinkRenderer) Objects() []core.CanvasObject {
	return r.objects
}

func (r *hyperlinkRenderer) Refresh() {
	r.hl.syncSegments()
	r.hl.provider.Refresh()
	r.Layout(r.hl.Size()) // the line and the focus ring are as wide as the text
	th := r.hl.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	linkColor := th.Color(r.hl.linkColorName(), v)
	r.focus.SetStrokeColor(linkColor)
	widget.ShowIf(r.focus, r.hl.focused)
	r.focus.Refresh()
	r.under.SetFillColor(linkColor)
	widget.ShowIf(r.under, r.hl.hovered)
	r.under.Refresh()
}
