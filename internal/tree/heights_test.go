package tree_test

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

const longText = "a text long enough to take several lines at the width it is given here"

// probe counts how often its height is worked out, so a test sees whether a kept
// answer was taken.
type probe struct {
	canvas.Rectangle
	asked int
}

func (p *probe) HeightForWidth(float32) float32 { p.asked++; return p.MinSize().Height }

func newProbe() *probe {
	p := &probe{}
	p.SetMinSize(geo.NewSize(5, 5))
	return p
}

// sized has a height of its own, which only its Refresh announces.
type sized struct {
	widget.BaseWidget
	h float32
}

func (s *sized) CreateRenderer() core.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Black))
}

func (s *sized) MinSize() geo.Size                { return geo.NewSize(10, s.h) }
func (s *sized) HeightForWidth(w float32) float32 { return s.BaseWidget.HeightForWidth(w) }

// takeKept lets kept answers be taken without a check for this test.
func takeKept(t *testing.T) {
	was := tree.CheckHeights(false)
	t.Cleanup(func() { tree.CheckHeights(was) })
}

func wrapped(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.SetWrapping(bellui.TextWrapWord)
	return l
}

// Each step changes a height deep in a column, asked for before the change and
// right after it, with no frame in between.
func TestHeights_FollowEveryChange(t *testing.T) {
	test.NewTempApp(t)
	takeKept(t)

	label := wrapped("short")
	txt := canvas.NewText("x", color.Black)
	box := canvas.NewRectangle(color.Black)
	circle := canvas.NewCircle(color.Black)
	line := canvas.NewLine(color.Black)
	late := widget.NewLabel("late")
	other := widget.NewLabel("other")
	own := &sized{h: 10}
	own.ExtendBaseWidget(own)
	group := container.NewVBox(widget.NewLabel("in a group"))
	scroll := container.NewVScroll(widget.NewLabel("scrolled"))
	themed := container.NewThemeOverride(widget.NewLabel("themed"), test.NewTheme())
	seen := newProbe()
	inner := container.NewVBox(label, txt, box, circle, line, own, group, scroll, themed, seen)
	outer := container.NewVBox(container.NewStack(widget.NewCard("", "", inner)))
	outer.Resize(geo.NewSize(120, 900))

	const width = 120
	for _, s := range []struct {
		name   string
		change func()
	}{
		{"text of a label", func() { label.SetText(longText) }},
		{"wrapping", func() { label.SetWrapping(bellui.TextWrapOff); label.Refresh() }},
		{"size of a primitive's text", func() { txt.SetTextSize(60); txt.Refresh() }},
		{"a widget's own height", func() { own.h = 44; own.Refresh() }},
		{"min size", func() { box.SetMinSize(geo.NewSize(1, 90)) }},
		{"hide a primitive", box.Hide},
		{"show a primitive", box.Show},
		{"hide a circle", circle.Hide},
		{"show a circle", circle.Show},
		{"hide a line", line.Hide},
		{"show a line", line.Show},
		{"hide a widget", label.Hide},
		{"show a widget", label.Show},
		{"hide a container", group.Hide},
		{"show a container", group.Show},
		{"min size of a scroller", func() { scroll.SetMinSize(geo.NewSize(1, 70)) }},
		{"hide a scroller", scroll.Hide},
		{"show a scroller", scroll.Show},
		{"add", func() { inner.Add(late) }},
		{"text of what was added", func() { late.SetText("two\nlines") }},
		{"remove", func() { inner.Remove(late) }},
		{"other children", func() { group.SetObjects(late, other) }},
		{"layout", func() { group.SetLayout(layout.NewStackLayout()); group.Refresh() }},
		{"theme of a part", func() { themed.SetContentTheme(largeText{test.NewTheme()}); themed.Refresh() }},
		{"theme", func() { test.ApplyTheme(t, largeText{test.NewTheme()}) }},
	} {
		// The first changes after a question may drop more than they need to.
		outer.HeightForWidth(width)
		before := outer.HeightForWidth(width)
		asked := seen.asked
		require.Equal(t, before, outer.HeightForWidth(width))
		require.Equal(t, asked, seen.asked, "before %q: asked again, the answer was not kept", s.name)

		s.change()
		now := outer.HeightForWidth(width)
		tree.ResetHeights()
		assert.Equal(t, outer.HeightForWidth(width), now, s.name)
		assert.NotEqual(t, before, now, "%s: changed no height, so it tests nothing", s.name)
	}
}

type largeText struct{ bellui.Theme }

func (l largeText) Size(n bellui.ThemeSizeName) float32 {
	if n == theme.SizeNameText {
		return 31
	}
	return l.Theme.Size(n)
}

func TestHeights_KeepTwoWidths(t *testing.T) {
	test.NewTempApp(t)
	takeKept(t)
	seen := newProbe()
	c := container.NewStack(seen)
	for _, s := range []struct {
		width float32
		asked int
	}{{100, 1}, {200, 2}, {100, 2}, {200, 2}, {300, 3}, {200, 3}, {100, 4}} {
		c.HeightForWidth(s.width)
		assert.Equal(t, s.asked, seen.asked, "after asking at %v", s.width)
	}
}

// Neither a colour, nor a new size, nor a text that wraps again for the width it
// got is a reason to work a height out again.
func TestHeights_ARepaintKeepsThem(t *testing.T) {
	test.NewTempApp(t)
	takeKept(t)
	txt, rect := canvas.NewText("x", color.Black), canvas.NewRectangle(color.Black)
	img := canvas.NewImageFromResource(theme.CancelIcon())
	text := widget.NewRichTextWithText(longText)
	text.SetWrapping(bellui.TextWrapWord)
	label, seen := wrapped(longText), newProbe()
	selected := wrapped(longText)
	selected.SetSelectable(true)
	scroll := container.NewVScroll(wrapped(longText))
	inner := container.NewVBox(txt, rect, img, text, label, selected, scroll, seen)
	outer := container.NewStack(container.NewStack(inner))
	w := test.NewTempWindow(t, outer)
	w.Resize(geo.NewSize(300, 600))

	txt.Refresh() // each first one counts as new
	rect.Refresh()
	img.Refresh()
	outer.HeightForWidth(120)

	for _, s := range []struct {
		name   string
		change func()
	}{
		{"scrolling", func() { scroll.ScrollToBottom() }},
		{"width of a scroll", func() { scroll.Resize(geo.NewSize(90, 40)) }}, // scrolled, it moves its content too
		{"colour", func() { txt.SetColor(color.White); txt.Refresh(); rect.SetFillColor(color.White); rect.Refresh() }},
		{"size", func() { txt.Resize(geo.NewSize(77, 20)); rect.Resize(geo.NewSize(77, 20)) }},
		{"size of an image", func() { img.Resize(geo.NewSize(33, 33)) }},
		{"width of a text", func() { text.Resize(geo.NewSize(90, 400)) }},
		{"width of a label", func() { label.Resize(geo.NewSize(90, 400)) }},
		{"repaint of a label", func() { canvas.Refresh(label); canvas.Refresh(inner) }},
		{"width of selected", func() { selected.Resize(geo.NewSize(90, 400)) }},
		{"width of all", func() { outer.Resize(geo.NewSize(250, 600)) }},
	} {
		s.change()
		asked := seen.asked // after it: laying out asks too
		outer.HeightForWidth(120)
		assert.Equal(t, asked, seen.asked, s.name)
	}
}

// narrow says nothing about widths, and is taller when it was made narrow. It
// can't be right on the first frame, but it has to be on the next.
type narrow struct{ widget.BaseWidget }

func (n *narrow) CreateRenderer() core.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Black))
}

func (n *narrow) MinSize() geo.Size {
	if n.Size().Width < 100 {
		return geo.NewSize(10, 80)
	}
	return geo.NewSize(10, 20)
}

func (n *narrow) HeightForWidth(w float32) float32 { return n.BaseWidget.HeightForWidth(w) }

func TestHeights_ANewWidthOfWhatCantAnswer(t *testing.T) {
	test.NewTempApp(t)
	takeKept(t)
	n := &narrow{}
	n.ExtendBaseWidget(n)
	outer := container.NewStack(container.NewVBox(n))
	outer.Resize(geo.NewSize(200, 300))
	require.Equal(t, float32(20), outer.HeightForWidth(90))
	outer.Resize(geo.NewSize(90, 300))
	assert.Equal(t, float32(80), outer.HeightForWidth(90))
}

// lastWidth answers any width with its MinSize, and that follows the width it
// was last laid out at: how a layout made for MinSize alone is often ported.
type lastWidth struct{ last float32 }

func (l *lastWidth) Layout(_ []core.CanvasObject, s geo.Size) { l.last = s.Width }
func (l *lastWidth) MinSize([]core.CanvasObject) geo.Size {
	if l.last < 100 {
		return geo.NewSize(10, 80)
	}
	return geo.NewSize(10, 20)
}

func (l *lastWidth) HeightForWidth(o []core.CanvasObject, _ float32) float32 {
	return l.MinSize(o).Height
}

func TestHeights_ANewWidthOfALayoutThatCantAnswer(t *testing.T) {
	test.NewTempApp(t)
	takeKept(t)
	outer := container.NewStack(container.NewVBox(container.New(&lastWidth{})))
	outer.Resize(geo.NewSize(200, 300))
	require.Equal(t, float32(20), outer.HeightForWidth(90))
	outer.Resize(geo.NewSize(90, 300))
	assert.Equal(t, float32(80), outer.HeightForWidth(90))
}

// plainBox holds an object and gives its MinSize as its height, whatever the
// width. The object in it can get a width with the box getting none.
type plainBox struct {
	widget.BaseWidget
	in core.CanvasObject
}

type plainBoxRenderer struct{ b *plainBox }

func (r plainBoxRenderer) Destroy()                     {}
func (r plainBoxRenderer) Layout(geo.Size)              {}
func (r plainBoxRenderer) MinSize() geo.Size            { return r.b.in.MinSize() }
func (r plainBoxRenderer) Objects() []core.CanvasObject { return []core.CanvasObject{r.b.in} }
func (r plainBoxRenderer) Refresh()                     {}
func (b *plainBox) CreateRenderer() core.WidgetRenderer { return plainBoxRenderer{b} }

func TestHeights_ANewWidthInWhatCantAnswer(t *testing.T) {
	test.NewTempApp(t)
	takeKept(t)
	for name, in := range map[string]core.CanvasObject{
		"text":      wrapped(longText),
		"container": container.NewStack(wrapped(longText)),
		"scroller":  container.NewScroll(wrapped(longText)),
	} {
		b := &plainBox{in: in}
		b.ExtendBaseWidget(b)
		outer := container.NewStack(b)
		outer.Resize(geo.NewSize(300, 300))
		in.Resize(geo.NewSize(400, 100))
		outer.HeightForWidth(90)
		in.Resize(geo.NewSize(60, 100))
		now := outer.HeightForWidth(90)
		tree.ResetHeights()
		assert.Equal(t, outer.HeightForWidth(90), now, name)
	}
}

// asker asks an object it does not list, so it does not hear of its changes.
type asker struct{ of core.CanvasObject }

func (a asker) Layout([]core.CanvasObject, geo.Size) {}
func (a asker) MinSize([]core.CanvasObject) geo.Size { return geo.NewSize(1, 1) }

func (a asker) HeightForWidth(_ []core.CanvasObject, width float32) float32 {
	return a.of.HeightForWidth(width)
}

func TestHeights_OfWhatIsNotListedAreNotKeptAbove(t *testing.T) {
	test.NewTempApp(t)
	takeKept(t)
	aside := wrapped("short")
	outer := container.NewStack(container.New(asker{aside}))
	was := outer.HeightForWidth(100)
	aside.SetText(longText)
	assert.Greater(t, outer.HeightForWidth(100), was)
}

func TestHeights_OfWhatTwoList(t *testing.T) {
	test.NewTempApp(t)
	takeKept(t)
	shared := wrapped("short")
	first := container.NewStack(container.NewStack(shared))
	was := first.HeightForWidth(100)
	second := container.NewStack(shared)
	second.HeightForWidth(100)
	first.HeightForWidth(100)
	shared.SetText(longText)
	assert.Greater(t, second.HeightForWidth(100), was)
	assert.Greater(t, first.HeightForWidth(100), was)
}

// The theme pushed around a layout counts, not only the one the object is in.
func TestHeights_UnderAnotherThemeAreNotTaken(t *testing.T) {
	test.NewTempApp(t)
	takeKept(t)
	inner := container.NewPadded(newProbe())
	scope := container.NewThemeOverride(inner, widePadding{test.NewTheme()})
	outside := inner.HeightForWidth(100) // with nothing pushed
	inside := scope.HeightForWidth(100)
	assert.Greater(t, inside, outside)
	assert.Equal(t, outside, inner.HeightForWidth(100))
	assert.Equal(t, inside, scope.HeightForWidth(100))
}

type widePadding struct{ bellui.Theme }

func (w widePadding) Size(n bellui.ThemeSizeName) float32 {
	if n == theme.SizeNamePadding {
		return 40
	}
	return w.Theme.Size(n)
}

// What left its window hears of no change in what it held.
func TestHeights_OffTheWindowAreNotKept(t *testing.T) {
	test.NewTempApp(t)
	takeKept(t)
	label := wrapped("short")
	old := container.NewStack(container.NewStack(label))
	w := test.NewTempWindow(t, old)
	was := old.HeightForWidth(100)
	w.SetContent(widget.NewLabel("other"))
	w.Canvas().Capture()
	old.HeightForWidth(100)
	label.SetText(longText)
	assert.Greater(t, old.HeightForWidth(100), was)
}

func TestHeights_CheckFindsAChangeNobodyAnnounced(t *testing.T) {
	test.NewTempApp(t)
	was := tree.CheckHeights(true)
	t.Cleanup(func() { tree.CheckHeights(was) })
	own := &sized{h: 10}
	own.ExtendBaseWidget(own)
	outer := container.NewStack(own)
	outer.HeightForWidth(100)
	assert.NotPanics(t, func() { outer.HeightForWidth(100) })
	own.h = 20
	assert.PanicsWithValue(t, "bellui: the height of a *tree_test.sized at width 100 was kept as 10, and is 20: "+
		"it changed, and neither it nor what it holds was refreshed", func() { outer.HeightForWidth(100) })
}

// bare is an object with none of Bellui's bases.
type bare struct {
	height float32
	size   geo.Size
}

func (b *bare) MinSize() geo.Size              { return geo.NewSize(10, b.height) }
func (b *bare) HeightForWidth(float32) float32 { return b.height }
func (b *bare) Move(geo.Position)              {}
func (b *bare) Position() geo.Position         { return geo.Position{} }
func (b *bare) Resize(s geo.Size)              { b.size = s }
func (b *bare) Size() geo.Size                 { return b.size }
func (b *bare) Hide()                          {}
func (b *bare) Show()                          {}
func (b *bare) Visible() bool                  { return true }
func (b *bare) Refresh()                       { canvas.Refresh(b) }

func TestHeights_ARefreshOfWhatHasNoBase(t *testing.T) {
	test.NewTempApp(t)
	takeKept(t)
	b := &bare{height: 20}
	outer := container.NewStack(container.NewVBox(b))
	require.Equal(t, float32(20), outer.HeightForWidth(100))
	b.height = 70
	b.Refresh()
	assert.Equal(t, float32(70), outer.HeightForWidth(100))
}

// A list's content is as tall as its items are many, which no object says.
func TestHeights_OfAListFollowItsItems(t *testing.T) {
	test.NewTempApp(t)
	takeKept(t)
	items := 3
	list := widget.NewList(func() int { return items },
		func() core.CanvasObject { return widget.NewLabel("item") },
		func(int, core.CanvasObject) {})
	w := test.NewTempWindow(t, list)
	w.Resize(geo.NewSize(200, 200))
	items = 50
	list.Refresh()
	list.ScrollToBottom()
	assert.Greater(t, list.GetScrollOffset(), float32(500))
}

// tall embeds a primitive and has a height of its own.
type tall struct {
	canvas.Rectangle
	h float32
}

func (o *tall) MinSize() geo.Size              { return geo.NewSize(10, o.h) }
func (o *tall) HeightForWidth(float32) float32 { return o.h }

func TestHeights_OfWhatEmbedsAPrimitive(t *testing.T) {
	test.NewTempApp(t)
	takeKept(t)
	o := &tall{h: 20}
	outer := container.NewStack(container.NewVBox(o))
	require.Equal(t, float32(20), outer.HeightForWidth(100))
	o.h = 70
	o.Refresh()
	assert.Equal(t, float32(70), outer.HeightForWidth(100))
}

// What is moved into another theme takes what it holds along, with no word to it.
func TestHeights_MovedToAnotherTheme(t *testing.T) {
	test.NewTempApp(t)
	takeKept(t)
	small, large := container.NewStack(), container.NewStack()
	cache.OverrideTheme(small, test.Theme())
	cache.OverrideTheme(large, test.NewTheme())
	inner := container.NewVBox(wrapped(longText))
	moved := container.NewStack(inner)
	small.Add(moved)
	was := inner.HeightForWidth(100)
	small.Remove(moved)
	large.Add(moved)
	now := inner.HeightForWidth(100)
	tree.ResetHeights()
	assert.Equal(t, inner.HeightForWidth(100), now)
	assert.NotEqual(t, was, now)
}

func TestHeights_AskedOffTheWindowThenShownAgain(t *testing.T) {
	test.NewTempApp(t)
	takeKept(t)
	label := wrapped("short")
	inner := container.NewStack(label)
	old := container.NewStack(inner)
	w := test.NewTempWindow(t, old)
	w.SetContent(widget.NewLabel("other"))
	w.Canvas().Capture()
	was := old.HeightForWidth(100)
	label.SetText(longText)
	w.SetContent(old)
	w.Canvas().Capture()
	assert.Greater(t, old.HeightForWidth(100), was)
	assert.Greater(t, inner.HeightForWidth(100), was)
}

// early asks for the height of what holds it before its refresh has changed it.
type early struct {
	widget.BaseWidget
	next, h float32
	in      core.CanvasObject
}

func (e *early) CreateRenderer() core.WidgetRenderer { return &earlyRenderer{e: e} }

type earlyRenderer struct{ e *early }

func (r *earlyRenderer) Destroy()                     {}
func (r *earlyRenderer) Layout(geo.Size)              {}
func (r *earlyRenderer) MinSize() geo.Size            { return geo.NewSize(1, r.e.h) }
func (r *earlyRenderer) Objects() []core.CanvasObject { return nil }
func (r *earlyRenderer) Refresh() {
	r.e.in.HeightForWidth(100)
	r.e.h = r.e.next
}

func TestHeights_AskedInTheMiddleOfARefresh(t *testing.T) {
	test.NewTempApp(t)
	takeKept(t)
	e := &early{h: 20, next: 70}
	e.ExtendBaseWidget(e)
	outer := container.NewStack(container.NewVBox(e))
	e.in = outer
	require.Equal(t, float32(20), outer.HeightForWidth(100))
	e.Refresh()
	assert.Equal(t, float32(70), outer.HeightForWidth(100))
}

// Text cut short has the height of the theme it was last refreshed in, until a
// new size or a refresh.
func TestHeights_OfTextCutShortInAnotherTheme(t *testing.T) {
	test.NewTempApp(t)
	takeKept(t)
	test.ApplyTheme(t, test.Theme())
	text := widget.NewRichTextWithText(longText)
	text.SetTruncation(bellui.TextTruncateEllipsis)
	text.Resize(geo.NewSize(200, 40))
	outer := container.NewStack(container.NewVBox(text))
	test.ApplyTheme(t, test.NewTheme())
	was := outer.HeightForWidth(100)
	text.Resize(geo.NewSize(100, 40))
	now := outer.HeightForWidth(100)
	tree.ResetHeights()
	assert.Equal(t, outer.HeightForWidth(100), now)
	assert.NotEqual(t, was, now, "nothing was stale, so this tests nothing")
}

// A canvas finds what changed its smallest size without a word.
func TestHeights_RemeasuredByACanvas(t *testing.T) {
	test.NewTempApp(t)
	takeKept(t)
	b := &bare{height: 20}
	outer := container.NewStack(container.NewVBox(b))
	require.Equal(t, float32(20), outer.HeightForWidth(100))
	b.height = 70
	tree.Remeasured(b)
	assert.Equal(t, float32(70), outer.HeightForWidth(100))
}

// TestHeights_AskedBeforeAWidgetRefreshed pins that a height asked for while a
// container lays its children out, before it refreshes them, does not outlive a
// widget's own refresh, which may change what the widget holds and not tell.
func TestHeights_AskedBeforeAWidgetRefreshed(t *testing.T) {
	test.NewTempApp(t)
	takeKept(t)
	h := &holdsOne{height: 10}
	h.held = container.New(tallAs{&h.shown}, canvas.NewRectangle(color.Black))
	h.ExtendBaseWidget(h)
	outer := container.New(asksFirst{layout.NewStackLayout(), func() { h.held.HeightForWidth(150) }}, h)
	w := test.NewTempWindow(t, outer)
	w.Resize(geo.NewSize(200, 100))
	outer.Refresh()
	test.Frame(w.Canvas())
	require.Equal(t, float32(10), h.held.HeightForWidth(150))

	h.height = 40
	outer.Refresh()
	test.Frame(w.Canvas())
	assert.Equal(t, float32(40), h.held.HeightForWidth(150))
}

// asksFirst is a layout that asks something before it lays out.
type asksFirst struct {
	under core.Layout
	ask   func()
}

func (a asksFirst) MinSize(objs []core.CanvasObject) geo.Size { return a.under.MinSize(objs) }

func (a asksFirst) HeightForWidth(objs []core.CanvasObject, width float32) float32 {
	return a.under.HeightForWidth(objs, width)
}

func (a asksFirst) Layout(objs []core.CanvasObject, size geo.Size) {
	a.ask()
	a.under.Layout(objs, size)
}

// holdsOne is a widget whose content is as tall as it was told to be when it
// refreshed last.
type holdsOne struct {
	widget.BaseWidget
	held          *bellui.Container
	height, shown float32
}

func (h *holdsOne) SyncState() { h.shown = h.height }

func (h *holdsOne) CreateRenderer() core.WidgetRenderer {
	return quietRenderer{widget.NewSimpleRenderer(h.held)}
}

// quietRenderer does not refresh what it holds.
type quietRenderer struct{ core.WidgetRenderer }

func (quietRenderer) Refresh() {}

// tallAs is a layout as tall as h says.
type tallAs struct{ h *float32 }

func (l tallAs) MinSize([]core.CanvasObject) geo.Size { return geo.NewSize(10, *l.h) }

func (l tallAs) HeightForWidth([]core.CanvasObject, float32) float32 { return *l.h }

func (l tallAs) Layout([]core.CanvasObject, geo.Size) {}

// holder is a widget that refreshes without a word to what it holds.
type holder struct {
	widget.BaseWidget
	held []core.CanvasObject
}

func (h *holder) CreateRenderer() core.WidgetRenderer { return &holderRenderer{h} }

type holderRenderer struct{ h *holder }

func (r *holderRenderer) Destroy()                     {}
func (r *holderRenderer) Layout(geo.Size)              {}
func (r *holderRenderer) MinSize() geo.Size            { return geo.NewSize(10, 10) }
func (r *holderRenderer) Objects() []core.CanvasObject { return r.h.held }
func (r *holderRenderer) Refresh()                     {}

// A refresh drops the answers of all that the object holds, however deep and however
// they came there. It looks for them only where some may be kept (#2179).
func TestHeights_ARefreshDropsThoseUnderIt(t *testing.T) {
	test.NewTempApp(t)
	takeKept(t)

	seen := newProbe()
	deep := container.NewVBox(container.NewStack(seen))
	h := &holder{held: []core.CanvasObject{deep}}
	h.ExtendBaseWidget(h)
	w := test.NewTempWindow(t, container.NewStack(h))
	test.Frame(w.Canvas())

	// dropped asks of's height twice, which keeps it, refreshes h, and asks again.
	dropped := func(of core.CanvasObject, step string) {
		t.Helper()
		of.HeightForWidth(50)
		was := seen.asked
		of.HeightForWidth(50)
		require.Equal(t, was, seen.asked, "%s: the answer was not kept", step)
		h.Refresh()
		test.Frame(w.Canvas())
		was = seen.asked
		of.HeightForWidth(50)
		assert.Greater(t, seen.asked, was, "%s: a refresh of what holds it kept the answer", step)
	}
	dropped(deep, "first")
	dropped(deep, "kept again after it was dropped")
	dropped(deep.Objects()[0], "only what is deepest asked")

	// Asked while it was held by nothing, and added after: what is added, or a part.
	// In no window, as a window's theme would drop them.
	whole, part := container.NewStack(seen), container.NewStack(seen)
	for _, late := range []struct{ added, asked core.CanvasObject }{
		{whole, whole}, {container.NewStack(part), part},
	} {
		h := &holder{}
		h.ExtendBaseWidget(h)
		h.Refresh()
		tree.Flush()
		late.asked.HeightForWidth(50)
		h.held = []core.CanvasObject{late.added}
		tree.Mark(h)
		was := seen.asked
		late.asked.HeightForWidth(50)
		require.Equal(t, was, seen.asked, "adding it dropped the answer, so this tests nothing")
		h.Refresh()
		late.asked.HeightForWidth(50)
		assert.Greater(t, seen.asked, was, "an answer from before it was added was kept")
	}
}
