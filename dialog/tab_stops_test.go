package dialog_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"image/color"
	"io/fs"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/data/model"
	"github.com/belluikit/bellui/v2/dialog"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// notTabStops are the types that take a tap and that Tab leaves out on purpose, each
// with the reason.
var notTabStops = map[string]string{
	"container.draggableLabel": "the title of an inner window: a tap only raises the window",

	"dialog.colorWheel":     "the dialog's color channels take every color",
	"dialog.fileDialogItem": "the dialog's list or grid has the focus",
	"dialog.modalScrim":     "a tap goes to the dialog's own window",

	"internal/widget.OverlayContainer": "a tap closes the overlay, as Escape does",
	"internal/widget.scrollBarArea":    "what the scroll holds has the focus",

	"widget.CompletionPopup":    "the app gives it the keys of its editor",
	"widget.ContextMenu":        "passes a tap on to its content",
	"widget.Menu":               "the PopUpMenu around it has the focus",
	"widget.PopUp":              "a tap closes the pop-up, as Escape does",
	"widget.SwipeArea":          "a tap is the content's",
	"widget.Tooltip":            "passes a tap on to its content",
	"widget.branchIcon":         "Left and Right do the same in the Tree",
	"widget.dateDayCell":        "the calendar has the focus",
	"widget.dateYearCell":       "the calendar has the focus",
	"widget.entrySelectionHost": "the Entry has the focus",
	"widget.gridWrapItem":       "the GridWrap has the focus",
	"widget.hoverOverlay":       "passes a tap on to the content of the Tooltip",
	"widget.listItem":           "the List has the focus",
	"widget.menuItem":           "the PopUpMenu around it has the focus",
	"widget.segmentWidget":      "the SegmentedButton has the focus",
	"widget.timePickerButton":   "the TimePicker has the focus",
	"widget.treeNode":           "the Tree has the focus",
	"widget.treeViewItem":       "the TreeView has the focus",
}

// withoutKeys are the types that take a tap and that no key reaches. How the keyboard
// should use them is not decided (#2335).
var withoutKeys = []string{
	"container.borderButton",
	"container.tabButton",
	"container.tabCloseButton",
	"dialog.colorButton",
	"widget.Interactive",
	"widget.drawerItemWidget",
	"widget.navBarItemWidget",
	"widget.navRailItemWidget",
	"widget.passwordRevealer",
	"widget.selectable",
	"widget.tableSortHeader",
	"widget.themeSwatch",
}

// tappableTypes returns the types of the packages in dirs that declare a Tapped
// method, as "package.Type". A type that only embeds one of them takes the keyboard
// focus from it as well.
func tappableTypes(t *testing.T, dirs ...string) map[string]bool {
	found := map[string]bool{}
	for _, dir := range dirs {
		//lint:ignore SA1019 it reads the files of every platform, which is what is wanted here
		pkgs, err := parser.ParseDir(token.NewFileSet(), dir, func(f fs.FileInfo) bool {
			return !strings.HasSuffix(f.Name(), "_test.go")
		}, 0)
		require.NoError(t, err)
		for name, pkg := range pkgs {
			if strings.Contains(dir, "internal") {
				name = "internal/" + name
			}
			for _, file := range pkg.Files {
				for _, decl := range file.Decls {
					fn, ok := decl.(*ast.FuncDecl)
					if !ok || fn.Recv == nil || fn.Name.Name != "Tapped" || fn.Type.Params.NumFields() != 1 {
						continue
					}
					recv := fn.Recv.List[0].Type
					if star, ok := recv.(*ast.StarExpr); ok {
						recv = star.X
					}
					found[name+"."+recv.(*ast.Ident).Name] = true
				}
			}
		}
	}
	return found
}

// Tab reaches every widget that takes a tap, but for those in the two lists (#2335). A
// new widget fails this test until Tab reaches it here or it is listed. The test is here
// and not in widget because it needs dialog: with that import in widget's tests, every
// module under x/ had to list the checksums of what dialog uses.
func TestTab_ReachesEveryTappableWidget(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the file dialog opens it
	test.NewTempApp(t)
	w := test.NewTempWindow(t, widget.NewLabel(""))
	w.Resize(geo.NewSize(1000, 800))
	c := w.Canvas()

	reached := map[string]bool{}
	walk := func() {
		test.Frame(c)
		c.Unfocus()
		seen := map[any]bool{}
		for range 200 {
			c.FocusNext()
			f := c.Focused()
			if f == nil || seen[f] {
				return
			}
			seen[f] = true
			typ := reflect.TypeOf(f)
			if typ.Kind() == reflect.Pointer {
				typ = typ.Elem()
			}
			reached[filepath.Base(strings.TrimSuffix(typ.PkgPath(), "_test"))+"."+typ.Name()] = true
		}
		t.Fatal("Tab does not come round")
	}

	nothing := func() {}
	label := func() core.CanvasObject { return widget.NewLabel("An item") }
	options := []string{"One", "Two"}
	rows := model.NewSortProxy[string](model.NewSliceModel("a", "b"))
	sortable := widget.NewTable(nil, nil, nil)
	widget.BindTableModel[string](sortable, rows, 1, label, func(string, int, core.CanvasObject) {})
	widget.BindTableSort[string](sortable, rows, []widget.SortableColumn[string]{{Title: "Name", Less: func(a, b string) bool { return a < b }}})
	interactive := widget.NewInteractive(widget.NewLabel("Interactive"))
	interactive.SetOnTapped(func(*event.PointEvent) {})
	password := widget.NewEntry()
	password.SetPassword(true)
	swipe := widget.NewSwipeArea(widget.NewLabel("Swipe"), nil)
	for _, o := range []core.CanvasObject{
		widget.NewAuthButton("google", "id", nil),
		widget.NewButton("Button", nothing),
		widget.NewCheck("Check", nil),
		widget.NewChip("Chip", nothing),
		widget.NewChipGroup(options, false, nil),
		widget.NewEntry(),
		password,
		widget.NewDateEntry(),
		widget.NewTreeViewWithNodes([]widget.TreeViewNode{{Text: "One"}}),
		widget.NewFAB(theme.HomeIcon(), nothing),
		widget.NewBottomAppBar(nil, widget.NewFAB(theme.HomeIcon(), nothing)),
		widget.NewHyperlink("Link", nil),
		widget.NewIconButton(theme.HomeIcon(), nothing),
		interactive,
		widget.NewRadioGroup(options, nil),
		widget.NewRangeSlider(0, 10),
		widget.NewRichEntry(),
		widget.NewSearchSelect(options, nil),
		widget.NewSegmentedButton(options, nil),
		widget.NewSelect(options, nil),
		widget.NewSlider(0, 10),
		widget.NewSplitButton("Split", nothing, nil),
		widget.NewSwitch(nil),
		widget.NewThemeSelector(nil),
		widget.NewTimePicker(10, 20, false, nil),
		widget.NewWheelPicker([]core.CanvasObject{label(), label()}, nil),
		widget.NewDatePicker(time.Now(), nil),
		widget.NewList(func() int { return 2 }, label, func(int, core.CanvasObject) {}),
		widget.NewGridWrap(func() int { return 2 }, label, func(int, core.CanvasObject) {}),
		widget.NewTreeWithStrings(map[string][]string{"": {"a"}, "a": {"b"}}),
		sortable,
		widget.NewNavigationBar([]*widget.NavigationBarItem{{Label: "One"}, {Label: "Two"}}, nil),
		widget.NewNavigationRail([]*widget.NavigationRailItem{{Label: "One"}, {Label: "Two"}}, nil),
		swipe,
		container.NewAppTabs(container.NewTabItem("One", label()), container.NewTabItem("Two", label())),
		container.NewDocTabs(container.NewTabItem("One", label()), container.NewTabItem("Two", label())),
		container.NewMultipleWindows(container.NewInnerWindow("Inner", label())),
	} {
		w.SetContent(container.NewStack(o))
		walk()
	}

	w.SetContent(widget.NewLabel(""))
	dialog.UseNativeFileDialogs(false)
	t.Cleanup(func() { dialog.UseNativeFileDialogs(true) })
	picker := dialog.NewColorPicker("Color", "", func(color.Color) {}, w)
	picker.SetAdvanced(true)
	for _, d := range []dialog.Dialog{
		picker,
		dialog.NewFileOpen(func(bellui.URIReadCloser, error) {}, w),
	} {
		d.Show()
		walk()
		d.Hide()
	}

	drawer := widget.NewNavigationDrawer([]*widget.NavigationDrawerItem{{Label: "One"}, {Label: "Two"}}, nil)
	drawer.ShowOn(c)
	walk()
	drawer.Hide()
	widget.ShowPopUpMenuAtPosition(bellui.NewMenu("", bellui.NewMenuItem("One", nothing)), c, geo.Position{})
	walk()

	types := tappableTypes(t, ".", "../container", "../widget", "../internal/widget")
	require.Greater(t, len(types), 40, "the sources were not read")
	for typ := range types {
		_, out := notTabStops[typ]
		out = out || slices.Contains(withoutKeys, typ)
		if reached[typ] {
			assert.False(t, out, "Tab reaches %s, which is listed as left out", typ)
		} else {
			assert.True(t, out, "Tab does not reach %s", typ)
		}
	}
	for _, typ := range append(slices.Collect(maps.Keys(notTabStops)), withoutKeys...) {
		assert.True(t, types[typ], "%s is listed but not there", typ)
	}
}
