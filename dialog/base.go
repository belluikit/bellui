// Package dialog defines standard dialog windows for application GUIs.
package dialog // import "github.com/belluikit/bellui/v2/dialog"

import (
	"image/color"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	col "github.com/belluikit/bellui/v2/internal/color"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

const (
	padWidth  = 32
	padHeight = 16
)

// Dialog is the common API for any dialog window with a single dismiss button
type Dialog interface {
	Show()
	Hide()
	SetDismissText(label string)
	SetOnClosed(closed func())
	Refresh()
	Resize(size geo.Size)

	// MinSize returns the size that this dialog should not shrink below.
	//
	// Since: 1.0
	MinSize() geo.Size

	// Dismiss instructs the dialog to close without any affirmative action.
	//
	// Since: 1.0
	Dismiss()

	// SetWindowed controls whether the dialog is hosted in a window frame
	// that the user can drag by its title bar and resize from its corners.
	// Windowed is the default; pass false for a fixed, centered dialog.
	// Call before Show.
	SetWindowed(windowed bool)

	// SetWindowHosted controls whether Show opens this dialog in its own
	// native window instead of an overlay inside the parent window's canvas.
	// While the dialog window is open the parent window is blocked by a
	// modal scrim; other application windows stay interactive
	// (window-modal). On single-window platforms (mobile, web) the mode is
	// ignored and the dialog falls back to the standard overlay
	// presentation. Call before Show.
	//
	// Since: 1.0
	SetWindowHosted(hosted bool)
}

// Declare conformity to Dialog interface
var _ Dialog = (*dialog)(nil)

type dialog struct {
	callback     func(bool)
	title        string
	icon         bellui.Resource
	desiredSize  geo.Size
	sizeShare    geo.Size // SetSizeShare, kept for the pop-up Show builds or rebuilds (#1697)
	maxSize      geo.Size // SetMaxSize, likewise
	windowed     bool
	windowHosted bool
	direction    bellui.Direction // SetDirection, applied to each body create builds

	win     *widget.PopUp
	body    *bellui.Container // the dialog layout container inside the popup
	content core.CanvasObject
	dismiss *widget.Button
	parent  bellui.Window

	// set while the dialog body is shown in its own native window (pre-rebrand tracker #498)
	hostWin bellui.Window
	scrim   *modalScrim

	// allows derived dialogs to inject logic that runs before Show()
	beforeShowHook func()
}

func (d *dialog) Dismiss() {
	d.Hide()
}

func (d *dialog) Hide() {
	d.hideWithResponse(false)
}

// MinSize returns the size that this dialog should not shrink below.
//
// Since: 1.0
func (d *dialog) MinSize() geo.Size {
	if d.hostWin != nil {
		return d.body.MinSize()
	}
	return d.win.MinSize()
}

func (d *dialog) Show() {
	if d.beforeShowHook != nil {
		d.beforeShowHook()
	}
	if d.windowHosted && windowHostSupported {
		d.showHostWindow()
		return
	}
	if !d.desiredSize.IsZero() {
		d.win.Resize(d.desiredSize)
	}
	d.win.SetSizeShare(d.sizeShare)
	d.win.SetMaxSize(d.maxSize)
	d.win.Show()
}

func (d *dialog) Refresh() {
	d.refreshHost()
}

// Resize dialog, call this function after dialog show
func (d *dialog) Resize(size geo.Size) {
	d.desiredSize = size
	if d.hostWin != nil {
		d.hostWin.Resize(size)
		return
	}
	if d.win != nil { // could be called before popup is created!
		d.win.Resize(size)
	}
}

// SetSizeShare asks, on each axis where share is above 0, for that fraction
// of the parent window's usable area (inside the system bars and above an
// on-screen keyboard) instead of the size given to Resize; an axis at 0 keeps
// the size from Resize. Shown over its parent, the dialog works the share out
// again whenever the window changes size or a keyboard opens. A window-hosted
// dialog works it out once, when it shows. In a windowed dialog, the user's
// own resize or maximise replaces it until the dialog shows again.
//
// Since: 1.9
func (d *dialog) SetSizeShare(share geo.Size) {
	d.sizeShare = share
	d.applySizeRule()
}

// SetMaxSize caps the dialog on each axis where max is above 0: it is no
// larger than that, whatever Resize or SetSizeShare asked for and whatever its
// content's minimum size. An axis at 0 has no cap of its own; the window
// still caps it. Like SetSizeShare, a user's resize or maximise lifts it.
//
// Since: 1.9
func (d *dialog) SetMaxSize(max geo.Size) {
	d.maxSize = max
	d.applySizeRule()
}

func (d *dialog) applySizeRule() {
	if d.hostWin != nil {
		d.hostWin.Resize(d.hostSize())
		return
	}
	if d.win != nil {
		d.win.SetSizeShare(d.sizeShare)
		d.win.SetMaxSize(d.maxSize)
	}
}

// SetDirection sets the direction the dialog's title, content and buttons
// take, as a container.DirectionScope given dir would apply: DirectionLTR or
// DirectionRTL lays them out in that direction, and
// bellui.TextDirectionFirstStrong makes their text take its direction from
// its letters. A dialog is shown over its parent window or in a window of its
// own, outside any scope around the widget that opened it, so a scope does
// not reach it, and its title is not the app's to wrap. The default,
// DirectionAuto, leaves it in its window's direction. The frame of a windowed
// dialog follows its window. Every dialog of this package has the method
// (for [FileDialog], [FileDialog.SetDirection] says what it reaches); one
// returned as a [Dialog], such as [NewInformation]'s, has it through a type
// assertion.
//
// Since: 1.11
func (d *dialog) SetDirection(dir bellui.Direction) {
	if d.direction == dir {
		return
	}
	d.direction = dir
	if d.body != nil {
		driver.ApplyDirection(d.body, dir)
		d.refreshHost() // text already laid out re-aligns when refreshed
	}
}

// SetDismissText allows custom text to be set in the dismiss button
// This is a no-op for dialogs without dismiss buttons.
func (d *dialog) SetDismissText(label string) {
	if d.dismiss == nil {
		return
	}

	d.dismiss.SetText(label)
	d.refreshHost()
}

// SetOnClosed allows to set a callback function that is called when
// the dialog is closed
func (d *dialog) SetOnClosed(closed func()) {
	// if there is already a callback set, remember it and call both
	originalCallback := d.callback

	d.callback = func(response bool) {
		if originalCallback != nil {
			originalCallback(response)
		}
		closed()
	}
}

func (d *dialog) hideWithResponse(resp bool) {
	d.hideHost()
	if d.callback != nil {
		d.callback(resp)
	}
}

// SetWindowed controls whether the dialog is hosted in a window frame that
// the user can drag by its title bar and resize from its corners. Windowed
// is the default; pass false for a fixed, centered dialog. Call before Show.
func (d *dialog) SetWindowed(windowed bool) {
	if d.windowed == windowed {
		return
	}
	d.windowed = windowed
	if d.win != nil && d.body != nil {
		// The popup is built eagerly by the dialog constructors, so a
		// change of mode rebuilds it around the existing body.
		d.win.Hide()
		d.win = wrapModal(d.body, d.parent.Canvas(), windowed, d.Dismiss)
	}
}

func (d *dialog) create(buttons core.CanvasObject) {
	label := widget.NewLabelWithStyle(d.title, bellui.TextAlignLeading, bellui.TextStyle{Bold: true})

	var image core.CanvasObject
	if d.icon != nil {
		image = canvas.NewImageFromResource(d.icon)
	} else {
		image = &layout.Spacer{}
	}

	content := container.New(
		&dialogLayout{d: d},
		image,
		newThemedBackground(),
		d.content,
		buttons,
		label,
	)

	d.body = content
	if d.direction != bellui.DirectionAuto {
		driver.ApplyDirection(d.body, d.direction) // a rebuilt body keeps it (#1744)
	}
	d.win = wrapModal(content, d.parent.Canvas(), d.windowed, d.Dismiss)
	if d.hostWin != nil {
		// rebuilt while shown in a host window (e.g. ColorPickerDialog
		// updateUI) — re-seat the fresh body into the window
		d.hostWin.SetContent(content)
	}
}

// wrapModal hosts the dialog body in a modal popup. In windowed mode the body
// is framed by an InnerWindow that the user can drag by its title bar and
// resize from its corners; the maximize button toggles between the current
// and the full-canvas size.
func wrapModal(body core.CanvasObject, cv core.Canvas, windowed bool, onClose func()) *widget.PopUp {
	if !windowed {
		pop := widget.NewModalPopUp(body, cv)
		// Escape dismisses the pop-up, and a dialog has a result to report when
		// it closes — so route it through the dialog rather than a bare Hide.
		pop.SetOnDismissed(onClose)
		return pop
	}

	win := container.NewInnerWindow("", body)
	// Pin the frame buttons to one side: InnerWindow's default placement
	// is OS-dependent, which would make dialog rendering differ per platform.
	win.SetAlignment(widget.ButtonAlignTrailing)
	pop := widget.NewModalPopUp(win, cv)
	// The InnerWindow draws its own frame; popup padding would offset the
	// drag/resize math and draw a second chrome ring around it.
	pop.SetPadded(false)

	win.SetCloseIntercept(onClose)
	pop.SetOnDismissed(onClose)
	win.SetOnDragged(func(ev *event.DragEvent) {
		pop.Move(win.Position().Add(ev.Dragged))
	})
	// The user's own size replaces the app's share and cap (#1697). It is
	// set first: lifting the share before would lay the frame out at the
	// size from Resize, and the drag would start from there.
	userSized := func(size geo.Size) {
		pop.Resize(size)
		pop.SetSizeShare(geo.Size{})
		pop.SetMaxSize(geo.Size{})
	}
	win.SetOnResized(func(ev *event.DragEvent) {
		userSized(win.Size().Add(geo.NewSize(ev.Dragged.DX, ev.Dragged.DY)).Max(win.MinSize()))
	})

	// On a phone or tablet a dialog shows only its close button: there is
	// nothing to minimise to, and a dialog already spans the width (#654).
	if bellui.CurrentDevice().IsMobile() {
		return pop
	}
	var restoreSize geo.Size
	var restorePos geo.Position
	maximized := false
	win.SetOnMaximized(func() {
		if maximized {
			pop.Resize(restoreSize)
			pop.Move(restorePos)
		} else {
			restoreSize = win.Size()
			restorePos = win.Position()
			pop.Move(geo.Position{})
			userSized(cv.Size())
		}
		maximized = !maximized
		win.SetMaximized(maximized)
	})

	return pop
}

func (d *dialog) setButtons(buttons core.CanvasObject) {
	kids.SetAt(d.body, 3, buttons)
	d.refreshHost()
}

func (d *dialog) setIcon(icon bellui.Resource) {
	if icon == nil {
		kids.SetAt(d.body, 0, &layout.Spacer{})
		d.refreshHost()
		return
	}
	kids.SetAt(d.body, 0, canvas.NewImageFromResource(icon))
	d.refreshHost()
}

// The method .create() needs to be called before the dialog can be shown.
func newDialog(title, message string, icon bellui.Resource, callback func(bool), parent bellui.Window) *dialog {
	d := &dialog{content: newCenterWrappedLabel(message), title: title, icon: icon, parent: parent, windowed: true}
	d.callback = callback

	return d
}

// ===============================================================
// ThemedBackground
// ===============================================================

type themedBackground struct {
	widget.BaseWidget
}

func newThemedBackground() *themedBackground {
	t := &themedBackground{}
	t.ExtendBaseWidget(t)
	return t
}

func (t *themedBackground) CreateRenderer() core.WidgetRenderer {
	t.ExtendBaseWidget(t)
	rect := canvas.NewRectangle(t.color())
	return &themedBackgroundRenderer{t, rect, []core.CanvasObject{rect}}
}

func (t *themedBackground) color() color.Color {
	return t.Theme().Color(theme.ColorNameOverlayBackground, bellui.CurrentApp().Settings().ThemeVariant())
}

type themedBackgroundRenderer struct {
	of      *themedBackground
	rect    *canvas.Rectangle
	objects []core.CanvasObject
}

func (renderer *themedBackgroundRenderer) Destroy() {
}

func (renderer *themedBackgroundRenderer) Layout(size geo.Size) {
	renderer.rect.Resize(size)
}

func (renderer *themedBackgroundRenderer) MinSize() geo.Size {
	return renderer.rect.MinSize()
}

func (renderer *themedBackgroundRenderer) Objects() []core.CanvasObject {
	return renderer.objects
}

func (renderer *themedBackgroundRenderer) Refresh() {
	r, g, b, _ := col.ToNRGBA(renderer.of.color())
	bg := &color.NRGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 230}
	renderer.rect.SetFillColor(bg)
}

// ===============================================================
// DialogLayout
// ===============================================================

type dialogLayout struct {
	d *dialog
}

// titleMin is the title row's minimum size: none for a dialog without a
// title, whose content then starts at the top padding rather than below an
// empty line (#1700).
func (l *dialogLayout) titleMin(label core.CanvasObject) geo.Size {
	if l.d != nil && l.d.title == "" {
		return geo.Size{}
	}
	return label.MinSize()
}

func (l *dialogLayout) Layout(obj []core.CanvasObject, size geo.Size) {
	// the buttons fit inside the padding: a row too wide for it stacks (#1895)
	btnSize := buttonsSize(obj[3], size.Width-padWidth)
	btnY := size.Height - padHeight - btnSize.Height
	labelMin := l.titleMin(obj[4])

	// icon, as tall with a title as without one
	iconHeight := padHeight*2 + obj[4].MinSize().Height*2 - theme.Padding()
	obj[0].Resize(geo.NewSize(iconHeight, iconHeight))
	obj[0].Move(geo.NewPos(size.Width-iconHeight+theme.Padding(), -theme.Padding()))

	// background
	obj[1].Move(geo.NewPos(0, 0))
	obj[1].Resize(size)

	// content
	contentStart := obj[4].Position().Y + labelMin.Height + padHeight
	contentEnd := btnY - theme.Padding()
	obj[2].Move(geo.NewPos(padWidth/2, labelMin.Height+padHeight))
	obj[2].Resize(geo.NewSize(size.Width-padWidth, contentEnd-contentStart))

	// buttons
	obj[3].Resize(btnSize)
	obj[3].Move(geo.NewPos(size.Width/2-(btnSize.Width/2), btnY))

	// title, across the top: a label of no width drew its text from its
	// origin, so a title aligned to its leading edge spilled out of the
	// dialog to the left in a right-to-left one (#1744)
	obj[4].Move(geo.NewPos(0, 0))
	obj[4].Resize(geo.NewSize(size.Width, labelMin.Height))

	// right to left, the title starts at the right and the icon sits in the
	// top-left corner; the rest is centred
	if lang.IsRTLDirection() {
		layout.MirrorChildren(obj, size.Width)
	}
}

func (l *dialogLayout) MinSize(obj []core.CanvasObject) geo.Size {
	contentMin := obj[2].MinSize()
	btnMin := obj[3].MinSize()
	labelMin := l.titleMin(obj[4])

	width := geo.Max(geo.Max(contentMin.Width, btnMin.Width), labelMin.Width) + padWidth
	height := contentMin.Height + btnMin.Height + labelMin.Height + theme.Padding() + padHeight*2

	return geo.NewSize(width, height)
}

func (l *dialogLayout) HeightForWidth(obj []core.CanvasObject, width float32) float32 {
	return obj[2].HeightForWidth(width-padWidth) + buttonsSize(obj[3], width-padWidth).Height +
		l.titleMin(obj[4]).Height + theme.Padding() + padHeight*2
}

// popUpBody returns the dialog layout container hosted in pop, unwrapping
// the window frame when the dialog is windowed.
func popUpBody(pop *widget.PopUp) *bellui.Container {
	if win, ok := pop.Content().(*container.InnerWindow); ok {
		return win.Content().(*bellui.Container)
	}
	return pop.Content().(*bellui.Container)
}
