package widget

import (
	"image/color"
	"sync"
	"time"

	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/accessibility"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/theme"
)

const defaultToastDuration = 3 * time.Second

// ShowToast shows a transient notification at the bottom of the canvas.
// The toast auto-dismisses after 3 seconds.
//
// Since: 1.0
func ShowToast(text string, c core.Canvas) *Toast {
	return ShowToastWithImportance(text, MediumImportance, c)
}

// ShowToastWithImportance shows a styled transient notification at the bottom of the canvas.
// The returned Toast can be used to dismiss the notification early; its
// auto-dismiss timer keeps running otherwise, so callers that tear the
// canvas down before Duration elapses (e.g. tests) should call Dismiss.
//
// Since: 1.0
func ShowToastWithImportance(text string, importance Importance, c core.Canvas) *Toast {
	t := newToast(text, importance, c)
	t.Show()
	return t
}

var _ core.Accessible = (*Toast)(nil)

// AccessibleRole returns [core.RoleStatus].
func (t *Toast) AccessibleRole() core.AccessibleRole { return core.RoleStatus }

// AccessibleLabel returns the toast text.
func (t *Toast) AccessibleLabel() string { return t.text }

// Toast is a transient notification that appears briefly and auto-dismisses.
//
// Since: 1.0
type Toast struct {
	BaseWidget

	text       string
	importance Importance
	duration   time.Duration

	canvas     core.Canvas
	popUp      *PopUp
	shownAt    time.Time
	timer      *time.Timer
	mu         sync.Mutex
	dismissing bool
	direction  bellui.Direction // SetDirection's
}

func newToast(text string, importance Importance, c core.Canvas) *Toast {
	t := &Toast{
		text:       text,
		importance: importance,
		duration:   defaultToastDuration,
		canvas:     c,
	}
	t.ExtendBaseWidget(t)
	return t
}

// Text is the message.
//
// Since: 2.0
func (t *Toast) Text() string {
	own.Check()
	return t.text
}

// SetText sets the message. A toast that is showing changes with it, and a screen
// reader reads the new one out.
//
// Since: 2.0
func (t *Toast) SetText(text string) {
	own.Check()
	if t.text == text {
		return
	}
	t.text = text
	if p := t.showing(); p != nil {
		p.stateChanged(tree.Layout)
		t.announce()
	}
}

// Importance is what the message is about, which its colors show.
//
// Since: 2.0
func (t *Toast) Importance() Importance {
	own.Check()
	return t.importance
}

// SetImportance sets what the message is about, which its colors show.
//
// Since: 2.0
func (t *Toast) SetImportance(importance Importance) {
	own.Check()
	if t.importance == importance {
		return
	}
	t.importance = importance
	if p := t.showing(); p != nil {
		p.stateChanged(tree.Paint)
	}
}

// Duration is how long the toast stays after it was shown.
//
// Since: 2.0
func (t *Toast) Duration() time.Duration {
	own.Check()
	return t.duration
}

// SetDuration sets how long the toast stays after it was shown: 3 seconds unless
// set, or when it is 0. A toast that is showing goes when it has been there for
// that long, which is at once when it has been already.
//
// Since: 2.0
func (t *Toast) SetDuration(duration time.Duration) {
	own.Check()
	if t.duration == duration {
		return
	}
	t.duration = duration
	if p := t.showing(); p != nil {
		t.startTimer(p)
	}
}

// showing is the pop-up of a toast that is on its canvas, or nil.
func (t *Toast) showing() *PopUp {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.popUp
}

// Show displays the toast on the canvas and starts the auto-dismiss timer. One
// that is showing already starts again.
func (t *Toast) Show() {
	if t.canvas == nil {
		return
	}

	bg := canvas.NewRectangle(color.Transparent)
	label := canvas.NewText("", color.Transparent)
	label.SetAlignment(bellui.TextAlignCenter)
	pad := &toastContentLayout{}
	content := bellui.NewContainer(pad, bg, label)
	look := func() {
		th := t.Theme()
		v := bellui.CurrentApp().Settings().ThemeVariant()
		fgName, bgName := t.colors()
		bg.SetFillColor(th.Color(bgName, v))
		bg.SetCornerRadius(th.Size(theme.SizeNameInputRadius))
		label.SetText(t.text)
		label.SetColor(th.Color(fgName, v))
		label.SetTextSize(th.Size(theme.SizeNameText))
		pad.padding = th.Size(theme.SizeNameInnerPadding)
	}
	look()

	p := NewPopUp(content, t.canvas)
	// A toast is a transient notification, not a dialog: it must not block
	// taps, scrolling or typing aimed at the UI beneath it (pre-rebrand tracker #569).
	p.passThrough = true

	t.mu.Lock()
	before := t.popUp
	t.popUp = p
	t.dismissing = false
	t.shownAt = time.Now()
	driver.ApplyDirection(p, t.direction) // the canvas forgets it when the toast closes (#1746)
	t.mu.Unlock()
	if before != nil {
		before.removeNow()
	}

	p.ShowAtPosition(t.toastPos(content.MinSize()))
	// It stays at the bottom when the canvas or the text changes. Set last, as
	// the call above refreshes the pop-up.
	p.onRefresh = func() {
		look()
		p.innerPos = t.toastPos(content.MinSize())
	}

	t.announce()
	t.startTimer(p)
}

// announce reads the toast out. It auto-dismisses before a screen-reader user
// would discover it in the tree, so the text is pushed as a live-region
// announcement (pre-rebrand tracker #525). Danger and warning toasts interrupt
// current speech; the rest queue politely.
func (t *Toast) announce() {
	assertive := t.importance == DangerImportance || t.importance == WarningImportance
	accessibility.Announce(t.text, assertive)
}

// startTimer dismisses the toast shown as p when its time is over.
func (t *Toast) startTimer(p *PopUp) {
	dur := t.duration
	if dur == 0 {
		dur = defaultToastDuration
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.timer != nil {
		t.timer.Stop()
	}
	t.timer = time.AfterFunc(dur-time.Since(t.shownAt), func() {
		bellui.Do(func() { t.timeOver(p) })
	})
}

// timeOver dismisses the toast shown as p, unless it was shown again since: a
// timer that was stopped too late still gets here.
func (t *Toast) timeOver(p *PopUp) {
	if t.showing() == p {
		t.Dismiss()
	}
}

// Direction is the direction [Toast.SetDirection] set.
//
// Since: 2.0
func (t *Toast) Direction() bellui.Direction {
	own.Check()
	return t.direction
}

// SetDirection sets the direction the toast's text takes, as a
// container.DirectionScope given dir would apply:
// bellui.TextDirectionFirstStrong makes it take its direction from its
// letters, so a message that mixes scripts reads in the order of the language
// it starts in, and DirectionLTR or DirectionRTL sets it. A toast is shown on
// a canvas, outside any scope around the widget that shows it, so a scope
// does not reach it. The default, DirectionAuto, leaves it in the canvas'
// direction. ShowToast shows the toast at once, so call this on the toast it
// returns: a toast already shown takes the direction then.
//
// Since: 1.11
func (t *Toast) SetDirection(dir bellui.Direction) {
	own.Check()
	if t.direction == dir {
		return
	}
	t.mu.Lock()
	t.direction = dir
	p := t.popUp
	t.mu.Unlock()
	if p != nil {
		driver.ApplyDirection(p, dir)
		p.Refresh() // text already laid out takes it when refreshed
	}
}

// Dismiss hides the toast immediately and cancels the auto-dismiss timer.
func (t *Toast) Dismiss() {
	t.mu.Lock()
	if t.dismissing {
		t.mu.Unlock()
		return
	}
	t.dismissing = true
	if t.timer != nil {
		t.timer.Stop()
		t.timer = nil
	}
	p := t.popUp
	t.popUp = nil
	t.mu.Unlock()

	if p != nil {
		p.Hide()
	}
}

// CreateRenderer returns a minimal renderer (Toast is shown via PopUp, not inline).
func (t *Toast) CreateRenderer() core.WidgetRenderer {
	t.ExtendBaseWidget(t)
	return &toastRenderer{toast: t, bg: canvas.NewRectangle(nil)}
}

type toastRenderer struct {
	toast *Toast
	bg    *canvas.Rectangle
}

func (r *toastRenderer) Destroy()                         { r.toast.Dismiss() }
func (r *toastRenderer) Layout(_ geo.Size)                {}
func (r *toastRenderer) MinSize() geo.Size                { return geo.Size{} }
func (r *toastRenderer) Objects() []core.CanvasObject     { return []core.CanvasObject{r.bg} }
func (r *toastRenderer) SetObjects(_ []core.CanvasObject) {}
func (r *toastRenderer) Refresh()                         {}

func (t *Toast) colors() (bellui.ThemeColorName, bellui.ThemeColorName) {
	switch t.importance {
	case DangerImportance:
		return theme.ColorNameForegroundOnError, theme.ColorNameError
	case SuccessImportance:
		return theme.ColorNameForegroundOnSuccess, theme.ColorNameSuccess
	case WarningImportance:
		return theme.ColorNameForegroundOnWarning, theme.ColorNameWarning
	default:
		return theme.ColorNameForeground, theme.ColorNameOverlayBackground
	}
}

func (t *Toast) toastPos(contentSize geo.Size) geo.Position {
	room := driver.PopUpRoom(t.canvas)
	return room.Pos.AddXY(
		max((room.Size.Width-contentSize.Width)/2, 0),
		max(room.Size.Height-contentSize.Height-theme.Padding()*4, 0),
	)
}

// --- toastContentLayout: background fills area, text is padded ---

type toastContentLayout struct {
	padding float32
}

func (l *toastContentLayout) Layout(objects []core.CanvasObject, size geo.Size) {
	if len(objects) < 2 {
		return
	}
	objects[0].Move(geo.NewPos(0, 0))
	objects[0].Resize(size)
	objects[1].Move(geo.NewPos(l.padding, l.padding))
	objects[1].Resize(geo.NewSize(size.Width-l.padding*2, size.Height-l.padding*2))
}

func (l *toastContentLayout) MinSize(objects []core.CanvasObject) geo.Size {
	if len(objects) < 2 {
		return geo.NewSize(0, 0)
	}
	textMin := objects[1].MinSize()
	return geo.NewSize(textMin.Width+l.padding*2, textMin.Height+l.padding*2)
}

func (l *toastContentLayout) HeightForWidth(objects []core.CanvasObject, width float32) float32 {
	if len(objects) < 2 {
		return 0
	}
	return objects[1].HeightForWidth(width-l.padding*2) + l.padding*2
}
