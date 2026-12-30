package widget_test

import (
	"bytes"
	"log"
	"os"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// converted are the types whose state is reached through methods only
// (#2126). A field anyone can write changes without the widget knowing.
var converted = []any{
	bellui.Container{},
	widget.BaseWidget{},
	widget.DisableableWidget{},
	widget.Button{},
	widget.Label{},
	container.AppTabs{},
	container.Clip{},
	container.DirectionScope{},
	container.DocTabs{},
	container.InnerWindow{},
	container.MultipleWindows{},
	container.Navigation{},
	container.Opacity{},
	container.Paned{},
	container.PathClip{},
	container.RepaintBoundary{},
	container.Split{},
	container.ThemeOverride{},
	widget.DatePicker{},
	widget.DateTimePicker{},
	widget.FileTree{},
	widget.FontPicker{},
	widget.GridWrap{},
	widget.List{},
	widget.ListEditor[string]{},
	widget.Table{},
	widget.TableEditor[string]{},
	widget.ThemeSelector{},
	widget.TimePicker{},
	widget.Tree{},
	widget.TreeView{},
	widget.Check{},
	widget.CheckGroup{},
	widget.Chip{},
	widget.ChipGroup{},
	widget.ProgressBar{},
	widget.RadioGroup{},
	widget.RangeSlider{},
	widget.SearchSelect{},
	widget.SegmentedButton{},
	widget.Select{},
	widget.Slider{},
	widget.SpinBox{},
	widget.Switch{},
	widget.WheelPicker{},
	widget.Hyperlink{},
	widget.RichEntry{},
	widget.RichText{},
	widget.TextGrid{},
	widget.Accordion{},
	widget.AuthButton{},
	widget.Badge{},
	widget.BottomAppBar{},
	widget.ButtonGroup{},
	widget.Card{},
	widget.Carousel{},
	widget.FAB{},
	widget.FileIcon{},
	widget.Form{},
	widget.Icon{},
	widget.IconButton{},
	widget.Interactive{},
	widget.LoadingIndicator{},
	widget.NavigationBar{},
	widget.NavigationRail{},
	widget.ScrollIndicator{},
	widget.SplitButton{},
	widget.StatusBar{},
	widget.StatusBarLabel{},
	widget.SwipeArea{},
	widget.Toolbar{},
	widget.TopAppBar{},
	widget.ContextMenu{},
	widget.Menu{},
	widget.PopUp{},
	widget.Toast{},
	widget.Tooltip{},
	widget.BottomSheet{},
	widget.FABMenu{},
	widget.NavigationDrawer{},
	widget.SideSheet{},
	widget.Snackbar{},
	widget.ToolbarAction{},
	widget.TwoStateToolbarAction{},
	widget.Entry{},
	widget.NumericEntry{},
	widget.DateEntry{},
	widget.DateTimeEntry{},
	widget.SearchField{},
	widget.SelectEntry{},
	widget.CompletionPopup{},
	canvas.Arc{},
	canvas.BackdropBlur{},
	canvas.BoxShadow{},
	canvas.Circle{},
	canvas.Image{},
	canvas.Line{},
	canvas.LinearGradient{},
	canvas.Path{},
	canvas.Polygon{},
	canvas.RadialGradient{},
	canvas.Raster{},
	canvas.Rectangle{},
	canvas.Ripple{},
	canvas.Scene3D{},
	canvas.StyledText{},
	canvas.Text{},
	canvas.TextOnPath{},
}

func TestAccessors_NoExportedFields(t *testing.T) {
	for _, w := range converted {
		typ := reflect.TypeOf(w)
		for i := range typ.NumField() {
			f := typ.Field(i)
			assert.False(t, f.IsExported() && !f.Anonymous, "%s.%s is a field; make it a method", typ, f.Name)
		}
	}
}

// Whether an object shows is changed by Show and Hide only. The other fields of
// the shapes come later.
func TestAccessors_NoShapeHasAHiddenField(t *testing.T) {
	for _, shape := range []any{
		canvas.Arc{},
		canvas.BackdropBlur{},
		canvas.BoxShadow{},
		canvas.Circle{},
		canvas.Image{},
		canvas.Line{},
		canvas.LinearGradient{},
		canvas.Path{},
		canvas.Polygon{},
		canvas.RadialGradient{},
		canvas.Raster{},
		canvas.Rectangle{},
		canvas.Ripple{},
		canvas.Scene3D{},
		canvas.StyledText{},
		canvas.Text{},
		canvas.TextOnPath{},
	} {
		_, has := reflect.TypeOf(shape).FieldByName("Hidden")
		assert.False(t, has, "%T.Hidden is a field", shape)
	}
}

// A widget's constructor may hide it before it calls ExtendBaseWidget, as it
// could set the Hidden field.
func TestBaseWidget_HideBeforeExtendBaseWidget(t *testing.T) {
	test.NewTempApp(t)
	widget.ResetExtendWarningsForTests(t)
	var logged bytes.Buffer
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	l := &widget.Label{}
	l.Hide()
	assert.False(t, l.Visible())
	l.Show()
	l.Hide()
	l.ExtendBaseWidget(l)
	assert.False(t, l.Visible())
	assert.Empty(t, logged.String())
}

// drawnButton and drawnLabel count how often they are brought up to date.
type drawnButton struct {
	widget.Button
	draws int
}

func (b *drawnButton) SyncState() { b.draws++ }

type drawnLabel struct {
	widget.Label
	draws int
}

func (l *drawnLabel) SyncState() {
	l.draws++
	l.Label.SyncState()
}

type setterCase[W any] struct {
	name string
	set  func(W)
	got  func(W) any
	want any
}

// unseen are the cases of values that change nothing in the picture.
var unseen = map[string]bool{
	"Selectable":               true,
	"ShowTooltipWhenTruncated": true,
	// what the user can do
	"Required": true, "Excludable": true, "ReadOnly": true,
	// a menu shows them once it is open
	"MenuOptions": true, "Preferred": true,
	// shows during a drag
	"ShowValueIndicator": true,
	// what the user can do, or a menu shows
	"AllowReorder": true, "AllowReparent": true, "ContextActions": true,
	// no row is drawn for it
	"HiddenRoot": true,
	// the row under the mouse shows them
	"AllowRename": true, "AllowDelete": true,
	// the next sign-in, tap or swipe goes by them
	"ClientID": true, "Issuer": true, "Scopes": true, "MultiOpen": true,
	"MenuItems": true, "CursorStyle": true, "Follow": true, "Directions": true,
	// shows once it is open
	"Menu": true, "ContextItems": true, "TooltipText": true,
}

// provider are the cases of functions. They can't be compared, so the same one
// again draws.
var provider = map[string]bool{
	"Length": true, "MoreLength": true, "ChildUIDs": true, "IsBranch": true,
	"CreateItem": true, "CreateCell": true, "CreateHeader": true, "CreateNode": true,
	"UpdateItem": true, "UpdateCell": true, "UpdateHeader": true, "UpdateNode": true,
	"BarActions": true, // they hold functions
	"Validate":   true, "LineHighlighter": true, "StyleOverlay": true,
}

// checkSetters sets each value on a widget that is drawn already. The widget
// then has to look as one that had the value from the start, with no Refresh
// call, and setting the value again must not draw.
func checkSetters[W core.CanvasObject](t *testing.T, cases []setterCase[W], make func() W, draws func(W) *int) {
	t.Helper()
	// In a box, so the widget has its smallest height: a taller button changes
	// the shape of its corners at a refresh.
	checkSettersIn(t, geo.NewSize(140, 90), func(w W) *bellui.Container { return container.NewVBox(w) }, cases, make, draws)
}

// checkSettersIn is checkSetters for a widget in a box of its own choice.
func checkSettersIn[W core.CanvasObject](t *testing.T, size geo.Size, hold func(W) *bellui.Container,
	cases []setterCase[W], make func() W, draws func(W) *int,
) {
	t.Helper()
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			var box *bellui.Container
			show := func(w W) core.Canvas {
				box = hold(w)
				win := test.NewTempWindow(t, box)
				win.Resize(size)
				test.Frame(win.Canvas())
				return win.Canvas()
			}
			fresh := make()
			tt.set(fresh)
			want := show(fresh).Capture()

			w := make()
			c := show(w)
			before := c.Capture()
			*draws(w) = 0
			tt.set(w)
			assert.Equal(t, tt.want, tt.got(w))
			test.Frame(c)
			if !unseen[tt.name] && !reflect.DeepEqual(want, c.Capture()) {
				assert.NotZero(t, *draws(w), "nothing asked for it to be drawn")
			}
			// A window gives the widget its new height here. The test driver
			// doesn't. This only resizes: a Refresh would hide a missing one.
			box.Layout().Layout(box.Objects(), box.Size())
			got := c.Capture()
			assert.True(t, reflect.DeepEqual(want, got), "the change is not shown")
			if !unseen[tt.name] {
				assert.False(t, reflect.DeepEqual(before, got), "the case proves nothing: nothing changed")
			}

			*draws(w) = 0
			tt.set(w)
			test.Frame(c)
			if !provider[tt.name] {
				assert.Zero(t, *draws(w), "the same value again draws")
			}
		})
	}
}

func TestButton_Setters(t *testing.T) {
	test.NewTempApp(t)
	icon := theme.HomeIcon()
	checkSetters(t, []setterCase[*drawnButton]{
		{"Text", func(b *drawnButton) { b.SetText("Other") }, func(b *drawnButton) any { return b.Text() }, "Other"},
		{"NoText", func(b *drawnButton) { b.SetText("") }, func(b *drawnButton) any { return b.Text() }, ""},
		{"Icon", func(b *drawnButton) { b.SetIcon(icon) }, func(b *drawnButton) any { return b.Icon() }, icon},
		{"NoIcon", func(b *drawnButton) { b.SetIcon(nil) }, func(b *drawnButton) any { return b.Icon() }, nil},
		{"Importance", func(b *drawnButton) { b.SetImportance(widget.DangerImportance) }, func(b *drawnButton) any { return b.Importance() }, widget.DangerImportance},
		{"Style", func(b *drawnButton) { b.SetStyle(widget.ButtonStyleOutlined) }, func(b *drawnButton) any { return b.Style() }, widget.ButtonStyleOutlined},
		{"Elevated", func(b *drawnButton) { b.SetStyle(widget.ButtonStyleElevated) }, func(b *drawnButton) any { return b.Style() }, widget.ButtonStyleElevated},
		{"Alignment", func(b *drawnButton) { b.SetAlignment(widget.ButtonAlignTrailing) }, func(b *drawnButton) any { return b.Alignment() }, widget.ButtonAlignTrailing},
		{"IconPlacement", func(b *drawnButton) { b.SetIconPlacement(widget.ButtonIconTrailingText) }, func(b *drawnButton) any { return b.IconPlacement() }, widget.ButtonIconTrailingText},
	}, func() *drawnButton {
		b := &drawnButton{}
		b.ExtendBaseWidget(b)
		b.SetText("Go")
		b.SetIcon(theme.CancelIcon())
		return b
	}, func(b *drawnButton) *int { return &b.draws })
}

func TestLabel_Setters(t *testing.T) {
	test.NewTempApp(t)
	bold := bellui.TextStyle{Bold: true}
	checkSetters(t, []setterCase[*drawnLabel]{
		{"Text", func(l *drawnLabel) { l.SetText("Other") }, func(l *drawnLabel) any { return l.Text() }, "Other"},
		{"Alignment", func(l *drawnLabel) { l.SetAlignment(bellui.TextAlignTrailing) }, func(l *drawnLabel) any { return l.Alignment() }, bellui.TextAlignTrailing},
		{"Wrapping", func(l *drawnLabel) { l.SetWrapping(bellui.TextWrapWord) }, func(l *drawnLabel) any { return l.Wrapping() }, bellui.TextWrapWord},
		{"TextStyle", func(l *drawnLabel) { l.SetTextStyle(bold) }, func(l *drawnLabel) any { return l.TextStyle() }, bold},
		{"Truncation", func(l *drawnLabel) { l.SetTruncation(bellui.TextTruncateEllipsis) }, func(l *drawnLabel) any { return l.Truncation() }, bellui.TextTruncateEllipsis},
		{"Importance", func(l *drawnLabel) { l.SetImportance(widget.DangerImportance) }, func(l *drawnLabel) any { return l.Importance() }, widget.DangerImportance},
		{"SizeName", func(l *drawnLabel) { l.SetSizeName(theme.SizeNameHeadingText) }, func(l *drawnLabel) any { return l.SizeName() }, theme.SizeNameHeadingText},
		{"Selectable", func(l *drawnLabel) { l.SetSelectable(true) }, func(l *drawnLabel) any { return l.Selectable() }, true},
		{"ShowTooltipWhenTruncated", func(l *drawnLabel) { l.SetShowTooltipWhenTruncated(true) }, func(l *drawnLabel) any { return l.ShowTooltipWhenTruncated() }, true},
	}, func() *drawnLabel {
		l := &drawnLabel{}
		l.ExtendBaseWidget(l)
		l.SetText("A line of text wider than its window")
		return l
	}, func(l *drawnLabel) *int { return &l.draws })
}

// valueResource is a resource that Go can't compare: its value holds a slice.
type valueResource struct{ data []byte }

func (valueResource) Name() string      { return "value.svg" }
func (r valueResource) Content() []byte { return r.data }

func TestButton_SetIconTakesAResourceThatCannotBeCompared(t *testing.T) {
	test.NewTempApp(t)
	icon := valueResource{theme.HomeIcon().Content()}
	b := widget.NewButtonWithIcon("", icon, nil)
	assert.NotPanics(t, func() { b.SetIcon(icon) })
}

func TestButton_TappedHandlerAndListeners(t *testing.T) {
	test.NewTempApp(t)
	var got []string
	say := func(s string) func() { return func() { got = append(got, s) } }
	b := widget.NewButton("Save", say("first handler"))
	remove := b.AddTappedListener(say("a"))
	b.AddTappedListener(say("b"))

	b.SetOnTapped(say("handler"))
	test.Tap(b)
	assert.Equal(t, []string{"handler", "a", "b"}, got, "a new handler keeps the listeners")

	got = nil
	remove()
	b.SetOnTapped(nil)
	assert.Nil(t, b.OnTapped())
	b.PerformAccessibleAction(core.ActionPress)
	b.TypedKey(&event.KeyEvent{Name: event.KeySpace})
	assert.Equal(t, []string{"b", "b"}, got, "listeners hear every way to press, with no handler set")

	got = nil
	b.Disable()
	test.Tap(b)
	b.PerformAccessibleAction(core.ActionPress)
	assert.Empty(t, got)
}

func TestSetters_OnAWidgetNotDrawnYet(t *testing.T) {
	test.NewTempApp(t)
	b := &drawnButton{}
	l := &drawnLabel{}

	b.SetText("before ExtendBaseWidget")
	b.ExtendBaseWidget(b)
	l.ExtendBaseWidget(l)
	b.SetText("Go")
	b.SetImportance(widget.HighImportance)
	l.SetText("Name")
	l.SetWrapping(bellui.TextWrapWord)
	assert.Zero(t, b.draws)
	assert.Zero(t, l.draws)

	assert.Equal(t, widget.NewButton("Go", nil).MinSize(), b.MinSize())
	small := b.MinSize()
	b.SetText("A longer label")
	assert.Greater(t, b.MinSize().Width, small.Width, "it was measured, so it has a renderer to bring up to date")
}

func TestLabel_SetTextOutsideAWindowIsMeasuredAgain(t *testing.T) {
	test.NewTempApp(t)
	l := widget.NewLabel("One")
	l.SetWrapping(bellui.TextWrapWord)
	box := container.NewVBox(l)
	one := box.HeightForWidth(60)
	l.SetText("One and two and three and four")
	assert.Greater(t, box.HeightForWidth(60), one)
}

// A widget out of a window has no renderer, and what holds it may still keep a
// height it answered with.
func TestLabel_SetTextAfterItLeftItsWindowIsMeasuredAgain(t *testing.T) {
	test.NewTempApp(t)
	l := widget.NewLabel("One")
	l.SetWrapping(bellui.TextWrapWord)
	box := container.NewVBox(l)
	w := test.NewTempWindow(t, box)
	test.Frame(w.Canvas())
	w.SetContent(widget.NewLabel("Another page"))
	test.Frame(w.Canvas())

	one := box.HeightForWidth(60)
	w.SetContent(box)
	test.Frame(w.Canvas())
	assert.Equal(t, one, box.HeightForWidth(60))
	w.SetContent(widget.NewLabel("Another page"))
	test.Frame(w.Canvas())
	l.SetText("One and two and three and four")
	assert.Greater(t, box.HeightForWidth(60), one)
}

// loadButton is an app's own widget, built on a Button.
type loadButton struct {
	widget.Button
	loads int
}

func TestWith_KeepsTheTypeOfAWidgetThatEmbedsAnother(t *testing.T) {
	test.NewTempApp(t)
	made := &loadButton{}
	made.ExtendBaseWidget(made)

	got := bellui.With(made, func(b *loadButton) {
		b.SetText("Load")
		b.loads = 2
	})

	assert.Same(t, made, got)
	assert.Equal(t, "Load", got.Text())
	assert.Equal(t, 2, got.loads)
}
