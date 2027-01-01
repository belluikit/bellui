package container

import (
	"image/color"
	"runtime"
	"strings"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/same"
	"github.com/belluikit/bellui/v2/internal/tree"
	intWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

type titleBarButtonMode int

const (
	modeClose titleBarButtonMode = iota
	modeMinimize
	modeMaximize
	modeIcon
)

var _ core.Widget = (*InnerWindow)(nil)

// InnerWindow defines a container that wraps content in a window border - that can then be placed inside
// a regular container/canvas.
//
// Disabling it disables the window chrome (no close, minimise, maximise,
// icon or title-bar tap, no drag and no resize) and, like HTML's
// <fieldset disabled>, every widget inside its content that can be disabled.
// Enabling it enables again only the widgets it disabled. Calls from code
// (Close, SetContent, SetMaximized) keep working while it is disabled.
//
// Since: 1.0
type InnerWindow struct {
	widget.DisableableWidget

	closeIntercept func()

	onDragged, onResized                                func(*event.DragEvent)
	onMinimized, onMaximized, onTappedBar, onTappedIcon func()

	draggedListeners, resizedListeners                                              listen.List[func(*event.DragEvent)]
	minimizedListeners, maximizedListeners, tappedBarListeners, tappedIconListeners listen.List[func()]

	icon      bellui.Resource
	alignment widget.ButtonAlign // see SetAlignment

	// manager moves, resizes and raises the window, when it is in a
	// MultipleWindows. It hooks in here and leaves the handlers to the app.
	manager *MultipleWindows

	title     string
	content   *bellui.Container
	maximized bool
	cascade   intWidget.DisableCascade
}

// NewInnerWindow creates a new window border around the given `content`, displaying the `title` along the top.
// This will behave like a normal contain and will probably want to be added to a `MultipleWindows` parent.
//
// Since: 1.0
func NewInnerWindow(title string, content core.CanvasObject) *InnerWindow {
	w := &InnerWindow{title: title, content: NewPadded(content)}
	w.ExtendBaseWidget(w)
	return w
}

// CloseIntercept returns the function [InnerWindow.SetCloseIntercept] set, or nil.
//
// Since: 2.0
func (w *InnerWindow) CloseIntercept() func() {
	own.Check()
	return w.closeIntercept
}

// SetCloseIntercept sets what the close button does instead of closing the
// window. With nil the button closes it.
//
// Since: 2.0
func (w *InnerWindow) SetCloseIntercept(f func()) {
	own.Check()
	w.closeIntercept = f
}

// Icon returns the icon in the title bar, or nil.
//
// Since: 2.0
func (w *InnerWindow) Icon() bellui.Resource {
	own.Check()
	return w.icon
}

// SetIcon changes the icon in the title bar. With nil there is none.
//
// Since: 2.0
func (w *InnerWindow) SetIcon(icon bellui.Resource) {
	own.Check()
	if same.Value(w.icon, icon) {
		return
	}
	w.icon = icon
	intWidget.StateChanged(w, tree.Layout)
}

// Alignment returns the side of the title bar [InnerWindow.SetAlignment] put the
// buttons on.
//
// Since: 2.0
func (w *InnerWindow) Alignment() widget.ButtonAlign {
	own.Check()
	return w.alignment
}

// SetAlignment puts the buttons on the leading ([widget.ButtonAlignLeading]) or
// trailing ([widget.ButtonAlignTrailing]) side of the title bar. The default,
// [widget.ButtonAlignCenter], is the side the platform's own windows have them.
//
// Since: 2.0
func (w *InnerWindow) SetAlignment(alignment widget.ButtonAlign) {
	own.Check()
	if w.alignment == alignment {
		return
	}
	w.alignment = alignment
	intWidget.StateChanged(w, tree.Layout)
}

// OnDragged returns the handler [InnerWindow.SetOnDragged] set, or nil.
//
// Since: 2.0
func (w *InnerWindow) OnDragged() func(*event.DragEvent) {
	own.Check()
	return w.onDragged
}

// SetOnDragged sets the handler of a drag of the title bar. A window in a
// [MultipleWindows] has moved by then.
//
// Since: 2.0
func (w *InnerWindow) SetOnDragged(f func(*event.DragEvent)) {
	own.Check()
	w.onDragged = f
}

// AddDraggedListener adds a listener for a drag of the title bar. It
// runs after the handler. remove takes it away again.
//
// Since: 2.0
func (w *InnerWindow) AddDraggedListener(f func(*event.DragEvent)) (remove func()) {
	own.Check()
	return w.draggedListeners.Add(f)
}

// OnResized returns the handler [InnerWindow.SetOnResized] set, or nil.
//
// Since: 2.0
func (w *InnerWindow) OnResized() func(*event.DragEvent) {
	own.Check()
	return w.onResized
}

// SetOnResized sets the handler of a drag of the resize corner. A window in a
// [MultipleWindows] has its new size by then.
//
// Since: 2.0
func (w *InnerWindow) SetOnResized(f func(*event.DragEvent)) {
	own.Check()
	w.onResized = f
}

// AddResizedListener adds a listener for a drag of the resize corner. It
// runs after the handler. remove takes it away again.
//
// Since: 2.0
func (w *InnerWindow) AddResizedListener(f func(*event.DragEvent)) (remove func()) {
	own.Check()
	return w.resizedListeners.Add(f)
}

// OnMinimized returns the handler [InnerWindow.SetOnMinimized] set, or nil.
//
// Since: 2.0
func (w *InnerWindow) OnMinimized() func() {
	own.Check()
	return w.onMinimized
}

// SetOnMinimized sets what the minimise button does. Without it the button is disabled, and
// hidden on a phone or tablet.
//
// Since: 2.0
func (w *InnerWindow) SetOnMinimized(f func()) {
	own.Check()
	had := w.onMinimized != nil
	w.onMinimized = f
	if had != (f != nil) {
		intWidget.StateChanged(w, tree.Layout) // the button comes or goes, or is disabled
	}
}

// AddMinimizedListener adds a listener for a tap of the minimise button. It does not enable
// the button, as a handler does. It
// runs after the handler. remove takes it away again.
//
// Since: 2.0
func (w *InnerWindow) AddMinimizedListener(f func()) (remove func()) {
	own.Check()
	return w.minimizedListeners.Add(f)
}

// OnMaximized returns the handler [InnerWindow.SetOnMaximized] set, or nil.
//
// Since: 2.0
func (w *InnerWindow) OnMaximized() func() {
	own.Check()
	return w.onMaximized
}

// SetOnMaximized sets what the maximise button does. Without it the button is disabled, and
// hidden on a phone or tablet.
//
// Since: 2.0
func (w *InnerWindow) SetOnMaximized(f func()) {
	own.Check()
	had := w.onMaximized != nil
	w.onMaximized = f
	if had != (f != nil) {
		intWidget.StateChanged(w, tree.Layout) // the button comes or goes, or is disabled
	}
}

// AddMaximizedListener adds a listener for a tap of the maximise button. It does not enable
// the button, as a handler does. It
// runs after the handler. remove takes it away again.
//
// Since: 2.0
func (w *InnerWindow) AddMaximizedListener(f func()) (remove func()) {
	own.Check()
	return w.maximizedListeners.Add(f)
}

// OnTappedBar returns the handler [InnerWindow.SetOnTappedBar] set, or nil.
//
// Since: 2.0
func (w *InnerWindow) OnTappedBar() func() {
	own.Check()
	return w.onTappedBar
}

// SetOnTappedBar sets the handler of a tap on the title bar.
//
// Since: 2.0
func (w *InnerWindow) SetOnTappedBar(f func()) {
	own.Check()
	w.onTappedBar = f
}

// AddTappedBarListener adds a listener for a tap on the title bar. It
// runs after the handler. remove takes it away again.
//
// Since: 2.0
func (w *InnerWindow) AddTappedBarListener(f func()) (remove func()) {
	own.Check()
	return w.tappedBarListeners.Add(f)
}

// OnTappedIcon returns the handler [InnerWindow.SetOnTappedIcon] set, or nil.
//
// Since: 2.0
func (w *InnerWindow) OnTappedIcon() func() {
	own.Check()
	return w.onTappedIcon
}

// SetOnTappedIcon sets the handler of a tap on the icon. Without it the icon takes no
// tap.
//
// Since: 2.0
func (w *InnerWindow) SetOnTappedIcon(f func()) {
	own.Check()
	had := w.onTappedIcon != nil
	w.onTappedIcon = f
	if had != (f != nil) {
		intWidget.StateChanged(w, tree.Layout) // the button comes or goes, or is disabled
	}
}

// AddTappedIconListener adds a listener for a tap on the icon. It does not make the
// icon take taps, as a handler does. It
// runs after the handler. remove takes it away again.
//
// Since: 2.0
func (w *InnerWindow) AddTappedIconListener(f func()) (remove func()) {
	own.Check()
	return w.tappedIconListeners.Add(f)
}

// fireDragged tells the handler and then the listeners of a drag of the title bar.
func (w *InnerWindow) fireDragged(ev *event.DragEvent) {
	if w.manager != nil {
		w.manager.dragged(w, ev)
	}
	if f := w.onDragged; f != nil {
		f(ev)
	}
	w.draggedListeners.Each(func(f func(*event.DragEvent)) { f(ev) })
}

// fireResized tells the handler and then the listeners of a drag of the resize corner.
func (w *InnerWindow) fireResized(ev *event.DragEvent) {
	if w.manager != nil {
		w.manager.resized(w, ev)
	}
	if f := w.onResized; f != nil {
		f(ev)
	}
	w.resizedListeners.Each(func(f func(*event.DragEvent)) { f(ev) })
}

// fireMinimized tells the handler and then the listeners that the minimise button was tapped.
func (w *InnerWindow) fireMinimized() {
	if f := w.onMinimized; f != nil {
		f()
	}
	w.minimizedListeners.Each(func(f func()) { f() })
}

// fireMaximized tells the handler and then the listeners that the maximise button was tapped.
func (w *InnerWindow) fireMaximized() {
	if f := w.onMaximized; f != nil {
		f()
	}
	w.maximizedListeners.Each(func(f func()) { f() })
}

// fireTappedBar tells the handler and then the listeners of a tap on the title bar.
func (w *InnerWindow) fireTappedBar() {
	if w.manager != nil {
		w.manager.raise(w)
	}
	if f := w.onTappedBar; f != nil {
		f()
	}
	w.tappedBarListeners.Each(func(f func()) { f() })
}

// fireTappedIcon tells the handler and then the listeners of a tap on the icon.
func (w *InnerWindow) fireTappedIcon() {
	if f := w.onTappedIcon; f != nil {
		f()
	}
	w.tappedIconListeners.Each(func(f func()) { f() })
}

func (w *InnerWindow) Close() {
	w.Hide()
}

// Disable disables the window: its chrome takes no tap, drag or resize, and
// every widget inside its content that can be disabled is disabled too,
// including content set while the window is disabled.
//
// Since: 1.3
func (w *InnerWindow) Disable() {
	w.DisableableWidget.Disable()
	w.syncDisabled()
}

// Enable enables the window and the widgets its Disable switched off. A
// widget the app disabled itself stays disabled.
//
// Since: 1.3
func (w *InnerWindow) Enable() {
	w.DisableableWidget.Enable()
	w.syncDisabled()
}

// syncDisabled brings the widgets inside the content to the window's state
// (intWidget.DisableCascade).
func (w *InnerWindow) syncDisabled() {
	w.cascade.Sync(w.Disabled(), w.content)
}

func (w *InnerWindow) CreateRenderer() core.WidgetRenderer {
	w.ExtendBaseWidget(w)
	th := w.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	min := newBorderButton(theme.WindowMinimizeIcon(), modeMinimize, th, w.fireMinimized)
	max := newBorderButton(theme.WindowMaximizeIcon(), modeMaximize, th, w.fireMaximized)

	close := newBorderButton(theme.WindowCloseIcon(), modeClose, th, func() {
		if f := w.closeIntercept; f != nil {
			f()
		} else {
			w.Close()
		}
	})
	// They have no text, so they are named for screen readers.
	min.b.SetAccessibilityLabel(lang.L("Minimize"))
	max.b.SetAccessibilityLabel(lang.L("Maximize"))
	if w.maximized {
		max.b.SetAccessibilityLabel(lang.L("Restore"))
	}
	close.b.SetAccessibilityLabel(lang.L("Close"))
	buttons := NewCenter(NewHBox(close, min, max))

	borderIcon := newBorderButton(w.icon, modeIcon, th, w.fireTappedIcon)
	borderIcon.b.SetAccessibilityLabel(lang.L("Window icon"))
	if w.icon == nil {
		borderIcon.Hide()
	}
	title := newDraggableLabel(w.title, w)
	title.SetTruncation(bellui.TextTruncateEllipsis)

	height := w.barHeight()
	off := (height - title.labelMinSize().Height) / 2
	barMid := New(layout.NewCustomPaddedLayout(off, 0, 0, 0), title)
	if w.buttonPosition() == widget.ButtonAlignTrailing {
		buttons = NewCenter(NewHBox(min, max, close))
	}

	bg := canvas.NewRectangle(th.Color(theme.ColorNameOverlayBackground, v))
	bg.SetCornerRadius(th.Size(theme.SizeNameShapeLarge))
	contentBG := canvas.NewRectangle(th.Color(theme.ColorNameBackground, v))
	contentBG.SetCornerRadius(geo.Max(0, th.Size(theme.SizeNameShapeLarge)-th.Size(theme.SizeNamePadding)))
	corner := newDraggableCorner(w)
	bar := New(&titleBarLayout{buttons: buttons, icon: borderIcon, title: barMid, win: w},
		buttons, borderIcon, barMid)

	if w.content == nil {
		w.content = NewPadded(canvas.NewRectangle(color.Transparent))
	}
	objects := []core.CanvasObject{bg, contentBG, bar, w.content, corner}
	r := &innerWindowRenderer{
		ShadowingRenderer: intWidget.NewShadowingRenderer(objects, intWidget.DialogLevel),
		win:               w, bar: bar, buttonBox: buttons, buttons: []*borderButton{close, min, max}, bg: bg,
		corner: corner, contentBG: contentBG, icon: borderIcon,
	}
	r.syncChrome()
	w.syncDisabled()
	r.Layout(w.Size())
	return r
}

// setFrameButtonAction shows whether a minimise or maximise button has an
// action, which is the window's handler. One without is disabled on desktop, and hidden on a phone or tablet,
// where there is nothing to minimise to and an inner window already fills
// most of the screen: a dialog there shows only its close button (#654). One
// with an action is disabled while the window is (off).
func setFrameButtonAction(b *borderButton, action, off bool) {
	if action {
		b.setDisabled(off)
		b.Show()
		return
	}
	b.Disable()
	if bellui.CurrentDevice().IsMobile() {
		b.Hide()
	} else {
		b.Show()
	}
}

// Content returns the content of this inner window.
func (w *InnerWindow) Content() core.CanvasObject {
	if len(kids.Of(w.content)) == 0 {
		return nil
	}
	return kids.Of(w.content)[0]
}

// SetContent sets the content of this inner window. While the window is
// disabled, the widgets inside the new content are disabled and those inside
// the old one are released.
func (w *InnerWindow) SetContent(obj core.CanvasObject) {
	kids.SetAt(w.content, 0, obj)

	w.content.Refresh()
	w.syncDisabled()
}

// SetMaximized tells the window if the maximized state should be set or not.
//
// Since: 1.0
func (w *InnerWindow) SetMaximized(max bool) {
	own.Check()
	if w.maximized == max {
		return
	}
	w.maximized = max
	intWidget.StateChanged(w, tree.Layout)
}

func (w *InnerWindow) SetPadded(pad bool) {
	if pad {
		kids.SetLayout(w.content, layout.NewPaddedLayout())
	} else {
		kids.SetLayout(w.content, layout.NewStackLayout())
	}
	w.content.Refresh()
}

func (w *InnerWindow) SetTitle(title string) {
	own.Check()
	if w.title == title {
		return
	}
	w.title = title
	intWidget.StateChanged(w, tree.Layout)
}

// barHeight returns the title-bar height: the theme's desktop metric, raised
// on mobile devices so the bar can hold touch-sized frame buttons (#254). The
// desktop value (26dp) leaves the buttons at 16dp — under the minimum touch
// target, and the mobile drivers additionally shift every touch up by ~8dp
// (tapYOffset finger compensation), so on a device nearly every tap on the
// close button resolved above it, onto the inert title label.
func (w *InnerWindow) barHeight() float32 {
	th := w.Theme()
	height := th.Size(theme.SizeNameWindowTitleBarHeight)
	if bellui.CurrentDevice().IsMobile() {
		return geo.Max(height, frameButtonTouchTarget(th))
	}
	return height
}

// frameButtonTouchTarget returns the edge of a frame button's touch target on
// mobile: the icon-button visual plus a padding ring on each side — 40+2×4 =
// 48dp on the default theme, the MD3/Android touch-target floor. The ring
// matters beyond the floor: the drivers shift every touch up by up to 8dp
// (tapYOffset), which the ring absorbs.
func frameButtonTouchTarget(th bellui.Theme) float32 {
	return th.Size(theme.SizeNameIconButtonSize) + th.Size(theme.SizeNamePadding)*2
}

func (w *InnerWindow) buttonPosition() widget.ButtonAlign {
	if w.alignment != widget.ButtonAlignCenter {
		return w.alignment
	}

	if runtime.GOOS == "windows" || runtime.GOOS == "linux" || strings.Contains(runtime.GOOS, "bsd") {
		return widget.ButtonAlignTrailing
	}
	// macOS
	return widget.ButtonAlignLeading
}

var _ core.WidgetRenderer = (*innerWindowRenderer)(nil)

type innerWindowRenderer struct {
	*intWidget.ShadowingRenderer

	win            *InnerWindow
	bar, buttonBox *bellui.Container
	buttons        []*borderButton
	icon           *borderButton
	bg, contentBG  *canvas.Rectangle
	corner         core.CanvasObject
}

func (i *innerWindowRenderer) Layout(size geo.Size) {
	th := i.win.Theme()
	pad := th.Size(theme.SizeNamePadding)

	i.LayoutShadow(size, geo.Position{})
	i.bg.Resize(size)

	barHeight := i.win.barHeight()
	i.bar.Move(geo.NewPos(pad, 0))
	i.bar.Resize(geo.NewSize(size.Width-pad*2, barHeight))

	innerPos := geo.NewPos(pad, barHeight)
	innerSize := geo.NewSize(size.Width-pad*2, size.Height-pad-barHeight)
	i.contentBG.Move(innerPos)
	i.contentBG.Resize(innerSize)
	i.win.content.Move(innerPos)
	i.win.content.Resize(innerSize)

	cornerSize := i.corner.MinSize()
	// Cap the (touch-sized on mobile, #263) corner to the area below the
	// title bar: MinSize reserves no room for it, so in a window shrunk to
	// minimal content the full target would stack over the frame buttons.
	cornerSize = geo.NewSize(geo.Min(cornerSize.Width, size.Width),
		geo.Max(0, geo.Min(cornerSize.Height, size.Height-barHeight)))
	i.corner.Move(geo.NewPos(size.Components()).Subtract(cornerSize).AddXY(1, 1))
	i.corner.Resize(cornerSize)
}

func (i *innerWindowRenderer) MinSize() geo.Size {
	th := i.win.Theme()
	pad := th.Size(theme.SizeNamePadding)
	contentMin := i.win.content.MinSize()
	barHeight := i.win.barHeight()

	innerWidth := geo.Max(i.bar.MinSize().Width, contentMin.Width)

	return geo.NewSize(innerWidth+pad*2, contentMin.Height+pad+barHeight)
}

func (i *innerWindowRenderer) HeightForWidth(width float32) float32 {
	pad := i.win.Theme().Size(theme.SizeNamePadding)
	return i.win.content.HeightForWidth(width-pad*2) + pad + i.win.barHeight()
}

func (i *innerWindowRenderer) Refresh() {
	th := i.win.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	i.bg.SetFillColor(th.Color(theme.ColorNameOverlayBackground, v))
	i.bg.SetCornerRadius(th.Size(theme.SizeNameShapeLarge))
	i.bg.Refresh()
	i.contentBG.SetFillColor(th.Color(theme.ColorNameBackground, v))
	i.contentBG.SetCornerRadius(geo.Max(0, th.Size(theme.SizeNameShapeLarge)-th.Size(theme.SizeNamePadding)))
	i.contentBG.Refresh()

	if i.win.buttonPosition() == widget.ButtonAlignTrailing {
		kids.Set(kids.Of(i.buttonBox)[0].(*bellui.Container), []core.CanvasObject{i.buttons[1], i.buttons[2], i.buttons[0]})
	} else {
		kids.Set(kids.Of(i.buttonBox)[0].(*bellui.Container), []core.CanvasObject{i.buttons[0], i.buttons[1], i.buttons[2]})
	}
	for _, b := range i.buttons {
		b.setTheme(th)
	}
	// The bar gives room to what shows in it, so that comes first.
	i.syncChrome()
	if i.win.icon != nil {
		i.icon.b.SetIcon(i.win.icon)
		i.icon.Show()
	} else {
		i.icon.Hide()
	}
	i.bar.Refresh()

	max := i.buttons[2]
	if i.win.maximized {
		max.b.SetIcon(theme.ViewRestoreIcon())
		max.b.SetAccessibilityLabel(lang.L("Restore"))
	} else {
		max.b.SetIcon(theme.WindowMaximizeIcon())
		max.b.SetAccessibilityLabel(lang.L("Maximize"))
	}

	title := kids.Of(kids.Of(i.bar)[2].(*bellui.Container))[0].(*draggableLabel)
	title.SetText(i.win.title)
	i.ShadowingRenderer.RefreshShadow()

	// Cascade to the hosted content, mirroring bellui.Container semantics —
	// otherwise theme changes applied while the window is hidden never
	// reach the content widgets.
	i.win.content.Refresh()
	i.win.syncDisabled()
	i.corner.Refresh()
}

// syncChrome brings the frame buttons and the resize corner to the window's
// state: each is disabled while the window is, and a minimise, maximise or
// icon button without an action is disabled anyway.
func (i *innerWindowRenderer) syncChrome() {
	off := i.win.Disabled()
	i.buttons[0].setDisabled(off)
	setFrameButtonAction(i.buttons[1], i.win.onMinimized != nil, off)
	setFrameButtonAction(i.buttons[2], i.win.onMaximized != nil, off)
	i.icon.setDisabled(off || i.win.onTappedIcon == nil)
}

type draggableLabel struct {
	widget.Label
	win *InnerWindow
}

func newDraggableLabel(title string, win *InnerWindow) *draggableLabel {
	d := &draggableLabel{win: win}
	d.ExtendBaseWidget(d)
	d.SetText(title)
	return d
}

func (d *draggableLabel) Dragged(ev *event.DragEvent) {
	if d.win.Disabled() {
		return
	}
	d.win.fireDragged(ev)
}

func (d *draggableLabel) DragEnd() {
}

func (d *draggableLabel) MinSize() geo.Size {
	width := d.Label.MinSize().Width
	height := d.Label.Theme().Size(theme.SizeNameWindowButtonHeight)
	return geo.NewSize(width, height)
}

func (d *draggableLabel) HeightForWidth(float32) float32 {
	return d.MinSize().Height
}

func (d *draggableLabel) Tapped(_ *event.PointEvent) {
	if d.win.Disabled() {
		return
	}
	d.win.fireTappedBar()
}

func (d *draggableLabel) labelMinSize() geo.Size {
	return d.Label.MinSize()
}

// dragCornerIndicatorSize is the resize indicator's visual edge — and, on
// desktop, the whole drag target.
const dragCornerIndicatorSize = 16

type draggableCorner struct {
	widget.BaseWidget
	win *InnerWindow

	// prop is the resize indicator, drawn in the disabled colour while the
	// window is disabled.
	prop *canvas.Image
}

var _ desktop.Cursorable = (*draggableCorner)(nil)

func newDraggableCorner(w *InnerWindow) *draggableCorner {
	d := &draggableCorner{win: w}
	d.prop = canvas.NewImageFromResource(nil)
	d.prop.SetMinSize(geo.NewSquareSize(dragCornerIndicatorSize))
	d.ExtendBaseWidget(d)
	d.updateIndicator()
	return d
}

// Refresh redraws the indicator for the window's state.
func (c *draggableCorner) Refresh() {
	c.updateIndicator()
	c.BaseWidget.Refresh()
}

func (c *draggableCorner) updateIndicator() {
	var res bellui.Resource = bellui.CurrentApp().Settings().Theme().Icon(theme.IconNameDragCornerIndicator)
	if _, svg := res.(*theme.ThemedResource); svg && c.win.Disabled() {
		res = theme.NewDisabledResource(res)
	}
	c.prop.SetResource(res)
}

func (c *draggableCorner) CreateRenderer() core.WidgetRenderer {
	c.updateIndicator()
	prop := c.prop
	if bellui.CurrentDevice().IsMobile() {
		// Touch-sized drag target (#263), the #254 geometry: the visual
		// indicator keeps its desktop size, pinned to the bottom-right of a
		// widget spanning the full touch target, so nothing changes on screen
		// while a finger gains a graspable corner. The pinning layout derives
		// the inset per pass — a padded layout would bake it at renderer
		// creation and mis-size the indicator after a theme change.
		return widget.NewSimpleRenderer(New(cornerIndicatorLayout{}, prop))
	}
	return widget.NewSimpleRenderer(prop)
}

// cornerIndicatorLayout pins each child at its min size in the bottom-right
// of the (touch-sized) corner widget (#263).
type cornerIndicatorLayout struct{}

func (cornerIndicatorLayout) Layout(objs []core.CanvasObject, size geo.Size) {
	for _, o := range objs {
		// Clamp to the corner widget: the renderer caps the corner below the
		// indicator size in windows shrunk under their minimum, and an
		// unclamped pin would push the indicator out of the widget's top-left
		// (the desktop path scales the same way via SimpleRenderer).
		sz := o.MinSize().Min(size)
		o.Resize(sz)
		o.Move(geo.NewPos(size.Width-sz.Width, size.Height-sz.Height))
	}
}

func (cornerIndicatorLayout) MinSize(objs []core.CanvasObject) geo.Size {
	var min geo.Size
	for _, o := range objs {
		min = min.Max(o.MinSize())
	}
	return min
}

func (l cornerIndicatorLayout) HeightForWidth(objs []core.CanvasObject, _ float32) float32 {
	return l.MinSize(objs).Height
}

// MinSize spans the platform drag target: the indicator size on desktop,
// raised to the frame-button touch target on mobile (#263) — the same 48dp
// floor and tapYOffset reasoning as the frame buttons (#254). The renderer's
// Layout derives both the corner's size and its bottom-right anchoring from
// this value. The cost of the larger target is deliberate and bounded: the
// mobile drag latch resolves at the gesture origin, so only drags *starting*
// inside the corner square resize instead of reaching the content below —
// see docs/notes/widgets.md.
func (c *draggableCorner) MinSize() geo.Size {
	if bellui.CurrentDevice().IsMobile() {
		return geo.NewSquareSize(frameButtonTouchTarget(c.win.Theme()))
	}
	return geo.NewSquareSize(dragCornerIndicatorSize)
}

func (c *draggableCorner) HeightForWidth(float32) float32 {
	return c.MinSize().Height
}

// Cursor gives the corner a diagonal-resize pointer affordance on desktop
// (#269): the corner sits bottom-right, so the northwest–southeast shape.
// Without it the corner is indistinguishable from content until dragged.
func (c *draggableCorner) Cursor() desktop.Cursor {
	return desktop.NWSEResizeCursor
}

func (c *draggableCorner) Dragged(ev *event.DragEvent) {
	if c.win.Disabled() {
		return
	}
	c.win.fireResized(ev)
}

func (c *draggableCorner) DragEnd() {
}

type borderButton struct {
	widget.BaseWidget

	b    *widget.Button
	c    *ThemeOverride
	mode titleBarButtonMode
}

func newBorderButton(icon bellui.Resource, mode titleBarButtonMode, th bellui.Theme, fn func()) *borderButton {
	buttonImportance := widget.MediumImportance
	if mode == modeIcon {
		buttonImportance = widget.LowImportance
	}
	b := bellui.With(widget.NewButtonWithIcon("", icon, fn), func(b *widget.Button) {
		b.SetImportance(buttonImportance)
	})
	c := NewThemeOverride(b, &buttonTheme{Theme: th, mode: mode})

	ret := &borderButton{b: b, c: c, mode: mode}
	ret.ExtendBaseWidget(ret)
	return ret
}

func (b *borderButton) CreateRenderer() core.WidgetRenderer {
	if bellui.CurrentDevice().IsMobile() {
		// MD3 icon-button geometry (#254): the visual button keeps the
		// standard icon-button size while the widget spans the full touch
		// target; the surrounding ring is kept live by borderButton.Tapped.
		pad := b.Theme().Size(theme.SizeNamePadding)
		return widget.NewSimpleRenderer(New(layout.NewCustomPaddedLayout(pad, pad, pad, pad), b.c))
	}
	return widget.NewSimpleRenderer(b.c)
}

// Tapped keeps the padding ring around the visual button live on mobile: the
// inner widget.Button only spans the icon-button visual, so taps resolving
// inside the touch target but outside the visual land here (#254). Tapped is
// a no-op for disabled buttons — widget.Button guards that itself.
func (b *borderButton) Tapped(ev *event.PointEvent) {
	if ev != nil {
		inner := *ev
		inner.Position = b.toButton(ev.Position)
		ev = &inner
	}
	b.b.Tapped(ev)
}

// The ring passes presses on to the button too, so its pressed state shows
// from the press like a press on the button itself (#1091).

// TouchDown shows the button's pressed state for a touch on the ring.
func (b *borderButton) TouchDown(ev *mobile.TouchEvent) {
	inner := *ev
	inner.Position = b.toButton(ev.Position)
	b.b.TouchDown(&inner)
}

// TouchUp ends the button's pressed state.
func (b *borderButton) TouchUp(ev *mobile.TouchEvent) { b.b.TouchUp(ev) }

// TouchCancel ends the button's pressed state with no feedback left.
func (b *borderButton) TouchCancel(ev *mobile.TouchEvent) { b.b.TouchCancel(ev) }

// MouseDown shows the button's pressed state for a press on the ring.
func (b *borderButton) MouseDown(ev *desktop.MouseEvent) {
	inner := *ev
	inner.Position = b.toButton(ev.Position)
	b.b.MouseDown(&inner)
}

// MouseUp ends the button's pressed state.
func (b *borderButton) MouseUp(ev *desktop.MouseEvent) { b.b.MouseUp(ev) }

// HoverIn does nothing: the ring is Hoverable for HoverOut.
func (b *borderButton) HoverIn(*event.HoverEvent) {}

// HoverMoved does nothing.
func (b *borderButton) HoverMoved(*event.HoverEvent) {}

// HoverOut ends a press the pointer took off the ring.
func (b *borderButton) HoverOut() { b.b.HoverOut() }

// toButton maps pos, in the ring's coordinates, to the button's: the ring
// is padding around it on mobile and nothing on desktop.
func (b *borderButton) toButton(pos geo.Position) geo.Position {
	if !bellui.CurrentDevice().IsMobile() {
		return pos
	}
	pad := b.Theme().Size(theme.SizeNamePadding)
	return pos.SubtractXY(pad, pad)
}

func (b *borderButton) Disable() {
	b.b.Disable()
}

func (b *borderButton) Enable() {
	b.b.Enable()
}

// setDisabled disables or enables the button, refreshing it only on a
// change.
func (b *borderButton) setDisabled(off bool) {
	if b.b.Disabled() == off {
		return
	}
	if off {
		b.Disable()
	} else {
		b.Enable()
	}
}

func (b *borderButton) MinSize() geo.Size {
	th := b.Theme()
	height := th.Size(theme.SizeNameWindowButtonHeight)
	if bellui.CurrentDevice().IsMobile() {
		// Meet the platform minimum touch target (#254): the desktop chrome
		// button is too small to hit with a finger, especially with the
		// drivers' tapYOffset shifting touches upward.
		height = geo.Max(height, frameButtonTouchTarget(th))
	}
	return geo.NewSquareSize(height)
}

func (b *borderButton) HeightForWidth(float32) float32 {
	return b.MinSize().Height
}

func (b *borderButton) setTheme(th bellui.Theme) {
	b.c.contentTheme = &buttonTheme{Theme: th, mode: b.mode}
}

type buttonTheme struct {
	bellui.Theme
	mode titleBarButtonMode
}

func (b *buttonTheme) Color(n bellui.ThemeColorName, v bellui.ThemeVariant) color.Color {
	switch n {
	case theme.ColorNameHover:
		if b.mode == modeClose {
			n = theme.ColorNameError
		}
	}
	return b.Theme.Color(n, v)
}

func (b *buttonTheme) Size(n bellui.ThemeSizeName) float32 {
	switch n {
	case theme.SizeNameInputRadius:
		if b.mode == modeIcon {
			return 0
		}
		n = theme.SizeNameWindowButtonRadius
	case theme.SizeNameInlineIcon:
		if bellui.CurrentDevice().IsMobile() {
			// Touch-sized frame buttons (#254) carry the standard icon size;
			// the desktop chrome icon would float tiny in the larger button.
			n = theme.SizeNameIconSize
		} else {
			n = theme.SizeNameWindowButtonIcon
		}
	}

	return b.Theme.Size(n)
}

type titleBarLayout struct {
	win                  *InnerWindow
	buttons, icon, title core.CanvasObject
}

func (t *titleBarLayout) Layout(_ []core.CanvasObject, s geo.Size) {
	buttonMinWidth := t.buttons.MinSize().Width
	t.buttons.Resize(geo.NewSize(buttonMinWidth, s.Height))
	t.icon.Resize(geo.NewSquareSize(s.Height))
	usedWidth := buttonMinWidth
	if t.icon.Visible() {
		usedWidth += s.Height
	}
	t.title.Resize(geo.NewSize(s.Width-usedWidth, s.Height))

	if t.win.buttonPosition() == widget.ButtonAlignTrailing {
		t.buttons.Move(geo.NewPos(s.Width-buttonMinWidth, 0))
		t.icon.Move(geo.Position{})
		if t.icon.Visible() {
			t.title.Move(geo.NewPos(s.Height, 0))
		} else {
			t.title.Move(geo.Position{})
		}
	} else {
		t.buttons.Move(geo.NewPos(0, 0))
		t.icon.Move(geo.NewPos(s.Width-s.Height, 0))
		t.title.Move(geo.NewPos(buttonMinWidth, 0))
	}
}

func (t *titleBarLayout) MinSize(_ []core.CanvasObject) geo.Size {
	buttonMin := t.buttons.MinSize()
	iconMin := t.icon.MinSize()
	titleMin := t.title.MinSize() // can truncate

	return geo.NewSize(buttonMin.Width+iconMin.Width+titleMin.Width,
		geo.Max(geo.Max(buttonMin.Height, iconMin.Height), titleMin.Height))
}

func (t *titleBarLayout) HeightForWidth(objs []core.CanvasObject, _ float32) float32 {
	return t.MinSize(objs).Height // its title does not wrap
}
