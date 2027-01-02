# Moving an app from Bellui v1 to v2

This page covers what breaks in an app that moves from v1 to v2
([#2164](https://github.com/belluikit/bellui/issues/2164)). No widget and no
canvas shape has exported fields any more.

## The steps

1. **On v1, build and test the app, and commit.** Then there is something to compare with.
2. **Still on v1, run [`hack/accessors`](../hack/accessors/README.md#convert-an-app)**,
   which turns the fields into methods. It reads the types from the fields, so it can't run
   later. The app doesn't build after it. That is expected.
3. **Change the [import paths](#import-paths)** and `go.mod`.
4. **Build, also with `go vet ./...` for the tests**, and fix what the compiler finds.
   The rest of this page says what each thing became. In Bellui's gallery that was 35
   errors on 28 lines, and 7 more in the tests.
5. **Run `hack/accessors` with no `-types`.** It finds the accessors without their `()`
   that the compiler and `go vet` let through.
6. **Read [What compiles and does nothing](#what-compiles-and-does-nothing)** and look for
   each of those in the app. Nothing else finds them.
7. **Run the tests, and the app itself, with `-race`.** That finds a widget used from
   the wrong goroutine. Open every page, as tests seldom reach them all.

## Import paths

The module is `github.com/belluikit/bellui/v2`. A v1 widget can't go in a v2
window, so every `x/` module an app uses has to move with it. Their path gains `/v2`
after the name of the module, as in `github.com/belluikit/bellui/x/charts/v2/chart`.

This changes them in every Go file, and does no harm when it runs twice:

```bash
find . -name '*.go' -exec perl -pi -e '
  s{"github\.com/belluikit/bellui/x/(\w+)(?=[/"])(?!/v2[/"])}{"github.com/belluikit/bellui/x/$1/v2};
  s{"github\.com/belluikit/bellui(?=[/"])(?!/(?:x|v2)[/"])}{"github.com/belluikit/bellui/v2}' {} +
```

Then `go.mod`, with a line for each `x/` module the app uses:

```bash
go get github.com/belluikit/bellui/v2@latest
go get github.com/belluikit/bellui/x/charts/v2@latest
go mod tidy
```

**Look for the path in other places too**: scripts, and text such as a template, a code
sample or a prompt. Code in them that uses fields is v1 code, and nothing converts it. A
cache or an index that was built from Bellui's sources has to be built again.

**Keep `belluiDo: true`** under `migrations` in `manifest.pxf`. v2 reads it as v1 did.

**A module of your own that shares widgets with the app moves too**, as a v1 widget
doesn't fit. Generated code that uses Bellui has to be generated again.

## The `bellui` command

v1's `bellui` command can't package a v2 app. Install v2's:

```bash
go install github.com/belluikit/bellui/cmd/bellui/v2@latest
```

Look through your scripts and CI for the old path, for a check of the command's version,
and for `go list -m github.com/belluikit/bellui`.

## Fields are methods now

A field is read with a method of its name, and changed with `Set` before it.

| v1 | v2 |
|---|---|
| `label.Text` | `label.Text()` |
| `label.Text = "Done"` then `label.Refresh()` | `label.SetText("Done")` |
| `button.OnTapped = save` | `button.SetOnTapped(save)` |
| `button.OnTapped()` | `button.OnTapped()()`, or `test.Tap(button)` in a test |
| `label.Hidden` | `!label.Visible()` |
| `label.Hidden = true` | `label.Hide()` |
| `label.TextStyle.Bold = true` | `label.SetTextStyle(bellui.TextStyle{Bold: true})` |
| `slider.Value = 3` then `slider.Refresh()` | `slider.SetValueSilently(3)`, or `SetValue(3)` to have it reported |
| `check.OnChanged = save` | `check.SetOnChanged(save)` |

The basic ones are `Button`, `Label`, `Container`, the containers listed under
[Tabs, splits and the other containers](#tabs-splits-and-the-other-containers), and `Hidden` on every widget and
canvas shape. In a renderer, `r.mark.Hidden = !on` becomes `r.mark.Show()` or
`r.mark.Hide()`, which do nothing when nothing changes. A widget's constructor
can call `Hide()` before `ExtendBaseWidget`.

The widgets that hold a value: `Check`, `CheckGroup`, `Chip`,
`ChipGroup`, `ProgressBar`, `RadioGroup`, `RangeSlider`, `SearchSelect`,
`SegmentedButton`, `Select`, `Slider`, `SpinBox`, `Switch` and `WheelPicker`. See
"A widget that holds a value" below.

And the lists, tables, trees and pickers: `List`, `GridWrap`, `Table`, `Tree`,
`TreeView`, `FileTree`, `ListEditor`, `TableEditor`, `DatePicker`, `TimePicker`,
`DateTimePicker`, `FontPicker` and `ThemeSelector`. See
[Lists, tables and trees](#lists-tables-and-trees) and [Pickers](#pickers).

Rich text: `RichText`, `RichEntry`, `Hyperlink` and `TextGrid`. See "Rich
text, links and text grids" below.

And the bars, cards and small widgets: `Accordion`, `AuthButton`, `Badge`,
`BottomAppBar`, `ButtonGroup`, `Card`, `Carousel`, `FAB`, `FileIcon`, `Form`,
`Icon`, `IconButton`, `Interactive`, `LoadingIndicator`, `NavigationBar`,
`NavigationRail`, `ScrollIndicator`, `SplitButton`, `StatusBar`, `StatusBarLabel`,
`SwipeArea`, `Toolbar` and `TopAppBar`. See
[Bars, cards, forms and small widgets](#bars-cards-forms-and-small-widgets).

And what is shown over a canvas: `BottomSheet`, `SideSheet`, `NavigationDrawer`,
`Snackbar` and `FABMenu`. See
[Sheets, drawers, snackbars and FAB menus](#sheets-drawers-snackbars-and-fab-menus).
The toolbar's `ToolbarAction` and `TwoStateToolbarAction` too.

And text entry: `Entry`, `NumericEntry`, `DateEntry`, `DateTimeEntry`, `SearchField`,
`SelectEntry` and `CompletionPopup`. See [Text entry](#text-entry).

And every shape of package `canvas`, such as `Rectangle`, `Text` and `Image`. See
[Canvas shapes](#canvas-shapes).

And `container.Scroll`, `layout.Spacer` and `dialog.ColorPickerDialog`. See
[Scrolling, spacers and the color picker](#scrolling-spacers-and-the-color-picker).

- **No `Refresh()` after a setter.** It draws the widget before the next frame.
  Setting the value it has already does nothing.
- **The compiler misses a read without its `()` where any type is accepted.**
  `assert.Equal(t, "Save", button.Text)` and `fmt.Println(button.Text)` still
  build, and get the method and not the text. `hack/accessors` with no `-types` finds
  them, also in files behind a build tag, and adds the `()` with `-write`.
- **Call setters on the main goroutine.** From another one, wrap them in
  `bellui.Do`. These used to switch by themselves and don't any more:
  `Container.Add`, `Enable` and `Disable` of most widgets, `SetText` of `Button`,
  `Entry`, `Hyperlink` and `Label`, `SetIcon` of `Button` and `Entry`,
  `Check.SetChecked`, `ProgressBar.SetValue`, `RadioGroup.SetSelected`,
  `RangeSlider.SetValues`, `Select.SetOptions`, `SetSelected` and `SetSelectedIndex`,
  `Slider.SetValue`, and `Hide` of `Snackbar` and `SwipeArea`. A build with `-race` or
  `-tags debug` panics on a call from the wrong goroutine and names it. A release
  build says nothing, so run the app once in one of those. That finds only what runs, so
  look at every `go func` in the app as well.
- **Read and make widgets there too.** A getter such as `entry.Text()` and a
  constructor followed by setters count as well. To read from another goroutine, use
  `bellui.DoAndWait(func() { text = entry.Text() })`.
- **`bellui.Do` and `bellui.DoAndWait` still run while the app quits.** Work that
  was waiting when the event loop ended used to be dropped, also a `DoAndWait`,
  which returned as if it had run. `OnStopped` runs on the main goroutine now on
  the desktop, as on phones. A function set there that waits for a goroutine of
  the app hangs if that goroutine calls `DoAndWait`.
- **A part of a value is not changed in place.** `TextStyle()` returns a copy.
  To change one part and keep the rest, change the copy and set it:

  ```go
  style := label.TextStyle()
  style.Bold = true
  label.SetTextStyle(style)
  ```

## What compiles and does nothing

The compiler finds most of what has to change. It doesn't find these:

- **A write to a list or map that a getter returned.** The getter returns a copy, on
  every widget, and a `Refresh()` after the write doesn't help. Read the list, change
  it, and set it:

  | v1 | v2 |
  |---|---|
  | `copy(paned.Weights, w)` then `paned.Refresh()` | `paned.SetWeights(w...)` |
  | `group.Options[0] = "x"` then `group.Refresh()` | `options := group.Options()`, change it, `group.SetOptions(options)` |
  | `bar.Actions[0].OnTapped = f` | `actions := bar.Actions()`, `actions[0].OnTapped = f`, `bar.SetActions(actions)` |

- **A slice the app keeps**, changes later and follows with `Refresh()`. The setter
  copied it, so the widget still has the old one. Call the setter again.
- **`button.OnTapped()` as a call.** It returns the handler now, and doesn't run it.
  That is `button.OnTapped()()`.
- **An accessor without its `()`** where any type goes, such as
  `t.Errorf("got %q", label.Text)` or `label.Text != nil`. `go vet` finds these two. It
  doesn't find `assert.Equal(t, "x", label.Text)`, which `hack/accessors` does.
- **What an app did in the code `Editor`'s `OnCursorChanged` when it was first shown.** v1
  called it then too, and v2 only when the caret moves. So a highlight of the current line
  is missing until then. Set it once yourself. An `Entry` is alike where the app relied on
  a `Refresh` to call it.
- **A `Select` or `SearchSelect` with no name for a screen reader.** v1 read the chosen
  option as its name. Now that is the value. In a `Form` the row's text is the name.
  Anywhere else call `SetAccessibilityLabel`.
- **`override.Theme()`** on a `ThemeOverride` is another theme than the field was. See
  [Tabs, splits and the other containers](#tabs-splits-and-the-other-containers).
- **Items added one at a time to a widget with a selection.** A value is kept in its
  range at once, so `wheel.SetItems(append(wheel.Items(), item))` in a loop moves a
  selection set before it to the first item. Collect the items and set them once.

## A widget that holds a value

- **A write to the field reported nothing. `SetValue` reports.** So
  `check.Checked = true` becomes `check.SetCheckedSilently(true)`, unless
  `OnChanged` should be called. Each of these widgets has both now. The silent ones
  leave bound data alone too.
- **Setting the value it has already reports nothing.** A handler that a setter was
  used to run once at the start is better called directly.
- **A list is copied**, both ways. `group.Options()[0] = "x"` changes nothing, and
  nor does changing a slice after `SetOptions` took it.
- **A value is kept in its range at once**, not at the next `Refresh`. So set the
  range and the step before the value: `SetValueSilently(50)` on a slider that goes
  to 1 leaves it at 1. A new range or step that moves the value doesn't report it.
  `ProgressBar` is the exception. It keeps the value it was given, so the order
  doesn't matter there.
- **`Select` takes only its options.** `SetSelected` and `SetSelectedSilently` do
  nothing for another string, where a write to `Selected` showed any text.
  `SetSelectedSilently("")` selects none. For any text, use `SearchSelect`.
- **A `RangeSlider`'s two values are set together**: `slider.LowValue = 20` and
  `slider.HighValue = 80` become `slider.SetValuesSilently(20, 80)`, or `SetValues` to
  have it reported. They are read with `LowValue()` and `HighValue()`.
- **A screen reader gets a `Select`'s or `SearchSelect`'s option as its value**, and no
  longer as its name. A test that finds one by the name of its option has to look for
  the value.
- **`SetOnTapped` on a filter chip** no longer stops it from being selected.
  Selecting it was itself the `OnTapped` that `NewFilterChip` had set.
- **A filter chip is a checkbox to a screen reader**, and a radio button in a
  `ChipGroup` where only one option can be selected. It was a button. A test that
  finds one by its role has to look for that, and for `StateChecked` in place of
  `StateSelected`.
- **A horizontal `WheelPicker` runs from the right in a right-to-left app.** To keep it
  left to right, put it in a `container.NewDirectionScope` with `bellui.DirectionLTR`.

## Text entry

| v1 | v2 |
|---|---|
| `&widget.Entry{MultiLine: true}` | `widget.NewMultiLineEntry()`, or `entry.SetMultiLine(true)` |
| `entry.Text = "x"` then `entry.Refresh()` | `entry.SetTextSilently("x")`, or `SetText("x")` to have it reported |
| `entry.OnChanged = f` | `entry.SetOnChanged(f)`, or `entry.AddChangedListener(f)` beside it |
| `entry.Validator = check` | `entry.SetValidator(check)` |
| `entry.Password = false` then `entry.Refresh()` | `entry.SetPassword(false)` |
| `entry.ActionItem = button` | `entry.SetActionItem(button)` |
| `entry.CursorRow, entry.CursorColumn = 2, 5` | `entry.SetCursorRowColumn(2, 5)` |
| `number.Min = &low` | `number.SetMin(low)` |
| `number.Min == nil` | `math.IsInf(number.Min(), -1)` |
| `date.Selected = day` | `date.SetSelectedSilently(day)`, or `SetSelected(day)` to have it reported |

- **`SetText`, `SetPlaceHolder`, `SetIcon`, `Append`, `SyncText` and
  `SetMinRowsVisible` stay on the goroutine they are called from.** They used to
  switch to the main one by themselves. From another one, wrap them in `bellui.Do`.
- **`Text()` is always the text as it shows**, also with `SetDeferTextSync(true)`. In
  v1 the field stayed behind until the next sync point. The handlers still hear of it
  at the sync points only.
- **A validator of the app comes on top of the widget's own.** `SetValidator` on a
  `NumericEntry`, `DateEntry` or `DateTimeEntry` used to replace the check that the
  text is a number or a date. It is checked at once when the entry is showing.
- **`OnCursorChanged` is called when the cursor moved.** In v1 it was also called when
  the cursor stayed where it was, at each refresh.
- **`SetActionItem(nil)` brings the widget's own button back**, such as the calendar of
  a `DateEntry`.
- **`BeforeChange`, `LineHighlighter` and `StyleOverlayForRow` are functions that
  provide something**, so they have a setter and no listener.
- **A cursor outside the text is moved into it**, and setting the cursor clears the
  selection.

## Rich text, links and text grids

| v1 | v2 |
|---|---|
| `text.Segments = append(text.Segments, seg)` then `text.Refresh()` | `text.SetSegments(append(text.Segments(), seg))` |
| `text.Wrapping = bellui.TextWrapWord` | `text.SetWrapping(bellui.TextWrapWord)` |
| `text.AllowRemoteContent = true` | `text.SetAllowRemoteContent(true)` |
| `entry.OnContentChanged = save` | `entry.SetOnContentChanged(save)` |
| `link.URL = u` | `link.SetURL(u)` |
| `grid.Rows[2]` | `grid.Row(2)` |
| `len(grid.Rows)` | `grid.RowCount()` |
| `grid.Rows[2].Cells[5].Rune = 'x'` then `grid.Refresh()` | `grid.SetRune(2, 5, 'x')` |

- **A list is copied**, both ways, as are the cells of a grid's rows. The segments in
  a `RichText`'s list are its own, not copies. A new segment in place of the old one is
  drawn by `SetSegments`; after changing a field of one, call `Refresh`.
- **`RichText.SetScroll` and `SetVirtualize` work at any time.** The fields were read
  only when the text was first drawn.
- **`RichEntry.SetSegments` is as it was**: it replaces the document, moves the caret to
  the start and clears the undo history, also for the content it has already.
- **`Hyperlink.SetOnTapped` takes the place of opening the URL**, as the field did. To
  only hear of a tap, use `AddTappedListener`.
- **`RichEntry.SetReadOnly(true)` drops the text an input method was composing.**
- **`TextGrid.SetTabWidth` moves the tabs** in the content to the new stops. A write to
  the field left the padding of the old ones.

## Making a widget

A struct literal can't set the fields any more. Use the constructor, then
setters. `bellui.With` does both in one expression:

```go
// v1
&widget.Button{Text: "Load", Icon: icon, Importance: widget.HighImportance, OnTapped: load}

// v2
bellui.With(widget.NewButtonWithIcon("Load", icon, load), func(b *widget.Button) {
	b.SetImportance(widget.HighImportance)
})
```

## Events

`SetOnTapped` holds one handler, which belongs to whoever makes the widget.
Other code that wants to know of the event adds a listener, and never replaces
the handler:

```go
stop := button.AddTappedListener(func() { count++ })
defer stop()
```

The handler runs first, then the listeners in the order they were added.

## Keyboard focus

More widgets are reached with Tab, so a form or a page has more stops than in v1. It
needs no change, but look at two things: a test that presses Tab a fixed number of
times, and a widget of your own that gave one of these the keyboard itself.

- **New stops:** `FAB`, `Chip`, `ChipGroup`, `AuthButton`, `IconButton`, `SplitButton`,
  `WheelPicker`, `AppTabs`, `DocTabs`, `NavigationBar`, `NavigationRail`,
  `NavigationDrawer`, a selectable `Label` or `RichText`, the button that shows a
  password, sort headers made by `BindTableSort`, and the colors of a `ThemeSelector`.
- **An `Interactive` is a stop while something listens for its tap.** It shows a ring,
  Space taps it, and a click on it takes the focus off the widget that had it. In v1 that
  one kept the focus.
- **A `Button` keeps the focus when Space presses it.**

## A widget that embeds one of Bellui's

`Text`, `Style` and the others are methods of the embedded widget now, so a
method or field of the same name on your widget hides them. Rename yours if both
are needed.

## Height at a width

Text that wraps is as tall as its width makes it, so every object and every layout
answers `HeightForWidth` beside `MinSize`. An app's own ones need it in three places:

- **A `Layout`** has the method `HeightForWidth(objects []core.CanvasObject, width
  float32) float32`. It doesn't compile without. Ask each object for its
  `HeightForWidth` at the width that `Layout` gives it, and add what `MinSize` adds,
  such as padding. A layout whose height never depends on the width returns
  `MinSize(objects).Height`.
- **An object that isn't built on `widget.BaseWidget`** has `HeightForWidth(width
  float32) float32`, or it is no `core.CanvasObject`.
- **A renderer** compiles without it, and then **text inside it that wraps gets the
  height of its `MinSize`**. A renderer that lays out other objects implements
  `core.WidthRenderer`, which is that one method. `widget.NewSimpleRenderer` does it
  already.

The answer changes nothing about the objects, and can't depend on the last size.

## A widget with a renderer of its own

- **Change a renderer's children in its `Refresh` or `Layout`, and nowhere else.** The
  canvas hears of new children only there. A handler that rebuilt them itself stores
  what changed and calls the widget's `Refresh()`, which redraws it before the next
  frame. A build with `-race` or `-tags debug` panics on children nobody announced.
- **`Objects()` only reads.** One that restyles a child there, makes a wrapper for it or
  follows a field of the widget panics in such a build too. Do that in `Refresh`, and in
  `CreateRenderer` for the first time. A field that `Objects()` used to follow becomes a
  setter that calls `Refresh()`.
- **A widget whose `MinSize` changed calls `Refresh()`**, so that what holds it is laid
  out again. If it looks the same as before, `Remeasure()` does that without redrawing
  it.
- **A `HeightForWidth` is asked for once and kept**, until the object or something in it
  is refreshed, shown, hidden, added or removed. So a custom widget or layout whose
  height changes has to be refreshed.
- **A renderer lives while its widget is in a window.** It is destroyed with the first
  frame after the widget left, and a widget that is put back gets a new one. So keep what
  has to last in the widget. A web view that is taken out of its window is closed.
- **`CanvasForObject` is nil for an object in no window**, also on phones and in tests,
  where it used to name the current or last canvas. Call it on the main goroutine only.
- **`Refresh` and `Layout` run in the direction the widget sits in.** To lay something
  out at another time, wrap that in `bellui.InDirectionOf(widget, func() { ... })`.
- **A test that looks at the renderer after a change draws a frame first**, with
  `test.Frame(window.Canvas())`.
- **Package `test/touch` is a touchscreen for tests.** It hands a finger's moves to the
  widget that would get them on a phone, so a test needs none of Bellui's `internal`
  packages for that.
- **`test.PressKey` presses a key** as a window handles it, so Tab moves the focus and
  Escape closes a pop-up.

## Containers

`Container.Objects` is a method that returns a copy. `Add`, `Remove` and
`SetObjects` change the children, and `bellui.NewContainer(layout, objects...)`
replaces the struct literal. `SetObjects` takes the children one by one, so a slice
needs its dots: `box.SetObjects(rows...)`.

| v1 | v2 |
|---|---|
| `box.Layout = layout.NewVBoxLayout()` then `box.Refresh()` | `box.SetLayout(layout.NewVBoxLayout())` |
| `box.Layout.(*myLayout)` | `box.Layout().(*myLayout)` |
| `box.ClipToBounds = true` | `box.SetClipToBounds(true)` |
| `box.ClipCornerRadius = 8` | `box.SetClipCornerRadius(8)` |
| `box.Hidden` | `!box.Visible()` |

After a change inside a layout, such as a field of `*myLayout`, call
`box.Refresh()`. Setting the same layout again does nothing.

## Tabs, splits and the other containers

The fields of `AppTabs`, `DocTabs`, `Split`, `Paned`, `InnerWindow`,
`MultipleWindows`, `Navigation`, `Clip`, `PathClip`, `DirectionScope`,
`Opacity`, `RepaintBoundary` and `ThemeOverride` are methods too. `TabItem` stays
a struct.

| v1 | v2 |
|---|---|
| `tabs.Items` | `tabs.Items()` |
| `tabs.OnSelected = f` | `tabs.SetOnSelected(f)` |
| `tabs.HideTabBar = true` then `tabs.Refresh()` | `tabs.SetHideTabBar(true)` |
| `split.Leading = o` then `split.Refresh()` | `split.SetLeading(o)` |
| `split.Offset` | `split.Offset()` |
| `paned.Panels = panels` | `paned.SetPanels(panels...)` |
| `paned.Weights = weights` | `paned.SetWeights(weights...)` |
| `win.OnMinimized = f` | `win.SetOnMinimized(f)` |
| `windows.Windows = wins` | `windows.SetWindows(wins...)` |
| `nav.OnBack = f` | `nav.SetOnBack(f)` |
| `clip.Content = o` | `clip.SetContent(o)`, on all that have a content |
| `override.Theme` | **`override.ContentTheme()`** |
| `override.Theme = th` | `override.SetContentTheme(th)` |

- **`ThemeOverride.Theme` is the one that adding `()` gets wrong.**
  `override.Theme()` compiles, and returns the theme *around* the override, as
  `Theme()` does on every widget. The theme given to the content is
  `override.ContentTheme()`.
- **`Items()`, `Panels()`, `Weights()` and `Windows()` return copies.** The tab
  items in the list are the tabs' own: after `tabs.Items()[0].Text = "New"` call
  `tabs.Refresh()`. `SetItems` with the list the tabs have already does nothing.
- **`MultipleWindows` no longer takes `OnDragged`, `OnResized` and
  `OnTappedBar`** of its windows. It used to replace what the app had set there.
  Now it moves, resizes and raises a window by itself, and the app's handler runs
  after that. A handler that moves the window too would move it twice.
- **The listeners of `OnMinimized`, `OnMaximized` and `OnTappedIcon` don't enable
  the button.** Only a handler does.
- **`AppTabs` and `DocTabs` list the pages that aren't selected as hidden children**, and
  `AppTabs` the tab buttons that don't fit. Code that walks the tree has to skip what
  isn't visible.
- **A `ThemeOverride` applies only while it is in the window itself.** Its content put
  somewhere else doesn't take the theme along.
- **A widget that measures its own text** calls
  `theme.MeasureTextForWidget(text, size, style, w)`. `bellui.MeasureText` still
  measures in the app's font, which is wrong in a `ThemeOverride` with another font.
  A cell renderer for `x/tables` calls `cell.TruncateTextForWidget`.
- **`Paned` keeps the weights it is given.** Before, laying it out changed them.
- **`Navigation` keeps its pages** when it leaves the window and comes back, and
  those pushed before it was first drawn. Code that pushed them again has to stop.

## Lists, tables and trees

| v1 | v2 |
|---|---|
| `list.Length = f` then `list.Refresh()` | `list.SetLength(f)` |
| `list.Length()` | `list.Length()()` |
| `list.UpdateItem(id, item)` | `list.UpdateItem()(id, item)` |
| `list.OnSelected = f` | `list.SetOnSelected(f)`, or `list.AddSelectedListener(f)` beside it |
| `table.ShowHeaderRow = true` then `table.Refresh()` | `table.SetShowHeaderRow(true)` |
| `tree.IsBranch(id)` | `tree.IsBranch()(id)` |
| `files.Filter = filter` then `files.Refresh()` | `files.SetFilter(filter)` |
| `editor.EditOnActivate = false` | `editor.SetEditOnActivate(false)` |

- **`Refresh()` is still how a widget hears of new data.** The functions are the
  same ones, and only they know that they would answer something else. After setting
  a function no `Refresh` is needed.
- **A function can't be compared**, so setting one always draws again, also the one
  that is set already.
- **`SetCreateItem`, `SetCreateCell`, `SetCreateHeader` and `SetCreateNode` drop
  the objects made before**, shown or not. When the object is of another type, set
  the `Update` function right after, before the next frame.
- **The bindings leave `OnSelected` to the app.** `BindListSelection`,
  `BindListEditing` and `BindTableEditing` took its place, and the first of them
  removed the app's handler when it was unbound. A handler that called the
  binding's one, to keep it working, no longer has to: `list.OnSelected()` doesn't
  return it.
- **`FileTree` lists its branches again** after `SetFilter`, `SetShowHidden` and
  `SetSorter`, and `SetWatch` works while the tree is shown. `OnBranchOpened` and
  `OnBranchClosed` are the app's: setting them no longer ends the watching.

## Pickers

- **A write to a field reported nothing. The setters report.** So
  `picker.Selected = day` becomes `picker.SetSelectedSilently(day)`, unless
  `OnChanged` should be called.
- **`FontPicker.SetConfig` calls `OnChanged` now.** `SetConfigSilently` is what it
  did before. A size of zero is 14, and others are kept between 1 and 200.
- **The hour and the minute of a `TimePicker` are set together**, with
  `SetTime(hour, minute)`, which reports once. A time that doesn't exist becomes the
  nearest one that does.
- **`SetSelected` shows the date's month.** In v1 a new `Selected` was marked, and
  the calendar stayed at the month it showed.

## Bars, cards, forms and small widgets

| v1 | v2 |
|---|---|
| `&widget.Form{Items: items, OnSubmit: save}` | `form := widget.NewForm(items...)` then `form.SetOnSubmit(save)` |
| `form.Items = append(form.Items, item)` then `form.Refresh()` | `form.AppendItem(item)` |
| `card.SetSubTitle("New")` | **`card.SetSubtitle("New")`** |
| `icon.IconSize = 48` then `icon.Refresh()` | `icon.SetIconSize(48)` |
| `button.Icon = icon` then `button.Refresh()` | `button.SetIcon(icon)` |
| `bar.Actions = actions` then `bar.Refresh()` | `bar.SetActions(actions)` |
| `rail.Selected = 2` then `rail.Refresh()` | `rail.SetSelectedSilently(2)`, or `SetSelected(2)` to have it reported |
| `carousel.CurrentItem = 2` then `carousel.Refresh()` | `carousel.SetCurrentItemSilently(2)`, or `SetCurrentItem(2)` |
| `area.OnDragged = f` | `area.SetOnDragged(f)`, or `area.AddDraggedListener(f)` beside it |

`FormItem`, `AccordionItem`, `NavigationBarItem`, `NavigationRailItem`,
`BottomAppBarAction` and `TopAppBarAction` stay structs.

- **`Items()`, `Actions()`, `Buttons()`, `MenuItems()` and `Directions()` return
  copies.** The items in the list are the app's own: after changing one in place,
  call `Refresh()` on the widget. Setting the list the widget has already does
  nothing. **A `TopAppBar`'s actions are the exception**: they are values, so an action
  changed in place is a copy as well. Set the list again.
- **A `Form` shows its submit and cancel buttons for a handler**, and no `Refresh`
  is needed after `SetOnSubmit`. A listener alone shows no button. `SubmitText()`
  is empty until the app sets it. In v1 the default label was written into the
  field.
- **`Carousel` keeps its current item in range at once.** So set the items before
  the current one.
- **A tap on a `NavigationBar` or a `NavigationRail` reports also when the
  destination is selected already**, as before. `SetSelected` with the index it has
  reports nothing.
- **`AuthButton` signs in with what was set when it was tapped.** A change during
  the sign-in is for the next one.

## Pop-ups, menus, toasts and tooltips

| v1 | v2 |
|---|---|
| `popUp.Content = content` then `popUp.Refresh()` | `popUp.SetContent(content)` |
| `popUp.Canvas` | `popUp.Canvas()` |
| `popUp.OnDismissed = f` | `popUp.SetOnDismissed(f)`, or `popUp.AddDismissedListener(f)` beside it |
| `menu.OnDismiss = f` | `menu.SetOnDismiss(f)`, or `menu.AddDismissListener(f)` beside it |
| `contextMenu.Items = items` | `contextMenu.SetItems(items)` |
| `tooltip.Text = "New"` | `tooltip.SetText("New")` |
| `toast.Duration = d` | `toast.SetDuration(d)` |

- **The canvas of a `PopUp` is the one it was made for.** To show the content on
  another, make another pop-up.
- **`PopUp.SetOnDismissed` still takes the hiding over**: the handler hides the
  pop-up. A listener doesn't change that, it is only told.
- **A `PopUpMenu` always hides when it is dismissed**, and then calls the handler. In
  v1 setting `OnDismiss` replaced the hiding, so a handler had to call `Hide` or the
  function that was there before. `OnDismiss()` is nil until the app sets one, so
  don't call what it returns without a check.
- **A `Toast` that is showing takes a new text, importance or duration at once.** The
  duration counts from when it was shown.

## Sheets, drawers, snackbars and FAB menus

`BottomSheet`, `SideSheet`, `NavigationDrawer`, `Snackbar` and `FABMenu` are widgets
now. Every widget has a `Show()`, so the one that takes a canvas is `ShowOn`.

| v1 | v2 |
|---|---|
| `sheet.Show(canvas)` | `sheet.ShowOn(canvas)` |
| `fabMenu.Show(canvas, pos)` | `fabMenu.ShowOn(canvas, pos)` |
| `sheet.Content = content`, then `sheet.Show(canvas)` again | `sheet.SetContent(content)` |
| `sheet.Modal = true` | `sheet.SetModal(true)` |
| `drawer.Selected = 2` | `drawer.SetSelectedSilently(2)`, or `SetSelected(2)` to have it reported |
| `drawer.OnChanged = f` | `drawer.SetOnChanged(f)`, or `drawer.AddChangedListener(f)` beside it |
| `drawer.OnOpenChanged = f` | `drawer.SetOnOpenChanged(f)`, or `drawer.AddOpenChangedListener(f)` beside it |
| `snackbar.OnAction = f` | `snackbar.SetOnAction(f)`, or `snackbar.AddActionListener(f)` beside it |
| `action.Icon = icon`, then `toolbar.Refresh()` | `action.SetIcon(icon)` |
| `action.OnActivated = f`, then `toolbar.Refresh()` | `action.SetOnActivated(f)`, or `action.AddActivatedListener(f)` beside it |

- **`ShowInPlace(canvas)`, `Toggle(canvas)`, the constructors and `ShowSnackbar` and
  the like are as they were.**
- **`Show()` shows it again on the last canvas**, and does nothing before the first
  `ShowOn`. A snackbar that is showing starts again. `Visible()` says whether it is
  open.
- **A setter changes one that is open**, before the next frame. In v1 it took another
  `Show`. So don't set the items of an open drawer that should show them the next
  time only.
- **A changed `NavigationDrawerItem` or `FABMenuItem` needs a `Refresh()`** of the
  drawer or menu, as those are plain data.
- **The duration of a snackbar counts from when it was shown**, also when it is set
  while it is showing. Its action runs the handler that was set at the press.
- They are not placed in a layout. One that is put in a container takes no room there.

## Scrolling, spacers and the color picker

| v1 | v2 |
|---|---|
| `scroll.Offset = p` then `scroll.Refresh()` | `scroll.ScrollToOffset(p)` |
| `scroll.Offset.Y = 0` then `scroll.Refresh()` | `scroll.ScrollToOffset(geo.NewPos(scroll.Offset().X, 0))` |
| `scroll.Content = content` then `scroll.Refresh()` | `scroll.SetContent(content)` |
| `scroll.OnScrolled = f` | `scroll.SetOnScrolled(f)`, or `scroll.AddScrolledListener(f)` beside it |
| `scroll.AddScrollListener(f)` | `scroll.AddScrolledListener(f)` |
| `scroll.ReserveBarSpace = true` | `scroll.SetReserveBarSpace(true)` |
| `scroll.Inert = list.Disabled` | `scroll.SetInert(list.Disabled)` |
| `&layout.Spacer{FixVertical: true}` | `spacer := &layout.Spacer{}`, `spacer.SetFixVertical(true)` |
| `picker.Advanced = true` then `picker.Refresh()` | `picker.SetAdvanced(true)` |

- **`ScrollToOffset` reports the move** to the handler and the listeners, which writing
  the field did not. It also keeps the offset within the content.
- **It works before the scroller is shown**, for instance to go back to where the user
  was. The first layout then brings the offset into range.
- **Listeners run in the order they were added.** In v1 the order was random.
- **A `Scroll` without content can be shown**: `SetContent(nil)` empties it.
- **`SetAdvanced` changes a color picker that is open.** In v1 a `Refresh` closed it.

## Canvas shapes

| v1 | v2 |
|---|---|
| `rect.FillColor = c` then `rect.Refresh()` | `rect.SetFillColor(c)` |
| `text.Text, text.Color = "Hi", c` then `text.Refresh()` | `text.SetText("Hi")` and `text.SetColor(c)` |
| `text.TextStyle.Bold = true` | `style := text.TextStyle()`, `style.Bold = true`, `text.SetTextStyle(style)` |
| `&canvas.Rectangle{FillColor: c, CornerRadius: 8}` | `canvas.NewRectangle(c)`, then `SetCornerRadius(8)` |
| `image.Resource = res` then `image.Refresh()` | `image.SetResource(res)` |
| `image.Resource, image.Image = nil, img` then `image.Refresh()` | `image.SetImage(img)` |
| `gradient.Stops[0].Color = c` | `stops := gradient.Stops()`, `stops[0].Color = c`, `gradient.SetStops(stops)` |
| `scene.Camera.Position = p` | `camera := scene.Camera()`, `camera.Position = p`, `scene.SetCamera(camera)` |
| `path.Reset()`, `path.LineTo(…)`, then `path.Refresh()` | the same without the `Refresh` |

- **Several setters in a row draw once**, before the next frame.
- **Shapes have no locks any more.** `Transform`, `SetTransform` and `Image.Aspect` were
  safe to call from any goroutine. Call them on the main one. `Raster.StreamMu` is gone:
  call `SetPixels` and `SetYCbCr` inside `bellui.Do`.
- **A list is copied**, by the setter and by the getter: `Stops`, `Runs`,
  `DashPattern`, `Meshes` and `Lights`. Changing the one you passed changes nothing.
- **An `Image` has one source.** `SetFile`, `SetResource` and `SetImage` each take the
  place of the others. In v1 a resource won over a file, and either over an image.
- **An image is read when it is next measured or drawn**, and not by the setter. So
  `Image()` is nil right after `SetResource`. `Refresh()` still reads it at once.
- **For a picture whose own pixels changed**, or a file with new contents, call
  `Refresh()`, as `SetImage` with the same one does nothing.
- **An `ImageFillContain` without a size of its own is wider in a row.** A horizontal box, a
  flex row, the sides of a border and a horizontal scroller give it the width that its
  height asks for. In v1 it got its smallest width. To keep that, put it in a
  `container.NewCenter` or call `SetMinSize`. The same goes for a box of
  `layout.NewAspectStackLayout`.
- **`ImageFillOriginal` sets the minimum size without a `Refresh`**, and takes it back
  when the image gets another fill mode or picture.
- **`Raster` has no `StreamPix…`, `StreamTex…`, `StreamYCbCr`, `StreamMatrix` and
  `StreamFullRange` any more.** They were for the painters. `SetPixels` and
  `SetYCbCr` set the pixels, and `PixelImage` returns a copy of them.
- **`canvas.GLView` is gone**, with `GLContext` and the rest of its API (#2145). Use
  `canvas.Scene3D` for 3D content, or a `Raster` with `SetPixels` for pixels the app
  makes itself. Nothing replaces shaders of your own.
- **`bellui.IsOnScreen` is false in a window that nobody can see**: a minimized one, a
  hidden app, a phone app in the background or a browser tab that isn't shown. In a test
  that is after `Window.Hide`.
- **`TextRun`, `GradientStop`, `Mesh3D`, `Camera3D` and `Light3D` keep their fields**,
  as they are plain data.

## Charts

The module is `github.com/belluikit/bellui/x/charts/v2`. Its import paths gain `/v2`
after `charts`, as in `github.com/belluikit/bellui/x/charts/v2/chart`. The plain
data (`Option`, the series, `TimelineConfig` and so on) keeps its fields.

- **`Chart` and `TimelineControls` have no fields any more** (#2250).
  `c.Events.On(...)` is `c.Events().On(...)`, `c.OnClick = f` is `c.SetOnClick(f)`,
  and the same for `OnZoomChange` and `OnBrushSelect`. `AddClickListener`,
  `AddZoomChangeListener` and `AddBrushSelectListener` watch without taking the
  handler. `controls.Labels = names` and the `Refresh` after it are
  `controls.SetLabels(names)`.
- **`TimelineState` has none either.** `Current()`, `Playing()`, `Total()` and `Config()`
  read it. `GoTo`, `Next`, `Prev`, `Play` and `Stop` change it as before, and so do
  `SetTotal` and `SetConfig`, which the controls follow.
- **A zoom is drawn in the next frame**, as every other change is. `ZoomWindow()` gives
  the new window at once.
- **A live price needs no `SetOption` any more** (#2235). `UpdateCandlestick(series, i,
  candle)` and `UpdateData(series, i, value)` replace one value, the last or an earlier
  one, from any goroutine.

## Graphs

The module is `github.com/belluikit/bellui/x/dag/v2`. Its import paths gain `/v2`
after the first `dag`, as in `github.com/belluikit/bellui/x/dag/v2/dagwidget`. The
types of package `dag` keep their fields, and it reads the files it saved before.

- **The widgets have no fields any more** (#2250). `canvas.Zoom` is `canvas.Zoom()`,
  and `canvas.SetZoom(1.5)` changes it and draws it, with no `Refresh` after it. The
  same goes for the canvas's `Offset`, `ShowStreamTypes`, `Capabilities`, `NodeStyler`
  and `Commands`, and for the fields of `NodeWidget`, `PortWidget`, the edges,
  `GroupWidget`, `AnnotationWidget`, `Palette` and `PropertiesPanel`.
- **What a widget stands for can only be read**: `NodeID()`, `Inputs()`, `Source()`,
  `GroupID()` and so on, and the canvas's `Graph()`. `LoadGraph` shows another graph.
- **`canvas.OnNodeSelected = f` is `canvas.SetOnNodeSelected(f)`**, for every event of
  the canvas. `AddNodeSelectedListener` and the like watch without taking the handler.
- **`SetZoom` keeps to the range the user has**, 0.1 to 3. The field took any value.
- **`CommandStack.OnChange` is a method**: `stack.OnChange = f` is
  `stack.SetOnChange(f)`, or `stack.AddChangeListener(f)` beside it. It is yours. The
  canvas reported its `OnGraphChanged` through the field, so an app that set it stopped
  that, and one that replaced `Commands` had to wire it again. Both work by themselves
  now.
- **A change to the graph is drawn in the next frame**, as every other change is. A
  click or a key that comes sooner already sees it.

## Tables

The module is `github.com/belluikit/bellui/x/tables/v2`. Its import paths gain `/v2`
after `tables`, as in `github.com/belluikit/bellui/x/tables/v2/cell`. The plain data
(`ColumnDef`, `GridOptions`, `MasterDetailConfig`, `GridState` and so on) keeps its
fields, and so do the cell renderers and editors.

- **`DataGrid` has no fields any more** (#2127). `grid.SelectionMode = m` is
  `grid.SetSelectionMode(m)`, and the same goes for `ColumnDefs`, `DefaultColDef`,
  `Length`, `RowData`, `MasterDetail`, `LeadingSwipeActions` and `TrailingSwipeActions`.
  Each draws its change, with no `Refresh` after it.
- **An option is changed in a copy**: `grid.Options.RowAlternation = true` is
  `o := grid.Options()`, `o.RowAlternation = true`, `grid.SetOptions(o)`. Every option
  works on a grid that is on screen already. In v1 `FloatingFilters`, `ShowStatusBar` and
  `Pagination` did only before it was drawn, or not at all.
- **`grid.OnCellClicked = f` is `grid.SetOnCellClicked(f)`**, for every event of the
  grid. `AddCellClickedListener` and the like watch without taking the handler. A
  listener for a right-click or the Menu key leaves the grid its own menu of swipe
  actions; a handler takes its place, as before.
- **`PinnedTopRows` and `PinnedBottomRows` pin rows** (#1737). v1 ignored both, so look
  at a value you set there. They keep the first and the last records of the data in view.
- **`ColumnDef.OpenByDefault` and `FilterModel` are gone** (#1737). v1 ignored both, so
  delete them. A group of columns starts open; `ToggleColumnGroup` closes it.
  `GridState.TextFilters` keeps what the user typed to filter by.
- **`SetColumnDefs` reads the columns by itself.** `ResolveColumns` is still there, for a
  definition that was changed in place.
- **The parts can only be read**: `Grid()` and `Side()` in package `render`, and
  `ScrollContainer.Scroll()`. `cell.Entry` has `SetOnFocusLost`, `LoadingOverlay` has
  `Message()`, and a `Sparkline` has `SetChartType`, `SetData` and `SetOpts`.
- **A `Sparkline` keeps its own copy of the data.** After changing the slice, call
  `SetData` again.
- **Two `render.CellsWidget` values can't be compared with `==`**, as no widget of v2.

## Code editor

The module is `github.com/belluikit/bellui/x/editor/v2`. Its import paths gain `/v2`
after `editor`, as in `github.com/belluikit/bellui/x/editor/v2/highlight/starlark`.

- **`SetCursorPos` calls `OnCursorChanged`** at once when the caret moves, once per
  call. In v1 the editor reported it when something next refreshed it.
- **`OnCursorChanged` is called when the caret moves**, and no longer after every edit
  or refresh that leaves it in place. Use `OnChanged` to hear of edits. It isn't called
  when the editor is first shown, so give a `CurrentLineDecorator` its first row with
  `SetRow(1)`.
- **`Editor` has no fields any more.** `ed.Highlighter = h` is `ed.SetHighlighter(h)`,
  `ed.OnChanged = f` is `ed.SetOnChanged(f)`, and `ed.TabWidth` is `ed.TabWidth()`. The
  same goes for the others. `AddChangedListener` and the like watch an event without
  taking the handler.
- **A setter takes effect at once, also on an editor on screen.** `ApplyGutter` and
  `ApplyDecorators` are gone, as `SetGutter`, `SetDecorators` and `SetSpanDecorators` do
  what they did. `SetKeyMap` and `SetMinRows` work after the editor was shown. An
  editor with `SetAutoGrow(true)` fits its text before the first edit, and `SetMinRows`
  doesn't matter to it.
- **`OnDiagnosticsChanged(f)`, `OnRequestNavigation(f)` and `OnProtectedEditAttempt(f)`**
  are `SetOnDiagnosticsChanged(f)` and so on. The old names return the handler.
- **The gutters have no fields either**: `BreakpointGutter`, `DiagnosticGutter`,
  `FoldGutter` and `LineNumberGutter`. Their setters redraw the editor they are in, with
  no `RefreshGutter` after them. `breakpoints.Lines[3] = true` is
  `breakpoints.SetLines(lines)`, and `Lines()` returns a copy.
- **Nor do the decorators**: `CurrentLineDecorator`, `SearchHighlightDecorator`,
  `StaticSpanDecorator` and `SearchMatchSpanDecorator`. `current.Row = 3` with
  `ed.RefreshDecorators()` after it is `current.SetRow(3)`. `marked.Rows[3] = true` is
  `marked.SetRows(rows)`, and `Rows()` returns a copy. `StaticSpanDecorator.SpansList` is
  `Spans()` and `SetSpans`. `NewStaticSpanDecorator(spans)` and
  `NewSearchMatchSpanDecorator(matches)` make the two that had no constructor.
  `RefreshDecorators` is for decorators of your own.
- **`RangeRects` gives the place of the text.** It was half a border's width too far
  left, so an app that corrected for that itself has to stop.
- `Color()` of a `CurrentLineDecorator` or `SearchHighlightDecorator` is nil until you set
  one. It is drawn in the same default color as before.
- The sample providers, such as `WordListCompletionProvider`, keep their fields.


## Media players

The module is `github.com/belluikit/bellui/x/mmedia/v2`. The players, their options
and `AudioPlayback` work as before.

- **`TransportControls` has no fields any more** (#2256). `controls.OnPlay = f` is
  `controls.SetOnPlay(f)`, and the same for `OnPause`, `OnStop`, `OnSeek`, `OnVolume`,
  `OnScrub` and `OnScrubEnd`. `AddPlayListener` and the like watch without taking the
  handler.
- **Neither has `CaptureSelect`**: `SetOnChosen`, `AddChosenListener` and
  `SetProbeDepth`.
- **Change widgets with `bellui.Do` in `WithOnEnd`, `WithOnError` and
  `WithOnTimeUpdate`.** Their functions are called on a goroutine of the player, as
  they were in v1. A build with `-race` or `-tags debug` now panics without it.
- **A player can still be opened on any goroutine.**
- **The controls take the height they need**: one row where everything fits, two
  where it doesn't. In a `VBox` or a `Border`, v1 kept room for two rows in a wide
  window.

## Web views

- **`WebView` has no fields any more** (#2252). `view.OnMessage = f` is
  `view.SetOnMessage(f)`, `view.OnLoadChanged = f` is `view.SetOnLoadChanged(f)`, and
  `view.OnNavigate = f` is `view.SetOnNavigate(f)`.
- `AddMessageListener` and `AddLoadChangedListener` watch without taking the handler.
- **`OnNavigate` has no listeners**, as it answers whether a page may load. To add a
  rule, set a function that also asks the one `view.OnNavigate()` returned.
- **Set them on the main goroutine.** A build with `-race` or `-tags debug` panics
  otherwise, as for a widget.

## Tests

- **Setters, `Show` and `Refresh` lay nothing out until the next frame**, and a test
  has none of its own. One that looks at something a layout does, such as a widget
  that gets the focus when it is first laid out, or a `NativeViewHost` whose container
  is shown again, calls `test.Frame(window.Canvas())` first.
- **`test.Frame` lets a test window grow with its content**, as a real one does. A test
  that needs the window to keep its size calls `SetFixedSize(true)` on it.
- **`test.WidgetRenderer` of a widget in no window lasts until the next frame** of any
  window. `test.TempWidgetRenderer` keeps it for the test.
- **A test that hides what holds a `NativeViewHost`** refreshes the host itself. In a
  window it hears of that in the next frame. The test driver doesn't tell it, not even
  with `test.Frame`.
- **A `bellui.Do` from another goroutine waits for the test.** The test driver used
  to run it at once, beside whatever the test did. Now it runs, in the order the calls
  were made:
  - on the test's goroutine, when the test calls `bellui.Do`, `bellui.DoAndWait` or
    `test.Frame`, or calls `SetContent`, `Resize` or `Close` on a window;
  - at once, while the test waits: for a channel, a `sync.WaitGroup` or a lock, in
    `time.Sleep` or in `assert.Eventually`.
- **With `-race`, call `test.Frame` or `bellui.DoAndWait(func() {})` last before the
  test waits.** The race detector can't see that the test had stopped, so it reports a
  widget changed right before the wait as a race with the call. Either of the two
  tells it. `SetContent` and `Resize` on a window do so too.
- **After such a wait, use a widget inside `bellui.DoAndWait` the first time**, as in
  `bellui.DoAndWait(func() { test.Tap(pause) })`. What changed it during the wait ran on
  another goroutine, and the race detector can't see that it has ended.
- **A test must not wait in a busy loop.** `for !done.Load() {}` never ends when `done`
  is set inside such a call. Wait for a channel, or use `assert.Eventually`.
- **A test that waits inside a call to Bellui gets the call after two seconds.** An
  `OnTapped` that waits for a goroutine which itself uses `bellui.DoAndWait` is an
  example. In a real window that hangs the app.
