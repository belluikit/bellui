package widget

import (
	"image/color"

	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	col "github.com/belluikit/bellui/v2/internal/color"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

var _ core.Widget = (*PopUp)(nil)

// PopUp is a widget that can float above the user interface.
// It wraps any standard elements with padding and a shadow.
// If it is modal then the shadow will cover the entire canvas it hovers over and block interactions.
type PopUp struct {
	BaseWidget

	content core.CanvasObject
	canvas  core.Canvas

	onDismissed        func()
	dismissedListeners listen.List[func()]

	innerPos          geo.Position
	innerPosMoved     bool // true if Move was called explicitly
	innerSize         geo.Size
	drawnPos          geo.Position // where the last layout drew the pop-up's background
	drawnSize         geo.Size     // and its size; zero before the first layout (#1996)
	sizeShare         geo.Size     // per axis, above 0: that fraction of the usable area replaces innerSize (#1697)
	maxSize           geo.Size     // per axis, above 0: the most the pop-up may take, content included (#1697)
	modal             bool
	modalDismissOnTap bool    // when true, modal popups dismiss on outside tap (for drawers)
	passThrough       bool    // when true, input outside the content passes to the UI beneath (pre-rebrand tracker #569)
	coverTop          float32 // how far below the top of its room the scrim and input barrier begin; above it the UI beneath gets input (a drawer below a header, #1171)
	overlayShown      bool
	bgColor           color.Color           // custom background color; nil = use bgName
	bgName            bellui.ThemeColorName // the background's role in the theme; none = SurfaceContainerLow
	noPadding         bool                  // when true, skip inner padding (used for tooltips)
	edgeToEdge        bool                  // the host places it against the canvas's edges, under the system bars, and slides it in from beyond them (a drawer, a bottom sheet): the layout keeps its size to the canvas and its position as set (#2003)
	noDismissOnTap    bool                  // when true, outside taps don't dismiss (for snackbars)
	isHiding          bool                  // true during hide animation — absorb taps, don't act
	showAnim          *bellui.Animation
	hideAnim          *bellui.Animation
	hidingAbove       []core.CanvasObject // overlays above this one when it began to close; they go when it goes
	aboveNoted        bool                // hidingAbove is set for the close in progress (noteAbove)
	opacity           float32             // 0.0–1.0 for animation; 1.0 when fully visible
	// onRefresh, when set, runs first in each refresh and layout, before the
	// content is laid out. Every driver tells an open pop-up its canvas was resized by
	// refreshing it, so a host that places the pop-up from the canvas's
	// geometry, as a navigation drawer does, places it again here (#1467). It
	// sets the fields it changes directly: Move and Resize would refresh again.
	onRefresh func()
}

// Content is the object the pop-up shows.
//
// Since: 2.0
func (p *PopUp) Content() core.CanvasObject {
	own.Check()
	return p.content
}

// SetContent sets the object the pop-up shows. An open pop-up keeps the size
// given to Resize, and grows when the content needs more.
//
// Since: 2.0
func (p *PopUp) SetContent(content core.CanvasObject) {
	own.Check()
	if sameObject(p.content, content) {
		return
	}
	p.content = content
	p.stateChanged(tree.Layout)
}

// Canvas is the canvas the pop-up is shown on. It is the one it was made for.
//
// Since: 2.0
func (p *PopUp) Canvas() core.Canvas {
	own.Check()
	return p.canvas
}

// OnDismissed is the handler [PopUp.SetOnDismissed] set, or nil.
//
// Since: 2.0
func (p *PopUp) OnDismissed() func() {
	own.Check()
	return p.onDismissed
}

// SetOnDismissed sets the one function to call when the user dismisses the
// pop-up: by pressing Escape (see [PopUp.DismissOnEscape]), by tapping or
// secondary-tapping outside the content when that dismisses it, or with the
// accessibility dismiss action, in place of the one it had. It belongs to whoever
// makes the widget; other code uses [PopUp.AddDismissedListener].
//
// With a handler the pop-up doesn't hide by itself: whoever sets one has a close
// path of its own, as a dialog with a result to report does, and hides the pop-up
// in it. Calling Hide from code does not run it.
//
// Since: 2.0
func (p *PopUp) SetOnDismissed(dismissed func()) {
	own.Check()
	p.onDismissed = dismissed
}

// AddDismissedListener adds a function to call when the user dismisses the
// pop-up: by pressing Escape (see [PopUp.DismissOnEscape]), by tapping or
// secondary-tapping outside the content when that dismisses it, or with the
// accessibility dismiss action, after the handler and the listeners added before.
// The function it returns removes it.
//
// Since: 2.0
func (p *PopUp) AddDismissedListener(dismissed func()) (remove func()) {
	own.Check()
	return p.dismissedListeners.Add(dismissed)
}

// Hide this widget, if it was previously visible
func (p *PopUp) Hide() {
	if p.showAnim != nil {
		p.showAnim.Stop()
	}

	p.isHiding = true

	if p.overlayShown && bellui.CurrentApp().Settings().ShowAnimations() {
		if p.hideAnim != nil {
			p.hideAnim.Stop()
		}
		p.noteAbove()
		p.hideAnim = bellui.NewAnimation(canvas.DurationShort2, func(done float32) {
			p.opacity = 1 - done
			p.Refresh()
			if done >= 1.0 {
				p.finishHide()
			}
		})
		p.hideAnim.Curve = bellui.AnimationEaseStandardAccelerate
		p.hideAnim.Start()
		return
	}

	p.noteAbove()
	p.finishHide()
}

// PassesInputThrough marks pass-through pop-ups (transient surfaces like
// Toast and Snackbar, pre-rebrand tracker #569) as input-transparent for the driver hit tests
// and the canvas focus routing: taps, scrolls and keyboard input outside
// the content reach the UI beneath as if the pop-up were not there, per the
// MD3 rule that transient notifications never block interaction. Taps on
// the content itself (a Snackbar's action button) still work.
func (p *PopUp) PassesInputThrough() bool {
	return p.passThrough
}

// PassesInputThroughAt reports whether the pop-up leaves the canvas position
// pos to the UI beneath it: above the top it covers from, set for a drawer
// that opens below a header (#1171). There the driver hit tests skip the
// pop-up entirely, so a tap reaches the header and does not dismiss it.
func (p *PopUp) PassesInputThroughAt(pos geo.Position) bool {
	return p.coverTop > 0 && pos.Y < p.room().Pos.Y+p.coverTop
}

// room is where the pop-up may show: its canvas, or the page around that.
func (p *PopUp) room() geo.Rectangle { return driver.PopUpRoom(p.canvas) }

// PlacedOnCanvas reports whether the pop-up keeps its place on the canvas: a
// dialog, or what a host places again when the canvas changes (onRefresh). Any
// other was shown at something in the content.
func (p *PopUp) PlacedOnCanvas() bool { return p.modal || p.onRefresh != nil }

// removeNow takes the pop-up off its canvas at once, ending any show or hide
// animation in progress, so it cannot later remove overlays added above it.
func (p *PopUp) removeNow() {
	if p.showAnim != nil {
		p.showAnim.Stop()
	}
	if p.hideAnim != nil {
		p.hideAnim.Stop()
	}
	p.noteAbove()
	p.finishHide()
}

// showing reports whether the pop-up is on its canvas, and not on its way off it.
// p may be nil.
func (p *PopUp) showing() bool { return p != nil && p.overlayShown && !p.isHiding }

// setModal makes the pop-up a modal one, or not, also while it is open. Another
// renderer draws the other kind, so the pop-up lets go of the one it has.
func (p *PopUp) setModal(modal bool) {
	if p.modal == modal {
		return
	}
	p.modal = modal
	cache.DestroyRenderer(p)
	p.Refresh()
}

// orEmpty is o, or an empty container when there is none.
func orEmpty(o core.CanvasObject) core.CanvasObject {
	if o == nil {
		return bellui.NewContainer(nil)
	}
	return o
}

// overlayRenderer is the renderer of a widget that is shown over a canvas, by a
// pop-up. Where the widget is put it takes no room and draws nothing.
type overlayRenderer struct{ widget.BaseRenderer }

func (overlayRenderer) Layout(geo.Size)   {}
func (overlayRenderer) MinSize() geo.Size { return geo.Size{} }
func (overlayRenderer) Refresh()          {}

// background is the color of the surface under the content.
func (p *PopUp) background(th bellui.Theme, v bellui.ThemeVariant) color.Color {
	switch {
	case p.bgColor != nil:
		return p.bgColor
	case p.bgName != "":
		return th.Color(p.bgName, v)
	}
	return th.Color(theme.ColorNameSurfaceContainerLow, v)
}

func (p *PopUp) finishHide() {
	if p.overlayShown {
		p.removeOverlay()
		p.overlayShown = false
	}
	p.forgetAbove()
	p.isHiding = false
	p.opacity = 0
	p.BaseWidget.Hide()
}

// overlaySubset is the part of an overlay stack that removes one overlay and
// keeps those above it. The drivers' stacks have it (#1038).
type overlaySubset interface {
	RemoveOnly(core.CanvasObject)
}

// overlaysAbove lists the overlays above this pop-up on its canvas: the ones
// it may have opened, which go when it goes.
func (p *PopUp) overlaysAbove() []core.CanvasObject {
	if p.passThrough {
		return nil
	}
	list := p.canvas.Overlays().List()
	for i, o := range list {
		if o == p {
			return list[i+1:]
		}
	}
	return nil
}

// noteAbove records which overlays go with this pop-up: the ones above it now.
// The first call of a close decides, and later ones change nothing. Hide calls
// it; a host whose close begins before Hide, as a drawer's does with its slide
// out, calls it then, so that what opens in between stays (#2084).
func (p *PopUp) noteAbove() {
	if p.aboveNoted {
		return
	}
	p.aboveNoted = true
	p.hidingAbove = p.overlaysAbove()
}

// forgetAbove ends what noteAbove began: the pop-up is gone, or shown again.
func (p *PopUp) forgetAbove() {
	p.aboveNoted = false
	p.hidingAbove = nil
}

// removeOverlay takes the pop-up off its canvas. Overlays that were above it
// when Hide began go with it, like the submenu of a menu or a dialog's open
// Select. Overlays added during its fade-out stay: a pop-up shown meanwhile, a
// replacing snackbar or a dialog, is not the hiding one's to remove (#1038). A
// pass-through pop-up (a toast or a snackbar) opens nothing, so it removes only
// itself. A stack without RemoveOnly drops everything above the pop-up, as
// core.OverlayStack.Remove does.
func (p *PopUp) removeOverlay() {
	stack := p.canvas.Overlays()
	only, ok := stack.(overlaySubset)
	if !ok {
		stack.Remove(p)
		return
	}
	for i := len(p.hidingAbove) - 1; i >= 0; i-- {
		only.RemoveOnly(p.hidingAbove[i])
	}
	only.RemoveOnly(p)
}

// Move the widget to a new position. A PopUp position is absolute to the top, left of its canvas.
// For PopUp this actually moves the content so checking Position() will not return the same value as is set here.
func (p *PopUp) Move(pos geo.Position) {
	p.innerPos = pos
	p.innerPosMoved = true
	if p.overlayShown {
		p.Refresh()
	}
}

// Resize changes the size of the PopUp's content.
// PopUps always have the size of their canvas, but this call updates the
// size of the content portion.
func (p *PopUp) Resize(size geo.Size) {
	p.innerSize = size
	// The canvas size might not have changed and therefore the Resize won't trigger a layout.
	// Until we have a widget.Relayout() or similar, the renderer's refresh will do the re-layout.
	p.Refresh()
}

// SetSizeShare asks, on each axis where share is above 0, for that fraction
// of the canvas's usable area (Canvas.InteractiveArea: inside the system bars
// and above an on-screen keyboard) instead of the size given to Resize. An
// axis at 0 keeps the size from Resize. The share is worked out again at every
// layout, so the pop-up follows a rotation, a window resize or a keyboard.
// The size includes the pop-up's padding, as Resize's does.
//
// Since: 1.9
func (p *PopUp) SetSizeShare(share geo.Size) {
	own.Check()
	if p.sizeShare == share {
		return
	}
	p.sizeShare = share
	p.Refresh()
}

// SetMaxSize caps the pop-up, on each axis where max is above 0: it is no
// larger than that, whatever Resize or SetSizeShare asked for and whatever
// its content's minimum size, as the canvas caps it too. An axis at 0 has no
// cap of its own. The size includes the pop-up's padding, as Resize's does.
//
// Since: 1.9
func (p *PopUp) SetMaxSize(max geo.Size) {
	own.Check()
	if p.maxSize == max {
		return
	}
	p.maxSize = max
	p.Refresh()
}

// refitKeepingTop lays the pop-up out again after its content changed size.
// Its top edge stays where it was drawn while the pop-up fits below it, and
// otherwise moves up just enough, so what the user just tapped near the top
// doesn't jump (#2008). A pop-up that is not shown is left alone.
func (p *PopUp) refitKeepingTop() {
	tree.CatchUp(p) // so that it is drawn where it was moved to last
	if !p.overlayShown || p.drawnSize.IsZero() {
		return
	}
	top := p.drawnPos
	room := p.room()
	if h, bottom := p.MinSize().Height, room.Pos.Y+room.Size.Height; top.Y+h > bottom {
		top.Y = max(room.Pos.Y, bottom-h)
	}
	p.Move(top)
}

// wantedSize is the size the pop-up asks for in a usable area of the given
// size: the size from Resize, with the axes SetSizeShare names replaced by
// their share of the area, then grown to what the content needs and held to the
// cap from SetMaxSize. The height the content needs is the one at the width it
// gets, which is widest at most.
func (p *PopUp) wantedSize(area geo.Size, widest float32) geo.Size {
	size := p.innerSize
	if p.sizeShare.Width > 0 {
		size.Width = p.sizeShare.Width * area.Width
	}
	if p.sizeShare.Height > 0 {
		size.Height = p.sizeShare.Height * area.Height
	}
	size.Width = max(size.Width, p.MinSize().Width)
	if p.maxSize.Width > 0 {
		size.Width = min(size.Width, p.maxSize.Width)
	}
	size.Height = max(size.Height, p.HeightForWidth(min(size.Width, widest)))
	if p.maxSize.Height > 0 {
		size.Height = min(size.Height, p.maxSize.Height)
	}
	return size
}

// Show this pop-up as overlay if not already shown.
func (p *PopUp) Show() {
	p.show(bellui.CurrentApp().Settings().ShowAnimations())
}

// showInPlace shows the pop-up at pos at once, without the fade in, for a host
// that puts it where an open one already is (#2089).
func (p *PopUp) showInPlace(pos geo.Position) {
	p.Move(pos)
	p.show(false)
}

func (p *PopUp) show(fade bool) {
	if p.hideAnim != nil {
		p.hideAnim.Stop()
	}
	p.forgetAbove()
	p.isHiding = false // shown again while it faded out: it takes input again

	if !p.overlayShown {
		p.canvas.Overlays().Add(p)
		p.overlayShown = true
	}

	if fade {
		p.opacity = 0
		p.BaseWidget.Show()
		p.Refresh()
		if p.showAnim != nil {
			p.showAnim.Stop()
		}
		p.showAnim = bellui.NewAnimation(canvas.DurationShort3, func(done float32) {
			p.opacity = done
			p.Refresh()
		})
		p.showAnim.Curve = bellui.AnimationEaseStandardDecelerate
		p.showAnim.Start()
	} else {
		p.opacity = 1
		p.Refresh()
		p.BaseWidget.Show()
	}
}

// ShowAtPosition shows this pop-up at the given position.
func (p *PopUp) ShowAtPosition(pos geo.Position) {
	p.Move(pos)
	p.Show()
}

// ShowAtRelativePosition shows this pop-up at the given position relative to stated object.
//
// Since: 1.0
func (p *PopUp) ShowAtRelativePosition(rel geo.Position, to core.CanvasObject) {
	withRelativePosition(rel, to, p.ShowAtPosition)
}

// AccessibleRole returns [core.RoleDialog] for modal pop-ups and
// [core.RoleGroup] otherwise. Dialogs, sheets and drawers are all built on
// modal pop-ups, so this gives each of them a dialog container node; the
// pop-up's content provides its own semantics as child nodes.
func (p *PopUp) AccessibleRole() core.AccessibleRole {
	if p.modal {
		return core.RoleDialog
	}
	return core.RoleGroup
}

// AccessibleLabel returns an empty string; the content names itself.
func (p *PopUp) AccessibleLabel() string { return "" }

// AccessibleState reports the modal state.
func (p *PopUp) AccessibleState() core.AccessibleState {
	if p.modal {
		return core.StateModal
	}
	return 0
}

// AccessibleActions returns the "dismiss" action for pop-ups that dismiss
// on an outside tap.
func (p *PopUp) AccessibleActions() []core.AccessibleAction {
	if p.noDismissOnTap || (p.modal && !p.modalDismissOnTap) {
		return nil
	}
	return []core.AccessibleAction{{Name: core.ActionDismiss, Description: "Dismiss the pop-up"}}
}

// PerformAccessibleAction dismisses the pop-up, mirroring an outside tap.
func (p *PopUp) PerformAccessibleAction(name string) {
	if name != core.ActionDismiss || p.isHiding {
		return
	}
	if p.noDismissOnTap || (p.modal && !p.modalDismissOnTap) {
		return
	}
	p.dismiss()
}

// dismiss responds to a user-initiated dismissal: it runs the handler when there
// is one, and hides the pop-up otherwise. Then it tells the listeners.
func (p *PopUp) dismiss() {
	if p.onDismissed != nil {
		p.onDismissed()
	} else {
		p.Hide()
	}
	p.dismissedListeners.Each(func(dismissed func()) { dismissed() })
}

// DismissOnEscape closes the pop-up because the user pressed Escape, reporting
// whether it did.
//
// Unlike an outside tap this is not blocked by being modal — Escape is how a
// user cancels a dialog, and every canvas dialog is a modal pop-up. What does
// block it is a pop-up that manages its own dismissal (a snackbar) or one that
// is not an input surface at all (a toast, a tooltip): those keep counting down
// and leave the key to whatever is beneath them.
//
// Since: 1.0
func (p *PopUp) DismissOnEscape() bool {
	if p.isHiding || p.noDismissOnTap || p.passThrough || !p.Visible() {
		return false
	}

	p.dismiss()
	return true
}

// Tapped is called when the user taps the popUp.
// If not modal and the tap is outside the content area, then dismiss this widget
func (p *PopUp) Tapped(e *event.PointEvent) {
	if p.isHiding {
		return // absorb tap during hide animation, don't pass through
	}
	if p.noDismissOnTap || p.isInsideContent(e.Position) {
		return
	}
	if !p.modal || p.modalDismissOnTap {
		p.dismiss()
	}
}

// TappedSecondary is called when the user right/alt taps the popUp.
// If not modal and the tap is outside the content area, then dismiss this widget
func (p *PopUp) TappedSecondary(e *event.PointEvent) {
	if p.isHiding {
		return
	}
	if p.noDismissOnTap || p.isInsideContent(e.Position) {
		return
	}
	if !p.modal || p.modalDismissOnTap {
		p.dismiss()
	}
}

// MinSize returns the size that this widget should not shrink below
func (p *PopUp) MinSize() geo.Size {
	p.ExtendBaseWidget(p)
	return p.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (p *PopUp) HeightForWidth(width float32) float32 {
	p.ExtendBaseWidget(p)
	return p.BaseWidget.HeightForWidth(width)
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (p *PopUp) CreateRenderer() core.WidgetRenderer {
	th := p.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	p.ExtendBaseWidget(p)
	background := canvas.NewRectangle(p.background(th, v))
	background.SetCornerRadius(th.Size(theme.SizeNameShapeLarge))
	if p.modal {
		underlay := canvas.NewRectangle(th.Color(theme.ColorNameScrim, v))
		r := &modalPopUpRenderer{
			ShadowingRenderer: widget.NewShadowingRenderer(nil, widget.DialogLevel),
			popUpBaseRenderer: popUpBaseRenderer{popUp: p, background: background},
			underlay:          underlay,
		}
		r.syncContent(r.ShadowingRenderer, underlay, background)
		return r
	}
	r := &popUpRenderer{
		ShadowingRenderer: widget.NewShadowingRenderer(nil, widget.PopUpLevel),
		popUpBaseRenderer: popUpBaseRenderer{popUp: p, background: background},
	}
	r.syncContent(r.ShadowingRenderer, background)
	return r
}

// isInsideContent reports whether pos falls on the pop-up as it is drawn.
// That is where the last layout put its background, which is not always
// where Move and Resize asked: a pop-up never resized is drawn at its
// content's minimum size, the layout pulls one back inside the canvas, and it
// centres a modal one that was never moved (#1996). Before the first layout
// the requested rectangle is all there is.
func (p *PopUp) isInsideContent(pos geo.Position) bool {
	tree.CatchUp(p)
	at, size := p.drawnPos, p.drawnSize
	if size.IsZero() {
		at, size = p.innerPos, p.innerSize
	}
	return pos.X >= at.X && pos.Y >= at.Y &&
		pos.X <= at.X+size.Width &&
		pos.Y <= at.Y+size.Height
}

// ShowPopUpAtPosition creates a new popUp for the specified content at the specified absolute position.
// It will then display the popup on the passed canvas.
func ShowPopUpAtPosition(content core.CanvasObject, canvas core.Canvas, pos geo.Position) {
	newPopUp(content, canvas).ShowAtPosition(pos)
}

// ShowPopUpAtRelativePosition shows a new popUp for the specified content at the given position relative to stated object.
// It will then display the popup on the passed canvas.
//
// Since: 1.0
func ShowPopUpAtRelativePosition(content core.CanvasObject, canvas core.Canvas, rel geo.Position, to core.CanvasObject) {
	withRelativePosition(rel, to, func(pos geo.Position) {
		ShowPopUpAtPosition(content, canvas, pos)
	})
}

func newPopUp(content core.CanvasObject, canvas core.Canvas) *PopUp {
	ret := &PopUp{content: content, canvas: canvas, modal: false}
	ret.ExtendBaseWidget(ret)
	return ret
}

func newPopUpWithBgColor(content core.CanvasObject, canvas core.Canvas, bg color.Color) *PopUp {
	ret := &PopUp{content: content, canvas: canvas, modal: false, bgColor: bg, noPadding: true}
	ret.ExtendBaseWidget(ret)
	return ret
}

// NewPopUp creates a new popUp for the specified content on the passed canvas.
// It is not shown until Show is called; use ShowPopUp to create and show in one call.
func NewPopUp(content core.CanvasObject, canvas core.Canvas) *PopUp {
	return newPopUp(content, canvas)
}

// ShowPopUp creates a new popUp for the specified content and displays it on the passed canvas.
func ShowPopUp(content core.CanvasObject, canvas core.Canvas) {
	newPopUp(content, canvas).Show()
}

func newModalPopUp(content core.CanvasObject, canvas core.Canvas) *PopUp {
	p := &PopUp{content: content, canvas: canvas, modal: true}
	p.ExtendBaseWidget(p)
	return p
}

// NewModalPopUp creates a new modal popUp for the specified content on the passed canvas.
// It is not shown until Show is called; use ShowModalPopUp to create and show in one call.
// A modal PopUp blocks interactions with underlying elements, covered with a semi-transparent overlay.
func NewModalPopUp(content core.CanvasObject, canvas core.Canvas) *PopUp {
	return newModalPopUp(content, canvas)
}

// ShowModalPopUp creates a new popUp for the specified content and displays it on the passed canvas.
// A modal PopUp blocks interactions with underlying elements, covered with a semi-transparent overlay.
func ShowModalPopUp(content core.CanvasObject, canvas core.Canvas) {
	p := newModalPopUp(content, canvas)
	p.Show()
}

type popUpBaseRenderer struct {
	popUp      *PopUp
	background *canvas.Rectangle
	content    core.CanvasObject // the pop-up's, or none when it has none
	none       *bellui.Container
}

// syncContent takes the pop-up's content over, to draw it after the objects in
// behind, and reports whether it is another one.
func (r *popUpBaseRenderer) syncContent(s *widget.ShadowingRenderer, behind ...core.CanvasObject) bool {
	content := r.popUp.content
	if content == nil {
		if r.none == nil {
			r.none = bellui.NewContainer(nil)
		}
		content = r.none
	}
	if sameObject(r.content, content) {
		return false
	}
	r.content = content
	s.SetObjects(append(behind, content))
	return true
}

// placedByHost lets the host of the pop-up place it. A canvas lays the pop-up out
// without a refresh when what it shows needs another size.
func (r *popUpBaseRenderer) placedByHost() {
	if r.popUp.onRefresh != nil {
		r.popUp.onRefresh()
	}
}

func (r *popUpBaseRenderer) padding() geo.Size {
	if r.popUp.noPadding {
		return geo.NewSquareSize(0)
	}
	th := r.popUp.Theme()
	return geo.NewSquareSize(th.Size(theme.SizeNameInnerPadding))
}

// HeightForWidth is the height of the surface that holds the content, as
// MinSize is its size, though the pop-up itself covers the canvas.
func (r *popUpBaseRenderer) HeightForWidth(width float32) float32 {
	pad := r.padding()
	return r.content.HeightForWidth(width-pad.Width) + pad.Height
}

func (r *popUpBaseRenderer) offset() geo.Position {
	if r.popUp.noPadding {
		return geo.NewPos(0, 0)
	}
	th := r.popUp.Theme()
	return geo.NewSquareOffsetPos(th.Size(theme.SizeNameInnerPadding) / 2)
}

type popUpRenderer struct {
	*widget.ShadowingRenderer
	popUpBaseRenderer

	// areaPos and areaSize are the canvas's interactive area at the last
	// layout, so a change in it (a keyboard, a rotation) lays out again.
	areaPos  geo.Position
	areaSize geo.Size
}

func (r *popUpRenderer) Layout(_ geo.Size) {
	r.placedByHost()
	areaPos, area := r.popUp.canvas.InteractiveArea()
	r.areaPos, r.areaSize = areaPos, area
	pad := r.padding()

	// The pop-up stays inside the interactive area, not just the window: on a
	// phone the window runs under the status bar, the gesture bar and an
	// on-screen keyboard (#2003). It is moved the least distance that does it.
	// A surface its host places against the edges is no larger than the
	// canvas, and stays where the host put it: it slides in from beyond an
	// edge, as a modal pop-up placed with Move does.
	var innerSize geo.Size
	innerPos := r.popUp.innerPos
	if r.popUp.edgeToEdge {
		innerSize = r.popUp.wantedSize(area, r.widest(area)).Min(r.popUp.room().Size)
	} else {
		innerSize = r.popUp.wantedSize(area, r.widest(area)).Min(area)
		innerPos = keepInside(innerPos, innerSize, areaPos, area)
	}
	r.content.Resize(innerSize.Subtract(pad))
	r.content.Move(innerPos.Add(r.offset()))

	r.background.Resize(innerSize)
	r.background.Move(innerPos)
	r.popUp.drawnPos, r.popUp.drawnSize = innerPos, innerSize
	r.LayoutShadow(innerSize, innerPos)
}

// widest is the width Layout holds the pop-up to.
func (r *popUpRenderer) widest(area geo.Size) float32 {
	if r.popUp.edgeToEdge {
		return r.popUp.room().Size.Width
	}
	return area.Width
}

func (r *popUpRenderer) MinSize() geo.Size {
	return r.content.MinSize().Add(r.padding())
}

func (r *popUpRenderer) Refresh() {
	r.placedByHost()
	th := r.popUp.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	bgColor := r.popUp.background(th, v)
	// Apply popup opacity for entrance/exit animation.
	if r.popUp.opacity < 1 && r.popUp.opacity >= 0 {
		nr, ng, nb, na := col.ToNRGBA(bgColor)
		a := float32(na) * r.popUp.opacity
		bgColor = color.NRGBA{R: uint8(nr), G: uint8(ng), B: uint8(nb), A: uint8(a)}
	}
	r.background.SetFillColor(bgColor)
	r.background.SetCornerRadius(th.Size(theme.SizeNameShapeLarge))
	swapped := r.syncContent(r.ShadowingRenderer, r.background)
	// Before it is measured: another theme or text shows in its size only then.
	r.content.Refresh()
	areaPos, area := r.popUp.canvas.InteractiveArea()
	wanted := r.popUp.wantedSize(area, r.widest(area))
	expectedContentSize := wanted.Subtract(r.padding())
	shouldRelayout := swapped || r.content.Size() != expectedContentSize
	if areaPos != r.areaPos || area != r.areaSize {
		shouldRelayout = true // a keyboard opened or closed, or the bars moved
	}

	if r.background.Size() != wanted || r.background.Position() != r.popUp.innerPos || shouldRelayout {
		r.Layout(r.popUp.Size())
	}
	if r.popUp.canvas.Size() != r.popUp.BaseWidget.Size() {
		r.popUp.BaseWidget.Resize(r.popUp.canvas.Size())
	}
	r.background.Refresh()
	r.ShadowingRenderer.RefreshShadow()
}

type modalPopUpRenderer struct {
	*widget.ShadowingRenderer
	popUpBaseRenderer
	underlay *canvas.Rectangle

	// The canvas's interactive area at the last layout. It shrinks when a
	// mobile keyboard opens, and the content is laid out again inside it.
	areaPos  geo.Position
	areaSize geo.Size
}

// Layout covers the canvas with the scrim, from the cover top down, and
// places the content. Content
// with no explicit position is centred on the canvas and then kept inside the
// canvas's interactive area, the part not under a notch, a system bar or an
// on-screen keyboard: a dialog moves up above the keyboard its own field
// opened, and shrinks to fit there (#654). Content placed with Move, such as
// a navigation drawer that covers the whole edge, keeps its position.
//
// On a web page all of that is the page in view, not the canvas (#2129).
func (r *modalPopUpRenderer) Layout(geo.Size) {
	r.placedByHost()
	room := r.popUp.room()
	canvasSize := room.Size
	// The scrim covers the canvas from the pop-up's cover top down: all of
	// it, unless a drawer leaves a header above uncovered (#1171).
	coverTop := min(r.popUp.coverTop, canvasSize.Height)
	r.underlay.Move(room.Pos.AddXY(0, coverTop))
	r.underlay.Resize(canvasSize.SubtractWidthHeight(0, coverTop))
	r.areaPos, r.areaSize = r.popUp.canvas.InteractiveArea()

	padding := r.padding()
	// The content's minimum size, the share and the cap are all in
	// wantedSize; the cap wins over the minimum, as the area does below.
	innerSize := r.popUp.wantedSize(r.areaSize, r.widest(r.areaSize))
	size := innerSize.Subtract(padding)

	var pos geo.Position
	if r.popUp.innerPosMoved {
		// Explicit position requested via Move/ShowAtPosition.
		size = size.Min(canvasSize.Subtract(padding))
		pos = r.popUp.innerPos.Add(r.offset())
	} else {
		size = size.Min(r.areaSize.Subtract(padding))
		pos = room.Pos.AddXY((canvasSize.Width-size.Width)/2, (canvasSize.Height-size.Height)/2)
		pos = keepInside(pos, size, r.areaPos.Add(r.offset()), r.areaSize.Subtract(padding))
	}
	r.content.Move(pos)
	r.content.Resize(size)

	innerPos := pos.Subtract(r.offset())
	r.background.Move(innerPos)
	r.background.Resize(size.Add(padding))
	r.popUp.drawnPos, r.popUp.drawnSize = innerPos, size.Add(padding)
	r.LayoutShadow(innerSize, innerPos)
}

// keepInside moves a box of size at pos the least distance that puts it inside
// the area at areaPos of areaSize, which is at least as big.
func keepInside(pos geo.Position, size geo.Size, areaPos geo.Position, areaSize geo.Size) geo.Position {
	clamp := func(v, lo, extent, length float32) float32 {
		return max(lo, min(v, lo+extent-length))
	}
	return geo.NewPos(
		clamp(pos.X, areaPos.X, areaSize.Width, size.Width),
		clamp(pos.Y, areaPos.Y, areaSize.Height, size.Height),
	)
}

// widest is the width Layout holds the pop-up to.
func (r *modalPopUpRenderer) widest(area geo.Size) float32 {
	if r.popUp.innerPosMoved {
		return r.popUp.room().Size.Width
	}
	return area.Width
}

func (r *modalPopUpRenderer) MinSize() geo.Size {
	return r.content.MinSize().Add(r.padding())
}

func (r *modalPopUpRenderer) Refresh() {
	r.placedByHost()
	th := r.popUp.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	// Apply popup opacity for entrance/exit animation.
	scrimColor := th.Color(theme.ColorNameScrim, v)
	bgColor := r.popUp.background(th, v)
	if r.popUp.opacity < 1 && r.popUp.opacity >= 0 {
		sr, sg, sb, sa := col.ToNRGBA(scrimColor)
		scrimColor = color.NRGBA{R: uint8(sr), G: uint8(sg), B: uint8(sb), A: uint8(float32(sa) * r.popUp.opacity)}
		br, bg2, bb, ba := col.ToNRGBA(bgColor)
		bgColor = color.NRGBA{R: uint8(br), G: uint8(bg2), B: uint8(bb), A: uint8(float32(ba) * r.popUp.opacity)}
	}
	r.underlay.SetFillColor(scrimColor)
	r.background.SetFillColor(bgColor)
	r.background.SetCornerRadius(th.Size(theme.SizeNameShapeLarge))
	swapped := r.syncContent(r.ShadowingRenderer, r.underlay, r.background)
	// Before it is measured: another theme or text shows in its size only then.
	r.content.Refresh()
	areaPos, areaSize := r.popUp.canvas.InteractiveArea()
	wanted := r.popUp.wantedSize(areaSize, r.widest(areaSize))
	expectedContentSize := wanted.Subtract(r.padding())
	shouldLayout := swapped || r.content.Size() != expectedContentSize
	if areaPos != r.areaPos || areaSize != r.areaSize {
		shouldLayout = true // a keyboard opened or closed
	}

	if r.background.Size() != wanted || r.background.Position() != r.popUp.innerPos || shouldLayout {
		r.Layout(r.popUp.Size())
	}
	if r.popUp.canvas.Size() != r.popUp.BaseWidget.Size() {
		r.popUp.BaseWidget.Resize(r.popUp.canvas.Size())
	}
	r.background.Refresh()
	// The scrim's colour fades with the entrance and exit animations, and it
	// covers the canvas, far past the content: unrefreshed, partial repaint
	// redrew it only where the content changed (#605).
	r.underlay.Refresh()
}

// themeOn is the theme of what is shown on c without a widget to ask: the
// canvas's own, on a web page, or the app's (#2129).
func themeOn(c core.Canvas) bellui.Theme {
	if th := cache.CanvasTheme(c); th != nil {
		return th
	}
	return theme.Current()
}

func withRelativePosition(rel geo.Position, to core.CanvasObject, f func(position geo.Position)) {
	d := bellui.CurrentApp().Driver()
	if d.CanvasForObject(to) == nil {
		bellui.LogError("Could not locate parent object to display relative to", nil)
		f(rel)
		return
	}

	f(bellui.AbsolutePositionForPoint(to, rel))
}

// SetPadded controls whether the pop-up surrounds its content with inner
// padding and positions it accordingly. Disable for content that draws its
// own chrome, such as a container.InnerWindow.
func (p *PopUp) SetPadded(padded bool) {
	own.Check()
	if p.noPadding == !padded {
		return
	}
	p.noPadding = !padded
	// Not stateChanged, which does nothing before the pop-up is drawn: a dialog's
	// MinSize is asked for then, and its height settles once it is laid out.
	p.Refresh()
}
