package widget

import (
	"slices"
	"sync"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/data/binding"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/theme"
)

var (
	_ core.Widget     = (*Label)(nil)
	_ core.Accessible = (*Label)(nil)

	// Label must NOT implement event.Hoverable directly — hover is dispatched
	// to the deepest Hoverable only, and a Hoverable Label would swallow hover
	// from enclosing rows (TreeView, List). The truncation tooltip uses
	// labelHoverOverlay instead, added only when ShowTooltipWhenTruncated is set.
	_ event.Hoverable = (*labelHoverOverlay)(nil)
)

// selectableCanvas is implemented by canvases that support a window-level selectable mode.
type selectableCanvas interface {
	SelectableMode() bellui.SelectableMode
}

// Label widget is a label component with appropriate padding and layout.
type Label struct {
	BaseWidget
	text       string
	alignment  bellui.TextAlign
	wrapping   bellui.TextWrap
	textStyle  bellui.TextStyle
	truncation bellui.TextTruncation
	importance Importance
	sizeName   bellui.ThemeSizeName
	selectable bool

	showTooltipWhenTruncated bool

	provider *RichText
	// synced records that SyncState just synced the segments and refreshed
	// the provider, so the renderer's Refresh that BaseWidget.Refresh runs
	// next need not do it again (#488).
	synced    bool
	binder    basicBinder
	selection *focusSelectable

	tooltipMu      sync.Mutex
	tooltipPopUp   *PopUp
	tooltipTimer   *time.Timer
	tooltipOverlay *labelHoverOverlay
}

// NewLabel creates a new label widget with the set text content
func NewLabel(text string) *Label {
	return NewLabelWithStyle(text, bellui.TextAlignLeading, bellui.TextStyle{})
}

// NewLabelWithData returns a Label widget connected to the specified data source.
//
// Since: 1.0
func NewLabelWithData(data binding.String) *Label {
	label := NewLabel("")
	label.Bind(data)

	return label
}

// NewLabelWithStyle creates a new label widget with the set text content
func NewLabelWithStyle(text string, alignment bellui.TextAlign, style bellui.TextStyle) *Label {
	l := &Label{
		text:      text,
		alignment: alignment,
		textStyle: style,
	}

	l.ExtendBaseWidget(l)
	return l
}

// Text is the text of the label.
//
// Since: 2.0
func (l *Label) Text() string {
	own.Check()
	return l.text
}

// SetText sets the text of the label.
func (l *Label) SetText(text string) {
	own.Check()
	if l.text == text {
		return
	}
	l.text = text
	l.stateChanged(tree.Layout)
}

// Alignment is the alignment of the text.
//
// Since: 2.0
func (l *Label) Alignment() bellui.TextAlign {
	own.Check()
	return l.alignment
}

// SetAlignment sets the alignment of the text.
//
// Since: 2.0
func (l *Label) SetAlignment(alignment bellui.TextAlign) {
	own.Check()
	if l.alignment == alignment {
		return
	}
	l.alignment = alignment
	l.stateChanged(tree.Paint)
}

// Wrapping is how the text wraps.
//
// Since: 2.0
func (l *Label) Wrapping() bellui.TextWrap {
	own.Check()
	return l.wrapping
}

// SetWrapping sets how the text wraps.
//
// Since: 2.0
func (l *Label) SetWrapping(wrapping bellui.TextWrap) {
	own.Check()
	if l.wrapping == wrapping {
		return
	}
	l.wrapping = wrapping
	l.stateChanged(tree.Layout)
}

// TextStyle is the style of the text.
//
// Since: 2.0
func (l *Label) TextStyle() bellui.TextStyle {
	own.Check()
	return l.textStyle
}

// SetTextStyle sets the style of the text.
//
// Since: 2.0
func (l *Label) SetTextStyle(style bellui.TextStyle) {
	own.Check()
	if l.textStyle == style {
		return
	}
	l.textStyle = style
	l.stateChanged(tree.Layout)
}

// Truncation is how text that does not fit is cut.
//
// Since: 2.0
func (l *Label) Truncation() bellui.TextTruncation {
	own.Check()
	return l.truncation
}

// SetTruncation sets how text that does not fit is cut.
//
// Since: 2.0
func (l *Label) SetTruncation(truncation bellui.TextTruncation) {
	own.Check()
	if l.truncation == truncation {
		return
	}
	l.truncation = truncation
	l.stateChanged(tree.Layout)
}

// Importance is how the label is styled, such as a warning or disabled.
//
// Since: 2.0
func (l *Label) Importance() Importance {
	own.Check()
	return l.importance
}

// SetImportance sets how the label is styled, such as a warning or disabled.
// Only the colour changes.
//
// Since: 2.0
func (l *Label) SetImportance(importance Importance) {
	own.Check()
	if l.importance == importance {
		return
	}
	l.importance = importance
	l.stateChanged(tree.Paint)
}

// SizeName is the theme size of the text, or empty for
// [theme.SizeNameText].
//
// Since: 2.0
func (l *Label) SizeName() bellui.ThemeSizeName {
	own.Check()
	return l.sizeName
}

// SetSizeName sets the theme size of the text. An empty name is
// [theme.SizeNameText].
//
// Since: 2.0
func (l *Label) SetSizeName(name bellui.ThemeSizeName) {
	own.Check()
	if l.sizeName == name {
		return
	}
	l.sizeName = name
	l.stateChanged(tree.Layout)
}

// Selectable reports whether the text can be selected and copied.
// The window can decide it instead, see [bellui.SelectableMode].
//
// Since: 2.0
func (l *Label) Selectable() bool {
	own.Check()
	return l.selectable
}

// SetSelectable sets whether the text can be selected and copied.
//
// Since: 2.0
func (l *Label) SetSelectable(selectable bool) {
	own.Check()
	if l.selectable == selectable {
		return
	}
	l.selectable = selectable
	l.stateChanged(tree.Layout)
}

// ShowTooltipWhenTruncated reports whether a hover shows the full text of a
// label that is truncated.
//
// Since: 2.0
func (l *Label) ShowTooltipWhenTruncated() bool {
	own.Check()
	return l.showTooltipWhenTruncated
}

// SetShowTooltipWhenTruncated sets whether a hover shows the full text in a
// tooltip when the label is truncated. It needs a truncation other than
// [bellui.TextTruncateOff].
//
// Since: 2.0
func (l *Label) SetShowTooltipWhenTruncated(show bool) {
	own.Check()
	if l.showTooltipWhenTruncated == show {
		return
	}
	l.showTooltipWhenTruncated = show
	l.stateChanged(tree.Layout)
}

// AccessibleRole returns [core.RoleLabel].
func (l *Label) AccessibleRole() core.AccessibleRole { return core.RoleLabel }

// AccessibleLabel returns the label text.
func (l *Label) AccessibleLabel() string { return l.text }

var _ core.AccessibleTexter = (*Label)(nil)

// AccessibleText returns the label text for assistive technologies (pre-rebrand tracker #556):
// together with the selection offsets below it lets a screen reader read a
// selectable label's content, selection and caret, not just its static value.
func (l *Label) AccessibleText() string { return l.text }

// AccessibleSelection returns the user selection as a half-open rune range;
// when nothing is selected both offsets are the cursor position. Always
// (0, 0) while the label is not selectable.
func (l *Label) AccessibleSelection() (start, end int) {
	if !l.isSelectable() || l.selection == nil {
		return 0, 0
	}
	return l.selection.accessibleSelection()
}

// AccessibleCaret returns the rune offset of the selection cursor.
func (l *Label) AccessibleCaret() int {
	if !l.isSelectable() || l.selection == nil {
		return 0
	}
	return l.selection.accessibleCaret()
}

// SetAccessibleSelection selects [start, end), clamped to the content; equal
// offsets clear the selection. A no-op while the label is not selectable.
// It is safe to call from any goroutine.
func (l *Label) SetAccessibleSelection(start, end int) {
	if !l.isSelectable() || l.selection == nil {
		return
	}
	onMain(func() {
		l.selection.setAccessibleSelection(start, end, l.wrapping)
	})
}

// ReplaceAccessibleSelection is a no-op: labels are not editable.
func (l *Label) ReplaceAccessibleSelection(string) {}

// Bind connects the specified data source to this Label.
// The current value will be displayed and any changes in the data will cause the widget to update.
//
// Since: 1.0
func (l *Label) Bind(data binding.String) {
	l.binder.SetCallback(l.updateFromData) // This could only be done once, maybe in ExtendBaseWidget?
	l.binder.Bind(data)
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (l *Label) CreateRenderer() core.WidgetRenderer {
	l.provider = NewRichTextWithText(l.text)
	l.ExtendBaseWidget(l)
	l.syncSegments()

	l.selection = &focusSelectable{text: l.super()}
	l.selection.ExtendBaseWidget(l.selection)
	keptBy(l.selection, l.super())
	l.selection.focus = l.selection
	l.selection.style = l.textStyle
	l.selection.sizeName = l.sizeName
	l.selection.alignment = l.alignment
	l.selection.theme = l.Theme()
	l.selection.provider = l.provider

	l.tooltipOverlay = nil
	l.syncTooltip()

	return &labelRenderer{l: l}
}

// MinSize returns the size that this label should not shrink below.
func (l *Label) MinSize() geo.Size {
	l.ExtendBaseWidget(l)
	return l.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (l *Label) HeightForWidth(width float32) float32 {
	l.ExtendBaseWidget(l)
	return l.BaseWidget.HeightForWidth(width)
}

// IntrinsicSize reports the size the label wants at unlimited width: its natural
// extent measured as if Wrapping and Truncation were off, plus padding. It
// mirrors [RichText.IntrinsicSize] (the label wraps a RichText) for content
// autosizing: a wrapping or truncating label's [Label.MinSize] reports a width of
// ~0, so use IntrinsicSize to size a container, popover or tooltip to the
// content. When Wrapping and Truncation are off it equals MinSize.
//
// Since: 1.0
func (l *Label) IntrinsicSize() geo.Size {
	l.ExtendBaseWidget(l)
	cache.Renderer(l.super()) // the RichText provider is created lazily on first render
	if l.provider == nil {
		return l.MinSize()
	}
	l.syncSegments() // push the current Text/Wrapping/Truncation/style before measuring
	return l.provider.IntrinsicSize()
}

// FitWidth reports the width the label would like beside other widgets: its
// text on one line, the width of [Label.IntrinsicSize]. A wrapping or
// truncating label's MinSize is one character or an ellipsis wide, so a
// horizontal box gives an unstretched label this width while the row has room,
// and wraps or truncates it only when the row runs out (#1195).
//
// Since: 1.3
func (l *Label) FitWidth() float32 {
	return l.IntrinsicSize().Width
}

// SyncState syncs Label's state to internal rendering state.
// Called automatically by BaseWidget.Refresh() before the renderer refreshes.
func (l *Label) SyncState() {
	if l.provider == nil { // not created until visible
		return
	}
	l.syncSegments()
	l.provider.Refresh()
	l.synced = true
}

// SelectedText returns the text currently selected in this Label.
// If the label is not selectable (considering both the widget property and the
// window-level [SelectableMode]) it will return an empty string.
// If there is no selection it will return the empty string.
//
// Since: 1.0
func (l *Label) SelectedText() string {
	if !l.isSelectable() || l.selection == nil {
		return ""
	}

	return l.selection.SelectedText()
}

// isSelectable returns whether this label should currently be selectable,
// considering both the widget's own Selectable state and the window-level SelectableMode.
func (l *Label) isSelectable() bool {
	if !cache.SelectableModeSet() {
		return l.selectable // every canvas is in the default, per-widget mode
	}
	c := bellui.CurrentApp().Driver().CanvasForObject(l)
	if sc, ok := c.(selectableCanvas); ok {
		switch sc.SelectableMode() {
		case bellui.SelectableAll:
			return true
		case bellui.SelectableNone:
			return false
		}
	}
	return l.selectable
}

// Unbind disconnects any configured data source from this Label.
// The current value will remain at the last value of the data source.
//
// Since: 1.0
func (l *Label) Unbind() {
	l.binder.Unbind()
}

func (l *Label) syncSegments() {
	var color bellui.ThemeColorName
	switch l.importance {
	case LowImportance:
		color = theme.ColorNameDisabled
	case MediumImportance:
		color = theme.ColorNameForeground
	case HighImportance:
		color = theme.ColorNamePrimary
	case DangerImportance:
		color = theme.ColorNameError
	case WarningImportance:
		color = theme.ColorNameWarning
	case SuccessImportance:
		color = theme.ColorNameSuccess
	default:
		color = theme.ColorNameForeground
	}

	sizeName := l.sizeName
	if sizeName == "" {
		sizeName = theme.SizeNameText
	}
	l.provider.wrapping = l.wrapping
	l.provider.truncation = l.truncation
	seg := l.provider.segments[0].(*TextSegment)
	newStyle := RichTextStyle{
		Alignment: l.alignment,
		ColorName: color,
		Inline:    true,
		TextStyle: l.textStyle,
		SizeName:  sizeName,
	}
	if seg.Text != l.text || seg.Style != newStyle {
		l.provider.rowBoundsVersion++ // invalidate row bounds cache after content change
	}
	seg.Style = newStyle
	seg.Text = l.text
}

func (l *Label) updateFromData(data binding.DataItem) {
	if data == nil {
		return
	}
	textSource, ok := data.(binding.String)
	if !ok {
		return
	}
	val, err := textSource.Get()
	if err != nil {
		bellui.LogError("Error getting current data value", err)
		return
	}
	l.SetText(val)
}

// ---------------------------------------------------------------------------
// Hoverable — truncation tooltip
// ---------------------------------------------------------------------------

const labelTooltipDelay = 500 * time.Millisecond

// hoverIn is called via the labelHoverOverlay when the mouse enters the
// label area. If ShowTooltipWhenTruncated is set and the text is currently
// truncated, a tooltip with the full text is shown after a short delay.
//
// Label deliberately does not implement event.Hoverable itself: hover is
// dispatched to the deepest Hoverable only, so a statically Hoverable Label
// would swallow hover events from enclosing rows (TreeView, List) even when
// the tooltip feature is disabled. The overlay is only added to the render
// tree when ShowTooltipWhenTruncated is set.
func (l *Label) hoverIn(_ *event.HoverEvent) {
	if !l.showTooltipWhenTruncated || l.truncation == bellui.TextTruncateOff || l.text == "" {
		return
	}
	if !l.isTruncated() {
		return
	}
	l.startTooltipTimer()
}

// hoverOut is called via the labelHoverOverlay when the mouse leaves the label area.
func (l *Label) hoverOut() {
	l.cancelTooltipTimer()
	l.hideTooltip()
}

// isTruncated returns true if the label's full text is wider than the
// current widget size, meaning the text is being truncated.
func (l *Label) isTruncated() bool {
	if l.text == "" {
		return false
	}
	th := l.Theme()
	sizeName := l.sizeName
	if sizeName == "" {
		sizeName = theme.SizeNameText
	}
	textSize := measureText(l, l.text, th.Size(sizeName), l.textStyle)
	innerPad := th.Size(theme.SizeNameInnerPadding)
	return textSize.Width+innerPad*2 > l.Size().Width
}

// syncTooltip adds or takes away the overlay that watches for a hover, as
// showTooltipWhenTruncated says.
func (l *Label) syncTooltip() {
	if l.showTooltipWhenTruncated == (l.tooltipOverlay != nil) {
		return
	}
	if l.showTooltipWhenTruncated {
		l.tooltipOverlay = newLabelHoverOverlay(l)
		l.tooltipOverlay.Resize(l.Size())
		return
	}
	l.cancelTooltipTimer()
	l.hideTooltip()
	l.tooltipOverlay = nil
}

func (l *Label) startTooltipTimer() {
	l.cancelTooltipTimer()
	l.tooltipMu.Lock()
	l.tooltipTimer = time.AfterFunc(labelTooltipDelay, func() {
		bellui.Do(func() { l.showTooltip() })
	})
	l.tooltipMu.Unlock()
}

func (l *Label) cancelTooltipTimer() {
	l.tooltipMu.Lock()
	if l.tooltipTimer != nil {
		l.tooltipTimer.Stop()
		l.tooltipTimer = nil
	}
	l.tooltipMu.Unlock()
}

func (l *Label) showTooltip() {
	c := bellui.CurrentApp().Driver().CanvasForObject(l)
	if c == nil {
		return
	}
	l.hideTooltip()

	th := l.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	bg := canvas.NewRectangle(th.Color(theme.ColorNameForeground, v))
	bg.SetCornerRadius(th.Size(theme.SizeNameInputRadius))
	fg := canvas.NewText(l.text, th.Color(theme.ColorNameBackground, v))
	fg.SetTextSize(th.Size(theme.SizeNameCaptionText))
	fg.SetTextStyle(l.textStyle)

	pad := th.Size(theme.SizeNamePadding)
	content := bellui.NewContainer(&tooltipContentLayout{padding: pad}, bg, fg)

	l.tooltipMu.Lock()
	l.tooltipPopUp = newPopUpWithBgColor(content, c, th.Color(theme.ColorNameForeground, v))
	l.tooltipMu.Unlock()

	l.tooltipPopUp.ShowAtPosition(bellui.AbsolutePositionForPoint(l, geo.NewPos(0, l.Size().Height)))
}

func (l *Label) hideTooltip() {
	l.tooltipMu.Lock()
	p := l.tooltipPopUp
	l.tooltipPopUp = nil
	l.tooltipMu.Unlock()
	if p != nil {
		p.Hide()
	}
}

// labelHoverOverlay is a transparent widget placed on top of the Label's
// children in the render tree. Because Bellui dispatches hover events to the
// deepest Hoverable widget at the mouse position, this overlay intercepts
// hover before the RichText provider (which is not Hoverable) absorbs the
// hit-test, and delegates to the parent Label.
type labelHoverOverlay struct {
	BaseWidget
	label *Label
}

var _ event.Hoverable = (*labelHoverOverlay)(nil)

func newLabelHoverOverlay(l *Label) *labelHoverOverlay {
	o := &labelHoverOverlay{label: l}
	o.ExtendBaseWidget(o)
	return o
}

func (o *labelHoverOverlay) CreateRenderer() core.WidgetRenderer {
	o.ExtendBaseWidget(o)
	return NewSimpleRenderer(canvas.NewRectangle(nil))
}

func (o *labelHoverOverlay) HoverIn(e *event.HoverEvent)    { o.label.hoverIn(e) }
func (o *labelHoverOverlay) HoverMoved(_ *event.HoverEvent) {}
func (o *labelHoverOverlay) HoverOut()                      { o.label.hoverOut() }

type labelRenderer struct {
	l    *Label
	objs []core.CanvasObject // what Objects last returned
}

func (r *labelRenderer) Destroy() {
	// The selection is laid out with the label but is one of Objects only
	// while the label is selectable, so a release of the tree does not reach
	// its renderer, and CreateRenderer replaces it: left cached, it outlived
	// the label's (#720).
	if r.l.selection != nil {
		cache.DestroyRenderer(r.l.selection)
	}
	// Labels are recycled in List/Tree/Table rows on scroll. If a row is
	// destroyed while the truncation-tooltip timer is pending, cancel it so it
	// doesn't fire on a removed widget, and hide any tooltip already shown so
	// it doesn't orphan an overlay (the overlay's hoverOut would never run).
	if !r.l.showTooltipWhenTruncated {
		return
	}
	r.l.cancelTooltipTimer()
	r.l.hideTooltip()
}

func (r *labelRenderer) Layout(s geo.Size) {
	r.l.selection.Resize(s)
	r.l.provider.Resize(s)
	if r.l.tooltipOverlay != nil {
		r.l.tooltipOverlay.Resize(s)
		r.l.tooltipOverlay.Move(geo.NewPos(0, 0))
	}
}

func (r *labelRenderer) MinSize() geo.Size {
	return r.l.provider.MinSize()
}

// Objects returns the slice it returned last time while the objects are the
// same, so the tree walks that call it every frame do not allocate (#554). A
// change builds a new slice: a caller holding the old one never sees it change.
func (r *labelRenderer) HeightForWidth(width float32) float32 {
	return r.l.provider.HeightForWidth(width)
}

func (r *labelRenderer) Objects() []core.CanvasObject {
	var want [3]core.CanvasObject
	n := 0
	if r.l.isSelectable() {
		want[n] = r.l.selection
		n++
	}
	want[n] = r.l.provider
	n++
	if r.l.tooltipOverlay != nil {
		want[n] = r.l.tooltipOverlay
		n++
	}
	if !slices.Equal(r.objs, want[:n]) {
		r.objs = slices.Clone(want[:n])
	}
	return r.objs
}

func (r *labelRenderer) Refresh() {
	r.l.syncTooltip()

	// BaseWidget.Refresh runs SyncState first, which has just done this. A
	// renderer refreshed directly has not: sync and refresh the provider then.
	if r.l.synced {
		r.l.synced = false
	} else {
		r.l.syncSegments()
		r.l.provider.Refresh()
	}

	sel := r.l.selection
	if !r.l.isSelectable() || sel == nil {
		return
	}

	sel.sizeName = r.l.sizeName
	sel.style = r.l.textStyle
	sel.alignment = r.l.alignment
	sel.theme = r.l.Theme()
	sel.Refresh()
}

// focusSelectable is the selection layer of a selectable Label or RichText. It has the
// keyboard focus for the text: Tab comes to it, and the shortcuts select all of the
// text and copy what is selected (#2352).
type focusSelectable struct {
	selectable
	text core.CanvasObject // the Label or RichText
}

// AccessibleFor returns the Label or RichText. A screen reader knows the text by it,
// and is told that it has the focus while the layer has.
func (f *focusSelectable) AccessibleFor() core.CanvasObject { return f.text }

var _ core.SelectableWhenDisabled = (*focusSelectable)(nil)

// SelectableWhenDisabled lets the text be selected with the pointer inside a disabled
// widget (#1251). Tab skips it there.
func (f *focusSelectable) SelectableWhenDisabled() bool { return true }

// NoSoftKeyboard reports true: the text can't be changed.
func (f *focusSelectable) NoSoftKeyboard() bool { return true }

// FocusGained shows the selection, and marks the text as the one with the focus unless
// the user pointed at it.
func (f *focusSelectable) FocusGained() {
	f.focussed = true
	f.marked = !f.grabbing
	f.Refresh()
}

func (f *focusSelectable) FocusLost() {
	f.focussed, f.marked = false, false
	f.Refresh()
}

func (f *focusSelectable) TypedKey(*event.KeyEvent) {
}

func (f *focusSelectable) TypedRune(rune) {
}
