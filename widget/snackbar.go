package widget

import (
	"sync"
	"time"

	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/accessibility"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
)

const snackbarDefaultDuration = 4 * time.Second

// canvasSnackbars holds the Snackbar showing on each canvas (core.Canvas →
// *Snackbar). MD3 shows one snackbar at a time, so ShowOn takes the canvas's
// current one off first, whichever Snackbar value showed it (#1038).
var canvasSnackbars sync.Map

// Snackbar shows a brief message at the bottom of the screen with an optional action button.
// It auto-dismisses after its duration.
type Snackbar struct {
	BaseWidget

	text        string
	actionText  string
	duration    time.Duration
	bottomInset float32

	onAction        func()
	actionListeners listen.List[func()]

	canvas core.Canvas // the last one it was shown on

	box     *bellui.Container // the message, in a padding
	msg     *snackbarLayout   // lays the message out
	rest    geo.Position      // where the shown snackbar rests,
	shownAt time.Time         // and since when

	mu          sync.Mutex
	popUp       *PopUp
	slide       *bellui.Animation // the slide-up; Hide stops it
	fading      *PopUp            // the popup Hide is fading out; ShowOn removes it at once
	timer       *time.Timer
	actionTimer *time.Timer
}

// NewSnackbar creates a snackbar. Call ShowOn to display it.
func NewSnackbar(text, actionText string, action func()) *Snackbar {
	s := &Snackbar{
		text:       text,
		actionText: actionText,
		onAction:   action,
		duration:   snackbarDefaultDuration,
	}
	s.ExtendBaseWidget(s)
	return s
}

// Text is the message.
//
// Since: 2.0
func (s *Snackbar) Text() string {
	own.Check()
	return s.text
}

// SetText sets the message. A snackbar that is showing changes with it, and a
// screen reader reads the new one out.
//
// Since: 2.0
func (s *Snackbar) SetText(text string) {
	own.Check()
	if s.text == text {
		return
	}
	s.text = text
	if p := s.showing(); p != nil {
		s.renew(p)
		accessibility.Announce(s.text, false)
	}
}

// ActionText is the label of the action button.
//
// Since: 2.0
func (s *Snackbar) ActionText() string {
	own.Check()
	return s.actionText
}

// SetActionText sets the label of the action button. Without one there is no
// button.
//
// Since: 2.0
func (s *Snackbar) SetActionText(actionText string) {
	own.Check()
	if s.actionText == actionText {
		return
	}
	s.actionText = actionText
	if p := s.showing(); p != nil {
		s.renew(p)
	}
}

// OnAction is the handler [Snackbar.SetOnAction] set, or nil.
//
// Since: 2.0
func (s *Snackbar) OnAction() func() {
	own.Check()
	return s.onAction
}

// SetOnAction sets the one function to call when the user presses the action
// button, once the snackbar is gone, in place of the one it had. It belongs to
// whoever makes the widget; other code uses [Snackbar.AddActionListener].
//
// Since: 2.0
func (s *Snackbar) SetOnAction(action func()) {
	own.Check()
	s.onAction = action
}

// AddActionListener adds a function to call when the user presses the action
// button, once the snackbar is gone, after the handler and the listeners added
// before. The function it returns removes it.
//
// Since: 2.0
func (s *Snackbar) AddActionListener(action func()) (remove func()) {
	own.Check()
	return s.actionListeners.Add(action)
}

// Duration is how long the snackbar stays after it was shown.
//
// Since: 2.0
func (s *Snackbar) Duration() time.Duration {
	own.Check()
	return s.duration
}

// SetDuration sets how long the snackbar stays after it was shown: 4 seconds unless
// set, or when it is not above 0. A snackbar that is showing goes when it has been
// there for that long, which is at once when it has been already.
//
// Since: 2.0
func (s *Snackbar) SetDuration(duration time.Duration) {
	own.Check()
	if s.duration == duration {
		return
	}
	s.duration = duration
	if p := s.showing(); p != nil {
		s.startTimer(p)
	}
}

// BottomInset is how far the snackbar is raised above the bottom edge.
//
// Since: 2.0
func (s *Snackbar) BottomInset() float32 {
	own.Check()
	return s.bottomInset
}

// SetBottomInset raises the snackbar this many dp above where it would otherwise
// sit, so it clears controls pinned to the bottom of the canvas, such as a player's
// transport bar. Zero keeps the default place at the bottom edge.
//
// Since: 2.0
func (s *Snackbar) SetBottomInset(bottomInset float32) {
	own.Check()
	if s.bottomInset == bottomInset {
		return
	}
	s.bottomInset = bottomInset
	if p := s.showing(); p != nil {
		p.stateChanged(tree.Paint)
	}
}

// showing is the pop-up of a snackbar that is on its canvas, or nil.
func (s *Snackbar) showing() *PopUp {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.popUp
}

// Show shows the snackbar again on the canvas it was shown on last, or starts one
// that is showing again. It does nothing before the first [Snackbar.ShowOn].
func (s *Snackbar) Show() {
	own.Check()
	if s.canvas != nil {
		s.ShowOn(s.canvas)
	}
}

// Visible reports whether the snackbar is showing.
func (s *Snackbar) Visible() bool {
	own.Check()
	return s.showing() != nil
}

// Refresh draws a snackbar that is showing again.
func (s *Snackbar) Refresh() {
	own.Check()
	if p := s.showing(); p != nil {
		p.Refresh()
	}
}

// CreateRenderer returns a renderer that draws nothing: the snackbar is shown over
// a canvas, and not where it is put.
func (s *Snackbar) CreateRenderer() core.WidgetRenderer {
	s.ExtendBaseWidget(s)
	return &overlayRenderer{}
}

// ShowOn displays the snackbar at the bottom of the given canvas.
//
// A snackbar already showing on the canvas, from this Snackbar or another, is
// taken off at once: MD3 shows one at a time.
//
// Since: 2.0
func (s *Snackbar) ShowOn(c core.Canvas) {
	own.Check()
	s.removeNow() // dismiss any previous
	if prev, ok := canvasSnackbars.Swap(c, s); ok && prev != s {
		prev.(*Snackbar).removeNow()
	}
	s.canvas = c

	s.msg = &snackbarLayout{}
	s.box = bellui.NewContainer(layout.NewPaddedLayout(), s.message())
	p := NewPopUp(s.box, c)
	p.noPadding = true
	p.bgName = theme.ColorNameInverseSurface
	p.noDismissOnTap = true // snackbar handles its own dismissal via timer/action
	// Like Toast, a snackbar never blocks interaction with the UI beneath
	// it (pre-rebrand tracker #569); its own action button remains tappable.
	p.passThrough = true
	s.mu.Lock()
	s.popUp = p
	s.mu.Unlock()

	s.rest = s.place()
	// Slide up from bottom.
	if bellui.CurrentApp().Settings().ShowAnimations() {
		room, rest := driver.PopUpRoom(c), s.rest
		bottom := room.Pos.Y + room.Size.Height
		p.ShowAtPosition(geo.NewPos(rest.X, bottom))
		// The tick moves this popup, not s.popUp: Hide drops s.popUp, and a
		// tick that lands after it moved a nil popup and crashed the app
		// (belluikit/player#342). Hide also stops the slide.
		anim := bellui.NewAnimation(canvas.DurationShort4, func(done float32) {
			p.Move(geo.NewPos(rest.X, bottom+(rest.Y-bottom)*done))
		})
		anim.Curve = bellui.AnimationEaseStandardDecelerate
		s.mu.Lock()
		s.slide = anim
		s.mu.Unlock()
		anim.Start()
	} else {
		p.ShowAtPosition(s.rest)
	}
	// It stays at the bottom when the canvas or what it says changes. Set last,
	// as the calls above refresh the pop-up.
	p.onRefresh = func() {
		if rest := s.place(); p == s.showing() && rest != s.rest {
			s.stopSlide()
			s.rest = rest
			p.innerPos = rest
		}
	}

	// A snackbar auto-dismisses before a screen-reader user would discover it
	// in the tree, so push the text as a polite live-region announcement
	// (pre-rebrand tracker #525). The action button stays a normal tree node; only the message is
	// announced.
	accessibility.Announce(s.text, false)

	s.shownAt = time.Now()
	s.startTimer(p)
}

// message makes the text and the action button, for the layout s.msg.
func (s *Snackbar) message() core.CanvasObject {
	s.msg.text = NewRichText(&TextSegment{Text: s.text, Style: RichTextStyle{
		ColorName: theme.ColorNameInverseOnSurface,
		Inline:    true,
	}})
	s.msg.text.wrapping = bellui.TextWrapWord
	s.msg.action = nil
	if s.actionText == "" {
		return bellui.NewContainer(s.msg, s.msg.text)
	}
	button := NewButton(s.actionText, s.act)
	button.importance = HighImportance
	s.msg.action = button
	return bellui.NewContainer(s.msg, s.msg.text, button)
}

// renew gives the snackbar shown as p its message again.
func (s *Snackbar) renew(p *PopUp) {
	s.box.SetObjects(s.message())
	p.stateChanged(tree.Layout)
}

// act is a press of the action button.
func (s *Snackbar) act() {
	action := s.onAction
	s.Hide()
	// Delay the action until after the hide animation completes. Track the timer
	// so a later Hide (e.g. a replacing snackbar) cancels it.
	t := time.AfterFunc(canvas.DurationShort2+50*time.Millisecond, func() {
		// The callback belongs on the UI goroutine, like the auto-hide, not on
		// the raw timer goroutine.
		bellui.Do(func() {
			if action != nil {
				action()
			}
			s.actionListeners.Each(func(action func()) { action() })
		})
	})
	s.mu.Lock()
	s.actionTimer = t
	s.mu.Unlock()
}

// place works out where the snackbar rests, at the bottom center, and how wide its
// text may be there.
func (s *Snackbar) place() geo.Position {
	th := themeOn(s.canvas)
	msg, room := s.msg, driver.PopUpRoom(s.canvas)
	msg.outset = th.Size(theme.SizeNameInnerPadding)
	msg.pad = th.Size(theme.SizeNamePadding)

	// The message keeps to one line while it fits, and otherwise wraps at
	// the width the canvas leaves inside the snackbar's margins (#1106).
	margin := msg.pad * 2
	width := room.Size.Width - 2*margin - 2*msg.pad // the padded layout's insets
	if msg.action != nil {
		width -= msg.pad + msg.action.MinSize().Width
	}
	oneLine := bellui.MeasureText(s.text, th.Size(theme.SizeNameText), bellui.TextStyle{}).Width
	msg.textWidth = max(min(oneLine, width), 1)

	size := s.box.MinSize()
	return room.Pos.AddXY(
		max((room.Size.Width-size.Width)/2, margin),
		room.Size.Height-size.Height-margin-max(s.bottomInset, 0),
	)
}

// startTimer hides the snackbar shown as p when its time is over.
func (s *Snackbar) startTimer(p *PopUp) {
	dur := s.duration
	if dur <= 0 {
		dur = snackbarDefaultDuration
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.timer != nil {
		s.timer.Stop()
	}
	s.timer = time.AfterFunc(dur-time.Since(s.shownAt), func() {
		// Hide touches popUp/timer, which the UI goroutine also mutates;
		// hop onto it rather than racing from the timer goroutine.
		bellui.Do(func() { s.timeOver(p) })
	})
}

// timeOver hides the snackbar shown as p, unless it was shown again since: a timer
// that was stopped too late still gets here.
func (s *Snackbar) timeOver(p *PopUp) {
	if s.showing() == p {
		s.Hide()
	}
}

// stopSlide ends the slide in where it is.
func (s *Snackbar) stopSlide() {
	s.mu.Lock()
	slide := s.slide
	s.slide = nil
	s.mu.Unlock()
	if slide != nil {
		slide.Stop()
	}
}

// removeNow hides the snackbar and takes its popup off the canvas at once
// instead of letting it fade, so a snackbar replacing it shows alone.
func (s *Snackbar) removeNow() {
	s.Hide()
	s.mu.Lock()
	f := s.fading
	s.fading = nil
	s.mu.Unlock()
	if f != nil {
		f.removeNow()
	}
}

// Hide dismisses the snackbar.
func (s *Snackbar) Hide() {
	s.mu.Lock()
	if s.canvas != nil {
		canvasSnackbars.CompareAndDelete(s.canvas, s)
	}
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	if s.actionTimer != nil {
		s.actionTimer.Stop()
		s.actionTimer = nil
	}
	slide := s.slide
	s.slide = nil
	p := s.popUp
	s.popUp = nil
	if p != nil {
		s.fading = p
	}
	s.mu.Unlock()

	if slide != nil {
		slide.Stop()
	}
	if p != nil {
		p.Hide()
	}
}

// snackbarLayout lays out a snackbar's message and its optional action: the
// message wraps at textWidth, and the action sits at the end, centred. The
// message's RichText draws its text outset in from its edges, so the layout
// places it that far outside the text's area, putting the text where a
// single canvas.Text line used to be (#1106).
type snackbarLayout struct {
	text      *RichText
	action    core.CanvasObject
	textWidth float32
	outset    float32
	pad       float32 // between the message and the action
}

// textSize is the size of the message's text, wrapped at textWidth.
func (l *snackbarLayout) textSize() geo.Size {
	if w := l.textWidth + 2*l.outset; l.text.Size().Width != w {
		l.text.Resize(geo.NewSize(w, l.text.Size().Height))
	}
	return geo.NewSize(l.textWidth, l.text.MinSize().Height-2*l.outset)
}

func (l *snackbarLayout) MinSize([]core.CanvasObject) geo.Size {
	size := l.textSize()
	if l.action != nil {
		a := l.action.MinSize()
		size = geo.NewSize(size.Width+l.pad+a.Width, max(size.Height, a.Height))
	}
	return size
}

func (l *snackbarLayout) HeightForWidth(objs []core.CanvasObject, _ float32) float32 {
	return l.MinSize(objs).Height // the text has a width of its own
}

func (l *snackbarLayout) Layout(objects []core.CanvasObject, size geo.Size) {
	text := l.textSize()
	l.text.Move(geo.NewPos(-l.outset, (size.Height-text.Height)/2-l.outset))
	l.text.Resize(text.AddWidthHeight(2*l.outset, 2*l.outset))
	if l.action != nil {
		a := l.action.MinSize()
		l.action.Move(geo.NewPos(size.Width-a.Width, (size.Height-a.Height)/2))
		l.action.Resize(a)
	}
	mirrorIfRTL(objects, size.Width) // the action leads in a right-to-left layout, as the box it replaced did
}

// ShowSnackbar is a convenience function to show a snackbar on the given canvas.
func ShowSnackbar(text, actionText string, action func(), c core.Canvas) {
	s := NewSnackbar(text, actionText, action)
	s.ShowOn(c)
}
