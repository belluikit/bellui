package widget_test

import (
	"image/color"
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/auth"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/storage"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
	"github.com/stretchr/testify/assert"
)

// These count how often they are brought up to date, like drawnButton.
type (
	drawnAccordion struct {
		widget.Accordion
		draws int
	}
	drawnAuthButton struct {
		widget.AuthButton
		draws int
	}
	drawnBadge struct {
		widget.Badge
		draws int
	}
	drawnBottomAppBar struct {
		widget.BottomAppBar
		draws int
	}
	drawnButtonGroup struct {
		widget.ButtonGroup
		draws int
	}
	drawnCard struct {
		widget.Card
		draws int
	}
	drawnCarousel struct {
		widget.Carousel
		draws int
	}
	drawnFAB struct {
		widget.FAB
		draws int
	}
	drawnFileIcon struct {
		widget.FileIcon
		draws int
	}
	drawnForm struct {
		widget.Form
		draws int
	}
	drawnIcon struct {
		widget.Icon
		draws int
	}
	drawnIconButton struct {
		widget.IconButton
		draws int
	}
	drawnInteractive struct {
		widget.Interactive
		draws int
	}
	drawnLoadingIndicator struct {
		widget.LoadingIndicator
		draws int
	}
	drawnNavigationBar struct {
		widget.NavigationBar
		draws int
	}
	drawnNavigationRail struct {
		widget.NavigationRail
		draws int
	}
	drawnScrollIndicator struct {
		widget.ScrollIndicator
		draws int
	}
	drawnSplitButton struct {
		widget.SplitButton
		draws int
	}
	drawnStatusBar struct {
		widget.StatusBar
		draws int
	}
	drawnSwipeArea struct {
		widget.SwipeArea
		draws int
	}
	drawnToolbar struct {
		widget.Toolbar
		draws int
	}
	drawnTopAppBar struct {
		widget.TopAppBar
		draws int
	}
)

func (w *drawnAccordion) SyncState()        { w.draws++ }
func (w *drawnAuthButton) SyncState()       { w.draws++ }
func (w *drawnBadge) SyncState()            { w.draws++ }
func (w *drawnBottomAppBar) SyncState()     { w.draws++ }
func (w *drawnButtonGroup) SyncState()      { w.draws++ }
func (w *drawnCard) SyncState()             { w.draws++ }
func (w *drawnCarousel) SyncState()         { w.draws++ }
func (w *drawnFAB) SyncState()              { w.draws++ }
func (w *drawnFileIcon) SyncState()         { w.draws++ }
func (w *drawnForm) SyncState()             { w.draws++ }
func (w *drawnIcon) SyncState()             { w.draws++ }
func (w *drawnIconButton) SyncState()       { w.draws++ }
func (w *drawnInteractive) SyncState()      { w.draws++ }
func (w *drawnLoadingIndicator) SyncState() { w.draws++ }
func (w *drawnNavigationBar) SyncState()    { w.draws++ }
func (w *drawnNavigationRail) SyncState()   { w.draws++ }
func (w *drawnScrollIndicator) SyncState()  { w.draws++ }
func (w *drawnSplitButton) SyncState()      { w.draws++ }
func (w *drawnStatusBar) SyncState()        { w.draws++ }
func (w *drawnSwipeArea) SyncState()        { w.draws++ }
func (w *drawnToolbar) SyncState()          { w.draws++ }
func (w *drawnTopAppBar) SyncState()        { w.draws++ }

var barSize = geo.NewSize(320, 240)

// block is an object to put in a widget.
func block(c color.Color, w, h float32) core.CanvasObject {
	r := canvas.NewRectangle(c)
	r.SetMinSize(geo.NewSize(w, h))
	return r
}

var (
	red   = color.NRGBA{R: 200, A: 255}
	green = color.NRGBA{G: 200, A: 255}
)

func topLeft[W core.CanvasObject](w W) *bellui.Container {
	return bellui.NewContainer(smallest{}, w)
}

// smallest puts each object in the corner, at its smallest size.
type smallest struct{}

func (smallest) MinSize([]core.CanvasObject) geo.Size { return geo.Size{} }

func (smallest) HeightForWidth([]core.CanvasObject, float32) float32 { return 0 }

func (smallest) Layout(objects []core.CanvasObject, _ geo.Size) {
	for _, o := range objects {
		o.Resize(o.MinSize())
	}
}

func TestAccordion_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnAccordion
	items := []*widget.AccordionItem{widget.NewAccordionItem("A", widget.NewLabel("a")), widget.NewAccordionItem("B", widget.NewLabel("b"))}
	checkSettersIn(t, barSize, filling[W], []setterCase[W]{
		{"Items", func(w W) { w.SetItems(items[1:]) }, func(w W) any { return w.Items() }, items[1:]},
		{"NoItems", func(w W) { w.SetItems(nil) }, func(w W) any { return w.Items() }, []*widget.AccordionItem(nil)},
		{"MultiOpen", func(w W) { w.SetMultiOpen(true) }, func(w W) any { return w.MultiOpen() }, true},
	}, func() W {
		w := &drawnAccordion{}
		w.ExtendBaseWidget(w)
		w.SetItems(items)
		return w
	}, func(w W) *int { return &w.draws })
}

func TestAuthButton_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnAuthButton
	checkSettersIn(t, barSize, topLeft[W], []setterCase[W]{
		{"Provider", func(w W) { w.SetProvider("github") }, func(w W) any { return w.Provider() }, "github"},
		{"ClientID", func(w W) { w.SetClientID("id") }, func(w W) any { return w.ClientID() }, "id"},
		{"Issuer", func(w W) { w.SetIssuer("https://example.com") }, func(w W) any { return w.Issuer() }, "https://example.com"},
		{"Scopes", func(w W) { w.SetScopes("a b") }, func(w W) any { return w.Scopes() }, "a b"},
		{"Text", func(w W) { w.SetText("Go on") }, func(w W) any { return w.Text() }, "Go on"},
		{"Logo", func(w W) { w.SetLogo(theme.HomeIcon()) }, func(w W) any { return w.Logo() }, theme.HomeIcon()},
	}, func() W {
		w := &drawnAuthButton{}
		w.ExtendBaseWidget(w)
		w.SetProvider("google")
		return w
	}, func(w W) *int { return &w.draws })
}

func TestAuthButton_LogoComesAndGoes(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnAuthButton
	checkSettersIn(t, barSize, topLeft[W], []setterCase[W]{
		{"Logo", func(w W) { w.SetLogo(theme.HomeIcon()) }, func(w W) any { return w.Logo() }, theme.HomeIcon()},
		{"Provider", func(w W) { w.SetProvider("google") }, func(w W) any { return w.Provider() }, "google"},
	}, func() W {
		w := &drawnAuthButton{}
		w.ExtendBaseWidget(w)
		w.SetProvider("custom")
		return w
	}, func(w W) *int { return &w.draws })
}

func TestBadge_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnBadge
	other := block(green, 60, 50)
	checkSettersIn(t, barSize, topLeft[W], []setterCase[W]{
		{"Count", func(w W) { w.SetCount(12) }, func(w W) any { return w.Count() }, 12},
		{"ManyCount", func(w W) { w.SetCount(1200) }, func(w W) any { return w.Count() }, 1200},
		{"Content", func(w W) { w.SetContent(other) }, func(w W) any { return w.Content() }, other},
		{"NoContent", func(w W) { w.SetContent(nil) }, func(w W) any { return w.Content() }, nil},
	}, func() W {
		w := &drawnBadge{}
		w.ExtendBaseWidget(w)
		w.SetContent(block(red, 40, 40))
		return w
	}, func(w W) *int { return &w.draws })
}

func TestBottomAppBar_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnBottomAppBar
	more := []*widget.BottomAppBarAction{{Icon: theme.HomeIcon()}, {Icon: theme.SearchIcon()}}
	fab := widget.NewFAB(theme.ContentAddIcon(), nil)
	checkSettersIn(t, barSize, filling[W], []setterCase[W]{
		{"Actions", func(w W) { w.SetActions(more) }, func(w W) any { return w.Actions() }, more},
		{"NoActions", func(w W) { w.SetActions(nil) }, func(w W) any { return w.Actions() }, []*widget.BottomAppBarAction(nil)},
		{"FAB", func(w W) { w.SetFAB(fab) }, func(w W) any { return w.FAB() }, fab},
	}, func() W {
		w := &drawnBottomAppBar{}
		w.ExtendBaseWidget(w)
		w.SetActions(more[:1])
		return w
	}, func(w W) *int { return &w.draws })
}

func TestButtonGroup_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnButtonGroup
	buttons := []*widget.Button{widget.NewButton("A", nil), widget.NewButton("B", nil)}
	checkSettersIn(t, barSize, topLeft[W], []setterCase[W]{
		{"Buttons", func(w W) { w.SetButtons(buttons) }, func(w W) any { return w.Buttons() }, buttons},
		{"NoButtons", func(w W) { w.SetButtons(nil) }, func(w W) any { return w.Buttons() }, []*widget.Button(nil)},
	}, func() W {
		w := &drawnButtonGroup{}
		w.ExtendBaseWidget(w)
		w.SetButtons(buttons[:1])
		return w
	}, func(w W) *int { return &w.draws })
}

func TestCard_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnCard
	img := canvas.NewImageFromResource(theme.HomeIcon())
	other := block(green, 60, 50)
	checkSettersIn(t, barSize, topLeft[W], []setterCase[W]{
		{"Title", func(w W) { w.SetTitle("Other title") }, func(w W) any { return w.Title() }, "Other title"},
		{"Subtitle", func(w W) { w.SetSubtitle("Other subtitle") }, func(w W) any { return w.Subtitle() }, "Other subtitle"},
		{"NoTitle", func(w W) { w.SetTitle("") }, func(w W) any { return w.Title() }, ""},
		{"Image", func(w W) { w.SetImage(img) }, func(w W) any { return w.Image() }, img},
		{"Content", func(w W) { w.SetContent(other) }, func(w W) any { return w.Content() }, other},
		{"NoContent", func(w W) { w.SetContent(nil) }, func(w W) any { return w.Content() }, nil},
		{"Filled", func(w W) { w.SetStyle(widget.CardStyleFilled) }, func(w W) any { return w.Style() }, widget.CardStyleFilled},
		{"Outlined", func(w W) { w.SetStyle(widget.CardStyleOutlined) }, func(w W) any { return w.Style() }, widget.CardStyleOutlined},
	}, func() W {
		w := &drawnCard{}
		w.ExtendBaseWidget(w)
		w.SetTitle("Title")
		w.SetSubtitle("Subtitle")
		w.SetContent(block(red, 40, 40))
		return w
	}, func(w W) *int { return &w.draws })
}

func TestCard_BecomesElevated(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnCard
	checkSettersIn(t, barSize, topLeft[W], []setterCase[W]{
		{"Elevated", func(w W) { w.SetStyle(widget.CardStyleElevated) }, func(w W) any { return w.Style() }, widget.CardStyleElevated},
	}, func() W {
		w := &drawnCard{}
		w.ExtendBaseWidget(w)
		w.SetTitle("Title")
		w.SetStyle(widget.CardStyleOutlined)
		return w
	}, func(w W) *int { return &w.draws })
}

func TestCarousel_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnCarousel
	items := []core.CanvasObject{block(red, 40, 40), block(green, 40, 40), widget.NewLabel("third")}
	checkSettersIn(t, barSize, filling[W], []setterCase[W]{
		{"Items", func(w W) { w.SetItems(items[1:]) }, func(w W) any { return w.Items() }, items[1:]},
		{"CurrentItem", func(w W) { w.SetCurrentItem(1) }, func(w W) any { return w.CurrentItem() }, 1},
		{"CurrentItemSilently", func(w W) { w.SetCurrentItemSilently(1) }, func(w W) any { return w.CurrentItem() }, 1},
		{"PastTheEnd", func(w W) { w.SetCurrentItem(9) }, func(w W) any { return w.CurrentItem() }, 2},
	}, func() W {
		w := &drawnCarousel{}
		w.ExtendBaseWidget(w)
		w.SetItems(items)
		return w
	}, func(w W) *int { return &w.draws })
}

func TestFAB_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnFAB
	checkSettersIn(t, barSize, topLeft[W], []setterCase[W]{
		{"Icon", func(w W) { w.SetIcon(theme.SearchIcon()) }, func(w W) any { return w.Icon() }, theme.SearchIcon()},
		{"NoIcon", func(w W) { w.SetIcon(nil) }, func(w W) any { return w.Icon() }, nil},
		{"Text", func(w W) { w.SetText("Add") }, func(w W) any { return w.Text() }, "Add"},
		{"Style", func(w W) { w.SetStyle(widget.FABStyleTertiary) }, func(w W) any { return w.Style() }, widget.FABStyleTertiary},
	}, func() W {
		w := &drawnFAB{}
		w.ExtendBaseWidget(w)
		w.SetIcon(theme.HomeIcon())
		return w
	}, func(w W) *int { return &w.draws })
}

func TestFileIcon_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnFileIcon
	mp3 := storage.NewFileURI("/a/b.mp3")
	checkSettersIn(t, barSize, filling[W], []setterCase[W]{
		{"URI", func(w W) { w.SetURI(mp3) }, func(w W) any { return w.URI() }, mp3},
		{"NoURI", func(w W) { w.SetURI(nil) }, func(w W) any { return w.URI() }, nil},
	}, func() W {
		w := &drawnFileIcon{}
		w.ExtendBaseWidget(w)
		w.SetURI(storage.NewFileURI("/a/b.zip"))
		return w
	}, func(w W) *int { return &w.draws })
}

func TestForm_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnForm
	items := []*widget.FormItem{widget.NewFormItem("Name", widget.NewLabel("a")), widget.NewFormItem("Email", widget.NewLabel("b"))}
	checkSettersIn(t, barSize, filling[W], []setterCase[W]{
		{"Items", func(w W) { w.SetItems(items) }, func(w W) any { return w.Items() }, items},
		{"ReplacedItems", func(w W) { w.SetItems(items[1:]) }, func(w W) any { return w.Items() }, items[1:]},
		{"NoItems", func(w W) { w.SetItems(nil) }, func(w W) any { return w.Items() }, []*widget.FormItem(nil)},
		{"SubmitText", func(w W) { w.SetSubmitText("Send") }, func(w W) any { return w.SubmitText() }, "Send"},
		{"CancelText", func(w W) { w.SetCancelText("Back") }, func(w W) any { return w.CancelText() }, "Back"},
		{"Orientation", func(w W) { w.SetOrientation(widget.Vertical) }, func(w W) any { return w.Orientation() }, widget.Vertical},
		{"NoSubmit", func(w W) { w.SetOnSubmit(nil) }, func(w W) any { return w.OnSubmit() == nil }, true},
		{"NoCancel", func(w W) { w.SetOnCancel(nil) }, func(w W) any { return w.OnCancel() == nil }, true},
	}, func() W {
		w := &drawnForm{}
		w.ExtendBaseWidget(w)
		w.SetItems(items[:1])
		w.SetOnSubmit(func() {})
		w.SetOnCancel(func() {})
		return w
	}, func(w W) *int { return &w.draws })
}

func TestIcon_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnIcon
	checkSettersIn(t, barSize, topLeft[W], []setterCase[W]{
		{"Resource", func(w W) { w.SetResource(theme.SearchIcon()) }, func(w W) any { return w.Resource() }, theme.SearchIcon()},
		{"NoResource", func(w W) { w.SetResource(nil) }, func(w W) any { return w.Resource() }, nil},
		{"IconSize", func(w W) { w.SetIconSize(60) }, func(w W) any { return w.IconSize() }, float32(60)},
		{"Color", func(w W) { w.SetColor(red) }, func(w W) any { return w.Color() }, red},
	}, func() W {
		w := &drawnIcon{}
		w.ExtendBaseWidget(w)
		w.SetResource(theme.HomeIcon())
		return w
	}, func(w W) *int { return &w.draws })
}

func TestIconButton_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnIconButton
	checkSettersIn(t, barSize, topLeft[W], []setterCase[W]{
		{"Icon", func(w W) { w.SetIcon(theme.SearchIcon()) }, func(w W) any { return w.Icon() }, theme.SearchIcon()},
		{"NoIcon", func(w W) { w.SetIcon(nil) }, func(w W) any { return w.Icon() }, nil},
		{"Style", func(w W) { w.SetStyle(widget.IconButtonStyleFilled) }, func(w W) any { return w.Style() }, widget.IconButtonStyleFilled},
		{"StandardStyle", func(w W) { w.SetStyle(widget.IconButtonStyleStandard) }, func(w W) any { return w.Style() }, widget.IconButtonStyleStandard},
		{"ButtonSize", func(w W) { w.SetButtonSize(widget.IconButtonSizeLarge) }, func(w W) any { return w.ButtonSize() }, widget.IconButtonSizeLarge},
		{"Importance", func(w W) { w.SetImportance(widget.DangerImportance) }, func(w W) any { return w.Importance() }, widget.DangerImportance},
	}, func() W {
		w := &drawnIconButton{}
		w.ExtendBaseWidget(w)
		w.SetIcon(theme.HomeIcon())
		w.SetStyle(widget.IconButtonStyleOutlined)
		return w
	}, func(w W) *int { return &w.draws })
}

func TestInteractive_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnInteractive
	other := block(green, 60, 50)
	checkSettersIn(t, barSize, topLeft[W], []setterCase[W]{
		{"Content", func(w W) { w.SetContent(other) }, func(w W) any { return w.Content() }, other},
		{"NoContent", func(w W) { w.SetContent(nil) }, func(w W) any { return w.Content() }, nil},
		{"CursorStyle", func(w W) { w.SetCursorStyle(desktop.PointerCursor) }, func(w W) any { return w.CursorStyle() }, desktop.PointerCursor},
	}, func() W {
		w := &drawnInteractive{}
		w.ExtendBaseWidget(w)
		w.SetContent(block(red, 40, 40))
		return w
	}, func(w W) *int { return &w.draws })
}

func TestNavigationBar_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnNavigationBar
	items := []*widget.NavigationBarItem{{Label: "A", Icon: theme.HomeIcon()}, {Label: "B", Icon: theme.SearchIcon()}, {Label: "C", Icon: theme.InfoIcon()}}
	checkSettersIn(t, barSize, filling[W], []setterCase[W]{
		{"Items", func(w W) { w.SetItems(items[:2]) }, func(w W) any { return w.Items() }, items[:2]},
		{"Selected", func(w W) { w.SetSelected(1) }, func(w W) any { return w.Selected() }, 1},
		{"SelectedSilently", func(w W) { w.SetSelectedSilently(1) }, func(w W) any { return w.Selected() }, 1},
		{"NoneSelected", func(w W) { w.SetSelected(-1) }, func(w W) any { return w.Selected() }, -1},
	}, func() W {
		w := &drawnNavigationBar{}
		w.ExtendBaseWidget(w)
		w.SetItems(items)
		return w
	}, func(w W) *int { return &w.draws })
}

func TestNavigationRail_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnNavigationRail
	items := []*widget.NavigationRailItem{{Label: "A", Icon: theme.HomeIcon()}, {Label: "B", Icon: theme.SearchIcon()}, {Label: "C", Icon: theme.InfoIcon()}}
	checkSettersIn(t, barSize, filling[W], []setterCase[W]{
		{"Items", func(w W) { w.SetItems(items[:2]) }, func(w W) any { return w.Items() }, items[:2]},
		{"Selected", func(w W) { w.SetSelected(1) }, func(w W) any { return w.Selected() }, 1},
		{"SelectedSilently", func(w W) { w.SetSelectedSilently(1) }, func(w W) any { return w.Selected() }, 1},
		{"NoneSelected", func(w W) { w.SetSelected(-1) }, func(w W) any { return w.Selected() }, -1},
		{"ShowLabels", func(w W) { w.SetShowLabels(false) }, func(w W) any { return w.ShowLabels() }, false},
	}, func() W {
		w := &drawnNavigationRail{}
		w.ExtendBaseWidget(w)
		w.SetItems(items)
		w.SetShowLabels(true)
		return w
	}, func(w W) *int { return &w.draws })
}

func TestSplitButton_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnSplitButton
	items := []*bellui.MenuItem{bellui.NewMenuItem("Later", nil)}
	checkSettersIn(t, barSize, topLeft[W], []setterCase[W]{
		{"Text", func(w W) { w.SetText("Send later") }, func(w W) any { return w.Text() }, "Send later"},
		{"Icon", func(w W) { w.SetIcon(theme.SearchIcon()) }, func(w W) any { return w.Icon() }, theme.SearchIcon()},
		{"MenuItems", func(w W) { w.SetMenuItems(items) }, func(w W) any { return w.MenuItems() }, items},
	}, func() W {
		w := &drawnSplitButton{}
		w.ExtendBaseWidget(w)
		w.SetText("Send")
		return w
	}, func(w W) *int { return &w.draws })
}

func TestSplitButton_LosesItsIcon(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnSplitButton
	checkSettersIn(t, barSize, topLeft[W], []setterCase[W]{
		{"Icon", func(w W) { w.SetIcon(nil) }, func(w W) any { return w.Icon() }, nil},
	}, func() W {
		w := &drawnSplitButton{}
		w.ExtendBaseWidget(w)
		w.SetText("Send")
		w.SetIcon(theme.HomeIcon())
		return w
	}, func(w W) *int { return &w.draws })
}

func TestStatusBar_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnStatusBar
	items := []widget.StatusBarItem{widget.NewStatusBarLabel("Other"), widget.NewStatusBarSpacer(), widget.NewStatusBarLabel("Second")}
	checkSettersIn(t, barSize, filling[W], []setterCase[W]{
		{"Items", func(w W) { w.SetItems(items...) }, func(w W) any { return w.Items() }, items},
		{"NoItems", func(w W) { w.SetItems() }, func(w W) any { return w.Items() }, []widget.StatusBarItem(nil)},
	}, func() W {
		w := &drawnStatusBar{}
		w.ExtendBaseWidget(w)
		w.SetItems(widget.NewStatusBarLabel("First"))
		return w
	}, func(w W) *int { return &w.draws })
}

func TestSwipeArea_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnSwipeArea
	other := block(green, 60, 50)
	ways := map[widget.SwipeDirection]widget.SwipeCardMode{widget.SwipeLeft: widget.SwipeIgnore}
	checkSettersIn(t, barSize, topLeft[W], []setterCase[W]{
		{"Content", func(w W) { w.SetContent(other) }, func(w W) any { return w.Content() }, other},
		{"NoContent", func(w W) { w.SetContent(nil) }, func(w W) any { return w.Content() }, nil},
		{"Follow", func(w W) { w.SetFollow(true) }, func(w W) any { return w.Follow() }, true},
		{"Directions", func(w W) { w.SetDirections(ways) }, func(w W) any { return w.Directions() }, ways},
	}, func() W {
		w := &drawnSwipeArea{}
		w.ExtendBaseWidget(w)
		w.SetContent(block(red, 40, 40))
		return w
	}, func(w W) *int { return &w.draws })
}

func TestToolbar_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnToolbar
	items := []widget.ToolbarItem{widget.NewToolbarAction(theme.HomeIcon(), nil), widget.NewToolbarSpacer(), widget.NewToolbarAction(theme.SearchIcon(), nil)}
	checkSettersIn(t, barSize, filling[W], []setterCase[W]{
		{"Items", func(w W) { w.SetItems(items) }, func(w W) any { return w.Items() }, items},
		{"NoItems", func(w W) { w.SetItems(nil) }, func(w W) any { return w.Items() }, []widget.ToolbarItem(nil)},
	}, func() W {
		w := &drawnToolbar{}
		w.ExtendBaseWidget(w)
		w.SetItems(items[:1])
		return w
	}, func(w W) *int { return &w.draws })
}

func TestTopAppBar_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnTopAppBar
	actions := []widget.TopAppBarAction{{Icon: theme.SearchIcon()}}
	checkSettersIn(t, barSize, filling[W], []setterCase[W]{
		{"Title", func(w W) { w.SetTitle("Other") }, func(w W) any { return w.Title() }, "Other"},
		{"NavigationIcon", func(w W) { w.SetNavigationIcon(theme.HomeIcon()) }, func(w W) any { return w.NavigationIcon() }, theme.HomeIcon()},
		{"NoNavigationIcon", func(w W) { w.SetNavigationIcon(nil) }, func(w W) any { return w.NavigationIcon() }, nil},
		{"BarActions", func(w W) { w.SetActions(actions) }, func(w W) any { return w.Actions() }, actions},
	}, func() W {
		w := &drawnTopAppBar{}
		w.ExtendBaseWidget(w)
		w.SetTitle("Title")
		w.SetNavigationIcon(theme.MenuIcon())
		return w
	}, func(w W) *int { return &w.draws })
}

func TestLoadingIndicator_SetShape(t *testing.T) {
	test.NewTempApp(t)
	for _, from := range []widget.LoadingShape{widget.LoadingShapeRect, widget.LoadingShapeCircle, widget.LoadingShapeText} {
		for _, to := range []widget.LoadingShape{widget.LoadingShapeRect, widget.LoadingShapeCircle, widget.LoadingShapeText} {
			w := &drawnLoadingIndicator{}
			w.ExtendBaseWidget(w)
			w.SetShape(from)
			win := test.NewTempWindow(t, topLeft(w))
			test.Frame(win.Canvas())
			w.draws = 0
			w.SetShape(to)
			test.Frame(win.Canvas())
			assert.Equal(t, to, w.Shape())
			if from == to {
				assert.Zero(t, w.draws, "the same value again draws")
			}
			fresh := widget.NewLoadingIndicator(to)
			assert.Equal(t, fresh.MinSize(), w.MinSize())
			// The shimmer moves, so the pictures can't be compared: the shapes are.
			got, want := test.TempWidgetRenderer(t, w).Objects()[0], test.TempWidgetRenderer(t, fresh).Objects()[0]
			assert.IsType(t, want, got)
			if r, ok := want.(*canvas.Rectangle); ok {
				assert.Equal(t, r.CornerRadius(), got.(*canvas.Rectangle).CornerRadius())
			}
		}
	}
}

func TestScrollIndicator_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnScrollIndicator
	scroll := func(length float32) *container.Scroll {
		s := container.NewScroll(block(red, 40, length))
		s.Resize(geo.NewSize(100, 100))
		return s
	}
	first, other := scroll(400), scroll(1000)
	checkSettersIn(t, barSize, filling[W], []setterCase[W]{
		{"Scroll", func(w W) { w.SetScroll(other) }, func(w W) any { return w.Scroll() }, other},
		{"NoScroll", func(w W) { w.SetScroll(nil) }, func(w W) any { return w.Scroll() == nil }, true},
		{"Placement", func(w W) { w.SetPlacement(widget.ScrollIndicatorTopLeft) }, func(w W) any { return w.Placement() }, widget.ScrollIndicatorTopLeft},
	}, func() W {
		w := &drawnScrollIndicator{}
		w.ExtendBaseWidget(w)
		w.SetScroll(first)
		return w
	}, func(w W) *int { return &w.draws })

	// It follows the scroll it has, and no longer the one it had.
	w := &drawnScrollIndicator{}
	w.ExtendBaseWidget(w)
	w.SetScroll(first)
	win := test.NewTempWindow(t, container.NewStack(w))
	test.Frame(win.Canvas())
	w.SetScroll(other)
	test.Frame(win.Canvas())
	w.draws = 0
	first.ScrollToOffset(geo.NewPos(0, 50))
	test.Frame(win.Canvas())
	assert.Zero(t, w.draws, "it still follows the scroll it had")
	other.ScrollToOffset(geo.NewPos(0, 50))
	test.Frame(win.Canvas())
	assert.NotZero(t, w.draws, "it doesn't follow its scroll")
}

func TestStatusBarLabel_Setters(t *testing.T) {
	test.NewTempApp(t)
	long := "a text that is far too long to be shown whole in a bar of this width"
	for name, set := range map[string]func(*widget.StatusBarLabel){
		"Text":       func(l *widget.StatusBarLabel) { l.SetText("other") },
		"Icon":       func(l *widget.StatusBarLabel) { l.SetIcon(theme.HomeIcon()) },
		"NoIcon":     func(l *widget.StatusBarLabel) { l.SetIcon(nil) },
		"NoTruncate": func(l *widget.StatusBarLabel) { l.SetNoTruncate(true) },
	} {
		t.Run(name, func(t *testing.T) {
			show := func(l *widget.StatusBarLabel) (*drawnStatusBar, core.Canvas) {
				bar := &drawnStatusBar{}
				bar.ExtendBaseWidget(bar)
				bar.SetItems(l)
				w := test.NewTempWindow(t, container.NewWithoutLayout(bar))
				w.Resize(barSize)
				bar.Resize(geo.NewSize(120, 40))
				test.Frame(w.Canvas())
				return bar, w.Canvas()
			}
			make := func() *widget.StatusBarLabel { return widget.NewStatusBarLabelWithIcon(long, theme.InfoIcon()) }
			fresh, l := make(), make()
			set(fresh)
			wantBar, wantCanvas := show(fresh)
			want, wantMin := wantCanvas.Capture(), wantBar.MinSize()
			bar, c := show(l)
			before, beforeMin := c.Capture(), bar.MinSize()
			set(l)
			test.Frame(c)
			assert.Equal(t, wantMin, bar.MinSize())
			assert.True(t, assert.ObjectsAreEqual(want, c.Capture()), "the change is not shown")
			assert.False(t, assert.ObjectsAreEqual(before, want) && beforeMin == wantMin, "the case proves nothing")
			bar.draws = 0
			set(l)
			test.Frame(c)
			assert.Zero(t, bar.draws, "the same value again draws")
		})
	}
	l := widget.NewStatusBarLabelWithIcon("a", theme.HomeIcon())
	assert.Equal(t, "a", l.Text())
	assert.Equal(t, theme.HomeIcon(), l.Icon())
	assert.False(t, l.NoTruncate())
	l.SetNoTruncate(true)
	assert.True(t, l.NoTruncate())
}

func TestCarousel_Reports(t *testing.T) {
	test.NewTempApp(t)
	c := widget.NewCarousel(block(red, 9, 9), block(green, 9, 9), block(red, 9, 9))
	index := func(as func(string, ...any)) func(int) { return func(i int) { as("%d", i) } }
	checkReports(t, report{
		name:    "Carousel",
		handler: func(as func(string, ...any)) { c.SetOnChanged(index(as)) },
		listen:  func(as func(string, ...any)) func() { return c.AddChangedListener(index(as)) },
		cause:   func() { c.SetCurrentItem(2) },
		silent:  func() { c.SetCurrentItemSilently(0) },
		want:    "2",
	})
	c.SetCurrentItemSilently(2)
	heard := false
	c.AddChangedListener(func(int) { heard = true })
	c.SetItems(c.Items()[:2])
	assert.Equal(t, 1, c.CurrentItem(), "the last one there is")
	assert.False(t, heard)
	c.SetItems(nil)
	assert.Equal(t, 0, c.CurrentItem())
	c.Previous()
	assert.False(t, heard)
}

func TestNavigation_Reports(t *testing.T) {
	test.NewTempApp(t)
	index := func(as func(string, ...any)) func(int) { return func(i int) { as("%d", i) } }
	b := widget.NewNavigationBar([]*widget.NavigationBarItem{{Label: "A"}, {Label: "B"}}, nil)
	checkReports(t, report{
		name:    "NavigationBar",
		handler: func(as func(string, ...any)) { b.SetOnChanged(index(as)) },
		listen:  func(as func(string, ...any)) func() { return b.AddChangedListener(index(as)) },
		cause:   func() { b.SetSelected(1) },
		silent:  func() { b.SetSelectedSilently(0) },
		want:    "1",
	})
	r := widget.NewNavigationRail([]*widget.NavigationRailItem{{Label: "A"}, {Label: "B"}}, nil)
	checkReports(t, report{
		name:    "NavigationRail",
		handler: func(as func(string, ...any)) { r.SetOnChanged(index(as)) },
		listen:  func(as func(string, ...any)) func() { return r.AddChangedListener(index(as)) },
		cause:   func() { r.SetSelected(1) },
		silent:  func() { r.SetSelectedSilently(0) },
		want:    "1",
	})

	// A tap reports also on the one that is selected.
	var heard []int
	r.AddChangedListener(func(i int) { heard = append(heard, i) })
	b.AddChangedListener(func(i int) { heard = append(heard, 10+i) })
	for _, w := range []core.CanvasObject{r, b} {
		win := test.NewTempWindow(t, w)
		win.SetPadded(false)
		win.Resize(geo.NewSize(200, 200))
		test.Frame(win.Canvas())
		test.TapCanvas(win.Canvas(), geo.NewPos(20, 30))
		test.TapCanvas(win.Canvas(), geo.NewPos(20, 30))
	}
	assert.Equal(t, []int{0, 0, 10, 10}, heard)
}

// checkEvent checks that cause reaches the handler and then the listeners, and
// not one that was removed, nor a handler that was taken away.
func checkEvent[F any](t *testing.T, name string, get func() F, set func(F), add func(F) func(), hear func(say func()) F, cause func()) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		var heard []string
		as := func(who string) F { return hear(func() { heard = append(heard, who) }) }
		var none F
		assert.Nil(t, get())
		cause()
		remove := add(as("a"))
		cause()
		assert.Equal(t, []string{"a"}, heard, "a listener alone")
		heard = nil
		add(as("b"))
		set(as("handler"))
		assert.NotNil(t, get())
		cause()
		assert.Equal(t, []string{"handler", "a", "b"}, heard)
		heard = nil
		remove()
		set(none)
		cause()
		assert.Equal(t, []string{"b"}, heard)
	})
}

func TestBars_Events(t *testing.T) {
	test.NewTempApp(t)
	tap := &event.PointEvent{Position: geo.NewPos(5, 5)}
	plain := func(say func()) func() { return say }
	point := func(say func()) func(*event.PointEvent) {
		return func(ev *event.PointEvent) {
			assert.Same(t, tap, ev)
			say()
		}
	}

	f := widget.NewFAB(theme.HomeIcon(), nil)
	checkEvent(t, "FAB", f.OnTapped, f.SetOnTapped, f.AddTappedListener, plain, func() { f.Tapped(tap) })
	fa := widget.NewFAB(theme.HomeIcon(), nil)
	checkEvent(t, "FABAction", fa.OnTapped, fa.SetOnTapped, fa.AddTappedListener, plain, func() { fa.PerformAccessibleAction(core.ActionPress) })
	b := widget.NewIconButton(theme.HomeIcon(), nil)
	checkEvent(t, "IconButton", b.OnTapped, b.SetOnTapped, b.AddTappedListener, plain, func() { b.Tapped(tap) })
	ba := widget.NewIconButton(theme.HomeIcon(), nil)
	checkEvent(t, "IconButtonAction", ba.OnTapped, ba.SetOnTapped, ba.AddTappedListener, plain, func() { ba.PerformAccessibleAction(core.ActionPress) })
	s := widget.NewSplitButton("Send", nil, nil)
	s.Resize(s.MinSize())
	checkEvent(t, "SplitButton", s.OnTapped, s.SetOnTapped, s.AddTappedListener, plain, func() { s.Tapped(tap) })
	bar := widget.NewTopAppBar("Title", theme.MenuIcon(), nil)
	win := test.NewTempWindow(t, bar)
	win.Resize(barSize)
	test.Frame(win.Canvas())
	checkEvent(t, "TopAppBar", bar.OnNavigation, bar.SetOnNavigation, bar.AddNavigationListener, plain, func() { test.TapCanvas(win.Canvas(), geo.NewPos(36, barSize.Height/2)) })

	i := widget.NewInteractive(block(red, 40, 40))
	drag, scroll, hover := &event.DragEvent{}, &event.ScrollEvent{}, &event.HoverEvent{}
	over := func(say func()) func(*event.HoverEvent) {
		return func(ev *event.HoverEvent) {
			assert.Same(t, hover, ev)
			say()
		}
	}
	checkEvent(t, "Tapped", i.OnTapped, i.SetOnTapped, i.AddTappedListener, point, func() { i.Tapped(tap) })
	checkEvent(t, "DoubleTapped", i.OnDoubleTapped, i.SetOnDoubleTapped, i.AddDoubleTappedListener, point, func() { i.DoubleTapped(tap) })
	checkEvent(t, "TappedSecondary", i.OnTappedSecondary, i.SetOnTappedSecondary, i.AddTappedSecondaryListener, point, func() { i.TappedSecondary(tap) })
	checkEvent(t, "Dragged", i.OnDragged, i.SetOnDragged, i.AddDraggedListener, func(say func()) func(*event.DragEvent) {
		return func(ev *event.DragEvent) {
			assert.Same(t, drag, ev)
			say()
		}
	}, func() { i.Dragged(drag) })
	checkEvent(t, "DragEnd", i.OnDragEnd, i.SetOnDragEnd, i.AddDragEndListener, plain, i.DragEnd)
	checkEvent(t, "Scrolled", i.OnScrolled, i.SetOnScrolled, i.AddScrolledListener, func(say func()) func(*event.ScrollEvent) {
		return func(ev *event.ScrollEvent) {
			assert.Same(t, scroll, ev)
			say()
		}
	}, func() { i.Scrolled(scroll) })
	checkEvent(t, "HoverIn", i.OnHoverIn, i.SetOnHoverIn, i.AddHoverInListener, over, func() { i.HoverIn(hover) })
	checkEvent(t, "HoverMoved", i.OnHoverMoved, i.SetOnHoverMoved, i.AddHoverMovedListener, over, func() { i.HoverMoved(hover) })
	checkEvent(t, "HoverOut", i.OnHoverOut, i.SetOnHoverOut, i.AddHoverOutListener, plain, i.HoverOut)

	area := widget.NewSwipeArea(block(red, 200, 200), nil)
	area.Resize(geo.NewSize(200, 200))
	swipe := func() {
		area.Dragged(&event.DragEvent{Dragged: geo.NewDelta(-150, 0)})
		area.DragEnd()
	}
	checkEvent(t, "Swiped", area.OnSwiped, area.SetOnSwiped, area.AddSwipedListener, func(say func()) func(widget.SwipeDirection) {
		return func(d widget.SwipeDirection) {
			assert.Equal(t, widget.SwipeLeft, d)
			say()
		}
	}, swipe)
	card := widget.NewSwipeArea(block(red, 200, 200), nil)
	card.SetFollow(true)
	card.Resize(geo.NewSize(200, 200))
	var last float32
	card.SetOnSwipeProgress(func(_ widget.SwipeDirection, share float32) { last = share })
	var also float32
	remove := card.AddSwipeProgressListener(func(_ widget.SwipeDirection, share float32) { also = share })
	card.Dragged(&event.DragEvent{Dragged: geo.NewDelta(-30, 0)})
	assert.NotZero(t, last)
	assert.Equal(t, last, also)
	remove()
	card.SetFollow(false)
	assert.Zero(t, last, "it rests again")
	assert.NotZero(t, also)
}

func TestInteractive_ClaimsADragForAListener(t *testing.T) {
	i := widget.NewInteractive(block(red, 40, 40))
	claims := func() bool { return i.ClaimsDrag(geo.NewDelta(9, 0)) }
	assert.False(t, claims())
	remove := i.AddDraggedListener(func(*event.DragEvent) {})
	assert.True(t, claims())
	remove()
	assert.False(t, claims())
	remove = i.AddDragEndListener(func() {})
	assert.True(t, claims())
	remove()
	i.SetOnDragEnd(func() {})
	assert.True(t, claims())
}

func TestForm_ButtonsShowForAHandler(t *testing.T) {
	test.NewTempApp(t)
	f := widget.NewForm(widget.NewFormItem("Name", widget.NewLabel("a")))
	w := test.NewTempWindow(t, f)
	find := func(text string) *widget.Button {
		test.Frame(w.Canvas())
		var found *widget.Button
		var walk func(core.CanvasObject)
		walk = func(o core.CanvasObject) {
			if !o.Visible() {
				return
			}
			switch o := o.(type) {
			case *widget.Button:
				if o.Text() == text {
					found = o
				}
			case *bellui.Container:
				for _, c := range o.Objects() {
					walk(c)
				}
			}
		}
		walk(test.TempWidgetRenderer(t, f).Objects()[0])
		return found
	}
	for _, b := range []struct {
		text string
		set  func(func())
		add  func(func()) func()
	}{{"Submit", f.SetOnSubmit, f.AddSubmitListener}, {"Cancel", f.SetOnCancel, f.AddCancelListener}} {
		var heard []string
		b.add(func() { heard = append(heard, "listener") })
		assert.Nil(t, find(b.text), "a listener doesn't show the button")
		b.set(func() { heard = append(heard, "first") })
		assert.NotNil(t, find(b.text))
		b.set(func() { heard = append(heard, "handler") })
		test.Tap(find(b.text))
		assert.Equal(t, []string{"handler", "listener"}, heard)
		b.set(nil)
		assert.Nil(t, find(b.text))
	}
	assert.Empty(t, f.SubmitText(), "the default is not written into the form")
	assert.Empty(t, f.CancelText())
}

func TestForm_SetItemsChecksTheNewOnes(t *testing.T) {
	test.NewTempApp(t)
	good, bad := widget.NewEntry(), widget.NewEntry()
	bad.SetValidator(func(s string) error {
		if s == "" {
			return assert.AnError
		}
		return nil
	})
	f := widget.NewForm(widget.NewFormItem("Good", good), widget.NewFormItem("Bad", bad))
	f.SetOnSubmit(func() {})
	w := test.NewTempWindow(t, f)
	test.Frame(w.Canvas())
	var states []error
	f.SetOnValidationChanged(func(err error) { states = append(states, err) })
	bad.SetText("x")
	bad.SetText("")
	assert.Equal(t, []error{nil, assert.AnError}, states)
	f.Append("More", widget.NewLabel("more"))
	test.Frame(w.Canvas())
	assert.Len(t, states, 2, "the same error is reported once")
	f.SetItems(f.Items()[:1])
	test.Frame(w.Canvas())
	assert.Equal(t, []error{nil, assert.AnError, nil}, states, "the one that was not valid left")
	bad.SetText("y")
	bad.SetText("")
	assert.Len(t, states, 3, "it no longer has a say")
}

// A widget that leaves a disabled one is enabled again, unless the app had
// disabled it.
func TestBars_LeavingADisabledOne(t *testing.T) {
	test.NewTempApp(t)
	a, own, stays := widget.NewButton("A", nil), widget.NewButton("Own", nil), widget.NewButton("Stays", nil)
	own.Disable()
	g := widget.NewButtonGroup(a, own, stays)
	g.Disable()
	added := widget.NewButton("New", nil)
	g.SetButtons([]*widget.Button{stays, added})
	assert.False(t, a.Disabled())
	assert.True(t, own.Disabled())
	assert.True(t, stays.Disabled())
	assert.True(t, added.Disabled())
	g.Enable()
	assert.False(t, stays.Disabled())
	assert.False(t, added.Disabled())

	x, mine, y, z := widget.NewEntry(), widget.NewEntry(), widget.NewEntry(), widget.NewEntry()
	mine.Disable()
	f := widget.NewForm(widget.NewFormItem("x", x), widget.NewFormItem("mine", mine), widget.NewFormItem("y", y))
	f.Disable()
	f.SetItems([]*widget.FormItem{f.Items()[2], widget.NewFormItem("z", z)})
	assert.False(t, x.Disabled())
	assert.True(t, mine.Disabled())
	assert.True(t, y.Disabled())
	assert.True(t, z.Disabled())
	f.Enable()
	assert.False(t, y.Disabled())
	assert.False(t, z.Disabled())

	fab, other := widget.NewFAB(theme.HomeIcon(), nil), widget.NewFAB(theme.HomeIcon(), nil)
	bar := widget.NewBottomAppBar(nil, fab)
	bar.Disable()
	bar.SetFAB(other)
	assert.False(t, fab.Disabled())
	assert.True(t, other.Disabled())
}

func TestBars_ListsAreCopied(t *testing.T) {
	test.NewTempApp(t)
	a, b := widget.NewButton("A", nil), widget.NewButton("B", nil)
	buttons := []*widget.Button{a}
	g := widget.NewButtonGroup(buttons...)
	copied(t, "ButtonGroup", buttons, b, g.Buttons, g.SetButtons)

	i, j := widget.NewAccordionItem("A", a), widget.NewAccordionItem("B", b)
	items := []*widget.AccordionItem{i}
	ac := widget.NewAccordion(items...)
	copied(t, "Accordion", items, j, ac.Items, ac.SetItems)

	fi, fj := widget.NewFormItem("A", a), widget.NewFormItem("B", b)
	rows := []*widget.FormItem{fi}
	f := widget.NewForm(rows...)
	copied(t, "Form", rows, fj, f.Items, f.SetItems)

	pages := []core.CanvasObject{a}
	c := widget.NewCarousel(pages...)
	copied(t, "Carousel", pages, core.CanvasObject(b), c.Items, c.SetItems)

	acts := []*widget.BottomAppBarAction{{Icon: theme.HomeIcon()}}
	bar := widget.NewBottomAppBar(acts, nil)
	copied(t, "BottomAppBar", acts, &widget.BottomAppBarAction{}, bar.Actions, bar.SetActions)

	ns := []*widget.NavigationBarItem{{Label: "A"}}
	n := widget.NewNavigationBar(ns, nil)
	copied(t, "NavigationBar", ns, &widget.NavigationBarItem{Label: "B"}, n.Items, n.SetItems)

	rs := []*widget.NavigationRailItem{{Label: "A"}}
	r := widget.NewNavigationRail(rs, nil)
	copied(t, "NavigationRail", rs, &widget.NavigationRailItem{Label: "B"}, r.Items, r.SetItems)

	ms := []*bellui.MenuItem{bellui.NewMenuItem("A", nil)}
	s := widget.NewSplitButton("", nil, ms)
	copied(t, "SplitButton", ms, bellui.NewMenuItem("B", nil), s.MenuItems, s.SetMenuItems)

	ts := []widget.ToolbarItem{widget.NewToolbarSpacer()}
	tb := widget.NewToolbar(ts...)
	copied(t, "Toolbar", ts, widget.ToolbarItem(widget.NewToolbarSeparator()), tb.Items, tb.SetItems)

	ss := []widget.StatusBarItem{widget.NewStatusBarLabel("A")}
	sb := widget.NewStatusBar(ss...)
	copied(t, "StatusBar", ss, widget.StatusBarItem(widget.NewStatusBarLabel("B")), sb.Items, func(v []widget.StatusBarItem) { sb.SetItems(v...) })

	as := []widget.TopAppBarAction{{Icon: theme.HomeIcon()}}
	top := widget.NewTopAppBar("", nil, nil)
	top.SetActions(as)
	copied(t, "TopAppBar", as, widget.TopAppBarAction{Icon: theme.InfoIcon()}, top.Actions, top.SetActions)

	area := widget.NewSwipeArea(a, nil)
	ways := map[widget.SwipeDirection]widget.SwipeCardMode{widget.SwipeLeft: widget.SwipeStay}
	area.SetDirections(ways)
	ways[widget.SwipeUp] = widget.SwipeStay
	area.Directions()[widget.SwipeDown] = widget.SwipeStay
	assert.Len(t, area.Directions(), 1)
}

// copied checks that a list given to a constructor or a setter, or got from the
// widget, is not the widget's own.
func copied[E any](t *testing.T, name string, given []E, other E, get func() []E, set func([]E)) {
	t.Helper()
	first := given[0]
	given[0] = other
	assert.Equal(t, []E{first}, get(), "%s: the constructor's", name)
	get()[0] = other
	assert.Equal(t, []E{first}, get(), "%s: the getter's", name)
	set(given)
	given[0] = first
	assert.Equal(t, []E{other}, get(), "%s: the setter's", name)
}

func TestToolbar_ListChangesShowAtOnce(t *testing.T) {
	test.NewTempApp(t)
	b := &drawnToolbar{}
	b.ExtendBaseWidget(b)
	w := test.NewTempWindow(t, b)
	for _, change := range []func(widget.ToolbarItem){b.Append, b.Prepend} {
		test.Frame(w.Canvas())
		b.draws = 0
		change(widget.NewToolbarSeparator())
		test.Frame(w.Canvas())
		assert.NotZero(t, b.draws)
	}
}

func TestAccordion_ListChangesShowAtOnce(t *testing.T) {
	test.NewTempApp(t)
	item := func(s string) *widget.AccordionItem { return widget.NewAccordionItem(s, widget.NewLabel(s)) }
	a := &drawnAccordion{}
	a.ExtendBaseWidget(a)
	a.SetMultiOpen(true)
	w := test.NewTempWindow(t, container.NewVBox(a))
	i, j, k := item("i"), item("j"), item("k")
	for _, change := range []func(){
		func() { a.Append(i) }, func() { a.Prepend(j) }, func() { a.Append(k) },
		func() { a.Open(1) }, func() { a.Close(1) }, func() { a.OpenAll() }, func() { a.CloseAll() },
		func() { a.Remove(j) }, func() { a.RemoveIndex(1) },
	} {
		test.Frame(w.Canvas())
		a.draws = 0
		change()
		test.Frame(w.Canvas())
		assert.NotZero(t, a.draws)
	}
	assert.Equal(t, []*widget.AccordionItem{i}, a.Items())
	a.Remove(j)
	a.RemoveIndex(5)
	assert.Len(t, a.Items(), 1)
}

func TestAuthButton_ListenersWithoutHandler(t *testing.T) {
	test.NewTempApp(t)
	b := widget.NewAuthButton("google", "id", nil)
	assert.Nil(t, b.OnAuthenticated())
	assert.Nil(t, b.OnError())
	b.SetOnAuthenticated(func(auth.OIDCResult) {})
	b.SetOnError(func(error) {})
	assert.NotNil(t, b.OnAuthenticated())
	assert.NotNil(t, b.OnError())
}

func TestTopAppBar_NoActionsAgainDrawsNothing(t *testing.T) {
	test.NewTempApp(t)
	b := &drawnTopAppBar{}
	b.ExtendBaseWidget(b)
	w := test.NewTempWindow(t, b)
	test.Frame(w.Canvas())
	b.draws = 0
	b.SetActions(nil)
	test.Frame(w.Canvas())
	assert.Zero(t, b.draws)
}
