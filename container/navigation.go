package container

import (
	"slices"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	intWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// Navigation container is used to provide your application with a control bar and an area for content objects.
// Objects can be any CanvasObject, and only the most recent one will be visible.
//
// Since: 1.0
type Navigation struct {
	widget.BaseWidget

	root      core.CanvasObject
	title     string
	onBack    func()
	onForward func()

	backListeners, forwardListeners listen.List[func()]

	started bool // see start
	level   int
	stack   bellui.Container
	titles  []string
}

// NewNavigation creates a new navigation container with a given root object.
//
// Since: 1.0
func NewNavigation(root core.CanvasObject) *Navigation {
	return NewNavigationWithTitle(root, "")
}

// NewNavigationWithTitle creates a new navigation container with a given root object and a default title.
//
// Since: 1.0
func NewNavigationWithTitle(root core.CanvasObject, s string) *Navigation {
	var nav *Navigation
	nav = &Navigation{
		root:      root,
		title:     s,
		onBack:    func() { _ = nav.Back() },
		onForward: func() { _ = nav.Forward() },
	}
	nav.ExtendBaseWidget(nav)
	return nav
}

// Root returns the object at the bottom of the navigation stack, or nil.
//
// Since: 2.0
func (nav *Navigation) Root() core.CanvasObject {
	own.Check()
	return nav.root
}

// SetRoot changes the object at the bottom of the navigation stack, and leaves
// what was pushed on top of it. With nil the stack has no root, and going back
// can empty it.
//
// Since: 2.0
func (nav *Navigation) SetRoot(root core.CanvasObject) {
	own.Check()
	old := nav.root
	if old == root {
		return
	}
	nav.root = root
	if !nav.started {
		intWidget.StateChanged(nav, tree.Layout)
		return
	}

	objs := slices.Clone(kids.Of(&nav.stack))
	if old != nil {
		objs, nav.titles = objs[1:], nav.titles[1:]
		nav.level--
	}
	if root != nil {
		objs = slices.Insert(objs, 0, root)
		nav.titles = slices.Insert(slices.Clone(nav.titles), 0, nav.title)
		nav.level++
	}
	kids.Set(&nav.stack, objs)
	if root != nil {
		intWidget.ShowIf(root, nav.level == 1)
	}
	if old != nil {
		old.Show() // it may have been under another
	}
	intWidget.StateChanged(nav, tree.Layout)
}

// Title returns the title of the root, which is also what
// [Navigation.Push] gives an object.
//
// Since: 2.0
func (nav *Navigation) Title() string {
	own.Check()
	return nav.title
}

// OnBack returns the handler [Navigation.SetOnBack] set, or nil.
//
// Since: 2.0
func (nav *Navigation) OnBack() func() {
	own.Check()
	return nav.onBack
}

// SetOnBack sets what the back button does. A Navigation made by its constructor
// has a handler that calls [Navigation.Back], which f replaces. With nil the
// button does nothing.
//
// Since: 2.0
func (nav *Navigation) SetOnBack(f func()) {
	own.Check()
	nav.onBack = f
}

// AddBackListener adds a listener for a tap of the back button. It
// runs after the handler. remove takes it away again.
//
// Since: 2.0
func (nav *Navigation) AddBackListener(f func()) (remove func()) {
	own.Check()
	return nav.backListeners.Add(f)
}

// OnForward returns the handler [Navigation.SetOnForward] set, or nil.
//
// Since: 2.0
func (nav *Navigation) OnForward() func() {
	own.Check()
	return nav.onForward
}

// SetOnForward sets what the forward button does. A Navigation made by its
// constructor has a handler that calls [Navigation.Forward], which f replaces.
// With nil the button does nothing.
//
// Since: 2.0
func (nav *Navigation) SetOnForward(f func()) {
	own.Check()
	nav.onForward = f
}

// AddForwardListener adds a listener for a tap of the forward button. It
// runs after the handler. remove takes it away again.
//
// Since: 2.0
func (nav *Navigation) AddForwardListener(f func()) (remove func()) {
	own.Check()
	return nav.forwardListeners.Add(f)
}

// fireBack tells the handler and then the listeners of a tap of the back button.
func (nav *Navigation) fireBack() {
	if f := nav.onBack; f != nil {
		f()
	}
	nav.backListeners.Each(func(f func()) { f() })
}

// fireForward tells the handler and then the listeners of a tap of the forward button.
func (nav *Navigation) fireForward() {
	if f := nav.onForward; f != nil {
		f()
	}
	nav.forwardListeners.Each(func(f func()) { f() })
}

// Push puts the given object on top of the navigation stack and hides the object below.
//
// Since: 1.0
func (nav *Navigation) Push(obj core.CanvasObject) {
	nav.PushWithTitle(obj, nav.title)
}

// PushWithTitle puts the given CanvasObject on top, hides the object below, and uses the given title as label text.
//
// Since: 1.0
func (nav *Navigation) PushWithTitle(obj core.CanvasObject, s string) {
	own.Check()
	nav.start()
	obj.Show()
	objs := kids.Of(&nav.stack)[:nav.level]
	if len(objs) > 0 {
		objs[len(objs)-1].Hide()
	}
	kids.Set(&nav.stack, append(objs, obj))
	nav.titles = append(nav.titles[:nav.level], s)
	nav.level++
	nav.Refresh()
}

// Back returns the top level CanvasObject, adjusts the title accordingly, and disabled the back button
// when no more objects are left to go back to.
//
// Since: 1.0
func (nav *Navigation) Back() core.CanvasObject {
	own.Check()
	nav.start()
	if nav.level == 0 || nav.level == 1 && nav.root != nil {
		return nil
	}

	objs := kids.Of(&nav.stack)
	objs[nav.level-1].Hide()
	if nav.level > 1 {
		objs[nav.level-2].Show()
	}

	nav.level--
	nav.Refresh()

	return objs[nav.level]
}

// Forward shows the next object in the stack again
// and returns the object that was visible before.
//
// Since: 1.0
func (nav *Navigation) Forward() core.CanvasObject {
	own.Check()
	nav.start()
	if nav.level >= len(kids.Of(&nav.stack)) {
		return nil
	}

	if nav.level > 0 {
		kids.Of(&nav.stack)[nav.level-1].Hide()
	}
	kids.Of(&nav.stack)[nav.level].Show()
	nav.level++
	nav.Refresh()

	return kids.Of(&nav.stack)[nav.level-1]
}

// SetTitle changes the root navigation title shown by default.
//
// Since: 1.0
func (nav *Navigation) SetTitle(s string) {
	own.Check()
	if nav.title == s {
		return
	}
	nav.title = s

	if nav.root != nil && len(nav.titles) > 0 {
		nav.titles[0] = s
	}

	intWidget.StateChanged(nav, tree.Layout)
}

// SetCurrentTitle changes the navigation title for the current level.
//
// Since: 1.0
func (nav *Navigation) SetCurrentTitle(s string) {
	if nav.level > 1 && nav.level-1 < len(nav.titles) {
		nav.titles[nav.level-1] = s
		nav.Refresh()
	}
}

// start puts the root on the stack, the first time it is needed. A later renderer,
// such as the one made when nav is shown again, finds the stack as it was left.
func (nav *Navigation) start() {
	if nav.started {
		return
	}
	nav.started = true
	objs := []core.CanvasObject{}
	titles := []string{}
	if nav.root != nil {
		objs = append(objs, nav.root)
		titles = append(titles, nav.title)
	}
	nav.level = len(objs)
	kids.SetLayout(&nav.stack, layout.NewStackLayout())
	kids.Set(&nav.stack, objs)
	nav.titles = titles
}

var _ core.WidgetRenderer = (*navigatorRenderer)(nil)

type navigatorRenderer struct {
	nav     *Navigation
	back    *widget.Button
	forward *widget.Button
	title   *widget.Label
	object  core.CanvasObject
}

func (nav *Navigation) CreateRenderer() core.WidgetRenderer {
	nav.ExtendBaseWidget(nav)
	nav.start()
	r := &navigatorRenderer{
		nav: nav,
		title: bellui.With(widget.NewLabel(nav.title), func(l *widget.Label) {
			l.SetAlignment(bellui.TextAlignCenter)
			l.SetTruncation(bellui.TextTruncateEllipsis)
		}),
		back:    widget.NewButtonWithIcon("", theme.NavigateBackIcon(), nav.fireBack),
		forward: widget.NewButtonWithIcon("", theme.NavigateNextIcon(), nav.fireForward),
	}
	r.update()

	pad := r.back.MinSize().Width
	r.object = NewBorder(
		NewStack(NewHBox(r.back, layout.NewSpacer(), r.forward),
			bellui.NewContainer(layout.NewCustomPaddedLayout(0, 0, pad, pad), r.title)),
		nil,
		nil,
		nil,
		&nav.stack,
	)

	return r
}

func (r *navigatorRenderer) Destroy() {
}

func (r *navigatorRenderer) Layout(s geo.Size) {
	r.object.Resize(s)
}

func (r *navigatorRenderer) MinSize() geo.Size {
	return r.object.MinSize()
}

func (r *navigatorRenderer) HeightForWidth(width float32) float32 {
	return r.object.HeightForWidth(width)
}

func (r *navigatorRenderer) Objects() []core.CanvasObject {
	return []core.CanvasObject{r.object}
}

func (r *navigatorRenderer) Refresh() {
	r.update()
	r.object.Refresh()
}

// update brings the buttons and the title to the level nav is at.
func (r *navigatorRenderer) update() {
	if r.nav.level < 1 || r.nav.level == 1 && r.nav.root != nil {
		r.back.Disable()
	} else {
		r.back.Enable()
	}

	if r.nav.level == len(kids.Of(&r.nav.stack)) {
		r.forward.Disable()
	} else {
		r.forward.Enable()
	}

	if r.nav.level-1 >= 0 && r.nav.level-1 < len(r.nav.titles) {
		r.title.SetText(r.nav.titles[r.nav.level-1])
	} else {
		r.title.SetText(r.nav.title)
	}
}
