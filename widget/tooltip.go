package widget

import (
	"sync"
	"time"

	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
)

const tooltipDelay = 500 * time.Millisecond

var (
	_ core.Widget     = (*Tooltip)(nil)
	_ event.Hoverable = (*Tooltip)(nil)
	_ event.Tappable  = (*Tooltip)(nil)
	_ core.Accessible = (*Tooltip)(nil)
)

// AccessibleRole returns [core.RoleTooltip].
func (t *Tooltip) AccessibleRole() core.AccessibleRole { return core.RoleTooltip }

// AccessibleLabel returns the tooltip text.
func (t *Tooltip) AccessibleLabel() string { return t.text }

var _ core.ToolTipable = (*Tooltip)(nil)

// ToolTip returns the tooltip text, so the driver-level tooltip path (pre-rebrand tracker #800)
// shows this wrapper's text on the glfw desktop driver where the internal
// hover-catcher overlay never receives hover events.
func (t *Tooltip) ToolTip() string { return t.text }

// newToolTipBubble builds the tooltip bubble content: a rounded background rect
// filled with the foreground colour and inverted (background-coloured) caption
// text, padded by the theme padding. Shared by the overlay-based [Tooltip] and
// the driver-level tooltip controller.
func newToolTipBubble(th bellui.Theme, v bellui.ThemeVariant, text string) core.CanvasObject {
	bg := canvas.NewRectangle(th.Color(theme.ColorNameForeground, v))
	bg.CornerRadius = th.Size(theme.SizeNameInputRadius)

	// RichText gives multiline support with an explicit inverted colour.
	fg := NewRichText(&TextSegment{
		Text: text,
		Style: RichTextStyle{
			ColorName: theme.ColorNameBackground,
			SizeName:  theme.SizeNameCaptionText,
		},
	})

	pad := th.Size(theme.SizeNamePadding)
	return bellui.NewContainer(&tooltipContentLayout{padding: pad}, bg, fg)
}

// Tooltip wraps any CanvasObject and shows hover text after a short delay.
// It works by placing a transparent hover-intercepting overlay on top of the
// content, ensuring the tooltip receives hover events even when the content
// widget (e.g. Button) handles hover internally.
//
// Since: 1.0
type Tooltip struct {
	BaseWidget

	content core.CanvasObject
	text    string

	mu        sync.Mutex
	tip       *tooltipOverlay
	tipCanvas core.Canvas
	showTimer *time.Timer
	overlay   *hoverOverlay
}

// NewTooltip creates a new tooltip wrapper around the given content.
//
// Since: 1.0
func NewTooltip(content core.CanvasObject, text string) *Tooltip {
	t := &Tooltip{content: content, text: text}
	t.overlay = newHoverOverlay(t)
	t.ExtendBaseWidget(t)
	return t
}

// Content is the wrapped object.
//
// Since: 2.0
func (t *Tooltip) Content() core.CanvasObject {
	own.Check()
	return t.content
}

// SetContent sets the wrapped object.
//
// Since: 2.0
func (t *Tooltip) SetContent(content core.CanvasObject) {
	own.Check()
	if sameObject(t.content, content) {
		return
	}
	t.content = content
	t.stateChanged(tree.Layout)
}

// Text is the tooltip text.
//
// Since: 2.0
func (t *Tooltip) Text() string {
	own.Check()
	return t.text
}

// SetText sets the tooltip text. A tooltip that is showing changes with it, and
// goes when the text is empty.
//
// Since: 2.0
func (t *Tooltip) SetText(text string) {
	own.Check()
	if t.text == text {
		return
	}
	t.text = text

	t.mu.Lock()
	showing := t.tip != nil
	t.mu.Unlock()
	if showing {
		t.hidePopUp()
		t.showPopUp()
	}
}

// CreateRenderer returns the renderer for this tooltip.
func (t *Tooltip) CreateRenderer() core.WidgetRenderer {
	t.ExtendBaseWidget(t)
	if t.overlay == nil {
		t.overlay = newHoverOverlay(t)
	}
	return &tooltipRenderer{tooltip: t}
}

// Tapped delegates to the wrapped content and hides any visible tooltip.
func (t *Tooltip) Tapped(e *event.PointEvent) {
	t.cancelTimer()
	t.hidePopUp()

	if tappable, ok := t.content.(event.Tappable); ok {
		tappable.Tapped(e)
	}
}

// HoverIn is implemented for the Hoverable interface but hover is handled
// by the internal overlay. This is called only for non-widget content.
func (t *Tooltip) HoverIn(e *event.HoverEvent) { t.handleHoverIn(e) }

// HoverMoved is implemented for the [event.Hoverable] interface; pointer
// movement within the content does not affect the tooltip, so it is a no-op.
func (t *Tooltip) HoverMoved(e *event.HoverEvent) {}

// HoverOut is implemented for the [event.Hoverable] interface and cancels any
// pending tooltip and hides a visible one when the pointer leaves the content.
func (t *Tooltip) HoverOut() { t.handleMouseOut() }

// MinSize returns the wrapped content's minimum size.
func (t *Tooltip) MinSize() geo.Size {
	t.ExtendBaseWidget(t)
	return t.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (t *Tooltip) HeightForWidth(width float32) float32 {
	t.ExtendBaseWidget(t)
	return t.BaseWidget.HeightForWidth(width)
}

func (t *Tooltip) handleHoverIn(e *event.HoverEvent) {
	t.startTimer()
}

func (t *Tooltip) handleMouseOut() {
	t.cancelTimer()
	t.hidePopUp()
}

func (t *Tooltip) startTimer() {
	t.cancelTimer()

	t.mu.Lock()
	t.showTimer = time.AfterFunc(tooltipDelay, func() {
		bellui.Do(func() {
			t.showPopUp()
		})
	})
	t.mu.Unlock()
}

func (t *Tooltip) cancelTimer() {
	t.mu.Lock()
	if t.showTimer != nil {
		t.showTimer.Stop()
		t.showTimer = nil
	}
	t.mu.Unlock()
}

func (t *Tooltip) showPopUp() {
	if t.text == "" {
		return
	}
	c := bellui.CurrentApp().Driver().CanvasForObject(t.super())
	if c == nil {
		return
	}

	t.hidePopUp()

	th := t.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	content := newToolTipBubble(th, v, t.text)

	t.mu.Lock()
	t.tip = newTooltipOverlay(content, t.tooltipPos())
	t.tipCanvas = c
	tip := t.tip
	t.mu.Unlock()

	InheritDirection(tip, t.super()) // #749
	c.Overlays().Add(tip)
}

func (t *Tooltip) hidePopUp() {
	t.mu.Lock()
	tip, c := t.tip, t.tipCanvas
	t.tip = nil
	t.tipCanvas = nil
	t.mu.Unlock()

	if tip != nil && c != nil {
		c.Overlays().Remove(tip)
	}
}

// tooltipOverlay is the overlay root that hosts a tooltip's bubble. It
// is an input-pass-through overlay: it contains nothing tappable or
// hoverable, and it reports PassesInputThrough so the driver's
// hit-testing falls through to the UI beneath — a visible tooltip must
// never consume the click aimed at the widget under the pointer.
type tooltipOverlay struct {
	BaseWidget

	content core.CanvasObject
	pos     geo.Position
}

func newTooltipOverlay(content core.CanvasObject, pos geo.Position) *tooltipOverlay {
	o := &tooltipOverlay{content: content, pos: pos}
	o.ExtendBaseWidget(o)
	return o
}

// PassesInputThrough marks this overlay as input-transparent for the
// driver's hit-testing (internal/driver.InputPassThrough).
func (o *tooltipOverlay) PassesInputThrough() bool { return true }

// CreateRenderer places the bubble at its fixed position; the overlay
// root itself spans the canvas but draws nothing.
func (o *tooltipOverlay) CreateRenderer() core.WidgetRenderer {
	o.ExtendBaseWidget(o)
	return &tooltipOverlayRenderer{overlay: o}
}

type tooltipOverlayRenderer struct {
	overlay *tooltipOverlay
}

func (r *tooltipOverlayRenderer) Layout(geo.Size) {
	r.overlay.content.Resize(r.overlay.content.MinSize())
	r.overlay.content.Move(r.overlay.pos)
}

func (r *tooltipOverlayRenderer) MinSize() geo.Size { return geo.Size{} }

func (r *tooltipOverlayRenderer) Objects() []core.CanvasObject {
	return []core.CanvasObject{r.overlay.content}
}

func (r *tooltipOverlayRenderer) Refresh() { canvas.Refresh(r.overlay) }
func (r *tooltipOverlayRenderer) Destroy() {}

func (t *Tooltip) tooltipPos() geo.Position {
	return bellui.AbsolutePositionForPoint(t.super(), geo.NewPos(0, t.Size().Height))
}

// --- hoverOverlay: transparent widget that intercepts hover events ---
// Placed after Content in the renderer's Objects() so the tree walker
// finds it last (deepest match wins), beating any Hoverable inside Content.

type hoverOverlay struct {
	BaseWidget
	tooltip *Tooltip
}

var _ event.Hoverable = (*hoverOverlay)(nil)

func newHoverOverlay(t *Tooltip) *hoverOverlay {
	o := &hoverOverlay{tooltip: t}
	o.ExtendBaseWidget(o)
	return o
}

func (o *hoverOverlay) CreateRenderer() core.WidgetRenderer {
	o.ExtendBaseWidget(o)
	// Fully transparent — no visual
	return NewSimpleRenderer(canvas.NewRectangle(nil))
}

func (o *hoverOverlay) HoverIn(e *event.HoverEvent) {
	o.tooltip.handleHoverIn(e)
}

func (o *hoverOverlay) HoverMoved(_ *event.HoverEvent) {}

func (o *hoverOverlay) HoverOut() {
	o.tooltip.handleMouseOut()
}

func (o *hoverOverlay) Tapped(e *event.PointEvent) {
	// Forward tap to the content underneath
	if tappable, ok := o.tooltip.content.(event.Tappable); ok {
		o.tooltip.cancelTimer()
		o.tooltip.hidePopUp()
		tappable.Tapped(e)
	}
}

// --- tooltipRenderer ---

type tooltipRenderer struct {
	tooltip *Tooltip
}

func (r *tooltipRenderer) Destroy() {
	r.tooltip.cancelTimer()
	r.tooltip.hidePopUp()
}

func (r *tooltipRenderer) Layout(size geo.Size) {
	if r.tooltip.content != nil {
		r.tooltip.content.Resize(size)
		r.tooltip.content.Move(geo.NewPos(0, 0))
	}
	if r.tooltip.overlay != nil {
		r.tooltip.overlay.Resize(size)
		r.tooltip.overlay.Move(geo.NewPos(0, 0))
	}
}

func (r *tooltipRenderer) MinSize() geo.Size {
	if r.tooltip.content != nil {
		return r.tooltip.content.MinSize()
	}
	return geo.NewSize(0, 0)
}

func (r *tooltipRenderer) HeightForWidth(width float32) float32 {
	if r.tooltip.content != nil {
		return r.tooltip.content.HeightForWidth(width)
	}
	return 0
}

func (r *tooltipRenderer) Objects() []core.CanvasObject {
	var objs []core.CanvasObject
	if r.tooltip.content != nil {
		objs = append(objs, r.tooltip.content)
	}
	if r.tooltip.overlay != nil {
		objs = append(objs, r.tooltip.overlay)
	}
	return objs
}

func (r *tooltipRenderer) SetObjects(objs []core.CanvasObject) {}

func (r *tooltipRenderer) Refresh() {
	r.Layout(r.tooltip.Size()) // another content has no place yet
	if r.tooltip.content != nil {
		r.tooltip.content.Refresh()
	}
	canvas.Refresh(r.tooltip.super())
}

// --- tooltipContentLayout: background fills area, text is padded ---

type tooltipContentLayout struct {
	padding float32
}

func (l *tooltipContentLayout) Layout(objects []core.CanvasObject, size geo.Size) {
	for i, o := range objects {
		if i == 0 && len(objects) > 1 {
			// First object is background — fills entire area.
			o.Move(geo.NewPos(0, 0))
			o.Resize(size)
			continue
		}
		// Text (or only) object is padded.
		o.Move(geo.NewPos(l.padding, l.padding))
		o.Resize(geo.NewSize(size.Width-l.padding*2, size.Height-l.padding*2))
	}
}

func (l *tooltipContentLayout) MinSize(objects []core.CanvasObject) geo.Size {
	if len(objects) == 0 {
		return geo.NewSize(0, 0)
	}
	// The last object is always the text.
	textMin := objects[len(objects)-1].MinSize()
	return geo.NewSize(textMin.Width+l.padding*2, textMin.Height+l.padding*2)
}

func (l *tooltipContentLayout) HeightForWidth(objects []core.CanvasObject, width float32) float32 {
	if len(objects) == 0 {
		return 0
	}
	return objects[len(objects)-1].HeightForWidth(width-l.padding*2) + l.padding*2
}
