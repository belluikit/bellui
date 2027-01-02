# Changelog

> **Note on naming.** This project was renamed to **Bellui**
> (`github.com/belluikit/bellui`) in July 2026. Entries below predate the rename
> and are left verbatim — they refer to the toolkit by its former names (`fyne`,
> `github.com/trendvidia/fyne`, `fyne.io/fyne`) and to files and flags by the
> identifiers actually in use at the time (e.g. `FyneApp.toml`, `fyneDo`).
> Rewriting them would falsify the record.

This file lists the main changes with each version of Bellui. Entries up to
2.7.3 are inherited from upstream Fyne; 2.8.0, 2.9.0 and the Unreleased section
after them describe the trendvidia fork (github.com/trendvidia/fyne) that
became Bellui; v1.0.0-rc.1 onward describe Bellui itself.

## Unreleased

Entries for the next release are files in [`changelog.d/`](changelog.d/README.md),
one per change, so that open pull requests do not conflict here. Run
`go run ./hack/changelog preview` to see them assembled; the release folds them
into a section below.

## v2.0.0-rc.2 — 2027-01-02

The second release candidate. What is in it since rc.1:

- **The keyboard reaches every control.** Tabs, navigation, chips, icon buttons, color
  pickers, sortable headers, wheels and selectable text were passed over by Tab. Now each
  is a stop, and Space and the arrow keys use it.
- **Screen readers say more**: that a checkbox or chip was selected, and what a field in a
  `Form` or a window button is called. Orca can look inside an app again.
- **Android apps start on phones without Vulkan**, and an app says so when it has no
  graphics driver at all.
- **Khmer text no longer crashes an app** on macOS, iOS and iPadOS.
- **Text in a `ThemeOverride` with another font is measured in that font**, and
  `theme.MeasureTextForWidget` does that for a widget of your own.
- **In the browser only what changed is redrawn.** Refreshing a `TextGrid` takes half the
  time, which was the slowdown named in rc.1.
- **[The guide for moving from v1](docs/MIGRATING-V2.md) has numbered steps**, after an app
  was moved with nothing else.

Two options of `x/tables` that did nothing are gone. An Android app has to be packaged
again with this release's `bellui` command. What needs attention in an app that is on rc.1:
Tab stops in more places, and a test window grows to fit its content.

### Added

* **A widget can measure text in the font it is drawn in**
  ([#2319](https://github.com/belluikit/bellui/issues/2319)).
  `theme.MeasureTextForWidget` measures in the font of the `ThemeOverride` the
  widget is in. `bellui.MeasureText` knows no widget and always measures in the
  app's font, so a widget of your own that used it could cut its text short or
  let it run over in an override with another font.
* **An app says so when there is no graphics driver to draw it with**
  ([#2144](https://github.com/belluikit/bellui/issues/2144)). Its window stayed
  blank, with the reason only in the log. The system shows a message now, on
  Android, Windows, macOS and Linux. The web page already had one.

### Changed

* **`x/charts`: a live chart makes half as much garbage**
  ([#2234](https://github.com/belluikit/bellui/issues/2234)). Candles, boxes, pictorial
  and effect scatter symbols, dashed lines, gauges, radar, parallel, graph, sankey and geo
  lines, and the axes reuse their objects from one redraw to the next, as bars and lines
  did.
* **A refresh of an object that holds thousands of others is cheaper**
  ([#2179](https://github.com/belluikit/bellui/issues/2179)). It looked at each of them
  twice, and now at none when nothing moved. A `TextGrid` in a window refreshes in half
  the time.
* **In the browser, only what changed is redrawn**
  ([#648](https://github.com/belluikit/bellui/issues/648)), as on the desktop and on phones.
  Build with `-tags nopartialrepaint` to have every frame drawn whole.

### Removed

* **`x/tables`: `ColumnDef.OpenByDefault` and `FilterModel` are gone**
  ([#1737](https://github.com/belluikit/bellui/issues/1737)). The grid never read
  either, so deleting them from an app changes nothing. A group of columns starts
  open and `ToggleColumnGroup` closes it. `GridState.TextFilters` holds the text
  each column is filtered by. `RowSpan` and `HeaderComponent` stay, and are still
  not implemented.

### Fixed

* **A `ThemeOverride`'s font no longer becomes the font of the whole app**
  ([#2376](https://github.com/belluikit/bellui/issues/2376)). When a widget inside an override
  was the first to measure text in a style, all other text in that style was drawn in the
  override's font too.
* **Khmer text no longer crashes the app on macOS, iOS and iPadOS**
  ([#2368](https://github.com/belluikit/bellui/pull/2368)). An ordinary Khmer
  sentence was enough. Some Tibetan, malformed Devanagari, and a lone Arabic
  mark could do the same. Fixed in `belluikit/typesetting` v0.5.1.
* **Phones: the clock and battery can be read when the app's theme and the
  system's differ** ([#2366](https://github.com/belluikit/bellui/issues/2366)).
  A light app on an Android phone in dark mode had white icons on a light
  background. The icons in the status bar, and in Android's navigation bar, now
  follow the brightness of the theme's background. An Android app has to be
  packaged again with this release's `bellui` command.
* **A long word-wrapped paragraph no longer freezes the app**
  ([#2364](https://github.com/belluikit/bellui/issues/2364)) while it is laid out. The time
  grows with the length of the text now, where twice the text took four times as long.
* **Media player: stopping during the first seek of an MP3 from the web is no
  longer a data race** ([#2362](https://github.com/belluikit/bellui/issues/2362)).
  The stop read a field that the seek could be replacing at that moment.
* **A horizontal `WheelPicker` is mirrored right to left**
  ([#2357](https://github.com/belluikit/bellui/issues/2357)). Its first item is at the right and
  the next one to its left, as everything else in such an app runs. Dragging, flinging, tapping
  and the Left and Right arrow keys follow what is drawn. To keep a wheel left to right, put it
  in a `DirectionScope` with `DirectionLTR`.
* **The test canvas no longer causes a data race report of its own**
  ([#2356](https://github.com/belluikit/bellui/issues/2356)). A test run with
  `-race` could fail when one goroutine set a canvas's content, scale or padding
  while another looked up a position on it.
* **A screen reader reads an `AuthButton`**
  ([#2353](https://github.com/belluikit/bellui/issues/2353)). It had no role,
  label or action, so a person could reach it with Tab and hear nothing. Now it
  is a button with its text, and it can be pressed.
* **Tabs and navigation can be used with the keyboard**
  ([#2352](https://github.com/belluikit/bellui/issues/2352)). Tab passed over the tabs of
  `AppTabs` and `DocTabs` and the destinations of `NavigationBar`, `NavigationRail` and
  `NavigationDrawer`, and no key could press them. Each of these is now one stop, which starts
  at the selected tab or destination. The arrow keys, Home and End move the focus and select
  nothing, and Space selects. In `DocTabs`, Delete and Backspace close the tab with the focus,
  which shows its X, and a screen reader can close a tab too.
* **Colors, sort headers and the password button can be used with the keyboard**
  ([#2352](https://github.com/belluikit/bellui/issues/2352)). Each sortable header that
  `BindTableSort` makes is a Tab stop, and Space sorts by it. So is the button that shows a
  password. The password stays visible while the focus is on the field or its button, and
  hides when it leaves both. The colors of a `ThemeSelector`, and each row of colors in the
  simple color picker, are one stop: the arrow keys move and Space picks. A screen reader now
  finds sort headers and the picker's colors, and says which theme color is chosen. The header
  of a column with no `Less` function no longer reacts to a tap.
* **Selectable text and `Interactive` can be used with the keyboard**
  ([#2352](https://github.com/belluikit/bellui/issues/2352)). The text of a selectable `Label`
  or `RichText` is a Tab stop now, and its background shows when Tab has come to it. The
  shortcuts for select all and copy work there, as they did after a click, and a
  screen reader says which text has the focus. A `widget.Interactive`
  is a Tab stop while something hears a tap on it. It then shows a ring, Space taps it in the
  middle, and a screen reader takes it for a button, named by the texts in it. A click on it now takes the focus off the
  widget that had it, as a click on a button does.
* **Pressing the mouse could hang an app in the browser**
  ([#2349](https://github.com/belluikit/bellui/issues/2349)). Bellui has to answer some
  events of the browser at once: a press, a turn of the wheel or Tab over a mounted widget, and
  the start of a drag out of the page. Looking up the widget laid out what had just changed,
  outside the main goroutine. That logged "Error in GUI call thread" or hung the page. In a
  `-tags debug` build it crashed the app at the first press. Now nothing is laid out there.
  `DragOutData` may change widgets, and a web view's callbacks in the browser run on the main
  goroutine, as documented.
* **An object can be dragged out of a web page**
  ([#2349](https://github.com/belluikit/bellui/issues/2349)). The browser started no drag from
  an object with `DragOutData`, as the press was cancelled.
* **A test and a goroutine's `bellui.Do` no longer run at once when the test wakes up**
  ([#2348](https://github.com/belluikit/bellui/issues/2348)). A test that had just stopped
  waiting could go on beside the call, which `-race` reported now and then.
* **More widgets can be used with the keyboard**
  ([#2335](https://github.com/belluikit/bellui/issues/2335)). Tab passed over them and no key
  could press them. `FAB`, `Chip` and `AuthButton` now take the focus and show it, and Space
  presses them. So the folders of the path in Bellui's own file dialog are reached too.
  Delete and Backspace press the X of an input chip. `SplitButton` is one stop:
  Space presses the main action and Down opens the menu, which a screen reader can now open
  too. `ChipGroup` is one stop: the arrow keys, Home and End move between its chips, and Space
  selects. `WheelPicker` is one stop: the arrow keys, Home and End spin it. The `FAB` of a
  `BottomAppBar` is a stop after the bar's actions. A chip or `FAB` that does nothing for a tap
  is passed over.
* **A `Button` keeps the keyboard focus when Space presses it**
  ([#2329](https://github.com/belluikit/bellui/issues/2329)). It used to lose the focus, so a
  second Space did nothing and the next Tab started again at the top of the window. A click
  still takes the focus away. A phone shows no on-screen keyboard for a focused button.
* **Typing in a right-to-left row of a long multi-line `Entry` is no longer slow**
  ([#2323](https://github.com/belluikit/bellui/issues/2323)). Each letter measured the whole
  text: with 20,000 lines it took about 0.3 s. Only the lines that changed are measured now.
  The caret is as tall as before.
* **Tables, charts, graphs and the editor make the right room for text in a
  `ThemeOverride` with another font**
  ([#2319](https://github.com/belluikit/bellui/issues/2319)). They measured in
  the app's font. With a wider one, the text of a `DataGrid` ran out of its
  cells, and the axis names and heat map labels of a chart, the notes and link
  labels of a graph and the editor's line numbers had too little room. A cell
  renderer of your own calls the new `cell.TruncateTextForWidget` instead of
  `cell.TruncateText`.
* **iOS: a field in a web page keeps the keyboard**
  ([#2302](https://github.com/belluikit/bellui/issues/2302)). A tap on a field of a page in
  a `webview` gave it the keyboard and the app took it back at once, so nothing could be
  typed there. This was so since v1.18.0.
  An `Entry` that takes the focus back from a page also keeps it now. On a real iPad it lost it
  at once about one time in five.
* **`x/tables`: a cell's own text no longer shows at the edge of its open editor**
  ([#2290](https://github.com/belluikit/bellui/issues/2290)). The cell draws nothing
  while it is edited. A screen reader still finds its value.
* Screen readers get names for more controls: a field in a `Form` is called by its row's
  text unless the app named it, and `InnerWindow`'s title bar buttons say what they do.
  `Select` and `SearchSelect` report the selected option as their value and no longer as
  their name, so analytics' auto-capture, which records names, no longer sends it (#2286).
* **Android: an `Entry` gets the focus and the keyboard back from a web view**
  ([#2280](https://github.com/belluikit/bellui/issues/2280)). After the page had the
  focus, a tap on an `Entry` closed the keyboard, and now and then the `Entry` lost
  the focus again at once. An app needs a new package from the `bellui` command of
  this version.
* **Android: a web view reports a page that quickly replaces another**
  ([#2279](https://github.com/belluikit/bellui/issues/2279)). `LoadHTML` right after
  `about:blank` or another `LoadHTML` could show its page without a load event, and
  no bridge message from it arrived. A view attached again after `Destroy` always ran
  into this. An app needs a new package from the `bellui` command of this version.
* **`x/editor`: nothing of a redacted text shows beside its box**
  ([#2276](https://github.com/belluikit/bellui/issues/2276)). With the GPU painters, the
  right edge of the last letter and the bottom of a `_` could show. The box is a little
  larger now. `Editor.RangeRects`, and with it every underline and box in the text, was
  half a border's width too far left, and is where the text is now.
* **Adding items to a bound tree one by one no longer gets slower and slower**
  ([#2270](https://github.com/belluikit/bellui/issues/2270)). `Append` on a
  `binding.StringTree`, or one of another type, compared every item with every
  other: 2,000 of them took 13 seconds on a fast Mac, and take a quarter of one now.
* **What is added to a container gets its room at once**
  ([#2260](https://github.com/belluikit/bellui/issues/2260)). After `Container.Add` or
  `Remove`, a scroll container around it kept the old height until the next resize or
  `Refresh`, so the new rows could not be scrolled to.
* **The embedded driver lays out content that grew**
  ([#2260](https://github.com/belluikit/bellui/issues/2260)). A label that got more lines in a
  scroll container stayed as tall as it was.
* **`test.Frame` lays out as a window does**
  ([#2260](https://github.com/belluikit/bellui/issues/2260)). It gives content that grew its
  room, and a test window grows to fit its content. A test that needs the window to keep its
  size calls `SetFixedSize(true)`.
* **A quick tap in a busy web app is a tap on slow devices too**
  ([#2251](https://github.com/belluikit/bellui/issues/2251)). A tap made while the app was
  busy could count as a long press when the browser took more than 16 ms to hand over the
  release. After a busy spell the app now gives the browser 48 ms. Without one nothing
  changes.
* **`x/dag`: overlapping nodes and groups no longer swap places at random**
  ([#2244](https://github.com/belluikit/bellui/issues/2244)). Any change to the graph
  could put a node behind its neighbour, or select another edge where two cross. Of two
  elements of a kind, the one with the greater ID is now in front, and is the one a click
  finds. That stays the same after an undo or a reload.
* **A `SideSheet` that is not modal slides in from the edge**
  ([#2224](https://github.com/belluikit/bellui/issues/2224)). It used to appear in place.
  Its surface now runs to the edges of the screen, modal or not, and its content keeps
  clear of a phone's status bar, gesture bar, keyboard and notch.
* **A tall button no longer changes its shape under the pointer**
  ([#2199](https://github.com/belluikit/bellui/issues/2199)). A button taller than its
  smallest height was first drawn with corners for that smallest height, and got rounder
  ones at its first refresh, as when the pointer came over it. It has the round ones from
  the start, and keeps them when it is resized.
* Text in a `ThemeOverride` whose theme has another font is measured in that font. It was
  drawn in it but measured in the app's font, so it wrapped at the wrong place, was cut off,
  or had its caret and highlights beside the letters. `canvas.StyledText` and
  `canvas.TextOnPath` are now drawn in the override's font too (#2174).
* **`x/mmedia`: paused audio on Android no longer keeps a thread busy**
  ([#2167](https://github.com/belluikit/bellui/issues/2167)). While nothing played, the
  audio thread kept checking its full queue, which used 0.2 to 0.4% of a core on a
  Pixel 9a. `x/mmedia` now uses oto v3.6.0-bellui.2, which has the fix.
* **`SetObjects(nil)`, `SetPanels(nil)` and `SetWindows(nil)` empty the container**
  ([#2164](https://github.com/belluikit/bellui/issues/2164)). They gave a `Container`,
  a `Paned` or a `MultipleWindows` one child that was nil, and the app crashed at the
  next frame. So did a `Paned` without panels.
* **A test no longer crashes on bold or italic monospace text**
  ([#2164](https://github.com/belluikit/bellui/issues/2164)). The test themes had no font
  for it.
* **The advanced color picker no longer logs a warning for each of its fields**
  ([#2164](https://github.com/belluikit/bellui/issues/2164)).
* **An Android app starts on a phone without Vulkan**
  ([#2144](https://github.com/belluikit/bellui/issues/2144)). It crashed at its
  start. The renderer uses OpenGL ES there now, in the default build. The Android
  package still doesn't list Vulkan as required, so Google Play offers the app to
  such phones.
* **An `IconButton` can be used with the keyboard**
  ([#2136](https://github.com/belluikit/bellui/issues/2136)). Tab passed over it and Space
  could not press it. It now takes the focus and shows it, so the arrows of a `Carousel` and
  the buttons at the top of the file dialog are reached too. Tab stops once at the buttons of a
  `TopAppBar` or `BottomAppBar`, and the arrow keys move between them. A calendar's "Previous
  month" and "Next month" are passed over, as Page Up and Page Down do the same.
* **Orca and other Linux screen readers can look inside an app**
  ([#2023](https://github.com/belluikit/bellui/issues/2023)). In a build with
  `-tags accessibility`, a client of libatspi, the library Orca uses, found the app but read
  no name and no children. It asks an app for the address of a private bus, and got the
  address of the shared one.
* **A screen reader says it when a control under it is checked or selected**
  ([#2022](https://github.com/belluikit/bellui/issues/2022)). On Linux, Orca said nothing when
  a checkbox, radio button or filter chip changed. On Windows, NVDA said nothing when a filter
  chip was selected.
* **A filter chip is a checkbox to a screen reader**, or a radio button in a `ChipGroup` where
  only one option can be selected ([#2022](https://github.com/belluikit/bellui/issues/2022)). It
  was a button, and VoiceOver on a Mac said nothing when it was selected or deselected.
  `analytics` also reports it now when a radio button is chosen with auto-capture on.
* **`BELLUI_PARTIAL_VERIFY` sees what a frame left out**
  ([#648](https://github.com/belluikit/bellui/issues/648)), also when the next frame would
  have drawn it. It used to report such a frame as right.
* **Windows: a single-instance app no longer hangs when it quits**
  ([#19](https://github.com/belluikit/bellui/issues/19)). It could, if it was started again
  at that moment.

## v1.20.1 — 2027-01-01

This release fixes a crash on ordinary Khmer text on macOS, iOS and iPadOS, and
other ways an app could stop. `Canvas.Capture` no longer ends the app on a
Pixel 10, an app draws again after the graphics device was lost, a web app no
longer freezes when the system switches between light and dark, and a
single-instance app on Windows no longer hangs when it quits. In `x/tables`,
undo, edits and pastes in a `DataGrid` go to the cell they were meant for after
a sort or a filter. On Android, a screen reader finds the app again after Back.
There are no API changes (checked with gorelease against v1.20.0).

### Fixed

* **Khmer text no longer crashes the app on macOS, iOS and iPadOS**
  ([#2367](https://github.com/belluikit/bellui/pull/2367)) An ordinary Khmer
  sentence was enough. Some Tibetan, malformed Devanagari, and a lone Arabic
  mark could do the same. Fixed in `belluikit/typesetting` v0.5.1.
* **Android: a screen reader finds the app again after Back**
  ([#2293](https://github.com/belluikit/bellui/issues/2293)). Back closes an
  app's activity, but its process often lives on. When the app was opened again,
  it looked as before and a screen reader found nothing in it.
* **Undo in a `DataGrid` changes the cell that was edited**
  ([#2282](https://github.com/belluikit/bellui/issues/2282)). After a sort, a filter or a
  moved column it wrote the old value into the cell that was shown in that place, and so
  did redo. While the edited cell isn't shown, as its row is filtered out or on another
  page, both do nothing and keep the edit until it is shown again.
* **What is typed or pasted in a `DataGrid` goes to the cell it was meant for**
  ([#2282](https://github.com/belluikit/bellui/issues/2282)). When a sort, new data or a
  moved column put another cell in the place of an open editor or of the selected cell,
  the edit or paste changed that one. The editor and the cursor now go along with their
  cell, and an editor whose cell is no longer shown closes without a change.
* **`Canvas.Capture` no longer ends the app on a Pixel 10**
  ([#2271](https://github.com/belluikit/bellui/issues/2271)). Waiting for the GPU
  failed at once on that phone, and the WebGPU library turned the error into a
  crash. A capture that the GPU doesn't finish within 5 seconds now returns nil.
* **A screen reader that presses a `Hyperlink` runs its `OnTapped`**
  ([#2221](https://github.com/belluikit/bellui/pull/2221)). It opened the URL
  instead, even when the app had set a handler of its own.
* **An app no longer crashes when a frame starts after the graphics device was
  lost**, as after a driver reset
  ([#2177](https://github.com/belluikit/bellui/issues/2177)). It makes a new
  device and draws again.
* **A web app no longer freezes when the browser loses the graphics device**
  ([#2177](https://github.com/belluikit/bellui/issues/2177)). The app went on
  running, but its picture never changed again until the page was reloaded. Now
  it makes a new device and draws again.
* **Text wraps again after a change of theme**
  ([#2173](https://github.com/belluikit/bellui/issues/2173)). Wrapped text that
  kept its width kept its old lines when a new theme had another text size or
  font.
* **A web app no longer freezes when the system switches between light and
  dark** ([#2149](https://github.com/belluikit/bellui/issues/2149)). The page
  stopped answering, usually at the second switch. The app now takes the new
  setting on its own main loop, as it does on the other platforms.
* **The README no longer says widgets are safe to use from any goroutine**
  ([#2118](https://github.com/belluikit/bellui/issues/2118)). Most widget
  methods never were. From a goroutine other than the main one, change or read
  widgets inside `bellui.Do` or `bellui.DoAndWait`. The few methods that move
  themselves to the main goroutine still do, and their documentation says so.
* **Windows: a single-instance app no longer hangs when it quits**
  ([#19](https://github.com/belluikit/bellui/issues/19)). It could, if it was started again
  at that moment.

## v2.0.0-rc.1 — 2026-12-31

The first release candidate of Bellui v2. It is a new major version, so an app
has to change its imports and parts of its code:
[docs/MIGRATING-V2.md](docs/MIGRATING-V2.md) shows how. The API can still change
before v2.0.0. v1 stays available under its old path.

- **State is reached through methods.** No widget and no canvas shape has
  exported fields any more. `label.Text = "Done"` with a `Refresh` after it is
  `label.SetText("Done")`, which draws the change by itself.
- **Events take more than one listener.** Next to the one handler, such as
  `SetOnChanged`, any number of functions can listen, with `AddChangedListener`.
- **One goroutine owns the widgets.** Other goroutines use `bellui.Do` or
  `bellui.DoAndWait`. A build with `-race` or `-tags debug` stops at a call from
  the wrong one and names it.
- **A widget is redrawn once before a frame**, however often it changed.
- **Every object answers its height at a width**, so wrapped text has the right
  height in the first frame after a resize.
- **A web page can hold several Bellui widgets**, each in an element of its own,
  with `web.Mount`.
- **`canvas.GLView` is gone.** `canvas.Scene3D` and a streaming `canvas.Raster`
  draw under every renderer.

The `x/` modules and the `bellui` command are on v2 too, under paths that end in
`/v2`. A v1 widget can't go in a v2 window, so an app moves all of them at once.

Known in this candidate: refreshing a `TextGrid` took about 1.8 times as long as
in v1 when it was measured during the port
([#2179](https://github.com/belluikit/bellui/issues/2179)).

### Added

* **Listeners for the events of `chart.Chart` and `dagwidget.DAGCanvas`**
  ([#2250](https://github.com/belluikit/bellui/issues/2250)), such as
  `AddClickListener` and `AddNodeSelectedListener`. Any number can watch next to the
  one handler, and the function each returns removes it.
* **`Chart.UpdateData` and `Chart.UpdateCandlestick`**
  ([#2235](https://github.com/belluikit/bellui/issues/2235)) replace values a chart of
  `x/charts` already has: the price that changes until the next candle starts, or an
  earlier one that is corrected. The zoom, hidden series and `SetFollowLatest` stay as
  they are, and a tooltip on the value shows the new one. Both can be called from any
  goroutine.
* **Listeners for the events of text entry**
  ([#2208](https://github.com/belluikit/bellui/issues/2208)). `Entry.AddChangedListener`, `AddSubmittedListener`,
  `AddCursorChangedListener`, `DateEntry.AddChangedListener`,
  `CompletionPopup.AddSelectedListener` and the others work as
  `Button.AddTappedListener` does.
* **`Entry.SetTextSilently`, and `SetSelectedSilently` on `DateEntry` and
  `DateTimeEntry`** ([#2208](https://github.com/belluikit/bellui/issues/2208)). They change the value
  and call no handler, and leave bound data alone.
* **`Entry.SetCursorRowColumn`** ([#2208](https://github.com/belluikit/bellui/issues/2208)) puts
  the cursor at a row and a column in one step.
* **More than one function can listen to a link and to a rich text editor**
  ([#2207](https://github.com/belluikit/bellui/issues/2207)), with
  `Hyperlink.AddTappedListener`, `RichEntry.AddChangedListener` and
  `RichEntry.AddContentChangedListener`. `TextGrid.RowCount` is the number of rows,
  without copying them.
* **Listeners for the events of tabs, inner windows and `Navigation`**
  ([#2206](https://github.com/belluikit/bellui/issues/2206)). `AppTabs.AddSelectedListener`, `InnerWindow.AddDraggedListener`,
  `Navigation.AddBackListener` and the others work as
  `Button.AddTappedListener` does.
* **The root of a `Navigation`, the panels and weights of a `Paned`, and the
  handlers of both and of `InnerWindow` can be changed after they are shown**
  ([#2206](https://github.com/belluikit/bellui/issues/2206)), with `Navigation.SetRoot`, `Paned.SetPanels`, `Paned.SetWeights` and the
  like.
* **Listeners for the events of bars, forms and the small widgets**
  ([#2205](https://github.com/belluikit/bellui/issues/2205)). `Form.AddSubmitListener`, `IconButton.AddTappedListener`,
  `NavigationBar.AddChangedListener`, `Interactive.AddDraggedListener` and the
  others work as `Button.AddTappedListener` does.
* **What was fixed once a widget was shown can be changed**
  ([#2205](https://github.com/belluikit/bellui/issues/2205)): `Card.SetStyle` changes the shadow too, `LoadingIndicator.SetShape` the
  shape, `Badge.SetContent` and `Interactive.SetContent` the object they hold,
  `ScrollIndicator.SetScroll` the scroll, `AuthButton.SetProvider` the logo and
  the colors, and `SplitButton.SetIcon` adds or removes the icon.
* **Listeners for the dismissal of a pop-up or a menu**
  ([#2205](https://github.com/belluikit/bellui/issues/2205)): `PopUp.AddDismissedListener` and `Menu.AddDismissListener`.
* **Listeners for the events of a drawer, a snackbar and the toolbar actions**
  ([#2205](https://github.com/belluikit/bellui/issues/2205)): `NavigationDrawer.AddChangedListener` and
  `AddOpenChangedListener`, `Snackbar.AddActionListener`, and `AddActivatedListener` on
  `ToolbarAction` and `TwoStateToolbarAction`.
* **The functions of a list, table or tree can be replaced while it is shown**
  ([#2204](https://github.com/belluikit/bellui/issues/2204)). A new `CreateItem`,
  `CreateCell` or `CreateNode` lets go of the objects made before. A `FileTree` lists its
  files again after `SetFilter`, `SetShowHidden` and `SetSorter`, and can begin and end
  to watch them.
* **More than one function can listen to a list, table, tree or picker**
  ([#2204](https://github.com/belluikit/bellui/issues/2204)), with
  `AddSelectedListener`, `AddBranchOpenedListener`, `AddChangedListener` and the like.
  The pickers can be set without a report, with `SetSelectedSilently`,
  `SetTimeSilently`, `SetConfigSilently` and `SetSelectionSilently`.
* **Every widget that holds a value can be set without a report**
  ([#2203](https://github.com/belluikit/bellui/issues/2203)), with `SetCheckedSilently`,
  `SetOnSilently`, `SetSelectedSilently`, `SetValueSilently` or
  `SetValuesSilently`. No handler or listener is called, and bound data stays as it
  is.
* **More than one function can listen to a value widget**
  ([#2203](https://github.com/belluikit/bellui/issues/2203)). `AddChangedListener` adds
  one beside the handler of `SetOnChanged` and returns what removes it. The other
  events have the same, such as `Slider.AddChangeEndedListener`,
  `Slider.AddHoverListener` and `Chip.AddTappedListener`.
* **An object can be told when it comes on screen or goes off it**
  ([#2165](https://github.com/belluikit/bellui/issues/2165)). Implement
  `core.Appearer` or `core.Disappearer`. The cause can be a hidden parent, a
  tab change, a window hidden or minimized, or an app in the background. An
  object scrolled out of view is still on screen.
* **A widget call from the wrong goroutine is reported**
  ([#2163](https://github.com/belluikit/bellui/issues/2163)). One goroutine, the
  event loop, owns every widget. An app or a test built with the race detector
  or the `debug` tag now panics when another goroutine calls a method of a
  container, a canvas object or a widget, and the message names the
  method and the line that called it. Put such calls inside `bellui.Do` or
  `bellui.DoAndWait`. In a test, the test's own goroutine is the owner. Other builds
  don't check.
* **A renderer that changes its children in `Objects` is reported**
  ([#2163](https://github.com/belluikit/bellui/issues/2163)), in the same
  builds. It could leave an object on no window for good, with nothing said.
  Change children in the renderer's `Refresh` or `Layout`.
* **`BaseWidget.Repaint`, for a change that alters no size**
  ([#2162](https://github.com/belluikit/bellui/issues/2162)). A custom widget
  calls it instead of `Refresh` when only its look changed, such as a colour, and
  nothing is measured again. A debug build logs a widget whose size did change
  with it. `Refresh` stays right for every change.
* **`test.Frame` runs what a window does before it draws**
  ([#2162](https://github.com/belluikit/bellui/issues/2162)). It brings the
  widgets of a canvas up to date and lays them out.
* **Every object and layout answers its height at a width**
  ([#2161](https://github.com/belluikit/bellui/issues/2161)). `CanvasObject` and
  `Layout` have a new method, `HeightForWidth`, and the layouts use it, so
  wrapped text in them has the right height in the first frame after a resize.
  It used to have the height of its old width until the next one. Widgets built
  on `BaseWidget` have the method already. A custom `Layout` has to add it, and
  so does an object that is no widget. A widget's renderer that wraps text or
  lays out other objects should implement `core.WidthRenderer`, or use
  `HeightForWidthFunc` of `widget.NewRenderer`, or `SetHeightForWidthFunc` of
  `widget.NewSimpleWidget`: without it the widget has one height for every
  width. The widgets and containers that hold others pass the question on, so
  wrapped text is right in the first frame inside a card, an accordion, tabs, a
  split, a scroller, a pop-up, a sheet or a dialog too, and in a rich text's
  table.
* **A row gives a picture the width its height asks for**
  ([#2161](https://github.com/belluikit/bellui/issues/2161)). An image that keeps
  its shape (`ImageFillContain`) and has no size set, or a box of
  `layout.NewAspectStackLayout`, used to get its smallest width in a row, whatever the row's height. Horizontal
  boxes, flex rows, the sides of a border and horizontal scrollers now make it as
  wide as its height calls for, as far as nothing beside it gets too little room.
  A custom object, renderer or layout can ask for a width too, with the new
  `core.WidthForHeighter` and `core.WidthForHeightLayout`. To keep the old width,
  put the object in a `container.NewCenter`, or give the image a size with `SetMinSize`.
* **An object can be told when it joins or leaves a window**
  ([#2154](https://github.com/belluikit/bellui/issues/2154)). Implement
  `core.Attacher` or `core.Detacher`. Neither is called for a move within a
  window, or for an object that is only hidden.
* **A web app can put widgets in elements of an ordinary page**
  ([#2129](https://github.com/belluikit/bellui/issues/2129)). `web.Mount`, in
  the new package `driver/web`, shows a widget in an element the page already
  has, any number of them. The page sets the width and the widget its height.
  Each has its own focus and pop-ups, is see-through, and is light or dark as
  the page is there. The page keeps its fields, its Tab order and its
  scrolling. An app that fills the page works as before.
* **Menus and dialogs of a widget in a web page can be larger than the widget**
  ([#2129](https://github.com/belluikit/bellui/issues/2129)). They open over
  the page, and a dialog dims and covers all of the page in view. Sheets,
  drawers, toasts and snackbars use the page in view too. Scrolling the page or
  pressing elsewhere on it closes a menu. With `-tags gl` they are still cut
  off at the widget's edge.
* **A widget in a web page frees its graphics memory while the page has taken its
  element out** ([#2129](https://github.com/belluikit/bellui/issues/2129)). It
  keeps its state, and is drawn again when the element is put back. `Unmount`
  frees the rest, and usually happens by itself some time after the page and the
  app have let go of the element. With `-tags gl` the graphics memory stays in
  use until then.
* **`bellui.InDirectionOf` runs a layout in the direction an object sits in**
  ([#2127](https://github.com/belluikit/bellui/issues/2127)), for a custom widget
  that lays itself out outside its `Layout` and `Refresh`.
* **Package `test/touch` is a touchscreen for tests**
  ([#2127](https://github.com/belluikit/bellui/issues/2127)). A finger's taps, holds
  and drags go to the widget that would get them on a phone.
* **`BaseWidget.Remeasure`, for a widget whose size changed and whose looks did not**
  ([#2127](https://github.com/belluikit/bellui/issues/2127)). What holds the widget is
  laid out again, and the widget is not redrawn for it.
* **`test.PressKey` presses a key as the drivers handle it**
  ([#2127](https://github.com/belluikit/bellui/issues/2127)): Tab moves the focus,
  Escape closes a pop-up, and any other key goes to the focused widget.
* **Listeners for the events of `tables.DataGrid`**
  ([#2127](https://github.com/belluikit/bellui/issues/2127)), such as
  `AddCellClickedListener` and `AddSelectionChangedListener`. Any number can watch next to
  the one handler, and the function each returns removes it.
* **`bellui.With` makes a widget and sets it up in one expression**
  ([#2126](https://github.com/belluikit/bellui/issues/2126)). It replaces struct
  literals such as `&widget.Button{...}`, and keeps the type of a widget that
  embeds another.
* **`Button.AddTappedListener`, for code that only wants to know of a tap**
  ([#2126](https://github.com/belluikit/bellui/issues/2126)). Any number of
  listeners can be added next to the one handler `SetOnTapped` holds, and the
  function it returns removes the listener.
* **x/tables: `GridOptions.PinnedTopRows` and `PinnedBottomRows` pin rows**
  ([#1737](https://github.com/belluikit/bellui/issues/1737)). The first and the last
  records of the data stay in view, such as a row of totals. Sorting, filtering, grouping
  and paging leave them where they are. v1 ignores both options.

### Changed

* **x/tables: the row being edited stays in view**
  ([#2288](https://github.com/belluikit/bellui/issues/2288)). When a sort, new data or
  scrolling takes it out of view, it is drawn at the top or bottom edge with its editor,
  until the edit ends.
* **The state of a chart timeline and the event of a graph's command stack are
  reached through methods**
  ([#2257](https://github.com/belluikit/bellui/issues/2257)).
  `TimelineState` has `Current()`, `Playing()`, `Total()` and `Config()`, and
  `SetTotal` and `SetConfig` update its controls. `stack.OnChange = f` is
  `stack.SetOnChange(f)`.
* **`x/mmedia` is on v2**, as `github.com/belluikit/bellui/x/mmedia/v2`
  ([#2256](https://github.com/belluikit/bellui/issues/2256)). The events of
  `TransportControls` and `CaptureSelect` are methods, such as `SetOnSeek` and
  `AddSeekListener`.
* **A video player that nobody can see doesn't draw**
  ([#2165](https://github.com/belluikit/bellui/issues/2165)). The sound and the time
  go on. Back on screen it shows the newest frame at once, also when it was paused
  meanwhile.
* **`x/editor` is on v2**, as `github.com/belluikit/bellui/x/editor/v2`
  ([#2255](https://github.com/belluikit/bellui/issues/2255)). `OnCursorChanged` is
  called when the caret moves, at once, and no longer after every refresh.
* **The state and the events of `x/editor` are reached through methods**
  ([#2255](https://github.com/belluikit/bellui/issues/2255)), those of its gutters and decorators too.
  A setter takes effect at once on an editor on screen, so `ApplyGutter` and
  `ApplyDecorators` are gone.
* **The events of a `webview.WebView` are methods**
  ([#2252](https://github.com/belluikit/bellui/issues/2252)): `SetOnMessage`,
  `SetOnLoadChanged` and `SetOnNavigate` in place of the fields. `AddMessageListener`
  and `AddLoadChangedListener` watch without taking the handler.
* **The widgets of `x/charts` and `x/dag` are read and changed through methods**
  ([#2250](https://github.com/belluikit/bellui/issues/2250)), as those of the
  toolkit are. `chart.OnClick = f` is `chart.SetOnClick(f)`, `chart.Events` is
  `chart.Events()`, and `canvas.Zoom` is `canvas.Zoom()` with `canvas.SetZoom(...)`,
  which draws the change with no `Refresh` after it. `docs/MIGRATING-V2.md` lists the
  rest.
* **`Scroll`, `Spacer` and `ColorPickerDialog` are read and changed through methods**
  ([#2249](https://github.com/belluikit/bellui/issues/2249)). They have no exported
  fields any more, and a setter shows its change by itself. `ScrollToOffset` is what sets
  the offset. `docs/MIGRATING-V2.md` shows how to move an app.
* **`Scroll.AddScrollListener` is `AddScrolledListener` now**
  ([#2249](https://github.com/belluikit/bellui/issues/2249)), as the listeners of the
  other widgets are named. Listeners run in the order they were added.
* **Canvas shapes are read and changed through methods**
  ([#2209](https://github.com/belluikit/bellui/issues/2209)). The shapes of package
  `canvas`, such as `Rectangle`, `Text`, `Image`, `Raster` and `Path`, have no exported
  fields any more: a setter shows its change by itself, with no `Refresh` after it, and
  draws nothing for the value the shape has. Building a path does too.
  `docs/MIGRATING-V2.md` shows how to move an app.
* **A `canvas.Image` has one source**
  ([#2209](https://github.com/belluikit/bellui/issues/2209)). `SetFile`, `SetResource`
  and `SetImage` each take the place of the others, and an image without a source shows
  nothing, where it went on showing the last picture.
* **Text entry is read and changed through methods**
  ([#2208](https://github.com/belluikit/bellui/issues/2208)). `Entry`, `NumericEntry`, `DateEntry`, `DateTimeEntry`, `SearchField`,
  `SelectEntry` and `CompletionPopup` have no exported fields any more: a setter shows
  its change by itself, with no `Refresh` after it. `docs/MIGRATING-V2.md` shows how to
  move an app.
* **A validator of the app comes on top of the check a `NumericEntry`, `DateEntry` or
  `DateTimeEntry` has itself** ([#2208](https://github.com/belluikit/bellui/issues/2208)). It used to
  replace it.
* **`Entry.OnCursorChanged` is called when the cursor moved, and not otherwise**
  ([#2208](https://github.com/belluikit/bellui/issues/2208)).
* **Rich text, links and text grids are read and changed through methods**
  ([#2207](https://github.com/belluikit/bellui/issues/2207)). `RichText`, `RichEntry`,
  `Hyperlink` and `TextGrid` have no exported fields any more: `text.Segments` is
  `text.Segments()`, and `text.SetWrapping(bellui.TextWrapWord)` changes it and draws
  it, with no `Refresh`. `Segments()`, `Rows()` and `BreakpointLines()` are copies.
  `RichText.SetScroll` and `RichText.SetVirtualize` work at any time, where the fields
  were read only when the text was first drawn. `docs/MIGRATING-V2.md` shows how to
  move an app.
* **Tabs, splits, inner windows and the other containers are read and changed
  through methods**
  ([#2206](https://github.com/belluikit/bellui/issues/2206)). `AppTabs`, `DocTabs`, `Split`, `Paned`, `InnerWindow`, `MultipleWindows`,
  `Navigation`, `Clip`, `PathClip`, `DirectionScope`, `Opacity`,
  `RepaintBoundary` and `ThemeOverride` have no exported fields any more: a setter
  shows its change by itself, with no `Refresh` after it. The theme a
  `ThemeOverride` gives its content is `ContentTheme()`, as `Theme()` is the theme
  around it. `docs/MIGRATING-V2.md` shows how to move an app.
* **Bars, cards, forms and the small widgets are read and changed through methods**
  ([#2205](https://github.com/belluikit/bellui/issues/2205)). `Accordion`, `AuthButton`, `Badge`, `BottomAppBar`, `ButtonGroup`, `Card`,
  `Carousel`, `FAB`, `FileIcon`, `Form`, `Icon`, `IconButton`, `Interactive`,
  `LoadingIndicator`, `NavigationBar`, `NavigationRail`, `ScrollIndicator`,
  `SplitButton`, `StatusBar`, `StatusBarLabel`, `SwipeArea`, `Toolbar` and
  `TopAppBar` have no exported fields any more: a setter shows its change by
  itself, with no `Refresh` after it. `docs/MIGRATING-V2.md` shows how to move an
  app.
* **`Card.SetSubTitle` is `Card.SetSubtitle`**
  ([#2205](https://github.com/belluikit/bellui/issues/2205)), as `Card.Subtitle` reads it.
* **Pop-ups, menus, toasts and tooltips are read and changed through methods**
  ([#2205](https://github.com/belluikit/bellui/issues/2205)). `ContextMenu`, `Menu`, `PopUp`, `Toast` and `Tooltip` have no exported fields
  any more. `PopUp.SetContent` and `Menu.SetItems` change an open one, and a toast or
  a tooltip that is showing takes its new text. `docs/MIGRATING-V2.md` shows how to
  move an app.
* **A `PopUpMenu` hides when it is dismissed, also with a handler**
  ([#2205](https://github.com/belluikit/bellui/issues/2205)). Setting `OnDismiss` used to replace the hiding.
* **Sheets, drawers, snackbars and FAB menus are widgets, and are shown with `ShowOn`**
  ([#2205](https://github.com/belluikit/bellui/issues/2205)). `BottomSheet`, `SideSheet`,
  `NavigationDrawer`, `Snackbar` and `FABMenu` have no exported fields any more, and
  neither have `ToolbarAction` and `TwoStateToolbarAction`. `Show(canvas)` is now
  `ShowOn(canvas)`, as every widget has a `Show()`. Theirs shows it again on the last
  canvas. A setter changes one that is open. `docs/MIGRATING-V2.md` shows how to move
  an app.
* **Lists, tables, trees and pickers are read and changed through methods**
  ([#2204](https://github.com/belluikit/bellui/issues/2204)). `List`, `GridWrap`,
  `Table`, `Tree`, `TreeView`, `FileTree`, `ListEditor`, `TableEditor`, `DatePicker`,
  `TimePicker`, `DateTimePicker`, `FontPicker` and `ThemeSelector` have no exported
  fields any more: `list.OnSelected = f` is `list.SetOnSelected(f)`, and
  `table.SetShowHeaderRow(true)` shows the headers with no `Refresh`. New data in the
  same functions still needs one. `docs/MIGRATING-V2.md` shows how to move an app.
* **`FontPicker.SetConfig` reports the change**
  ([#2204](https://github.com/belluikit/bellui/issues/2204)), as the setters of the
  other pickers do. `SetConfigSilently` doesn't.
* **The widgets that hold a value are read and changed through methods**
  ([#2203](https://github.com/belluikit/bellui/issues/2203)). `Check`,
  `CheckGroup`, `Chip`, `ChipGroup`, `ProgressBar`, `RadioGroup`, `RangeSlider`,
  `SearchSelect`, `SegmentedButton`, `Select`, `Slider`, `SpinBox`, `Switch` and
  `WheelPicker` have no exported fields any more: `slider.Value` is
  `slider.Value()`, and `slider.SetMax(10)` changes the range and draws it, with no
  `Refresh`. A list such as `Options()` is a copy. Setting the value a widget has
  already reports nothing. `docs/MIGRATING-V2.md` shows how to move an app.
* **`Container`'s layout and clip are reached through methods**
  ([#2203](https://github.com/belluikit/bellui/issues/2203)). The fields `Layout`,
  `ClipToBounds` and `ClipCornerRadius` are now methods of the same names, and
  `SetLayout`, `SetClipToBounds` and `SetClipCornerRadius` change them, lay out
  and repaint. `Hidden` is gone: use `Visible`, `Show` and `Hide`.
* **`bellui.IsOnScreen` is false in a window that can't be seen**
  ([#2165](https://github.com/belluikit/bellui/issues/2165)): one that is
  minimized, except on Wayland, which doesn't tell, an app hidden on macOS or in
  the background on a phone, and a browser tab that isn't shown. In a test it is
  false after `Window.Hide`.
* **`Container.Add`, `Enable` and `Disable` no longer move themselves to the main goroutine**
  ([#2163](https://github.com/belluikit/bellui/issues/2163)). Call them inside
  `bellui.Do`, like every other widget method. `Snackbar.Hide` too.
* **Canvas objects have no locks any more**
  ([#2163](https://github.com/belluikit/bellui/issues/2163)), so `Transform`,
  `SetTransform` and `Image.Aspect` are no longer safe to call from any
  goroutine. `Raster.StreamMu` is gone: call `SetPixels` and `SetYCbCr` inside
  `bellui.Do`.
* **A widget is redrawn once, before the next frame**
  ([#2162](https://github.com/belluikit/bellui/issues/2162)). A setter or a
  `Refresh` marks its widget now, and the widget is brought up to date when the
  next frame starts. Five changes in one handler redraw it once, and 100 `Add`
  calls on a box lay it out once instead of 100 times. A question asked in
  between, such as `MinSize` after `SetText`, still gets the new answer. A widget
  in no window is refreshed at once, as before. What a refresh corrects is
  corrected then too: a `Carousel` with fewer items than before has its current
  item moved back at the frame, not right after `Refresh`. A test that
  looks inside a widget after a change calls `test.Frame` first.
* **Showing, hiding, resizing or transforming a shape draws it**
  ([#2162](https://github.com/belluikit/bellui/issues/2162)). `SetTransform`,
  `Show`, `Hide` and `SetMinSize` of a canvas object ask for a frame now, so they
  need no `Refresh` after them.
* **The answer to `HeightForWidth` is kept**
  ([#2161](https://github.com/belluikit/bellui/issues/2161)). An object is asked
  again only after a refresh of it or of something in it, or when what it holds
  is shown, hidden, added or removed. A custom widget or layout that changes its
  height has to be refreshed, as it had to be to be drawn. A layout's
  `HeightForWidth` can't depend on the size it was last laid out at.
* **A widget keeps its renderer for as long as it is in a window**
  ([#2154](https://github.com/belluikit/bellui/issues/2154)). It was thrown away
  a minute after it was last drawn, and is now destroyed with the first frame
  after the widget left. A widget put back later gets a new one, and a web view
  taken out of its window is closed at once. `bellui.Release` is still useful for
  textures, but renderers no longer need it. In tests, `test.WidgetRenderer` of a
  widget in no window lasts until the next frame of any window:
  `test.TempWidgetRenderer` keeps it.
* **`AppTabs` lists the tab buttons that don't fit, hidden**
  ([#2154](https://github.com/belluikit/bellui/issues/2154)). They were left
  out of the bar, so they had no canvas, theme or direction until there was room
  for them.
* **An object's canvas, theme, direction and visibility are right at once after
  a change** ([#2154](https://github.com/belluikit/bellui/issues/2154)). They
  were worked out while a frame was drawn, so an answer could be a frame late.
  `CanvasForObject` now returns nil on mobile, and in tests, for an object in no
  window, where it used to name the current or last one. Call it from the main
  goroutine only. A `ThemeOverride` applies only when the override itself is in
  the window. `AppTabs` and `DocTabs` list the pages that are not selected, as
  hidden children.
* **The module path is now `github.com/belluikit/bellui/v2`**
  ([#2127](https://github.com/belluikit/bellui/issues/2127)). Imports gain `/v2`:
  `github.com/belluikit/bellui/v2/widget`. A v1 widget can't go in a v2 window, so
  an app moves all its imports at once.
* **`x/charts` is on v2**, as `github.com/belluikit/bellui/x/charts/v2`
  ([#2127](https://github.com/belluikit/bellui/issues/2127)). A chart that is updated
  live no longer keeps a minute of replaced shapes in memory
  ([#2234](https://github.com/belluikit/bellui/issues/2234)).
* **`x/dag` is on v2**, as `github.com/belluikit/bellui/x/dag/v2`
  ([#2127](https://github.com/belluikit/bellui/issues/2127)). A click no longer selects
  an edge hidden in a collapsed group, and `Palette.Rebuild` updates a palette that is
  already on screen.
* **`x/tables` is on v2**, as `github.com/belluikit/bellui/x/tables/v2`
  ([#2127](https://github.com/belluikit/bellui/issues/2127)), and its widgets are read
  and changed through methods. `grid.OnCellClicked = f` is `grid.SetOnCellClicked(f)`,
  and `grid.SelectionMode = m` is `grid.SetSelectionMode(m)`, which draws the change with
  no `Refresh` after it. `docs/MIGRATING-V2.md` lists the rest.
* **A container's children are changed through methods**
  ([#2126](https://github.com/belluikit/bellui/issues/2126)). `Container.Objects`
  was a field that could be written where nothing saw it, so the canvas, theme
  or direction of what was inside could be out of date. Now `Objects()` returns
  a copy, `SetObjects(...)` replaces the children, lays them out and repaints,
  and `bellui.NewContainer(layout, objects...)` replaces the struct literal.
  `container.New` and the other constructors are unchanged.
* **`Button` and `Label` are read and changed through methods**
  ([#2126](https://github.com/belluikit/bellui/issues/2126)). Their fields are
  gone: `label.Text` is `label.Text()`, and `label.SetText(...)` changes it and
  draws it, with no `Refresh` after it. Callbacks work the same way, with
  `OnTapped()` and `SetOnTapped(...)`. `Button.SetText`, `Button.SetIcon` and
  `Label.SetText` no longer move themselves to the main goroutine: call them
  inside `bellui.Do`. `docs/MIGRATING-V2.md` shows how to move an app.
* **`Hidden` of the canvas shapes is reached through methods too**
  ([#2126](https://github.com/belluikit/bellui/issues/2126)). `canvas.Rectangle`,
  `canvas.Text` and the others lose the field, as widgets and containers did:
  use `Visible`, `Show` and `Hide`. A shape hidden by its field told the window
  nothing until something refreshed it.

### Removed

* **The fields of `canvas.Raster` that were for the painters**
  ([#2209](https://github.com/belluikit/bellui/issues/2209)): `StreamPix`, `StreamPixW`,
  `StreamPixH`, `StreamTexW`, `StreamTexH`, `StreamYCbCr`, `StreamMatrix` and
  `StreamFullRange`. `SetPixels` and `SetYCbCr` set the pixels, and `PixelImage`
  returns them.
* **`canvas.GLView` is gone, and the GL-only API with it**
  ([#2145](https://github.com/belluikit/bellui/issues/2145)). It drew only in a
  build with the GL renderer, and nothing in a default one. `NewGLView`,
  `GLContext`, the `GLTexture`, `GLBuffer`, `GLProgram`, `GLShader`,
  `GLFramebuffer`, `GLAttribute` and `GLUniform` types and the `GL_*` constants
  went too. Use `canvas.Scene3D` for 3D content, or a streaming `canvas.Raster`
  for pixels an app makes itself: both draw under every renderer. Nothing
  replaces drawing with custom shaders. The GL renderer (`-tags gl`, and the
  BSDs) stays.

### Fixed

* **Android: a screen reader finds the app again after Back**
  ([#2293](https://github.com/belluikit/bellui/issues/2293)). Back closes an
  app's activity, but its process often lives on. When the app was opened again,
  it looked as before and a screen reader found nothing in it.
* **An open editor in a `DataGrid` stays over its cell when a column group closes or
  opens** ([#2284](https://github.com/belluikit/bellui/issues/2284)). It stayed over
  another column. It closes when the group hides its column.
* **A web view in a window's first content appears again**
  ([#2277](https://github.com/belluikit/bellui/issues/2277)). A `NativeViewHost`
  attached its view before the window was open, which failed for good.
* **A `Select` has its outline from its first drawing**
  ([#2274](https://github.com/belluikit/bellui/issues/2274)). With the default theme it
  had none until something refreshed it.
* **`Canvas.Capture` no longer ends the app on a Pixel 10**
  ([#2271](https://github.com/belluikit/bellui/issues/2271)). Waiting for the GPU
  failed at once on that phone, and the WebGPU library turned the error into a
  crash. A capture that the GPU doesn't finish within 5 seconds now returns nil.
* **Undo in a `DataGrid` changes the cell that was edited**
  ([#2267](https://github.com/belluikit/bellui/issues/2267)). After a sort, a filter or a
  moved column it wrote the old value into the cell that was shown in that place, and so
  did redo. While the edited cell isn't shown, as its row is filtered out or on another
  page, both do nothing and keep the edit until it is shown again.
* **`bellui.Do` and `bellui.DoAndWait` are safe while an app quits**
  ([#2265](https://github.com/belluikit/bellui/issues/2265)). A goroutine that
  called them then could crash an app built with `-race` or `-tags debug`. In any
  desktop build, work that was still waiting when the event loop ended was dropped,
  also that of a `DoAndWait`, which returned as if it had run. That work runs on
  the main goroutine now, and so does the function set with `SetOnStopped`. A later
  call runs on the goroutine that made it, one at a time. On the embedded driver a
  `DoAndWait` made after the last window closed never returned.
* **`x/mmedia`'s transport controls take the height they need**
  ([#2256](https://github.com/belluikit/bellui/issues/2256)). In a `VBox` or a
  `Border` they kept room for two rows in a wide window, and after a window became
  narrow their second row could be cut off.
* **`TransportControls.SetScrubPreview` works on controls that are on screen**
  ([#2256](https://github.com/belluikit/bellui/issues/2256)). It was only looked at
  when they were first drawn.
* **A widget may make new children in its renderer's `Layout`**
  ([#2255](https://github.com/belluikit/bellui/issues/2255)), as the migration guide
  says. When a frame laid the widget out itself, because the size a child asks for had
  changed, a build with `-race` or `-tags debug` panicked, and any other had the new
  children in its object tree a frame late.
* **A code editor stays where the user scrolled it**
  ([#2255](https://github.com/belluikit/bellui/issues/2255)) when semantic tokens or
  folds are published, or its gutter or highlighter is set. It went back to the caret.
* **Lines on a graph canvas follow its zoom**
  ([#2250](https://github.com/belluikit/bellui/issues/2250)). The borders and
  ports of cards kept the width they had until something else redrew them.
* **Edges, notes, and selected cards of `x/dag` are complete when first drawn**
  ([#2250](https://github.com/belluikit/bellui/issues/2250)). Edges and notes
  drew nothing until their first refresh, and a node or group that was selected
  before it was drawn had no resize handles.
* **An app's `OnChange` on a graph's `CommandStack` no longer stops `OnGraphChanged`**
  ([#2250](https://github.com/belluikit/bellui/issues/2250)). The canvas used the
  same field, so the second to set it won.
* **`Scroll.ScrollToOffset` works before the first layout for text that wraps**
  ([#2249](https://github.com/belluikit/bellui/issues/2249)). The offset was cut to the
  height the text has without a width.
* **Refreshing an open `ColorPickerDialog` no longer closes it**
  ([#2249](https://github.com/belluikit/bellui/issues/2249)).
* **A `Scroll` without content no longer panics when it is laid out or refreshed**
  ([#2249](https://github.com/belluikit/bellui/issues/2249)).
* **A test no longer crashes when the app uses `bellui.Do` from a goroutine**
  ([#2248](https://github.com/belluikit/bellui/issues/2248)). The test driver ran
  such a call at once, also while the test was using widgets, which could end in a
  nil pointer or a data race. It now runs when the test calls `Do`, `DoAndWait` or
  `test.Frame`, or fills, resizes or closes a window, and at once while the test
  waits.
* **A finger's first move on a widget in a web page can't hang the app any more**
  ([#2242](https://github.com/belluikit/bellui/issues/2242)).
* **The embedded driver draws what changes between touches and keys**
  ([#2236](https://github.com/belluikit/bellui/issues/2236)). What a long
  press, a coasting scroll or a function given to `bellui.Do` changed showed
  only with the next input, so a clock stood still. The driver now draws when
  something on screen changed, and draws nothing when nothing did. Functions
  that wait together share one frame.
* **Values can be added to a chart of `x/charts` while it is drawn**
  ([#2235](https://github.com/belluikit/bellui/issues/2235)). `AppendData` and
  `AppendCandlestick` may be called from any goroutine, but a chart that was being drawn
  read the same data, a data race.
* **Resetting a chart's zoom shows the data added while it was zoomed in**
  ([#2235](https://github.com/belluikit/bellui/issues/2235)). The axes kept their old
  range until the next value came.
* **`GridAPI.RefreshRow` refreshes one row**
  ([#2235](https://github.com/belluikit/bellui/issues/2235)). It refreshed the whole
  table, which closed an open swipe row and made the detail content of every row anew.
  Its argument is the row's index in the data.
* **What is typed in a `DataGrid` goes to the row it was typed for**
  ([#2235](https://github.com/belluikit/bellui/issues/2235)). When new data moved the row
  of an open editor or of the selected cell, the edit or paste changed the row that had
  taken its place. The editor and the cursor now go along with their row, and an edit
  whose row is filtered out ends without a change.
* **The status bar of a `DataGrid` counts its rows again after a filter or new data**
  ([#2235](https://github.com/belluikit/bellui/issues/2235)).
* **`BindEntry` goes on updating its value after `SetOnChanged`**
  ([#2225](https://github.com/belluikit/bellui/issues/2225)), and unbinding leaves the
  handler of the app in place.
* **An outlined `Entry` looks right from its first drawing**
  ([#2208](https://github.com/belluikit/bellui/issues/2208)). It was filled until
  something refreshed it.
* **Undo and redo check the text of an `Entry` again**
  ([#2208](https://github.com/belluikit/bellui/issues/2208)). The error of the text before stayed.
* **The scroll bar of an `Entry` goes when folding lines makes its text fit**
  ([#2208](https://github.com/belluikit/bellui/issues/2208)), and a text whose wrapping is turned off
  scrolls to its full width.
* **A `CompletionPopup` shows new suggestions also when there are as many as before**
  ([#2208](https://github.com/belluikit/bellui/issues/2208)), and marks the selected one from the start.
* **A `Form` shows the error of an input whose validator was set after the form was
  shown** ([#2208](https://github.com/belluikit/bellui/issues/2208)). It had no line for it.
* **A link's handler is called for a screen reader's press too**
  ([#2207](https://github.com/belluikit/bellui/issues/2207)). It opened the URL and
  ignored `OnTapped`.
* **`RichText` with a row highlighter scrolls and shows its selection**
  ([#2207](https://github.com/belluikit/bellui/issues/2207)). The coloured text took the
  place of both. The background of the highlighted row also follows a new width now,
  and so does coloured text that is centred or at the end.
* **A widget that extends `RichText` is laid out when it is resized**
  ([#2207](https://github.com/belluikit/bellui/issues/2207)). A second set of rows, which
  nothing draws, was laid out in its place, and scrolled in its place with
  `Virtualize`.
* **`TextGrid.SetRow` and `SetRowStyle` show their change**
  ([#2207](https://github.com/belluikit/bellui/issues/2207)), which took a `Refresh`
  before. A grid that scrolls shows its bars when a line grows past the view. The
  cursor and cell methods can also be called before the grid is drawn.
* **`Navigation` keeps its pages when it leaves the window and comes back**
  ([#2206](https://github.com/belluikit/bellui/issues/2206)). It went back to its root, and also lost what was pushed before it was first
  shown.
* **`Split` shows a new half that is set in the same frame as a new offset**
  ([#2206](https://github.com/belluikit/bellui/issues/2206)). Only the offset was applied.
* **`Paned` shares its room out right when a panel needs more than its weight
  gives it**
  ([#2206](https://github.com/belluikit/bellui/issues/2206)). The other panels didn't give up that room, so the last one stuck out until
  a later layout. The weights an app sets also stay as they are now: laying out
  a small window first changed them for good.
* **`MultipleWindows` leaves the handlers of its windows to the app**
  ([#2206](https://github.com/belluikit/bellui/issues/2206)). It replaced `OnDragged`, `OnResized` and `OnTappedBar` with its own.
* **A button or icon that an `InnerWindow` gets after it is shown has its place in
  the title bar at once**
  ([#2206](https://github.com/belluikit/bellui/issues/2206)). On a phone the
  minimize and maximize buttons stayed invisible, and an icon lay over a long
  title, until something else refreshed the window.
* **A `Form` notices when an item is replaced by another**
  ([#2205](https://github.com/belluikit/bellui/issues/2205)). It went by how many there were, so the old one stayed. An item that leaves
  a disabled form or `ButtonGroup` is also enabled again.
* **`Accordion.Remove` and `RemoveIndex` show the change**
  ([#2205](https://github.com/belluikit/bellui/issues/2205)). `Remove` needed a `Refresh` after it.
* **A `ScrollIndicator` shows from the start**
  ([#2205](https://github.com/belluikit/bellui/issues/2205)). It had no color until the scroll moved for the first time.
* **A `NavigationBar` or `NavigationRail` destination without an icon no longer
  crashes**
  ([#2205](https://github.com/belluikit/bellui/issues/2205)).
* **An `IconButton` or `FAB` whose icon is taken away no longer shows the old one**
  ([#2205](https://github.com/belluikit/bellui/issues/2205)), and an `IconButton` that is no longer outlined loses its outline.
* **`AuthButton` runs one sign-in at a time after `CancelAuth`**
  ([#2205](https://github.com/belluikit/bellui/issues/2205)). When the cancelled one ended, the button forgot the one started since, so
  another tap started a third beside it.
* **A menu with an open submenu reports its dismissal once**
  ([#2205](https://github.com/belluikit/bellui/issues/2205)). Its `OnDismiss` handler ran twice.
* **A `Toast` shown a second time goes away again**
  ([#2205](https://github.com/belluikit/bellui/issues/2205)). After a first dismissal neither its timer nor `Dismiss` removed it, and showing
  one that was already there left the first behind.
* **An open `Toast` follows a change of the theme**
  ([#2205](https://github.com/belluikit/bellui/issues/2205)).
* **A `BottomSheet` grows up when its content grows**
  ([#2205](https://github.com/belluikit/bellui/issues/2205)). It ran out of the bottom of the canvas.
* **A `FABMenu` closed by a tap beside it is closed**
  ([#2205](https://github.com/belluikit/bellui/issues/2205)). `IsOpen` still said that it was open,
  and `Toggle` had to be called twice to open it again.
* **A `Snackbar` wraps its message again when the canvas gets narrower**
  ([#2205](https://github.com/belluikit/bellui/issues/2205)). The message kept its width, and ran under
  the action button and out of the snackbar, as on a phone turned upright.
* **Open sheets, drawers, snackbars and FAB menus follow a change of the theme**
  ([#2205](https://github.com/belluikit/bellui/issues/2205)).
* **`PopUp.SetPadded` and `Toast.SetDirection` draw nothing for a value that is set
  already** ([#2205](https://github.com/belluikit/bellui/issues/2205)).
* **`Table`'s scroll bars and scrolling follow its data**
  ([#2204](https://github.com/belluikit/bellui/issues/2204)). They kept the size of the
  data and the cells it had first, also after a `Refresh`.
* **The model bindings leave `OnSelected` to the app**
  ([#2204](https://github.com/belluikit/bellui/issues/2204)). `BindListSelection`,
  `BindListEditing` and `BindTableEditing` took its place. Unbinding a `TableSorter` from
  a table that is shown no longer panics.
* **`TreeView` no longer gives a branch the object made for a leaf**
  ([#2204](https://github.com/belluikit/bellui/issues/2204)), which crashed an app whose
  `CreateNode` makes two kinds. Its `OnLoadMore` is called for branches that were already
  waiting when it was set.
* **`Tree`'s keys walk the nodes it has after a `Refresh`**
  ([#2204](https://github.com/belluikit/bellui/issues/2204)). They could miss new ones
  at the end of the tree.
* **Pickers that came back wrong after they left their window**
  ([#2204](https://github.com/belluikit/bellui/issues/2204)). A `DateTimePicker` on its
  Time page came back empty. A `FontPicker` never got the system's fonts when it left while
  they loaded. Its preview is now wrapped for its real width from the start.
* **`Slider`'s tick marks are where its steps are, and can be switched on later**
  ([#2203](https://github.com/belluikit/bellui/issues/2203)). They were spread evenly
  over the track, which was wrong when the last step isn't at the end, and read once,
  when the slider was first drawn. A value rounded to a step can no longer end up
  past the maximum either.
* **Value widgets that showed an old state after a change**
  ([#2203](https://github.com/belluikit/bellui/issues/2203)). A `CheckGroup` not drawn yet
  kept the wrong boxes checked after `SetOptions`. A `Switch` set back while its thumb
  slid could end with the thumb on the wrong side. An open `SearchSelect` kept its old
  list. A `ProgressBar` whose minimum is its maximum had no valid width.
* **Text in a paragraph or a list takes the text size and colour of the theme override around it**
  ([#2185](https://github.com/belluikit/bellui/issues/2185)). In a `RichText`
  only plain text segments did. Those were also measured at the app's text size
  the first time, until a refresh.
* **An app draws again after the graphics device was lost**, as after a driver
  reset ([#2177](https://github.com/belluikit/bellui/issues/2177)). A web app
  stayed blank, and any app could crash at the start of the next frame.
* **Text wraps again after a change of theme**
  ([#2173](https://github.com/belluikit/bellui/issues/2173)). Wrapped text that
  kept its width kept its old lines when a new theme had another text size or
  font.
* **One object shown or hidden no longer has everything measured again**
  ([#2162](https://github.com/belluikit/bellui/issues/2162)). `Show`, `Hide` and
  `SetMinSize` made every window ask every object for its size. Now only what
  holds the object is asked. That also lays the others out again when the
  container keeps its size, which could leave a gap.
* **A message dialog is as tall as its text**
  ([#2161](https://github.com/belluikit/bellui/issues/2161)). An information,
  error or confirm dialog whose message wraps took its height before the message
  had a width, and could fill the window around two lines of text.
* **`Activity` and `ProgressBarInfinite` go on as the app left them when put back
  in a window** ([#2159](https://github.com/belluikit/bellui/pull/2159)). A running
  `Activity` came back stopped, and a stopped `ProgressBarInfinite` came back
  running, if they had been out of the window for a minute.
* **A tab moved from one tab container to another can be tapped**
  ([#2157](https://github.com/belluikit/bellui/pull/2157)). It kept the button of
  the `AppTabs` or `DocTabs` it came from, which selected nothing in the new
  one.
* **Clearing a window's content lets go of the old screen**
  ([#2154](https://github.com/belluikit/bellui/issues/2154)).
  `SetContent(nil)` kept it in memory. A pop-up menu too tall for its window now
  ends inside it, and a widget made as a literal, such as `&widget.Button{}`,
  and sized before it is set up is no longer drawn at size 0.
* **A web app no longer freezes when the system switches between light and
  dark** ([#2149](https://github.com/belluikit/bellui/issues/2149)). The page
  stopped answering, usually at the second switch. The app now takes the new
  setting on its own main loop, as it does on the other platforms.
* **A web app types characters such as é that have a key of their own**
  ([#2129](https://github.com/belluikit/bellui/issues/2129)). Only ASCII
  characters arrived.
* **A web app built with `-tags gl` no longer crashes when the system switches
  between light and dark**
  ([#2129](https://github.com/belluikit/bellui/issues/2129)).
* **Side sheets, toasts and snackbars stay at their edge when the window changes
  size** ([#2129](https://github.com/belluikit/bellui/issues/2129)). They stayed
  where they had opened.
* **Every option of a `DataGrid` can change while it is on screen**
  ([#2127](https://github.com/belluikit/bellui/issues/2127)). The floating filters, the
  status bar and the pages showed only when they were asked for before the first frame.
* **A `DataGrid` row that has no data yet is blank**
  ([#2127](https://github.com/belluikit/bellui/issues/2127)). It kept the text of the row
  its cells drew before.
* **`Label`'s tooltip for truncated text can be switched on after the label was drawn**
  ([#2126](https://github.com/belluikit/bellui/issues/2126)). It was read once,
  when the label was first drawn.
* **A widget can be hidden before `ExtendBaseWidget`**
  ([#2126](https://github.com/belluikit/bellui/issues/2126)). `Hide` and `Show`
  logged a warning there.
* **The README no longer says widgets are safe to use from any goroutine**
  ([#2118](https://github.com/belluikit/bellui/issues/2118)). Most widget
  methods never were. From a goroutine other than the main one, change or read
  widgets inside `bellui.Do` or `bellui.DoAndWait`. The few methods that move
  themselves to the main goroutine still do, and their documentation says so.

## v1.20.0 — 2026-12-26

This release makes the calendar work from the keyboard and with screen
readers, and makes text cheaper to show the first time. In `DatePicker`, the
arrow keys and screen readers on phones and desktops follow the cursor through
the days and years, and tapping a day on a phone no longer opens the on-screen
keyboard. The font work behind new text is now kept between strings instead of
redone for each one, which saves CPU and memory in counters, clocks, logs and
scrolling lists. A click or tap that waits while the app is busy keeps the place and time
it was made at, on the desktop and on the web. Hardware keyboards on phones get
dead keys and Shift accents on Android, Home and End on Android, and arrow keys
for widgets other than text fields on iOS. With the embedded driver, `Do`,
`DoAndWait` and widget setters work before `Run`, and apps build with the
embedded tags on every host OS. In `x/mmedia`, stopping a paused clip no longer
reports its end. The API changes are additions only (checked with gorelease
against v1.19.0).

### Changed

* **Text shown for the first time costs much less**
  ([#2116](https://github.com/belluikit/bellui/issues/2116)). The work of
  preparing a font for shaping is now kept between strings instead of being
  redone for each one, so counters, clocks, logs and scrolling lists use less
  CPU and memory. In a test window that changed 2,000 labels to new text every
  frame, CPU per frame fell from about 145 ms to 36 ms on an M1.

### Fixed

* **Media player: Stop on a paused clip no longer reports its end**
  ([#2140](https://github.com/belluikit/bellui/issues/2140)). With the clip
  paused a few frames before its end, `Stop` could call `OnEnd` too. An app
  that plays the next track there then did, and a looping player could start
  over.
* **Phones: a screen reader follows Tab onto a button**
  ([#2135](https://github.com/belluikit/bellui/issues/2135)). With a hardware
  keyboard, VoiceOver and TalkBack stayed where they were and said nothing until
  Tab came to a text field, so in a calendar it seemed to skip the month and
  year. Focus from a tap or from code still moves no reader.
* **Apps build with the `tamago`, `noos` and `tinygo` tags on macOS, Linux and
  Windows** ([#2134](https://github.com/belluikit/bellui/pull/2134)). With any
  of the three tags, the `app` package failed to build on every host, because
  platform files and their embedded stand-ins declared the same names. Builds
  without those tags are unchanged. Tests that use `bellui/test` still do not
  compile with `noos` or `tamago`
  ([#2133](https://github.com/belluikit/bellui/issues/2133)).
* **iOS: a hardware keyboard's arrows reach a focused widget that isn't a text
  field** ([#2131](https://github.com/belluikit/bellui/issues/2131)). iOS often
  kept them to move a caret in an empty hidden text field, so in a calendar they
  could move through the days but not through the years. Home, End, Page Up, Page
  Down and the function keys go the same way.
* **Embedded devices: `bellui.Do`, `bellui.DoAndWait` and widget setters work
  before `Run`** ([#2128](https://github.com/belluikit/bellui/issues/2128)).
  With the embedded driver, any of them called before the app's `Run` blocked
  forever, `Label.SetText` and the other setters included. Called from the
  goroutine that set the app up, they now run at once, as on the desktop and
  on phones. Called from another goroutine, `Do` returns at once and
  `DoAndWait` returns once the app is running; both run their function then.
* **Phones: tapping a day in a calendar no longer opens the on-screen keyboard**
  ([#2121](https://github.com/belluikit/bellui/issues/2121)). `DatePicker`
  takes the focus on a tap since #2036, and a phone showed a keyboard for it.
  It now shows none, closes one that is open, and a hardware keyboard's arrows
  still move through the days and years.
* **Phones: TalkBack and VoiceOver follow a calendar's cursor**
  ([#2113](https://github.com/belluikit/bellui/issues/2113)). After a year was
  picked, the screen reader landed on the month and year at the top instead of
  on the day. It now goes to the day, and to the year shown when the year list
  opens. With a hardware keyboard it follows the arrow keys from day to day,
  which it did not do at all. `DataGrid` cells use the same path.
* **Desktop: a click presses what was under the pointer when it was made**
  ([#2112](https://github.com/belluikit/bellui/issues/2112)). A click that
  waited while the app was busy was given the pointer's position at the time
  it was handled, so it could press something else.
* **macOS: Ctrl+Tab leaves a multi-line entry**
  ([#2111](https://github.com/belluikit/bellui/pull/2111)). macOS kept Ctrl+Tab and
  Ctrl+Shift+Tab from the window, so they could not move the focus out of a
  widget that keeps Tab, and an app's own shortcut on them never ran.
* **Web: fast clicks press the widget they were made on**
  ([#2105](https://github.com/belluikit/bellui/issues/2105)). A click that
  waited while the app was busy was given the pointer's position at the time
  it was handled, so quick clicks at different places could all land on the
  last one.
* **Desktop: a busy app no longer splits or joins clicks**
  ([#2081](https://github.com/belluikit/bellui/issues/2081)). Whether two
  clicks, or two taps on a touchscreen, are a double click now goes by when
  they were made, not by when the app got to them.
* **Android: Home and End on a hardware keyboard move the caret**
  ([#2043](https://github.com/belluikit/bellui/issues/2043)). They did
  nothing in a text field. They now go to the start and the end of the line,
  and with Shift they extend the selection.
* **Date picker: the arrow keys and screen readers follow a click**
  ([#2036](https://github.com/belluikit/bellui/issues/2036)). Opened with a
  click, a touch or a screen reader, the year list ignored the arrow keys, and
  VoiceOver on macOS stayed where a day had been. Nor did VoiceOver say a day
  that was clicked. The calendar now takes the keyboard focus when the list
  opens, on the year shown, and when it closes, or a year or a day is picked,
  on the day. Desktop screen readers also follow its cursor from day to day
  instead of staying on the calendar as a whole.
* **Android: dead keys work where the keyboard app leaves the keys to the app**
  ([#2027](https://github.com/belluikit/bellui/issues/2027)), as Gboard does in
  password and number fields and older versions of it do everywhere. The accent
  key typed nothing and the letter after it came bare; `'` then `e` now types
  `é`, and an accent that does not combine is typed before the next character.
* **Android: accents typed with Shift on a hardware keyboard compose again**
  ([#2026](https://github.com/belluikit/bellui/issues/2026)). With an
  International layout, Shift+6 then `o` typed `ˆo` instead of `ô`. Pressing
  Shift told the keyboard app that the caret had jumped to the start of the
  text, so it ended the accent it had begun.

## v1.19.0 — 2026-12-24

This release keeps a tap a tap while the app is busy, lets an app put its own
properties on every analytics event, and lets an app that rebuilds its screen
replace an open sheet or drawer without it sliding in again. On phones, on the
desktop and in the browser, a quick tap or click handled late no longer counts
as a long press. `analytics.SetProps` adds properties such as the app's version
to each event, the tracker's own `session_start` and `session_end` included.
A desktop app can tell when none of its windows can be seen. In `x/tables`, a
saved `GridState` holds the rest of what a user changes. Hiding a side sheet
while it slides in no longer crashes, and what opens while a drawer closes stays
open. With the embedded driver, lists, menus and dialogs open and take touches,
a theme change reaches the open windows, and closing a window closes that
window. The API changes are additions only (checked with gorelease against
v1.18.0).

### Added

* **`BottomSheet`, `SideSheet` and `NavigationDrawer` have `ShowInPlace`**
  ([#2089](https://github.com/belluikit/bellui/issues/2089)). It shows one at
  once where it rests, without the slide or the fade in, so an app that builds
  its screen again can replace an open sheet or drawer without it leaving and
  coming back. `Show` slides in as before.
* **x/tables: a saved `GridState` holds the open tree nodes and detail rows**
  ([#2075](https://github.com/belluikit/bellui/issues/2075)).
  `ExpandedTreeNodes` names the nodes by their ID's text. `ExpandedDetails`
  names the detail rows by the new `MasterDetailConfig.RowID`, so the right
  ones open again when the data changed in between. Without a `RowID` the
  details are left out.
* **x/tables: a saved `GridState` holds the rest of what a user changes**
  ([#2074](https://github.com/belluikit/bellui/issues/2074)). It now says who set each
  column's width (`ColumnState.WidthSetBy`), so a flex column nobody dragged
  goes on flexing after a restore. It also holds the collapsed row groups
  (`CollapsedRowGroups`) and the text typed in the filter popup or the floating
  filter row (`TextFilters`). A filter set with `SetColumnFilter` is a func and
  can't be saved. States saved by earlier versions restore as before.
* **x/tables: a `DataGrid`'s vertical scroll position can be read and set**
  ([#2057](https://github.com/belluikit/bellui/issues/2057)). `GetScrollOffset` and
  `ScrollToOffset` work as they do on a `List`, clamped to the rows there are.
  An offset set before the grid is first laid out is kept and shows once it is.
* **A desktop app can tell when it goes out of sight**
  ([#2054](https://github.com/belluikit/bellui/issues/2054)). The driver's new
  `desktop.AppVisibilityDriver` interface calls a listener when the last of the
  app's windows is minimized or hidden, or the user hides the app on macOS, and
  again when one can be seen. That is the moment to pause work nobody sees. The
  lifecycle's foreground hooks are unchanged: they follow the focus, which an app
  loses each time the user clicks another window. Wayland does not tell an app
  that its window was minimized, so there only `Window.Hide` counts.
* **An app can add its own properties to every analytics event**
  ([#1947](https://github.com/belluikit/bellui/issues/1947)).
  `analytics.SetProps(tracker, props)` takes properties such as the app's
  version and OS, and the tracker adds them to every event it records. That
  includes its own `session_start` and `session_end`, which an app could not
  reach before, so a breakdown by version left sessions out. A property passed
  to `Track` wins over one of the same name. `Identify` is unchanged.

### Fixed

* **A `SideSheet` hidden while it slides in no longer crashes the app**
  ([#2088](https://github.com/belluikit/bellui/issues/2088)). The slide kept
  running and moved a pop-up that was gone. Hiding the sheet, or showing it
  again, now ends the slide.
* **On Wayland, calling `NativeWindow.RunNative` off the main goroutine no longer
  crashes or blocks forever** ([#2086](https://github.com/belluikit/bellui/issues/2086)).
  It asked the compositor for the window's handle while the event loop read from
  the same connection. The handles are now read on the main goroutine; the
  function passed to `RunNative` still runs on the goroutine that called.
* **A dialog opened while a `NavigationDrawer` closes stays open**
  ([#2084](https://github.com/belluikit/bellui/issues/2084)). A dialog, or a
  second drawer, opened while a drawer slid shut disappeared with it, and its
  `OnClosed` never ran. So did one opened by the destination the user tapped,
  with animations on or off. A closing drawer now takes with it only what was
  above it before the tap or the `Hide` that closed it.
* **A `PopUp` shown again while it fades out can be dismissed**
  ([#2084](https://github.com/belluikit/bellui/issues/2084)). It stayed marked
  as closing, so it ignored Escape and taps outside it.
* **In the browser, a tap or a double tap stays one while the app is busy**
  ([#2081](https://github.com/belluikit/bellui/issues/2081)). When the app was
  busy after a press, a quick tap or click could count as a long press, and a
  quick double tap or double click as two single ones. Waiting input is now
  handled first, and the browser's own event times decide. On the desktop and in
  the browser, quick clicks on two different widgets that take double clicks now
  click both; one used to be lost.
* **A double tap on a phone stays a double tap while the app is busy**
  ([#2078](https://github.com/belluikit/bellui/issues/2078)). When the app was
  busy during or between the two taps, they could arrive as two single taps.
  The time between them is now measured by the phone's own clock. Quick taps on
  two different widgets that take double taps now tap both; the second one used
  to be lost.
* **On the desktop, a click or a tap stays one while the app is busy**
  ([#2077](https://github.com/belluikit/bellui/issues/2077)). When the app was
  busy for 300 ms or more after a press, a quick click or touch could count as
  a long press, and the click was lost. A release that is already waiting is
  now handled before a long press is decided. A double click handled late can
  still count as two clicks there.
* **x/tables: rows group by values of any type**
  ([#2074](https://github.com/belluikit/bellui/issues/2074)). Grouping by an `int64`, a date
  or any type other than string, int, float64 and bool put every row in one
  group, and a group keyed by a fraction didn't collapse when tapped. A group's
  key is now the text its header shows, which for a whole `float64` of a
  million or more is `1e+06` rather than `1000000`.
* **x/tables: filter fields show the filter that is on**
  ([#2074](https://github.com/belluikit/bellui/issues/2074)). A floating filter field kept its
  old text when the filter was cleared or set elsewhere, and stayed in place
  when its column moved. The filter popup opened empty over an active filter.
  Text typed in a floating field no longer matches blank cells as `<nil>`.
* **A tap on a phone stays a tap while the app is busy**
  ([#2073](https://github.com/belluikit/bellui/issues/2073)). When the app was
  busy for 300 ms or more between a finger landing and its release being
  handled, the tap could count as a long press, and a button ignored it. How
  long a finger was down is now measured by the phone's own clock, and a
  release that is already waiting is handled before a long press is decided.
* **Taps work on an embedded device that draws slowly**
  ([#2071](https://github.com/belluikit/bellui/issues/2071)). When a frame took
  300 ms or more, the embedded driver counted it as part of the touch, so every
  tap became a long press and buttons did nothing. Time the driver spends
  handling input and drawing no longer counts as holding. A long press on such
  a device takes that much longer.
* **Lists, menus and dialogs work on embedded devices**
  ([#2063](https://github.com/belluikit/bellui/issues/2063)). With the embedded
  driver (tamago, noos, tinygo), tapping a `Select` opened no list, and other
  widgets that ask for their canvas, to open a menu or take the focus, did
  nothing. `Driver.CanvasForObject` now finds the canvas once a frame has drawn
  the object. A touch reaches an open list, menu or dialog, where it used to go
  to the content beneath. `Settings.ShowAnimations` reports false in these
  builds, whose driver runs no animations: a dialog that waited for its fade
  was never drawn and never closed.
* **Closing a window on embedded devices closes that window**
  ([#2061](https://github.com/belluikit/bellui/issues/2061)). With the embedded
  driver (tamago, noos, tinygo), `Window.Close` closed a different window, and
  the first one could not be closed. The window now goes, the one that takes its
  place is drawn at once, and `SetOnClosed` runs. A finger still down on
  the closed window presses nothing in the window behind it. Closing the last
  window ends the app, as on the desktop: `App.Run` returns, so an app that must
  keep running keeps a window open.
* **A theme change reaches the open windows on embedded devices**
  ([#2060](https://github.com/belluikit/bellui/issues/2060)). With the embedded
  driver (tamago, noos, tinygo), changing the theme while the app ran left every
  window in the old colours, sizes and layout until something else refreshed
  it. The windows now take the new theme and the current one is drawn at once,
  as on desktop and mobile. A change of layout direction or language at run
  time is drawn at once too.
* **A bottom sheet with wrapped text is tall enough for its content**
  ([#2055](https://github.com/belluikit/bellui/issues/2055)). A `BottomSheet`
  holding a word-wrapped label was sized as if the text took one line, so its
  last row ended under the gesture bar or the home indicator. The sheet now
  takes its height from the text as it wraps at the sheet's width.
* **A window's content fills the window again after its padding changes**
  ([#2030](https://github.com/belluikit/bellui/issues/2030)). Switching to a
  theme with a different padding, or calling `SetPadded` on an open window,
  left the content at its old size until the window was resized; on iOS and
  Android it kept its old position too. The content is now fitted at once, and
  so are a desktop window's menu bar and a mobile child window's title bar. The
  test driver does the same, but leaves content that a test sized or moved by
  hand where the test put it.

## v1.18.0 — 2026-12-21

This release makes a hardware keyboard and a screen reader on a phone or
tablet work much as they do on the desktop, and adds a list of years and date
limits to the calendars. With a hardware keyboard on iOS or Android, an app's
own shortcuts fire, Escape and the arrow keys work in menus and dialogs, and
typing reaches a field with every Android keyboard app. A text field's edit
menu is now the platform's own on iOS and Android, so the keyboard stays up
while it shows. On iOS, VoiceOver's Edit rotor offers Cut, Copy, Paste and
Select All, its ring follows the line in a scrolling text box, and fields
capitalize the first letter of a sentence. Screen readers on the desktop say
which calendar day or year is selected, pop-ups keep clear of a phone's system
bars, and the built-in strings are translated into every bundled language.
The `bellui` command now bundles Chromium 158 for Linux web views and can give
an iOS app's permission prompts in other languages; see its own changelog.
The API changes are additions only (checked with gorelease against v1.17.1).

### Added

* **Pick a year in the calendars, and set the earliest and latest date**
  ([#1963](https://github.com/belluikit/bellui/issues/1963)). A date decades
  away used to take a page per month. Now the month and year above the days
  is a button that shows a list of years: pick one and the calendar shows the
  same month in that year, 29 February becoming 28 February where it must.
  It works by touch, mouse, keyboard (Space opens the list, the arrows move,
  Enter picks, Escape goes back) and screen reader, which hears whether the
  list is open. Shift with Page Up or Page Down now moves the day a year.
  The list runs from 1900 to 2100 unless the app sets new `Min` and `Max`
  dates on `DatePicker`, `DateTimePicker`, `DateEntry` or `DateTimeEntry`, or
  calls the new `ShowDatePickerWithLimits`. Days outside them are greyed and
  can't be picked, the month buttons stop at them, and a date typed into an
  entry outside them fails validation. A date already selected outside them
  is still shown. An entry with no `Min` or `Max` set still takes any date
  typed into it.

### Changed

* **Date pop-ups are as tall as what they show**
  ([#2008](https://github.com/belluikit/bellui/issues/2008)). The date-and-time
  pop-up's Date tab no longer keeps empty room for the clock, so the pop-up
  grows only when the Time tab is shown. The year list now shows four rows of
  years, so the pop-up shrinks while it is open; its top edge stays where it
  was, so the month and year just tapped don't move. OK and Cancel now sit
  8 dp below the days, the years or the clock, where up to 48 dp of empty
  space used to be. Pickers placed in a layout keep their size and padding,
  apart from 12 dp the calendar reserved under the days and never used.

### Fixed

* **VoiceOver's Edit rotor offers Cut, Copy, Paste and Select All in a text
  field** ([#2046](https://github.com/belluikit/bellui/issues/2046)). On iOS it
  offered only Undo and Redo. Each command now acts as its ⌘ shortcut does, so a
  password field offers no Cut or Copy, and a read-only one no Cut or Paste.
* **Text fields on iOS start a sentence with a capital letter**
  ([#2035](https://github.com/belluikit/bellui/issues/2035)). The keyboard
  never capitalized the first letter in a Bellui field, unlike in a native one
  and unlike Bellui on Android. Single-line and multi-line fields now do.
  Password and number fields still don't.
* **On a phone or tablet, a text field's edit menu no longer hides the keyboard**
  ([#2034](https://github.com/belluikit/bellui/issues/2034)). bellui's own menu
  took the focus from the field. The keyboard went down, nothing could be typed
  until the menu was closed, and the menu covered the text. The menu is now the
  platform's own: on iOS 16 and later, the system edit menu; on Android, the
  floating text toolbar. The keyboard stays up and typing goes on while the menu
  shows, and the platform places the menu beside the selection. Typing, a key,
  or a touch anywhere in the app closes it. This holds for `Entry`, `RichEntry`
  and selectable text. Earlier iOS, and the desktop, keep bellui's menu.
* **The trailing buttons of `DateEntry`, `DateTimeEntry`, `SelectEntry` and
  `SearchField` no longer cover the field's underline**
  ([#2024](https://github.com/belluikit/bellui/issues/2024)). They were tinted
  pill buttons as tall as the field, drawn over the filled style's underline.
  They are now drawn as Material 3 draws a text field's trailing icon, and as
  the password eye already was: an icon with no container, whose hover, focus
  and press layers are a circle around it. They keep what they did before: Tab
  reaches them, Space presses them, a screen reader names them, and they are
  disabled with their field. An entry also lays out any `ActionItem` an app
  supplies above the filled style's underline, at its focused thickness, so
  nothing it draws covers the line; its icon sits 1 px higher with the default
  theme. Outlined entries are unchanged.
* **x/charts: the drilldown breadcrumb names the category you clicked**
  ([#2017](https://github.com/belluikit/bellui/issues/2017)). A click on the
  Q2 bar of a "Revenue" series showed "Root > Revenue"; it now shows
  "Root > Q2", for vertical and horizontal bars and for the other series drawn
  by category. A category without a name still gives the point's own label or
  the series' name.
* **A `BottomSheet`'s content keeps clear of a phone's system bars**
  ([#2016](https://github.com/belluikit/bellui/issues/2016)). The sheet's
  last row sat under the gesture bar or the home indicator. The sheet still
  runs to the bottom edge of the screen, and its content now ends above the
  bar, above an on-screen keyboard, and beside a notch. An open sheet follows
  a rotation and a keyboard that opens or closes. Before, it kept the place it
  opened at.
* **The built-in strings are translated into every bundled language**
  ([#2005](https://github.com/belluikit/bellui/issues/2005)). 25 strings that
  only the English catalog had stayed English in the other 14 languages, among
  them what a screen reader says: "Show password", "Next month", "More
  options", "Expand", "{Text}, selected", and the "space", "tab" and "new
  line" read out while moving the caret. They are now in all 15 catalogs, as
  are the `LSelect` example messages `items_shared` and `profile_updated`,
  which were only in English and German. A test now fails when a message of
  the English catalog is missing from another.
* **Pop-ups keep clear of a phone's system bars**
  ([#2003](https://github.com/belluikit/bellui/issues/2003)). A pop-up that
  did not fit below where it was opened moved up only as far as the bottom of
  the window, which on a phone is behind the gesture bar or the home indicator:
  the `DateTimeEntry` picker drew its Cancel button across the home handle on
  Android. A pop-up is now kept inside the canvas's interactive area, clear of
  the status bar, the gesture bar and an on-screen keyboard, and moves when
  that area changes. A standard `NavigationDrawer` and a `BottomSheet` still
  run to the screen edge, and now slide in from beyond it as they were meant
  to: the old layout pulled an end-side drawer and a sheet straight to their
  resting place.
* **A date entry reports the date and time that was picked, every time**
  ([#2000](https://github.com/belluikit/bellui/issues/2000)). `DateEntry`
  and `DateTimeEntry` called `OnChanged` with the clock time picked but in
  UTC, so 4:06 PM picked in Pacific time arrived as 4:06 PM UTC, eight hours
  off. They now report the value in the zone of the date already selected, or
  in the app's local zone. Pressing OK in the pop-up sometimes did not call
  `OnChanged` at all; it now does whenever the value changed. `SetDate` and
  `SetDateTime` now report a changed value as other setters do; the new
  `SetDateSilently` and `SetDateTimeSilently` set one without a report.
* **A calendar given more room than it needs is centred**
  ([#1998](https://github.com/belluikit/bellui/issues/1998)). A
  `DatePicker` or `DateTimePicker` in a layout that made it wider, such as a
  `VBox`, stretched its card across the width but left the days against one
  side, with an empty band beside them. The card now keeps the picker's own
  size, centred across the width and at the top, and the days, the header and
  the year list sit inside it. The days are not stretched. A picker at or
  below its own size looks as it did.
* **A pop-up no longer closes on a tap inside it**
  ([#1996](https://github.com/belluikit/bellui/issues/1996)). A tap on part
  of a pop-up that isn't a control, such as its padding or the weekday row of
  the date entry's calendar, could close it as if the tap were outside, and
  the date being chosen was lost. That happened whenever the pop-up was drawn
  somewhere other than the position and size its app asked for: when the app
  never resized it, when it was moved to fit inside the window, and when a
  modal pop-up that closes on an outside tap was centred. A tap now counts as
  outside only when it is outside the pop-up as drawn.
* **Screen readers on macOS, Linux and Windows say which calendar day, year,
  filter chip and drawer destination is selected**
  ([#1993](https://github.com/belluikit/bellui/issues/1993)). The desktop
  bridges reported selection only for list, tree and table items (and, on
  Windows, for nodes with a select action), so a selected button stayed
  silent: the calendar's day and year, a selected filter `Chip`, and on macOS
  and Linux the `NavigationDrawer`'s current destination. A node of any role
  that reports `core.StateSelected` is now reported as selected, as on
  Android and iOS. A node of such a role that is not selected reports no
  selection state, so ordinary buttons do not become selectable.
* **A key during an input method's composition no longer copies the
  unfinished word into an `Entry`**
  ([#1977](https://github.com/belluikit/bellui/issues/1977)). An arrow, Home,
  Return or another key that reached an `Entry` while a word was composed put
  the unfinished word into `Text` and called `OnChanged`; the commit then added
  the finished word next to it. While a word is composed, keys other than
  Escape now go to the input method, as they already did in `RichEntry`.
  Escape still cancels the composition.
* **A hardware keyboard types into a text field on Android with every
  keyboard app** ([#1974](https://github.com/belluikit/bellui/issues/1974)).
  Letters, Space and Backspace from a USB or Bluetooth keyboard were lost when
  the on-screen keyboard app left hardware keys to the app, as older Gboard
  versions do. bellui now learns this per keyboard app: while a field has the
  focus, a key that comes back raw is held for 200 ms, and if the keyboard app
  writes nothing for it, the key is typed and that keyboard app's keys are no
  longer held. So the first key after launch with such a keyboard app is up to
  200 ms late, and later ones are not. With a keyboard app that writes the
  keys itself, such as current Gboard, nothing changes, nothing is typed
  twice, and its autocorrect still works. The arrow keys now also reach bellui
  when no keyboard app takes them. A dead key on the raw path still types
  nothing ([#2027](https://github.com/belluikit/bellui/issues/2027)).
* **Digits reach password and number fields on Android**
  ([#1974](https://github.com/belluikit/bellui/issues/1974)). Every digit
  that came as a key was dropped, on the premise that Gboard also sends it as
  text, which it doesn't. So digits from a hardware keyboard in a password or
  number field were lost, and so were those from Gboard's own number pad.
  They are now typed once, as letters are.
* **VoiceOver and TalkBack read a table cell's or list row's text when it
  is touched** ([#1965](https://github.com/belluikit/bellui/issues/1965)).
  A cell of a `Table`, a row of a `List` or `Tree` and an item of a
  `GridWrap` had no name of their own, so on iOS touching one read only
  "selected". On iOS and Android they now take the text inside them, and
  that text is no longer a separate stop, so swiping reads each text once.
  A button, checkbox or field inside a cell is still reached on its own.
  Desktop screen readers are unchanged.
* **TalkBack selects a table cell that is touched and double-tapped**
  ([#1957](https://github.com/belluikit/bellui/issues/1957)). On Android,
  touching a cell with TalkBack picked the text inside it, so a double-tap
  selected nothing. Touch now picks the topmost element at the point that can
  be pressed, adjusted or typed into, as on iOS, so the cell is picked, and a
  button or checkbox inside a cell, or a button inside a field, still wins.
* **Screen readers name the buttons inside date, select and search
  fields** ([#1956](https://github.com/belluikit/bellui/issues/1956)). The
  calendar button of `DateEntry` and `DateTimeEntry`, the drop-down button of
  `SelectEntry` and the clear button of `SearchField` showed only an icon and
  had no name, so a screen reader said just "button". They are now "Choose
  date", "Choose date and time", "Show options" and "Clear search", in every
  bundled language.
* **A multi-line password draws its own dots on each line**
  ([#1950](https://github.com/belluikit/bellui/issues/1950)). Each line of an
  `Entry` with `Password` and `MultiLine` drew one dot for every character of
  the whole text, so `"ab\ncde"` showed six dots on both lines. Each line, and
  each wrapped part of one, now shows one dot per character of its own, and the
  caret sits after the last dot.
* **Escape and the arrow keys work in an open menu or dialog on a phone or
  tablet** ([#1935](https://github.com/belluikit/bellui/issues/1935)). With a
  hardware keyboard, keys went past an open pop-up menu to the app, and on
  iOS they went nowhere at all when no text field had the focus. Now Escape
  closes the innermost menu, pop-up or dialog, the arrow keys move through a
  menu and Return picks the item, on iOS and Android. The item the arrows
  reach is highlighted; an item a tap opened stays unhighlighted, as before.
  Android's Back closes a menu, as Escape does. On iOS, Escape and then Tab
  now leaves a multi-line `Entry`, and an input method that is composing
  keeps its Escape. Also fixed on iOS: every arrow key typed a "U". The menu
  still takes no focus, so no on-screen keyboard comes up for it.
* **An app's own keyboard shortcuts work from a hardware keyboard on a phone
  or tablet** ([#1933](https://github.com/belluikit/bellui/issues/1933)). A
  shortcut registered with `Canvas.AddShortcut` or on a widget, such as Ctrl+K
  as a `desktop.CustomShortcut`, never fired on mobile; only undo, redo, cut,
  copy, paste and select all did. A key pressed with Ctrl, Alt or Cmd now
  becomes a `desktop.CustomShortcut`, as on the desktop. It goes to the
  focused widget, or to the canvas when nothing that takes shortcuts has the
  focus. On iOS this now holds inside a text field too, where UIKit used to
  keep every Cmd and Ctrl key. UIKit still handles the keys it edits with,
  Cmd+A/C/V/X, undo, and anything an input method is composing. One
  consequence: Ctrl+A in a field on iOS now selects all, as on Android. Shift
  with an arrow still selects, and Ctrl+Tab still leaves a widget that keeps
  Tab. Meta+K never reaches an Android app
  ([#2031](https://github.com/belluikit/bellui/issues/2031)).
* **x/charts: bars stay inside the plot whatever range their axis shows**
  ([#1932](https://github.com/belluikit/bellui/issues/1932)). A bar is drawn
  from zero, and on a value axis that starts above zero, such as one from 100
  to 300, it ran down past the plot over the category labels and the legend.
  Bars and pictorial bars are now cut at the plot's top and bottom, as they
  already were at its sides: such a bar starts at the bottom of the plot, and
  a value below the axis's minimum draws nothing. The part below the plot no
  longer catches clicks either. The toolbox's bar button also works out the
  axes again: the bars it makes from lines start at zero, where it used to
  keep the lines' range.
* **x/charts: one mouse click on a point with the tooltip up drills, or
  reaches the app**
  ([#1931](https://github.com/belluikit/bellui/issues/1931)). Hovering a point
  opens its tooltip, and the click that followed only pinned it: a drilldown
  took three clicks, and `OnClick` and the data point event were not called at
  all. Now a click on a point of a chart with a drilldown drills and closes the
  tooltip, and `OnClick` and the data point event fire on every click on a
  point, including the one that pins or unpins the tooltip. A chart with
  neither still pins its tooltip on a click, and so does a drilldown chart on a
  point its `DataProvider` has no level for.
* **`FontPicker` keeps its style buttons and its config straight**
  ([#1916](https://github.com/belluikit/bellui/issues/1916)). A disabled picker
  no longer gets working Bold and Italic buttons when the system fonts finish
  loading or `SetConfig` is called, and `Enable` no longer turns them on for a
  family that has no bold or italic file. `SetFamilies` no longer calls
  `OnChanged` or adds the family to the recent fonts. Bold and Italic now stay
  in `Config` when the family has no file for them, through the font load,
  `SetConfig` and the user's pick of a family: the button is only disabled, and
  the style is back once a family that has it is picked.
* **VoiceOver's ring stays on the line in a scrolling text box**
  ([#592](https://github.com/belluikit/bellui/issues/592)). On iOS, moving
  line by line past the top or bottom of a multi-line `Entry` no longer leaves
  the ring shrunk, between two lines, or past the box's border: once the box
  scrolls the line in, VoiceOver is told to ask for its ring again. The ring
  also no longer surrounds only the last few characters of a line far from the
  caret.

## v1.17.1 — 2026-12-14

This release fixes a security problem in web builds and several bugs in
text input, most of them on the web. Password fields in a web build now tell
the phone's keyboard that their text is secret. On the web, a word being
typed stays in its field when another field is tapped, a tap in iPhone Safari
keeps the keyboard up, and Copy, Cut and Paste no longer stop an app served
over plain http. Shift+Cmd+Z now redoes, the arrow keys and Return work in a
`SearchSelect`'s open list, and Space no longer types a space into the field
it opens. On Android, Go's memory goes back to the system when Android asks.
There are no API changes (checked with gorelease against v1.17.0).

### Security

* **Password fields in a web build use a password input.** Every field typed
  into the page's one hidden text input, so a phone's keyboard took a password
  for ordinary text: it suggested words, and could learn it. A password field
  now gets an input of its own that is a password one. A saved password the
  user picks above the keyboard fills the field, and the page keeps no copy of
  the text.

### Fixed

* **Shift+Cmd+Z redoes in text fields**
  ([#1985](https://github.com/belluikit/bellui/issues/1985)). On a Mac, in a
  native app or a web build, only Cmd+Y and the field's menu redid. Shift+Ctrl+Z
  now redoes on Windows, Linux and Android too, next to Ctrl+Y.
* **Copy, Cut and Paste no longer stop a web app served over plain http**
  ([#1983](https://github.com/belluikit/bellui/issues/1983)). Browsers give
  such a page no clipboard, and the app ended there. Copy and Cut now work on
  it, and Paste reports that the browser doesn't allow it.
* **On Android, Go's memory goes back to the system when Android asks**
  ([#1980](https://github.com/belluikit/bellui/issues/1980)). The activity's
  `onTrimMemory` now runs the same cleanup as `onLowMemory`: a collection and
  `debug.FreeOSMemory`, once the app is on the cached list or a running app is
  short of memory. Recent Android sends only `onTrimMemory`, so before this a
  backgrounded app kept Go's garbage until it was killed.
* **In a web build, a word being typed stays in its field when another field
  is tapped** ([#1976](https://github.com/belluikit/bellui/issues/1976)). On
  Android, and with Chinese or Japanese input on a desktop, the keyboard went on
  with the word in the next field, or it was lost. The word now goes into the
  field it was typed in, and the next field starts a new one.
* **In iPhone Safari, a tap on a text field keeps the keyboard up**
  ([#1970](https://github.com/belluikit/bellui/issues/1970)). In a web build the
  field took the focus and lost it again at once, because Safari follows a tap
  with mouse events that the app took for a second press.
* **The arrow keys and Return work in a `SearchSelect`'s open list**
  ([#1968](https://github.com/belluikit/bellui/issues/1968)). Up and Down move
  a highlight through the options while you type in the search box, and Return
  chooses the highlighted one. It starts on the current value, or on the first
  match once you search. Before, the keys did nothing until Tab moved the focus
  into the list, and Return didn't choose there either.
* **Space no longer types a space into the field it opens**
  ([#1924](https://github.com/belluikit/bellui/issues/1924)). Pressing Space on
  a button or a list row that opens a dialog and focuses its text field left a
  space in the field, on every platform with a keyboard. The Space is now
  dropped until the key is released. A letter that moves the focus to a field is
  still typed there, so an app can start a search on any letter.
* **On phones, a key that leaves nothing focused no longer crashes the app**
  ([#1924](https://github.com/belluikit/bellui/issues/1924)). With a hardware
  keyboard, a letter key whose handler took the focus away stopped the app.

## v1.17.0 — 2026-12-13

This release fixes two security problems and makes text fields work better
on phones and tablets, above all with a hardware keyboard or a screen
reader. Password fields on iPhone and iPad now get Apple's secure
keyboard, and a crafted piece of HTML no longer takes very long to parse.
Editing shortcuts and Tab work from a hardware keyboard on iOS, and Tab
leaves a field on Android tablets again. `ReadOnly` now holds on every
text input, and focusing a read-only one opens no on-screen keyboard. Two
crashes on iOS are fixed, one when a menu opens in an app built with
screen-reader support and one while typing with VoiceOver on. VoiceOver
now also reads the text as the arrow keys move through it, and can touch a
button inside a field. Apps use less video memory, most of all on Android.
The API changes are additions only: `ReadOnly` on `RichEntry` and
`SearchSelect`, focus and screen-reader methods on those two, and
`GridAPI.ExportCSVWithOptions` and `GridAPI.ExportTSVWithOptions` in
x/tables (checked with gorelease against v1.16.0 for the toolkit and each
x/ module).

The changes most likely to be noticed: a password shown with the eye button
hides again when the field is left, and `SearchSelect` is now a Tab stop. On
Android, the Enter key in a multi-line password field is now Done. Build
apps with Go 1.27.5 or 1.26.12 or later: one of the problems below is in Go
itself.

### Security

* **Password fields on iPhone and iPad use the secure keyboard.** They used the
  normal one, so a third-party keyboard stayed active and Apple's offered
  suggestions. On iOS and Android, a password field also keeps the password
  keyboard while its password is shown. So does a multi-line one; on Android
  its Enter key is now Done, which adds a line break and closes the keyboard.
* **Parsing a crafted piece of HTML no longer takes quadratic time**
  ([#1937](https://github.com/belluikit/bellui/issues/1937)). `golang.org/x/net`
  goes from v0.57.0 to v0.64.0 in every module, for GO-2026-6860: HTML with many
  short text runs separated by ignored end tags took time growing with the
  square of its length. Bellui parses HTML in `NewRichTextFromHTML`,
  `RichText.ParseHTML` and `RichText.AppendHTML`, and in the HTML inside
  Markdown. `golang.org/x/sys` (v0.50.0) and `golang.org/x/text` (v0.44.0)
  move with it.
* **Build apps with Go 1.27.5 or 1.26.12 or later.** GO-2026-7051: converting
  a long Unicode hostname to ASCII had no length limit, so one URL could stall
  a request for seconds. That copy is inside Go's own `net/http`, so updating
  x/net does not fix it, only the Go an app is built with. Bellui's minimum Go
  version is unchanged.

### Added

* **x/tables: a grid can export CSV and TSV with its formulas kept**
  ([#1913](https://github.com/belluikit/bellui/issues/1913)). The exports put
  a `'` before text that a spreadsheet app would run as a formula, and the
  option that turns this off, `KeepFormulas`, could not be reached from a
  grid: an app had to list the columns and adapt the rows itself.
  `GridAPI.ExportCSVWithOptions` and `GridAPI.ExportTSVWithOptions` now take
  it, and follow the grid's filter, sort, and hidden or moved columns.
  `ExportCSV` and `ExportTSV` still escape.
* **`ReadOnly` on RichEntry and SearchSelect**
  ([#1274](https://github.com/belluikit/bellui/issues/1274)). As on `Entry`,
  the user can't change the content and the widget keeps its normal look. A
  read-only `RichEntry` can still be focused, selected and copied; a read-only
  `SearchSelect` doesn't open its list. `SetSegments` and `SetSelected` still
  set the value.

### Changed

* **A password shown with the eye button hides again when you leave the field** ([#1952](https://github.com/belluikit/bellui/issues/1952)).
  It also hides when you switch to another window and when the app goes to the
  background. Opening the field's menu to copy or paste leaves it shown. Two
  password fields can no longer both show their password at once. A field whose
  `Password` the app itself sets to false isn't affected.
* **A hidden phone app gives GPU memory back**
  ([#1949](https://github.com/belluikit/bellui/issues/1949)). With the WebGPU
  painter, an app that left the screen kept its full-screen textures, and on
  Android its screen buffers. It now frees them, and makes them again for the
  first frame when it's shown. Loaded images and drawn text are kept.
* **Text takes 12 MB less video memory in every app**
  ([#1946](https://github.com/belluikit/bellui/issues/1946)). The WebGPU
  painter kept drawn letters in a 16 MB texture and used one of its four
  channels. It now stores that one alone, in 4 MB. Text looks the same.

### Fixed

* **The calendar's month buttons no longer get stuck or skip a month**
  ([#1964](https://github.com/belluikit/bellui/issues/1964)). With the calendar on
  the 29th, 30th or 31st, "Previous month" from 31 March stayed on March, and
  "Next month" from 31 January went to March. Both now go exactly one month, and
  so do Page Up and Page Down, which land on the last day of a shorter month. This
  covers `DatePicker`, `DateTimePicker`, `DateEntry`, `DateTimeEntry` and
  `ShowDatePicker`.
* **iOS: VoiceOver can touch a button inside a field** ([#1954](https://github.com/belluikit/bellui/issues/1954)).
  Touching the eye of a password field, or the calendar button of a date field,
  selected the field. The button could only be reached by swiping to it.
* **Android apps hold much less GPU memory**
  ([#1945](https://github.com/belluikit/bellui/pull/1945)). The WebGPU painter
  let wgpu reserve memory in blocks of 64 MB and more; on Android it now asks
  for blocks of 8 MB. On a Pixel 10 Pro XL, DaySong's GPU memory went from
  216 MB to 69 MB when it opens, and to 78 MB with a menu open. Other platforms
  are unchanged.
* **Undo no longer takes back more than the last thing typed**
  ([#1943](https://github.com/belluikit/bellui/issues/1943)). In `Entry` and
  `RichEntry`, letters typed after leaving a field and coming back, after a
  paste or after an undo were joined to the text before them, so one undo removed
  both. Each is now a step of its own. A word typed in one go is still one step.
* **VoiceOver on iOS now reads the text as the arrow keys move through it**
  ([#1940](https://github.com/belluikit/bellui/issues/1940)). With a hardware
  keyboard, moving the caret in a text field was silent. VoiceOver now says the
  character or word the caret passes, the line Up and Down go to, and what
  Shift with an arrow key selects. A password field says only bullets.
* **Typing on iOS with VoiceOver on no longer crashes the app**
  ([#1938](https://github.com/belluikit/bellui/issues/1938)). After VoiceOver
  moved the caret, Bellui could keep that caret for a text that had since become
  shorter, for example in another field or after typing over a selection. The
  next key then edited past the end of the text.
* **An iPhone or iPad app built with `-tags accessibility` no longer crashes
  when a menu opens** ([#1929](https://github.com/belluikit/bellui/issues/1929)).
  Since v1.16.0 the app could crash when the elements on screen changed, with
  VoiceOver on or off. The code that tells VoiceOver what is on screen kept
  reading the previous list after UIKit had freed it.
* **Tab on a hardware keyboard leaves a text field on Android tablets**
  ([#1928](https://github.com/belluikit/bellui/issues/1928)). With recent
  versions of Gboard, Tab and Shift+Tab did nothing in an `Entry` or a
  `RichEntry`, and typed no tab in a multi-line `Entry`. They now do what they
  do on the desktop, and so does the Tab key some on-screen keyboards have.
  Ctrl+Tab in a single-line field and Shift+Tab in a multi-line one no longer
  type a tab on phones and tablets.
* **Editing shortcuts and Tab work from a hardware keyboard on iOS**
  ([#1927](https://github.com/belluikit/bellui/issues/1927)). On an iPad or
  iPhone, Cmd+A, C, X, V, Z and Shift+Cmd+Z did nothing in an `Entry` or a
  `RichEntry`, and Tab did nothing either. They now do what they do on the
  desktop. A read-only field keeps its text.
* **Focusing a read-only text input no longer opens the on-screen keyboard**
  ([#1922](https://github.com/belluikit/bellui/issues/1922)). On phones and
  tablets, and in a mobile browser, it covered half the screen although nothing
  typed on it could change the text. Selecting, copying, a hardware keyboard
  and screen readers work as before.
* **Shift and an arrow key select text in `RichEntry` on phones and tablets**
  ([#1922](https://github.com/belluikit/bellui/issues/1922)). With a hardware
  keyboard attached, only `Entry` did.
* **`SearchSelect` works from the keyboard and with a screen reader**
  ([#1921](https://github.com/belluikit/bellui/issues/1921)). Tab now reaches
  it, Space, Up and Down open its list, and the focus returns to it when the
  list closes. It reports the combo box role, its value, and whether it is
  disabled or read-only. The field also draws its focused, hovered and disabled
  states as `Select` does, and follows a theme change; before, its background
  never changed.
* **A grid's PXF export no longer writes values that cannot be read back**
  ([#1915](https://github.com/belluikit/bellui/issues/1915)). A text cell that is
  not valid UTF-8, or a time outside the years 1 to 9999, was written without an
  error. `GridAPI.ExportPXF` and `export.PXF` now fail and name the row and
  column. A time whose zone offset has seconds, as some zones had before 1972,
  read back up to a minute wrong. It is now written in UTC.
* **Android: an app now follows the "Force RTL layout direction" developer
  option** ([#1912](https://github.com/belluikit/bellui/issues/1912)). Native apps
  mirror while it is on, whatever the language, and a bellui app stayed left to
  right. An app that leaves its direction at `DirectionAuto` now mirrors too, and
  switching the option applies without a restart. `SetLayoutDirection` and
  `DirectionScope` still win.
* **FontPicker no longer calls `OnChanged` when system fonts finish loading**
  ([#1910](https://github.com/belluikit/bellui/issues/1910)). The picker restores
  the configured family without reporting an edit.
* **A read-only text input can no longer be edited through its button, its
  popup or undo** ([#1274](https://github.com/belluikit/bellui/issues/1274)).
  With `ReadOnly` set, the clear button of `SearchField`, the calendar of
  `DateEntry` and `DateTimeEntry`, and the drop-down of `SelectEntry` still
  changed the text. So did Undo, Redo and delete-word on every `Entry`. Cut on
  a read-only `Entry` still copies, and no longer calls `OnChanged`. A disabled
  `Entry` now refuses `Undo` and `Redo` too.

## v1.16.0 — 2026-12-10

This release is mostly about screen readers and touch on phones and
tablets, plus emoji that now come from the system. VoiceOver reads a
border layout's header before its content, closes a text field's menu with
the two-finger scrub, and can extend or shrink a selection. A screen
reader's activation of an x/tables cell now does what a tap does. On iOS a
finger still down keeps its id when touches go missing. Emoji draw with the
platform's own emoji font, which makes apps 4.1 MiB smaller, and Apple's
compressed emoji now draw on iPhone and iPad. The file dialog no longer
freezes on a folder holding a slow or cloud-backed mount. GA4 no longer
receives events twice after a partly failed send. Large text fields type
and take batched edits without copying the whole document, a dialog's
buttons stack when the dialog is too narrow for them, and on macOS the
sign-in master secret no longer shows in the process list while it is
saved. The API changes are additions only: `bellui.ObservableLifecycle`,
`analytics.BatchLimiter`, `ga4.Sink.MaxBatch`, and `DataGrid.ClickCell`,
`DataGrid.ClicksCells` and `render.CellClicker` in x/tables (checked with
gorelease against v1.15.0 for the toolkit and each x/ module).

The changes most likely to be noticed: emoji look different on each
platform, and a Linux system with no emoji font draws none (build with
`-tags bundled_emoji` for the old look). A folder that cannot be read now
shows in the file dialog as a folder. A border layout's reading order
changes on every platform's screen reader. The iOS halves of the VoiceOver
changes are unit-tested but not yet checked on a device (#592).

### Security

* **On macOS, the sign-in master secret no longer shows in the process list
  while it is saved to the Keychain**
  ([#1812](https://github.com/belluikit/bellui/issues/1812)). It was passed to
  the `security` tool as a command-line argument, which any process on the
  machine can read with `ps`. It now goes to `security` on stdin. Where it is
  stored, and how it is read back, are unchanged. Linux already used stdin.

### Added

* **Libraries can follow the app's lifecycle without taking the app's
  handlers** ([#1863](https://github.com/belluikit/bellui/issues/1863)).
  `bellui.ObservableLifecycle`, found by type assertion on
  `App.Lifecycle()`, adds `AddOnStarted`, `AddOnStopped`,
  `AddOnEnteredForeground` and `AddOnExitedForeground`. Each adds a handler
  that runs after the one the matching `SetOn…` setter holds, and returns a
  func that removes it. `analytics.Attach` now uses them, so it no longer
  replaces the app's lifecycle handlers, and an app setting a handler after
  `Attach` no longer drops the tracker's session end and background flush.
  Attaching a tracker again moves it rather than running it twice, and
  `analytics.Close` removes its handlers.
* **Screen readers can adjust a text selection**
  ([#592](https://github.com/belluikit/bellui/issues/592)). While an `Entry`
  has a selection it offers four actions: extend or shrink the selection by
  a character or a word. VoiceOver lists them in its actions rotor, TalkBack
  in its actions menu. The selection handles cannot be reached with a
  screen reader, so a selection could not be changed before. A read-only
  field offers them too; a password field does not. On iOS, VoiceOver's
  double-tap-and-hold in a field being edited now lands at the caret, so it
  selects the word there instead of the word in the middle of the field.

### Changed

* **Chinese and Japanese text costs less memory the first time it draws**
  ([#1876](https://github.com/belluikit/bellui/pull/1876)). On macOS, iOS,
  Linux and Android, system fonts are now read through a read-only memory
  mapping of the font file rather than copied into the app's memory
  (`belluikit/typesetting` v0.5.0). On an iPad the first CJK text adds about
  19 to 21 MB instead of 25 to 26 MB. Windows still copies. A font file
  rewritten in place while the app has it open now crashes the app; system
  fonts never change that way, and installers replace a font file rather than
  rewrite it.
* **The Linux web view's in-memory profile leaves far less behind in the
  temporary directory** ([#1830](https://github.com/belluikit/bellui/issues/1830)).
  With `webview.SetCEFProfileInMemory`, or when the app has no storage root,
  each run made a `bellui-webview-cef-*` directory that was never removed:
  about 3 MB in 170 files. It is now removed when the app stops. Chromium
  keeps writing to it until the process exits, so a run still leaves a small
  directory, 4 to 20 KB in a few files; removing that too is still open.
* **Emoji use the system's emoji font, and apps are 4.1 MiB smaller**
  ([#1806](https://github.com/belluikit/bellui/issues/1806)). On macOS,
  Windows, Linux, iOS and Android, Bellui no longer embeds its own emoji font
  (EmojiOne). Emoji now draw with Apple Color Emoji, Segoe UI Emoji or Noto
  Color Emoji, so they look native and include emoji newer than EmojiOne. They
  also look different on each platform, and a Linux system with no emoji font
  cannot draw them. Build with `-tags bundled_emoji` to keep the old look
  everywhere. WebAssembly still embeds EmojiOne by default, as do test builds
  with the `ci` tag; `no_emoji` still leaves it out there and changes nothing
  elsewhere. A web app built with `no_emoji` can register its own emoji font
  with `RegisterFontFallback` (see `docs/binary-size.md`).

### Fixed

* **Typing and moving the caret in a large text field no longer copy the
  document several times over** ([#1901](https://github.com/belluikit/bellui/issues/1901)).
  Checking whether the caret's row holds right-to-left text converted the
  whole document to characters, several times per keystroke: in a 1 MB
  document a caret move allocated 8 MB and a keystroke 9 MB. Only the row is
  read now: 88 KB and 1.1 MB. A row of right-to-left text typed with
  `Entry.DeferTextSync` on is also recognized as such before the next sync
  point, where it was read from the text not yet synced.
* **A dialog's buttons stack when the dialog is too narrow for them side by
  side** ([#1895](https://github.com/belluikit/bellui/issues/1895)). On a phone,
  a dialog with long button labels drew its buttons past both of its edges.
  They now stack, each the dialog's width, with the confirming button on top,
  as Material 3's dialogs do, in either direction. Where they fit, they stay
  side by side as before. The dialog asks for the row's width throughout, so
  it goes back to a row when its window widens again.
* **x/tables: a screen reader's activation of a `DataGrid` cell now does
  what a tap does** ([#1891](https://github.com/belluikit/bellui/issues/1891)).
  VoiceOver, TalkBack and the desktop screen readers activated a cell
  through its "select" action, which never called `OnCellClicked`. In a
  grid with no selection nothing happened: a play button in a cell could not
  be pressed. When the grid has an `OnCellClicked`, each cell now offers a
  "press" action first, which selects as a tap does and then calls it.
  `DataGrid.ClickCell` does the same from code.
* **The file dialog no longer freezes on a folder that holds a slow mount**
  ([#1889](https://github.com/belluikit/bellui/issues/1889)). Showing a
  folder opened each of its subfolders to check it could be read, before
  the dialog drew. One subfolder whose open waited, such as a cloud-drive
  shortcut or a stalled network mount, froze the dialog and the app with
  it. Subfolders are now told apart by their type alone and are opened
  when entered. A folder that cannot be read is now listed as a folder,
  and entering it fails as before.
* **A `canvas.Image` whose streaming resource opens to no reader no longer
  crashes** ([#1888](https://github.com/belluikit/bellui/issues/1888)). When
  a `StreamingResource`'s `Open` returned neither a reader nor an error, and
  the image also had an `Image` set, `Refresh` panicked with a nil pointer
  dereference. It now draws nothing, as the code always meant to.
* **Snackbars and pop-ups placed against a widget land in the right place
  before its window draws it**
  ([#1880](https://github.com/belluikit/bellui/issues/1880)). On the desktop
  and embedded drivers, `AbsolutePositionForObject`, `AbsolutePositionForPoint`
  and `PositionForAbsolutePoint` answered as if a widget sat at the canvas's
  top-left corner until a frame had drawn it, and a pop-up shown relative to
  such a widget went to the bare offset, often off the top of the window, with
  "Could not locate parent object". Both happened when the widget was put up in
  the same turn as the show, right after `SetContent`. The drivers now look in
  the windows' trees when no frame has drawn the widget yet.
  `CanvasForObject` still answers only for widgets a frame has drawn.
* **Emoji from the system font draw on iPhone and iPad**
  ([#1873](https://github.com/belluikit/bellui/issues/1873)). Apple Color
  Emoji stores its glyphs there in Apple's compressed `emjc` format rather
  than PNG, and they used to draw as nothing — any emoji the bundled font
  lacks, such as 🫠. They now draw in colour, decoded by
  `belluikit/typesetting` v0.4.1. That release also stops the emoji font's
  ligature tables being copied many times over when it loads, so on an iPad
  the first such emoji adds about 5 to 12 MB instead of 18 to 23 MB.
* **Monochrome bitmap fonts draw their byte-aligned glyphs**
  ([#1873](https://github.com/belluikit/bellui/issues/1873)). A glyph stored
  as a black-and-white bitmap with each row padded to a whole byte (EBDT or
  CBDT image format 1) drew as nothing; it now draws in the text colour.
  Glyphs whose rows are not padded already drew.
* **Many edits at once into a large text field no longer cost a copy of the
  document each** ([#1851](https://github.com/belluikit/bellui/issues/1851)).
  `Entry.ApplyEdits` built the whole document again for every edit in the
  batch, and so did undoing or redoing it: 1000 edits into a 2.1 MB document
  took 108 ms and allocated 2.5 GB. A batch now builds the document once, and
  the same 1000 edits take 10 ms and 34 MB. Undo, redo, `OnChanged` and
  `DeferTextSync` behave as before.
* **GA4 no longer receives events twice after a partly failed send**
  ([#1813](https://github.com/belluikit/bellui/issues/1813)). GA4 takes at
  most 25 events per request, so its sink split a larger batch, and when a
  later request failed the tracker queued the whole batch again, including
  the requests that had gone through. A sink can now say how many events it
  takes per request with the new optional `analytics.BatchLimiter`
  (`MaxBatch() int`), and the GA4 sink says 25. The tracker sends such a sink
  the queue in chunks of that size until it is empty or a chunk fails; only
  the failed chunk and the ones after it are kept for the retry. Sinks
  without it still get the whole queue in one `Send`.
* **x/charts: a chart drawn before the app switches to right to left now
  mirrors too** ([#1758](https://github.com/belluikit/bellui/issues/1758)).
  v1.12.0 mirrored a chart's chrome only when the chart was first drawn in a
  right-to-left layout. A chart already on screen when the direction changed
  kept its left-to-right layout while its text flipped: the title under the
  zoom buttons, "50-" on the axis, "% Growth" in the legend. It now redraws
  in the new direction, both ways, whether the app or a `DirectionScope`
  changes. A zoom tap on a chart in a right-to-left scope inside a
  left-to-right app no longer redraws it left to right.
* **Screen readers read a `container.NewBorder` top to bottom**
  ([#592](https://github.com/belluikit/bellui/issues/592)). A border's header
  was read after its content, because `NewBorder` lists the centre objects
  first and the accessibility tree followed that order. With VoiceOver, a
  swipe from the header could not reach the content. A border is now read
  top, leading side, centre, trailing side, bottom, on every platform. What
  is drawn and the container's `Objects` do not change.
* **iOS and Android: a text field partly scrolled out of view no longer
  reports lines outside the part shown**
  ([#592](https://github.com/belluikit/bellui/issues/592)). The rectangles
  the screen reader draws its editing ring from are now cut to the part of
  the field on screen, not only to the field.
* **iOS: VoiceOver's two-finger scrub closes a menu or dialog from any of
  its items** ([#592](https://github.com/belluikit/bellui/issues/592)). A
  text field's Cut/Copy/Paste menu could not be closed with VoiceOver: the
  scrub beeped and the user had to pick an item. It now closes the
  innermost menu, pop-up or dialog, as the Escape key does for pop-ups and
  dialogs, and still beeps when there is nothing to close. When a menu
  opens over the text field, VoiceOver moves to its first item.
* **Touch: a finger still down on iOS keeps its id, and a drag whose
  release was lost ends properly**
  ([#417](https://github.com/belluikit/bellui/issues/417)). When UIKit lost
  some touches' ends and the 11-slot id table filled up, every finger still
  down was given a new id. It then arrived as a touch that had never gone
  down, and could pan or tap. Now, when a finger lands, only the ids of
  touches UIKit no longer holds are cancelled, and a move or end for a touch
  the table does not hold is dropped. A lost touch is also cancelled as soon
  as another finger lands, not only once every finger has lifted, so a drag
  whose release was lost no longer blocks later drags. On every platform, a
  drag dropped because its release was lost now gets its `DragEnd`, so a
  widget that commits on it (a slider's `OnChangeEnded`) is not left
  mid-drag.

## v1.15.0 — 2026-12-08

This release fixes the crashes, races, leaks and hardening gaps from an
outside review of the toolkit. Several could take an app down: refreshing
from several goroutines at once, a preferences file with a mixed-type list,
case-insensitive find in x/editor, and untrusted SVGs and images, which
could also exhaust memory. Others lost data: a storage move that deleted
the source before the copy was committed, a keychain hiccup that signed the
user out, and an xlsx export that hid a failed write. Sign-in follows the
OpenID and JOSE rules more closely, and the Microsoft preset works. Web
views on iOS and macOS no longer keep every script in memory, and on
Windows the WebView2 loader is no longer searched for in the current
directory and `PATH`. The API changes are additions only: the
`hack/sizeprobe` package, and `CSVWithOptions`, `TSVWithOptions` and
`DelimitedOptions` in x/tables (checked with gorelease against v1.14.0 for
the toolkit and each x/ module that changed).

The changes most likely to be noticed: x/tables CSV and TSV exports put a
`'` before a text cell that starts like a formula, so a spreadsheet shows
it as text; `DelimitedOptions{KeepFormulas: true}` turns that off. On
macOS and iOS a page with a custom scheme (`app://…`) now has origin
`"null"`, as on the other platforms, so a bridge policy that named that
origin refuses it. An OIDC issuer must be https outside loopback. And an
image that declares more than 16384×16384 pixels is refused.

### Security

* **webview (Windows): `WebView2Loader.dll` is loaded only from the
  executable's folder**
  ([#1830](https://github.com/belluikit/bellui/issues/1830)). An app that
  ships no loader, which is the documented default, searched the current
  directory and `PATH` for one, so a planted DLL there was loaded into the
  app. The installed runtime is still found through the registry as before.
* **Untrusted SVG and images can no longer crash an app or exhaust its
  memory** ([#1816](https://github.com/belluikit/bellui/issues/1816)). An SVG
  whose viewBox has a negative width or height made Bellui allocate an image
  many times the size asked for, or crash outright; it is now refused with an
  error, as the SVG specification says. An image file that declares more than
  2^28 pixels (16384×16384) is refused before decoding: a 75-byte PNG
  declaring 20000×20000 used to allocate 1.5 GB. Both reach any app that shows
  images it did not ship, such as a file viewer or markdown with
  `AllowRemoteContent` on. A crash while drawing an SVG is also reported as an
  error now, where it used to read as success.
* **Sign-in checks follow the OpenID and JOSE specifications more closely**
  ([#1812](https://github.com/belluikit/bellui/issues/1812)). None of these
  can be exploited with the built-in providers, whose own servers control the
  values involved. Each makes a misconfigured or hostile provider harder to
  abuse.
  - An OIDC issuer and the endpoints its discovery document lists must be
    https; plain http is allowed only on a loopback host.
  - A signing key must suit the token's algorithm: an EC key's curve must
    match it, a key marked for encryption or for another algorithm is not
    used, and RSA keys under 2048 bits are refused. When a key set lists two
    keys under one ID, each is tried.
  - An ID token that names an audience other than the app is refused. With
    more than one audience, its `azp` must name the app. A token is not
    accepted before its `nbf` time.
  - GitHub sign-in sends the code and PKCE verifier in the request body, not
    the URL.
  - Sign in with Apple on the web refuses a plain http `RedirectURI`.
  - The browser opened for sign-in no longer leaves a zombie process behind.
* **Another program can no longer cancel a sign-in in progress**
  ([#1810](https://github.com/belluikit/bellui/issues/1810)). On desktops the
  sign-in redirect comes back to a temporary server on a random local port.
  Any request to that port ended the sign-in, so any local process, or a web
  page that found the port, could cancel it. Only a redirect carrying the
  sign-in's own state counts now, and anything else gets an error page and
  is ignored. A repeated redirect, from reloading the page for example, no
  longer leaves a goroutine and a connection open for the life of the app.

### Added

* **A guide to making apps smaller** ([#1801](https://github.com/belluikit/bellui/issues/1801)).
  [`docs/binary-size.md`](docs/binary-size.md) lists the three build tags that
  remove most of an app's fixed size, `no_emoji`, `no_symbols` and `gl`. For
  each it gives the measured saving and what the app gives up. On macOS arm64
  they take a minimal app from 34.3 MiB to 21.5 MiB.

### Fixed

* **x/charts: a long Y axis name stays inside the chart**
  ([#1836](https://github.com/belluikit/bellui/issues/1836)). A left axis
  name wider than the chart's left margin was drawn past the chart's left
  edge and clipped ("Caption: Before" showed as "ption: Before"). A right
  axis name could run past the right edge the same way. A name that does not
  fit beside its axis now moves inward along its row above the plot. Names
  that fit are drawn where they were.
* **Rendering: fewer per-frame costs, and `Table.ScrollTo` lands on the row
  in very long tables**
  ([#1831](https://github.com/belluikit/bellui/issues/1831)).
  - `Table`: `ScrollTo`, `Select` and the arrow keys found a cell by walking
    every row or column before it. Far down a long table this took
    milliseconds per keypress, and the result drifted from where the row is
    drawn: `ScrollTo` row 999,000 of a million showed rows about 8,000
    earlier. Without custom row or column sizes it is now computed directly.
  - WebGPU: a glyph larger than the 2048 px glyph atlas no longer makes every
    glyph be rasterised again each frame, and a very wide one is no longer
    written past the atlas's edge. Such glyphs take the per-text path.
  - Theme overrides: overriding a large subtree took time quadratic in its
    size (654 ms for 32,000 objects, now 5 ms), and reset the theme caches
    once per widget in it instead of once.
  - Variable fonts: animating `TextStyle.Weight` no longer grows a cache of
    font faces without limit, and `ClearFontCache` now empties it.
  - GL painter (`-tags gl`, and the BSDs): drawing a line, rectangle, image,
    blur or rounded clip no longer allocates per draw.
* **webview: iOS and macOS no longer leak every script, and the bridge
  behaves the same on every platform**
  ([#1830](https://github.com/belluikit/bellui/issues/1830)).
  - iOS and macOS: `Eval`, and so every bridge `Post` and `Call`, kept its
    script's text in memory for the life of the process. On macOS, 40,000
    4 KB scripts grew the process by 214 MiB; now they grow it by 5 MiB.
  - Windows: an `EvalResult` or `Call` whose script has a NUL in it, or whose
    `ExecuteScript` call fails, now reports an error instead of waiting until
    `Destroy`.
  - A Go `Call` for a name the page never registered, such as `toString` or
    `constructor`, now fails with "no page handler" instead of running a
    built-in JavaScript method.
  - macOS and iOS report a page with a custom scheme (`app://…`) as origin
    `"null"`, as Windows, Linux and Android do. A policy that named such an
    origin matched only on macOS and iOS.
  - `Post` and `Call` now document that they reach whatever page the view
    shows, since the `OriginPolicy` checks only what a page sends.
* **`flow.Value.Modify` no longer deadlocks, and `flow.Derived` no longer
  keeps a stale value** ([#1829](https://github.com/belluikit/bellui/issues/1829)).
  A `Modify` function that read the value with `Get` never returned, and a
  panic inside one left the value locked for good. A `Derived` whose inputs
  were set from two goroutines at once could keep the older result until the
  next change. `Derived.Close` may now be called from more than one goroutine.
* **x/tables: CSV export escapes formulas, xlsx export reports write
  failures, and sorting orders every number**
  ([#1828](https://github.com/belluikit/bellui/issues/1828)).
  - CSV and TSV exports put a `'` before a text cell that starts with `=`,
    `+`, `-`, `@`, a tab or a carriage return. A spreadsheet app opening
    the file then shows the cell as text instead of running it as a
    formula. Numbers are never escaped, so `-5` stays `-5`. To write
    text cells unchanged, use `export.CSVWithOptions` or
    `export.TSVWithOptions` with `DelimitedOptions{KeepFormulas: true}`.
  - `export.Excel` returns the error when a write fails while the file is
    being finished. It used to return nil and leave a corrupt .xlsx.
  - The default sort orders `math.MinInt` and other extreme ints
    correctly, sorts every integer type (it used to leave int8–int32 and
    unsigned columns in their original order), and puts NaN first instead
    of leaving the rest of a float column unsorted.
  - Sorting reads each row's sort keys once, not twice per comparison.
* **x/mmedia: data races in the players, the scrub preview and the
  pipeline**
  ([#1827](https://github.com/belluikit/bellui/issues/1827)).
  - `SetLoop` on `MediaPlayer` and `VideoPlayer` no longer races the
    end-of-playback callback.
  - The scrub preview measures its time label on the main goroutine,
    where the label's text is set.
  - `MediaPlayerWithSubtitles` no longer replaces the pipeline's time
    callback, which raced playback already running and stopped the
    player's `WithOnTimeUpdate` callback from firing. The player's own
    callback now feeds the overlay, and the app's keeps running.
  - The pipeline's duration, framerate and video size can be read from
    any goroutine while a capture device is switched. A reader could see
    the width of one source and the height of the other.
* **x/mmedia: a bad subtitle cue no longer drops the rest, and short
  fractions are read correctly**
  ([#1826](https://github.com/belluikit/bellui/issues/1826)).
  - SRT and WebVTT parsing skip a cue that does not parse, or one with a
    line over 64 KiB, and keep the cues after it. Either used to end the
    parse silently with every later cue lost. A failing reader is now
    reported as an error instead of ending the track early.
  - A time's fraction is read as a decimal fraction of a second whatever
    its length: `00:00:01.5` is 1.5 s, not 1.005 s, and `00:00:01,5000`
    is 1.5 s, not 6 s.
* **x/charts: `Chart.Option()` can be read while data is appended**
  ([#1825](https://github.com/belluikit/bellui/issues/1825)). `Option()`
  returned the chart's own series, so reading their data raced with
  `AppendData` or `AppendCandlestick` on another goroutine. It now copies
  the series the chart changes itself (bar, line, scatter, candlestick and
  the map series), with their data. Changing a returned series no longer
  changes the chart until it is passed back to `SetOption`.
* **x/charts: the map tile cache is bounded and retries hung downloads**
  ([#1824](https://github.com/belluikit/bellui/issues/1824)).
  - The cache now holds at most 256 tiles, dropping the least recently
    used. Before, it never dropped a tile, so memory grew with every tile a
    map ever showed.
  - Tile requests time out after 30 seconds. A hung request used to leave
    its tile marked as downloading, so it never loaded.
  - A tile is refused before decoding if its body is over 8 MB or it
    declares more than 2048×2048 pixels.
* **x/editor: typing no longer slows down with document size and anchored ranges**
  ([#1823](https://github.com/belluikit/bellui/issues/1823)).
  - Protected ranges, redactions, folds and semantic tokens now follow an
    edit at the same cost however many there are. On a 50,000-line
    document, one keystroke with 100 of each took 2.1 s and now takes 2.5 ms.
  - `ApplyEdits` no longer walks the whole document for each edit in the
    batch: 1000 edits on that document took 1.9 s and now take 94 ms. The
    rest of that cost is in the text widget (#1851).
  - Completion no longer splits the whole document on each keystroke.
* **x/editor: case-insensitive find no longer crashes or misplaces matches
  around some letters** ([#1822](https://github.com/belluikit/bellui/issues/1822)).
  - A document containing a letter whose lowercase form takes more bytes,
    such as 'Ⱥ', crashed the app when searched.
  - Letters whose lowercase form takes fewer bytes, such as 'İ' and 'ẞ',
    moved the reported matches.
  - Finding many matches on one long line is now linear: a 200 KB line with
    100,000 matches takes 2 ms, down from 2.8 s.
* **app: launch-at-login works from an install path with a space or `%`,
  and the Windows theme watcher can no longer spin**
  ([#1820](https://github.com/belluikit/bellui/issues/1820)).
  - Linux and BSD: the autostart entry quotes the program's path per the
    Desktop Entry spec. A path with a space, a quote or a backslash was
    split or mangled, and a `%` made GNOME refuse the entry.
  - Windows: the dark/light theme watcher ends if the theme key is deleted,
    instead of calling back in a tight loop (measured: about 640,000 calls
    a second). It also stops when the app quits.
  - Windows: the COM server path written for toast activation is quoted,
    so a path with a space can no longer run a program planted where it
    splits.
* **app: notifications are no longer lost on Windows, wasm and Linux, and
  Android no longer leaks a file per notification**
  ([#1819](https://github.com/belluikit/bellui/issues/1819)).
  - Windows: a temp directory with a space in its path no longer loses
    every notification, and two notifications sent at once each run their
    own script. They could share one file, and the first to finish deleted
    the other's.
  - wasm: the first notification after the user grants permission is
    shown. The callback that receives the answer was released before the
    browser called it.
  - Android: the temp PNG written for a notification's icon is removed
    once the notification is posted.
  - Linux and BSD: a notification closed before bellui finished recording
    it no longer leaks its callbacks and temp icon.
* **A preferences file with a mixed-type list no longer crashes the app at
  launch** ([#1818](https://github.com/belluikit/bellui/issues/1818)). Reading
  a legacy JSON preferences store, the app gave each list the type of its
  first item. A list such as `["a", 1]`, from a hand edit or a damaged file,
  then panicked at every launch and on every reload, until the file was
  deleted. Such a list is now dropped with an error logged, and the other
  preferences load as before.
* **storage: moves no longer lose data, copies honour the destination's
  scheme, and binary files are not called text**
  ([#1817](https://github.com/belluikit/bellui/issues/1817)).
  - `GenericMove` deletes the source only after the destination's writer
    has closed without error. It used to delete it first and ignore the
    close, so a destination that commits on close (a content:// stream, a
    buffered writer) could lose the data. `GenericCopy` reports that error
    too, and both close the source reader whatever fails.
  - Copying or moving a `file://` URI to another scheme writes through
    that scheme's repository. It used to write a local file at the
    destination's path and leave the destination empty.
  - `URI.MimeType()` for a file without an extension reads its first 512
    bytes and calls it text only if they are valid UTF-8 with no control
    bytes. For http(s) it uses the server's `Content-Type`. `FileIcon`
    looks the type up once per URI, not on every refresh.
  - `InMemoryRepository` no longer panics on a write to an empty entry.
* **Stopping an animation from another goroutine no longer races its frame**
  ([#1815](https://github.com/belluikit/bellui/issues/1815)). `Animation.Stop`
  is safe off the main goroutine, but the frame read the stopped mark without
  the lock Stop wrote it under, so the race detector reported it and the
  animation could tick once more. An animation shorter than a millisecond
  also ticked `NaN` for one frame; it now ticks its end value.
* **Refreshing from several goroutines at once no longer crashes the paint
  loop** ([#1814](https://github.com/belluikit/bellui/issues/1814)). Refreshes
  wait in a lock-free queue that the paint loop empties. The queue reused its
  list nodes through a shared pool, so a node could be handed back out while
  another refresh was still linking onto it. The list then broke and the next
  paint dereferenced nil. Calling `Refresh` off the main goroutine is still
  logged as a misuse, but it no longer brings the app down.
* **analytics: going to the background no longer freezes the window, and
  `Track` and `Close` are safe under load**
  ([#1813](https://github.com/belluikit/bellui/issues/1813)).
  - The lifecycle hooks no longer send on the main goroutine. On desktop,
    every focus loss with a queued `session_end` sent it there, so a slow
    network froze the window. The hooks now save the spool and leave the
    send to the background worker, which ignores the backoff window for
    it.
  - `Track` and `Identify` keep copies of the `props` and `traits` maps.
    Changing a map after the call raced the worker encoding it, which is
    a fatal concurrent map access. The copy is shallow.
  - `Close` stops the worker even when its command queue is full. The
    stop could be dropped, and the worker went on sending after `Close`.
* **A keychain that fails for a while no longer signs the user out, and an
  empty `machine.key` no longer breaks sign-in**
  ([#1811](https://github.com/belluikit/bellui/issues/1811)). Saved sign-ins
  are encrypted with a secret from the OS keychain, or from a key file when
  there is none. When the keychain failed, in an SSH session with a locked
  macOS Keychain for example, Bellui read the token with the key file
  instead, could not decrypt it, and deleted it. It now tries both, keeps a
  token it cannot read at that moment, and returns an error instead. A
  0-byte `machine.key`, left by a crash while it was being created, made
  every Bellui app of that user fail with "corrupt machine key" until the
  file was deleted by hand; it is now replaced, and the key file is written
  so that it never appears half written.
* **Signing in with the `"microsoft"` preset works**
  ([#1809](https://github.com/belluikit/bellui/issues/1809)). Microsoft's
  multi-tenant endpoint publishes its issuer as a template,
  `https://login.microsoftonline.com/{tenantid}/v2.0`. Bellui compared each
  ID token's issuer with that template itself, so every Microsoft sign-in
  failed with `issuer mismatch`. The template is now filled from the token's
  own `tid` claim, as Microsoft documents. A discovery document's templated
  issuer is also accepted only as the template of the issuer that was asked
  for: any issuer containing `{` used to pass.
* **Less memory for the first character the bundled fonts don't have**
  ([#1804](https://github.com/belluikit/bellui/issues/1804)). The first such
  character made the font index be validated and written again on every
  launch, even when nothing had changed. On macOS, the first 🫠 now raises
  peak memory by 17 MB instead of 48 MB, and the first 中文 by 11 MB instead
  of 42 MB. This comes from `belluikit/typesetting` v0.3.9.

## v1.14.0 — 2026-12-08

This release fixes four security holes, published as GitHub security
advisories. Pages in a web view could reach the JS bridge under an origin
they don't have, on Android, or run as the app itself, on the web. Links in
untrusted rich text could open local files or launch apps. And a web view
that was destroyed and attached again let every navigation through. Phone
sign-in now works with any OIDC provider, Sign in with Apple included on
Android, and can return to an https URL. Charts and data grids can be given
a minimum size, and emoji that the bundled face can't draw come from a
colour font. The only API change is an addition, `auth.OIDCConfig.RedirectURI`
(checked with gorelease against v1.13.0).

The changes most likely to be noticed: an Android app with a web view must
be packaged with this release's `bellui` command, or its web view has no JS
bridge at all (logged). And on the web, `LoadHTML` content now has an opaque
origin, base URL or not, so it no longer reaches the app's storage, and a
bridge policy that trusts only the app's origin refuses it. HTML that has to
run as the app is served and loaded with `LoadURL`.

### Security

* **Android web views: a page can no longer reach the JS bridge under
  another origin** ([GHSA-gc7q-cwxp-c96h](https://github.com/belluikit/bellui/security/advisories/GHSA-gc7q-cwxp-c96h)). A page,
  or an iframe inside one, could send bridge messages claiming any origin, so
  an `OriginPolicy` did not protect `Handle` and `OnMessage` on Android.
  The bridge now runs over a WebView message channel, handed only to the main
  frame and only at the page's own origin, and the origin is taken from the
  page Android loaded, never from the page's word. **Rebuild the app with this
  release's `bellui` command:** an app packaged by an older one gets no
  bridge at all, and logs why, rather than the vulnerable one. The bridge
  needs Android 6 (API 23), the default minimum.
* **On the web, `LoadHTML` content no longer runs as the app**
  ([GHSA-qgm4-6p8q-hx7h](https://github.com/belluikit/bellui/security/advisories/GHSA-qgm4-6p8q-hx7h)). The content took the web
  app's own origin, so it could read the app's page, storage and cookies, and
  the bridge reported its messages as coming from the app's origin. It is now shown in a sandboxed frame with
  an opaque origin (`OriginOpaque`), with or without a base URL; a base URL
  still resolves its relative references. `Eval` and `Call` reach it over
  `postMessage`. HTML that has to run as the app is served and loaded with
  `LoadURL`. Pages from another origin now report their load too: before,
  reading their address threw and the load event was lost.
* **Links in untrusted rich text can no longer open local files or launch
  apps** ([GHSA-j7j4-f4rr-82m6](https://github.com/belluikit/bellui/security/advisories/GHSA-j7j4-f4rr-82m6)). Markdown and HTML
  links with no scheme, `#fragment` links included, are now dropped like
  any other scheme outside `http`, `https` and `mailto`. On the desktop,
  `OpenURL` refuses a URL that starts with `-`, which the system opener
  would have read as an option, and on macOS `open` is passed `--` too.
* **A web view that is destroyed and attached again keeps checking
  navigations** ([GHSA-mx4f-rc9h-xhcg](https://github.com/belluikit/bellui/security/advisories/GHSA-mx4f-rc9h-xhcg)). On macOS,
  iOS and Android, re-attaching left `OnNavigate` unconsulted, so every
  navigation was allowed, and dropped bridge messages and load events. The
  view now gets its callbacks back when it attaches again, and a navigation
  that can't be traced to a live view is refused.

### Added

* **A chart and a data grid can be given a minimum size**
  ([#1796](https://github.com/belluikit/bellui/issues/1796)). In a VBox or an
  HBox, x/charts' `Chart` always got 200×150 and x/tables' `DataGrid` its
  header and three rows, whatever size they were resized to first: the layout
  sizes children from their minimum. `Chart.SetMinSize` and
  `DataGrid.SetMinSize` set it, as `AnimatedGif.SetMinSize` does. An axis
  above 0 replaces the built-in minimum on that axis, smaller or larger; 0
  keeps it. Nothing changes for code that doesn't call them.
* **Phone sign-in can return to an https URL**
  ([#1792](https://github.com/belluikit/bellui/issues/1792)).
  `OIDCConfig.RedirectURI` used to refuse `https` on iOS and Android, so a
  provider or policy that allows only https redirects could not be used.
  It now takes an https URL on a domain associated with the app; the
  browser catches the redirect, so the domain never serves that page.
  - **iOS** (17.4 and later): uses `ASWebAuthenticationSession`'s HTTPS
    callback. Put `webcredentials:<host>` in the app's associated domains in
    `ios/Entitlements.plist`. The domain's `apple-app-site-association` must
    list the app under `webcredentials`.
  - **Android**: uses Chrome's Auth Tab (Chrome 137 and later). The domain's
    `assetlinks.json` must name the app and its signing key. Other browsers,
    and a domain that doesn't verify, give a clear error. Rebuild with this
    release's `bellui` command.
* **Sign in with Apple works on Android**
  ([#1776](https://github.com/belluikit/bellui/issues/1776)).
  `auth.Authenticate` with `"apple"` used to fail on Android, so an account
  made with Sign in with Apple on an iPhone could not be opened there. It now
  opens Apple's sign-in page in a Custom Tab, the way Apple documents for
  platforms without its SDK, and returns the verified ID token and the
  authorization code. `ClientID` is the Services ID. The new
  `OIDCConfig.RedirectURI` is the HTTPS page registered as its return URL.
  That page passes Apple's answer on to the app: host
  `auth/apple_return.html` there, with `APP_URL` set to a URL in the app's
  `url_schemes`. The app's own URL handler never sees that URL. Closing the
  tab gives `auth.ErrCancelled`. As on iOS, the token carries the SHA-256 of
  the nonce. There is no email or name: Apple gives those only by POST to a
  server. Rebuild the app with this release's `bellui` command, which carries
  the Android side.
* **Sign-in on phones works with any OIDC provider**
  ([#1049](https://github.com/belluikit/bellui/issues/1049)). Microsoft, Okta,
  Keycloak and custom providers used to return "no sign-in flow" on iOS and
  Android, because a phone has no loopback listener for the provider to
  redirect to. Set `OIDCConfig.RedirectURI` to a URL in a scheme the app owns,
  such as `com.example.app:/oauth2redirect`, registered with the provider.
  `auth.Authenticate` then runs the PKCE flow in `ASWebAuthenticationSession`
  on iOS, and in a Custom Tab on Android, where the scheme must also be in the
  app's `url_schemes`. The app's own URL handler never sees the redirect.
  Closing the browser gives `auth.ErrCancelled`. An `https` redirect is
  refused for now (#1792). On iOS, `"google"` also takes a `RedirectURI`, and
  still works without one.

### Fixed

* **Measuring text from several goroutines no longer races**
  ([#1808](https://github.com/belluikit/bellui/issues/1808)). Text of one
  style shares one font lookup, which records the fonts it adds as it meets
  new scripts and emoji. That record had no lock, so text measured off the
  main goroutine while other text was measured or drawn could race. Since
  #1803, two goroutines meeting emoji the bundled font lacks could crash
  the app. The lookup is now locked; measuring a line of text costs the same
  within noise.
* **Emoji from a font other than the bundled one draw in colour**
  ([#1803](https://github.com/belluikit/bellui/issues/1803)). Glyphs in the
  COLR colour format drew nothing, so on Windows every emoji that fell through
  to the system's Segoe UI Emoji was blank space, and so was every emoji of a
  COLR font registered with `bellui.RegisterFontFallback`. Both COLR versions
  now draw, with gradients, transforms and blend modes, on every painter. And
  when the bundled emoji face can't draw an emoji (built with `-tags
  no_emoji`, or an emoji newer than it), ⭐ ❤️ and other emoji now come from a
  colour font — a registered one, else the system's — instead of from the
  bundled monochrome symbol fonts. Such emoji look native to the platform.
  Symbols that default to text, such as ❤ without U+FE0F, still draw as text.
* **An emoji from Apple Color Emoji no longer loads the whole font**
  ([#1802](https://github.com/belluikit/bellui/issues/1802)). When an emoji
  isn't in the bundled emoji font (🫠 or 🥱, say) or the app is built with
  `-tags no_emoji`, it comes from the system's emoji font. On macOS and iOS
  that font's 192 MB of glyph images were all read into memory. Glyph images
  are now read when a glyph is drawn, from Apple's format and from the one
  Linux and Android use (Noto Color Emoji: 11 MB to 0.3 MB). On macOS, a
  window drawing 🫠 peaks at 79 MB instead of 267 MB. This comes from
  belluikit/typesetting v0.3.8.
* **On Android, an app re-created for a configuration change no longer
  reports that it stopped and started again**
  ([#1786](https://github.com/belluikit/bellui/issues/1786)). When Android
  destroys the activity and creates a new one in the same process (a font-size
  change, for example), `Lifecycle.SetOnStopped` and then `SetOnStarted` fired
  as if the app had ended and run again. Now neither fires. The app still
  leaves and re-enters the foreground. An app that Back closes and that is
  opened again is a new run, and still gets both.
  A re-created activity also no longer opens the link it was last given, or
  runs the notification action it was last given, a second time.
* **On iOS a WebView sits where it was laid out, also with Display Zoom on**
  ([#1778](https://github.com/belluikit/bellui/issues/1778)). The native web
  view converted its rectangle with the screen's `scale` while the rest of the
  driver uses `nativeScale`. Where the two differ the view came out the wrong
  size and in the wrong place, by their ratio. With Display Zoom on it was too
  big and ran off the screen. On an iPhone mini it was 4% too small and left a
  gap on the right and below. Screens where the two are equal are unchanged.

## v1.13.0 — 2026-12-06

A string or comment written in Arabic or Hebrew now reads right to left in a
code editor, with its punctuation at its own end, while the code around it
stays in place. The toolkit's coloured text runs can take a direction of
their own, and x/editor's highlighters use it. A chart's legend no longer
covers its X axis labels in a tight grid. The `bellui` command's Windows
builds now start on machines without llvm-mingw, and `bellui release`
accepts a `--name` that differs from the module's. The only API change is
an addition, `widget.StyleRun.Direction` (checked with gorelease against
v1.12.0), and x/editor's `StyleRun.Direction` with it.

The change most likely to be noticed: a highlighted Entry row holding
right-to-left text is now drawn where its caret and selection are, so its
tokens can move. Before, each coloured run was drawn after the text before
it.

### Added

* **A coloured run can read in its own direction**
  ([#1760](https://github.com/belluikit/bellui/issues/1760)). `widget.StyleRun`
  has a `Direction`. `TextDirectionFirstStrong` makes the run a bidi isolate
  that takes its direction from its own letters, and `TextDirectionLTR` or
  `TextDirectionRTL` fix it. A string or comment in Arabic or Hebrew then
  reads right to left, with its punctuation at its own end, and the code
  around it stays in place. Consecutive runs with the same `Direction` form one
  isolate, so a string that semantic colouring splits still reads as one.
  A highlighted Entry row with right-to-left text is now also drawn where its
  caret and selection are. Before, each coloured run was drawn after the text
  before it, so a token could sit where the caret placed other text.

### Changed

* **x/tables: options that do nothing now say so**
  ([#1737](https://github.com/belluikit/bellui/issues/1737)).
  `ColumnDef.RowSpan`, `ColumnDef.OpenByDefault`,
  `GridOptions.PinnedTopRows` and `PinnedBottomRows` have always been
  ignored, and the `FilterModel` and `render.DividerLayer` types are used by
  nothing. Their docs described them as working; they now say they are not
  implemented yet, as `ColumnDef.HeaderComponent`'s does. Nothing behaves
  differently. A test now fails when a grid option is added that no code
  reads.

### Fixed

* **x/charts: a chart's legend no longer covers its X axis labels when the
  grid leaves little room below the plot**
  ([#1765](https://github.com/belluikit/bellui/issues/1765)). With a small
  `Grid.Bottom`, 10 in the gallery's "Price (Multi-Pane)" chart, the legend was
  drawn over the first labels, and without a legend the labels ran past the
  chart's bottom edge. The plot now moves up to make room for them, as it
  already did for an axis name. Charts whose `Grid.Bottom` already had room,
  the default 40 included, are unchanged.
* **x/editor: a string or comment written in Arabic or Hebrew reads right to
  left** ([#1760](https://github.com/belluikit/bellui/issues/1760)). The
  Starlark, Go, proto3 and PXF highlighters make each string, and each
  comment's text, a bidi isolate that takes its direction from its own letters
  (`StyleRun.Direction`, new). In `# تحية!` the "!" now ends the Arabic, on its
  left, and in `f("مرحبا ", 2)` the code after the string stays after it. A
  line comment's marker (`#` or `//`) stays on the left, as code, so a comment
  is now two runs: the marker with the blanks after it, then the text.

## v1.12.0 — 2026-12-05

Right to left, three more components now read the way they should. The date
picker mirrors, and the time picker's text stays inside it. A code editor keeps
its code left to right. A chart mirrors its title, legend and buttons and keeps
its plot as it is. x/tables also gains tap feedback on DataGrid rows. The only
API changes are two additions to x/tables, `GridOptions.HideTapFeedback` and
`DataGrid.RowHovered` (checked with gorelease against v1.11.1).

The change most likely to be noticed: in a right-to-left app, the date
picker's grid now runs from the right, and a chart's title and buttons swap
sides.

### Added

* **x/tables: a DataGrid whose rows take taps shows it**
  ([#1763](https://github.com/belluikit/bellui/issues/1763)). While
  `OnCellClicked` is set, a press on a row shows the pressed state across the
  whole row, as a list row does, and on the desktop the row under the mouse
  shows the hover state layer and the cursor over it is the pointer. A drag,
  a scroll, a hold or the pointer leaving ends the press with nothing left;
  group headers, the header and a disabled grid show none. The new
  `GridOptions.HideTapFeedback` turns all of it off, for a grid where only
  some cells act, such as an icon column that plays or deletes. A grid
  without `OnCellClicked` looks as before.

### Fixed

* **The date picker mirrors in a right-to-left app; the pickers' text stays
  inside them** ([#1762](https://github.com/belluikit/bellui/pull/1762)). Right
  to left, the date picker's month label ran out of the picker under an
  arrow that pointed the wrong way, and the time picker's "Select time" title
  ran off its edge with the colon over the hour. The date picker is now its
  left-to-right layout mirrored: the week runs from the right, the
  previous-month button is on the right and the Left arrow key moves to the
  next day. The time and the clock dial read the same in either direction.
* **x/editor: code reads left to right in a right-to-left app**
  ([#1760](https://github.com/belluikit/bellui/issues/1760)). The editor laid
  its code out right to left: lines right-aligned, the line numbers moved to
  the right, brackets drew mirrored (`greet(name)` as `greet)name(`) and a
  line's tokens reordered. The code area (gutter, text and decorations) is
  now always left to right, scroll bar at its right edge included; the find
  bar keeps the app's direction. Strings and comments written in a
  right-to-left language don't yet take their own direction.
* **x/charts: a chart mirrors its chrome in a right-to-left app and keeps its
  plot** ([#1758](https://github.com/belluikit/bellui/issues/1758)). Right to
  left, a chart was half mirrored: its title slid under the zoom buttons and
  toolbox, the right axis's labels moved to the chart's edge, negative numbers
  read "50-" and a drilldown breadcrumb's arrows pointed backwards. Now, as AG
  Charts and amCharts do, the title, breadcrumb, legend, zoom buttons, toolbox
  and tooltip are their left-to-right layout mirrored, and they respond to
  taps where they are drawn. Each label reads in its own letters' direction,
  so "Growth %" stays "Growth %". The plot, the axes and their labels keep
  their left-to-right layout, and numbers read "-50".

## v1.11.1 — 2026-12-05

A patch release for x/tables: the DataGrid's popups and the Sparkline's tooltip
follow a direction scope around them, completing what v1.11.0 started for the
toolkit's own overlays. The toolkit itself is unchanged from v1.11.0; the other
`x/*` modules and the `bellui` command are re-released at v1.11.1 to keep one
version across the repository. No API changes (checked with gorelease against
v1.11.0).

The release check for this version was CI and the fresh-consumer smoke checks
only, not the macOS probe: the probe exercises the toolkit, which did not
change, and does not open x/tables.

### Fixed

* **x/tables: the grid's popups follow a direction scope around the grid**
  ([#1744](https://github.com/belluikit/bellui/issues/1744)). The DataGrid's
  column filter popup, header context menu and row swipe menu, and the
  Sparkline's value tooltip, laid out in the app's direction even inside a
  `container.DirectionScope`, and a scope given `TextDirectionFirstStrong`
  didn't reach their text. They now take the grid's (or the sparkline's)
  directions through `widget.InheritDirection`. The deprecated
  `tables.ShowTooltip` takes a canvas, not an opener, and is unchanged.

## v1.11.0 — 2026-12-05

Overlays take a direction. A popup, dialog, sheet, toast or picker is shown on
the canvas, outside any `DirectionScope` around the widget that opened it, so a
scope never reached it. Each can now be given a direction, and
`widget.InheritDirection` lets any popup take its opener's. In a right-to-left
app a dialog's title now sits inside the dialog. A short information dialog no
longer breaks its message inside a word, and the font picker's words are
translated. The API additions are all backwards-compatible (checked with
gorelease against v1.10.0).

The change most likely to be noticed: in a right-to-left app, a dialog's title
moves from outside the dialog's left edge to inside its right edge, and the
dialog's icon moves to the top-left corner.

The x/ modules and the `bellui` command carry the version. The release check
for this version was the macOS probe only, not the hand check on each platform.

### Added

* **The sheets, file dialog, toasts and pickers take a direction the app
  gives them** ([#1746](https://github.com/belluikit/bellui/issues/1746)).
  They're shown on a canvas, outside any `container.DirectionScope` around
  the widget that opens them, so a scope never reached them and they always
  followed the window. Like the dialogs and `NavigationDrawer` (#1744), each
  now takes what a scope takes: `DirectionLTR`, `DirectionRTL`, or
  `TextDirectionFirstStrong` to make its text take its direction from its
  letters. `BottomSheet` and `SideSheet` have a `Direction` field.
  `FileDialog` and `Toast` have `SetDirection`; a toast's reaches the toast
  `ShowToast` already showed. `ShowDatePicker`, `ShowTimePicker`,
  `ShowAutoTimePicker`, `ShowDateTimePicker`, `ShowAutoDateTimePicker` and
  `ShowFontPickerPopup` each have a `…WithDirection` variant.
  `FileDialog.SetDirection` reaches only the dialog Bellui draws: the
  platform's own picker, used by default where there is one, follows the
  system.
* **Popups, dialogs and the navigation drawer can follow a text or layout
  direction** ([#1744](https://github.com/belluikit/bellui/issues/1744)).
  A `container.DirectionScope` reached a widget's popups only when the widget
  was one of Bellui's own. `widget.InheritDirection(pop, opener)` now lets any
  popup take the directions its opener sits in, including one opened from
  another module or an app. A dialog and a navigation drawer are shown with
  no opener, so no scope reached them, nor a dialog's title. Dialogs now have
  `SetDirection(dir)` (every one but `FileDialog`), and `NavigationDrawer`
  has a `Direction` field. Both take what `NewDirectionScope` takes:
  `DirectionLTR` or `DirectionRTL` lay the content out in that direction, and
  `bellui.TextDirectionFirstStrong` makes its text take its direction from
  its letters. An Arabic dialog title in an English app then reads right to
  left. The default, `DirectionAuto`, changes nothing.

### Fixed

* **The font picker speaks the app's language**
  ([#1750](https://github.com/belluikit/bellui/issues/1750)).
  `ShowFontPickerPopup` and `FontPicker` showed English whatever the locale.
  The OK and Cancel buttons, the nine weight names, the family placeholder
  and the "Loading fonts..." placeholder now come from the translation
  catalog, as the other pickers' words do. The preview sample follows the
  language too, so it shows whether the chosen font covers that language's
  letters: the bundled catalogs each carry a sentence in their own script.
  The B, I and U toggles keep their letters, and a screen reader now names
  them Bold, Italic and Underline, translated, where it used to read "B".
  All fifteen bundled catalogs carry the new keys (`font_picker.*`).
* **An information dialog no longer breaks a short message inside a word**
  ([#1745](https://github.com/belluikit/bellui/issues/1745)). A dialog made
  by `NewInformation`, `NewError` or `NewConfirm` opens as wide as its
  message needs, but it left room for the pop-up's padding when, by default,
  a wider window frame sits around it. The message got 8 less than it needed,
  so "Content" showed as "Conte" over "nt". It now gets the room it needs,
  and a message too long for the window still wraps between words.
* **A SearchSelect's list follows a direction scope around it**
  ([#1744](https://github.com/belluikit/bellui/issues/1744)). A Select's
  popup took the direction of a `container.DirectionScope` around it, but a
  SearchSelect's didn't: its search field and list laid out in the app's
  direction, and a scope given `TextDirectionFirstStrong` didn't reach their
  text. Both now follow the scope. Also, a popup's content now has its
  scope's direction as soon as the popup is shown. Before, code that asked
  for the direction before the next frame got the app's.
* **A dialog's title stays inside the dialog in a right-to-left app**
  ([#1744](https://github.com/belluikit/bellui/issues/1744)). The title
  label was never given a width, and a title aligned to its leading edge was
  drawn from the label's left edge leftwards: in a right-to-left app, every
  dialog's title sat outside the dialog, to its left. The title now spans the
  top of the dialog and starts at its right edge, and the dialog's icon moves
  to the top-left corner. Left to right, nothing moves.
* **Text re-aligns when a first-strong direction reaches it after it was
  laid out** ([#1744](https://github.com/belluikit/bellui/issues/1744)).
  A text whose rows were already built kept the direction they were built
  in until its content or width changed, so an Arabic dialog title stayed at
  the left after the dialog was given `TextDirectionFirstStrong`, on mobile
  in every case. It now takes the direction in effect when it is refreshed.

## v1.10.0 — 2026-12-05

Bidi text, and quieter phones. Mixed-direction text is drawn in the Unicode
bidi visual order on every text path, and a paragraph can take its direction
from its own letters (`TextDirectionFirstStrong`), in a Label's style or, for
the text any widget draws, through a `DirectionScope`, where each widget's text
moves to its edge or stays beside its control by its role. Android draws Hindi,
Arabic, Thai and every other script from the phone's own fonts, and bold text
in a fallback font is bold. A still screen on a phone or tablet no longer wakes
the app 60 times a second, and a paused media player no longer wakes it 190
times a second, on any platform. x/mmedia can correct for a Bluetooth headset
that does not report its own delay, and an x/tables grid's saved state now
restores its column order and page, and a column the user moved keeps its place
when the columns re-resolve. The API additions are all backwards-compatible
(checked with gorelease against v1.9.0).

Among the changes, these are the most likely to be noticed:
- A line that mixes right-to-left text with Latin words, digits or
  punctuation is drawn in a different order than before, and carets and
  selection follow it. In a right-to-left UI the punctuation at the ends of
  Latin text moves: `"Hello world!"` draws as `!Hello world`.
- On a phone or tablet, a change made from another goroutine without
  `bellui.Do`, which the rules already forbid, can wait up to a second to be
  drawn.
- An x/tables grid keeps the order the user moved its columns to through
  `ResolveColumns` and column-group toggles. An app that re-resolved to put
  the columns back in `ColumnDefs` order no longer resets them that way.

The x/ modules and the `bellui` command carry the version. The release check
for this version was the macOS probe only, not the hand check on each platform.

### Added

* **In a first-strong `DirectionScope`, text that heads its own row moves to
  the edge its direction gives, and a label beside a control stays beside it**
  ([#1735](https://github.com/belluikit/bellui/issues/1735)). In an English
  UI, an Arabic Card title or subtitle, TopAppBar title, InnerWindow title,
  Select value or menu item sits at the right edge. An Arabic Check or Radio
  label, or an Accordion header, stays next to its box, circle or chevron.
  Before, it depended on how each widget sized its text: a Check's label went
  to the far edge, away from its box, and a TopAppBar's title stayed on the
  left.
* **The text inside any widget can take its direction from its letters**
  ([#1733](https://github.com/belluikit/bellui/issues/1733)).
  `container.NewDirectionScope(obj, bellui.TextDirectionFirstStrong)` leaves
  the layout as it is, and makes the text drawn inside, whose own direction
  is automatic, take its direction from its first strong letter, as
  `TextStyle.Direction` does for a Label. That reaches the text a Button, a
  Chip, a Card, a Checkbox, a Select, a tab or a navigation bar draws itself,
  which their TextStyle doesn't. An Arabic label in an English UI then reads
  right to left, and one aligned to its leading edge sits at the trailing
  edge. A layout scope inside keeps it, and so does a popup a widget inside
  opens. Before, a scope given `TextDirectionFirstStrong` did nothing.
* **Text can take its direction from its own letters.** `TextStyle.Direction:
  bellui.TextDirectionFirstStrong` lays a paragraph out in the direction of its
  first strong letter (UAX #9 rules P2 and P3), and its leading and trailing
  alignment follow that direction. So an Arabic lyric in an English UI sits at
  the right edge with its punctuation on the left. Text with no letter follows
  the UI. A Label, Entry or RichText resolves each paragraph on its own;
  `TextDirectionAuto` still follows the UI. The value is a text direction only:
  `SetLayoutDirection` takes it as Auto, and a `DirectionScope` given it
  applies it to the text inside (#1733). (#1721)
* **x/mmedia: `SetExtraOutputDelay` corrects for a Bluetooth headset that
  does not report its own delay**
  ([#1718](https://github.com/belluikit/bellui/issues/1718)). Such a headset
  leaves its delay out of what the platform reports, so the heard position,
  and the video picture paced on it, ran ahead of the sound: by 437 ms,
  filmed, with one headset on an Android phone. Nothing on the device can
  measure it, so the app sets it from a user's sync setting, and the
  position, the picture and `OutputDelay` all take it into account. It is
  one process-wide value, clamped to ±1 s, and marked `Experimental:` while
  its shape settles. The `CurrentTime` docs now say what a headset can
  leave out.

### Fixed

* **Bold text in a fallback script is bold.** Text in a script the theme's
  fonts don't cover is drawn from a fallback font, and that font was always
  the regular one: bold or italic text drew regular.
  * A system font is now asked for with the text's weight and style, and the
    system's bold face is used where there is one.
  * Fonts registered with `RegisterFontFallback` are matched as CSS matches
    fonts. The first registered family that has the character is used, and
    of its faces the one whose width, style and weight, as the font file
    declares them, best fit the text. Register a script's bold face too, and
    bold text uses it.
  * A variable font, as Android ships for most scripts, is drawn at the
    weight asked for.

  (#1741)
* **Android draws every script from the phone's own fonts.** Text in a script
  that bellui ships no font for — Hindi, Arabic, Bengali, Thai and the rest —
  drew as boxes on Android, although the phone has a font for each. The lookup
  for a system font never named the character's script, so the font index
  returned an arbitrary font: on a Pixel 9a, the clock font. It names the
  script now. On macOS, characters no installed font has still draw bellui's
  own missing-glyph box rather than the system's LastResort placeholder.
  (#1740)
* **A DataGrid column the user moved no longer jumps back when the columns
  re-resolve** ([#1738](https://github.com/belluikit/bellui/issues/1738)).
  `ResolveColumns` and expanding or collapsing a column group rebuilt the
  order from `ColumnDefs`, undoing a header drag, `MoveColumn` or an order
  `SetGridState` restored. The grid now keeps its order, a collapsed group's
  columns included. If the app lists the columns in `ColumnDefs` in a new
  order, that order replaces the grid's: the latest move wins. A column the
  grid hasn't had goes right after the column before it in `ColumnDefs`.
* **Text inside a `DirectionScope` no longer takes its direction from the same
  text drawn outside it** ([#1733](https://github.com/belluikit/bellui/issues/1733)).
  The GL painter's text textures and the WebGPU painter's shaped text were
  cached by the text and its style, so a label drawn in an RTL scope after the
  same label outside one reused the left-to-right drawing: an Arabic "مرحبا!"
  kept its "!" on the wrong side. The caches now key on the direction scopes
  in effect too.
* **x/tables: a saved grid state restores its column order and page, and
  `GridOptions.HideSeparators` works**
  ([#1732](https://github.com/belluikit/bellui/issues/1732)).
  `GridAPI.SetGridState` puts the columns back in the order `GetGridState`
  saved, as the README promised. A column the state doesn't name keeps its
  place among the others. The state also saves and restores the page; a
  saved page past the last shows the last. `HideSeparators` hides the lines
  between the header's columns and the one under the header. The body has
  never drawn lines between cells. All three were ignored before.
  `ColumnDef.HeaderComponent` is still ignored, and its doc now says so.
* **A still screen on a phone or tablet no longer wakes the app 60 times a
  second** ([#1713](https://github.com/belluikit/bellui/issues/1713)). The
  mobile driver asked for a paint every 1/60 s whether or not anything had
  changed, which cost a paused player on a Moto g power 5G about 2 points of
  a core. It now ticks at the frame rate only while something needs a frame
  (a change, an object shown, an animation, a surface to set up) and once a
  second otherwise, as the desktop driver has since #473. An app hidden in
  the background ticks once a second too. A change made from another
  goroutine without `bellui.Do`, which the rules already forbid, can now wait
  up to a second for its frame.
* **An animation started just as the last one ended no longer stays
  still** ([#1713](https://github.com/belluikit/bellui/issues/1713)). The
  animation runner marked itself idle under a second lock after the frame
  that ended its last animation, so a start in between was queued on a
  runner about to be idle, and a driver that ticks only while animations
  run never ticked it. The runner also read whether it was running without
  its lock, which the race detector caught.
* **A paused media player no longer wakes the app 190 times a second**
  ([#1712](https://github.com/belluikit/bellui/issues/1712)). Paused, the
  decoder and the display each looked at the state every 10 ms. They now wait
  until Play, Stop or a seek wakes them. On an Android phone with a paused song
  on screen, those wakeups were about half the app's CPU.
* **x/charts: a channel drawing's fill has straight edges**
  ([#1711](https://github.com/belluikit/bellui/issues/1711)). The band
  between a channel's two lines was a row of 2-pixel rectangles, so its
  sloped edges were stepped, and a channel 600 pixels wide drew 300 of them.
  It is now one filled shape, cut to the plot as before.
* **x/mmedia: a video without sound starts at its first frame on a slow
  decoder** ([#1709](https://github.com/belluikit/bellui/issues/1709)). The
  clock started when Play did, or when a seek landed, while the display
  waited for a queue of frames first. At 2 ms or more a frame, the first
  frames were late by the time they were shown and were skipped, so playback
  began at frame 1 or later. The clock now moves back to the first frame,
  never to before a seek's target. With sound, the sound still drives the
  clock and the picture catches up with it.
* **RichText segments that interleave in bidi order are drawn in place.** When
  one segment's text was split by a neighbour's in the visual order (`"abc שלום"`
  followed by `" עולם def"`, or in a right-to-left UI `"Hello "` followed by
  `"world!"`), the row fell back to drawing its segments side by side. Its words
  came out in the wrong order and lost the gap between them, and carets missed
  the glyphs. Such a segment is now drawn as one text per bidi level run, each
  where the row's layout puts it. (#1444)
* **Mixed-direction text is drawn in bidi visual order.** A line holding
  right-to-left text and Latin words, digits or punctuation drew its runs in
  stored order: `"ليلى Haddad"` in a right-to-left Entry came out as
  `Haddadليلى`, and the `!` ending an Arabic sentence landed on the right.
  Every text path (Label, Entry, RichText, `canvas.Text`, `StyledText`) now
  orders runs by the Unicode Bidirectional Algorithm's rule L2, and carets,
  hit-testing and selection follow the same order, tabs included. Text whose
  base direction is right-to-left now also moves the neutral characters at the
  ends of Latin text, as UAX #9 does: in a right-to-left UI `"Hello world!"`
  draws as `!Hello world`. (#341)

## v1.9.0 — 2026-12-02

Network media and sized dialogs. x/mmedia plays and seeks files from web
servers that ignore requests for part of a file, which failed or went on from
the wrong place before, and an app can set how far ahead a network file is
fetched. A dialog or pop-up can ask for a share of the screen with a cap.
x/charts series follow a category Y axis, and bars of different-length series
are the same width. The API additions are all backwards-compatible (checked
with gorelease against v1.8.0).

Among the changes, these are the most likely to be noticed:
- From a server that ignores `Range`, an Ogg Opus file, an MPEG-TS and a
  fragmented MP4 whose index does not say its length have no duration, so no
  seek bar. An MP4 with its index at the end is downloaded whole before it
  plays, twice through FFmpeg's own http, and there is no scrub preview.
- Opening an http(s) URL through FFmpeg makes one request more, which the
  first seek used to make.
- A dialog with no title is shorter: its blank title row is gone.
- A SwipeArea card being swiped is drawn above the rest of the window.

The x/ modules and the `bellui` command carry the version. The release check
for this version was the macOS probe only, not the hand check on each platform,
plus an Android check of x/mmedia's seeks on a phone.

### Added

* **A dialog or pop-up can take a share of the screen, with a cap**
  ([#1697](https://github.com/belluikit/bellui/issues/1697)). `SetSizeShare`
  asks for a fraction of the window's usable area on either axis (inside the
  system bars and above an on-screen keyboard), and `SetMaxSize` caps the size
  in dp, so a dialog can be "90% of the width, at most 560". Both are on
  `widget.PopUp` and on dialogs. Over its parent window, a dialog works the
  share out again when the window changes size or rotates. A window-hosted
  dialog works it out once, when it shows. In a windowed dialog, the user's own
  resize or maximise takes over from both. With neither set, sizes are as before.
* **x/mmedia: how much of a network file is fetched ahead can be set**
  ([#1679](https://github.com/belluikit/bellui/issues/1679)). `WithNetworkBuffer`
  takes how much to fetch before playback, how far ahead while it plays, and the
  most in bytes. `SetNetworkBuffer` changes it during playback, so an app can
  fetch less on a metered network. It reads an http or https file through Go on
  every platform. HLS and streams with no length stay with FFmpeg, and nothing
  changes without the option.
* **x/charts: line, pictorial, box plot and candlestick series follow a
  category Y axis** ([#1676](https://github.com/belluikit/bellui/issues/1676)).
  With the categories on the Y axis and the values on the X axis they lie along
  the X axis, as bar series have since 1.8. Hit areas, stacks, the axis ranges,
  the axis tooltip and tags, `RescaleY` and the entrance animation follow. They
  were drawn across the wrong axes. Scatter points have an X and a Y of their
  own and stay where they were.

### Fixed

* **widget: a SwipeArea card away from rest is drawn above the window**
  ([#1705](https://github.com/belluikit/bellui/issues/1705)). A card the
  finger moved, or one flying off or springing back, was drawn where its
  area sits among the widgets, so those laid out after the area covered it,
  and a clipping parent cut it. It is now drawn above them, on a layer that
  passes taps through, as a tooltip's does, and is back in its area at rest
  or when the area is hidden.
* **dialog: a dialog without a title has no empty title row**
  ([#1700](https://github.com/belluikit/bellui/issues/1700)). An untitled
  dialog kept a blank line above its content, as tall as a title, plus the
  padding under it. Its content now starts at the top padding, and the
  dialog is that much shorter. A titled dialog, and the icon's size, are as
  they were.
* **`x/mmedia`: no scrub preview from a web server that ignores `Range`**
  ([#1695](https://github.com/belluikit/bellui/issues/1695)). It showed
  pictures from the wrong place, or kept its last one. `WithScrubPreview` now
  installs none for such a server, without an error, as for a live source.
* **`x/mmedia`: two kinds of MP4 from a web server that ignores `Range` play
  right** ([#1694](https://github.com/belluikit/bellui/issues/1694)). One with
  its index at the end was downloaded whole through FFmpeg's http and then
  failed with "input/output error"; it now plays, read again through Go, which
  downloads it a second time first. A fragmented one reported its first
  fragment's duration, a second or two, as the file's; it now reports the
  whole file's where the file says it, and otherwise none, so no seek bar. To
  tell them, opening an http(s) URL through FFmpeg asks the server about the
  file beside it: one request more, which the first seek used to make.
* **`x/mmedia`: an Ogg Opus file from a web server that ignores `Range` is no
  longer taken for a live stream**
  ([#1691](https://github.com/belluikit/bellui/issues/1691)). Its seeks failed
  or played the wrong part of the song with no error, playing it again started
  in the middle, and a dropped connection played the song's start as what comes
  next. Now seeks land on their sample, and a drop that cannot be resumed is an
  error. FFmpeg still finds no duration for such a file, so there is no seek
  bar; `Seek` and playing it again work.
* **`x/mmedia`: a video from a web server that ignores `Range` can be seeked in**
  ([#1691](https://github.com/belluikit/bellui/issues/1691)). A seek back in an
  MP4 failed, one in an MKV and every one in a WebM went on from the wrong place
  with no error, and an MPEG-TS could not be seeked in. Now they land, and so
  does playing it again. The file is read from where it is up to the target, or
  from its start for a seek back, without decoding what is on the way.
* **`x/mmedia`: opening a file from a web server that ignores `Range` no longer
  downloads all of it**, where it is read through Go: with `WithNetworkBuffer`,
  and https on Android
  ([#1691](https://github.com/belluikit/bellui/issues/1691)). An untagged MP3
  was downloaded whole before it played, and a fragmented MP4 of 64 MB took
  3.6 GB. An MP4 with its index at the end still needs it all. Ogg Opus and
  MPEG-TS have no duration there now, so no seek bar, as elsewhere.
* **`x/mmedia`: audio from a web server that ignores `Range` can be seeked in**
  ([#1689](https://github.com/belluikit/bellui/issues/1689)). Some seeks
  forward failed or played the wrong part of the song with no error, and a seek
  back failed, which for some files included playing the song again after it
  stopped. Now every seek lands on its exact sample. It reads the file from
  where it is up to the target, or from its start for a seek back, since such a
  server sends nothing else.
* **x/charts: a series without values leaves the axes alone**
  ([#1685](https://github.com/belluikit/bellui/issues/1685)). A line whose
  values are all missing (`math.NaN()`) left its Y axis without labels and hid
  every other series on it. A series with no data pulled its axis to 0.
* **x/mmedia: a live https stream that drops on Android plays on**
  ([#1682](https://github.com/belluikit/bellui/issues/1682)). After a dropped
  connection, a radio station was silent for about as long as it had been
  playing. It continues from the live point now. On other platforms, and
  over plain http, a dropped live stream is reported through `WithOnError`, as before.
* **x/mmedia: a seek in an MP3 without a tag fetches from near the target**
  ([#1679](https://github.com/belluikit/bellui/issues/1679)). Over http and
  https, such a constant-bitrate MP3 at 44.1 kHz was taken for one whose
  bitrate varies, so a seek downloaded everything before the target: 6.7 MB for
  a seek to 75% of a 6-minute song. It makes one request near the target now,
  as a constant-bitrate MP3 with a tag already did.
* **x/mmedia: opening an https file on Android no longer fetches 4 MiB**
  ([#1679](https://github.com/belluikit/bellui/issues/1679)). An 8.9 MB song
  fetched half of itself before it played, and as much again at a seek. It
  fetches 15 seconds before playback now (0.4 MB of that song), and 90 seconds
  ahead while playing, 4 MiB at most. A connection that drops is picked up again
  while there is still something to play.
* **x/charts: a horizontal bar of value 0 is in its category's tooltip**
  ([#1676](https://github.com/belluikit/bellui/issues/1676)). It has no width
  and was left out. An upright one was listed.
* **x/charts: a box plot's whiskers stay outside its box on an `Inverse` Y
  axis** ([#1676](https://github.com/belluikit/bellui/issues/1676)). Each ran
  across the box.
* **x/charts: bars of a shorter series are as wide as the others'**
  ([#1675](https://github.com/belluikit/bellui/issues/1675)). With two bar
  series of different lengths on one category X axis, the shorter one's bars
  were too wide and overlapped their neighbours. Bars, candles, boxes and
  pictorial symbols take the room of their category now. Zoomed in on a
  category axis, their width can differ slightly from before: it follows the
  zoom, not the whole number of points in view. On a value X axis their width
  is as it was.

## v1.8.0 — 2026-11-30

Charts, the DataGrid and web storage. x/charts draws bars side by side and
horizontally, stacks that are hit where they are drawn, filled areas, smooth
lines and VisualMaps, and gets timeline controls. DataGrid columns can flex and
align, and a two-finger trackpad swipe opens a row's actions on macOS and
Wayland. A web view can be disabled. On the web, documents in app storage read
back whole. Analytics no longer makes `Track` wait for the disk. The GL
renderer is deprecated, and stays. The API additions are all
backwards-compatible (checked with gorelease against v1.7.0).

Among the changes, these are the most likely to be noticed:
- Bar series without a shared `Stack` stand side by side instead of on top of
  each other. `BarGap: -1` brings the old look back.
- A DataGrid keeps a gap for the vertical scrollbar after its last column, also
  while it doesn't scroll.
- A chart's drawing tool goes back to Select after one drawing.
- On Linux, Escape stays in a focused web view, so it no longer closes the
  dialog around it.
- On the web, opening a document that isn't in app storage fails.

The x/ modules and the `bellui` command carry the version. The release check
for this version was the macOS probe only, not the hand check on each platform.

### Added

* **x/tables: a column's alignment, `ColumnDef.Align`**
  ([#1670](https://github.com/belluikit/bellui/issues/1670)). `AlignStart`,
  `AlignCenter` or `AlignEnd` places a built-in text, number or date cell's
  text and the column's header title; `AlignAuto`, the zero value, keeps the
  type's own (numbers at the end, titles at the start). A screen reader reads
  the value as before.
* **x/tables: `ColumnDef.Flex` works**
  ([#1659](https://github.com/belluikit/bellui/issues/1659)). A main-band
  column with `Flex` takes a share of the width the other columns leave, by
  its factor, within its `MinWidth` and `MaxWidth`, so a grid can have fixed
  columns and one that fills the rest at any width, following window resizes.
  When even the minimums don't fit, the band scrolls sideways as before. A
  flex column the user drags, or the app sizes with `SetColumnWidth`, keeps
  that width. Pinned columns don't flex. Before, `Flex` was ignored.
* **A two-finger trackpad swipe opens a DataGrid row's actions on macOS and
  Wayland** ([#1483](https://github.com/belluikit/bellui/issues/1483)). It
  follows the same rules as a touch swipe. The gesture scrolls the grid while
  the grid can still move that way, and swipes the row only when it starts
  with the grid already at that edge. Lifting the fingers opens the row, closes
  it, or runs a full-swipe action. The coast after the fingers lift never
  swipes and doesn't scroll the grid on. Windows, X11 and browsers don't report
  when a trackpad gesture begins and ends, so there a trackpad only scrolls
  the grid (#1514). Their users reach the same actions from the context menu.
* **`webview.Host` can be disabled**
  ([#1279](https://github.com/belluikit/bellui/issues/1279)). `Disable`,
  `Enable` and `Disabled` keep the user's taps, scrolls, keys, hover, drops and
  focus from the page on every platform, while it goes on loading, rendering and
  running script. A disabled page keeps its look. A screen reader does not
  reach it, except on Windows, where one can still press it
  ([#1641](https://github.com/belluikit/bellui/issues/1641)).
* **x/charts: horizontal bars**
  ([#764](https://github.com/belluikit/bellui/issues/764)). A `BarSeries`
  plotted against a category Y axis and a value X axis draws its bars along the
  X axis, one per category, centred on the category's label. Stacking, bars
  side by side, `Inverse` axes, hit areas, the axis tooltip and tags, zoom and
  the entrance animation follow. Such a chart drew upright bars that matched no
  label. `builder.CategoryY` adds the axis, and
  `interact.HitTester.FindAllAtY` is `FindAllAtX` for it.
* **`lang.ReadCatalog` reads a PXF translation catalog**
  ([#667](https://github.com/belluikit/bellui/issues/667)). It is the reader
  the toolkit loads catalogs with, so a tool that edits catalogs reads them
  exactly as an app will: message IDs to translations, plural forms and
  namespaces, with the same errors for a key set twice or a malformed file.
  The `bellui` command will use it once it builds against this release.
* **x/charts: `EffectScatterSeries.AnimateRipple`**
  ([#343](https://github.com/belluikit/bellui/issues/343)) makes the rings
  around the points grow and fade, over and over, while the chart is on screen.
  Off by default, as it draws the window on every frame; the rings stand still.
* **x/charts: `interact.EventDrawingMoved`**
  ([#343](https://github.com/belluikit/bellui/issues/343)) tells an app that the
  user dragged a drawing to another place, once, when the drag ends.
* **x/charts: `ZoomConfig.RescaleY`**
  ([#343](https://github.com/belluikit/bellui/issues/343)) makes the Y axes fit
  the data in view when a chart is zoomed in. Off by default, and an axis keeps
  a `Min` or `Max` it sets for itself.
* **x/charts: `component.TimelineControls`**
  ([#343](https://github.com/belluikit/bellui/issues/343)), a widget to step,
  play and pause a timeline (Experimental). `TimelineConfig.AutoPlay`, which did
  nothing, starts playback when the controls are first shown.

### Changed

* **x/tables: the vertical scrollbar no longer covers the last column**
  ([#1672](https://github.com/belluikit/bellui/issues/1672)). The main band
  keeps a gap the scrollbar's width (the theme's `scrollBar` size) after its
  last column, and a flex column or `SizeColumnsToFit` fills only up to it.
  Pinned-right's gutter for the bar (#1257) is now kept whether or not the
  body overflows. Either way the gap is always there, so columns no longer
  move sideways when a list grows past one screen. A grid's content is that
  much wider than its columns.
* **Analytics: `Track` no longer waits for the disk**
  ([#681](https://github.com/belluikit/bellui/issues/681)). The spool is
  written in the background, and one write covers everything tracked during the
  one before. With 1,000 events queued a call goes from about 122 µs to 10 µs
  (M3 Max), and the worst of 2,000 calls from 11 ms to 0.16 ms. A crash can lose
  events tracked since the last write. `Flush`, `Close` and going to the
  background still return with everything on disk, and withdrawing consent
  waits for a write in progress before it clears the spool.
* **x/dag: Escape in a DAG canvas with something selected only clears the
  selection** ([#423](https://github.com/belluikit/bellui/issues/423)). The
  Tab after it moves through the canvas's elements again, where it used to
  leave the canvas. A second Escape frees Tab to leave, as on any widget that
  keeps Tab. In a dialog, the first Escape now clears the selection and the
  second one closes the dialog.
* **Linux web views keep Escape for the page**
  ([#423](https://github.com/belluikit/bellui/issues/423)). Escape then Tab
  used to move the focus out of a focused web view, even when the page had
  used the Escape itself, and the page saw that Tab go down and never come
  up. Both keys now stay in the page. Ctrl+Tab still leaves it. Escape no
  longer closes a dialog while a web view in it has the focus.
* **x/charts: bar series without a shared `Stack` stand side by side**
  ([#343](https://github.com/belluikit/bellui/issues/343)). They were drawn on
  top of each other, so a chart with several looks different now. `BarGap`,
  which did nothing, sets the space between them, and `BarGap: -1` draws them on
  top of each other as before.
* **x/charts: a drawing tool draws one drawing, then goes back to Select**
  ([#343](https://github.com/belluikit/bellui/issues/343)). It stayed active
  until the user picked another, so a tap meant to select the drawing drew a
  second one. `Option.KeepDrawingTool` keeps it active as before.
* **x/charts: `AddDrawing` emits `EventDrawingCreated`**
  ([#343](https://github.com/belluikit/bellui/issues/343)), like a drawing the
  user makes. An app that saves its drawings on that event saves them again
  while it loads them with `AddDrawing`.

### Deprecated

* **The GL renderer (`-tags gl`) is deprecated**
  ([#1625](https://github.com/belluikit/bellui/issues/1625)). Build without the tag to
  use WebGPU, the default. The GL renderer is still maintained and tested, for
  targets with no usable WebGPU, and its removal isn't planned.
  `canvas.GLView` and `canvas.GLContext`, which only work under it, are
  deprecated too. Use `canvas.Scene3D` or a streaming `canvas.Raster`. The BSDs
  have no WebGPU renderer and build GL with no tag.

### Fixed

* **Web: documents in app storage read back whole, and writes do not hang**
  ([#1666](https://github.com/belluikit/bellui/issues/1666)). Reading stopped
  after the first buffer, 512 bytes for `io.ReadAll`, with no error. A write
  never returned while something else was reading storage. Opening a missing
  document succeeded and now fails as it does elsewhere, appending to one
  panicked and now creates it, and a document the browser can't read gives an
  error instead of a read that never returns. A document and its size and dates
  are now stored together, so closing the page cannot leave one without the
  other.
* **x/tables: new `ColumnDefs` can change a column's width**
  ([#1655](https://github.com/belluikit/bellui/issues/1655)). After
  `ResolveColumns`, a column whose ID was there before kept its old width
  whatever its new def asked for, so an app could set a column's width only
  once. A def that asks for another width than before now gets it, also where
  the old one came from `SetColumnWidth` or `SizeColumnsToFit`. A width the user
  dragged the column to, or one restored by `SetGridState` that isn't the def's,
  is kept.
* **x/tables: collapsing a column group keeps its columns' widths**
  ([#1655](https://github.com/belluikit/bellui/issues/1655)). Expanding the
  group again put its columns back to their defs' widths, dropping the ones the
  user had dragged them to.
* **x/charts: hovering and clicking find only data that is drawn**
  ([#1651](https://github.com/belluikit/bellui/issues/1651)). Zoomed or panned,
  every point, bar, candle, region and map point out of view could still be
  hovered, clicked and brush-selected beside the plot and just inside its edge.
  Hits are now cut where the shapes are. A bar or candle partly in view is hit on
  that part, with its tooltip and crosshair inside the plot, and a region whose
  centre is out of view is hit at the middle of the part in view.
* **x/charts: map tooltips and clicks have the data**
  ([#1649](https://github.com/belluikit/bellui/issues/1649)). A choropleth's
  tooltip ended in the latitude of the region's centre, and a geo scatter's in a
  pixel position, and `OnClick`, drill-down and tooltip formatters got the same
  numbers. A region's hit now has its value as `Y`, its index as `X` and its
  name alone as the label, which was "name: value"; a point's has its longitude
  and latitude. A region's longitude and latitude are no longer in its hit. A
  geo scatter without a map series has tooltips and clicks too.
* **x/charts: a tooltip's marker has the colour its value is drawn in**
  ([#1647](https://github.com/belluikit/bellui/issues/1647)): the series' own
  colour, a slice's, a candle's, a cell's, or the one a VisualMap gives it. It
  was the palette's colour for the series. A line keeps its line's colour when a
  VisualMap colours its symbols.
* **Linux: a click in a web view gives it the keyboard**
  ([#1633](https://github.com/belluikit/bellui/issues/1633)). A click reached
  the page, but the keys typed after it did not; only `FocusNativeView` or Tab
  put the keyboard in the page.
* **x/mmedia: a stop or pause no longer rarely cuts its fade-out on Android
  and iOS** ([#1627](https://github.com/belluikit/bellui/issues/1627)).
  If the player was refilled at the wrong moment, the audio device was
  suspended before it had played the fade, which could click.
* **Mobile: closing a window releases its GPU device**
  ([#1623](https://github.com/belluikit/bellui/issues/1623)). On Android and
  iOS with the default WebGPU renderer, a closed window's device stayed
  allocated until Go's garbage collector freed it, later and off the main
  thread. It is now released as the window closes. The GL renderer was not
  affected.
* **Closing a window releases its GPU device**
  ([#1621](https://github.com/belluikit/bellui/issues/1621)). With the
  default WebGPU renderer, a closed window's device and surface stayed
  allocated until Go's garbage collector freed them, later and off the main
  thread. On Vulkan that could abort the app at an unrelated moment, for a
  window that had painted while hidden. They are now released as the window
  closes. The GL renderer was not affected.
* **A tap inside a focused Entry's selection keeps the Entry focused**
  ([#1614](https://github.com/belluikit/bellui/issues/1614)). On a
  touchscreen, desktop or phone, the tap took the focus away, so the keys
  typed next went nowhere. The tap now places the caret and the Entry keeps
  the keyboard. A RichEntry got the focus back from its own tap, and now
  keeps it throughout.
* **On a desktop touchscreen, a tap inside an Entry's selection puts the
  caret there** ([#1567](https://github.com/belluikit/bellui/issues/1567)).
  It used to stretch the selection from its start to the finger, the way a
  shift-click does. A tap now collapses it, as on a phone and as a mouse click
  does.
* **A List or GridWrap scrolled to rows it had used before now updates the
  window's view of its rows in the next frame**
  ([#1175](https://github.com/belluikit/bellui/issues/1175)). When the rows
  that scrolled in came back from the widget's pool, the window went on
  counting the rows that scrolled away as shown, and did not yet count the
  ones that came in, until its next full pass, up to 10 seconds later. That
  is also why a test of a focused row scrolling away failed about once in
  3,600 runs. Table and Tree were checked the same way and were not affected.
* **Analytics: a spool that could not be removed is reported**
  ([#681](https://github.com/belluikit/bellui/issues/681)).
  `BelluiStore.Clear` returned nil whatever happened. It returns the error now,
  and withdrawing consent logs it.
* **x/charts: triangle and diamond symbols are drawn as triangles and
  diamonds** ([#343](https://github.com/belluikit/bellui/issues/343)). Both
  were drawn as the square symbol. A triangle points up, and a diamond stands
  on a corner, each in the same box the square fills.
* **x/charts: stacked series are hit where they are drawn**
  ([#343](https://github.com/belluikit/bellui/issues/343)). Hover and tooltips
  found the points of a stacked line or bar series where it would be unstacked,
  and the axis pointer tags named the unstacked value. `interact.DataValue` and
  `series.HitValue` gain `StackBase`, the total under the value. A stack on a
  second Y axis now scales that axis, not the first, and a stack reaches to its
  longest series and skips missing values.
* **x/charts: filled shapes are filled, and `LineSeries.Smooth` works**
  ([#343](https://github.com/belluikit/bellui/issues/343)). An area under a
  line was a staircase down to the plot's bottom. It now follows the line down
  to the axis's zero, or to what it is stacked on. A radar's area was a fan of
  lines, and is one shape. A Sankey diagram had two columns and flat links that
  touched no node: it now has a column per step, and links run from node to
  node. `Smooth` drew straight lines. A `StepMiddle` line sloped up its second
  half.
* **x/charts: crowded category labels are thinned out, and the legend lists a
  radar's rows** ([#343](https://github.com/belluikit/bellui/issues/343)). With
  many categories every label was drawn, over the next one; now every n-th is,
  with its tick mark. `RadarSeries.DataNames` was never read: it names the rows
  in the legend, and each can be hidden. The legend also hides a pie, gauge,
  radar, map or other series that lays itself out, which it only dimmed its
  item for, and an item after a series without a name no longer toggles the
  wrong one.
* **x/charts: drawings stay inside the plot**
  ([#343](https://github.com/belluikit/bellui/issues/343)). In a zoomed chart a
  trend line, ray, rectangle or channel went on over the axis labels and the
  title, and a ray whose start had scrolled off could disappear.
* **x/charts: `Option.VisualMap` and `Option.Decal` are applied**
  ([#343](https://github.com/belluikit/bellui/issues/343)). Both did nothing. A
  VisualMap colours bars, points, line symbols and heatmap cells, over a colour
  the series sets, and sizes points and symbols. Decal draws patterns over bars,
  pie slices and legend swatches. The builder's `VisualMap` maps all series
  unless `ForSeries` names one; it named the first.

## v1.7.0 — 2026-11-29

Touch, trackpad and the DataGrid. DataGrid rows swipe sideways to reveal
actions and can be moved by drag, touch, keyboard and screen reader.
Trackpad gestures reach widgets on the desktop, and a trackpad pinch reaches
them in the browser and on Wayland. Touchscreens work on X11, and a second finger no longer
takes over the first. x/mmedia plays several files as one song with a volume
each, can open a video without its sound, and reports the sound device's delay.
iOS apps can receive remote push notifications. Right-to-left layouts mirror in
many more places. The API additions are all backwards-compatible (checked with
gorelease against v1.6.0).

Among the changes, these are the most likely to be noticed outside the
DataGrid:
- A swipe is told from a scroll after 10 points of movement, not 4.
- On a phone or tablet, every canvas position counts from the top of the
  screen.
- x/mmedia's `CurrentTime` is the position the listener hears.
- Right to left, a scroll bar is on the left.

x/mmedia now requires goffmpeg v0.14.0. The x/ modules and the `bellui`
command carry the version. The release check for this version was the macOS
probe only, not the hand check on each platform.

### Added

* **Trackpad pinch on Wayland**
  ([#1584](https://github.com/belluikit/bellui/issues/1584)). A two-finger
  pinch now reaches the `Pinchable` under the pointer, as it already did on
  macOS, where the compositor offers `zwp_pointer_gestures_v1`. It comes with
  belluikit/glfw v1.13.0 (belluikit/glfw#14).
* **x/mmedia plays several files as one song, in step, a volume each**
  ([#1544](https://github.com/belluikit/bellui/issues/1544)).
  `NewAudioPlaybackLayers` opens a song's layers, such as an instrumental and
  its vocal track, from URLs or readers, as one `AudioPlayback`: one position,
  seek, pause, level and end. The first layer is the song and sets the length.
  A seek lands every layer on the same sample, MP3 and AAC alike, where two
  playbacks of the same file landed 32 ms apart. A layer whose read stalls
  holds the others, and one that fails stops the playback with its name.
  `SetLayerVolume` changes a layer's level as it plays, without a click, taking
  effect about 0.2 s later (measured on a Mac). Layers start at their own first sample.
  A file that does not record its encoder delay starts that much late: 25 ms
  for an MP3 with no LAME header, 23 ms for raw `.aac`.
* **x/mmedia: `OutputDelay` reports the sound device's delay**
  ([#1530](https://github.com/belluikit/bellui/issues/1530)), on
  `AudioPlayback`, `AudioPlayer`, `MediaPlayer` and `VideoPlayer`. It is how
  far the sound lags what has been handed to the device, as the platform
  reports it. `CurrentTime` has already taken it off. Over Bluetooth it is
  often 100 to 300 ms or more, and it varies by headset.
* **iOS apps can receive remote push notifications**
  ([#1517](https://github.com/belluikit/bellui/issues/1517)). The new
  `bellui.PushApp` (iOS only) asks for notification permission and reports
  the answer, registers with APNs and reports the device token as hex, and
  delivers a tapped push's payload to `SetOnPushOpened`, whether the tap
  launched the app or it was running. A tap that arrives before the callback
  is set is held for it. A push that arrives while the app is open goes to
  `SetOnPushReceived`, whose result decides whether iOS shows it; with no
  callback it is shown, as before. Elsewhere the free functions report
  `bellui.ErrPushNotSupported`. The app delegate now stays the notification
  delegate for the app's whole life; a rich local notification used to
  replace it, which also lost a tap that launched the app.
* **Touchscreens work on X11 as they do on Windows and Wayland**
  ([#1515](https://github.com/belluikit/bellui/issues/1515)). A finger drag
  scrolls, a hold is a long-press, and DataGrid rows swipe. Before, bellui got
  no touch events on X11: a touchscreen worked as a mouse at best, and under
  Xwayland a touch did nothing. It needs an X server with XInput 2.2. An older
  one still treats touch as a mouse. A touch that the window manager takes for
  its own gesture never reaches the app, and X11 never reports a touch as
  cancelled.
* **x/tables: DataGrid rows can be moved from the keyboard and by screen
  readers** ([#1512](https://github.com/belluikit/bellui/issues/1512)). With
  `RowDragEnabled`, Alt+Up and Alt+Down (Option on a Mac) move the focused
  row one place, and the cursor stays on it. Each row offers "Move up" and
  "Move down" to screen readers, without the one past the first or last row.
  Before, only a mouse drag could move a row.
* **x/tables: a DataGrid row being dragged shows where it will land**
  ([#1512](https://github.com/belluikit/bellui/issues/1512)). With
  `RowDragEnabled`, a mouse drag on a row lifts it: an outlined copy follows
  the pointer, drawn whole across pinned columns, and a line between two rows
  shows where it will go: over the upper half of a row, before it; over the
  lower half, after it. Near the top or bottom edge the grid scrolls, faster
  closer to the edge, so a row can move past the rows on screen. Escape puts
  it back. Before, nothing was drawn while dragging, the grid did not scroll,
  and the row went onto the row under the pointer.
* **x/tables: DataGrid rows can be moved by touch**
  ([#1512](https://github.com/belluikit/bellui/issues/1512)). A column with
  `ColumnDef.RowDragHandle` draws a grip on each row: dragging a grip moves
  its row at once, by finger or mouse, and with a grip column the mouse moves
  rows only from it. Holding a row still and then dragging moves it from
  anywhere; holding and lifting still opens the context menu. The grips are
  drawn disabled while a sort, grouping, pivot or tree data orders the rows.
  A plain swipe still scrolls.
* **x/tables: a grey DataGrid grip says why it is grey**
  ([#1512](https://github.com/belluikit/bellui/issues/1512)). While a sort, a
  grouping, a pivot or tree data orders the rows, tapping or holding a grip
  shows a toast with the reason and the way out, such as "Clear the sort to
  reorder rows". Screen readers announce it. Before, the grips just turned
  grey, and the only clue was the header's sort arrow.
* **A trackpad pinch reaches widgets in the browser**
  ([#1488](https://github.com/belluikit/bellui/pull/1488), part of [#391](https://github.com/belluikit/bellui/issues/391)). In a web build,
  pinching on a trackpad over a `Pinchable` widget such as a chart now pinches
  it, in Chrome and Safari, and so does ctrl+wheel. Browsers send a pinch as
  ctrl+wheel, and the steps multiply back to the browser's own pinch scale; a
  100 px mouse notch zooms by a tenth. Elsewhere ctrl+wheel still scrolls.
* **Trackpad gestures reach widgets on the desktop**
  ([#1487](https://github.com/belluikit/bellui/pull/1487), part of
  [#391](https://github.com/belluikit/bellui/issues/391)). A trackpad pinch on
  macOS now reaches `Pinchable` widgets such as charts, and so does ctrl+wheel
  over one, which is how Windows precision touchpads and browsers send a pinch.
  Elsewhere ctrl+wheel still scrolls. `ScrollEvent.Phase` says whether a scroll
  starts a touchpad gesture, continues it, or is the coast after the fingers
  lift; a widget that also implements the new `event.ScrollEnder` is told when
  they lift. macOS reports all of these, Wayland all but the coast. A mouse
  wheel, and Windows and X11, report none, and their scrolls keep
  `ScrollSourceMouseWheel`.
* **A blocked-contact icon in the theme**
  ([#1485](https://github.com/belluikit/bellui/issues/1485)): `AccountCancelIcon`
  and `IconNameAccountCancel`, the account icon's person with the ⊘ sign
  (Pictogrammers' Material Design Icons `account-cancel`), for a contact that
  is blocked or will be. Themed like the rest of the set.
* **x/tables: DataGrid rows swipe sideways to reveal actions**
  ([#1483](https://github.com/belluikit/bellui/issues/1483)). Set
  `LeadingSwipeActions` and `TrailingSwipeActions` and a finger swiping a row
  slides it to uncover its buttons, as a mail app's rows uncover Archive or
  Delete; released past half of them, or flicked, the row stays open. A
  `RowSwipeAction` with `FullSwipe` also runs when the row is swiped most of
  the way across. A sideways drag still scrolls a grid wider than the screen
  while it can, and swipes only when it starts at the edge. The whole row
  slides, pinned columns included, and the leading actions are on the right in
  a right-to-left layout. The same actions are each cell's actions for a screen
  reader, and the context menu on a secondary tap or the Menu key lists them
  when the app shows none of its own (`RowSwipeMenuItems` adds them to one it
  does). Trackpad swipes are not in this change: they wait on the desktop
  drivers telling a trackpad from a mouse wheel
  ([#391](https://github.com/belluikit/bellui/issues/391)).
* **A table's columns and rows can be resized on a touch screen**
  ([#1293](https://github.com/belluikit/bellui/issues/1293)). Long-press a
  header divider, then drag: the column or row follows the finger, as it
  follows a mouse dragging the divider. A finger never hovers, so a touch
  had no way to find the divider. A plain swipe over the header still
  resizes nothing. A long-press elsewhere on a header taps what is under it,
  so a slow click on a button in a header still presses it.
* **x/mmedia: AudioPlayer and TransportControls can be disabled**
  ([#1278](https://github.com/belluikit/bellui/issues/1278)). `Disable`,
  `Enable` and `Disabled`, so Player can bind `disabled` to them. Disabled,
  the play, stop and mute buttons and the seek and volume bars take no input
  and look disabled, and a scrub preview showing is taken down. Playback the
  app drives goes on: `Play`, `Pause`, `Seek` and `SetVolume` from code still
  work, and the seek bar and time still follow the position. A live source's
  seek bar stays disabled when the controls are enabled again.
  `VideoPlayer` is deliberately not disableable: it has no controls and takes
  no input, so there is nothing for disabled to stop.
* **NavigationDrawer can be disabled**
  ([#1277](https://github.com/belluikit/bellui/issues/1277)). `Disable`,
  `Enable` and `Disabled`, as other widgets have, so Player can bind
  `disabled` to it. A disabled drawer's destinations take no tap and no
  screen-reader action, `OnChanged` doesn't fire, its list doesn't scroll, and
  the rows are dimmed. It can still be opened and closed, from code and by the
  user: a tap on the scrim or Escape still closes it, so it never traps
  anyone. The widgets in its `Header` are disabled with it, and `Enable`
  brings back only those, so a widget the app disabled itself stays disabled.
  It is safe to call before the drawer is first shown.
* **x/mmedia: `WithoutAudio` opens a video without its sound track**
  ([#1102](https://github.com/belluikit/bellui/issues/1102)). `NewVideoPlayer`,
  `NewVideoPlayerURL`, `NewMediaPlayer` and `NewMediaPlayerURL` take it. The
  audio is not converted, the audio device is not opened, and the picture is
  paced by the video alone. A clip shown muted beside a song no longer opens a
  second audio output, and it plays where the device would not open, which
  `WithVolume(0)` did not avoid. Media with no video fails to open with it. The
  audio and capture constructors refuse it with an error. FFmpeg still decodes
  the track's packets as it reads them.
* **Greyscale, cICP and Exif-tagged images, clipboard images and window icons
  are drawn in their declared colours**
  ([#813](https://github.com/belluikit/bellui/issues/813)). #802 converted
  images with an RGB colour profile; these were still drawn as if they were
  sRGB. Greyscale ICC profiles are now converted, as are PNG `cICP` chunks
  with standard-range BT.709/sRGB, BT.2020 or Display P3 colours, which take
  precedence over `iCCP` as in macOS. A JPEG with no ICC profile whose Exif
  data marks it Adobe RGB the way cameras do (DCF interoperability index
  `R03`) is drawn as Adobe RGB, which macOS Preview and Safari do not do.
  Images read from the clipboard, window icons and colour bitmap glyphs go
  through the same conversion. HDR (PQ, HLG) `cICP` images are still drawn
  as sRGB ([#1575](https://github.com/belluikit/bellui/issues/1575)), as are
  lookup-table and CMYK profiles.
* **`event.DragEvent.Time`: when the platform saw a drag move**
  ([#752](https://github.com/belluikit/bellui/issues/752)). On Android and
  iOS it comes from the touch's own timestamp; the desktop and web drivers
  report when they handled the move. A flick on a Carousel, a SwipeArea or a
  WheelPicker is now measured on it, and so is the speed a released touch
  scroll or drag coasts at. Before, a pause in the app's
  main loop mid-swipe handed the moves behind it over late and all at once,
  so the finger looked slow or stopped and a flick could snap back instead
  of paging. Events an app builds itself carry no time and are measured
  when they are handled, as before.

### Changed

* **x/tables: grids whose row heights vary make room for a moved row too**
  ([#1596](https://github.com/belluikit/bellui/issues/1596)). With a row
  height function or an expanded detail row, the rows a moved row passes now
  shift with their own heights, and the empty slot is the moved row's height,
  detail band included; an expanded row's detail goes with it. Before, those
  grids kept the line between rows. The copy being dragged is drawn at its
  own height, not at the height of the place it was lifted from.
* **x/tables: while a DataGrid row is moved, the other rows make room where
  it will land** ([#1593](https://github.com/belluikit/bellui/issues/1593)).
  The rows between its old and new place shift by one and an empty slot
  opens, in pinned and main columns alike. Before, a line between two rows
  showed where the row would land, and the copy of the row being dragged
  often covered it. Where it lands now follows the copy's leading edge:
  moving down, a row moves up once the copy's bottom edge passes its
  middle; moving up, the same with the copy's top edge. It used to follow
  the pointer, and a row held by its middle had already covered half the
  next row before that row moved. After the drop, the row is tinted at its
  new place for a moment.
* **x/tables: on touch, a hold on a DataGrid row tints it, and what you do
  next decides the rest** ([#1590](https://github.com/belluikit/bellui/issues/1590)).
  After a hold, a sideways drag swipes the row to its actions, as a quick
  swipe does. Up or down lifts the row and moves it where rows can be
  reordered, and scrolls the grid where they can't. Releasing without
  moving opens the context menu, as before. A held row used to lift at once,
  and a hold followed by a sideways drag never swiped. People rest a finger
  before swiping, especially once the row answers the touch, so swipes were
  hard to start. A hold with nothing to do (no reordering, no actions, no
  menu) still leaves a cut-off cell's tooltip.
* **Touch: a swipe is told from a scroll after 10 points of movement, not
  4** ([#1589](https://github.com/belluikit/bellui/issues/1589)). A
  fingertip often drifts up a few points as it lands. Read from the first 4
  points, a sideways swipe went to the vertical scroll under it: 9 of 31
  recorded DataGrid row swipes on an iPad, against 1 of 31 at 10 points.
  Carousels and horizontal lists inside a vertical scroll decide the same
  way. A drag or scroll now starts 10 points from where the finger landed,
  with the whole movement so far, so nothing jumps. A touch that moves 4
  points is still no longer a hold, and one that lifts before 10 points ends
  as it did before: a scroll over something that scrolls, a tap over
  something that does not.
* **On a phone or tablet, every position on the canvas now counts from the top
  of the screen** ([#1555](https://github.com/belluikit/bellui/issues/1555)).
  Event positions already did. `Driver.AbsolutePositionForObject`,
  `AbsolutePositionForPoint`, `PositionForAbsolutePoint` and
  `driver.ObjectAtPosition` counted from below the status bar (and below a
  child window's title bar), so code that took one position from the other was
  one bar off: a slider's value bubble sat one status bar too high, and a
  selectable label's Copy menu opened one bar below the finger. Overlays now
  cover the whole canvas, and menus and completion lists keep themselves
  inside `Canvas.InteractiveArea()`. Nothing changes on the desktop. **If your
  app converts by hand**, adding or subtracting the `InteractiveArea()` origin
  between an event position and `AbsolutePositionForObject`, or before calling
  `driver.ObjectAtPosition`, remove the conversion.
* **x/mmedia: `CurrentTime` is the position the listener hears**
  ([#1530](https://github.com/belluikit/bellui/issues/1530)). It counted
  audio as played once it was handed to the sound device, so it ran ahead
  of the sound by the device's delay: 123 to 152 ms on a Mac's speakers,
  more over Bluetooth. A karaoke highlight lit a word before it was sung.
  Now it takes off the delay the platform reports, on `AudioPlayback`,
  `AudioPlayer`, `MediaPlayer` and `VideoPlayer`, and a video's picture,
  paced on the same clock, follows. After a seek it holds at the target
  until the sound from before the seek has played. `Level` is the loudness
  of what is sounding too. Windows reports no delay yet, so it is unchanged
  there. `OnEnd` still fires once the device has been handed the end of the
  track.
* **x/tables: a DataGrid moves no rows while it orders them itself**
  ([#1512](https://github.com/belluikit/bellui/issues/1512)). While a sort,
  a row grouping, a pivot or tree data is active, row reordering is off,
  because a dropped row would jump straight back to where the grid puts it.
  A filter or pagination leaves it on. When a row moves, the selection,
  the keyboard cursor and expanded detail rows now stay on their records;
  they used to stay at the old source positions. `OnRowMoved`'s meaning is
  now documented: the app removes the row at `from` and inserts it at
  `to`'s place.
* **x/tables: Tab moves between a DataGrid's cells**
  ([#1512](https://github.com/belluikit/bellui/issues/1512)). Tab moves the
  keyboard cursor to the next cell and Shift+Tab to the previous one,
  wrapping across rows, as in a spreadsheet. Ctrl+Tab, or Escape then Tab,
  leaves the grid. Before, Tab left the grid at once, and the grid's own Tab
  handling never ran.
* **Right-to-left, a `Scroll`'s vertical scroll bar is on the left**
  ([#1496](https://github.com/belluikit/bellui/issues/1496), part of
  [#779](https://github.com/belluikit/bellui/issues/779)). This applies to
  every scroller, so also `List`, `Tree`, `TreeView`, `Table`, a scrolling
  `RichText` or multi-line `Entry`, and anything else built on `Scroll`. On
  desktop, the strip a scroller keeps free for the bar (`ReserveBarSpace`)
  moves to the left with it, and the content still ends at the scroller's
  right edge. Flutter and Android place the bar the same way. In a `Table`
  the bar used to sit between the cells and the header column; it is now at
  the table's outer edge. `List`, `Tree`, `TreeView` and a scrolling
  `RichText` lay their rows out across their whole width, under the bar's
  strip, so right-to-left they now reach under it on the left. x/editor's
  hover layer leaves the strip free on the left, so the bar still widens
  under the pointer there. Content of your own that lays itself out across
  the scroller's width rather than its own runs past the right edge by the
  strip under right-to-left; lay it out across its own width. Left-to-right
  is unchanged.
* **Right-to-left, 15 more theme icons mirror, following Material**
  ([#1495](https://github.com/belluikit/bellui/pull/1495), part of
  [#779](https://github.com/belluikit/bellui/issues/779)). An icon now
  mirrors when Material Symbols marks the same symbol `autoMirrored`. That
  adds copy, redo, undo, list, login, logout, send, help, question, the three
  volume icons, receipt-long, file and file-text to the arrows, chevron,
  reply and forward that already mirrored. Media controls keep their
  orientation.

### Fixed

* **x/tables: an open DataGrid row closes as soon as the grid starts to
  scroll** ([#1590](https://github.com/belluikit/bellui/issues/1590)). It
  stayed open where it was until the scroll stopped: each step of the
  scroll restarted its closing animation.
* **A high-resolution mouse wheel scrolls smoothly on Wayland**
  ([#1584](https://github.com/belluikit/bellui/issues/1584)). A wheel's steps
  finer than a notch used to arrive as whole 25 pt notches, so scrolling
  jumped. A quarter-notch step is now about 6 pt. This also covers a Mac
  trackpad passed into a Linux VM, which the guest sees as such a wheel.
  It comes with belluikit/glfw v1.13.0.
* **A multi-line Entry with a selection takes taps, clicks and long-presses
  where they land** ([#1564](https://github.com/belluikit/bellui/issues/1564)).
  While text was selected, input over it went to the selection layer, which
  moved only one end of the selection. On a phone or tablet, a second
  long-press stretched the old selection to the finger instead of selecting
  the new word. A click into selected text cleared the selection but left
  the caret where it was. The input now reaches the Entry. A finger landing
  in a selection also no longer stretches it while the long-press is
  pending.
* **x/mmedia: after a seek, sound starts at the position the player shows**
  ([#1560](https://github.com/belluikit/bellui/issues/1560)). A seek used to
  start the audio after the target, while the position read the target:
  measured 43 ms late for AAC and 12.5 ms for MP3. A video's picture
  therefore ran that far ahead of its sound after every seek, and a rewind or
  a loop cut the first 46 ms off an AAC song. Audio now starts on the target's
  sample. With goffmpeg v0.13.2, an audio-only M4A no longer fades its first
  23 ms in after a seek to its start
  ([goffmpeg#108](https://github.com/belluikit/goffmpeg/issues/108)). That
  release also makes a decoder's seek to the start give back exactly what the
  open decoded for Opus, WebM and HE-AAC
  ([goffmpeg#109](https://github.com/belluikit/goffmpeg/issues/109)).
* **Android: a touchpad two-finger swipe ends when the fingers lift, on
  Android 15 too** ([#1556](https://github.com/belluikit/bellui/issues/1556)).
  An Android 15 phone ends the swipe with an event Android doesn't mark as
  part of it, so bellui never saw the swipe end. Code waiting for the fingers
  to lift (`event.ScrollEnder`) heard nothing until the next swipe began. The
  swipe now ends at the next lift or cancel from the same touchpad.
* **x/tables: holding a cut-off DataGrid cell on touch no longer shows its
  tooltip on top of what the hold does**
  ([#1550](https://github.com/belluikit/bellui/issues/1550)). Since cells
  offer their tooltip to the toolkit (#1546), a hold armed it, and it showed
  half a second in over the lifted row. Now a hold that lifts the row, or
  whose release opens a menu, shows no tooltip, as on Android. A hold that does
  neither still shows it: on touch, that is how a cut-off cell is read.
* **x/tables: a DataGrid tooltip no longer takes the keyboard focus or the
  next click** ([#1546](https://github.com/belluikit/bellui/issues/1546)).
  The grid opened its own pop-up for a cell with a `TooltipGetter` or text
  cut short. While it showed, keys meant for the grid went nowhere and the
  next click only closed it. Cells now offer their tooltip to the toolkit
  (`core.ToolTipable`), which shows it after its usual delay in a bubble that
  lets input through. `ShowTooltip` is deprecated.
* **iOS and Android: `App.Quit` no longer leaves a dead screen**
  ([#1537](https://github.com/belluikit/bellui/issues/1537)). Quit closed
  every window and then did nothing, because a mobile app can't simply exit,
  so the app stayed up showing nothing and looked crashed. On Android, Quit
  now leaves the app the way Back does on its root screen, and the app comes
  back with its windows when reopened. On iOS, where an app may not quit
  itself, Quit keeps the app running and logs why.
* **A word drawn as two `RichText` segments wraps whole**
  ([#1536](https://github.com/belluikit/bellui/issues/1536)). With word
  wrap, a word split across two inline segments, such as "Twink" in one
  colour and "le" in another, could break at the split: "Twinkle t" ended
  one row and "winkle" started the next. Now the word wraps as it does in
  one segment, however many segments it spans. Splits at a space, CJK text
  and segments other than text wrap as before.
* **On Android and iPad, a mouse, trackpad or stylus click lands at the
  pointer's tip** ([#1532](https://github.com/belluikit/bellui/issues/1532)).
  The mobile driver moves every touch up by 8dp to make up for where a
  fingertip covers the screen, and a click arrives as a touch, so it was moved
  too: a click near the edge of a small target could hit the widget beside
  it. A finger's touch keeps the shift. The PinePhone build (`wayland` tag),
  whose X11 input cannot tell a mouse from a finger, still shifts both.
* **On a touchscreen, a second finger no longer takes over or ends the first
  finger's drag** ([#1529](https://github.com/belluikit/bellui/issues/1529)).
  Two fingers over a widget that drags but does not pinch both moved its one
  drag, so it jumped between them, and when they lifted the widget got a
  long-press or secondary tap as if it had been held still. A finger landing
  beside a drag or a one-finger scroll also cut it off. A drag or scroll now
  belongs to the finger that started it: another finger can still tap beside
  it, and one that moves is ignored until it lifts.
* **x/tables: a DataGrid draws exactly what is selected**
  ([#1524](https://github.com/belluikit/bellui/issues/1524)). With the
  default single-cell selection (and with multi-cell selection), a selected
  cell was drawn only when it was in the first column, which painted its
  whole row; anywhere else, a click selected the cell and nothing showed. Each
  selected cell is now highlighted by itself, in any column and band, in both
  directions. With whole-row selection, a row deselected by a click, or by
  its checkbox, stayed highlighted and its checkbox stayed ticked, because
  the last-clicked cell still counted as selected; it no longer does, and
  `IsSelected` now agrees with `GetSelectedRows` in the row modes.
* **An `Entry`'s selection highlight covers its text when the text is not at
  the left** ([#1523](https://github.com/belluikit/bellui/issues/1523)).
  Right to left, and with a centered or trailing alignment, the highlight was
  drawn from the left edge while the text sat in the middle or on the right:
  selecting the whole text highlighted empty space. The highlight now covers
  the selected text, a partial selection, and each row of a multi-line
  entry, and it follows the text when the entry is resized while text is
  selected. `RichEntry` was not affected.
* **x/tables: a DataGrid edit ends when you click elsewhere, and its editor
  stays inside the body while you scroll**
  ([#1522](https://github.com/belluikit/bellui/issues/1522)). Clicking
  another cell, the header, a column border or anything outside the grid now
  ends the edit and keeps what was typed, as moving to another cell by
  double-click already did. Switching to another app keeps the edit open, and
  Escape still cancels. While scrolling, the editor used to be drawn over the
  header, the pinned columns and the status bar until its whole cell had left
  the body; it is now cut off at the body's edges, and clicks there reach
  what is drawn. The built-in text and date editors now create a
  `cell.Entry`, a `widget.Entry` that reports losing focus; an app's own
  editor factory can return one to get the same behaviour.
* **A notification sent while the permission prompt is up is no longer lost
  on iOS or macOS** ([#1519](https://github.com/belluikit/bellui/issues/1519)).
  Each send asked for permission itself, and the answer a request gets is not
  always the user's. On iOS, two pending requests and a tap on Allow lost one
  notification entirely. On macOS, the second request was refused at once and
  that notification was shown through AppleScript instead, under another
  app's name and with no click callback or actions. The same happened when
  the user answered from System Settings. Now one request is made at a time,
  sends made meanwhile wait for its answer, and the permission the system
  stored decides, including one turned on in System Settings within a minute.
  Both plain and rich notifications now ask for alerts and sounds.
* **macOS: the plain notification fallback no longer leaves a process
  behind.** When an app cannot ask for notification permission (unbundled, or
  signed under another identifier), bellui shows the notification with
  `osascript`, and never collected the process when it exited. Each such
  notification left a zombie entry in the process table until the app quit.
* **x/tables: a tap on a `DataGrid` header no longer sorts with a drag's
  modifiers** ([#1518](https://github.com/belluikit/bellui/pull/1518)). A
  mouse press that ended in a drag on the header left its modifiers for the
  next tap, and a finger's tap, which sends no press of its own, took them:
  after a Shift-drag on the header, a tap added its column to the sort
  instead of sorting by it alone.
* **x/tables: hiding or moving a DataGrid column no longer hands its cells to
  another column** ([#1512](https://github.com/belluikit/bellui/issues/1512)).
  A visible cell was reused by its row and column alone, and pooled under
  whatever column then stood there. A column whose cells are another kind of
  object (a custom `CellRenderer`, or a grip column) could then give its
  cell to a text column, whose renderer panicked on it. Cells are now reused
  and pooled only as the type they were made for.
* **x/tables: a DataGrid shows where its keyboard cursor is**
  ([#1512](https://github.com/belluikit/bellui/issues/1512)). While the grid
  has keyboard focus, the cursor's cell is outlined, in the main columns or
  a pinned band. The cursor was announced to screen readers but never drawn,
  so Tab into the grid, the arrow keys and Option+Up/Down (moving a row)
  showed nothing on screen.
* **x/tables: a grey grip's hint shows on every click, without flickering**
  ([#1512](https://github.com/belluikit/bellui/issues/1512)). The hint
  waited for a click's tap, and a click that moved a little counted as a drag
  and sent none, so on a Mac it rarely showed. One click also asked for it
  twice, and each ask replaced the toast, so it blinked. It now appears on
  the press, once, and stays up for its time however often the grip is
  clicked.
* **x/tables: on a phone, a row being reordered drops where the finger is**
  ([#1512](https://github.com/belluikit/bellui/issues/1512)). Dragging a grip,
  or holding a row and then dragging it, put the drop line about one row below
  the finger, and the row landed there. Holding a row and letting go opened the
  menu of the row below it. The grid measured the finger from the top of the
  screen and itself from below the status bar, so everything was off by the
  bar's height. The desktop has no such bar and was not affected.
* **x/tables: a click on a `DataGrid` leaves no row drag or column resize
  behind** ([#1511](https://github.com/belluikit/bellui/issues/1511)). A
  mouse click on a row (with `Options.RowDragEnabled`), on a header or on a
  column border armed a row drag, column move or resize that only the end of
  a drag cleared, and a click has none. The next drag finished it, and on a
  screen with a mouse and a touchscreen that drag could be a finger
  scrolling the grid: it did not scroll, and the clicked row moved to where
  the finger lifted, or the column was resized. The release of a click now
  disarms what the press armed; mouse drags move rows and columns and resize
  as before.
* **Android and iPad: a mouse wheel and a touchpad scroll reach widgets**
  ([#1510](https://github.com/belluikit/bellui/issues/1510)). On Android a
  wheel notch scrolled nothing, and moving a mouse with no button held
  dragged whatever had last been touched, because every mouse event arrived
  as a finger. A touchpad's two-finger scroll (Android 14 and later) dragged
  the widget under the pointer instead of scrolling it. Now a wheel notch
  scrolls as far as it does in the device's other apps, hovering does
  nothing, and a two-finger scroll is a touchpad scroll with its beginning
  and end (`ScrollEvent.Phase`, `event.ScrollEnder`), as on macOS. On an iPad
  the driver read no trackpad or wheel scroll at all; it now reads both
  through UIKit's scroll gestures and delivers them the same way.
* **Right-to-left, a selected `List` row's accent bar is on the right**
  ([#1506](https://github.com/belluikit/bellui/issues/1506), part of
  [#779](https://github.com/belluikit/bellui/issues/779)). The short bar the
  modern look draws beside a selected row stayed at the row's left edge,
  away from the right-aligned text it marks. It is now at the leading edge
  in both directions. Left-to-right is unchanged.
* **x/tables: a `DataGrid` row's checkbox toggles its row**
  ([#1504](https://github.com/belluikit/bellui/issues/1504)). With
  `Options.CheckboxSelection`, a click on a row's checkbox selected the row,
  then showed the box unchecked; on a touch screen a tap on the box selected
  nothing at all. A click or tap on the box now toggles that row, as in AG
  Grid: with `SelectionMultiRow` it adds or removes the row and keeps the
  others (before, it replaced the selection), and with `SelectionSingleRow`
  it selects the row or, if it was the selected one, clears it. The box shows
  the row's state. Its accessible toggle action does the same. In a cell
  selection mode the box selects the row's first cell, as before.
* **x/tables: right-to-left, `DataGrid` mirrors**
  ([#1501](https://github.com/belluikit/bellui/pull/1501), part of
  [#779](https://github.com/belluikit/bellui/issues/779)). Column 0 is at the
  right, pinned-left columns at the right edge and pinned-right ones at the
  left. A grid wider than its window opens at column 0 instead of scrolled
  away from it. Taps, hovers, header resize drags, column moves, disclosure
  taps, a row's select checkbox and the arrow keys follow the mirrored
  layout, and so do the checkbox column with its select-all box, the
  floating filters, group rows, row details, the inline editor and a swiped
  row.
  Left-to-right is unchanged.
* **x/tables: a `DataGrid`'s status bar shows from the start**
  ([#1500](https://github.com/belluikit/bellui/issues/1500)). With
  `Options.ShowStatusBar`, the bar was an empty strip, with no background and
  no row count, until something refreshed the grid (new data, a sort, a
  filter). It now draws its row count as soon as the grid is shown.
* **x/tables: resizing a column in a `DataGrid` that scrolls sideways**
  ([#1499](https://github.com/belluikit/bellui/issues/1499)). When the
  columns were wider than the grid, dragging any header border collapsed that
  column to its minimum width, whichever way the drag went. A drag now changes
  the column by its distance, within `MinWidth`, `MaxWidth` and the width of
  the header's text. A column that scrolls may now also be dragged wider than
  the grid, which then scrolls sideways; before, the drag stopped where the
  columns filled the grid. A pinned column still stops where the pinned
  columns fill the grid, since it does not scroll.
* **x/tables: the checkbox column of a `DataGrid` is a real column**
  ([#1498](https://github.com/belluikit/bellui/issues/1498)). With
  `Options.CheckboxSelection`, every column's header and floating filter sat
  32 px to the left of its cells, a tap on the right part of a cell landed on
  the next column, and when the grid scrolled sideways the last 32 px of the
  last column could not be scrolled into view. The checkbox column is now the
  first column of the scrolling band: headers, filters, taps, the resize
  borders and the content width all count it, and it scrolls sideways with the
  other columns. With `SelectionMultiRow`, its header holds a select-all box.
  As AG Grid's does by default, it selects every row of the grid, including
  rows a filter hides and rows on other pages, or clears them all.
  (`GridAPI.SelectAll` still selects only the displayed rows.) A tap on a
  row's checkbox no longer reports a cell click through `OnCellClicked`.
* **Right-to-left, `Table` mirrors**
  ([#1497](https://github.com/belluikit/bellui/pull/1497), part of
  [#779](https://github.com/belluikit/bellui/issues/779)). The header column
  and sticky columns are at the right, column 0 next to them, and an
  overflowing table opens there instead of scrolled to its last columns.
  Taps, header-divider drags and the arrow keys follow the mirrored layout.
  `ScrollToOffset`'s X counts from the right edge. Left-to-right is
  unchanged.
* **Right-to-left, `Tree`, `FileTree` and `TreeView` rows indent from the
  right** ([#1494](https://github.com/belluikit/bellui/pull/1494), part of
  [#779](https://github.com/belluikit/bellui/issues/779)). Labels used to
  move right while the expand arrow stayed left and the indent was lost.
  Now the arrow, indent, guide lines and load-more indicators mirror, and
  TreeView's hover buttons move to the left end. Right closes a branch or
  goes to the parent, and Left opens one. Left-to-right is unchanged.
* **Right-to-left, a leading-aligned button and an Accordion header start
  at the right** ([#1493](https://github.com/belluikit/bellui/pull/1493),
  part of [#779](https://github.com/belluikit/bellui/issues/779)).
  `ButtonAlignLeading` and `ButtonAlignTrailing` now follow the layout
  direction, as text alignment does. Before, the icon and text swapped order
  but stayed at the left edge. Centred buttons and left-to-right layouts are
  unchanged.
* **Right-to-left, a horizontal `Split` and `Paned` put the leading pane on
  the right** ([#1492](https://github.com/belluikit/bellui/pull/1492), part
  of [#779](https://github.com/belluikit/bellui/issues/779)). The text inside
  the panes flipped, but the panes did not, so `Leading` stayed on the left.
  Dividers drag the way the layout now reads, and `Split.Offset` is still
  `Leading`'s share. Vertical splits and left-to-right layouts are unchanged.
* **Right-to-left, sliders and progress bars run from the right**
  ([#1490](https://github.com/belluikit/bellui/pull/1490), part of
  [#779](https://github.com/belluikit/bellui/issues/779)). A horizontal
  `Slider`, `RangeSlider`, `ProgressBar` and `ProgressBarInfinite` kept their
  left-to-right shape. Now the minimum is at the right end and a bar fills
  leftwards. A click maps to the mirrored track, and the Left arrow raises a
  slider's value. Wrap a widget in `container.DirectionScope` with
  `DirectionLTR` to keep it left-to-right, as a media scrubber may want.
  Left-to-right layouts are unchanged.
* **x/tables: with floating filters on, a tap reaches the row tapped**
  ([#1484](https://github.com/belluikit/bellui/pull/1484)). The grid measured
  body rows from the bottom of the header and left out the filter row below
  it, so every tap landed on the row below the one tapped, and screen-reader
  bounds and the keyboard context menu were one filter row off. A row scrolled
  into view from below also stopped a header height short of the body's
  bottom edge; it now comes to rest on it.
* **x/mmedia: a capture device that reports no frame size when it opens now
  shows its picture** ([#1165](https://github.com/belluikit/bellui/issues/1165)).
  Such a device used to play with no picture: the player decided whether there
  was video from the size alone, saw 0x0, and dropped every frame. It now asks
  goffmpeg whether a video stream opened (`VideoInfo.Stream`,
  [goffmpeg#107](https://github.com/belluikit/goffmpeg/issues/107)), and the
  frames take the first one's size. The scrub-preview thumbnailer still
  refuses a 0x0 stream; it serves files, not devices.
* **x/: pop-ups, drags and drops follow a transformed parent**
  ([#1010](https://github.com/belluikit/bellui/issues/1010)). Under a transform
  on a parent, such as a swiped card, these used the position from layout
  instead of where the widget is drawn:
  - x/editor's completion list and popovers;
  - x/tables' keyboard context menu and sparkline tooltip;
  - x/dag's connection drags, connector handles, palette drops and keyboard
    menus.

  So they opened, or tracked the pointer, away from it. They now map points
  through the transform with `bellui.AbsolutePositionForPoint` and
  `PositionForAbsolutePoint`.
* **Carousel: tapping Next or Previous while a finger drags it no longer
  makes the held item jump**
  ([#762](https://github.com/belluikit/bellui/issues/762)). A second finger
  tapping a button mid-drag moved to the next item under the held finger.
  The finger's next move then snapped the content back by up to a page, and
  the release went back to the held item anyway. While a finger drags the
  carousel sideways, Next, Previous and the buttons now do nothing; the
  finger decides. A vertical drag doesn't hold them back.
* **Android: a palm the system rejects no longer taps**
  ([#425](https://github.com/belluikit/bellui/issues/425)). On Android 13
  and later, when a palm or a gripping hand touches the screen while a
  finger is down, the system cancels that touch when it lifts. Bellui still
  took it as an ordinary release, so it could press the button under the
  palm. It now ends that touch without a tap, a long-press or the end of a
  drag. The finger that stays down is not affected.
* **Touch: lifting one finger of a two-finger scroll no longer flings the
  page from under the other**
  ([#418](https://github.com/belluikit/bellui/issues/418)). The finger left
  on the screen now carries on scrolling the page by itself, and the page
  coasts only when that finger lifts too. Before, the page started coasting
  at the first lift and ignored the finger that was still down. Two fingers
  flung together still fling.

## v1.6.0 — 2026-11-26

A share icon for the theme, and SVG drawing that matches a browser in three
more places. `theme.ShareIcon` and `theme.IconNameShare` are the only API
additions. The SVG fixes change
what some images look like: a shape under a one-number `scale()` now appears
instead of vanishing, a stroke under a stretching transform is wider along the
stretched axis, and a stroke that sets no width or corner style is 1 unit wide
with sharp corners, as in a browser, where it used to be 2 units with cut-off
corners. The x/ modules and the `bellui` command carry the version with no
changes of their own. The release check for this version was the macOS probe
only, not the hand check on each platform.

### Added

* **A share icon in the theme**
  ([#1475](https://github.com/belluikit/bellui/issues/1475)): `ShareIcon`
  and `IconNameShare`, Material Icons' `share` (three connected dots, the
  share symbol Android, Chrome and most web apps use), themed like the rest
  of the set.

### Fixed

* **SVG strokes with no width or corner style draw as in a browser**
  ([#1478](https://github.com/belluikit/bellui/issues/1478)). A stroke with
  no `stroke-linejoin` had its outer corners cut off, and one with no
  `stroke-width` was 2 units wide. Both now use SVG's defaults: sharp
  (mitred) corners, which still fall back to a cut corner past the miter
  limit, and a width of 1. SVGs that set these attributes draw as before.
* **An SVG shape under a one-number `scale()` transform is drawn again**
  ([#1474](https://github.com/belluikit/bellui/issues/1474)). `scale(0.5)`
  squashed the shape to zero height, so it disappeared without an error. It
  now scales both axes, as the SVG spec says, and draws the same as
  `scale(0.5 0.5)`.
* **An SVG stroke under a non-uniform transform stretches with the shape**
  ([#1295](https://github.com/belluikit/bellui/issues/1295)). Under a
  transform such as `scale(0.5 2)`, every side of a stroke used to get one
  averaged width. Now each side gets the width a browser draws: an 8-unit
  stroke is 4 px on the narrowed sides and 16 px on the stretched ones.
  Uniform scaling draws exactly as before, and so do images shown with a
  stretch fill mode, which already stretched their strokes.

## v1.5.1 — 2026-11-26

Two fixes for apps on a phone, and no API changes. An open
`NavigationDrawer` stays against its edge when the device rotates, and on
iOS a song started while the app records from the microphone plays instead of
failing. x/mmedia carries the iOS fix; the other x/ modules and the `bellui`
command carry the version with no changes of their own. The release check for
this version was the macOS probe only, not the hand check on each platform.

### Fixed

* **An open `NavigationDrawer` follows the device when it rotates**
  ([#1467](https://github.com/belluikit/bellui/issues/1467)). It used to keep
  the position and size it opened with. An end drawer turned from portrait to
  landscape then sat near the left edge, and one turned from landscape to
  portrait was off the screen, leaving only its scrim. Every drawer kept its
  old height. Now the drawer stays against the edge it opened on, spans the
  new height, and keeps its destinations clear of the new system insets. A
  drawer turned while it slides in stops where it rests; one turned while it
  slides out still leaves past its edge. Measured on a moto g power with
  `hack/drawerrotateprobe`.
* **x/mmedia on iOS: the first song now plays while the app records from the
  microphone** ([#1188](https://github.com/belluikit/bellui/issues/1188)).
  x/mmedia set the audio session to Playback when the first song of the
  process opened the audio device. With a capture running, iOS refused that
  change, so the session stayed in Record, which has no output, and the song
  failed with "oto: AudioQueueStart failed". A session in Record now moves to
  PlayAndRecord, so the song plays from the speaker and the capture keeps
  running. A session already in PlayAndRecord is left alone, and with no
  capture running the session is set to Playback as before. Measured on an
  iPad with `x/mmedia/hack/micplayprobe`.

## v1.5.0 — 2026-11-25

One addition and three fixes, mostly for apps on a phone. `TopAppBar`
folds the actions that don't fit into an overflow (⋮) menu, through the new
`TopAppBarAction.Label` and `Pinned` fields, and cuts a long title short
before its actions instead of drawing it under them. `NavigationDrawer` rows
mirror in a right-to-left layout, and letter-spaced text, which includes
every MD3 Body and Label style, is spaced between its letters instead of
being shifted right. Nothing changes for existing code: an action with no
`Label` never folds. The x/ modules carry the version with no changes of
their own. The release check for this version was the macOS probe only, not
the hand check on each platform.

### Added

* **`TopAppBar` folds the actions that don't fit into an overflow (⋮) menu**
  ([#1456](https://github.com/belluikit/bellui/issues/1456)). When the
  actions leave the title less than three button widths, the trailing ones
  move into a menu that lists each by its label and icon. On a 360 dp phone
  with five actions, the bar shows two and the ⋮. `TopAppBarAction` gains
  `Label`, which the menu shows and screen readers read as the button's name,
  and `Pinned`, which keeps an action on the bar. Only labelled, unpinned
  actions fold, so a bar whose actions have no labels looks as it did. On a
  disabled bar the ⋮ still opens, and every item in its menu is disabled.

### Fixed

* **`NavigationDrawer` rows are mirrored in a right-to-left layout**
  ([#1459](https://github.com/belluikit/bellui/issues/1459)). The drawer
  already opened against the right edge in right-to-left, but each row kept
  its icon at the left and its label after it, so on a phone, where the drawer
  covers most of the width, it looked as if it had opened from the left. A row
  now starts at the right: the icon against the right edge and the label
  before it. A row with no icon starts its label where the icon would be.
* **A long `TopAppBar` title no longer runs under the action buttons**
  ([#1454](https://github.com/belluikit/bellui/issues/1454)). The title used
  to keep its full width whatever room the actions left, so on a 360 dp phone
  with five actions every gallery title was drawn under the first one. A
  title that doesn't fit is now cut to a prefix and an ellipsis before the
  first action, and draws nothing if not even the ellipsis fits. Screen
  readers still read the whole title.
* **Letter-spaced text is spaced, and starts where it should**
  ([#1453](https://github.com/belluikit/bellui/issues/1453)). Text with
  `TextStyle.LetterSpacing` was drawn with no spacing between its glyphs and
  shifted right by all the gaps it should have had, so every MD3 Body and
  Label style looked indented: a 56-character Body Large line started about
  27 dp late. The gap now goes after each letter, in drawing, measuring and
  caret placement alike, on the software, GL and WebGPU paths, and a
  combining mark stays on its letter. Text on a path is now letter-spaced
  too; it was drawn unspaced before.

## v1.4.0 — 2026-11-24

Fixes found after v1.3.0, mostly in rich text and a few widgets, and one
addition: widgets made outside bellui can show the same MD3 pressed state
as bellui's own (`PressTarget`). Right-to-left rich text split into styled
runs now reads in the right order, blockquotes are indented however they
start and keep their emphasis, and a character no font can draw is shown
as the font's own box instead of a mark that covered the text after it.
`SpinBox` fits its widest value and shows what it holds, `TextGrid` keeps
its rows and cursor columns right with line numbers on, and the 12-hour
time picker fits a phone. Two changes may need a look, both under
*Changed*: a `RichTextStyle` is a blockquote only when it comes from
`RichTextStyleBlockquote`, and `TextGrid`'s cursor positions count text
columns, not the line-number gutter. The x/ modules carry the version with
no changes of their own. The release check for this version was the macOS
probe only, not the hand check on each platform.

### Added

* **Widgets made outside bellui can show the MD3 pressed state**
  ([#1449](https://github.com/belluikit/bellui/issues/1449)). `PressTarget`,
  `PressShape`, `AttachPress`, `TapPress` and `CancelPress` are now in the
  `widget` package. They are the helper bellui's own Hyperlink, Chip, tree
  rows and tabs use, so a widget that embeds `PressTarget` gets the same
  ripple, timing and colours. Its doc comment says where each call goes.

### Changed

* **A `RichTextStyle` is a blockquote when it comes from
  `RichTextStyleBlockquote`, not when it looks like it**
  ([#1443](https://github.com/belluikit/bellui/issues/1443)). The preset
  now carries an unexported mark. A copy of it stays a blockquote whatever
  fields are changed, so `RichTextStyleBlockquote` made bold, inline,
  aligned or recoloured is still drawn indented; before, any changed field
  made it a plain paragraph. A style written out field by field with the
  preset's values is no longer a blockquote: start from the preset
  instead. Comparing a style with `RichTextStyleBlockquote` using `==`
  still works for an unchanged copy.
* **`TextGrid.CursorLocationForPosition` and `PositionForCursorLocation` use
  text columns with line numbers on**
  ([#1434](https://github.com/belluikit/bellui/issues/1434)). `col` is now the
  index into `Rows[row].Cells`, the same `col` that `SetCell`, `SetStyle` and
  `SetRune` take. With `ShowLineNumbers`, the two methods used to count the
  line-number gutter's cells as columns, so a click on a line's first
  character came back as a column a few cells further right. A point over the
  gutter now returns column 0, so the cursor goes to the start of the line.
  Without line numbers nothing changes. A caller that subtracted the gutter
  itself should stop doing so.

### Fixed

* **A character no font can draw is shown as the font's own box, inside its
  space** ([#1446](https://github.com/belluikit/bellui/issues/1446)). It was
  drawn as the replacement character (a diamond with a question mark), about
  twice as wide as the space the line gave it, so it covered the text after
  it and a run of such characters drew as one solid block. It shows on the
  web, which has no system fonts, for any script the app bundles no font for.
  It is now the font's missing-glyph box, usually an empty or crossed
  rectangle, which fits its space in `canvas.Text`, `RichText`, styled text
  and `TextOnPath`, and matches what the WebGPU painter already drew. A font
  whose missing glyph is blank shows nothing there.
* **A blockquote that starts with bold, italic or code text, or a link, is
  indented**
  ([#1443](https://github.com/belluikit/bellui/issues/1443)). In a
  `RichText` parsed from Markdown or HTML, a quote such as
  `> **Bold** start of a quote` or `> [a link](…) start` was drawn with no
  indent, like a plain paragraph, and so was any row of a quote that started with such a run.
  The parsers now mark every run they put in a quote, and a row starting
  with a marked run is drawn, wrapped and given its carets at the indent.
* **Text inside a blockquote flows on one line, keeping its emphasis**
  ([#1443](https://github.com/belluikit/bellui/issues/1443)). In a
  `RichText` parsed from Markdown or HTML, a quote broke its line after
  every run of plain text: `> start **bold** end` drew "start" on one row
  and "bold end" on the next, and the lines of a quote written over several
  source lines were never joined into one paragraph. Quote text now flows
  like any paragraph's, and each paragraph of a quote starts on a new row.
  HTML's `<b>`, `<u>`, `<s>` and named fonts inside a `<blockquote>` are no longer
  dropped, and Markdown entities such as `&amp;` inside a quote are decoded.
* **Right-to-left rich text split into styled runs reads in the right order,
  and carets land on the text of aligned lines and blockquotes**
  ([#1441](https://github.com/belluikit/bellui/issues/1441)). In a `RichText`
  or `RichEntry`, a line of Hebrew or Arabic made of several runs drew its
  runs left to right in the order they were written, so a sentence split
  into two runs showed its second half first, and its carets sat on the
  other half's glyphs. The runs are now drawn in the line's bidirectional
  order, where the carets already were. A run whose text is split by a
  neighbour's in that order, which mixes directions inside one run, is
  still drawn in written order. In a selectable `RichText`, carets, taps and
  the selection highlight of a trailing or centred line sat at the leading
  edge, away from the text; in a `RichEntry` the caret did. They now follow
  each line's alignment. A blockquote's carets and selection now sit at its
  indent, its minimum width counts the indent, and a scrolling `RichText`
  with `Virtualize` set now draws a long blockquote indented, as it does
  without `Virtualize`.
* **Text after a character no font can draw is no longer pushed right**
  ([#1441](https://github.com/belluikit/bellui/issues/1441)). Each run of
  such characters advanced the line twice, so the text after it was drawn
  one character's width too far on and the line measured that much too
  wide, apart from where its carets were. It shows on the web, which has no
  system fonts, for any script the app bundles no font for.
* **A SpinBox shows the value it holds once you are done typing, and a screen
  reader reads what it shows**
  ([#1440](https://github.com/belluikit/bellui/issues/1440)). Typing "12" into
  a 0–10 box set its value to 10 but left "12" in the field for good. The
  field now shows "10" when it loses focus or Enter is pressed. It is not
  corrected while typing, so "15" can still be typed into 10–20. The screen
  reader used its own rounding and read 2.25 at step 0.25 as "2.2"; it now
  reads the field's text. `OnChanged` still fires as each digit is typed, as
  before.
* **A SpinBox shows a new range, step or value after `Refresh`**
  ([#1433](https://github.com/belluikit/bellui/issues/1433)). Writing `Min`,
  `Max`, `Step` or `Value` directly and calling `Refresh` used to change
  nothing on screen until the next button press: the field kept "3" after the
  step became 0.25, and kept a value above a lowered `Max`. `Refresh` now
  clamps `Value` into the range, shows it formatted for the step and updates
  the +/− buttons, without calling `OnChanged`; `SetValue` stays the setter
  that reports. Text the user is in the middle of typing is kept while it
  still stands for the value. The first render does the same for a SpinBox
  built as a literal. The field's width follows the wider of `Min` and `Max`,
  with no cap: an unbounded side should be `math.Inf`, which takes no width.
* **`container.Navigation` and toolbar actions no longer log an
  `ExtendBaseWidget` warning** ([#1425](https://github.com/belluikit/bellui/issues/1425)).
  Showing a `Navigation`, creating a `TwoStateToolbarAction`, or disabling or
  re-iconing a `ToolbarAction` before its toolbar first rendered, logged
  "bellui: widget BaseWidget used before ExtendBaseWidget was called" once
  per widget, and the app could do nothing about it. Nothing renders
  differently.
* **A FAB menu opened from a FAB near the window's edge stays on screen**
  ([#1424](https://github.com/belluikit/bellui/issues/1424)). `FABMenu.Show`
  put the menu up and to the left of the point it was given and kept nothing
  on the canvas, so a FAB near the left edge opened its actions off-screen. A
  menu that would cross an edge is now moved inside the canvas. In a
  right-to-left window it opens up and to the right of the point, which is
  then the FAB's top-left corner. The doc now says where the menu opens.
* **Word-wrapped rich text breaks across styled runs as it does inside one**
  ([#1423](https://github.com/belluikit/bellui/issues/1423),
  [#1435](https://github.com/belluikit/bellui/issues/1435),
  [#1437](https://github.com/belluikit/bellui/issues/1437)). In a `RichText`
  or a word-wrapping `RichEntry`, a line that broke where a styled run began
  with a space no longer starts with that space, and a word of the next run no
  longer gets cut where the line's leftover width ends. A trailing or centred
  line that breaks where a run ends with a space now lines up with the same
  text in one run, in left-to-right and right-to-left text alike, and its
  selection highlight follows. A blockquote's first line is never left empty,
  and every line of a blockquote now wraps at the width it is drawn in, so the
  last word of a full line no longer runs past the right edge. Caret positions
  in a `RichEntry` are unchanged.
* **A `TextGrid` with line numbers keeps its rows inside the grid**
  ([#1422](https://github.com/belluikit/bellui/issues/1422)). A row style's
  background no longer runs past the grid's right edge with `ShowLineNumbers`
  (by the gutter's width) or `ShowWhitespace` (by one cell). The longest row
  no longer loses its last character, or its newline marker, to the gutter.
  The grid's minimum width now counts the gutter and the marker, so a
  scrolling grid reaches the row's last cell. `SetStyle`, `SetCell` and
  `SetRune` on a grid that is showing now paint the cell straight away. Until
  now they drew nothing until the whole grid refreshed. The gutter's width
  comes from the document's line count. The blank rows below a short document
  in a tall grid no longer add a digit.
* **The 12-hour time picker and the date-and-time picker fit a 360 dp phone**
  ([#1421](https://github.com/belluikit/bellui/issues/1421)). The 12-hour
  `TimePicker` counted its AM/PM selector beside the dial, though it sits in
  the header row, so it asked for 364 dp and `DateTimePicker` for 380. They
  now ask for 304 and 344, and their dialogs no longer squeeze them on a
  360 dp screen.
* **A `SpinBox` is wide enough for every value its range allows**
  ([#1420](https://github.com/belluikit/bellui/issues/1420)). Its number
  field was the same width for every range, so a value with more digits was
  cut off: with the default theme "999.75" showed as "999.7" and "-99999999"
  as "-9999". The field is now as wide as the wider of `Min` and `Max`,
  formatted as the box shows them, and changing them and calling `Refresh`
  resizes it.

## v1.3.0 — 2026-11-24

The v1.3.0 stable, closing out five release candidates, after the release
check passed by hand on desktop, Android, iOS and the web. The line in one
paragraph: a long run of device work on phones and tablets (the on-screen
keyboard, touch scrolling and taps, partial repaint, audio that no longer
clicks or replays a piece of the last song when songs change, memory that
grew while an app ran); 22 more widgets that can be disabled; MD3's pressed
state on most tappable widgets, and Danger, Success and Warning versions of
every Button style; new widgets and containers (`ChipGroup`, which can also
let people exclude options, `WheelPicker`, `SwipeArea`, `container.Opacity`);
the platform's own sign-in on phones (`auth.Authenticate`); images drawn in
the colours their files declare; themes in PXF; drawing tools in x/charts;
and audio playback with no widget in x/mmedia. What may need a look is under
*Changed* in each release candidate below. The largest: bellui needs Go
1.26.2 or newer, x/mmedia links FFmpeg as shared libraries and requires
goffmpeg v0.13.1, translations use `{Name}` placeholders, and JSON catalogs
are no longer read.

Everything below is new since rc.5. Content inside a disabled widget is now
drawn dimmed, and a disabled `Form` disables its fields (see *Changed*).
x/tables can select several cells. A ✓, ✕, ★ or → no longer makes text
taller. And there are fixes to right-to-left radio groups, the disabled
switch, zoomed chart candles and the search field. The `x/*` modules and the
`bellui` command are released at v1.3.0 with it.

### Added

* **x/tables: `SelectionMultiCell` selects several cells**
  ([#1401](https://github.com/belluikit/bellui/issues/1401)). The mode was
  documented as allowing multiple cells but kept one, and a click selected
  that cell's whole row. Now a click selects a cell, Ctrl/Cmd-click adds or
  removes one, and Shift-click selects the rectangle from the last clicked
  cell; only the selected cells are drawn selected, and a screen reader hears
  each. The selection follows its data through sort and filter. The new
  `GridAPI.SelectedCells` lists the cells (Row a source row, as
  `GetSelectedRows`), `OnSelectionChanged` reports the rows that hold one, and
  copy puts them on the clipboard a line per row. `GetSelectedCells` is the
  cursor cell, as before.

### Changed

* **A disabled `Form` disables its fields and draws its labels disabled**
  ([#1403](https://github.com/belluikit/bellui/issues/1403)). `Form.Disable`
  disabled only the submit and cancel buttons, so a form in a disabled tab,
  which the tab disables as a whole, kept live-looking fields and labels at
  full colour. It now disables every item widget that can be disabled, as a
  disabled container does its content, and draws the item labels and their
  hint and validation text in the disabled colour; `Enable` switches back on
  only the items `Disable` switched off, so a field the app disabled itself
  stays disabled. A form also lays itself out again when a field's hint or
  error line appears or goes, where a resize to the same size had left the
  old layout.

### Fixed

* **A ✓, ✕, ★ or → no longer makes text taller**
  ([#1412](https://github.com/belluikit/bellui/issues/1412)). The bundled
  symbol fonts kept Noto's tall line metrics, so a line containing one of
  their characters grew 45–75% and its text moved down. In labels, buttons and
  list rows, and in a one-line entry it overflowed and showed a vertical scroll
  bar. Those fonts no longer grow a line; emoji and CJK still do, as before.
  Text is now drawn on the baseline it is measured with when it starts with a
  symbol or an emoji, and a one-line entry no longer scrolls up and down.
* **`SearchField` no longer takes over the entry's `Validator`**
  ([#1411](https://github.com/belluikit/bellui/issues/1411)). It used the
  public `Validator` field to hear about text changes, so a search field with
  text drew a validation ✓ beside its ✕ and kept room for it, any validator
  an app set was overwritten when the field was drawn, and `OnChanged` fired
  once with "" when the field first appeared. It now uses an internal hook:
  no ✓, an app's `Validator` works, and `OnChanged` fires only when the text
  changes.
* **A disabled entry disables its action button**
  ([#1404](https://github.com/belluikit/bellui/issues/1404)). A
  `SearchField`'s clear button and a `DateEntry`'s calendar button stayed in
  full colour, and live, inside a disabled field. An `Entry`'s `ActionItem`
  that can be disabled is now disabled with the entry and enabled again with
  it; one the app disabled itself stays disabled.
* **x/tables: the selected and hovered cell are drawn in their own column**
  ([#1401](https://github.com/belluikit/bellui/issues/1401)). With a column
  pinned on the left, selecting or hovering a cell drew the next one selected
  or hovered, and a pinned cell was never drawn selected.
* **x/charts: zoomed in, shapes stay inside the plot**
  ([#1396](https://github.com/belluikit/bellui/issues/1396)). Zoomed into a
  chart, bars, candlesticks, boxplots, pictorial bars and scatter points were
  drawn past the plot's left and right edges: over the Y axis labels, the
  margins and the next pane of a `ChartGroup`. Bars and points for the
  categories a zoom hides were drawn outside, and a candle or bar partly in
  view was drawn whole, which zoomed in far is hundreds of pixels wide. Now a
  bar, candle body or box is cut at the plot's edge, wicks and whiskers
  outside it are left out, and a point or pictorial symbol is drawn only
  while its middle is inside. Unzoomed charts draw exactly as before. Line
  series already clipped and are unchanged.
* **A disabled switch that is on looks disabled**
  ([#1394](https://github.com/belluikit/bellui/issues/1394)). It drew a
  near-black handle on a grey track in the light theme, the heaviest thing on
  a page of dimmed controls, so it read as active. It now draws Material 3's
  disabled selected switch: a track in the on-surface colour at 12% and a
  handle in the surface colour. A disabled switch that is off is unchanged.
* **Content inside a disabled container looks disabled**
  ([#1393](https://github.com/belluikit/bellui/issues/1393)). A container
  that draws its own disabled look (`AppTabs`, `DocTabs`, `InnerWindow`,
  `List`, `Tree`, a `Form`, x/tables' `DataGrid`, x/dag's `DAGCanvas`)
  disables only the widgets inside it that can be disabled, so a link, a
  label in a tab or a list row, a card, a table's cells or an app's own widget
  stayed at full colour while it took no input. Now everything such a widget
  draws is dimmed to the disabled 38%, once: a `Button` or an `Entry` beside
  it, which draw their own disabled look, are not dimmed again. Content an app
  supplies to `DataGrid` and `DAGCanvas` is dimmed too, where their docs said
  it was left alone; it is still not disabled or blocked by them. A widget's
  scroll bars and raw canvas objects an app places directly in a container are
  not dimmed. `RichText` gains `DrawsDisabledLook`, and `container.Clip` and
  `container.Scroll` implement it.
* **Radio and check groups mirror under a right-to-left layout**
  ([#1392](https://github.com/belluikit/bellui/issues/1392)). Right-to-left,
  a radio option's label moved to the right but its circle stayed on the
  left, so in a horizontal `RadioGroup` each circle sat on the previous
  option's label. Each option now puts its circle right of its label, as a
  `Check` already did, and horizontal `RadioGroup`s and `CheckGroup`s run
  from the right edge, first option rightmost; vertical ones line up on the
  right. Left-to-right is unchanged on screen; a radio label's box is now as
  wide as the room beside its circle rather than the whole option, which a
  test that records object sizes will notice.

## v1.3.0-rc.5 — 2026-11-23

The fifth release candidate for v1.3.0. A `ChipGroup` can now let people
exclude options as well as pick them, which DaySong asked for. Its rows can
be centered or put at the end, and they follow a right-to-left layout, as do
the wrapping and flex layouts. Nothing inside a disabled container takes a
tap, a press, a hover or the Tab key any more. x/charts follows a light/dark
change while the app runs. Two additions from rc.2 that its changelog missed
are listed here too. The final v1.3.0 still follows the release check by
hand. The `x/*` modules and the `bellui` command are released at
v1.3.0-rc.5 with it, except x/mmedia, which is v1.3.0-rc.6, one ahead as
since rc.2.

### Added

* **A `ChipGroup` can let people exclude options as well as pick them**
  ([#1383](https://github.com/belluikit/bellui/issues/1383)). Set
  `Excludable` on a group with `Multiple`, and each tap moves a chip from off
  to selected, to excluded, and back to off. Excluded options are kept in the
  new `Excluded` list; an option is never in both lists. The new
  `OnStateChanged` callback reports each option whose state changes, with
  its new `ChipState` (`ChipStateOff`, `ChipStateSelected`,
  `ChipStateExcluded`), in every `ChipGroup`, and `State` reads one option's
  state. An excluded chip shows a cross where the check mark goes, an
  error-coloured outline and its label struck through, so the state does not
  rest on colour; Material 3 has no excluded filter chip, so this look is
  BellUI's own. A screen reader reads it as "Rock, excluded", translated.
  `SetExcluded` reports the change and `SetSelectedSilently` and
  `SetExcludedSilently` set either list without firing anything, so an app
  can refuse a change by putting the lists back. Single-choice groups and
  groups without `Excludable` work as before.
* **A `ChipGroup` can center its rows of chips, or put them at the end**
  ([#1371](https://github.com/belluikit/bellui/issues/1371)). The new
  `Alignment` field takes `TextAlignLeading` (the default, so existing
  layouts do not change), `TextAlignCenter` or `TextAlignTrailing`, and
  places each row on its own, so a shorter last row is centered or trailed
  too. Start and end follow the layout direction. Under a right-to-left
  layout a group's chips now also run from the right edge, first chip
  rightmost, where they used to wrap from the left.
* **A card `SwipeArea` can spring back or stay put for some directions**
  ([#1103](https://github.com/belluikit/bellui/issues/1103), in v1.3.0-rc.2
  but missing from its changelog). With `Follow` set, every swipe used to
  throw the card off. `Directions` maps a `SwipeDirection` to a
  `SwipeCardMode`: `SwipeThrow` (the zero value, and what a direction not in
  the map gets) throws it as before; `SwipeStay` lets the card follow the
  finger and springs it back, running `OnSwiped` at the release; `SwipeIgnore`
  keeps the card at rest that way and reports nothing.
* **`auth.OIDCConfig.Nonce` lets the app supply the sign-in nonce**
  ([#1043](https://github.com/belluikit/bellui/pull/1043), in v1.3.0-rc.2
  but missing from its changelog). The flow always sent a random nonce of its
  own, which the app never saw, so the app's server could not check an ID
  token against a nonce it issued. When `Nonce` is set, it is sent in the
  authorization request and the ID token must carry it, so a captured token
  cannot be replayed against another request. Empty keeps the random nonce,
  checked the same way.

### Fixed

* **x/charts: a chart follows a light/dark or theme change while the app runs**
  ([#1381](https://github.com/belluikit/bellui/issues/1381)). A chart kept the
  colours it was first drawn with, so switching the system appearance, or
  calling `Settings().SetThemeVariant` or `SetTheme`, left a dark chart in a
  light window or the reverse. A chart now redraws in the new theme's colours,
  in a `ChartGroup` too.
* **Nothing inside a disabled container takes a tap, a press or a hover**
  ([#1378](https://github.com/belluikit/bellui/issues/1378)). A widget that
  cannot be disabled itself, such as `Hyperlink` or `Table`, still took
  taps inside a disabled `AppTabs`, `InnerWindow` or other disabled widget,
  so a link opened and a cell was selected. The drivers now drop a tap,
  secondary or double tap, long press, mouse press, hover or drag that lands
  inside a disabled widget, as if it had landed on a disabled `Button`. This
  also covers the app's content inside a disabled `List` row, `Carousel`
  page or `SwipeArea`, which used to take taps. Scrolling is unchanged: the
  wheel and a scrolling drag still reach the widget under them, which
  decides for itself. A disabled `Entry`'s text can still be selected.
* **Wrapping rows and flex boxes follow a right-to-left layout**
  ([#1372](https://github.com/belluikit/bellui/issues/1372)). Under a
  right-to-left layout, `RowWrapLayout`, `GridWrapLayout` and
  `FlexHBoxLayout` still put their first child at the left edge and filled
  each row rightwards. They now start at the right edge, as `HBox`, `Grid`
  and the other standard layouts already did, and so does every row a wrap
  starts. In a `FlexVBoxLayout`, `CrossStart` now puts a child at the
  leading edge, the right one under right-to-left, as its doc comment said,
  and `CrossEnd` at the left. Left-to-right layouts are unchanged.
* **Tab no longer reaches a link inside a disabled container**
  ([#1288](https://github.com/belluikit/bellui/issues/1288)). A focusable
  widget that cannot be disabled itself, such as `Hyperlink`, stayed
  reachable by Tab inside a disabled `AppTabs`, `DocTabs`, `InnerWindow` or
  any other disabled widget, and Space or Enter opened its link. The focus
  manager now treats a disabled widget's whole subtree as disabled, as HTML's
  `<fieldset disabled>` does: Tab skips it and `Focus` refuses what is inside.
  A widget whose text stays selectable while disabled (`Entry`, a `Label`'s
  selection) can still take the focus a selection needs. A tap on such a link
  is not covered: it still opens it.

## v1.3.0-rc.4 — 2026-11-21

The fourth release candidate for v1.3.0, cut the same day as rc.3 for one
change that DaySong asked for: a selected filter chip, including every chip
in a `ChipGroup`, now shows a check mark, as Material 3's does. A chip with
no icon of its own grows by an icon while selected, so a row of chips may
reflow (see *Changed*). The final v1.3.0 still follows the release check by
hand. The `x/*` modules and the `bellui` command are released at
v1.3.0-rc.4 with it, except x/mmedia, which is v1.3.0-rc.5, one ahead as
since rc.2.

### Changed

* **A selected filter chip shows a check mark, as Material 3's does**
  ([#1364](https://github.com/belluikit/bellui/issues/1364)). A selected
  `ChipStyleFilter` chip differed from an unselected one only by its fill,
  which was hard to tell apart. It now leads with `theme.ConfirmIcon()` in
  the on-secondary-container colour, or the disabled colour when the chip is
  disabled, and at the right under a right-to-left layout. A chip with an
  icon of its own shows the check in its place and keeps its width; a chip
  without one grows by an icon and its gap while selected, so the chips
  after it move along. Every `ChipGroup` gets it, single-choice ones
  included. Assist and input chips are unchanged.

## v1.3.0-rc.3 — 2026-11-21

The third release candidate for v1.3.0, cut so that Player and the apps on it
get what landed since rc.2 while the release is still validated by hand; the
final v1.3.0 follows that check. It holds 38 entries, most of them fixes (25):
word wrap in Chinese and Japanese text, windows that could not shrink around
wrapping content, x/mmedia seeks that clicked, skipped the start of the new
position or downloaded an MP3 up to the target first, and touch scrolling and
taps in x/tables. New: `widget.ChipGroup`, Danger, Success and Warning
versions of every Button style and of `IconButton`, shopping and subscription
icons, an `OnOpenChanged` callback on `NavigationDrawer`, and disabled
`AppTabs`, `DocTabs` and `InnerWindow`. Things that may need a look (see
*Changed*): symbols such as ✔ ❤ ▶ now draw as plain text rather than colour
emoji, a JSON or PXF theme that overrides the `help` icon now overrides the
question mark, a touch drag on a reorderable tree row or a DAG palette entry
scrolls unless it starts with a long-press, and a disabled List, Tree or
TreeView no longer scrolls under the wheel. x/mmedia now requires goffmpeg
v0.13.1. The `x/*` modules and the `bellui` command are released at
v1.3.0-rc.3 with it, except x/mmedia, which is v1.3.0-rc.4 because its own
rc.3 was taken on 2026-11-15.

### Added

* **`widget.ChipGroup`: chips to pick from, one per option**
  ([#1348](https://github.com/belluikit/bellui/issues/1348)). It takes
  `Options`, `Selected`, `Required` and `OnChanged` as `CheckGroup` does, and
  `Multiple` picks any number instead of one. Each chip is as wide as its
  label, and the chips wrap onto the next row.
* **A destructive action can be a red text, outlined or icon button**
  ([#1327](https://github.com/belluikit/bellui/issues/1327)). `Button`'s
  `DangerImportance` used to colour only the default style; it now applies
  in every style: Text, Outlined and Elevated draw the label and icon (and
  Outlined its outline) in the error colour, Filled fills with it and
  FilledTonal with the error container. `IconButton` gains an `Importance`
  field with the same meaning: Danger draws a Standard or Outlined icon in the
  error colour and fills a Filled or FilledTonal one. The other importances
  still apply only to a default-style `Button`.
* **Success and Warning colour every Button style, and IconButton, as Danger
  does** ([#1327](https://github.com/belluikit/bellui/issues/1327)). Text,
  Outlined and Elevated draw the label and icon (and Outlined its outline) in
  the status colour; Filled and FilledTonal fill with it, since the theme has
  no Success or Warning container. The same holds for `IconButton.Importance`.
  High and Low still apply only to a default-style `Button`.
* **Theme icons for an in-app purchase flow**
  ([#1303](https://github.com/belluikit/bellui/issues/1303)), from Material
  Icons and themed like the rest of the set: `ShoppingCartIcon`,
  `AddShoppingCartIcon`, `StorefrontIcon`, `ShoppingBagIcon`,
  `WorkspacePremiumIcon` (a medal, for a premium feature), `DiamondIcon`,
  `AutorenewIcon` (for a subscription that renews), `CardMembershipIcon`,
  `CreditCardIcon`, `ReceiptLongIcon` and `LockIcon`, each with its
  `IconName` constant.
* **NavigationDrawer says when it opens or closes**
  ([#1280](https://github.com/belluikit/bellui/issues/1280)). `OnOpenChanged`
  is told each time, whatever did it: Show, Hide, Toggle, a destination, or
  the user dismissing it (the scrim, Escape, the accessibility action). It
  fires on a change only, so an app can show what its drawer button would
  do, such as an X while the drawer is open.
* **x/tables: a column's SortingOrder sets what its header taps cycle through**
  ([#1275](https://github.com/belluikit/bellui/issues/1275)). `ColumnDef.SortingOrder`
  (and `DefaultColumnDef.SortingOrder`), as AG Grid's `sortingOrder`: the
  first tap gives its first direction, each later tap the next, round again,
  Shift too. Leave `SortNone` out and the column never goes back to
  unsorted, as a list that always comes in that column's order wants. Unset,
  the cycle is ascending, descending, none, as before.
* **AppTabs, DocTabs and InnerWindow can be disabled**
  ([#1218](https://github.com/belluikit/bellui/issues/1218)). `Disable`,
  `Enable` and `Disabled`, as other widgets have. A disabled container keeps
  its place and takes no input: no tab switch, close, new tab, menu or drag
  in the tab bar, no close, minimise, maximise, move or resize of the
  window, and no focus. Like HTML's `<fieldset disabled>`, it also disables
  every widget inside its content that can be disabled, in every tab, and
  `Enable` brings back only those, so a widget the app disabled itself stays
  disabled. Content added while it is disabled is disabled; content taken out
  is released. A widget added deep inside the content is caught at the
  container's next refresh. Calls from code, such as `Select`, still work.
  A disabled tab's label and icon are no longer dimmed twice.

### Changed

* **`ContentClearIcon` and `ViewRestoreIcon` have their own files**
  ([#1309](https://github.com/belluikit/bellui/issues/1309)), Material's
  `clear.svg` and `fullscreen-exit.svg`, instead of sharing `CancelIcon`'s
  and `ZoomFitIcon`'s. What they draw is unchanged: they already drew those
  Material icons. Only their resource names change (`foreground_clear.svg`,
  `foreground_fullscreen-exit.svg`).
* **`ZoomFitIcon` draws Material's `fit_screen`**
  ([#1309](https://github.com/belluikit/bellui/issues/1309)). It used to draw
  `fullscreen_exit`, the same picture as `ViewRestoreIcon`; Material has no
  `zoom_fit` icon. The resource name stays `foreground_view-zoom-fit.svg`.
* **Theme icon names follow Player's vocabulary**
  ([#1307](https://github.com/belluikit/bellui/issues/1307)): 73 `IconName*`
  values become Player's snake_case Material names, for example `mediaPlay` →
  `play`, `contentAdd` → `add` and `viewRestore` → `fullscreen_exit`. Code
  that uses the constants is unaffected. A JSON or PXF theme that overrides an
  icon under its old name still does. **One name moves:** `help` now names
  `QuestionIcon`, and `HelpIcon` is `help_outline`, so a theme overriding
  `help` now overrides the question mark.
* **On touch, a reorderable tree row or a DAG palette entry moves after a
  long-press, and a plain swipe on it scrolls**
  ([#1296](https://github.com/belluikit/bellui/issues/1296)). A `TreeView`
  with `AllowReorder` or `AllowReparent`, and the x/dag palette, took every
  touch drag that started on a row or an entry, so a finger on one could not
  scroll the list. Now a swipe scrolls it, and a long-press then a drag moves
  the row or drags the entry out onto the canvas, the way a long-press then a
  drag selects text in an `Entry`. A long-press on a row also selects it, or
  presses the button under the finger. Mouse clicks and drags are unchanged:
  a mouse drag still moves a row or an entry at once, and a slow click (the
  button held still past the long-press delay) still selects the row or adds
  the entry's node.
* **Symbols like ✔ ⚠ ❤ ▶ and the arrows draw as plain text, not colour
  emoji** ([#1260](https://github.com/belluikit/bellui/issues/1260)). Text
  now follows Unicode's default presentation for each character: symbols
  meant to look like text draw from the bundled symbol fonts, in the text
  colour, and characters meant to look like emoji (⭐ ⚡ ☕ 😀) still draw in
  colour. An app that wants the colour version of a text-style symbol adds
  U+FE0F after it ("❤️"); U+FE0E after an emoji asks for the plain
  glyph. Apps that used ✔ or ❤ and got a colour glyph will now see a plain
  one. Text-style symbols that no bundled text font has (🖥 🗑 🛠 and about a
  hundred more) still draw as emoji.
* **Disabled List, Tree, TreeView, TopAppBar and text editors follow the
  owner's decisions** ([#1251](https://github.com/belluikit/bellui/issues/1251)).
  A wheel scroll or touch drag over a disabled List, Tree or TreeView now moves
  neither it nor the scroll around it; it used to scroll the page. A disabled
  TopAppBar keeps its title at full colour, and only its buttons look disabled.
  The focus manager refuses the focus to a disabled widget, from a click, code
  or assistive tech, unless its text stays selectable while disabled: the new
  `core.SelectableWhenDisabled`, which `Entry` and the selection of `Label` and
  `RichText` implement. A disabled `RichEntry` or code editor could be focused
  from code before.

### Fixed

* **A window with wrapping content can get shorter**
  ([#1349](https://github.com/belluikit/bellui/issues/1349)). New content was
  laid out at its narrowest width before anything else, where rows that wrap
  (`RowWrapLayout`, `ChipGroup`) are tallest, and the window grew to that
  height and kept it. Desktop only: a phone already sized new content to its
  screen.
* **A screen reader hears that a filter chip is selected**
  ([#1348](https://github.com/belluikit/bellui/issues/1348)). `Chip` reported
  no state, so a selected filter chip sounded like an unselected one.
* **A window holding a `RowWrapLayout` can get narrower again**
  ([#1346](https://github.com/belluikit/bellui/issues/1346)). After a layout,
  the layout's minimum width was its widest row, so the window, or a phone
  turned to portrait, could not get narrower than that row. It is now the
  widest child; the minimum height is still the height the rows took.
* **x/mmedia's audio level reads 0 while a seek has the sound faded out**
  ([#1342](https://github.com/belluikit/bellui/issues/1342)).
  `AudioPlayback.Level` took the volume setting, not the volume the sound was
  playing at, so through a seek's silence a level meter showed the full level
  of audio nobody heard. It now follows the fades.
* **A seek to the last moment of a track in x/mmedia is heard**
  ([#1340](https://github.com/belluikit/bellui/issues/1340)). Seeking to less
  than about 150 ms before the end of a track played those last moments
  silently, because the sound was faded out for the seek and only faded back
  in once that much audio had arrived. The end of the stream now fades it in
  too.
* **A seek in x/mmedia no longer skips the start of the new position**
  ([#1336](https://github.com/belluikit/bellui/issues/1336)). When the decoder
  delivered the first audio after a seek in small pieces, as it does while it
  catches up, the audio device could take those pieces before the player was
  emptied of the old position's sound. Emptying it then dropped them, so up to
  a pull of the new position (about 50–150 ms) went unheard, and the reported
  position ran ahead by the same amount. That audio is now put back and plays.
* **Headless captures draw a clipped stroke where it is**
  ([#1330](https://github.com/belluikit/bellui/issues/1330)). In the software
  painter, which draws `Canvas.Capture`, test images and screenshots, a
  stroked rectangle, circle, arc, line, polygon or path inside a scroll or
  other clip was drawn shifted right and down by a few pixels, with its right
  and bottom edges cut off. A `Scene3D` cut by a clip had the same fault. The
  GPU painters were never affected.
* **Word wrap keeps a Latin word or a number in Chinese or Japanese text in
  one piece when it fits on a line**
  ([#1318](https://github.com/belluikit/bellui/issues/1318)). Where a line of
  CJK text overflowed in the middle of an embedded word, the word was split
  there: `"亚Cho" / "ro昆"`. It now moves to the next line whole, breaking next
  to the CJK text around it instead. A word wider than the line still breaks
  inside, and so does one followed by a mark a line may not start with, such
  as `、`, when the two don't fit together. Latin-only text wraps as before.
* **Word-wrapped text narrower than one character keeps all its lines**
  ([#1317](https://github.com/belluikit/bellui/issues/1317)). A `RichText`
  (and a `Label` on it) squeezed below the width of one character drew only
  its first line, one character per row, and dropped every line after it.
  Each line now gets its rows.
* **A Hyperlink, Entry placeholder, Select or SearchSelect re-wraps when its
  text changes to text of the same length**
  ([#1305](https://github.com/belluikit/bellui/issues/1305)). They kept the old
  line breaks, so `Hyperlink.SetText("WWWW WWWW")` after `"iiii iiii"` drew the
  wide text on the narrow text's rows and overflowed, and a Select cut its new
  selection where the old one was cut. The Entry placeholder re-wraps however
  it changes: through `SetPlaceHolder`, by setting the `PlaceHolder` field and
  calling `Refresh()`, or when a new `TextStyle` changes its width. App code
  that edits a `TextSegment`'s text or style in place and calls `Refresh()` is
  not re-wrapped when the length is unchanged; put a new segment in its place
  instead, as the `TextSegment` and `RichText.Segments` docs now say.
* **Word-wrapped Chinese and Japanese no longer start a line with 、。，）！？：；
  or end one with （“「**
  ([#1300](https://github.com/belluikit/bellui/issues/1300)). Text without
  spaces breaks wherever the line overflows, and that could put an
  ideographic comma at the start of a line. The break now moves back one
  character, carrying it down with the punctuation, as browsers do. Where a
  line is too narrow for that, the punctuation stays on its line and the line
  runs slightly past the width. The marks are the closing, opening and
  non-starter classes of Unicode's line-breaking rules (UAX #14) for the CJK
  and full-width punctuation blocks; Latin wrapping is unchanged.
* **Screenshots and golden images show a NavigationDrawer's item icons**
  ([#1298](https://github.com/belluikit/bellui/issues/1298)). The drawer sized
  each icon before giving it its image, so nothing drew it and a capture
  showed the labels beside an empty space. More generally, a `canvas.Image`
  given a `File` or `Resource` with no `Refresh()` after it is now loaded when
  it is first painted, by every painter. A source that fails to load then is
  not retried on every frame; call `Refresh()` to try it again.
* **SVG strokes scale with the image**
  ([#1292](https://github.com/belluikit/bellui/issues/1292)). A stroke kept its
  `stroke-width` in pixels whatever size the SVG was drawn at, so a small icon
  got strokes far too wide and a stroked circle could fill in, while a large
  one got strokes too thin. A 7-unit stroke on a 120-unit viewBox now measures
  2.3 px at 40 px and 14 px at 240 px, as in a browser. Dash lengths scale the
  same way. Stroked SVGs drawn at other than their viewBox size, such as the
  Okta sign-in logo, now look slightly different: they are drawn as the file says.
* **x/mmedia: a seek or a start fades in instead of clicking when the audio refill is late**
  ([#1273](https://github.com/belluikit/bellui/issues/1273)). If oto's reader was late refilling the player after a
  seek or at the start of a song, the device mixed empty blocks meanwhile, and
  each one used up part of the fade-in. The sound then began at full volume, a
  click. An empty block now leaves the fade for the audio that follows. This
  needs the belluikit/oto fork at f6c58126, which x/mmedia now pins.
* **x/tables: a tap on a DataGrid column header sorts on a touch screen**
  ([#1268](https://github.com/belluikit/bellui/issues/1268)). The header
  sorted on a mouse press, and a phone sends a tap with no press, so tapping a
  header there did nothing. It now sorts on the tap, which a finger and a mouse
  click both send: a click still sorts once, and Shift on its press still adds
  a column. A tap on a column border, the resize handle, sorts nothing, and a
  drag no longer sorts when it starts.
* **A drag after a long-press keeps the selected word and extends it a word at a time**
  ([#1267](https://github.com/belluikit/bellui/issues/1267)). On a touch screen, a held finger creeps a few points once
  the long-press has fired, and that creep moved the end of the selection: a
  long-pressed "unwrapped" shrank to "unw" on the iPad and on Android. Now,
  while the finger stays on the word or the spaces beside it, the selection
  stays that word. Dragged further, it runs from the word's far edge to the
  whole word under the finger, forwards or backwards and across rows. This
  covers `Entry`, `RichEntry` and selectable `Label`/`RichText`. Mouse drags,
  selection-handle drags and plain touch drags are unchanged.
* **A swipe that starts on a chart, table, tree or grid scrolls the page around it**
  ([#1266](https://github.com/belluikit/bellui/issues/1266)). These widgets
  took every touch drag that started on them, even one they did nothing
  with, so the page under the finger never moved. Each now takes only the
  drags it uses (`event.DragClaimer`). An x/charts `Chart` keeps a drag
  while a drawing tool or drawing, brush, map or 3D scene uses it, and a
  sideways one while it is zoomed; its `DataZoomSlider` keeps sideways drags.
  A `TreeView` row keeps a drag only when rows can be moved, so a tree
  without reordering scrolls under the finger again. A `Table` keeps none,
  and a touch on a `Table` no longer starts resizing row 0, which made a
  swipe at the table's end stretch that row. An x/tables `DataGrid` keeps a
  drag while its body can still move that way, and its header keeps none. A
  disabled `TimePicker`, an `Interactive` with no drag callback, and the
  parts of an x/dag `DAGCanvas` whose gesture is switched off (or the whole
  canvas while disabled) leave the drag to what is around them. Mouse drags
  are unchanged.
* **x/tables: group header rows no longer cover the scroll bars**
  ([#1258](https://github.com/belluikit/bellui/pull/1258)). In a grouped
  DataGrid the group-row overlay spanned the whole body, so every group header
  was drawn over the vertical scroll bar, and a header at the bottom over the
  horizontal one: the bar showed in pieces between groups. The overlay now
  leaves the bars' strips uncovered, and the cell bands paint the header's
  colour underneath, so a header still reads as one band.
* **x/tables: a pinned-right column no longer hides the scroll bars, and the last column can be reached**
  ([#1257](https://github.com/belluikit/bellui/issues/1257)). The pinned-right band was drawn over the vertical scroll
  bar, which showed only as dashes between rows, and over the end of the
  horizontal one. It now leaves a gutter for the vertical bar while the body
  scrolls vertically, as AG Grid does, and stops above the horizontal bar.
  The scroll content also gained room at its end, so the last unpinned column
  can be scrolled clear of the pinned band. With no vertical overflow the
  layout is as before.
* **x/tables: disclosure arrows draw as the theme's icons, not as a colour emoji**
  ([#1256](https://github.com/belluikit/bellui/issues/1256)). A collapsed group showed a blue play-button emoji on
  every platform, because the arrow was a text ▶ and the bundled emoji font is
  consulted before the symbol fonts. Group headers, tree nodes and
  master-detail rows, in the main and pinned bands, now draw
  `theme.MenuDropDownIcon` when expanded and `theme.MenuExpandIcon` when
  collapsed, in the theme's icon colour, and the disabled icon when the grid is
  disabled.
* **x/tables: group headers and pinned cells redraw when the rows change**
  ([#1254](https://github.com/belluikit/bellui/issues/1254)). `RefreshData`, sorting, filtering, paging and
  `ToggleGroup` refreshed only the cells and the column header. A grouped
  grid already on screen kept its group headers where they were until the next
  layout or scroll, so rows that arrived later had no headers, and collapsing a
  group left headers drawn over the wrong rows. The header overlay and the
  pinned bands are now refreshed with the cells.
* **x/tables: a tap on a DataGrid group header expands or collapses the group**
  ([#1252](https://github.com/belluikit/bellui/issues/1252)). Before, a pointer
  tap on a header row from `SetRowGroupColumn` did nothing to the group and
  reported `OnCellClicked` for the header's row, so on a phone, with no Enter
  key, a group could not be collapsed at all. A tap anywhere on the header row
  now goes through `ToggleGroup`, the same path as Enter/Space and the
  accessible expand/collapse action, and no longer calls `OnCellClicked`, like
  the detail and tree chevrons. A press still moves the keyboard cursor to the
  header row.
* **A disabled RichEntry dims its images, and a disabled x/editor Editor its
  gutter and decorations**
  ([#1232](https://github.com/belluikit/bellui/issues/1232)). Both widgets draw
  their own disabled look, so the paint walk does not dim them (#1223), and
  until now they dimmed only their text: images, line numbers, fold chevrons,
  breakpoint and diagnostic markers, squiggles, find-match highlights and
  redaction bars stayed at full colour beside dimmed text, on every platform.
  A disabled RichEntry now draws its block and inline images at 38% opacity.
  A disabled Editor draws its line numbers and fold placeholders in the
  disabled text colour, its other marks at 38% of their own colour, and its
  redaction bars still opaque (a translucent bar would show the secret) in
  their colour mixed 38% over the theme background. Gutter providers, marker
  functions and decorators the app supplies are the app's content and keep the
  colours the app gave them. Enable restores everything.
* **A disabled widget looks the same on every platform, and is no longer dimmed
  twice on desktop**
  ([#1223](https://github.com/belluikit/bellui/issues/1223)). The desktop dimmed
  every disabled widget to 38% on top of the disabled colours most widgets draw
  themselves, so a disabled Button's label showed at about 14% of the text
  colour instead of MD3's 38%. Mobile and test captures dimmed nothing, so a
  widget with no disabled look of its own looked enabled there. Now a widget
  that draws its own disabled look implements the new `core.DisabledLook` and
  is left alone, and every other disabled widget is dimmed to 38% on desktop,
  on mobile and in test captures alike. An app widget built on
  `DisableableWidget` keeps the dim unless it implements `DrawsDisabledLook`.
  A selectable Label's selection highlight is no longer dimmed on desktop.
* **x/mmedia: a seek in a CBR MP3 over http asks for the bytes it needs, and a seek the server refuses says so in words**
  ([#1098](https://github.com/belluikit/bellui/issues/1098)). A seek read the
  file forward from its start to the target: a seek near the end of a
  12-minute song downloaded all 23 MB before it. On a server that ignores
  `Range`, some seeks failed with `seek failed: -38`. Now the first seek in an
  http(s) MP3 reads the start of the file to find whether it is CBR. A CBR
  file is opened again with FFmpeg's fast seek, so each seek is one ranged
  request near the target and lands exactly, also on a server that ignores
  `Range`. A VBR file seeks as before: fast seek would land it up to 1% of the
  song early and leave the shown position off by a second or more. A seek the
  server cannot make fails with "the server does not let this stream be seeked
  in", with FFmpeg's code still reachable through `errors.As`, and a seek over
  an expired link reports the server's refusal, as playing on did. Requires
  goffmpeg v0.13.1.

## v1.3.0-rc.2 — 2026-11-14

The second release candidate for v1.3.0, cut so that Player and the apps on
it can move to what landed since rc.1 while the release is validated by hand;
the final v1.3.0 follows that check. It holds 160 entries, most of them fixes
(97), many from device sessions on phones and tablets: audio that clicked or
replayed a piece of the last song when songs changed, the lock screen's play
and pause on iOS, a drawer on a narrow iPhone, touch scrolling over text, and
memory that grew while an app ran. New: 22 more widgets can be disabled, most
tappable widgets show MD3's pressed state, phones sign in with the platform's
own sign-in (`auth.Authenticate`), `bellui.IsOnScreen`, the time of the user's
last input, `widget.WheelPicker`, `widget.SwipeArea`, `container.Opacity`, and
audio playback with no widget in x/mmedia. Things that may need a look (see
*Changed*): bellui now needs Go 1.26.2 or newer, x/mmedia requires goffmpeg
v0.13.0 and links FFmpeg as shared libraries, a finger dragged over text on a
phone scrolls instead of selecting, and `NavigationDrawer` opens on the right
in a right-to-left layout. The `x/*` modules and the `bellui` command are
released at v1.3.0-rc.2 with it, apart from x/mmedia, which is v1.3.0-rc.3:
its rc.2 had already gone out on its own on 2026-11-02, and a published version
cannot be moved.

### Added

* **`x/tables` `DataGrid` and `x/dag` `DAGCanvas` can be disabled**
  ([#1217](https://github.com/belluikit/bellui/issues/1217)). Both implement
  `core.Disableable`. A disabled one stays in place and shows its content in
  the disabled colours, and takes no input: no tap, drag, scroll, pinch, key
  or shortcut, and Tab skips it. The grid neither selects, sorts, filters,
  resizes, reorders nor edits, and closes an open editor without committing;
  the canvas neither selects, moves, connects, pans nor zooms. Cells a
  column's `CellRenderer` draws, master-detail content and a node's `Content`
  are the app's, and are left alone. `Disable()` is safe before the widget is
  drawn.
* **`widget.RichEntry` and `x/editor`'s `Editor` can be disabled**
  ([#1216](https://github.com/belluikit/bellui/issues/1216)). Both now have
  `Disable`, `Enable` and `Disabled`. A disabled editor keeps its place and
  draws its text dimmed, and takes no key, composition, tap, drag, scroll or
  focus. Its text can be neither selected nor copied, which is stricter than a
  disabled `Entry`. `Disable` cancels a composition in progress and drops a
  focus on the editor, and both work before the editor is drawn. The
  `Editor`'s find bar, if shown, is disabled with it, and it opens no
  completion, hover or signature popover. `Editor.SetReadOnly` stays a
  separate state: select and copy, no edits. Enable returns to it.
* **`List`, `Tree`, `FileTree`, `TreeView`, `Carousel` and `SwipeArea` can be
  disabled** ([#1215](https://github.com/belluikit/bellui/issues/1215)). They
  gain `Disable`, `Enable` and `Disabled` (`core.Disableable`), safe to call
  before the widget is drawn. A disabled one stays visible and takes no input:
  no selection, expand or collapse, node drag, rename, delete or context menu,
  no paging or swipe, no scrolling by wheel, touch or scroll bar, no keys, and
  Tab skips it. The parts the widget draws itself (the selected row, expand
  icons, a carousel's buttons and dots) switch to the disabled colours. The
  content the app supplies (row templates, carousel pages, a swipe area's
  content) is left as it is. Calls from code, such as `Select` or `Next`,
  still work.
* **`NavigationBar`, `NavigationRail`, `TopAppBar` and `BottomAppBar` can be
  disabled** ([#1214](https://github.com/belluikit/bellui/issues/1214)). Each
  is now `core.Disableable`. A disabled bar keeps its place and keeps showing
  the selected destination, in the disabled colours, and refuses every press:
  its destinations, its navigation and action buttons, and a `BottomAppBar`'s
  FAB. `Disable()` works before the bar is first drawn. `BottomAppBar.Enable`
  enables the FAB again only if the bar disabled it, so a FAB the app disabled
  itself stays disabled.
* **`DatePicker`, `DateTimePicker` and `TimePicker` can be disabled**
  ([#1213](https://github.com/belluikit/bellui/issues/1213)). Each is now a
  `core.Disableable`. A disabled picker keeps showing its value in the
  disabled colours and takes no input: no month change or day pick, no dial
  tap or drag, no hour, minute or AM/PM field, no keys or typed digits, and
  Tab skips it. `Disable()` is safe before the picker is drawn. A
  `DateTimePicker` disables its date and time pages and its Date/Time tabs,
  and stays on the page it was showing. `SegmentedButton` gained
  `Disable`/`Enable` for this: its segments and arrow keys do nothing and it
  draws disabled while disabled.
* **`Chip`, `ButtonGroup`, `SegmentedButton`, `ThemeSelector` and
  `AuthButton` can be disabled**
  ([#1212](https://github.com/belluikit/bellui/issues/1212)). Each is now a
  `core.Disableable`. A disabled one keeps its place in MD3's disabled look
  and takes no tap, key, hover or pressed state, and Tab skips it. A chip's
  delete X does not fire `OnDeleted`. A `ButtonGroup` disables its buttons and
  enables again only the ones it disabled, and a `ThemeSelector` disables its
  variant selector and swatches. `Disable()` works before the widget is
  drawn. A disabled `AuthButton` does not cancel a sign-in already running.
* **`theme.ClosedCaptionIcon` and `theme.ClosedCaptionOffIcon`**
  ([#1191](https://github.com/belluikit/bellui/issues/1191)): Material's
  `closed_caption` (filled, captions on) and `closed_caption_off` (outlined,
  captions off), themed like the rest of the set, for a player's CC toggle.
* **`NavigationDrawer` can open from the end edge, and below a header**
  ([#1171](https://github.com/belluikit/bellui/issues/1171)). `Side` places it
  against the start edge (the default) or the end edge: the right in a
  left-to-right layout, the left in a right-to-left one. The notch on that
  side moves with it. `Top` starts the drawer and its scrim at a canvas y:
  above it, taps reach the widgets there, such as a header's buttons, and
  leave the drawer open, while a tap on the scrim below still closes it.
* **`canvas.Ripple` rounds each corner on its own, and segmented and split
  buttons show a pressed state** ([#1156](https://github.com/belluikit/bellui/issues/1156),
  [#1091](https://github.com/belluikit/bellui/issues/1091)). `Ripple` gains
  `TopLeftCornerRadius`, `TopRightCornerRadius`, `BottomRightCornerRadius` and
  `BottomLeftCornerRadius`, as `Rectangle` has, with `CornerRadius` the
  fallback. A ripple's radii are now kept within its size as a rectangle's
  are, so an oversized radius draws the pill it meant. A `SegmentedButton`
  segment's ripple takes the segment's shape: the end segments are rounded on
  their outer side only, with nothing spilling past the outline and no gap at
  a seam. Each half of a `SplitButton` shows its own ripple, in its own shape.
  A `SplitButton`'s accessibility press now shows it too.
* **`theme.PlaceIcon`, `theme.PeopleIcon` and `theme.ChildIcon`**
  ([#1155](https://github.com/belluikit/bellui/issues/1155)): Material's map
  pin, group of people and child's face, themed like the rest of the set, for
  navigation destinations about a place, friends or contacts, and children.
* **A flex box can put its children flush against each other**
  ([#1126](https://github.com/belluikit/bellui/issues/1126)). `FlexHBoxLayout`
  and `FlexVBoxLayout` read a `Padding` of 0 as the theme's padding, so there
  was no way to ask for no spacing. Their new `ExactPadding` field makes
  `Padding` the spacing as given, 0 included. Layouts that leave it unset
  keep the theme's padding as before.
* **`AppTabs` can hide its tab bar**
  ([#1124](https://github.com/belluikit/bellui/issues/1124)). With
  `HideTabBar` set, the bar, its divider and the selection indicator are
  gone, and the selected item's content fills the whole widget. Selection and
  the items are untouched, and turning it off puts the bar back. Player uses it
  to keep one page of a tab set on a short window, such as a phone in
  landscape.
* **An app's idle timer can be tested headlessly**
  ([#1111](https://github.com/belluikit/bellui/issues/1111)). The `bellui/test`
  helpers that simulate the user's input (`Tap`, `Drag`, `Scroll`, `Type`,
  `Compose` and the rest) now move `bellui.LastUserActivity()` forward, as the
  real drivers do. `MoveMouse` and calling a widget's method directly do not,
  and `test.NewApp` starts it back at the zero time.
* **An app can tell when the user last touched, scrolled or typed**
  ([#1108](https://github.com/belluikit/bellui/issues/1108)).
  `bellui.LastUserActivity()` returns the time of the last user input in any
  window, for idle timers: go back to a home screen, dim or lock after a
  while untouched. Every driver records it as input arrives, before any
  widget sees it, so a scroll inside a list counts though the list reports
  nothing. Moving the mouse without a button held does not count, nor do
  animations or a scroll coasting after the finger lifts. Actions a screen
  reader performs through the accessibility API are not counted yet
  ([#1109](https://github.com/belluikit/bellui/issues/1109)).
* **`canvas.Raster` can show a video frame as it was decoded**
  ([#1107](https://github.com/belluikit/bellui/issues/1107)). `SetYCbCr` takes
  Y'CbCr planes (`image.YCbCr`) with their colour matrix (BT.601, BT.709,
  BT.2020) and range. The WebGPU painter uploads the planes, 1.5 bytes a pixel
  at 4:2:0 instead of 4, and converts them on the GPU; the GL and software
  painters convert on the processor, by the same matrix and range.
  Experimental: the shape follows x/mmedia's needs and may change.
* **`theme.NotificationsIcon`**
  ([#1104](https://github.com/belluikit/bellui/issues/1104)): Material's
  outlined notifications bell, themed like the rest of the set, for a header
  that shows notices waiting.
* **List and grid rows, tree rows, menu items, sortable table headers and file dialog items show a pressed state**
  ([#1091](https://github.com/belluikit/bellui/issues/1091)). A tap on one of
  them used to register with no sign that it did. Each now shows the MD3
  pressed state from the press to the release, like `Button`: a ripple that
  fills the row and fades after the release. A touch that turns into a scroll
  ends it, so a fling over a list leaves no row pressed. A tree branch's
  expand icon shows a circle of its own.
* **Navigation bar, rail and drawer items and tabs show a pressed state**
  ([#1091](https://github.com/belluikit/bellui/issues/1091)). A navigation
  item shows it on its indicator pill, in its icon's colour; a tab fills the
  tab in its label's colour, and a tab's close button shows a circle of its
  own.
* **Checkboxes, radio buttons, switches and other small round controls show a pressed state**
  ([#1091](https://github.com/belluikit/bellui/issues/1091)). A check box,
  radio button or switch shows it as a circle around the box or the thumb,
  in Primary when it is selected, wherever on the control the press lands.
  Date picker days, the password field's reveal button, theme swatches,
  colour picker swatches and an inner window's frame buttons show it too.
* **Chips, FABs, sign-in buttons, links, selects and the time picker's fields show a pressed state**
  ([#1091](https://github.com/belluikit/bellui/issues/1091)). Each shows the
  MD3 pressed state from the press to the release. An input chip's delete X
  shows a circle of its own, and a link shows it around its text only.
  `Select` used to run a ripple only after the release; it now uses the same
  pressed state as the rest.
* **`bellui.Release(obj)`**
  ([#1083](https://github.com/belluikit/bellui/issues/1083)): an app that
  switches pages by replacing a container's children, instead of calling
  `SetContent`, calls it with the page it dropped. The next frame then lets go
  of the page's renderers, canvas records and textures, as `SetContent` does
  for the content it replaces; they used to stay until a paint at least a
  minute later, which an idle app does not draw. A focused widget on the
  dropped page loses the focus with or without it
  ([#1089](https://github.com/belluikit/bellui/issues/1089), below). A driver
  provides it through the optional `ReleasingDriver`.
* **`AppTabs.DragToSelect` lets users drag along the tab titles to move the selection indicator**
  ([#1080](https://github.com/belluikit/bellui/pull/1080)). The indicator
  follows the pointer, fitting each tab as it passes over it, and the release
  selects the nearest enabled tab. Tapping a title still selects it. It is off
  by default.
* **`analytics.Reset` forgets the app's identity at sign-out**
  ([#1076](https://github.com/belluikit/bellui/issues/1076)). It clears what
  `Tracker.Identify` set and starts a new session ID, so later events are
  anonymous and not on the same PostHog person as the ones before sign-in.
  It sends nothing, works without consent, and leaves events already queued
  under the identity they were recorded with. Before, `Identify("")` was the
  only way back: it sent a `$identify` with the session ID and kept that ID.
* **`bellui.IsOnScreen(obj)`**
  ([#1061](https://github.com/belluikit/bellui/issues/1061)): reports whether
  an object is drawn, so that work done on its own clock can be skipped while
  it is not: on a tab that is not selected, under a hidden container, or in a
  window that is not shown. It turns false as soon as an ancestor is hidden,
  and true as soon as it is shown or the tab selected again, before the frame
  that draws it, so that frame shows the work done on the tick in between
  ([#1069](https://github.com/belluikit/bellui/issues/1069)); an object
  scrolled out of view still counts as on screen. A driver provides
  it through the optional `OnScreenDriver`. `ProgressBarInfinite` and
  `Activity` use it to skip their animation ticks while out of sight.
* **x/mmedia: `WithOnSeek` tells an app about every seek, with the position before and after**
  ([#1051](https://github.com/belluikit/bellui/issues/1051)). A drag on an
  `AudioPlayer`'s seek bar went straight to its `AudioPlayback`, and nothing
  told the app. The callback runs once per seek, whoever asked for it: the
  seek bar (on release) or the app's own `Seek`. It runs before the time
  update for the new position, so an app can tell that update from playback.
  It works on `AudioPlayback`, `MediaPlayer` and `VideoPlayer`. Stop's
  rewind and a loop's restart are not seeks, and a live source cannot seek.
* **`auth.Authenticate` signs in on phones, with the platform's own sign-in**
  ([#1042](https://github.com/belluikit/bellui/issues/1042)). It used to fail
  on iOS and Android, where there is no browser to open and no loopback
  redirect the providers accept.
  * `"apple"` on iOS shows the Sign in with Apple sheet. The app needs the
    `com.apple.developer.applesignin` entitlement in
    `ios/Entitlements.plist`. Without a `ClientID`, the audience checked is
    the app's bundle ID.
  * `"google"` on Android uses Credential Manager. The app ships its libraries
    in `android/libs`; `hack/signinprobe/android-libs.txt` lists the set.
    `ClientID` is the Web client ID.
  * `"google"` on iOS runs the PKCE flow in `ASWebAuthenticationSession`.
    `ClientID` is the iOS client ID, and the redirect is its reversed-ID
    scheme.

  Each verifies the ID token as the desktop flow does: the signature against
  the provider's published keys, then the issuer, audience, expiry and nonce.
  Other providers return an error on phones. `OIDCResult.AuthorizationCode`
  carries the code Apple's sheet returns for the app's server.
  `auth.ErrCancelled` reports a user who closed the sheet. `widget.AuthButton`
  needs no change and passes it to `OnError`.
* **`lang.Fill`** ([#1041](https://github.com/belluikit/bellui/issues/1041)):
  fills a string's `{Name}` placeholders by the rules `LocalizeKey` uses, without
  a catalog lookup, so code that formats outside the catalog can follow the same
  rules instead of keeping its own copy.
* **`bellui.AbsolutePositionForPoint` and `bellui.PositionForAbsolutePoint` map a point of an object to where it is drawn, and back**
  ([#1003](https://github.com/belluikit/bellui/issues/1003)). They follow the
  object's transform and its ancestors' (`core.Transformable`), so a popup
  anchored to a widget inside a moved or tilted SwipeArea card opens next to
  where the widget is drawn. The toolkit's own popups, menus, tooltips and
  touch scrolling now use them. `Driver.AbsolutePositionForObject` is
  unchanged: it still returns the position from layout and ignores
  transforms. A driver provides the mapping through the optional
  `PositionMappingDriver` interface; without it the functions fall back to the
  layout position.
* **`layout.NewAspectStackLayout`**
  ([#993](https://github.com/belluikit/bellui/issues/993)): stacks its objects in
  the largest box of a given width/height ratio that fits, centred; 1 is a square.
* **Container.ClipCornerRadius clips a container's children to rounded
  corners** ([#991](https://github.com/belluikit/bellui/issues/991)). With
  ClipToBounds set, children are cut to a rounded rectangle of that radius, as
  a Card cuts its content; without ClipToBounds it does nothing. The GL
  painter's rounded clips do not clip on macOS yet, for containers and widgets
  alike (#990); the default WebGPU painter does.
* **`SwipeArea` can be a card that follows the finger**
  ([#989](https://github.com/belluikit/bellui/issues/989)). With
  `Follow` set, the content moves with a drag and tilts a few degrees the way
  it goes. A release a fifth of the way across, or a flick, carries it off
  that side; `OnSwiped` runs and the content is back in place for the next
  item. Anything shorter springs back. `OnSwipeProgress` reports how close
  the card is to a swipe, for a hint as it leaves. Taps still reach the
  content. Without `Follow`, `SwipeArea` behaves as before.
* **x/tables: DataGrid.OnVisibleRowsChanged reports the display rows in
  view** ([#983](https://github.com/belluikit/bellui/issues/983)), whenever
  scrolling, a resize or new data changes them, so an app that loads rows in
  pages can fetch the next page as the listener nears the end. An empty grid
  reports 0, -1.
* **`widget.WheelPicker`: a wheel of items to spin through**
  ([#977](https://github.com/belluikit/bellui/issues/977)), as iOS picker
  wheels and Android's NumberPicker do. A drag or fling spins it, it settles
  with one item centred, and a tap centres an item. Items away from the centre
  shrink and fade. It is vertical or horizontal, and `Wrap` makes it a ring
  instead of stopping at the ends. `OnChanged` fires once per settled change.
  Screen readers adjust it by one item and read the selected item's label.
* **`container.Opacity`: draw any content translucent** ([#977](https://github.com/belluikit/bellui/issues/977)).
  Everything in it is drawn at the given opacity, nested containers
  multiplying, on desktop and mobile alike. A widget can do the same by
  implementing `core.OpacityGroup`.
* **`widget.SwipeArea`**
  ([#970](https://github.com/belluikit/bellui/issues/970)): holds one object
  and reports a swipe across it, left, right, up or down.
* **`theme.BookmarkIcon` and `theme.BookmarkBorderIcon`**
  ([#968](https://github.com/belluikit/bellui/issues/968)): a filled and an
  outlined bookmark, for a Save button.
* **An icon can be tinted with a colour field**
  ([#952](https://github.com/belluikit/bellui/issues/952)). `widget.Icon`
  has a `Color` field. Set it and the icon is drawn in that colour whatever
  the theme, and it stays tinted when its resource changes. nil, the default,
  draws the resource as given. An icon that is not an SVG draws unchanged.
* **An icon can be tinted with any colour**
  ([#939](https://github.com/belluikit/bellui/issues/939)).
  `theme.NewColoredResource` only took a theme colour name, so an app could
  not draw an icon in a colour of its own, such as one that stands out
  against artwork behind it. `theme.NewColorizedResource(src, color)` tints
  an SVG icon with a fixed colour that stays the same when the theme
  changes. A themed icon is tinted from its original SVG, and a resource
  that is not an SVG is returned unchanged.
* **`widget.Icon` can be drawn larger than the theme's icon size**
  ([#937](https://github.com/belluikit/bellui/issues/937)). An icon always
  took the theme's inline icon size, so it couldn't be the centrepiece of an
  area. The new `IconSize` field sets its width and height in dp. Zero, the
  default, keeps the theme's size, so existing icons are unchanged.
* **layout: flex boxes can centre a shorter child across the row or column**
  ([#921](https://github.com/belluikit/bellui/issues/921)). A child shorter
  than its `FlexHBoxLayout` row was always stretched to the full height, or
  pinned to the top when `MaxHeight` capped it, so a 56 dp button next to a
  96 dp one could only sit at the top. The new `CrossAlign` field keeps each
  child at its natural height and puts it at the top (`CrossStart`), centre
  (`CrossCenter`) or bottom (`CrossEnd`); `FlexVBoxLayout` does the same
  across a column. The default, `CrossStretch`, is the behaviour so far.
* **x/tables: a column can have a blank header**
  ([#918](https://github.com/belluikit/bellui/issues/918)). Set
  `ColumnDef.HideHeaderText` for a column whose cells say what it is, such as
  a column of play icons; before, an empty `HeaderName` always fell back to
  `Field`, and it still does. Only the painted text goes: screen readers,
  export, the filter popup and group-aggregate labels still use the column's
  name, and the header still sorts and resizes.
* **widget: IconButton sizes**
  ([#915](https://github.com/belluikit/bellui/issues/915)). `IconButton`
  gains `ButtonSize`, with the Material 3 Expressive icon button sizes
  (container / icon, dp): `IconButtonSizeExtraSmall` 32 / 20,
  `IconButtonSizeSmall` 40 / 24, `IconButtonSizeMedium` 56 / 24,
  `IconButtonSizeLarge` 96 / 32 and `IconButtonSizeExtraLarge` 136 / 40. A
  media player can now make its play button larger than the controls
  around it. The zero value, `IconButtonSizeDefault`, still takes both
  sizes from the theme, so existing buttons and dense themes look as
  before. The corners stay fully round at every size.
* **theme: heart icons for a Like button**
  ([#912](https://github.com/belluikit/bellui/issues/912)). `FavoriteIcon` is
  a filled heart and `FavoriteBorderIcon` an outlined one, themed like the
  other icons.
* **x/mmedia: audio playback with no widget**
  ([#881](https://github.com/belluikit/bellui/issues/881)). `AudioPlayback`
  (`NewAudioPlayback`, `NewAudioPlaybackURL`) plays, pauses, seeks, stops
  and loops audio with no widget, window or app. A song can now keep
  playing while screens are rebuilt or left. `NewAudioPlayerFor` shows an
  `AudioPlayback` with transport controls, and `AudioPlayer.Detach` lets
  go of it. Neither, nor closing such a widget, interrupts playback.
  `NewAudioPlayer` and `NewAudioPlayerURL` work as before: the widget owns
  its playback, and `Close` closes it. `AudioPlayer.Playback` returns the
  playback a widget shows.
* **`event.DragClaimer`: a draggable widget can take a touch drag in some directions only**
  ([#662](https://github.com/belluikit/bellui/issues/662)). `ClaimsDrag(delta)`
  is asked when a touch drag starts, innermost widget first, and the first one
  that claims it gets the drag; the rest go on to the widgets around it. A
  `Draggable` that does not implement it takes every drag, as before. A drag
  that follows a long-press is not offered, and neither is a mouse drag.

### Changed

* **x/mmedia requires goffmpeg v0.13.0 and goffmpeg-libs v0.10.0**
  ([#1237](https://github.com/belluikit/bellui/pull/1237)), from v0.10.0 and
  v0.8.0. VP9, AV1 and Opus now play in every codec set, and the audio-only
  set (`goffmpeg_novideo`) plays AAC. On Android and iOS, H.264 and AAC decode
  only through the platform's decoders, so a stream they refuse (10-bit or
  High 4:4:4 H.264) no longer plays on a phone. The README's codec-set table
  now says what each set opens: the desktop media set opens everything FFmpeg
  decodes.
* **Removing the selected tab reports the new selection**
  ([#1204](https://github.com/belluikit/bellui/issues/1204)). When `Remove` or
  `RemoveIndex` removed the selected tab of an `AppTabs` or `DocTabs`, the tab
  that took its place was reported through `OnSelected` only when the removed
  tab was the last one; removing any other tab changed the selection silently.
  Now every such removal calls `OnUnselected` with the removed tab and then
  `OnSelected` with the new one (only `OnUnselected` when it was the only tab),
  as selecting a tab does. This includes closing a `DocTabs` tab.
* **In a right-to-left layout, `NavigationDrawer` opens on the right**
  ([#1171](https://github.com/belluikit/bellui/issues/1171)). It used to open
  on the left whatever the direction. The default side is now the start edge,
  which is the right in a right-to-left layout. Left-to-right apps see no
  change.
* **`NavigationDrawer` slides in from its edge when animations are on**
  ([#1171](https://github.com/belluikit/bellui/issues/1171)), as `SideSheet`
  does. It used to appear in place. With animations off it still does.
* **x/mmedia: a `VideoPlayer` keeps playing when bellui rebuilds its
  renderer** ([#1145](https://github.com/belluikit/bellui/issues/1145)).
  bellui destroys and recreates the renderer of a widget it still shows, and
  the video player's renderer closed the player when destroyed, so a playing
  video froze on its last frame after about a minute (on Android sooner)
  with no `OnEnd` or `OnError`. The renderer no longer closes it. Call
  `VideoPlayer.Close` when you are done with a player, as for every other
  mmedia widget: nothing else closes it, and one left unclosed keeps its
  decoder.
* **An SVG image out of sight is rasterized when it is first drawn, not when
  it is laid out** ([#1137](https://github.com/belluikit/bellui/issues/1137)).
  A `canvas.Image` from an SVG file or resource rasterized itself at every
  size it was laid out at, on the main goroutine, even under a hidden
  container: an app with 22 hidden SVG layers spent 4.5 s of CPU in its first
  10 s on a phone. While `bellui.IsOnScreen` reports it out of sight, its
  pixels are now made when a painter first draws it. Its `Image` field stays
  as it was until then, so code that reads `Image` after laying out a hidden
  SVG image gets the old pixels, or nil.
* **x/mmedia requires goffmpeg v0.9.0, which links FFmpeg as shared libraries in two codec sets**
  ([#1101](https://github.com/belluikit/bellui/issues/1101)). The default
  build plays MP3, WAV, MP4 with H.264 and AAC, and HLS; `-tags
  goffmpeg_novideo` plays MP3 and WAV only, with less to ship. FLAC, Ogg,
  Opus, HEVC, VP9 and other formats no longer open. An app now has to ship
  FFmpeg's libraries, which `bellui package` does on desktop and, from
  [#1122](https://github.com/belluikit/bellui/issues/1122), on Android and
  iOS.
  It brings goffmpeg-libs v0.6.0.
* **`test.Theme` and `test.NewTheme` define every theme size**
  ([#1079](https://github.com/belluikit/bellui/issues/1079)). Both lacked
  `SizeNameTabContentMargin`, and `test.NewTheme` also lacked the four window
  button and title bar sizes. A widget asking for one logged an error and laid
  out with 0. Tab containers now leave the content margin (12 in `test.Theme`,
  18 in `test.NewTheme`), and dialogs drawn with `test.NewTheme` show their
  title bar buttons. Golden images of either move, in your tests as in
  bellui's.
* **`bellui.DoAndWait` documents its macOS 26+ latency**
  ([#1033](https://github.com/belluikit/bellui/issues/1033)). On macOS 26 and
  later AppKit delivers a wake from another thread late, on a grid of about
  7 ms, so back-to-back `DoAndWait` calls from one goroutine run at about 145
  a second. This is an accepted platform limit: batch work into one call.
* **On a phone or tablet, dragging a finger over selectable text scrolls the page instead of selecting**
  ([#986](https://github.com/belluikit/bellui/issues/986)). This is what
  native selectable text views do, and matches text fields
  ([#801](https://github.com/belluikit/bellui/issues/801)). It applies to a
  `Label` or `RichText` with `Selectable` set. To select by touch, long-press
  (a drag that follows extends the selection) or move the selection handles.
  Mouse drags still select.
* **Android: an animating app uses less CPU per frame**
  ([#967](https://github.com/belluikit/bellui/issues/967)). Under the default
  WebGPU painter, every frame was handed to the platform main loop and back
  before the next one, parking and waking two threads 60 times a second. The
  frame is already on screen by then, so it now skips that round trip. A 4×4
  rectangle animating at 60 fps went from ~37% to ~31% of a core on a Pixel 9a,
  still at 60 presented frames a second.
* **x/mmedia requires goffmpeg v0.7.1**
  ([#955](https://github.com/belluikit/bellui/pull/955)). After an
  interrupt, every seek and read now fails, where v0.7.0 could rarely let an
  interrupted seek report success. It brings goffmpeg-libs v0.3.5.
* **Bellui now needs Go 1.26.2 or newer**
  ([#948](https://github.com/belluikit/bellui/pull/948)). The PXF library
  bellui reads and writes its files with, `trendvidia/protowire-go`, moves to
  v1.16.0, which requires Go 1.26.2, so every bellui module now declares it.
* **x/mmedia: time updates stop while nothing is playing**
  ([#879](https://github.com/belluikit/bellui/issues/879)). `WithOnTimeUpdate`
  fired every 100 ms while paused or after the end, for as long as the player
  stayed open, reporting the same position each time. It now fires every
  100 ms only while playing, plus once on Pause, once on each Seek (paused or
  not) and once at the end. An app that used the idle updates as a heartbeat
  needs a timer of its own.
* **x/mmedia: requires goffmpeg v0.6.1**
  ([#857](https://github.com/belluikit/bellui/pull/857)). MediaPlayer now
  plays songs with embedded cover art as audio, as AudioPlayer already did;
  before, it took the cover for a one-frame video and ended almost at once.
  The last frames of a video are no longer dropped, resampled audio keeps
  its last samples and no longer lets a few samples from before a seek
  through, and the Windows library loads without MinGW. purego builds pick
  up goffmpeg-libs v0.3.3 automatically.
* **x/mmedia on iOS: audio keeps playing in the background**
  ([#845](https://github.com/belluikit/bellui/issues/845)). x/mmedia now sets
  the audio session to the Playback category, so audio continues when the app
  is in the background or the screen locks, as long as the app declares
  `UIBackgroundModes` `audio` in its `ios/Info.plist`. It also plays through
  the silent switch now; before, iOS's default category stopped it in both
  cases.
* **x/mmedia: FFmpeg's warnings no longer print on stderr**
  ([#844](https://github.com/belluikit/bellui/pull/844)). Players printed
  lines such as `[aac @ 0x…] Could not update timestamps for discarded
  samples` while playing ordinary files. x/mmedia now requires goffmpeg
  v0.6.0, which sets FFmpeg's log to errors only; errors still print, and
  `goffmpeg.SetLogLevel(goffmpeg.LogWarning)` brings the warnings back.
* **On a phone or tablet, dragging a finger over a text field's text scrolls it instead of selecting**
  ([#801](https://github.com/belluikit/bellui/issues/801)). This is what native
  text fields do. A multi-line `Entry` scrolls its own text, and once the text
  cannot move that way the drag scrolls the page around it; a `RichEntry`
  leaves the drag to the page. To select by touch, long-press (a drag that
  follows extends the selection) or move the selection handles. Mouse drags
  still select.
* **x/mmedia: video playback allocates nothing per frame**
  ([#431](https://github.com/belluikit/bellui/issues/431)). Each decoded frame
  used to be converted into a new full-size image and then copied into the
  player's frame pool: about 250 MB/s of garbage at 1080p30. The decoder now
  converts straight into a pool frame. Playing 1080p for 8 s peaked at 291 MB
  instead of 458 MB, and a frame the pool has no room for is now dropped before
  it is converted, not after. Inside the module, the internal `Source`
  interface changed with it: the video callback receives a `VideoFrame` to
  read into a buffer of its own, valid only during the call.
* **x/mmedia: a live capture queues 3 frames ahead, not a memory-sized
  queue** ([#431](https://github.com/belluikit/bellui/issues/431)). A camera
  produces frames only in real time and skips the pre-roll, so the 16 queued
  frames it got at 1080p (149 MB) bought nothing but memory and, once backed
  up, latency. A file or stream keeps the queue sized by memory.

### Fixed

* **x/mmedia: after a pause on iOS, the lock screen shows ▶**
  ([#1242](https://github.com/belluikit/bellui/issues/1242)). A paused
  Output left the iOS audio device running, and iOS shows ⏸ for as long as
  it runs, so the next lock-screen press paused again and resuming took two
  presses. The device is now suspended while nothing plays, as it already was
  on Android, and the next Play resumes it, also from the background.
* **A NavigationDrawer on a screen narrower than 360 pt reaches its edge**
  ([#1238](https://github.com/belluikit/bellui/issues/1238)). On such a
  screen, for example an iPhone with Display Zoom on Larger (320 pt), an
  end-side drawer stopped about 40 pt short of the right edge, and a
  start-side drawer ran off its own. The drawer is now at most the screen
  width less 56 pt, so it sits against its edge and leaves a strip of scrim
  to tap. Wider screens keep the 360-pt drawer.
* **TreeView drag-to-reorder drops on the row under the pointer**
  ([#1229](https://github.com/belluikit/bellui/issues/1229)). The drop row
  was read from the pointer's position in the window, as if the tree started
  at the window's top, so a tree under a toolbar or an entry dropped rows
  that far away from the pointer. After `ScrollTo`, `ScrollToTop` or
  `ScrollToOffset`, the tree also kept the old scroll offset for the drop
  row and for `GetScrollOffset`, until the user scrolled.
* **x/mmedia: changing songs, pausing and seeking no longer click**
  ([#1228](https://github.com/belluikit/bellui/issues/1228)). Playback
  stopped, started and jumped at full level, so the wave jumped to or from
  zero in a single sample, which is heard as a click. Each of these now fades
  over about 8 ms. Because the fade has to be heard first, `Pause` and `Stop`
  return a little later: about 33 ms and 23 ms on a Mac.
* **x/mmedia: on Android, the next song no longer starts with the end of the
  last** ([#1228](https://github.com/belluikit/bellui/issues/1228)). Android's
  audio device is suspended while nothing plays (#1052), and a suspended device
  kept the sound it had been sent and not yet played. It played that sound at
  the start of the next song, after cutting the fade off with a click. Pause
  and Stop now let the device play the fade out first, and a suspend discards
  anything left. x/mmedia now uses `belluikit/oto`, Bellui's fork of oto,
  which adds that discard (`Context.Flush`) and tells it what the device has
  played.
* **An extended FAB whose text is cleared keeps its pressed state**
  ([#1225](https://github.com/belluikit/bellui/issues/1225)). Setting `Text`
  to `""` on a drawn extended FAB left out the press ripple when the renderer
  rebuilt its objects, so the standard FAB it became showed no pressed state.
* **A widget disabled while it has the keyboard focus gives the focus up**
  ([#1221](https://github.com/belluikit/bellui/issues/1221)). The focus
  manager already refused focus to a disabled widget and Tab skipped it, but
  `Disable()` on the focused widget, or on a widget holding the focused one
  (a `FontPicker`'s select, say), left the focus there. Every widget built on
  `DisableableWidget`, and `Slider` and `RangeSlider`, now drop it.
* **A `container.Scroll` set to `ScrollNone` ignores a drag delivered to it**
  ([#1217](https://github.com/belluikit/bellui/issues/1217)), as it already
  ignored the wheel. On mobile builds `Scroll.Dragged` moved the content
  whatever the direction; a driver that asks `ClaimsDrag` first never sent it
  such a drag, but a test or a caller delivering one directly did. A disabled
  `DataGrid` turns its body scroller off this way.
* **A disabled `FAB` looks disabled**
  ([#1214](https://github.com/belluikit/bellui/issues/1214)). It refused taps
  but kept its colours and its hover layer; it now draws MD3's disabled
  container and content colours, as `Button` does.
* **A tap on an `AuthButton` no longer hangs the app.** Since the press
  feedback of #1091, `AuthButton.Tapped` took its own lock twice, so the first
  tap on a drawn button blocked the main goroutine.
* **Wrapping text in a form's label column keeps its width**
  ([#1202](https://github.com/belluikit/bellui/issues/1202)). A word-wrapping
  or truncating label in a `FormLayout`'s label column collapsed to one
  character wide. The label column now widens to the label's text on one line,
  up to half the form's width, and wraps or truncates the label beyond that, so
  a long label never squeezes the field beside it. `widget.Form` is unchanged.
* **Removing a tab before the selected last tab keeps the selection**
  ([#1201](https://github.com/belluikit/bellui/issues/1201)). In `AppTabs` and
  `DocTabs`, `RemoveIndex` or `Remove` of a tab before the selected one moved
  the selection to the previous tab when the selected tab was the last, and
  fired `OnSelected` for a tab the user had not changed to. The same tab now
  stays selected and nothing fires.
* **Wrapping text in `RowWrapLayout` keeps its width**
  ([#1199](https://github.com/belluikit/bellui/issues/1199)). A word-wrapping or
  truncating label in a row-wrap flow collapsed to one character wide, and made
  every row as tall as its column of letters. It now gets its text on one line
  when that fits beside the objects before it, and otherwise a row of its own,
  wrapping at the flow's width. Each row is now as tall as its own tallest
  object, rather than every row as tall as the tallest object in the flow.
* **Wrapping text in `Center` or an aligned column keeps its width**
  ([#1198](https://github.com/belluikit/bellui/issues/1198)). A word-wrapping
  or truncating label in `CenterLayout`, or in a `FlexVBoxLayout` whose
  `CrossAlign` is start, centre or end, collapsed to one character wide, its
  text running down the screen. It now gets its text on one line when that
  fits, and wraps or truncates at the container's width when it does not, as
  it does in a horizontal box since #1195.
* **Wrapping text beside another widget keeps its width**
  ([#1195](https://github.com/belluikit/bellui/issues/1195)). In a horizontal
  box, an unstretched word-wrapping or truncating label collapsed to one
  character wide, its text running down the screen. `HBoxLayout` and
  `FlexHBoxLayout` now give it its text on one line while the row has room,
  and wrap or truncate it only when the row runs out, with the widgets after
  it still beside it. The new optional interface `core.FitWidther` says what
  width an object would like; `Label` and `RichText` implement it, `Entry`
  does not.
* **The software painter draws a rotated or scaled object whole**
  ([#1192](https://github.com/belluikit/bellui/issues/1192)). Under a scale,
  rotation or skew it drew no `BoxShadow` and no `Scene3D` at all, and cut a
  stroke, a thick line or a text wider than its box at the object's bounds.
  This painter draws `test` captures and headless renders. It now draws each
  object into a layer covering everything the object paints, the same box
  partial repaint uses.
* **A clipping container cuts a transformed child in the software painter**
  ([#1190](https://github.com/belluikit/bellui/issues/1190)). An object scaled
  or rotated past its clipping container's bounds was drawn whole, outside
  them; it is now cut at them, as the WebGPU painter already did.
* **Resizing an SVG `canvas.Image` no longer reads and parses its source
  again** ([#1183](https://github.com/belluikit/bellui/issues/1183)). It is
  rasterized at the new size from the SVG it already parsed, as long as `File`
  and `Resource` still name the same source; `Refresh` still reads it afresh.
  A `WheelPicker` of SVG items resizes them on every frame of a drag, and the
  re-reading cost about 4% of a phone's CPU there.
* **A spinning `WheelPicker` no longer redraws its items' pixels on every
  frame** ([#1183](https://github.com/belluikit/bellui/issues/1183)). It
  shrank its side items by resizing them, and a resized image is drawn again
  from its pixels (an SVG rasterized again) and uploaded as a new texture.
  Items now keep their size and are drawn scaled about their centres, so a
  spin moves textures the GPU already has. On a mid-range phone, dragging a
  wheel of image items took half the CPU it did. An item's `Size()` is now its
  unscaled size; `ShrinkTo` still sets how small it is drawn.
* **A row a List, GridWrap, Table, Tree or TreeView recycles gives up the
  focus at once** ([#1175](https://github.com/belluikit/bellui/issues/1175)).
  A focused field in a row that scrolled out of view kept the focus until the
  next frame. If the widget laid itself out again before that frame, it could
  hand the same row widget out for another item, and the keys typed next
  edited that item. A row now loses the focus when it goes back to its pool.
  This is the #1089 rule (a row scrolled fully out of view loses the focus),
  applied without waiting for a frame.
* **A scroll over a pop-up's scrim no longer scrolls the content beneath it**
  ([#1173](https://github.com/belluikit/bellui/issues/1173)). A tap there was
  already stopped, but a mouse wheel (desktop) or a two-finger pan (touch)
  fell through to the window's content whenever nothing in the pop-up could
  scroll at that point. Scrolls now follow the rule taps do: the topmost
  pop-up that does not pass input through stops them, modal or not. A Toast or
  Snackbar still lets them through, and so does the strip above a
  `NavigationDrawer`'s `Top`.
* **A header above a drawer opened below it takes the keyboard and is read by
  screen readers** ([#1172](https://github.com/belluikit/bellui/issues/1172)).
  With a `NavigationDrawer` open below `Top`, a field in the header now takes
  the focus and the keys typed after it, and Tab visits the header's controls,
  then the drawer's. Screen readers reach the header's controls too. Nothing the
  drawer's scrim covers is reached by either. On desktop, screen readers no
  longer reach the content beneath any modal pop-up (a dialog, a sheet), which
  matches mobile and how taps already behaved; a Toast or Snackbar above it
  stays reachable.
* **x/mmedia: a seek while paused shows the frame it lands on**
  ([#1162](https://github.com/belluikit/bellui/issues/1162)). Rarely, a seek
  made while a video was paused moved the time and the seek bar but left the
  picture on the old frame until Play: the decoder could look in the middle
  of the seek, take the request for the paused frame, and decode it before
  the source had moved. It now waits for the seek to land first.
* **A lost GPU device no longer aborts the app**
  ([#1150](https://github.com/belluikit/bellui/issues/1150)). When the GPU
  device was lost (a driver reset, seen on an Android phone),
  wgpu-native aborted the process inside the next frame's surface acquire,
  before bellui could see an error. The WebGPU painter now checks for the loss
  at the start of each frame, skips that frame, and makes a new device for the
  next one, redrawing everything with it. Requires belluikit/webgpu with
  `Device.Lost`.
* **A widget wrapper standing in the tree for the widget it embeds is
  reported** ([#1146](https://github.com/belluikit/bellui/issues/1146)). A
  type that embeds a widget built by its constructor (`struct{ *mmedia.VideoPlayer }`,
  `struct{ *widget.Label }` with `NewLabel`) and is put in the tree in the
  widget's place got two renderers: one under the wrapper, which drawing
  kept, and one under the widget, which its own methods used and which was
  destroyed while it was still shown. A playing video stopped for good that
  way. bellui now logs the case once per pair of types, saying how to fix it:
  put the widget itself in the tree, or build it without its constructor and
  call `ExtendBaseWidget` with the wrapper. bellui's lookup that was meant to
  fold such a wrapper onto its widget never ran, and is removed.
* **bellui builds on Go 1.27.4**
  ([#1140](https://github.com/belluikit/bellui/issues/1140)). Go 1.27.4 refuses
  cgo libraries that carry LLVM bitcode, or that are linked with
  `-l:filename`, so the GPU packages stopped building on macOS and x/mmedia
  stopped building on Linux. bellui now requires webgpu v1.2.3, and x/mmedia
  goffmpeg v0.10.0, whose libraries Go 1.27.4 links. goffmpeg v0.10.0 also
  keeps every FFmpeg codec in desktop builds, so its desktop libraries are
  larger. webgpu v1.2.3 drops windows/386, which cgo could never link.
* **Headless captures fade what an `Opacity` holds**
  ([#1139](https://github.com/belluikit/bellui/issues/1139)). The software
  painter behind test images, `RenderHeadless` and Player's `--render` drew a
  `container.Opacity`'s children at full strength, so a red rectangle at
  opacity 0 was captured red. It now blends each draw by the group opacity as
  the GPU painters do. It does not dim disabled widgets, as the mobile driver
  does not.
* **Animating an `Opacity` no longer reloads the images under it every frame**
  ([#1138](https://github.com/belluikit/bellui/issues/1138)).
  `Opacity.SetOpacity` refreshed everything under it, so each `canvas.Image`
  reopened and re-read its file, re-parsed an SVG and had its texture rebuilt
  on every value an animation applied: on a phone, an animation of 38 fading
  SVG layers ran at about 100 % CPU. It now only redraws. `Opacity.Refresh()`
  still refreshes the content.
* **An SVG shape costs its own pixels, not the whole image's**
  ([#1137](https://github.com/belluikit/bellui/issues/1137)). The rasterizer
  under SVG images and vector shapes drew every path over the whole image, so
  a 2 px dot cost as much as a full page: 22 SVG layers took 13.9 s at 720 px
  and froze a phone at launch. Each path is now rasterized within its own
  bounds (0.33 s for the same layers). Images over 512 px may differ from
  before in anti-aliasing by rounding; smaller ones are unchanged.
* **The embedded (no-OS) driver records its loop as the main goroutine**
  ([#1132](https://github.com/belluikit/bellui/issues/1132)). It was the one
  driver that did not. A `bellui.DoAndWait` from code already running on the
  loop deadlocked it; it is now logged and run off the loop, as on the other
  drivers. `bellui.IsMainGoroutine` reports true on the loop. Built with
  `-tags mobile`, a wait from any goroutine no longer returns before its
  function ran.
* **iOS apps built with the iOS 27 SDK launch on iOS 27**
  ([#1117](https://github.com/belluikit/bellui/issues/1117)). iOS 27 stops an
  app built with its SDK at launch unless the app uses the scene life cycle;
  the user saw a black screen and the app closed. bellui's iOS runtime now has
  a window scene delegate, which creates the window, reports foreground and
  background, and receives opened URLs and Universal Links. It needs an
  Info.plist that declares the scene, which `bellui package` and `bellui
  release` now write, so repackage with an updated CLI. An app packaged by an
  older CLI keeps working as before on iOS 26 and earlier.
* **A snackbar's message wraps instead of running off the screen**
  ([#1106](https://github.com/belluikit/bellui/issues/1106)). A message wider
  than the window showed on one line, cut off at both edges. It now wraps at
  the width the window leaves inside the snackbar's margins, with the action
  button, if any, at the end. A message that fits on one line looks as
  before.
* **Word-wrapped text no longer breaks at a no-break space**
  ([#1099](https://github.com/belluikit/bellui/issues/1099)). A Label or
  RichText wrapped at U+00A0, U+2007 and U+202F like at any other space, so
  French text started a line with `:` or `»`, and a no-break space at the
  start of a line was dropped. Now a line breaks only at a breakable space;
  a run joined by no-break spaces that is wider than the line still breaks
  between characters, as an unbroken word does.
* **A focused widget removed from a container no longer keeps the focus**
  ([#1089](https://github.com/belluikit/bellui/issues/1089)). An app that swaps
  a page by changing a container (assigning `Objects`, `Remove`) instead of
  `SetContent` left the dropped widget focused, so keys typed after went to a
  widget no longer shown, and the page stayed in memory. It now loses the focus
  by the frame that shows the new content, without `bellui.Release`. A focused
  row a `List` scrolls fully out of view loses the focus the same way, since
  the list reuses that row for another item. Moving or hiding the focused
  widget, or selecting another tab, still keeps it. Each new screen also costs
  one full layout pass instead of two.
* **Buttons show that they were pressed**
  ([#1085](https://github.com/belluikit/bellui/issues/1085)). A tap on a
  `Button` showed a ripple only after the finger lifted. It started at 12%
  and faded as it grew, so a fingertip hid it until it was a few percent,
  and it was OnSurface on every variant. An `IconButton` showed nothing.
  Both now show the MD3 pressed state from the moment of the press: the
  button's content colour (OnPrimary on a filled button, Primary on a text
  or outlined one) at the theme's pressed opacity, spreading from the press
  point. After the release it covers the button and then fades, so a quick
  tap is seen. A touch that scrolls the list a button is in, or a pointer
  dragged off it, leaves no pressed state behind. With animations off, the
  state layer shows from press to release.
* **A replaced screen's images and their GPU textures are freed with the frame
  that shows the new screen**
  ([#1082](https://github.com/belluikit/bellui/issues/1082)). After
  `SetContent`, the texture cache kept each image of the old screen, its
  decoded pixels and its texture until the first frame at least a minute after
  it was last drawn, which an idle app does not draw. WebGPU's RepaintBoundary
  targets waited for frames the same way. They now go with the frame that
  shows the new screen, and no frame after it is needed; with the GL painter
  they go at the start of the next frame.
* **AppTabs draws its selection indicator under the selected tab in a right-to-left layout with overflowing tabs**
  ([#1080](https://github.com/belluikit/bellui/pull/1080)). It was drawn one
  overflow-button width before the tab.
* **DocTabs draws its selection indicator under the selected tab in a right-to-left layout**
  ([#1078](https://github.com/belluikit/bellui/issues/1078)). It was drawn one
  create-and-overflow-buttons width before the tab, and clipped as if the tab
  strip started at the edge of the bar.
* **Fonts are no longer parsed again, and kept, while an app runs**
  ([#1066](https://github.com/belluikit/bellui/issues/1066)). Under the
  default WebGPU painter, a text drawn from its cached layout does not look
  its fonts up, so the minute-long cache sweep forgot the parsed fonts while
  those layouts and the glyph atlas still used them. The next text shaped
  parsed a second copy, and both stayed: a phone app playing music grew from
  1.6k to 43k live parsed-font objects in an hour. A font now stays parsed
  once while anything holds it; one nothing holds is still released.
* **A dropped `ThemeOverride` frees its content without its window closing**
  ([#1065](https://github.com/belluikit/bellui/issues/1065)). A container
  under an override stayed in memory, with everything inside it, until its
  window closed. A phone app keeps one window, so it kept every screen it
  rebuilt with an override in it. The `ThemeOverride` now owns its scope: the
  scope lives while the override has a renderer, and a minute after it has
  none, or a minute after it is made if it is never shown.
* **A hidden file or resource `canvas.Image` no longer re-reads its source on
  every size query** ([#1062](https://github.com/belluikit/bellui/issues/1062)).
  An image with no size is never decoded, and `MinSize` used to reopen and
  re-read its file each time it was asked, which inside a `WheelPicker` was
  every frame (23% of a phone's CPU in one app). It now reads the source once
  to learn the aspect. An `ImageFillOriginal` image is decoded when layout
  gives it a size, instead of on the next `MinSize` call.
* **Something refreshing out of sight no longer redraws the window**
  ([#1061](https://github.com/belluikit/bellui/issues/1061)). An animation,
  video or live chart on a tab that is not selected, or under a hidden
  container, made the window draw a frame each time it refreshed: about 10 a
  second for an app's two animated glows, against 1 now. Its refreshes are
  still kept, so it is not shown stale when it comes back into view.
* **`AppTabs` and `DocTabs` stop rebuilding their tab bar on every layout**
  ([#1059](https://github.com/belluikit/bellui/issues/1059)). `AppTabs` made a
  new container for its tab buttons, and both refreshed every button, each
  time they were laid out or refreshed. In an app whose tabs were laid out on
  every 10 Hz tick, that added about 70 render-tree nodes a second. The bar
  now keeps its buttons and refreshes one only when its tab changed. With tabs
  in the overflow menu, `AppTabs` no longer hides and shows the overflow
  button while it measures, which cost a full layout pass on the next frame.
  An explicit `Refresh` still restyles every button.
* **A phone app no longer grows in memory for the rest of the session after it has been in the background once**
  ([#1058](https://github.com/belluikit/bellui/issues/1058)). After a
  background→resume the driver repaints every frame in full, and from then
  on every object added to the screen was kept, with its render-tree node,
  for the life of the window: DaySong on a Pixel 9a grew by about 8 MB
  every five minutes while a song played. A full-repaint frame now takes
  the nodes queued for a partial-repaint region, as a region frame does.
* **x/mmedia (Android): music no longer sounds like a phone call after one**
  ([#1052](https://github.com/belluikit/bellui/issues/1052)). When a call was
  answered, the audio stream was dropped and opened again at once, while the
  phone was still in call mode. The new stream kept a thin sound after the
  call. The audio device now rests while nothing plays, so the paused stream
  waits out the call and plays on as before. This also covers the end of a
  track. x/mmedia now requires oto v3.5.1, the version apps already got
  through player.
* **One snackbar at a time, and a fading pop-up no longer removes what was opened after it**
  ([#1038](https://github.com/belluikit/bellui/issues/1038)). Two
  `widget.ShowSnackbar` calls stacked two bars. Material 3 shows one, and
  `Snackbar.Show` now takes the canvas's current snackbar off first, whichever
  `Snackbar` showed it. Separately, when a pop-up's fade-out ended, everything
  added above it during the fade went with it: a dialog, toast or snackbar
  shown in those ~100 ms vanished. A fading pop-up now removes itself and only
  the overlays that were above it when it began to hide. A toast or snackbar
  removes only itself, so a dialog opened while one shows also survives it.
* **x/mmedia: mute and volume changes are heard at once**
  ([#1032](https://github.com/belluikit/bellui/issues/1032)). The volume was
  applied to audio as it was decoded, and the decoder runs up to a second
  ahead of playback, so a mute took about 1.2 s to be heard. It is now the
  audio player's own volume, applied as the audio is played.
* **Concurrent reads of a picked iOS file no longer race when it is read from
  memory** ([#1031](https://github.com/belluikit/bellui/issues/1031)). When a
  picked document cannot be opened by its path, it is read whole into memory
  on first use. Two `ReadAt` calls arriving first at the same moment each read
  it and wrote it without synchronisation. It is now read once.
* **Goroutines posting `bellui.Do` back to back no longer freeze the desktop
  loop** ([#1023](https://github.com/belluikit/bellui/issues/1023)). Each post
  woke the loop with its own native event, and four goroutines posting without
  pause added them faster than the native pump cleared them, so the pump never
  returned and work queued behind them, a `Quit` included, never ran. A wake
  is now posted only when none is already pending, and the loop runs work
  that is on its way to its queue instead of waiting for it natively.
* **Quitting no longer crashes when other goroutines are posting work**
  ([#1021](https://github.com/belluikit/bellui/issues/1021)). A `bellui.Do`
  from another goroutine during shutdown (the app's own `OnStopped` is one)
  could panic with `NotInitialized: The GLFW library is not initialized`, or
  with `send on closed channel`, and a `DoAndWait` posted then could never
  return. Shutdown now stops wakes before it ends GLFW, and stops posts
  before it closes the main queue.
* **A file picked on iOS is read from storage, not loaded into memory**
  ([#1020](https://github.com/belluikit/bellui/issues/1020)). The reader for a
  picked document loaded the whole file on its first read, so a video of a
  few GB needed that much memory and the app was killed. It now reads through
  the file while its security scope is held. Memory stays flat, seeking works
  as before (#848), and the reader is also an `io.ReaderAt`. If the file
  cannot be opened by its path, the reader logs that and loads it into memory
  as before.
* **No more "draw was refused" errors from a covered window on WebGPU**
  ([#1019](https://github.com/belluikit/bellui/issues/1019)). When macOS gave
  a window no surface (covered, or just shown), the desktop and mobile drivers
  still walked its content, and each rounded clip logged
  `Record called outside a frame`. Now a window with no open frame is not
  walked; it is painted on the existing retry once a frame begins.
* **An iOS app fills the screen with Display Zoom on**
  ([#1016](https://github.com/belluikit/bellui/issues/1016)). With Display
  Zoom set to Larger, an app was drawn about 1.26 times too large and its
  right side was cut off. Layout and drawing now use the screen's own pixels
  per point (`UIScreen.nativeScale`), as touches already did. This also fixes
  the iPhone 12 mini and 13 mini, whose downsampled screens left an unpainted
  strip along the right and bottom edges even without zoom. Other screens are
  unchanged with Display Zoom off.
* **Paths and rounded clips cut each other however they nest**
  ([#1015](https://github.com/belluikit/bellui/issues/1015)). A filled
  `canvas.Path`, or a path clip's content, inside a rounded clip (a `Card`, or
  a container with `ClipCornerRadius`) drew past the clip's corners and edges
  on WebGPU, and was not drawn at all on GL. A rounded clip or a path inside a
  path clip drew outside the path. Now each is cut by the clips around it, on
  both painters. Clips nest 14 deep; a deeper clip is cut by the one around it
  only, and is logged once.
* **A rounded clip inside another no longer turns off the outer one's rounded corners**
  ([#1012](https://github.com/belluikit/bellui/issues/1012)). Once the
  inner clip ended, anything drawn after it inside the outer clip showed in
  the outer's corners: for example content after an `Entry` in a `Card`, or
  in a `Container` with `ClipCornerRadius`. The same happened after a path
  fill or a path clip inside a rounded clip. Fixed for the WebGPU and GL
  painters. An inner clip that sticks out past the outer one is now cut by
  it too.
* **Selection handles follow a rotated or scaled text field on mobile**
  ([#1008](https://github.com/belluikit/bellui/issues/1008)). The selection
  handles, caret handle and loupe of an `Entry`, `RichEntry` or selectable
  `Label`/`RichText` under a rotation or scale (on the widget or a parent)
  sat off the text, and dragging a handle moved the selection along the
  wrong axis. Each point now goes through the widget's transforms, both
  ways. The handles and the loupe stay upright.
* **A scroll into content that just grew lands where it was asked**
  ([#1005](https://github.com/belluikit/bellui/issues/1005)). Scrolling a
  Scroll into content that had grown since its last layout, such as a data
  grid that was just given more rows, went back to the top when the content
  used to fit the view; only a second scroll moved it. The scroll now judges
  the offset by the content's new size.
* **A `RepaintBoundary` inside a rotated or scaled widget turns and scales with it**
  ([#1003](https://github.com/belluikit/bellui/issues/1003)). It used to draw
  its cached image unrotated and unscaled, for example inside a SwipeArea
  card while it tilts. While the transform does more than move it, the
  boundary now draws its content directly; it uses its cache again once the
  transform is back to a plain move.
* **A clip inside a rotated widget clips to its turned shape**
  ([#1003](https://github.com/belluikit/bellui/issues/1003)). A `ClipToBounds`
  container or a scroll inside a rotated or skewed widget clipped its content
  to the upright box around it, so the content showed in that box's corners,
  and could be tapped there. It now clips exactly to the turned rectangle,
  on the GPU painters, and taps there no longer reach the hidden content.
* **A transform moves, pivots and turns objects the same way on every painter**
  ([#997](https://github.com/belluikit/bellui/issues/997)). The WebGPU and GL
  painters turned each object about its own top-left and dropped any
  translation, so a `NewTranslation` did nothing, a `NewRotationAround` pivot
  was ignored, and the children of a transformed widget did not turn with it
  as one piece; the software painter dropped a transform that only translates.
  An object moved by a transform that only translates or scales was hit where
  it used to be, and a clipping container moved by a transform clipped where
  it used to be. Now
  drawing, hit-testing, clips and partial repaint all follow the documented
  `core.Transformable` product. `Driver.AbsolutePositionForObject`, a
  `RepaintBoundary` under a rotation and exact rectangle clips under a rotation
  still do not ([#1003](https://github.com/belluikit/bellui/issues/1003)).
* **Rounded clips clip under the GL painter (`-tags gl`)**
  ([#990](https://github.com/belluikit/bellui/issues/990)). Card, Entry and a
  `Container` with `ClipCornerRadius` drew their corners square: the GL
  painter draws into offscreen framebuffers that had no stencil buffer, so
  the stencil clip passed everything. The canvas and `RepaintBoundary`
  framebuffers now have one, and a rounded clip inside a `RepaintBoundary` is
  placed in the boundary's own space, as the default WebGPU painter does.
* **`WheelPicker` no longer panics when its items are set after it is shown**
  ([#984](https://github.com/belluikit/bellui/issues/984)). Adding items to a
  wheel that was already drawn and then selecting one without a `Refresh`
  crashed with "index out of range". The new items are now laid out at once.
  A wheel with no items also keeps a selection made before its items arrive,
  instead of resetting it to the first item on the next `Refresh`; it is
  clamped to the items once they are there.
* **bellui.Do and DoAndWait no longer stall for up to a second on a busy
  machine** ([#981](https://github.com/belluikit/bellui/issues/981)). The
  desktop loop could wake for posted work before the work reached the queue it
  drains, find nothing, and sleep a whole idle tick with the work waiting. It
  now counts posted work until it has run, and while any is outstanding waits
  at most a millisecond.
* **A clipped container that animates no longer leaves thin dark lines on
  phones** ([#975](https://github.com/belluikit/bellui/issues/975)). At a
  fractional scale (2.625 on a Pixel 9a), a partial repaint cleared its dirty
  region and then redrew a `ClipToBounds` container under a clip that could end
  one pixel row short of the cleared area, even where both ended at the same
  place. That row kept the background colour. Clips are now rounded edge by
  edge, so rects that share an edge share it in pixels too, in both the WebGPU
  and GL painters.
* **A widget or container shown after its window's first frame is laid out
  at once, and a widget hidden later gives up its space**
  ([#973](https://github.com/belluikit/bellui/issues/973)). One hidden since
  before the first frame was never placed, so showing it asked no window for a
  frame: it sat at size 0, a button's label hanging off the row's left edge,
  until something else redrew. Showing such an object now asks every window
  for a frame. A widget hidden later now has its parent laid out again, as a
  container or canvas object already did.
* **The WebGPU painter logs a draw it refuses**
  ([#958](https://github.com/belluikit/bellui/issues/958)). A draw the
  painter could not record vanished with nothing in the log. The causes
  were a uniform block too large for its slot, a pipeline that failed to
  build (a shader error), a draw outside a frame, or an unknown shader. Each
  refusal is now logged once per pipeline and reason, naming the shader and
  the cause, and is not repeated every frame.
* **The GL painter draws gradients with a shader too**
  ([#957](https://github.com/belluikit/bellui/issues/957)). The GL painter
  (the default on Linux and Windows desktops, and in any `-tags gl` build)
  now draws `LinearGradient` and `RadialGradient` with a fragment shader,
  as the WebGPU painter does since #956. An animated gradient no longer
  regenerates a CPU image and uploads it on every change. The result matches
  the CPU image to within 3/255 per channel. A gradient with more than six
  stops still takes the CPU path. So does every gradient on a driver that
  cannot build the shader, which logs why and keeps rendering everything
  else.
* **An animated gradient no longer costs a CPU image every frame**
  ([#956](https://github.com/belluikit/bellui/issues/956)). The WebGPU
  painter, the default on phones and macOS, draws `LinearGradient` and
  `RadialGradient` with a shader, computing each pixel's colour on the GPU.
  Before, every change regenerated the whole image on the CPU and uploaded
  it: two animated halos ran at about 11 fps on a Pixel 9a. The result
  matches the CPU image to within 3/255 per channel. A gradient with more
  than six stops still takes the CPU path, and the GL painter is unchanged.
* **Right-to-left: the extended FAB no longer draws its icon over its label**
  ([#945](https://github.com/belluikit/bellui/issues/945)). Under RTL the
  icon now sits on the right of the label with the same gap as in LTR. The
  label was laid out in a zero-width box, so its right-aligned text spilled
  onto the icon, and the row was never mirrored. Under `DenseTheme` the icon's
  leading padding is now 16, the width the FAB's minimum size already
  reserved, instead of 12.
* **iOS: clock times show in the device's time zone, not UTC**
  ([#944](https://github.com/belluikit/bellui/issues/944)). Go's time package
  leaves `time.Local` at UTC on iOS, so every time an app formatted with it,
  including the date pickers', was off by the device's UTC offset. The driver
  now sets `time.Local` at startup from the zone iOS reports, with its
  daylight-saving rules. As on Android, a zone change while the app runs is
  picked up on the next launch.
* **macOS binaries no longer call the undeclared `setAppleMenu:`**
  ([#934](https://github.com/belluikit/bellui/issues/934)). The native menu
  bar called a method the macOS SDK does not declare, which Mac App Store
  review can reject as private API. Only Mac OS X before 10.6 needed it; the
  first item of the main menu is the application menu without it. The GLFW
  fork still links its own copy of the call until its pin moves
  (belluikit/glfw#6), so the selector stays in binaries until then.
* **iOS: what an app writes to stdout, stderr and package `log` reaches the device log**
  ([#914](https://github.com/belluikit/bellui/issues/914)). An app started
  without Xcode attached has its stdout and stderr on `/dev/null`, so
  `fmt.Println` output and diagnostics written to `os.Stderr` were lost; on an
  iPad, package `log` output did not reach the device log either. All three
  now go to the unified log line by line, prefixed `Bellui:` (stderr at the
  error level), as Android already sends them to logcat. Under Xcode or
  `devicectl --console`, stdout and stderr are left alone, since those
  already show them.
* **Android: a second launch while the app is starting no longer leaves it
  not responding** ([#896](https://github.com/belluikit/bellui/issues/896)).
  Opening an app again while it starts (SystemUI does this when an app is
  opened as its install finishes) creates a new activity before the old one
  is torn down. The old activity's teardown then detached the new one's input
  queue, so the first touch timed out and Android showed "isn't responding".
  Teardown and lifecycle callbacks from a replaced activity no longer touch
  the new one's input, window or lifecycle.
* **Android: the page grows back when a keyboard leaves**
  ([#894](https://github.com/belluikit/bellui/issues/894)). An app opened
  while another app's keyboard was up, such as from the launcher's search,
  kept its page sized for that keyboard, with the lower part of the screen
  black until a restart. The page now follows the window's insets as they
  change, not only when the window is laid out again.
* **Android: no "Failed to load user locales" error at every launch**
  ([#892](https://github.com/belluikit/bellui/issues/892)). The locale was
  asked for during package init, before Android hands over the JVM, so the
  lookup always failed and logged an error. The app still ended up in the
  right language, because the toolkit asks again once the JVM is there. The
  early lookup is skipped now.
* **Mobile: `Do`, `DoAndWait` and `RunOnMain` run on the main goroutine when
  called before the app starts** ([#890](https://github.com/belluikit/bellui/issues/890)).
  A goroutine that made one of these calls before the run loop started ran the
  function itself, racing the UI that main was still building, and logged
  `Error in GUI call thread`. The call now waits for the loop, as it does on
  desktop. The same warning also names the calling code now, not its own line.
* **x/mmedia: Close, Stop and swapping the source no longer wait for a
  network seek to finish**
  ([#884](https://github.com/belluikit/bellui/issues/884)). A far seek in a
  network MP3 with no seek table makes FFmpeg read through to the target,
  and closing or stopping the player during it waited for that: 0.6 to 10.5 s
  on an https MP3 in our measurements. The player now interrupts the read and
  returns in tens of milliseconds, and the download stops. After a Stop that
  cut a seek short, the next Play opens the stream again from its start. A
  Stop during ordinary playback is unchanged. Needs goffmpeg's new
  `IDecoder.Interrupt`, so anything implementing that interface needs the
  method too.
* **x/mmedia: a track is reported finished when it has finished playing, and
  a seek near the end plays to it**
  ([#882](https://github.com/belluikit/bellui/issues/882)). The end of an
  audio-only track came 0.2 to 0.3 s before its sound did, with the position
  at about 2.7 s of a 3 s track, and a video's about 50 ms before; moving on
  to the next track at the end cut that much off. A seek into about the last
  second of a video with sound froze the picture at the target, and the end
  never came. A seek made after the decoder had read to the end of the file
  also ended a song at once or froze a video; that part was fixed with #872
  and now has its tests.
* **x/mmedia: the playback position no longer jumps a chunk ahead**
  ([#878](https://github.com/belluikit/bellui/issues/878)). The position
  counted audio the device's player had pulled but not yet taken in as
  played, so a reading at the wrong moment was 120 to 150 ms ahead, and the
  next one fell back. On a loaded Mac that happened 30 times in 8 s of
  playback. When the player
  ran short of audio, the silence it filled in was also counted as audio
  still to play, which held the position back. Both now count what has been
  played.
* **Headless renders draw box shadows**
  ([#876](https://github.com/belluikit/bellui/issues/876)). The software
  painter, which draws `Canvas.Capture` without a window, test images and
  `--render` output, dropped every `canvas.BoxShadow`. An elevated `Card`,
  menu, pop-up or dialog had no shadow there, so a card the colour of the page
  had no visible edge. It now draws the shadow as the GPU painters do: the
  same rounded rect, padding and offset, blurred by the exact Gaussian their
  9-tap blur approximates. Measured against the window's own WebGPU and GL
  painters at scales 1 and 2, no pixel differs by more than 9 of 255. Test
  images with shadows changed to match: 18 desktop and 11 mobile.
* **x/mmedia: an https link on Android rides out a moment without network
  when it opens** ([#873](https://github.com/belluikit/bellui/issues/873)).
  An open that failed on the network, a timeout or a server error was not
  retried, so a short drop meant no player. It now retries after 0.25, 0.5
  and 1 s, inside 10 s for the whole open; a 404, an expired link or an
  untrusted certificate still fails at once. An open whose server sent
  headers and then went silent no longer waits forever.
* **x/mmedia: Seek, Stop and Close on a network player no longer freeze the
  caller** ([#872](https://github.com/belluikit/bellui/issues/872)). A seek
  moved the stream on the goroutine that called it, usually the UI's, and on
  a network stream FFmpeg may read everything up to the target first: a seek
  to 75% of a 9 MB MP3 held the UI for 0.8 to 9.7 s, depending on the
  server's speed. Seek now returns at once and the player's decoder moves the
  stream. The position reads the target straight away and holds there until
  playback resumes from it; a seek that fails is still reported through
  `WithOnError`. Stop no longer rewinds the stream itself: the next Play
  does. Close makes no request at all, where it used to rewind the stream
  first.
* **x/mmedia: `https` URLs play on Android**
  ([#871](https://github.com/belluikit/bellui/issues/871)). FFmpeg's Android
  libraries have no TLS, so `NewAudioPlayerURL`, `NewMediaPlayerURL` and
  `NewVideoPlayerURL` failed on any `https` link with `failed to open decoder:
  -1`. On Android an `https` URL is now read through Go's `net/http` with range
  requests: it starts playing before the file has arrived, seeks, resumes a
  dropped or stalled connection, and uses the system's certificates. A server
  that ignores `Range` still works, read from the start. A signed link that
  expires fails on the next request with an error that says so. An `https` HLS
  playlist still cannot play on Android, and now fails with an error that says
  why. Other platforms and plain `http` are unchanged.
* **x/mmedia: a seek that fails is reported through `OnError`**
  ([#869](https://github.com/belluikit/bellui/issues/869)). A seek the decoder
  refused, such as one back into a stream whose server cannot rewind it, was
  dropped: playback went on from where it was, so an app could not tell the
  seek had not happened. Now playback stops and `OnError` gets the reason,
  with the position left where playback was, playing or paused. Seeking a
  stopped player that then fails reports it on the next `Play`.
* **x/mmedia: a dropped connection to a server that ignores `Range` no longer replays the start of the file**
  ([#868](https://github.com/belluikit/bellui/issues/868)). FFmpeg reconnected
  and took the server's answer, the file again from byte 0, as the rest of the
  stream. The start of a song played in the middle of it, the position ran on
  past the end, and no error was reported. Such a drop now ends in `OnError`.
  A live stream (no length) still reconnects, since without that a dropped one
  ended as if the station had finished. x/mmedia tells the two apart by
  duration, and opens a live stream a second time to do so.
* **Desktop: a change made while a window is covered shows once it is not**
  ([#864](https://github.com/belluikit/bellui/issues/864)). On macOS a window
  that was fully covered, or whose app was hidden, drew nothing, and once it
  was back on screen it kept its old content until something else changed.
  A label set as an app started behind the terminal stayed as first drawn.
  The window now paints the change within about 100 ms of coming back.
* **A software-painted rectangle without a fill is now transparent instead of crashing** ([#862](https://github.com/belluikit/bellui/issues/862)).
* **A theme looked up before the app starts says so, and a colour no longer
  crashes** ([#861](https://github.com/belluikit/bellui/issues/861)). Asking
  for a theme icon before `app.New`, as an app's metadata can, logged
  "Attempt to access current Bellui app when none is started" on every
  lookup. It now logs once that the built-in theme was used, not the app's.
  `theme.Color` asked that early dereferenced a nil app and panicked; it now
  gets the built-in theme's colour.
* **x/mmedia: a seek no longer plays a fraction of a second of the old position first**
  ([#855](https://github.com/belluikit/bellui/issues/855)). After moving the
  position, players played up to about 160 ms from where they had been: the
  audio library's own buffer still held it. That buffer is now emptied once
  the new position's audio is ready, so the seek lands cleanly. A seek near
  the very end, with less than 150 ms left to play, still plays the old
  audio briefly.
* **Android: picking a file no longer crashes the app now and then**
  ([#852](https://github.com/belluikit/bellui/issues/852)). Each time the app
  resumed, as it does when the file picker closes, the toolkit replaced its
  reference to the activity and deleted the old one, even while code was
  still using it, such as the picked file's name lookup. Android then aborted
  the process with "jobject is an invalid global reference". The old
  reference is now kept until the last code using it finishes.
* **x/mmedia: songs with cover art play in `AudioPlayer`**
  ([#850](https://github.com/belluikit/bellui/issues/850)). An MP3 with an
  embedded album picture, as most songs from a music library have, reported
  its end at once from a file, and after about a second from a file picked on
  Android. FFmpeg presents the picture as a one-frame video stream, and the
  player waited for video frames that never came. `AudioPlayer` now ignores
  video streams, and goffmpeg v0.6.1 skips the picture for every player
  (see #857).
* **Android: a document that won't open says why**
  ([#849](https://github.com/belluikit/bellui/issues/849)). Opening or saving
  through the file dialog failed with "document does not exist" whatever the
  cause, such as a Drive file that isn't stored offline while the device is
  offline. The error is now the Java exception's own text, for example
  `java.io.FileNotFoundException: tfe: Cello error 2.`. A
  FileNotFoundException still matches `storage.ErrNotExists` with `errors.Is`.
* **x/mmedia: the position no longer jumps past the end after an iOS app returns from the background**
  ([#846](https://github.com/belluikit/bellui/issues/846)). iOS stops a
  backgrounded app's audio, and the player's clock went on counting wall time,
  so the first time updates back read the time spent away: 21 s of a 12 s
  song, then back to 7 s. Each update now asks the audio device where it is,
  so playback reports the position where the audio stopped, and no update
  reads past the duration.
* **x/mmedia: playing an audio track again after it ended works, and no longer freezes the app**
  ([#842](https://github.com/belluikit/bellui/issues/842)). Tapping play on
  an audio-only player whose track had ended played nothing, and the next
  Stop or Close (leaving the page, opening another clip) hung forever. Play
  after an end now plays from the start, or from a position sought since.
* **x/mmedia: network streams ride out a dropped or stalled connection, and a lost one is reported as an error, not as the end of the track**
  ([#839](https://github.com/belluikit/bellui/issues/839)). When the
  connection dropped partway through a file or stream, the player called
  `OnEnd` and jumped the position to the full duration, so an app could not
  tell a finished track from a lost one; a server that went silent without
  closing hung playback for good. `http(s)` URLs now reconnect and carry on
  from where they stopped, and a read that gets nothing for 5 s counts as a
  drop. A server that stays unreachable ends in `OnError` within a few
  seconds, with the position left where playback stopped and the play button
  back on "play". A clean end is still `OnEnd`. A live stream with no length
  (internet radio) still ends in `OnError` after a drop: the reconnected
  stream does not splice onto the old one.
* **Android: a hardware key acts when it is pressed, and a held key repeats**
  ([#793](https://github.com/belluikit/bellui/issues/793)). Bellui read every
  key-down from a USB or Bluetooth keyboard as a release and every key-up as
  a press, so a key acted when it was let go, and holding it typed it once.
  Keys now act on the press. Holding one repeats it, the same way the desktop
  driver does, except Escape: holding it closes one pop-up, not each in turn.
  Text typed into an `Entry` was not affected, because the keyboard app
  delivers it. A held vowel still types once, because Gboard opens its accent
  picker for it, as it does in every app.
* **On the web, checking which goroutine is running no longer takes a stack trace**
  ([#776](https://github.com/belluikit/bellui/issues/776)). Every widget setter
  and every text-direction push and pop asks for the current goroutine's ID.
  The js/wasm build now reads the ID from the runtime's goroutine record, as
  amd64 and arm64 already did, in about 5 ns with no allocation instead of
  about 6 µs and one allocation.
* **On a phone or tablet, a swipe that starts on a carousel, a slider or a scroll nested in the page now scrolls the page**
  ([#662](https://github.com/belluikit/bellui/issues/662)). A one-finger drag
  used to go to whatever draggable widget it started on, which kept it even
  when it could do nothing with it: an upward swipe over a carousel or a
  horizontal slider left the page where it was, and a scroll inside a page
  swallowed swipes once it reached its end. The drag now goes to the innermost
  widget that takes a drag that way, so a sideways swipe still pages a
  carousel and moves a slider, and a nested scroll hands the page a swipe it
  cannot follow. A disabled slider or wheel picker leaves every drag to the
  page. Mouse drags are unchanged.
* **x/mmedia: frames of another size than the source declared are no longer
  truncated** ([#431](https://github.com/belluikit/bellui/issues/431)). A
  source that declared no size (0x0) at open got a 640x360 frame pool, and its
  real frames were cut into it. The first frame of another size now rebuilds
  the pool at that size before anything is decoded into it, the video surface
  follows, and `MediaPlayer` letterboxes to the new shape. FFmpeg devices that
  declare 0x0 still open with no video at all; that is
  [#1165](https://github.com/belluikit/bellui/issues/1165).

## v1.3.0-rc.1 — 2026-10-27

The first release candidate for v1.3.0, cut while the release is still being
validated by hand so that work on top of it can start; expect an rc.2. Most of
it is fixes (64 entries), many from the device sessions on Android tablets and
iPads: the on-screen keyboard (Done closes it, fields stay above it, hardware
arrow keys reach charts), touch, partial repaint, chart labels, video seeking
and right-to-left widgets. New: images are drawn in the colours their files
declare, x/charts has ready-made drawing tools, themes can be written in PXF,
and `theme.MatchScope`, `event.MomentumDraggable` and surround audio output
in x/mmedia. Things that may need a look (see *Changed*, *Deprecated* and
*Removed*): Android and iOS now redraw only what changed, translations use
`{Name}` placeholders and JSON catalogs are no longer read, `theme.FromJSON`
is deprecated in favour of PXF, `PopUp.OnDismissed` runs however a pop-up is
dismissed, and x/mmedia opens the audio device at 48 kHz stereo. The `x/*`
modules are released at v1.3.0-rc.1 with it.

### Added

* **Images are drawn in the colours their files declare**
  ([#802](https://github.com/belluikit/bellui/issues/802)). A PNG or JPEG
  that carries a colour profile (a Display P3 photo from a phone, an Adobe
  RGB export) used to be drawn as if its values were sRGB, so its colours
  were off. `canvas.Image` now converts it to sRGB when it decodes it. PNG
  `iCCP`, `sRGB`, `gAMA` and `cHRM` and JPEG ICC profiles are read; images
  with no profile are drawn as before. Lookup-table, CMYK and greyscale
  profiles are not converted yet: such images are drawn as sRGB, as before,
  and the first one is logged.
* **x/charts offers default drawing tools**
  ([#796](https://github.com/belluikit/bellui/issues/796)). `chart.NewDrawingToolbar`
  is a widget with a button per drawing tool, the active one highlighted, and
  Clear All; `ToolboxConfig.DrawingTools` shows the same buttons inside the
  chart. An app that wants its own UI follows the new
  `interact.EventDrawingToolChanged`, which fires on every change of tool and
  is delivered on the main goroutine, whichever goroutine changed the tool.
  `DrawingToolMode` gains `String`, and `interact.DefaultDrawingTools` lists
  the tools. All of it is Experimental.
* **`theme.MatchScope` gives objects made later the theme override around them**
  ([#758](https://github.com/belluikit/bellui/issues/758)). A `ThemeOverride`
  reaches only the objects that exist when it is applied. A custom widget that
  makes rows, cells or dividers as it grows can call
  `theme.MatchScope(parent, objs...)` so they draw with the override instead of
  the app theme. Objects that already carry the override are skipped.
* **`event.MomentumDraggable`** ([#751](https://github.com/belluikit/bellui/issues/751)).
  A `Draggable` that also implements `DragMomentum() bool` and returns true
  keeps moving after a fast touch release on Android, iOS and embedded
  devices; every other `Draggable` stops where the finger lifted. Use it for
  widgets that pan content, not for ones the user moves directly.
* **Benchmarks and tests can release the renderers of a widget tree they built**
  ([#720](https://github.com/belluikit/bellui/issues/720)). Outside a driver,
  every renderer stayed cached for the life of the process, so a benchmark that
  built widgets in a loop kept all of them. `test.DestroyRenderers(tb, o)`
  destroys the cached renderers of `o` and everything under it, when it is
  called. A `Label` or `Entry` whose renderer is destroyed now also releases its
  selection's renderer, which was left behind before.
* **x/mmedia: `SetAudioDeviceChannels` opts in to surround output**
  ([#707](https://github.com/belluikit/bellui/issues/707)). The audio device
  is stereo by default; an app that wants 5.1 or 7.1 output calls
  `mmedia.SetAudioDeviceChannels(6)` (or 8) before its first player with
  audio. Called after the device has opened, it returns an error unless the
  count is the one in use, since a process's device is never reopened.
  Before, a surround stream played first opened the device in surround, and
  on an output that refused it every later player failed, stereo files
  included, until the app restarted.
* **`container.DirectionOf(obj)` reports the layout direction an object sits
  in** ([#696](https://github.com/belluikit/bellui/issues/696)): its innermost
  `container.DirectionScope`, else its window's `Canvas.SetDirection`, else the
  app's. `lang.IsRTLDirection` gives the same answer only while a layout or
  paint pass is running; a custom widget's event handlers call `DirectionOf`
  instead. A widget's `Refresh` and `Resize` already run in its own direction
  (#749).
* **x/mmedia: `SubtitleTrack` and `SubtitleCue`, so apps can call
  `SubtitleOverlay.LoadTrack`** ([#691](https://github.com/belluikit/bellui/pull/691)).
  `LoadTrack` took a type from an internal package, so no app could build
  its argument. Build a `SubtitleTrack` of `SubtitleCue`s to show subtitles
  from any source. The two are aliases of the types `LoadTrack` already
  took, so existing code is unaffected.
* **x/tables: group header rows show aggregates**
  ([#689](https://github.com/belluikit/bellui/issues/689)). A `ColumnDef`
  with an `AggFunc` (sum, average, min, max, count, first or last) now shows
  that column's aggregate on each group header row of a grouped grid, in its
  own column and through the column's `ValueFormatter`, and a screen reader
  hears it as part of the header row's label. A collapsed group aggregates
  all of its rows. Blank and non-numeric cells are skipped: average, min and
  max are taken over the cells that hold a number, while count counts every
  row ([#747](https://github.com/belluikit/bellui/issues/747)); in a group
  with no number in the column, average, min, max, first and last are left
  empty. For code using the
  pipeline directly, `GroupTransform.AggColumns` fills `GroupRow.AggValues`,
  which until now was never set, and the new optional `AggColumn.ValueOK`
  getter reports a row as having no value so that `Aggregate` skips it.
* **x/charts: axis parts can be hidden, grid lines turned on per axis, and
  axes moved out with an offset**
  ([#684](https://github.com/belluikit/bellui/issues/684)). `axis.Config`
  gains `Hide` (an `axis.Parts` with `Line`, `Ticks` and `Labels`), `SplitLine`
  (`SplitLineAuto`, `SplitLineShow`, `SplitLineHide`) and `Offset`, the
  ECharts-style distance an axis sits outward from the plot. A category axis
  draws its grid lines between its categories, so in a bar chart they separate
  the bars instead of running through them
  ([#757](https://github.com/belluikit/bellui/issues/757)). Two Y axes on the
  same side used to be drawn on top of each other; with an `Offset` on one,
  they sit side by side and the chart makes room for them. The axis pointer
  tags follow an offset axis (`component.PlotArea` gains `XAxisOffset` and
  `YAxisOffset`). All the new fields' zero values draw what was drawn before,
  so existing charts look the same, apart from a category Y axis's grid lines
  (see Changed).
* **`lang` calls take several data values**
  ([#667](https://github.com/belluikit/bellui/issues/667)). Pass a struct and a
  map together, and each placeholder is filled from the first value that has
  it: `lang.L("{Name} sent {Count} files", user, map[string]any{"Count":
  stats.Count()})`. Before, every value after the first was ignored. A call
  with one value behaves as before. This is how to show a value a method
  computes, since placeholders don't call methods.
* **Themes can be written in PXF** ([#523](https://github.com/belluikit/bellui/issues/523)).
  `theme.FromPXF`, `FromPXFWithFallback`, `FromPXFReader` and
  `FromPXFReaderWithFallback` read the same theme data as the `FromJSON`
  functions, with fields named `colors`, `colors_dark`, `colors_light`,
  `sizes`, `fonts` and `icons`. On desktop, the user-wide theme file in Bellui's
  config folder is now `theme.pxf`; a `theme.json` there is still read when
  there is no `theme.pxf`.
* **x/charts: `series.ColoredSeries`**
  ([#343](https://github.com/belluikit/bellui/issues/343)). The interface reports
  the colour a series sets for itself, through `SeriesColor()`. Line, bar,
  scatter, effect scatter, box plot, pictorial, geo scatter, geo lines, 3D
  scatter and 3D line series implement it.
* **x/charts: `series.RenderContext.TextColor`**
  ([#343](https://github.com/belluikit/bellui/issues/343)). This is the colour
  for labels a series draws on the plot's background. The chart sets it to the
  theme's foreground.

### Changed

* **x/charts: `Chart.ClearDrawings` emits `EventDrawingDeleted` for each
  drawing it removes** ([#799](https://github.com/belluikit/bellui/issues/799)),
  as `RemoveDrawing` already did for one. It used to remove them silently, so
  an app that keeps its own copy of the drawings from these events missed a
  Clear All and brought the drawings back on its next load.
* **x/charts: a category Y axis draws its grid lines between its categories**
  ([#757](https://github.com/belluikit/bellui/issues/757)). The first Y axis
  draws grid lines by default, and on a category axis they used to sit at the
  category centres, through the middle of each row. They now sit at the
  boundaries between rows, as on a category X axis with `SplitLineShow`. Value,
  log and time axes are unchanged.
* **On Android, iOS and embedded devices, only scrolling content keeps moving
  after a touch drag is let go** ([#751](https://github.com/belluikit/bellui/issues/751)).
  Every dragged widget used to coast for about half a second after the finger
  lifted: a slider thumb, a split divider or a selection handle kept moving,
  and its drag ended late. Now a drag stops where the finger lifted, as it
  always has on desktop, unless the widget asks for momentum: scroll
  containers do, and so does a `x/dag` graph canvas while it pans. A fling now
  takes its speed from how fast the finger was moving when it let go, so a
  drag held still before lifting no longer flings; this applies to touch
  scrolling and two-finger pans too.
* **`PopUp.OnDismissed` now runs however the user dismisses the pop-up**
  ([#693](https://github.com/belluikit/bellui/issues/693)). It used to run
  only on Escape: an outside tap, a secondary tap and the accessibility
  dismiss action hid the pop-up directly, so a host that cleaned up in
  `OnDismissed` missed the most common way to close a pop-up on touch. All
  four paths now call it, and when it is set it replaces hiding on each of
  them, as it already did for Escape, so the host must hide the pop-up
  itself. `Hide` called from code still does not run it. Canvas dialogs are
  unaffected: they are modal pop-ups, which an outside tap does not dismiss.
* **`widget.Carousel` follows the finger and pages on a flick**
  ([#686](https://github.com/belluikit/bellui/issues/686)). During a swipe the
  current item moves with the finger and the neighbour slides in beside it; on
  release the content animates to the item it snaps to (MD3 standard easing,
  300ms), or snaps at once when animations are off. A fast flick (400 points
  per second or more, at least 24 points long) now pages even when it is
  shorter than a fifth of the width; a slow short drag still snaps back, and
  a flick back towards the current item returns to it.
  Tapping previous/next while the content is settling retargets the motion
  instead of jumping. The type is documented as a pager; MD3's multi-browse,
  hero and uncontained layouts are not implemented
  ([#744](https://github.com/belluikit/bellui/issues/744)).
* **Android and iOS apps now redraw only the part of the screen that changed**
  ([#593](https://github.com/belluikit/bellui/issues/593)). Partial repaint, on
  by default on desktop since v1.2.0, is now on by default on phones and tablets
  with the default WebGPU painter. On a Pixel 9a it cut the app's GPU energy by
  about 65%, for 0.3–1.2 ms more CPU per frame. Before the change, partial
  frames were compared with full repaints on an iPad and a Pixel, and every pair
  matched: no content was lost. That check can't see an object that is missed
  for one frame and drawn on the next, the same limit the desktop check has
  (#648). Builds with `-tags gl` and web builds keep repainting the whole
  screen. `BELLUI_PARTIAL_REPAINT=0` or the `nopartialrepaint` build tag turns
  it off.
* **Bellui's remaining data formats of its own are PXF**
  ([#523](https://github.com/belluikit/bellui/issues/523)). Saved sign-in
  tokens are stored as PXF before encryption; a token saved as JSON by an
  earlier version still loads, and is rewritten as PXF.
  A second launch of a single-instance app passes its arguments to the
  running copy as PXF. A running copy still reads the JSON an earlier version
  sends, but a copy of an earlier version that is still running when a new
  version is launched cannot read the new message: it logs an error and that
  launch's arguments are lost.
  The analytics events saved between runs are PXF, in
  `bellui-analytics-spool.pxf`; a spool an earlier version saved as JSON is
  still read, and removed once the new one is written.
* **Translations use `{Name}` placeholders**
  ([#522](https://github.com/belluikit/bellui/issues/522)). A message names
  the values it shows in braces, `"Hello {Name}"`, filled from a map or a
  struct's exported fields as before. The Go template form `{{.Name}}` is still
  filled, so existing source strings keep working, except that a name is no
  longer looked up as a method: `{{.Count}}` filled by a `Count()` method is
  left as written. Messages are no longer run
  as Go templates: a template action other than a plain field (`{{if …}}`, a
  pipe, a function call) is left as written and logged once, and a name the
  data does not have is left as written instead of showing `<no value>`. The
  bundled catalogs give the same strings as before for every key and locale.
* **x/mmedia: the audio device is always opened at 48 kHz stereo**
  ([#506](https://github.com/belluikit/bellui/issues/506),
  [#707](https://github.com/belluikit/bellui/issues/707)). A process has one
  audio device, and its format used to be whatever the first stream played:
  after a mono clip, every later stream in the process played in mono. Now
  the device is 48 kHz stereo unless the app asks for more channels with
  `SetAudioDeviceChannels`, and each stream's decoder converts to it with
  FFmpeg's swresample, so 5.1 and 7.1 are downmixed to stereo. One audible
  difference: a mono source now plays on both channels at -3 dB each,
  swresample's level for a centred source, where a mono device played it at
  full level.

### Deprecated

* **x/mmedia: `WithDownmix` is deprecated and has no effect**
  ([#707](https://github.com/belluikit/bellui/issues/707)). Surround audio is
  downmixed to stereo by default now, so the option has nothing left to do.
  It stays for compatibility. For surround output, call
  `SetAudioDeviceChannels` before the first player.
* **x/charts: `axis.Config.ShowLine`, `ShowTicks`, `ShowLabels` and
  `ShowSplitLine` are deprecated**
  ([#684](https://github.com/belluikit/bellui/issues/684)). They were never
  applied, and their zero value, false, would hide the axes of every config
  written as a struct literal, so they stay ignored. Use `axis.Config.Hide` and
  `axis.Config.SplitLine`. `axis.DefaultConfig` still sets them as before.
* **The `{{.Name}}` placeholder form is deprecated**
  ([#667](https://github.com/belluikit/bellui/issues/667)). Write `{Name}`.
  `{{.Name}}` is still filled, and each spelling is logged once with the
  replacement; `bellui translate` already writes `{Name}` in catalogs. A
  placeholder left as written because the data only has a method of that
  name (text/template used to call it) is now also logged once, with the map
  to pass instead.
* **`theme.FromJSON` and its three variants are deprecated**
  ([#523](https://github.com/belluikit/bellui/issues/523)). Use `theme.FromPXF`
  and its variants, which read the same theme data written in PXF. Bellui's own
  data formats are PXF.

### Removed

* **JSON translation catalogs are no longer read**
  ([#522](https://github.com/belluikit/bellui/issues/522)). Catalogs are PXF
  files named `[prefix.]locale.pxf`, holding a `messages = { … }` map with the
  same IDs, plural forms, descriptions and hashes the JSON catalogs had. A
  `.json` file passed to `lang.AddTranslations`, `AddTranslationsFS` or
  `AddTranslationsForLocale`'s data is an error. `bellui translate` writes
  PXF catalogs; convert an existing JSON catalog by moving each key into the
  `messages` map and writing its placeholders as `{Name}`.

### Fixed

* **`SplitButton` in right-to-left layouts** ([#835](https://github.com/belluikit/bellui/issues/835)).
  The dropdown arrow is drawn at the left end under RTL, but a tap there ran
  the primary action and the menu opened from the button's left edge. The
  arrow now opens the menu, and the menu lines up with the button's right
  edge (staying on the window when it is wider than the room), under an RTL
  app or an RTL `DirectionScope` alike.
* **`x/mmedia`: after a seek, a restart plays from the start at once**
  ([#833](https://github.com/belluikit/bellui/issues/833)). Stopping kept the
  last seek's audio position, so a restart (or a loop) held the picture and
  the time at that position for seconds before playing from the start.
* **`x/mmedia`: seeking a paused video shows the new position**
  ([#831](https://github.com/belluikit/bellui/issues/831)). The time and the
  seek bar moved, but the picture stayed on the frame shown at the pause until
  Play. The frame at the target is now decoded and shown, and the video stays
  paused.
* **A removed overlay no longer stays partly on screen**
  ([#826](https://github.com/belluikit/bellui/issues/826)). Under partial
  repaint, the area an overlay was drawn in was not repainted when it was
  removed, so it stayed wherever nothing beneath it redrew: on a phone, an
  entry's caret handle was left as a strip between two fields after Done.
* **Android: digits typed into a focused widget that is not a text field are
  no longer dropped** ([#824](https://github.com/belluikit/bellui/issues/824)).
  A chart's text label lost every digit typed on the on-screen keyboard. The
  driver drops a digit key event only while a text keyboard is up, where the
  same digit also arrives as text.
* **Android: the keyboard's Done key closes the keyboard, and a tap on the
  focused field brings it back**
  ([#822](https://github.com/belluikit/bellui/issues/822),
  [#806](https://github.com/belluikit/bellui/issues/806)). Done submitted a
  single-line field but left the keyboard up. It now closes it while the field
  keeps the focus, as on iOS. After the keyboard is closed by Done, Back or its
  own hide key, a tap on the still-focused widget reopens it; it used to stay
  closed until another widget took the focus.
* **x/mmedia: a seek no longer shows one frame from the old position after
  it** ([#819](https://github.com/belluikit/bellui/issues/819)). A frame the
  display had already checked could reach the screen just after a seek took
  effect. The display's last check and the hand-over are now one step a seek
  can't land inside.
* **Android: a hardware keyboard's arrow keys and Delete reach a widget that
  takes keys but no text** ([#805](https://github.com/belluikit/bellui/issues/805)).
  With a chart or another key-taking widget focused, the arrows and
  Forward-Delete of a Bluetooth or attached keyboard were swallowed by the
  hidden text field that carries the keyboard; Return, Escape, Backspace,
  Page Up/Down and letters already arrived. A Forward-Delete also had no key
  name on mobile and is now `event.KeyDelete`.
* **x/charts: a drawing tap outside the plot no longer starts a drawing
  there** ([#795](https://github.com/belluikit/bellui/issues/795)).
  Drawings are drawn only inside the plot, so a text label begun beside the
  zoom buttons showed while it was typed and vanished once finished. A tap
  outside the plot now starts and finishes nothing, and reaches the chart's
  other tap handling as if no drawing tool were active.
* **On phones and tablets, a tap that stops a list's fling no longer selects
  the row under it** ([#792](https://github.com/belluikit/bellui/issues/792)).
  The touch that catches moving content, a flung list or scroll, or a page
  coasting after a two-finger flick, now only stops it, as on Android's and
  iOS's own lists. It used to also tap what was under it, so stopping a list
  to read it selected or opened something. The same touch can still drag on.
* **x/mmedia: video waits for the sound to start**
  ([#787](https://github.com/belluikit/bellui/issues/787)). Before the audio
  device starts playing, the playback clock now holds at the audio's position.
  It used to run ahead by up to one audio update, so the first frames could
  lead the sound.
* **`container.DirectionOf` gives the right direction for an object moved into
  a direction scope without `Container.Add`**
  ([#773](https://github.com/belluikit/bellui/issues/773)). Until now, an
  object a widget's renderer moved into a right-to-left scope by itself, or
  one placed by assigning a Container's `Objects`, reported its old direction
  until the next frame, so an event handler asking in between got the wrong
  answer. It now has the scope's direction as soon as its new parent
  refreshes. An object a renderer drops out of a scope still keeps the old
  direction until the next frame.
* **Menus mirror under a right-to-left layout**
  ([#769](https://github.com/belluikit/bellui/issues/769)). In a right-to-left
  app or window, a menu item's check mark, icon and label now start at the
  right, and its shortcut and submenu arrow sit on the left. Submenus open to
  the left of their item (to the right when there is no room), and in a pop-up
  menu Left opens a submenu and Right closes it.
* **`widget.Carousel` picks up `Items` changed after it is shown**
  ([#761](https://github.com/belluikit/bellui/issues/761)). Appending or removing
  items and calling `Refresh` now updates the page dots and shows the new items;
  `CurrentItem` is clamped when the list shrinks below it.
* **No direction lookups inside a layout pass**
  ([#760](https://github.com/belluikit/bellui/issues/760)). Once a
  `container.DirectionScope` existed anywhere in the app, a widget re-laid out
  during a window's layout pass could walk the whole window to find its
  direction. The pass now carries the direction itself, and lookups outside a
  pass read a cache of the objects inside scopes that is rebuilt at most once
  per frame.
* **x/tables: a DataGrid inside a theme override now draws all of its cells
  with the override** ([#758](https://github.com/belluikit/bellui/issues/758)).
  Rows, cell text, row checkboxes, header cells, floating filters and group rows
  are made at layout, after the override was applied, so most of the grid drew
  with the app theme. They now take the override as they are made or reused.
* **Collections inside a theme override now draw everything with the override's
  theme** ([#755](https://github.com/belluikit/bellui/issues/755)). An override
  reaches only the objects that exist when it is applied, so what a collection
  made or reused afterwards fell back to the app theme: Table dividers, headers
  and cell wrappers, Tree and TreeView separators, TreeView rows and load-more
  indicators, and List and GridWrap row wrappers (their hover and selection
  backgrounds), whether new or taken back from a pool. Growing a collection, by
  a resize or a scroll, made them. Inside `container.NewThemeOverride` the
  colors usually looked right at first, because a layout under the override
  borrows its theme, and changed to the app theme on the next refresh outside
  one. Table headers were also measured with the app theme, so an override
  with a larger text size clipped them. Each of these now takes
  its collection's override when it is shown.
* **A touch during a drag's coast on Android, iOS and embedded devices stops it**
  ([#751](https://github.com/belluikit/bellui/issues/751)). A released drag
  carried on dragging its widget for about half a second, through the next
  touch, and when the new touch dragged the same widget, the coast's late end
  cut that drag short. The next touch now ends the coast at once, before it
  reaches the widget.
* **A `container.DirectionScope` now covers re-layout, Tab order and popups**
  ([#749](https://github.com/belluikit/bellui/issues/749)). In a right-to-left
  scope inside a left-to-right app (or the reverse):
  - a widget or container laid out again outside a layout pass (a `Refresh`
    from a timer, animation or binding, `Container.Add`/`Remove`, a `Resize`
    by hand) used the app's direction, so an `HBox` un-mirrored after
    `Refresh` until the next layout. It now keeps the scope's direction, and
    calling `DirectionScope.Refresh` after changing its content is no longer
    needed;
  - Tab visited the scope's fields in the app's order. A scope now orders its
    own fields by its direction, as one block in its place in the window;
  - popups a widget opens (a `Select`'s menu, context menus, the
    `CompletionPopup`, date pickers, tooltips, the tabs' overflow menu) were
    laid out in the window's direction. They now take the direction of the
    widget that opened them. A popup an app shows itself with `widget.PopUp`
    keeps its window's direction: wrap its content in a `DirectionScope`.
* **x/tables: a group row's label no longer runs over a total**
  ([#748](https://github.com/belluikit/bellui/issues/748)). With an
  aggregate in the first column (or any column the label crosses), the
  "key (count)" label and the total were drawn over each other. The label is
  now cut short with an ellipsis before the first total in its way. Screen
  readers still hear the whole key.
* **Dropping a theme-overridden subtree no longer leaks its entries in the
  theme cache** ([#741](https://github.com/belluikit/bellui/issues/741)). The
  override map stored every canvas object under an overridden tree — the
  rectangles, texts and images of its renderers — but `DestroyRenderer`,
  `Clean` and the expiry sweep removed only widget keys, so each themed
  subtree that was built and then dropped left its primitives in the map for
  the life of the process. A widget's or container's part of the walk is now
  released when its renderer is destroyed (a container's when the window it
  belongs to closes), and a test in `internal/cache` holds the map flat over a
  build-and-drop loop.
* **`BELLUI_WEBGPU_BACKENDS` can no longer abort the app or leave its window
  blank** ([#731](https://github.com/belluikit/bellui/issues/731)). A list
  that left out the platform's native backend (Metal on macOS, D3D12 on
  Windows, Vulkan on Linux) aborted the process when it opened a window.
  With only `gl` on Linux or Windows, the window opened but never drew.
  Such a list now gains the native backend, and a warning names what was
  added. Unset or `all` is unchanged. A list can still leave out a
  non-native backend that crashes at init, which is what the variable is
  for, but it can no longer leave out the native one.
* **x/charts: the axis pointer tags sit beside the axes as they are drawn**
  ([#724](https://github.com/belluikit/bellui/pull/724)). With
  `TooltipConfig.ShowAxisTags`, the X value tag was always below the plot and
  the Y value tag always on its left, even with the X axis at the top or the
  Y axis on the right, and a series on the second Y axis had its value shown
  beside the first. The tags now follow `axis.Config.Position` and the
  hovered series' Y axis. `component.PlotArea` gains `XAxisTop` and
  `YAxisRight` for this; their zero values keep the old placement.
* **List, Table, GridWrap, Tree and TreeView no longer keep renderers for
  objects they stop using** ([#722](https://github.com/belluikit/bellui/issues/722)).
  Each one builds an item template only to measure it, on every Refresh, and
  List and Table drop separators they no longer need. The renderers of those
  objects stayed cached until the cache's one-minute expiry, and for the life
  of the process in a test or benchmark without a driver, where
  `test.DestroyRenderers` could not reach them. The template is now released
  right after it is measured, and dropped separators release their
  renderers. Tree and TreeView keep the separators they hide for reuse, and
  now release them when the widget's renderer is destroyed.
  The same leak is fixed where other widgets drop objects: a List's full
  Refresh releases the rows it drains from its pool of unused items, a Tree
  keeps only as many separators as it has shown at once rather than about one
  per node above the viewport, Markdown tables release the labels they measure
  and the cells they replace, RichText releases the visuals of segments it no
  longer has, including those `ParseMarkdown` and `ParseHTML` replace, and the file and text
  dialogs release the labels they measure.
* **x/mmedia: a stream whose audio cannot be converted to the device's format
  fails its constructor instead of playing at the wrong speed**
  ([#698](https://github.com/belluikit/bellui/issues/698)). The failure was
  reported to an `OnError` that is never set while the player is being built,
  so it was lost, and a 44.1 kHz stream would have played 8.8% fast on the
  48 kHz device. Not seen in use: FFmpeg's resampler should not fail for a
  valid stream. `SetCaptureDevice` likewise refuses a camera whose audio cannot
  be converted: it returns the error and keeps the device it has.
* **Widgets inside a `container.DirectionScope` handle input in the scope's
  direction** ([#696](https://github.com/belluikit/bellui/issues/696)). In a
  right-to-left scope inside a left-to-right app (or the reverse), the
  `Carousel` swipe paged backwards, its buttons jumped back to the unmirrored
  side after `Next`, the input `Chip`'s delete hit area stayed on the wrong
  edge, the arrow keys of `GridWrap`, `SegmentedButton` and `Select` moved the
  wrong way, and a horizontal wheel scroll ran backwards. Each now asks for its
  own direction. `CompletionPopup` hit-testing and Tab order likewise follow a
  window's `Canvas.SetDirection`.
* **A `container.DirectionScope` keeps its direction across a theme change**
  ([#342](https://github.com/belluikit/bellui/issues/342),
  [#696](https://github.com/belluikit/bellui/issues/696)). After
  `Settings().SetThemeVariant` (or any theme change) the re-layout ignored the
  scope, so an LTR subtree in an RTL app flipped to RTL. Calling
  `Canvas.SetDirection` on a window that was already laid out now re-mirrors
  its content too; before, it waited for the next resize.
* **Choosing System in `widget.ThemeSelection` follows the OS light/dark
  switch again** ([#695](https://github.com/belluikit/bellui/issues/695)).
  Since [#688](https://github.com/belluikit/bellui/pull/688) made
  `SetThemeVariant` a lasting choice, applying System pinned whatever the OS
  showed at that moment, so an app that restored System at startup stayed
  light after the OS turned dark. System now withdraws the app's choice through
  the new optional `bellui.ThemeVariantSettings` interface
  (`ClearThemeVariant()`), implemented by the app and test-app settings. Light
  and Dark stay pinned. Settings without the interface still get the OS
  appearance at call time.
* **x/charts: "save as image" saves the chart**
  ([#691](https://github.com/belluikit/bellui/pull/691),
  [#717](https://github.com/belluikit/bellui/issues/717)). The toolbox button
  wrote a PNG of the background colour alone. It now saves the chart (title,
  series, axes, legend, overlays and drawings) in device pixels, and opens the
  save dialog on the chart's own window. As in ECharts, the image leaves out
  the toolbox and zoom buttons, and the tooltip and axis pointer if they were
  showing; they are back on screen once the image is taken.
* **x/charts: axis names, sides, direction and colours take effect**
  ([#691](https://github.com/belluikit/bellui/pull/691)). `axis.Config`'s
  `Name`, `Position`, `Inverse`, `LineColor` and `LabelColor` were ignored.
  Now an axis can carry a title, sit at the top (X) or on either side (Y), run
  backwards, and take its own colours. An inverse axis reverses series,
  tooltips, zoom and pan with it. The plot shrinks to leave room for axis
  names and for labels on the right or at the top, so a chart with a second
  Y axis now has a wider right margin. The `Show*` switches are still not applied
  ([#684](https://github.com/belluikit/bellui/issues/684)), and neither are
  `Option.VisualMap` and `Option.Decal`
  ([#343](https://github.com/belluikit/bellui/issues/343)); their doc
  comments now say so.
* **x/editor: Ctrl+S, Ctrl+R and Ctrl+F work on Linux and Windows**
  ([#691](https://github.com/belluikit/bellui/pull/691)). Save, run, find,
  find next and find previous were bound to the Super key, which outside macOS
  is the Windows key. They now use Cmd on macOS and Ctrl elsewhere, as
  `OnSave` and `OnRun` always said. Nothing changes on macOS.
* **x/tables: tree rows with int64 IDs or a parent loop are shown**
  ([#691](https://github.com/belluikit/bellui/pull/691)). A parent ID only
  matched IDs that `getID` returned as Go `int`s, so with int64 database keys
  every row was a root. Any integer ID now matches; string IDs still never
  do. A row that was its own parent, or part of a loop of rows that were each
  other's parents, vanished from the grid with every row under it. The first
  row of such a loop is now a root.
* **x/mmedia: a player with audio fails its constructor when the audio device
  will not open, instead of hanging or playing silent**
  ([#690](https://github.com/belluikit/bellui/issues/690)). When oto refused
  the device outright, the first player with sound blocked forever, and every
  later one behind it. When oto reported the failure only after opening, as
  ALSA does with no sound card (a headless Linux machine or CI runner) and
  CoreAudio does when its queue will not start, the player was built with no
  sound and no error. `New*Player`, `New*PlayerURL` and `NewCapturePlayer*` now
  return the error in both cases, so an app that used to play silent on a
  machine without sound now has to handle it. The device is opened once per
  process and oto cannot retry, so every later player with audio returns the
  same first error. A video with no audio stream is unaffected.
* **`flow.Value.Listen` and `flow.Derived.Listen` now pass the old value**
  ([#688](https://github.com/belluikit/bellui/pull/688)). The callback promised
  `(old, new)` but received the new value twice. It now gets the value before
  and after the change.
* **Every programmatic scroll now reports through `OnScrolled`**
  ([#688](https://github.com/belluikit/bellui/pull/688)). `ScrollToBottom`
  notified `OnScrolled` and scroll listeners, but `ScrollToTop` and
  `ScrollToOffset` did not. All three now report a real move once, and nothing
  when the offset did not change. `ScrollToBottom` also no longer scrolls
  sideways on content that is wide but not tall.
* **Apps without a catalog for the user's language now show their English text**
  ([#688](https://github.com/belluikit/bellui/pull/688)). On a system set to a
  language Bellui ships a catalog for (French, Japanese, ...) but the app does
  not, keyed messages from `N`, `X`, `XN` and `LSelect` showed the raw message
  ID, and every lookup logged "Translation failure". They now fall back to the
  app's English catalog without logging.
* **Fractional units no longer log "invalid plural count"**
  ([#688](https://github.com/belluikit/bellui/pull/688)). `FormatUnit`,
  `FormatDistance` and `FormatMass` logged an error for every fractional value
  and used the English label, which was wrong where a fraction changes it
  (Polish "2,5 mi" is now "2,5 mili").
* **An app's Light/Dark and primary-colour choice now survives system changes**
  ([#688](https://github.com/belluikit/bellui/pull/688)). A variant set with
  `SetThemeVariant` (as `ThemeSelection.Apply` does) was reset to the system's
  on the next OS appearance change, and a colour set with `SetPrimaryColor` was
  replaced when the system-wide settings file changed. Both now stay until the
  app changes them.
* **`widget.Carousel` pages with a swipe**
  ([#688](https://github.com/belluikit/bellui/pull/688)). It documented snapping
  but ignored drags. A horizontal swipe past a fifth of its width now moves to
  the next or previous item; a shorter one snaps back.
* **analytics: events being sent are no longer lost if the app crashes
  mid-send** ([#670](https://github.com/belluikit/bellui/issues/670)). A
  `Track` during a send saved a spool without the batch being sent, so a crash
  before the send finished dropped that batch. The spool now keeps it until the
  send succeeds.
* **The Android keyboard's Return reaches widgets that take keys but aren't
  text fields** ([#666](https://github.com/belluikit/bellui/issues/666)). On the
  default keyboard the IME commits Return as a newline, which was dropped unless
  an `Entry` had the focus. It now arrives as a `KeyReturn` key event, so a
  chart's Text tool finishes its label on Return.
* **Typing on the Android keyboard reaches widgets that take keys but aren't
  text fields** ([#666](https://github.com/belluikit/bellui/issues/666)). The
  keyboard composed and committed the letters as text, which only an `Entry`
  takes, so a chart's Text tool never got its label typed. Such a widget now
  gets a keyboard that sends key presses. On iOS, Backspace now reaches such
  a widget, and autocorrect no longer rewrites what was typed.
* **x/charts: the toolbox buttons no longer overlap the plot**
  ([#663](https://github.com/belluikit/bellui/issues/663)). A chart with both
  zoom buttons and a toolbox drew the toolbox row (Save, line, bar) under the
  zoom row, reaching into the plot, which covered and cropped it. The plot now
  starts below the title or below the buttons, whichever ends lower. Charts
  whose title already ends below their buttons, such as a titled chart with
  zoom buttons only, keep their layout.
* **A file name that isn't UTF-8 now reaches the running copy of a
  single-instance app intact** ([#661](https://github.com/belluikit/bellui/issues/661)).
  When a second launch forwarded an argument such as a Latin-1 file name on
  Linux, each byte that wasn't valid UTF-8 arrived as U+FFFD, so the running
  copy was handed the name of a file that doesn't exist. The arguments are
  now escaped on the way and restored exactly. Displaying such a name still
  shows U+FFFD for the bytes that aren't UTF-8.
* **A theme of JSON `null` no longer crashes the app**
  ([#658](https://github.com/belluikit/bellui/pull/658)). `theme.FromJSON` and
  its variants gave a theme whose every method panicked for the document
  `null`, and a user-wide `theme.json` holding `null` took the app down at
  start. It now reads as a theme that sets nothing, so everything falls back.
* **A saved sign-in token survives an interrupted save**
  ([#658](https://github.com/belluikit/bellui/pull/658)). The token file was
  overwritten in place, so an app killed or a disk filling up mid-save left a
  file that did not decrypt, and the next start removed it and signed the user
  out. The new token is now written beside the old one and renamed over it.
* **analytics: `Track` no longer re-encodes the whole queue on every call**
  ([#657](https://github.com/belluikit/bellui/issues/657)). Each event is now
  encoded once, when it is queued, and saving the spool joins those pieces. With
  1,000 events queued (an app that has been offline), a `Track` on the UI
  goroutine costs about 0.06 ms of encoding instead of about 2.8 ms. The spool
  file is byte for byte the same.
* **Mobile: the on-screen keyboard no longer covers what you are typing
  into** ([#654](https://github.com/belluikit/bellui/issues/654)). A focused
  field is scrolled into the space above the keyboard, by every scroll
  container that holds it, and a dialog moves up (and shrinks if it must) so
  its buttons stay above the keyboard its own field opened. Dialogs and other
  centred modal pop-ups are kept inside the canvas's interactive area, so
  on a phone they also stay clear of a notch or system bar. Content placed
  with `PopUp.Move`, such as a navigation drawer, keeps its position. A
  scroll or drag no longer closes the keyboard, so what it covers can be
  scrolled into view; only a tap away from the field takes its focus.
* **x/dag: a node added from the palette no longer lands under a note**
  ([#653](https://github.com/belluikit/bellui/pull/653)). Tapping a palette
  item places the node at the nearest free spot, but notes didn't count as
  taken, so a node could end up hidden under one. Notes now count, at the
  size they are drawn.
* **x/dag: properties panel fields no longer show edits a read-only canvas
  refused** ([#643](https://github.com/belluikit/bellui/issues/643)). On a
  canvas whose capabilities forbid editing, every field still took typing
  and showed the typed text, though nothing was stored. The fields are now
  disabled when the panel is built for such a canvas. If an app makes the
  canvas read-only while the fields are on show, a refused edit puts the
  stored value back in the field.
* **The test driver serializes `bellui.Do` under the `mobile` tag**
  ([#639](https://github.com/belluikit/bellui/issues/639)). Built with
  `-tags mobile` and without `migrated_belluido`, every `bellui.Do` in a test
  ran on a new goroutine outside the driver's lock, and `bellui.DoAndWait`
  returned before its function had run. A widget that finishes background
  work through `bellui.Do`, such as `FileTree`, could then crash a test with
  "concurrent map read and map write". Calls are now serialized as they are
  without the tag. Tests that lay out such a widget should still do it inside
  `bellui.DoAndWait`; the driver cannot otherwise order the test's own work
  against the background callbacks.
* **`repository.Register` is safe to call while another goroutine looks up a
  repository** ([#639](https://github.com/belluikit/bellui/issues/639)). Each
  test app registers its repositories again, and a directory listing still
  running from the previous test read the table at the same time.
* **x/dag: the properties panel shows the node you selected, and typing in it
  keeps working** ([#638](https://github.com/belluikit/bellui/issues/638)).
  Selecting a second node used to leave the first node's fields on screen
  while the header named the new one. With that fixed, the panel no longer
  rebuilds its fields after each edit either: a rebuild would have replaced
  the entry being typed in after every keystroke. Edits, undo and redo now
  update the fields in place, so undoing an edit to a node, group,
  annotation or link also shows the old value. Long node names and port
  lists wrap inside the panel instead of widening it. Each keystroke is
  still its own undo step.
* **x/dag: `DeleteSelected` no longer reports a cleared selection it did not
  clear** ([#638](https://github.com/belluikit/bellui/issues/638)). On a
  canvas whose capabilities forbid the delete (a read-only canvas, say),
  pressing Delete fired `OnSelectionCleared` while the node stayed selected,
  so an app's properties panel emptied under it. It now fires only when the
  delete leaves nothing selected, as its documentation already said.
* **Partial repaint draws an object hidden or shown by its `Hidden` field**
  ([#619](https://github.com/belluikit/bellui/issues/619)). Setting a canvas
  object's, container's or widget's `Hidden` field to `false` and refreshing
  it, rather than calling `Show`, left it undrawn on desktop until something
  else on screen changed. Setting a widget's `Hidden` field to `true` and
  refreshing it could leave it on screen the same way. Both now repaint in
  the next frame. `Show` and `Hide` were not affected.
* **x/mmedia: audio at a different sample rate from the device no longer
  loses its high frequencies**
  ([#582](https://github.com/belluikit/bellui/issues/582)). Rate conversion
  was a linear resampler that dropped frames between decoded chunks and
  wiped out a 15 kHz tone. FFmpeg's swresample does it now: 44.1 kHz tones
  at 1, 15 and 18 kHz convert to 48 kHz with no measurable level change, and
  no frames are dropped between chunks. swresample's filter delay, 17 frames
  (0.35 ms) at 48 kHz, is still not flushed at the very end of a stream.
  Requires goffmpeg's new `SetAudioSampleRate`.
* **`Canvas.Capture` on mobile paints on the event loop and shows the current
  frame** ([#573](https://github.com/belluikit/bellui/issues/573)). Called
  from a goroutine, it read the screen on the caller's goroutine while the
  app painted, and it returned the last frame drawn rather than one showing
  recent changes. It now paints a fresh frame on the app's event loop and
  reads that back, as on desktop. It returns nil when nothing can be drawn:
  the window is not the one on screen, or its surface is not ready yet.
* **Tapping a DAG editor or a chart on a phone or tablet no longer opens the
  keyboard** ([#415](https://github.com/belluikit/bellui/issues/415)). Both
  took the focus on every tap to receive keyboard shortcuts, and the mobile
  driver opens the on-screen keyboard for whatever has the focus, so the
  keyboard appeared on a node tap, after a dialog closed and after a delete.
  On mobile the DAG canvas no longer takes the focus on a tap, and a chart
  takes it only while its Text tool is waiting for text. As with List and
  Table, a hardware keyboard's shortcuts no longer reach them on mobile:
  Backspace no longer deletes a selected DAG node there (#660 tracks bringing
  that back). Desktop is unchanged.
* **x/charts: interaction fixes**
  ([#343](https://github.com/belluikit/bellui/issues/343)).
  - Bars and candles now get the axis tooltip and crosshair. A chart of only
    bars or candles had none, so a trading pane needed a hidden line series
    to get one.
  - Bars, candles, box plots and pictorial bars widen when a zoom shows fewer
    points. Unzoomed they are as wide as before.
  - A brush selection reports its data range (`DataMinX`, `DataMaxX`,
    `DataMinY`, `DataMaxY`) and selects the bars and candles it covers.
  - With a tooltip enabled, a click on a drawing selects it instead of pinning
    the tooltip.
  - A drawing made with a tool never reuses an ID the app already gave its own
    drawing, so `RemoveDrawing` removes the right one.
  - `DrilldownEvent.Hit` carries the clicked point. A breadcrumb click emits
    `EventDrillUp` and resets the zoom to the one the parent chart's
    `DataZoom` option starts at, as `DrillUp` does; a zoom the user made on
    the parent before drilling down is not kept.
  - Timeline playback runs each step, and its callback, on the UI thread.
* **x/charts: series options and the legend**
  ([#343](https://github.com/belluikit/bellui/issues/343)).
  - The legend shows the colour a series sets for itself. It used to show the
    palette colour for the series' position.
  - `GeoScatterSeries.Symbol` is applied. Every point used to draw a circle.
  - `FunnelSeries.Sort` orders the stages by value with `"descending"` or
    `"ascending"`, and `"none"` keeps the data order. An empty `Sort` now
    sorts descending, as the doc comment always said and as ECharts does;
    before, it kept the data order, so a funnel whose data isn't already
    sorted changes order.
  - The doc comment of `Line3DSeries.LineWidth` gives the real default, 0.15.
* **x/charts: colours that ignored a light theme**
  ([#343](https://github.com/belluikit/bellui/issues/343)). On a light theme
  these were nearly invisible or drew dark slabs, because they used fixed
  dark-theme colours:
  - legend labels, reference band labels and the zoom slider;
  - annotation and text drawing chips;
  - labels of gauge, tree, graph, sankey, radar and parallel series.
  They now take the theme's colours. Labels on funnel, treemap and sunburst
  tiles are black or white, whichever contrasts with the tile.
* **x/charts: gauge, heatmap and choropleth**
  ([#343](https://github.com/belluikit/bellui/issues/343)).
  - **Gauge direction and default angles:** values now fill clockwise, from
    `StartAngle` (Min) to `EndAngle` (Max), as in ECharts, and the default
    gauge has its gap at the bottom and fills from the bottom left. It used to
    fill counter-clockwise with the gap on the left. **An app that sets
    `StartAngle` and `EndAngle` sees its gauge change:** the same two angles
    now mark out the other side of the circle. Swapping them gives back the
    old arc, filled from its other end.
  - **Gauge value with coloured ranges:** the value now draws as a thin ring
    inside the ranges. It used to paint over them.
  - **Heatmap labels:** a heatmap draws its `XLabels` and `YLabels` beside the
    cells. Before, they appeared only in the tooltip.
  - **Choropleth tooltips:** every region with data now has a tooltip,
    centred on the region in its GeoJSON. Only about 25 countries from a
    built-in list had one, and only with a map series.
* **Persian users of an app that ships Arabic but not Persian now see the
  app's default language, not Arabic**
  ([#342](https://github.com/belluikit/bellui/issues/342)). When no catalog
  really matches the user's language, the language matcher guesses one that
  shares its script. Bellui now ignores that guess and uses the default
  language, so Persian, Uyghur and Kashmiri users no longer get Arabic, and
  Bulgarian, Macedonian and Serbian users no longer get Russian. The guess is
  kept when it is the main language of the user's region, so Chechen and Yakut
  users in Russia still get Russian. `lang.SetLocaleForTests` now resolves the
  catalog the same way `lang.SetLocale` does.
* **WebGPU apps in the browser draw again**
  ([#333](https://github.com/belluikit/bellui/issues/333)). In v1.2.0 a
  WebAssembly build on the default WebGPU painter showed a black page in
  Chrome. The browser rejected the new batched shape-and-text shader
  (`'textureSample' must only be called from uniform control flow`), so no
  pipeline that used it was built. The shader now samples the glyph atlas at
  an explicit level, which WGSL allows in that branch. Native WebGPU, which
  accepted the old shader, and the WebGL build (`-tags gl`) were not affected.

## v1.2.0 — 2026-10-21

Mostly about speed. Screens with many widgets, labels that change every frame
and long scrolled lists cost far less CPU and memory than in v1.1.2, idle apps
no longer use CPU, and animations follow the display's refresh rate (the
report in [#427](https://github.com/belluikit/bellui/issues/427) has the
numbers). New in this release: pinch-to-zoom and two-finger scrolling on
phones, tablets and desktop touchscreens, and sign-in tokens per issuer. The
minor bump is for those APIs (`event.Pinchable`, `event.PinchEvent`,
`auth.SaveTokenFor` and its siblings). Three changes may need a look:
`Canvas.Capture` now returns nil when the window could not be drawn, partial
repaint is on by default on desktop, and an `AuthButton` with its own
`Issuer` saves its token under that issuer (see *Added*). Linux web views
move to Chromium 154. The `x/*` modules are released at v1.2.0, and the
`bellui` command alongside as `cmd/bellui` v1.1.0 (see
`cmd/bellui/CHANGELOG.md`).

### Security

* **Linux web views bundle Chromium 154**
  ([#510](https://github.com/belluikit/bellui/issues/510)). `bellui package`
  now lays out CEF 154.0.34 (Chromium 154.0.8037.98) beside a Linux app,
  replacing CEF 151, which had fallen four major versions behind Chrome stable.
  The subprocess helper is also built so that CEF 154's child processes no
  longer abort with "stack smashing detected" when they exit.

### Added

* **x/dag: rename a node from the properties panel**
  ([#629](https://github.com/belluikit/bellui/issues/629)). `PropertiesPanel`
  shows a Name field for the selected node when its `CanvasRef` is set, gated
  by `Capabilities.EditProperties` like the panel's other edits. The new
  `RenameNodeCommand` changes a node's label with undo, for apps that rename
  from a menu or dialog of their own.
* **Two-finger pan scrolls**
  ([#398](https://github.com/belluikit/bellui/issues/398)). Two fingers moving
  together scroll what is under them, in both directions, on the web and on
  desktop touchscreens. A page of charts or 3D views, which take one-finger drags
  for themselves, can now be scrolled past them. Charts pass two-finger
  scrolling on to the page; the x/dag canvas pans with it. Two fingers moving
  apart or together over a Pinchable are still a pinch.
* **Pinch-to-zoom** ([#379](https://github.com/belluikit/bellui/issues/379)).
  New `event.Pinchable` (`Pinched(*PinchEvent)`, `PinchEnded()`): two fingers
  on a Pinchable widget report the change in their distance and the point
  between them, on phones, tablets and desktop touchscreens. Both fingers must be on the
  widget: two fingers on widgets either side of it keep their own taps and
  drags ([#393](https://github.com/belluikit/bellui/issues/393)). The web follows
  once the browser driver handles touch input
  ([#378](https://github.com/belluikit/bellui/issues/378)). The x/dag canvas
  zooms on pinch and pans with the fingers; x/charts (data window, 3D camera
  and maps) zooms on pinch.
* **Sign-in tokens per issuer**
  ([#356](https://github.com/belluikit/bellui/issues/356)). New
  `auth.SaveTokenFor`, `LoadTokenFor` and `ClearTokenFor` take an issuer as
  well as a provider, so an app that signs in to two issuers under one provider
  name (two Keycloak realms, two Okta tenants) keeps a token for each; with
  one token per provider name, the second sign-in replaced the first.
  `widget.AuthButton` saves this way with its `Issuer`; an empty `Issuer`, or
  the provider preset's own, is the same as no issuer.
  **Behaviour change:** a button whose `Issuer` is not the preset's (every
  "okta", "keycloak" and "custom" button, and a "microsoft" button set to one
  tenant) saves a token that is read back with `auth.LoadTokenFor(provider,
  issuer)` and removed with `auth.ClearTokenFor(provider, issuer)`.
  `auth.LoadToken(provider)` no longer finds it and `auth.ClearToken(provider)`
  no longer removes it, so an app that signs out with `ClearToken` leaves the
  refresh token on disk until it switches. A token saved before upgrading
  stays in the provider's old file, where `LoadToken` still reads it; an app
  that switches to `LoadTokenFor` can remove it with one `ClearToken` call.
  Buttons on a preset issuer (Google, Apple, GitHub, Microsoft's common
  endpoint) are unchanged.

### Changed

* **`Canvas.Capture` returns nil when the window cannot be drawn**
  ([#631](https://github.com/belluikit/bellui/issues/631)). On macOS, a window
  the system reports as occluded (covered, minimised, or just shown) gets
  nothing to draw into, and `Capture` returned a black or out-of-date image
  with no sign that it had failed. It now returns nil, so a caller can tell a
  real capture from none and try again. With the WebGPU painter only; GL
  draws regardless.
* **Partial repaint finds what changed without visiting every object**
  ([#599](https://github.com/belluikit/bellui/issues/599)). Each frame used to
  walk every visible object to notice what had moved, which in a scroll of
  2,000 cards cost more than a full repaint saved. Bellui's objects now tell
  their canvas when they are moved, resized or hidden, and the frame visits
  only those: on an M1 Mac the region for one refreshed object costs about
  0.3 µs instead of 120–390 µs. An app's own `CanvasObject` types that do not
  embed Bellui's need no change; their parent is checked every frame as
  before.
* **On Linux, an app given only an X display now opens on it**
  ([#534](https://github.com/belluikit/bellui/issues/534)). With `DISPLAY`
  set and `WAYLAND_DISPLAY` unset, bellui now picks X11. It used to leave the
  choice to GLFW, which tries Wayland first and falls back to the logged-in
  desktop's Wayland socket, so an app started over `ssh -X` on a machine with
  a Wayland desktop open appeared on that machine's screen. `BELLUI_PLATFORM`
  still overrides the choice.
* **Partial repaint is on by default on desktop**
  ([#496](https://github.com/belluikit/bellui/issues/496)). On macOS, Linux and
  Windows, each frame now clears and redraws only what changed. On a window
  where little moves (a caret, a spinner, a hover) that's about 4.8× less GPU
  work, at no CPU cost worth measuring (+1.5% on a scene where every object
  moves). It was checked pixel for pixel against a full repaint on all three.
  Build with `-tags nopartialrepaint`, or run with `BELLUI_PARTIAL_REPAINT=0`,
  to turn it off. Mobile and the web keep full repaints until it's validated on
  devices there ([#593](https://github.com/belluikit/bellui/issues/593)); the
  `partialrepaint` tag still turns it on anywhere.

### Fixed

* **x/dag: tapped-in nodes no longer stack, and adding one can be undone**
  ([#629](https://github.com/belluikit/bellui/issues/629)). Tapping a palette
  item used to put every new node on the centre of the view, on top of the last
  one. It now uses the centre while it is free and otherwise the nearest spot
  clear of other nodes and groups. Dropping a dragged item still places it
  where it is released. `DAGCanvas.AddComponentNode` now records the add on the
  canvas's undo stack, so Undo removes a node added from the palette.
* **Android APKs work on devices with 16 KB memory pages**
  ([#626](https://github.com/belluikit/bellui/issues/626)). `bellui package`
  now links every Android build for 16 KB pages, not only release builds, and
  keeps any `CGO_LDFLAGS` you set instead of replacing them. Inside the APK,
  native libraries now start on a 16 KB boundary and other files on a 4-byte
  one, as `zipalign -P 16` checks. Before, the 4-byte padding was miscounted,
  so files landed on unaligned offsets. An app built without `--release`
  showed "LOAD segment not aligned" when installed on an Android 17 Pixel.
* **Elevated buttons cast their shadow**
  ([#609](https://github.com/belluikit/bellui/issues/609)). `ButtonStyleElevated`
  was documented with a shadow but drew none. It now sits at MD3 elevation 1,
  rises to 2 under the pointer, and lies flat when disabled. The other button
  styles stay flat, as MD3 specifies.
* **The navigation drawer keeps its destinations clear of the system bars**
  ([#608](https://github.com/belluikit/bellui/issues/608)). On phones and
  tablets the drawer's first destination was drawn under the status bar,
  because the drawer ignored the canvas's interactive area. The drawer surface
  still reaches the screen edges, but its content now starts below the status
  bar, scrolls clear of the home indicator, and keeps clear of a left-side
  notch in landscape.
* **Partial repaint no longer darkens or undims a modal drawer's page**
  ([#605](https://github.com/belluikit/bellui/issues/605)). Two faults showed
  when a modal navigation drawer was open over an animation. On a frame with
  nothing to repaint, an object reaching across the canvas origin, such as the
  drawer's shadow or content scrolled past the edge, was painted anyway with
  no clip. The semi-transparent shadow built up until the drawer turned black.
  Such frames now paint nothing. Separately, a modal pop-up's scrim fades with
  its entrance and exit animations but was never refreshed itself, so partial
  repaint redrew it only where the pop-up's content was. On an iPad that left
  the page beside the drawer undimmed. The scrim is now refreshed with the
  pop-up.
* **Partial repaint no longer cuts text that is placed but not sized**
  ([#602](https://github.com/belluikit/bellui/issues/602)). Painters draw a
  `canvas.Text` at its natural size even when its own box is smaller. Partial
  repaint looked only at the box, so when a dirty region crossed just the
  overflowing glyphs, they were cleared and not drawn again. In the gallery
  this cut the bottom half off a navigation drawer caption whenever a progress
  indicator animated behind the drawer. Partial repaint now goes by where an
  object actually draws: text grown to its natural size, strokes and italic
  overflow, and box-shadow blur. The navigation drawer also sizes its captions
  now.
* **Hiding the only visible child of a container clears it on desktop**
  ([#599](https://github.com/belluikit/bellui/issues/599)). With partial
  repaint, which desktop uses by default, the object stayed on screen until
  something else repainted over it, because the walk that finds what changed
  visited no child there and kept the hidden one as if it were still shown.
  Hiding one of several children was not affected.
* **A window first drawn while covered no longer comes up empty**
  ([#595](https://github.com/belluikit/bellui/issues/595)). With partial
  repaint, now the desktop default, frames the WebGPU painter couldn't open,
  such as while a window is still being shown, drew nothing. The dirty-region
  bookkeeping moved on as if they had drawn, so the window could show only its
  background until something in it changed. The next frame that opens now
  repaints in full.
* **Mobile partial repaint keeps the screen's content, and actually runs**
  ([#591](https://github.com/belluikit/bellui/issues/591)). With the
  `partialrepaint` tag, a frame that redrew a small area also redrew any
  full-screen background unclipped, so everything outside that area
  disappeared until it was redrawn (seen on an iPad). Separately, the
  fallback to full repaint meant for a background→resume also ran when the
  app first started, so partial repaint never ran at all on mobile.
* **GL: box shadows draw at their colour's opacity, anti-aliased edges keep the
  window opaque, and `RepaintBoundary` edges match drawing in place**
  ([#580](https://github.com/belluikit/bellui/issues/580)). The GL painter
  blended the alpha channel like the colour, which squared an edge's coverage. A
  shadow's alpha came out squared, so shadows drew lighter than their colour
  asked: a black shadow at alpha 160 over white drew at 153 instead of 94. The
  window's alpha fell along anti-aliased edges, which `Canvas.Capture()` returned
  as a dark fringe. And a boundary's cached image stored the wrong coverage.
  Alpha now blends as coverage, and boundaries are blitted premultiplied.
* **Windows: programs starting at once load ANGLE reliably**
  ([#577](https://github.com/belluikit/bellui/issues/577)). The #438 fix
  still renamed each program's copy of a DLL over the one already installed.
  Windows holds a file exclusively while it is being replaced, so a program
  checking it at that moment could not open it and failed with "unable to
  load ANGLE after installation: <nil>". A complete copy is now never
  replaced, and when loading still fails the error says why.
* **Content inside a `RepaintBoundary` draws like content outside it**
  ([#570](https://github.com/belluikit/bellui/issues/570)). A boundary's cached
  image was drawn at its exact, fractional position and resampled, so text and
  edges inside it came out softer than the same content drawn directly, and an
  edge flush with the boundary lost its anti-aliased fringe. The image is now
  placed on whole device pixels with a small margin, and rendered again when the
  boundary moves by a fraction of a pixel; with the WebGPU painter it matches
  drawing in place to within one colour level on partly transparent edges.
* **On mobile, boundary content that was off screen appears when scrolled into
  view** ([#564](https://github.com/belluikit/bellui/issues/564)), as on desktop
  since #571: the mobile paint walk now culls, and culled a boundary's render by
  clips outside it.
* **A `RepaintBoundary` that leaves the window frees its GPU texture**
  ([#569](https://github.com/belluikit/bellui/issues/569)). Both painters
  kept every boundary's off-screen texture, width × height × 4 bytes, until
  the window closed, so pages built with boundaries added to GPU memory each
  time they were left. A boundary nothing has drawn for a minute is now freed.
* **Taps no longer reach widgets scrolled out of view inside a nested scroll**
  ([#566](https://github.com/belluikit/bellui/issues/566)). A scroll or other
  clipping container inside another gave its children its own bounds as their
  clip, without the clip it sits in, so a horizontal list scrolled up under a
  header could take a tap meant for the header. Hit testing, the hit-test
  index, the software painter and the accessibility tree now use the region
  the clipping ancestors leave visible, as the GPU painters already did.
  `driver.ClipBoundsForObject` and `driver.GeometryForObject` report that
  region too, which is narrower than before for an object in nested clips.
* **`Canvas.Capture()` with the GL painter includes changes made just before
  it** ([#565](https://github.com/belluikit/bellui/issues/565)). The capture
  painted without first taking the frame's refreshes off the queue, so a
  `RepaintBoundary` whose content had just changed was captured from its old
  image.
* **Cards and other boundary content inside a scroll draw, and no longer crash
  the WebGPU painter** ([#564](https://github.com/belluikit/bellui/issues/564)).
  A `RepaintBoundary` painted while the window was still occluded crashed the
  WebGPU painter, or was left cached blank; a rounded clip inside a boundary,
  such as a `Card`'s, was stamped at the boundary's share of the window, so the
  card drew only its top-left corner; and with either painter, content that was
  off screen when its boundary first rendered stayed missing after scrolling
  into view.
* **`Canvas.Capture` from a goroutine no longer crashes on desktop**
  ([#562](https://github.com/belluikit/bellui/issues/562)). With `-tags gl`, a
  capture from a goroutine could segfault inside a GL call; with either
  painter, it painted the window at the same time as the render loop. A
  capture called off the main thread now paints and reads back on the main
  thread, and waits for it.
* **Scroll containers inside a `RepaintBoundary` paint again**
  ([#559](https://github.com/belluikit/bellui/issues/559)). With `-tags gl`, a
  scroll inside a boundary painted nothing, and a boundary inside a scroll lost
  its content; with either painter, a scroll inside a boundary inside a scroll
  painted nothing. A boundary now renders its content with clips of its own, and
  the clips around it apply where its cached image is drawn.
* **Labels no longer allocate on every frame**
  ([#554](https://github.com/belluikit/bellui/issues/554)). A label's renderer
  built a new list of its objects each time the toolkit walked the tree, several
  times a frame. It now hands back the same list until the label's objects
  change (it becomes selectable, or gains a tooltip). With 100 animated cards
  (`hack/perfscenes -scene spinner -n 100`, M3 Max) that is about 60 fewer
  allocations and 1 KB less garbage per frame.
* **Mobile, `partialrepaint`: the screen-reader focus ring no longer leaves a
  ghost** ([#551](https://github.com/belluikit/bellui/issues/551)). The ring is
  painted over the content after the walk and stood for no canvas object, so
  the dirty region ignored it: a ring that moved left its old outline in the
  retained canvas texture, and one that stayed was painted over itself every
  frame. The driver now marks where the ring was and where it is.
* **Frames where many objects change spend less time freeing textures**
  ([#543](https://github.com/belluikit/bellui/issues/543)). With 2,000
  labels re-texted every frame, the step that frees the textures of refreshed
  objects went from about 0.41 ms to 0.35 ms of CPU per frame on an M3 Max.
  It now looks each object up once instead of twice, and the WebGPU painter
  skips its 3D-scene cache for objects that aren't 3D scenes.
* **x/mmedia: pausing a looping player sticks**
  ([#527](https://github.com/belluikit/bellui/issues/527)). A pause or stop
  that landed as a looping clip ended was undone when the player restarted
  the clip. A looping `AudioPlayer` stopped for good at the end of its first
  pass; it now loops. A clip paused straight after `Play` no longer jumps to
  its end.
* **macOS and Windows apps no longer carry Linux D-Bus code**
  ([#526](https://github.com/belluikit/bellui/pull/526)). The system tray's
  Linux notifier, and the D-Bus library it uses, were compiled into every
  platform's build. With systray v1.12.2 they are built only for Linux and
  the BSDs, which makes a macOS app about 0.3 MB smaller.
* **x/mmedia: no freeze after seeking back**
  ([#513](https://github.com/belluikit/bellui/issues/513)). A seek could throw
  away the first frames decoded at its target, so the picture froze until the
  first remaining frame was due, about half a second and sometimes over a
  second. The seek now discards only what was decoded before it.
* **Typing into a large text field no longer leaks memory**
  ([#508](https://github.com/belluikit/bellui/issues/508)). Each keystroke in
  a multi-line `Entry` kept a full copy of the document in memory: about 30 MB
  per key on a 500,000-line document. Old copies are now freed.
* **Audio files at different sample rates play at the right speed**
  ([#506](https://github.com/belluikit/bellui/issues/506)). In `x/mmedia`, a
  48 kHz file played after a 44.1 kHz one in the same app ran at 0.92× speed,
  picture included.
* **Smooth 60 fps video with sound**
  ([#504](https://github.com/belluikit/bellui/issues/504)). In `x/mmedia`, a
  1080p 60 fps video with audio played in slow motion at about 0.6× speed and
  31 fps, and 720p60 dropped about 8 frames a second. Both now play at full
  speed and 60 fps with no drops. Picture and sound line up better on every
  video: on average within about 1 ms instead of 25 ms, with peaks of about
  10 ms instead of 100 ms.
* **Video seeking, looping and the end of playback**
  ([#501](https://github.com/belluikit/bellui/issues/501),
  [#502](https://github.com/belluikit/bellui/issues/502)). In `x/mmedia`:
  * Seeking back no longer freezes the picture until playback catches up.
    On a real clip the picture now moves within 0.2 s of any seek, where
    backward seeks used to freeze it for 1 to over 5 seconds.
  * A looping player keeps playing after it wraps. Before, the picture froze
    at the end, the time kept counting, and pause left the player "playing".
  * Clips shorter than a second play instead of showing nothing.
  * The progress bar reaches the end when a video finishes, and the time stops
    there instead of running on.
* **Infinite progress bars animate again**
  ([#497](https://github.com/belluikit/bellui/issues/497)). A
  `ProgressBarInfinite` drew a still bar: nothing started its animation once
  it was created. It now starts when the bar is first drawn, and stops while
  the bar is hidden instead of running on unseen.
* **Default widgets follow the Material 3 spec more closely**
  ([#494](https://github.com/belluikit/bellui/issues/494)). The light theme's
  surfaces were 2 to 10 tones darker than Material's, so fields and containers
  came out heavy grey; they now use Material's tones. Unchecked checkboxes and
  radios are empty outlines instead of grey blocks. A filled text field has a
  bottom line in place of a full frame. A split's divider no longer draws a
  black strip in dark mode. Card titles are 16 px medium weight (Material's
  Title Medium) instead of 24 px bold, and card content lines up with the
  title, which makes it 2×padding narrower.
* **Busy screens use 12–15% less CPU and about half the memory churn**
  ([#492](https://github.com/belluikit/bellui/issues/492)). Four sources of
  per-frame overhead are gone: a refresh-queue set that allocated on every
  refresh, a text measurement that allocated on every change, a theme lookup
  that allocated on every call, and repeated renderer lookups during painting.
  On an M3 Max, re-texting 2,000 labels every frame went from 101 to 111 fps
  and from 1.5 MB to 0.68 MB of garbage per frame.
* **Updating label text costs about a sixth less CPU**
  ([#492](https://github.com/belluikit/bellui/issues/492)). A screen that
  re-texts 2,000 labels every frame went from 9.1 to 7.6 ms of CPU per frame,
  and from 678 to 637 KB allocated. A label no longer looks up its window to
  check whether it can be selected, works out the locale's text direction
  once per locale instead of per row, refreshes its text once instead of once
  per line, and keeps its average character size between frames.
* **Label text updates cost about a fifth less CPU and a third less memory**
  ([#492](https://github.com/belluikit/bellui/issues/492)). A screen that
  re-texts 2,000 labels every frame spends 2.2 ms on it instead of 2.8 ms, and
  allocates 416 KB per frame instead of 638 KB. A one-line label now builds its
  single row directly, shows its text without copying it, and reuses its layout
  buffers; looking up a text measurement no longer hashes the whole key the
  slow way.
* **Updating a label or an entry costs about a third less**
  ([#488](https://github.com/belluikit/bellui/issues/488)). Each SetText laid
  out and refreshed the widget's text twice. It now does it once: on an M3
  Max, a label's SetText went from 1.6 to 1.05 µs and 22 to 15 allocations,
  and a screen re-texting 2,000 labels every frame from 85 to 100 fps.
* **A screen where little changes does almost no layout work**
  ([#487](https://github.com/belluikit/bellui/issues/487)). Every frame still
  visited every object to check its minimum size. Now a frame visits only the
  paths to what was refreshed: on an M3 Max, a static screen of 500 cards with
  a spinner went from 1.8 ms to 0.01 ms of layout work per frame, and from 3.6
  to 2.5 ms of CPU. Show, Hide and SetMinSize, which refresh nothing, still
  re-lay out the window.
* **Screens where many widgets change every frame lay out a third faster**
  ([#487](https://github.com/belluikit/bellui/issues/487)). With 500 cards
  each updating a label and a progress bar every frame, the per-frame layout
  pass went from about 1.5 ms to 0.94 ms of CPU, and drawing got a little
  cheaper too. The layout and drawing walks look objects up in global maps
  only when the answer can have changed, and a progress bar no longer
  re-measures its text on every update.
* **Long scrolled screens stay smooth on phones and tablets**
  ([#481](https://github.com/belluikit/bellui/issues/481)). The mobile driver
  still drew everything a scroll container holds, including what was scrolled
  out of view, so its cost grew with the length of the list. It now skips cards
  and other clip-owners out of view, as the desktop driver does. Both drivers
  also stop setting up a clip for each skipped card and stop indexing its
  contents for touch. On a Pixel 9a, a screen of 500 cards and a spinner went
  from 40 fps at 26 ms of CPU per frame to 60 fps at 10.7 ms, and 2000 cards
  from 15 fps at 67 ms to 60 fps at 14.7 ms. On an iPad (10th generation), 2000
  cards went from 30 fps at 19.9 ms to 60 fps at 7.1 ms; 500 cards were already
  at 60 fps there and cost about the same. On an M3 Max, 2000 cards went from
  3.2 to 2.5 ms per frame. Pixels are unchanged.
* **Animations follow the display's refresh rate**
  ([#480](https://github.com/belluikit/bellui/issues/480)). The desktop event
  loop drew at most 60 frames a second, whatever the display. It now paces
  to the fastest monitor a window is on: on a 144 Hz display, a screen of 500
  cards with a spinner animates at 144 fps instead of 60.
* **Shapes and text draw in batches on WebGPU**
  ([#475](https://github.com/belluikit/bellui/issues/475),
  [#467](https://github.com/belluikit/bellui/issues/467)). Every rectangle,
  circle and text was its own GPU draw, and every text its own texture.
  Rectangles, rounded rectangles, circles and single-line text are now drawn
  as instances of one pipeline, many per draw, with text from a shared glyph
  atlas. On an M3 Max, 20,000 moving shapes went from 32 to 60 fps at about
  half the CPU, and their 274 MB of allocator cache is gone; 2,000 changing
  labels use about 30% less CPU, screens of cards 5–12% less. Text on
  fractional pixel positions is placed at quarter pixels instead of being
  filtered, so it is slightly sharper there. `BELLUI_BATCH=0` turns batching
  off.
* **Idle apps no longer use CPU**
  ([#470](https://github.com/belluikit/bellui/issues/470)). The desktop event
  loop woke 60 times a second even when nothing changed. While no window needs
  painting and no animation runs, it now wakes once a second for housekeeping;
  input and work from other goroutines still wake it at once. On an M3 Max, a
  small idle window went from 170 ms of CPU per 10 s to under 10 ms.
* **Apps use about 25 MB less memory, and allocate 60 MB less at startup**
  ([#469](https://github.com/belluikit/bellui/issues/469)). Measuring the
  first text scanned every font installed on the system, to find one for the
  user's language, even when the bundled fonts covered all the text. The scan
  now runs only when text needs a character the bundled fonts lack. On an M3
  Max, a small window allocates 15 MB at startup instead of 77 MB, and idles
  at 52 MB instead of 76–79 MB.
* **Cards cost less memory and CPU on WebGPU**
  ([#466](https://github.com/belluikit/bellui/issues/466)). Each card clips its
  content to its rounded corners, and every clip cleared the whole window's
  stencil buffer first, once per card per frame, including cards scrolled out
  of view. Clips now erase only what they drew, and skip cards outside the
  visible area. On an M3 Max, a grid of 500 cards uses about 33 MB less memory
  and 5–10% less CPU per frame.
* **Static and scrolled screens use about 40% less CPU**
  ([#464](https://github.com/belluikit/bellui/issues/464)). Every frame walked
  every object a scroll container holds, including the ones scrolled out of
  view, and asked every widget for its minimum size again. Cards and other
  clip-owners out of view are now skipped when painting, and a widget is asked
  for its minimum size only when it was refreshed or resized. On an M3 Max, a
  screen of 500 cards and a spinner went from 9.7 to 5.6 ms of CPU per frame
  (Fyne: 4.0 ms). Pixels are unchanged.
* **Less CPU per frame on screens with many widgets**
  ([#458](https://github.com/belluikit/bellui/issues/458)). Every frame read
  the system clock once for each widget, to keep its cached renderer alive. It
  now reads it once per frame. A static screen of 500 cards uses about 15% less
  CPU per frame on an M3 Max.
* **Screens that update many widgets are up to 4× faster**
  ([#457](https://github.com/belluikit/bellui/issues/457)). Every widget
  setter checks that it runs on the main goroutine, and the check took a stack
  trace, which cost most of a busy frame's CPU. It now reads the goroutine's
  ID directly on amd64 and arm64, in about 2 ns instead of 1.4 µs. On an M3
  Max, 2000 labels re-texted every frame went from 10 to 47 fps, and 500
  updating cards from 16 to 50–54 fps.
* **Content moved to another window repaints there**
  ([#448](https://github.com/belluikit/bellui/issues/448)). Moving a widget
  from one open window to another left it registered to the first, so its
  refreshes repainted the window it had left instead of the one showing it,
  for as long as both were open. It now belongs to the window that paints it.
* **Drawing a frame with the default (WebGPU) painter no longer allocates per
  draw** ([#447](https://github.com/belluikit/bellui/issues/447)). Each draw
  built its vertices and uniform block in new memory, and each rounded clip
  built two rectangles for its stencil stamp. Draws now reuse buffers the
  painter keeps. With 100 animated cards (`hack/perfscenes -scene spinner -n
  100`, M3 Max) a frame allocates 2.0 KB instead of 43 KB, 93 allocations
  instead of 684, and the measured window runs no garbage collections where
  it ran two or three. Frame time is unchanged within noise.
* **Apps parse each bundled font once, not once per text style**
  ([#446](https://github.com/belluikit/bellui/issues/446)). Every text style
  (regular, bold, italic, monospace, …) built its own font chain and parsed
  the 4.2 MB bundled emoji font again for it. Chains now share one parse of
  each font file. A window of 100 cards parses 7 font files at startup instead
  of 10, and allocates 4 MB for them instead of 12 MB.
* **GL painter: box shadows are cached, and no longer leak out of scroll
  containers** ([#444](https://github.com/belluikit/bellui/issues/444)). With
  `-tags gl`, every shadow was re-rendered into new textures every frame,
  scrolled out of view or not; a static screen of 100 cards now costs 2.2 ms of
  CPU per frame instead of 10.6 ms. A shadow is now also clipped like the rest
  of its container, as it already was with the default WebGPU painter: before,
  the shadows of cards scrolled partly out of a scroll container were painted
  outside it.
* **Box shadows are soft again**
  ([#442](https://github.com/belluikit/bellui/issues/442)). Both painters
  divided a `canvas.BoxShadow`'s blur radius by the texture width twice, so
  the blur did nothing and Card, Button, menu and dialog elevation showed as
  a hard-edged dark band. `BlurRadius` now means what it does in CSS: the
  shadow is blurred by a Gaussian of sigma `BlurRadius/2`. `canvas.BackdropBlur`
  uses the same meaning; it used to blur by about 1.7 times its radius, so the
  same radius now blurs about a third as much. Wide blurs are drawn at reduced
  resolution, so they cost less and show no bands.
* **Windows: programs starting at once no longer fail to load ANGLE**
  ([#438](https://github.com/belluikit/bellui/issues/438)). On a machine
  without ANGLE, programs using the mobile driver download it and install it
  into the user's profile. Two of them starting together could each read a
  DLL the other was still writing, or fail to replace one the other had
  already loaded, and panic with "unable to load ANGLE after installation".
  Each DLL is now written to a temporary file and renamed into place, and an
  install another program already finished is used as it is.
* **Desktop windows animate at a steady 60 fps**
  ([#427](https://github.com/belluikit/bellui/issues/427)). The event loop
  timed each frame from the moment it woke up, so every slightly late wake-up
  pushed all later frames back. Animations ran at about 57.6 fps on macOS even
  with time to spare. Frames now stay on a 1/60 s grid.
* **Scrolled content out of view no longer costs GPU encoding**
  ([#427](https://github.com/belluikit/bellui/issues/427)). A scroll container
  paints all its content every frame, and the WebGPU painter encoded a draw for
  every object, even the ones the clip hides. It now skips a draw that lies
  wholly outside the clip. A static screen of 500 cards uses 20% less CPU per
  frame on an M3 Max, and 500 cards updating every frame 31% less. The pixels
  drawn are unchanged.
* **Two fingers scroll in native Android and iOS apps**
  ([#402](https://github.com/belluikit/bellui/issues/402)). Two fingers moving
  together now scroll the page, as they already did in the browser and on
  desktop touchscreens, including past widgets that keep one-finger drags for
  themselves, such as charts and the data grid. A released flick carries on
  and stops when a finger lands. One finger scrolls by dragging as before.
* **x/charts: a 3D chart with several series rotates as a whole**
  ([#399](https://github.com/belluikit/bellui/issues/399)). Each 3D series drew
  its own scene, so orbiting or zooming moved only one of them and the series
  could not hide each other in depth. All 3D series of a chart now share one
  scene and one camera.
* **x/charts: charts no longer rebuild on every frame**
  ([#396](https://github.com/belluikit/bellui/issues/396)). Every layout rebuilt
  the chart, and the rebuild triggered another layout, so idle charts were
  rebuilt about 60 times a second. For 3D charts each rebuild allocated a new
  GPU texture, which took a phone browser's GPU memory past 4 GB in seconds and
  crashed it. A chart now rebuilds only when its size or content changes.
* **x/tables: the data grid scrolls by finger**
  ([#394](https://github.com/belluikit/bellui/issues/394)). A touch drag on the
  grid reached its mouse drag handler, which ignored it, so the grid could not
  be scrolled on phones and tablets. Drags without a mouse button down now
  scroll the body; mouse drags still don't.
* **Mobile: touches are no longer lost or renumbered mid-gesture**
  ([#392](https://github.com/belluikit/bellui/issues/392)). On iOS, lifting one
  finger gave a finger still down a new id, so after a pinch the remaining
  finger could pan or tap. On Android, a touch the system cancelled (another
  app opened on top while the finger was down) was reported as a move and never
  ended. iOS now keeps each touch's id until it ends, Android and iOS report a
  cancelled touch as a cancel (no tap, no long press), and a touch keeps the
  window it began in if another window opens while the finger is down. If its
  window closes instead, the touch is cancelled there, and it no longer taps
  the closed window's content.
* **Web: a page wider than the screen no longer squeezes the whole UI**
  ([#387](https://github.com/belluikit/bellui/issues/387)). When content needed
  more room than the browser viewport, the canvas grew past it and the frame
  was drawn squeezed sideways until the next window resize. In the browser the
  canvas now stays the size of the viewport and wider content is clipped, as
  on mobile.
* **Web: GPU memory was never freed, so Android killed the tab**
  ([#385](https://github.com/belluikit/bellui/issues/385)). In the browser,
  releasing a WebGPU texture or buffer did nothing; its memory waited for
  JavaScript's garbage collector, which ignores GPU memory pressure. The
  shadow, off-screen and per-frame resources bellui creates piled up — on a
  Pixel 9a Chrome's GPU memory reached 2.1 GB and the tab crashed within 40
  seconds. They are now destroyed when bellui is done with them; the same
  test ran 3 minutes with GPU memory bounded at 600–750 MB.
* **Web: touch works on phones and tablets**
  ([#378](https://github.com/belluikit/bellui/issues/378)). Only the click a
  browser synthesises after a tap reached the app, so nothing could be scrolled
  or dragged by finger. Finger contacts now go through the same gesture
  handler as the mobile driver — drags, flick scrolling, long-press and
  double-tap — and the page no longer pans or zooms under the app.
* **Web: keyboard users can leave a multi-line field**
  ([#357](https://github.com/belluikit/bellui/issues/357)). A multi-line
  `Entry` and the x/dag canvas keep Tab for themselves, and the way out,
  Ctrl+Tab, never reaches a web page because browsers use it to switch tabs, so
  a keyboard-only user was trapped (WCAG 2.1.2). Escape followed by Tab or
  Shift+Tab now moves focus out of such a widget, on every platform. Escape
  still closes a pop-up or dialog first; the Escape after that frees the next
  Tab.
* **Sign-in tokens from before v1.1.0 are deleted**
  ([#355](https://github.com/belluikit/bellui/issues/355)). Since tokens are
  stored per app, the old shared `bellui-auth/<provider>.enc` was no longer
  read, but nothing removed it, and signing out did not either, so a refresh
  token that still decrypts stayed on disk. It is now deleted the first time
  any app saves or clears a token for that provider, even when that save or
  clear fails, as it does for an app without an ID.
* **x/mmedia: video playback uses far less memory at high resolution**
  ([#110](https://github.com/belluikit/bellui/issues/110)). The decode-ahead
  queue held 120 frames whatever their size: about 1 GB at 1080p and 4 GB at
  4K. It is now sized to a 128 MB budget, between 8 and 120 frames, so small
  videos are unchanged. Playing a 1080p clip peaked at 2.1 GB of memory and
  now peaks at about 470 MB on a Mac, with no more frames dropped than
  before. A shallower queue tolerates a shorter decode stall (about half a
  second at 1080p30); that has not yet been measured on a phone.

## v1.1.2 — 2026-10-16

Fixes a memory leak that every app had: content removed from a window was
never freed. Also makes the slider's value indicator keep up while dragging.
The `x/*` modules are re-released at v1.1.2 unchanged, and the `bellui`
command is released alongside as `cmd/bellui` v1.0.1 (see
`cmd/bellui/CHANGELOG.md`).

### Fixed

* **Memory leak: content removed from a window stayed in memory for the
  window's lifetime** ([#380](https://github.com/belluikit/bellui/issues/380)).
  The canvas kept a lookup from every object it had ever drawn to its render
  node and never removed entries, so a replaced page — with all its data —
  could not be collected. In the gallery, every page visit kept about 8 MB;
  in the browser this grew past 1 GB in minutes and Android closed the tab.
  Entries for objects the latest layout pass no longer reaches are now
  dropped.
* **Slider: the value indicator keeps up while dragging.** It was rebuilt
  for every drag event, replacing the popup and restarting its fade-in each
  time, so it lagged behind the thumb. It is now built once per drag and
  updated in place.

## v1.1.1 — 2026-10-16

A patch release for x/dag. The toolkit itself is unchanged from v1.1.0; the
other `x/*` modules are re-released at v1.1.1 to keep one version across the
repository. The `bellui` command is released alongside as `cmd/bellui` v1.0.0,
its first tag (see `cmd/bellui/CHANGELOG.md`).

### Fixed

* **x/dag: note text no longer overflows its box when zoomed.** The box was
  sized from the text measured at the base size and scaled by the zoom, but a
  fractional text size draws like the next whole pixel size
  ([#374](https://github.com/belluikit/bellui/issues/374)), so at zoom 0.67 (the
  gallery's default view) a one-line note ran 28 px past its box. Notes now
  measure at the size they are drawn.
* **x/dag: palette entries show their whole port summary.** The second line
  sat in a fixed 14 px box, and its arrow comes from a fallback font whose line
  is about 22 px at 11 pt, so it was cut off. Entries now size to their text.

## v1.1.0 — 2026-10-16

Android's Storage Access Framework becomes usable, two long-standing cgo
memory bugs in the Android bridge are fixed, and the test helpers stop
shipping in production binaries. The minor bump is for the new
`storage.CreateChild` API. Apps that use `auth` should read *Changed*:
sign-in tokens are now kept per app, so users sign in once more after
upgrading. Everything else is additive or a fix. This is also the first
release made with the repository public.

### Added

* **`storage.CreateChild`, for stores that name their own children**
  ([#303](https://github.com/belluikit/bellui/issues/303)). `storage.Child`
  does path arithmetic — it names a resource whether or not anything is
  there — and that does not work where the store assigns identity. Under
  Android's SAF a document ID is opaque and `DocumentsContract` hands the URI
  back only on creation, so a folder the user picked could not be scaffolded
  into at all. `CreateChild(parent, name, listable)` asks the store to make
  the resource and returns what it called it, and
  `repository.ChildCreatingRepository` is the optional capability a repository
  implements to answer it. Repositories that can name a child by path
  arithmetic implement nothing: for them `CreateChild` is `Child` plus
  `CreateListable` or an empty `Writer`, and it verifies the resource exists
  before returning rather than handing back a URI pointing at nothing.
* `driver/software.WindowlessCanvas`, so the software driver's constructors
  return a nameable type without reaching into `bellui/test`
  ([#304](https://github.com/belluikit/bellui/issues/304)).

### Changed

* **Sign-in tokens are stored per app**
  ([#335](https://github.com/belluikit/bellui/issues/335)). Every bellui app
  on a machine shared one `bellui-auth/<provider>.enc`, so one app could read
  another's sign-in. Tokens now live under `bellui-auth/<app ID>/`, and the
  app ID is part of the encryption key. **Behaviour change:** tokens saved by
  an earlier version are not read, so users sign in once more after
  upgrading; and `SaveToken`, `LoadToken` and `ClearToken` now need an app ID,
  returning the new `auth.ErrNoAppID` without one (Preferences already need
  it).

### Fixed

* **Ctrl+Tab moves focus out of a widget that keeps Tab**
  ([#340](https://github.com/belluikit/bellui/issues/340)). A multi-line
  `Entry` and the x/dag canvas keep Tab and Shift+Tab for themselves, and every
  Tab with a modifier went to the shortcut path, so a keyboard-only user who
  tabbed into one could not leave it (WCAG 2.1.2). Ctrl+Tab and Ctrl+Shift+Tab
  now move focus to the next and previous widget from any such widget, on the
  desktop, embedded and mobile drivers. **Behaviour change:** while a widget
  that keeps Tab is focused, Ctrl+Tab no longer reaches the app's main-menu or
  widget shortcuts; on every other widget it still does. The web build is not
  covered yet: browsers keep Ctrl+Tab for themselves
  ([#357](https://github.com/belluikit/bellui/issues/357)).
* **GitHub sign-in asks for GitHub's scopes**
  ([#335](https://github.com/belluikit/bellui/issues/335)). The OpenID
  default (`openid email profile`) was applied before the GitHub branch, so
  GitHub never got its own default of `user:email read:user`.
* **`desktop.App` is implemented on every desktop platform**
  ([#338](https://github.com/belluikit/bellui/issues/338)). It gained
  `SetSystemTrayTooltip` and `SetSystemTrayOnTapped`, but the app did not
  forward them on macOS, Windows or Linux/BSD, so the documented
  `if desk, ok := a.(desktop.App); ok { … }` check was always false and an
  app following it silently got no system tray.
* **The test helpers no longer ship in production binaries**
  ([#304](https://github.com/belluikit/bellui/issues/304)). `driver/software`
  imported `bellui/test` for one interface and two constructors, and
  `bellui/test` imports testify — so every desktop and web binary linked
  testify, `gopkg.in/yaml.v3`, spew, difflib and `testing`. In the js/wasm
  build of `cmd/bellui_settings` that was **988,505 bytes**, 2.09% of the
  artifact, and 208 yaml symbols. The canvas moved to `internal/memcanvas`;
  the public API is unchanged, since `test.WindowlessCanvas` and
  `test.SoftwarePainter` are now aliases of the moved types. A CI gate keeps
  it that way.
* **Android: every write to a file was a double free**
  ([#315](https://github.com/belluikit/bellui/issues/315)). `writeStream`
  freed the buffer the Go caller had allocated with `C.CBytes` and frees
  itself, which Scudo catches and turns into an abort — *"invalid chunk state
  when deallocating"*. Pre-existing; found by the first complete
  `hack/safprobe` run.
* **Android: `contentURIGetFileName` corrupted the heap and answered the wrong
  name** ([#315](https://github.com/belluikit/bellui/issues/315)). It returned
  a string literal on its error path, which the Go caller frees — `free()` on
  static storage. It also queried the raw URI, but `_display_name` is a column
  of the *document*, so a tree URI had no row to find and `Name()` fell back to
  the percent-encoded document ID: `primary%3ADocuments` where a user expects
  `Documents`. The same literal-return shape was in `listContentURI` and
  `listURI`.
* **Android: a picked SAF folder can be scaffolded into**
  ([#303](https://github.com/belluikit/bellui/issues/303)). `CreateChild` for
  `content://` goes through `DocumentsContract.createDocument`, and refuses a
  duplicate name rather than letting the provider silently invent
  `"name (1)"`. `Child` resolves an existing child by display name, and
  reports `storage.ErrNotExists` for one that is not there instead of a URI
  that looks real. `Exists` and `Delete` work for `content://`. `Parent`
  remains unsupported, and now says why: SAF exposes no upward link.
* **Android: listing a subdirectory listed the picked folder instead**
  ([#303](https://github.com/belluikit/bellui/issues/303)). `List` and
  `CanList` took their document ID from `getTreeDocumentId`, which returns the
  *root's* ID for any URI under the tree — so a scaffolded tree looked flat.
* **Android: folder grants survive a restart**
  ([#303](https://github.com/belluikit/bellui/issues/303)). Nothing called
  `takePersistableUriPermission`, so every pick was single-use and an app
  could not store a folder URI and reopen it later.
* **Android: `listContentURI` leaked a JNI local reference per row**
  ([#303](https://github.com/belluikit/bellui/issues/303)) — a directory of
  any size overruns the 512-entry table, which aborts the process.
* **A pending double-tap no longer outlives its widget**
  ([#310](https://github.com/belluikit/bellui/issues/310)). A single tap on a
  `DoubleTappable` leaves a timer waiting `TapDoubleDelay` for a second one,
  and nothing cancelled it when the canvas went away — only a second tap did.
  It then dispatched into widgets whose renderers had been destroyed. Tap a
  widget, close the dialog holding it inside the double-tap window, and that
  was a nil dereference.
* `URI.Path()` now says what it is: the RFC3986 path component, and a
  filesystem path only under `file://`. On Android a `content://` URI gives
  `/tree/primary%3ADocuments`, which looks like a path, is not one, and
  resolves under `/` if handed to `os.MkdirAll`
  ([#303](https://github.com/belluikit/bellui/issues/303)).

### Note

The SAF behaviour above is verified on a device — 21 assertions against the
external-storage provider on an API 34 emulator, including the duplicate-name
refusal and a grant surviving a force-stop — using the new `hack/safprobe`
harness. The remaining gap is that the run was driven by hand rather than by
the harness's own script
([#314](https://github.com/belluikit/bellui/issues/314)).

### Dependencies

* `github.com/belluikit/systray` v1.12.1: an app's exit callback could run
  twice when `Quit` raced with the platform's own close handling; it is now
  guarded so it runs once.
* `github.com/belluikit/fsnotify` v1.10.2: synced with upstream fsnotify
  (v1.10.1 plus later fixes), keeping the fork's Windows fixes.
* `x/mmedia` requires `github.com/belluikit/goffmpeg` v0.4.1, whose prebuilt
  purego bridges were rebuilt and now expose the device-modes API
  ([#330](https://github.com/belluikit/bellui/pull/330)).

### Licensing

* The EmojiOne Color font ships with its license file again, and
  `THIRD_PARTY_NOTICES.md` now covers the fyne-x code and test assets, the
  vendored packages, every bundled font, the Material Design icons and the
  sign-in logos ([#325](https://github.com/belluikit/bellui/pull/325)).
  Attributions the rebrand had rewritten to "bellui-x" name fyne-x again.
* `x/mmedia` users on v1.0.0 should upgrade for the FFmpeg license files.
  x/mmedia v1.0.0 resolves `belluikit/goffmpeg` v0.4.0 and `goffmpeg-libs`
  v0.3.0, whose module zips carry no LICENSE, NOTICE or COPYING file; v0.4.1
  and v0.3.1, required since this release (see *Dependencies*), carry them.
  On all eleven platforms the static FFmpeg archives in the two
  `goffmpeg-libs` versions are byte-identical; besides the license files,
  only the prebuilt bridge library differs. (Added after the release, from
  [#339](https://github.com/belluikit/bellui/issues/339).)

### CI

* CI runs on GitHub-hosted runners with stock Go instead of self-hosted
  machines and the go-plus toolchain, and installs the system packages those
  images lack ([#325](https://github.com/belluikit/bellui/pull/325),
  [#329](https://github.com/belluikit/bellui/pull/329)).
* `apt-get install` needs `-y`: five Linux legs died the moment apt had an
  upgrade to do ([#307](https://github.com/belluikit/bellui/issues/307)).
* chromium is launched without `snap-confine`, which had refused to start it
  from the runner service and took every wasm package down with it
  ([#311](https://github.com/belluikit/bellui/issues/311)).
* `TestRender` asserts the rendered image rather than an exact PNG byte
  string, which go1.27's `compress/flate` changed
  ([#318](https://github.com/belluikit/bellui/issues/318)).
* The PowerShell go-plus assertions accept `(plus <version>)`, which go1.27's
  fork build reports ([#320](https://github.com/belluikit/bellui/issues/320)).

## v1.0.0 — 2026-08-05

The first **bellui stable**, closing out the v1.0.0-rc line
([#136](https://github.com/belluikit/bellui/issues/136)). The v1 line in one
paragraph: the MD3 foundation (tonal palettes, type scale, 36 components),
the text/IME/editor stack, the observable data-model layer, opt-in
screen-reader accessibility on five platform backends, deep platform
integration (native dialogs, runtime Wayland/X11 selection, clipboard
flavors, notifications, single-instance/open-with), the portable webview —
including the Linux CEF backend with its documented bundling costs
(docs/CEF-MAINTENANCE.md) — and the opt-in devtools inspector and
consent-first analytics. Everything below is new since v1.0.0-rc.5; the
rc.6 tag (2026-07-31) cut mid-section and shares this entry.

### Added

* **Desktop touchscreen gesture dispatch**
  ([#266](https://github.com/belluikit/bellui/issues/266)). The GLFW driver
  now receives real touch input on Windows (`WM_POINTER`) and Wayland
  (`wl_touch`) via the glfw fork's new touch callback (belluikit/glfw
  v1.10.0) and feeds it through the same gesture state machine the mobile
  driver runs — so a desktop touchscreen gets slop-cancelled taps, drags,
  double-tap and the hold-fire long-press, making the #259 file-dialog
  selection mode (and `event.LongPressable` generally) reachable from real
  desktop touch. Touch dispatches the mobile vocabulary (no hover, no
  `desktop.Mouseable`); on Windows this replaces the system's legacy
  touch-to-mouse emulation for bellui windows. X11 and macOS are unchanged
  (touch continues to arrive as an emulated mouse, which the press-and-hold
  entry below covers). Verify with `hack/touchprobe`.

* **Desktop touch flick-scrolls content**
  ([#291](https://github.com/belluikit/bellui/issues/291)). A touchscreen
  drag over scrollable content now scrolls it mobile-style: the drag rides
  the wheel's scroll dispatch as touch-sourced `event.ScrollEvent`s
  (`ScrollSourceTouch`), so nested-scroll propagation applies, and a flick
  keeps scrolling with the mobile decay curve until it fades, hits the
  boundary, or the next contact stops it. Mouse drags deliberately still do
  not scroll content, and Draggables under the finger (scrollbar thumbs,
  sliders) keep winning the gesture. Touch-sourced scrolls are
  direction-absolute in `widget.Scroll`: no RTL flip, no vertical→horizontal
  redirect — the content tracks the finger, as on mobile.

* **Desktop press-and-hold dispatches `LongPressed`**

  ([#266](https://github.com/belluikit/bellui/issues/266)). The glfw driver
  hold-fires the gesture the touch drivers already had (pre-rebrand tracker #758): a lone
  primary-button press held stationary for 300 ms dispatches `LongPressed`
  to the `LongPressable` under the pointer while the button is still down,
  and the release of a hold-fired press is not a tap. This applies to every
  primary press — mouse included, matching how GTK, Flutter and Qt
  long-press recognizers treat mice, and on a desktop touchscreen the
  synthesized events are indistinguishable anyway — so `Entry` word-selects
  on a slow click and the canvas file dialog's selection mode (#259) is now
  reachable on desktop. Unlike the touch drivers, the release of a
  hold-fired press dispatches nothing further: right-click keeps sole
  ownership of `TappedSecondary` on desktop. Windows and Wayland
  touchscreens now deliver real touch contacts past this path entirely
  (the touchscreen gesture dispatch entry above, belluikit/glfw#1).
  
* **Diagonal resize cursors, and a pointer affordance on the `InnerWindow`
  resize corner** ([#269](https://github.com/belluikit/bellui/issues/269)).
  `desktop.StandardCursor` gains `NWSEResizeCursor` and `NESWResizeCursor`
  (glfw 3.4 shapes; the driver falls back to the horizontal-resize shape
  wherever the platform cannot create a diagonal — an X11/Wayland cursor theme
  without it, or a Cocoa build without the private NSCursor selector — and
  wasm maps them to CSS `nwse-resize`/`nesw-resize`). `container.InnerWindow`'s
  resize corner now returns the NWSE shape, so on desktop the pointer signals
  the corner resizes before it is dragged.

* **Touch multi-select for the canvas file dialog — long-press selection
  mode** ([#259](https://github.com/belluikit/bellui/issues/259)). In
  open-multiple mode, long-pressing a file item enters selection mode: plain
  taps toggle set membership — the modifier-less counterpart to
  Ctrl/Cmd/Shift-click, for touchscreens and for mobile embeddings whose
  platform app provides no multi picker (the canvas-dialog fallback from
  #255). Escape or Android's Back leaves the mode before it cancels the
  dialog, closing the dialog by any path ends it too (as does deselecting the
  last file), the double-tap open shortcut is suspended while the mode is
  active, and the pointer modifiers keep their usual precedence throughout.
  As part of this, the mobile driver now gives Android's Back button the
  Escape meaning generally — a behavior change for existing apps, recorded
  under Changed below. The GLFW driver's press-and-hold dispatch (#266,
  above) makes the gesture reachable on desktop too.

* **Escape closes the innermost pop-up, menu or dialog**
  ([#229](https://github.com/belluikit/bellui/issues/229)). The drivers give
  Escape a default meaning ahead of key delivery: the focused widget gets
  first refusal through the new `event.EscapeHandler` (`Entry` while composing
  or with `OnEscape` set, the in-place cell editor, `TimePicker` holding a
  half-typed value), then overlays are asked innermost-first through
  `event.EscapeDismissible`, implemented by `widget.PopUp` — covering every
  canvas dialog, sheet and drawer. Modality does not block it: Escape is how a
  user cancels a modal dialog. Snackbars and toasts decline and pass the key
  beneath; an overlay that implements neither interface (a menu, a completion
  list) ends the search and keeps handling Escape through the focus path. The
  new `widget.PopUp.OnDismissed` hook lets a host route dismissal through its
  own close path, which is how a dialog cancelled with Escape still reports
  its result.

* **`x/mmedia` — media playback widgets, consolidated from
  `trendvidia/fyplayer`.** `MediaPlayer`, `VideoPlayer`, `AudioPlayer`,
  `SubtitleOverlay` and `TransportControls`, decoding through
  `belluikit/goffmpeg`. Both the `io.Reader` and the URL constructor forms are
  present, so HLS, RTSP and RTMP work — a playlist read as a byte stream is
  only text. The fifth `x/` module; not yet tagged.

  Two things to know before depending on it. It moves the FFmpeg binding from
  `goffmpeg v0.2.0` to `v0.4.0` (and `goffmpeg-libs` `v0.1.0` → `v0.3.0`),
  additive on the API it uses but a real version change; and it declares
  `go 1.26.2` rather than the `1.25.0` its siblings use, because
  `goffmpeg-libs` requires it. Source ref, rewrite set and verification are in
  `x/mmedia/PROVENANCE.md`.

* **`x/editor`: `Editor.ApplyGutter` and `Editor.ApplyDecorators`**
  ([#281](https://github.com/belluikit/bellui/issues/281)). The `Gutter`,
  `Decorators` and `SpanDecorators` fields were read exactly once, at first
  render — `RefreshGutter`/`RefreshDecorators` repaint the *installed* objects
  and `RefreshHighlighter` re-applies the `Highlighter` field, but nothing
  re-applied a swapped gutter or decorator set, so hosts had to seal their
  gutter composition at construction and mutate retained provider instances
  for anything dynamic. The new methods mirror `RefreshHighlighter`: they
  re-read the field(s), rebuild the gutter widget / decorator overlay (the
  editor's internal decorators — search matches, diagnostics, hover, links,
  redaction — are re-appended) and refresh the layout, so a gutter can be
  installed, swapped or removed on a live editor. Downstream, player's
  `CodeEditor` can drop its build-time-only `gutters` sealing
  (belluikit/player#45).

### Fixed

* **Android: a per-app language change applies without restarting the app**
  ([#288](https://github.com/belluikit/bellui/issues/288)). With `locale` and
  `layoutDirection` declared in the packaged manifest (#283, #287), an
  Android 13+ per-app language change reaches a foregrounded app as an
  in-place `onConfigurationChanged` — no activity recreation, and therefore
  no lifecycle crossing for the #282 foregrounding re-resolve to catch, so
  the app kept running in the old language until it was next backgrounded
  and brought forward. The native callback now forwards a
  configuration-change event through the app event queue (the send is
  unbounded, so the platform main thread never blocks) and the mobile driver
  answers it on its own goroutine with the same `lang.ResolveSystemLocale`
  seam: translations, CLDR formatting, collation and text direction
  re-resolve and every window re-lays-out in place. An explicit
  `lang.SetLocale` override still wins, and an unchanged locale skips the
  relayout, so the other declared configuration changes that land on the same
  path (rotation, dark mode, keyboard availability) cost only the locale
  lookup. Verified on a pixel143 AVD with `hack/deviceinfoprobe` and
  `hack/recreateprobe`; vendor builds whose relaunch mask still covers the
  change (ColorOS 16) keep recreating the activity and pick the new locale up
  on the foregrounding re-cross, as before.

* **Android: the in-place language change reaches ColorOS 16 devices too**
  ([#299](https://github.com/belluikit/bellui/issues/299)). ColorOS 16
  (OPPO/realme/OnePlus) adds `CONFIG_SCREEN_LAYOUT` to every per-app locale
  change mask, so the #288 in-place path never engaged there — each per-app
  language change relaunched the activity. The packaged manifest now declares
  `screenLayout` as well, which defeats the vendor hook; measured on an
  OPD2403, changes carrying the still-undeclared screen-size bits
  (fold/unfold, split-screen divider resizes) keep recreating exactly as
  before, while screen-layout-only transitions (ColorOS split-screen entry)
  now resize in place. Declaring the flag also fixed the `bellui package`
  resource table: the table-stripping generator blanked any attribute-flag
  name whose key-pool slot it shared with a dropped private entry —
  `screenLayout` was the casualty — making the name a hard manifest-compile
  error; every `configChanges` flag of the pinned SDK platform is now
  declarable and locked by tests.

* **Android: in-process activity recreation no longer hangs the app (ANR)**
  ([#283](https://github.com/belluikit/bellui/issues/283)). A configuration
  change the manifest does not declare — an Android 13+ per-app language
  override was the guaranteed trigger until `locale` was declared (#287,
  below), a display density/size change another — recreates the activity
  inside the surviving process, and the WebGPU painter kept presenting
  frames into the just-destroyed native window during the
  destroy→create gap; the poisoned surface then made the swap to the new
  window block forever, parking the platform main thread in the redraw
  handshake (on the emulator it also wedged the host GPU channel so *every*
  later app launch hung until the emulator process was restarted). The driver
  now tracks native-window liveness (`app.NativeWindowLive`): frames are
  skipped while the window is dead, and a frame already being recorded when
  the window dies is discarded instead of presented. Verified with
  `hack/recreateprobe` on a pixel143 AVD and an OPD2403 (ColorOS 16) through
  repeated locale-override and density recreations, rotation and
  background/resume cycles. The packaging template additionally declares
  `locale` in `configChanges` — completed by `layoutDirection` once the
  binres SDK table learned that flag
  ([#287](https://github.com/belluikit/bellui/issues/287), next entry) — and
  the recreation that still happens is now survivable.

* **`bellui package` Android manifests: `configChanges` flags newer than the
  gomobile-era SDK table now encode, and an unknown name fails loudly**
  ([#287](https://github.com/belluikit/bellui/issues/287)). The CLI's binres
  manifest encoder resolves each `|`-separated `configChanges` name against
  an embedded, stripped copy of the platform resource table that dated from
  the upstream gomobile era and silently dropped any name it did not know:
  `orientation|keyboardHidden|uiMode|locale|layoutDirection` encoded as
  0x2a4 — `layoutDirection` (API 17, bit 0x2000) simply vanished from the
  packaged APK. The table is now regenerated from a pinned platform
  (`binres.SDKPlatform` = android-35, recorded in the generated arsc.go
  header so regeneration is reproducible), which required teaching the
  binres decoder the modern aapt2 table encodings (sparse and offset16 entry
  indices, compact entries, staged-alias chunks, multi-package tables). The
  same mask now encodes as 0x22a4, verified against `aapt dump xmltree`, and
  an unresolvable flag name is a hard manifest-compile error naming the flag
  instead of silent data loss. With the table current, the packaging
  template declares `layoutDirection` alongside `locale` (#283's pair), so
  an Android 13+ per-app language change reaches the app as
  `onConfigurationChanged` instead of recreating the activity.

* **`bellui package` Android manifests: an unknown enum attribute value is a
  hard error instead of silently encoding 0**
  ([#295](https://github.com/belluikit/bellui/issues/295)). #287 made
  unresolvable `configChanges` *flag* names fatal, but the sibling enum
  branch kept the silent miss: a single-valued enum attribute matching no
  table value left the typed value zeroed, and 0 is a valid enum value for
  most attributes — `android:screenOrientation="typo"` compiled to a
  manifest that meant `landscape`. An unresolvable enum value now fails
  manifest compilation naming the value, the attribute and the pinned
  platform.

* **The CLI's aapt2-link step picks the newest installed SDK platform
  numerically** ([#296](https://github.com/belluikit/bellui/issues/296)).
  `binres.LatestAPIResourcesPath` sorted platform directories lexically, so
  a stray ancient `android-9` beat `android-36`. It now compares the API
  level as a number; preview and extension platform directories
  (`android-VanillaIceCream`, `android-36-ext4`) deliberately rank behind
  every numbered release and are only picked when nothing numbered is
  installed.

* **The binres aapt-golden tests run again**
  ([#297](https://github.com/belluikit/bellui/issues/297)). `TestEncode`,
  `TestTableRefByName` and `TestTableMarshal` were gated by a skip on any
  SDK newer than android-15, so on every real machine they never ran — and
  the checked-in golden had drifted from the encoder's synthesized
  build-version attributes years ago without anything noticing. The goldens
  are regenerated from the pinned android-35 platform, the encoder
  synthesizes the four build-platform attributes modern aapt records
  (`compileSdkVersion`, `compileSdkVersionCodename`, both
  `platformBuildVersion*` — derived from the `binres.SDKPlatform` pin),
  `TestEncode` runs unconditionally (both sides ride the repo),
  `TestTableMarshal` round-trips the real installed platform table when the
  pinned platform is present, and #287's throwaway `aapt dump xmltree`
  verification of the compiled template manifest is now a test, opt-in on
  ANDROID_HOME + build-tools.

* **The mobile pickers honour `UseNativeFileDialogs(false)`**
  ([#267](https://github.com/belluikit/bellui/issues/267)). The doc promised
  the canvas dialog "everywhere", but the iOS/Android overrides consulted
  only picker availability, so the opt-out was silently inert on mobile —
  and the canvas dialog was unreachable on a packaged device build. The
  toggle now gates both mobile overrides; wasm remains the documented
  exception (a canvas dialog has no real filesystem to browse in a
  browser). Note the cost, now recorded in the doc: the platform picker is
  the only surface that reaches outside the app sandbox on modern mobile
  systems, so an app opting out for desktop-consistency reasons should gate
  the call on the platform.
  
* **A malformed system locale entry no longer degrades the whole locale**
  ([#271](https://github.com/belluikit/bellui/issues/271)). On Android a
  failed locale lookup came back from go-locale as a list holding one empty
  string, which failed BCP-47 parsing at every start: the region-carrying
  tag behind CLDR date/number formatting, collation and text direction was
  left at the matcher's language-only value, `SystemLocale()` reported the
  undetermined locale `und`, and the log named no locale at all. Locale
  strings are now normalized before parsing — Java `Locale.toString()`
  underscores, and the trailing `#...` marker whose script is folded back
  into the tag (`zh_CN_#Hans` → `zh-Hans-CN`) rather than dropped. An entry
  that is still not well-formed is logged with the raw string quoted and
  keeps whatever part of the tag parsed, so it cannot pass the locale to the
  entry behind it; only an entry carrying nothing at all is dropped. A
  failed lookup no longer has its result parsed, and the formatting tag
  comes from the first entry that parsed rather than blindly the first entry
  reported. The underlying Android lookup failure (`no current JVM` — the
  locale resolves during library init, before JNI_OnLoad) is fixed below
  ([#282](https://github.com/belluikit/bellui/issues/282)).

* **Android apps no longer run in English on a non-English device**
  ([#282](https://github.com/belluikit/bellui/issues/282)). The lang package
  resolves the system locale during package init, which on Android runs in the
  shared library's global constructor — before the JVM is attached — so the
  lookup failed deterministically on every start and the app settled on the
  English fallback for translations, CLDR date/number formatting, collation
  and text direction. Apps that happened to call `AddTranslations*` from their
  own `main()` self-healed by accident; everything else stayed English. The
  locale is now re-resolved at app creation (the JNI context is available
  before Go's `main` starts, so UI built there — including `lang.L` strings
  captured at build time — sees the real locale from the first frame), and
  again on each foregrounding, which picks up a system language switched while
  the app was backgrounded (Android recreates the activity, not the process).
  A change fires the same relayout as `lang.SetLocale`. The re-resolve — new
  exported seam `lang.ResolveSystemLocale` — respects an explicit `SetLocale`
  override, and `AddTranslations*` after `SetLocale` no longer silently
  reverts the app to the system locale (the same override guard, previously
  missing from the shared re-derivation path). Verified on the Android bench;
  other platforms resolve at init successfully and are unaffected.

* **Android: canvas scale is derived arithmetically from the reported
  density** ([#272](https://github.com/belluikit/bellui/issues/272)),
  matching `DisplayMetrics.density` (densityDpi/160), instead of a bucket
  lookup that rounded off-bucket densities to the nearest step. Devices
  configured between the classic buckets — 356, 420, 440dpi panels are
  common — previously rendered everything derived from dp (touch-target
  floors, text sizes) up to ~12% off in physical units; bucket densities
  (160/240/320/480/640) map exactly as before. The one bucket that does
  change is tvdpi (213), which now scales by 1.33125 as the platform does
  rather than the 1.5 the old ladder rounded it to, so an Android TV panel
  configured at tvdpi renders ~11% smaller. The "unknown density" log for
  off-bucket values is gone, and the `ACONFIGURATION_DENSITY_ANY` sentinel no
  longer reads as a 65534dpi screen.

* **wasm: the browser picker overrides no longer fire under the test driver**
  ([#257](https://github.com/belluikit/bellui/issues/257)). In a js/wasm test
  binary, `FileOpen.Show()` clicked a real hidden `<input type="file">` in the
  harness page and `FileSave.Show()` handed out a writer whose Close triggered
  a real browser download. The web driver's window now implements
  `driver.NativeWindow` — delivering the new `driver.BrowserWindowContext`,
  which carries the window's `<canvas>` element — and the wasm overrides
  assert it on the dialog's parent exactly like the desktop native backends,
  so the test driver falls back to the canvas dialog. An emulated extra window
  keeps the picker — it delegates to the root window it embeds and reports the
  root's `<canvas>`. A `nil` dialog parent no longer reaches the browser
  picker either: it now takes the canvas-dialog path, which — as on every
  desktop backend — requires a real parent window. The two #257-skipped
  cancel-shape subtests are back on js.

* **Mobile multi-select open uses the native pickers**
  ([#255](https://github.com/belluikit/bellui/issues/255)).
  `ShowFileOpenMultiple` on iOS and Android used to fall back to the canvas
  dialog, whose multi-select needs modifier keys a touch device does not
  have — picking more than one file was impossible. The iOS document picker
  now presents with `allowsMultipleSelection` (each URL crossing the bridge
  with its own retained security-scope closer) and Android's SAF intent sets
  `EXTRA_ALLOW_MULTIPLE` (verified live on the Android bench: two files
  chosen and both readers delivered; cancel reports `(nil, nil)`). An app
  whose platform provides no multi picker still falls back to the canvas
  dialog. Fixing the bridge also plugs a single-select leak: the picker's
  resource closer was assigned after the native reader/writer had captured
  its nil value, so the iOS security scope was never released.

* **The windowed canvas dialog's resize corner is grabbable on mobile**
  ([#263](https://github.com/belluikit/bellui/issues/263)). The
  `container.InnerWindow` resize corner was the #254 bug class left on
  desktop metrics: a 16dp drag target under every platform's touch floor,
  with the drivers' 8dp upward touch shift leaving ~8dp of it usable — a
  finger trying to resize a windowed dialog missed it most of the time. On
  mobile the corner now spans the frame-button touch target (48dp on the
  default theme) with the visual indicator unchanged, pinned bottom-right.
  The deliberate cost: a drag *starting* inside that corner square resizes
  the window instead of scrolling content beneath it; scrolls starting
  anywhere else are unaffected (the drag target latches at the gesture
  origin), and taps in the square pass through to the content — the corner
  captures drags only. Desktop keeps its 16dp corner.

* **The windowed canvas dialog's frame buttons are tappable on mobile**
  ([#254](https://github.com/belluikit/bellui/issues/254)). The
  `container.InnerWindow` chrome used desktop metrics everywhere, leaving the
  close button a 16dp target — under every platform's touch minimum — while
  the mobile drivers shift each touch up by 8dp of finger compensation, so on
  an iPad a tap on the X resolved above the button onto the inert title label
  nearly every time. On mobile devices each frame button now spans the theme's
  icon-button size plus a padding ring — 48dp on the default theme, the
  MD3/Android touch-target floor — with the visual button kept at the
  icon-button size carrying the standard icon; desktop chrome is unchanged.

* **Android: folders granted through the SAF picker's Download shortcut are
  accepted** ([#244](https://github.com/belluikit/bellui/issues/244)). The
  listability probe trusted `ContentResolver.getType`, which the downloads
  provider answers with null for a tree root the app holds a perfectly good
  grant for; the probe now falls back to attempting the children query that
  `List()` actually performs. Verified live on the Android 15/ColorOS bench
  device.

* **`driver.ObjectAtPosition`/`ObjectAtPositionMatching` cover every dispatch
  root** ([#245](https://github.com/belluikit/bellui/issues/245)). The public
  pick wrappers now probe through the canvas's own dispatch hit-walk when it
  exposes one, so the desktop menu bar and the mobile window head or open
  menu are pickable — and the spatial-index fast path is used — exactly as
  in tap dispatch; canvases without extra roots keep the overlays+content
  walk. Window-head objects also resolve through
  `Driver.AbsolutePositionForObject` now (their tree was missing from the
  canvas object trees).

* **`bellui package` fails fast, and clearly, when run outside a main
  package** ([#248](https://github.com/belluikit/bellui/issues/248)).
  Running it from the module root while the application lives in a
  subdirectory used to inject the generated metadata file into the non-main
  package and die later inside the build with go's cryptic "found packages X
  and main"; the packager now checks the source directory's own package up
  front and names it in the error. Wrapping a prebuilt `--executable` never
  builds or injects, so it stays exempt from the check.

* **File pickers: four fixes from the first on-device iOS pass** (#239).
  Closing a saved file no longer segfaults — the ObjC file bridge handed Go
  autoreleased `NSURL`/`NSFileHandle` pointers, now retained across the
  bridge and released on close, with the writer flushed before the security
  scope drops ([#250](https://github.com/belluikit/bellui/issues/250)).
  File filters actually filter — the picker moved off the deprecated
  UTI/`initWithDocumentTypes:` path to `UTType` +
  `initForOpeningContentTypes:`
  ([#251](https://github.com/belluikit/bellui/issues/251)). `SetFileName`
  reaches the save picker instead of every save offering the literal name
  "filename" ([#252](https://github.com/belluikit/bellui/issues/252)). And
  cancelling a multi-select canvas file dialog — every mobile multi-select —
  no longer panics on the callback shape
  ([#253](https://github.com/belluikit/bellui/issues/253)).

### Changed

* **A desktop primary press held on a `LongPressable` no longer delivers
  `Tapped`** ([#266](https://github.com/belluikit/bellui/issues/266)). The
  press-and-hold dispatch above is a behavior change for existing desktop
  apps: a click whose button stays down for 300 ms now dispatches
  `LongPressed` instead of `Tapped` to a widget implementing
  `event.LongPressable` — in this toolkit `Entry`, `RichEntry`, selectable
  text and the canvas file dialog's items; every other widget, `Button`
  included, taps on a slow click exactly as before. A `LongPressable` that
  declines the gesture must answer the press another way rather than ignore
  it (the file dialog's items fall back to the plain tap when the dialog is
  single-select or the item is a directory), because the withheld `Tapped`
  is not delivered afterwards.

* **Android's Back button now carries the Escape meaning**
  ([#259](https://github.com/belluikit/bellui/issues/259)). The mobile driver
  routes Back through the same dismissal walk as Escape, ahead of key
  delivery: it backs out of the innermost dismissible surface — a pop-up,
  menu, dialog, or the file dialog's touch selection mode — and a focused
  widget that claims Escape for a state of its own (`event.EscapeHandler`,
  e.g. an `Entry` with `OnEscape` set) receives the key as `KeyEscape`, the
  name its escape handling listens for. Only with nothing to dismiss does
  Back fall through to the app's `KeyBack` delivery (or, with no key hook,
  backgrounding the app). Previously Back backgrounded the app even while a
  modal dialog was open; apps that consumed `KeyBack` in `SetOnTypedKey`
  while an overlay was up will now see the overlay close instead.

* **Godoc `Since:` annotations on previously unreleased API now read
  `Since: 1.0`** ([#264](https://github.com/belluikit/bellui/issues/264)).
  API added after the fork's 2.9.0 release carried annotations from version
  lines that never shipped on this module path (2.10–2.19, 3.0); all are
  rewritten to the version that actually ships it, `v1.0.0`. Annotations from
  releases that did ship — upstream Fyne 1.0–2.7.3 and the fork's 2.8/2.9 —
  are unchanged. (This entry originally pointed to `docs/REBRAND.md` for the
  mapping; that file is not part of the public repository, and the rule above
  is the whole mapping.)

* **`driver.ObjectAtPosition`/`ObjectAtPositionMatching` now probe and report
  in the `Driver.AbsolutePositionForObject` space**
  ([#235](https://github.com/belluikit/bellui/issues/235)). The pick
  primitive's position and returned bounds are relative to the canvas
  interactive area rather than the raw canvas tree, so composing it with
  `AbsolutePositionForObject` — the pairing its doc comment recommends — is
  now exact on every driver. The interactive-area inset is zero on all
  desktop drivers, so behaviour changes only on mobile and the test canvas;
  the raw-tree helpers `GeometryForObject`/`ClipBoundsForObject` are
  deliberately unchanged. Pointer events still deliver `AbsolutePosition` in
  the raw-tree space — an event-sourced probe must subtract the inset first.

* **Native file dialogs are now the default**
  ([#226](https://github.com/belluikit/bellui/issues/226)).
  `dialog.UseNativeFileDialogs` flips from opt-in to opt-out: `FileOpen`,
  `FileSave` and `FolderOpen` are served by NSOpenPanel/NSSavePanel,
  IFileOpenDialog/IFileSaveDialog and the XDG FileChooser portal, with the
  canvas-drawn dialog as the fallback whenever the native backend cannot serve
  a request (no portal on the bus, unsupported platform, or a parent window
  with no platform handle — which keeps the test driver on the canvas dialog).
  Pass `UseNativeFileDialogs(false)` to restore the previous behaviour. The
  `SetShowHidden` toggle remains canvas-dialog-only.

## v1.0.0-rc.5 — 2026-07-29

**`x/editor` and `x/tables` were consolidated from the wrong source and are
re-cut here.** Anyone on rc.1–rc.4 using either module is on stale code and
should upgrade; `x/tables` users are the exposed ones, by a wide margin.
`x/charts` and `x/dag` are unchanged and correct.

**Unlike rc.3 and rc.4, this is not an `x/`-only release.** It is cut from
`main`, which has moved substantially since rc.4 was tagged on 2026-07-27 — 38
core commits, including the whole `webview` subsystem (macOS, iOS, Android,
wasm and Windows/WebView2 backends), `NativeViewHost`, the single-tree-walk
`nativeview` refactor, the fsnotify fork switch, and a reworked `RangeSlider`
with a disabled state and keyboard operation. Consumers should expect real
behaviour and rendering changes, not just an `x/` bump: the `RangeSlider` rework
alone changes rendered markup, so any golden/master files covering it need
regenerating.

Note that parts of the webview work have open issues at the time of tagging —
[#79](https://github.com/belluikit/bellui/issues/79) (wasm test leg),
[#82](https://github.com/belluikit/bellui/issues/82) (WebView2 not yet verified
on a real GPU session), [#83](https://github.com/belluikit/bellui/issues/83)
(a `Call` against a page with no shim stays pending). Weigh that before
adopting rc.5 for anything but the `x/` fix.

### Fixed

* **`x/editor` and `x/tables` were cut from each source repo's `chore/fyne-v3`
  branch instead of `main`** ([#85](https://github.com/belluikit/bellui/issues/85)).
  Those branches were abandoned duplicates: the real fyne-v3 migration had
  merged to `main` weeks earlier (`fytables` PR #79, `fycoder` #172) and
  development continued there, leaving each branch parked at its old fork point
  with one stale re-do commit on top. `x/tables` shipped **50 commits** behind
  its source and `x/editor` **14**.

  Re-cut from `origin/main`, recorded per module in `PROVENANCE.md` as
  `<repo>@<ref>@<sha>`:

  | Module | Was | Now |
  |---|---|---|
  | `x/editor` | `chore/fyne-v3`, ≈ `fycoder` v0.6.1-rc.1 | `main` @ `c766960` = **v0.12.0** |
  | `x/tables` | `chore/fyne-v3`, ≈ `fytables` v0.3.0-rc.2 | `main` @ `bb45169` = **v0.14.0** |

  `x/tables` regains two real defect fixes — `ColumnDef.Field` now resolves
  against struct rows and honours the dot notation it has always documented
  (`fytables` #84) — plus `event.Scrollable`, so AT scroll gestures page the
  grid (#82); `DisplayRow`/`ScrollToRow`, `CommitEditing`,
  `OnCellContextMenu`, `ColumnDef.CanEdit`/`.Editor`; and the `export/pdf` and
  `export/pxf` exporters, which were absent from the published module
  altogether. `x/editor` regains LSP semantic-token highlighting
  (`SemanticToken`, `SetSemanticTokens`) and `accessibility.go`
  (`SetAccessibilityLabel`, exposing the editor as a text area).

  Neither module's API changed relative to its source; the rewrites were
  mechanical. No new external dependency was added.

### Note

This shipped green and stayed undetected for four release candidates because a
stale branch still compiles — the consuming project (Bellui Player) built,
tested and released against it without a failure, since every API it *called*
still existed (belluikit/player#4). Nothing in the pipeline asks whether a
consolidated source was the newest code, only whether it builds. The
countermeasure is the `PROVENANCE.md` record plus the pre-flight check now
documented in `docs/REBRAND.md` in belluikit/player.

`x/charts` and `x/dag` came through the original consolidation correctly, but by
coincidence rather than by process: all four modules were cut the same wrong
way, and those two happened to sit on branches within a commit or two of their
tips. Their provenance is still unrecorded and should be established (#85).

All five `chore/fyne-v3` branches — `fytables`, `fycoder`, `fycharts`, `fydag`
and `extensions` — have since been deleted, each after confirming its PR was
merged and its remaining commits only re-applied the same import rewrite on a
stale base.

## v1.0.0-rc.4 — 2026-07-27

An `x/charts` fix release, cut promptly because the defect it carries **freezes
the application**. The core toolkit is unchanged from v1.0.0-rc.2; the core
module is re-tagged only to keep it in lockstep with the `x/` umbrella modules,
which pin it.

### Fixed

* **`x/charts`: a `ChartGroup`'s hover sync recursed forever, hanging the app**
  ([#36](https://github.com/belluikit/bellui/issues/36),
  [#37](https://github.com/belluikit/bellui/pull/37)). `wireHoverSync`
  registers, for every pane, an `EventMouseOut` listener that calls `HoverOut()`
  on every *other* pane — and `Chart.HoverOut()` re-emitted `EventMouseOut`
  unconditionally, even when nothing was hovered. Two panes were enough: A's
  mouse-out drove B, B emitted, which drove A, which emitted, without end. Go
  grows the goroutine stack rather than overflowing quickly, so it presented as
  a hang rather than a crash — reproduced in the gallery by leaving a chart on
  the Geo tab, and by switching from Geo to Financial (the tab change moves the
  pointer out of a chart), and diagnosed from a `sample(1)` of the wedged
  process. Two guards now break the cycle: `HoverOut` is idempotent (it
  repaints and emits only when it actually cleared a visible tooltip), and the
  group's hover fan-out takes a re-entrancy flag — the structural counterpart of
  the zoom path's `FromUser` check, which already guarded the same hazard one
  function above. Anyone on v1.0.0-rc.3 with a multi-pane `ChartGroup` is
  exposed and should upgrade.

### Known issues

* `x/charts`: the Geo/choropleth chart downloads and parses a 14 MB GeoJSON
  synchronously on the render goroutine (no timeout, failures not negatively
  cached) and re-rasterises the whole country set on every repaint — 226 ms per
  repaint against 15 ms for an ordinary chart, measured with the software
  painter ([#35](https://github.com/belluikit/bellui/issues/35)). Slow, but not
  the freeze above.
* `canvas.Raster` streaming is GL-only: on the default WebGPU painter a nil
  `Generator` segfaults and a `Streaming` raster's texture is never refreshed
  ([#34](https://github.com/belluikit/bellui/issues/34)).

## v1.0.0-rc.3 — 2026-07-27

An `x/editor` fix release. The core toolkit is unchanged from v1.0.0-rc.2; the
core module is re-tagged only to keep it in lockstep with the `x/` umbrella
modules, which pin it. All three fixes came from using the editor, and each
carries a regression test that fails on the previous release.

### Fixed

* **`x/editor`: line numbers detached from the content below a collapsed fold**
  ([#29](https://github.com/belluikit/bellui/issues/29),
  [#32](https://github.com/belluikit/bellui/pull/32)). The gutter rows drawn
  past the end of the document — the phantom numbers that keep the gutter
  spanning the full editor height on a short document — were positioned from the
  row *index* (`topOffset + row*stride`). A collapsed fold removes height
  without removing rows, so anything folded left those numbers hanging below the
  text with a gap the size of the folded region. Both the gutter and the
  decorator overlay now continue from where the laid-out content actually ends.
* **`x/editor`: gutter markers pushed the line numbers away from the code**
  ([#30](https://github.com/belluikit/bellui/issues/30)). `CompositeGutter`
  rendered its providers strictly in the order passed, so the common
  `[numbers, diagnostics, breakpoints]` composition drew a strip of unrelated
  markers between a number and its line. Providers now declare a column via the
  new `GutterColumnProvider` and the composite arranges them —
  `[markers][line numbers][fold]` — whatever order the host passes. Providers
  sharing a column keep their relative order; a provider that declares nothing
  counts as a marker, so a host's own provider stays on the leading edge;
  `NewCompositeGutterInOrder` opts out for a bespoke layout. `Width`, `Render`,
  the column hit-test (`TappedAtX`, including the #109 margin-tap fallback) and
  `breakpointProvider` all walk the arranged order. **This changes rendering and
  gutter tap x-positions for existing hosts with no call-site change** — the
  point of the fix, but hosts should re-check any coordinates they assumed.
* **`x/editor`: the completion popup ignored the editor's bottom edge**
  ([#31](https://github.com/belluikit/bellui/issues/31)).
  `widget.CompletionPopup.ShowAtCaret` picks its side against the *canvas*, so an
  editor that does not reach the bottom of its window opened the list downwards
  past its own bottom edge, over whatever sat beneath it. `popoverPositionIn`
  now separates the side choice (the editor viewport) from the clamp (the
  canvas), and the editor places the popup itself; the hover and signature cards
  use the same seam. The deliberate overflow of #19 survives: a list taller than
  a compact editor still opens downwards into the surrounding window rather than
  being squeezed above the caret.

### CI

* The macOS WebGPU runner fails `TestWindowedSurfaceCapture` whenever its
  display is asleep — `CGDisplayCopyDisplayMode` returns NULL, so no real
  surface exists and the capture reads back black
  ([#33](https://github.com/belluikit/bellui/issues/33)). Diagnosed and worked
  around per run; the durable wrapper is still to do.

## v1.0.0-rc.2 — 2026-07-27

Second release candidate of the rebrand soak. The substance is the WebGPU
bindings rebase: the previous binding lineage declared itself frozen
([#1](https://github.com/belluikit/bellui/issues/1)), so the fork now tracks a
maintained one, which also moves the toolkit onto a much newer `wgpu-native`.
Everything else is the fallout from that and the CI work needed to catch it.

### Changed

* WebGPU bindings rebased from `cogentcore/webgpu` onto `oliverbestmann/webgpu`
  via `github.com/belluikit/webgpu` v1.0.8 → **v1.1.0**, carrying `wgpu-native`
  v22.1.0.5 → **v29.0.1.1**
  ([#8](https://github.com/belluikit/bellui/pull/8),
  [#1](https://github.com/belluikit/bellui/issues/1)). The painter is ported to
  the new API surface (fallible `TryCreate*` constructors, `ShaderSourceWGSL`,
  tri-state depth-write, two-argument `Surface.Configure`, `TexelCopyTextureInfo`).
  No public Bellui API changes.
* `BELLUI_WEBGPU_BACKENDS` no longer accepts `dx11`/`d3d11` — wgpu-native
  dropped the D3D11 backend. `dx12`/`d3d12`, `vulkan`, `metal`, `gl`, `primary`,
  `secondary` and `all` are unchanged.

### Added

* `x/dag`: graph serialization restored without pulling gRPC into the build
  graph ([#3](https://github.com/belluikit/bellui/issues/3),
  [#14](https://github.com/belluikit/bellui/pull/14)).

### Fixed

* **WebGPU on Windows/D3D12: a fatal abort on every window resize**
  ([#20](https://github.com/belluikit/bellui/issues/20)). The surface texture
  acquired each frame holds a reference to a swapchain back buffer, and the
  present path dropped the handle without releasing it; DXGI's `ResizeBuffers`
  rejects an outstanding back-buffer reference, and wgpu-native turns that
  refusal into a Rust panic across cgo — killing the process rather than
  returning an error. The present path now releases the texture, matching what
  the discard path always did. Verified on a real desktop session (RTX 2070
  SUPER); this is only correct with the rebased bindings, which balance the
  device reference on acquire.
* WebGPU: a surface advertising no usable capabilities is no longer configured
  ([#20](https://github.com/belluikit/bellui/issues/20)). Both call sites
  indexed `caps.AlphaModes[0]` unguarded, so a surface that cannot present on
  the adapter produced a Go index panic on the way into an unrecoverable
  wgpu-native one. `NewDevice` now reports it (the painter logs and leaves the
  window unpainted) and `RecreateSurface` leaves the surface unconfigured.
* `internal/rasterx` cleared under staticcheck; `internal/render` import
  grouping and an `internal/ico` test path assumption fixed — the analyzer half
  of the house-style pass over the newly vendored code.

### CI

* New test legs: Linux x86_64 and Windows ARM64
  ([#16](https://github.com/belluikit/bellui/pull/16)).
* `gocyclo` scoped to first-party main-module code, so it stops descending into
  vendored third-party and the `x/` submodules
  ([#13](https://github.com/belluikit/bellui/issues/13),
  [#18](https://github.com/belluikit/bellui/issues/18)).
* The Windows x64 runner now runs in a real desktop session instead of as a
  session-0 service ([#25](https://github.com/belluikit/bellui/issues/25)). A
  service's window station has no display surfaces, so D3D12 cannot create a
  swapchain there — which is why the windowed present/capture coverage of #329
  could not run on it under the new bindings.

## v1.0.0-rc.1 — 2026-07-26

First release under the **Bellui** name and the `github.com/belluikit/bellui`
module path. This is the ecosystem rebrand cutover (pre-rebrand tracker #730, epic
pre-rebrand tracker #732); the toolkit's own features are unchanged from the `v3.0.0-rc` line of the
`trendvidia/fyne` fork, which is preserved frozen as the history reference.

Release-candidate while the rebrand soaks.

### Changed

* Module path `github.com/trendvidia/fyne/v3` → `github.com/belluikit/bellui`
  (no major suffix — a new module path under a new brand restarts the version
  line). Package `fyne` → `bellui`.
* CLI `fyne` → `bellui`; environment variables `FYNE_*` → `BELLUI_*`. Hard
  cutover, no back-compat fallbacks. App metadata was already `manifest.pxf`.
* Dependencies: the seven toolkit-specific forks moved to `belluikit`
  (`systray`, `glfw`, `glfw-js`, `gl-js`, `webgpu`, `typesetting`, `render`).
  `github.com/trendvidia/protowire-go` deliberately stayed put — it is a
  standalone public library, not a fork of ours.
* `github.com/srwiley/{oksvg,rasterx}`, `github.com/fyne-io/image/ico` and
  `belluikit/render` are now vendored under `internal/`. **The build graph and
  `go.sum` contain zero `srwiley` and zero `fyne-io`/`fyne.io` references**;
  build modules dropped from 33 to 30.

### Added

* `x/` umbrella: `x/{tables,editor,dag,charts}`, each its own module, migrated
  from `trendvidia/{fytables,fycoder,fydag,fycharts}`.

### Notes

* The `belluikit/*` repositories are **private** during the rebrand soak.
  Building outside the org requires `GOPRIVATE=github.com/belluikit/*` and git
  credentials.

## Unreleased

### Fixed

* A visible `widget.Tooltip` no longer consumes the click aimed at the widget beneath it (pre-rebrand tracker #424). The tooltip bubble is no longer a `PopUp`: it is hosted in a dedicated input-pass-through overlay, and overlay hit-testing (`internal/driver.FindObjectAtPositionMatching`) now falls through to the roots beneath when the top overlay implements the new `InputPassThrough` marker and nothing inside it matches. Dialogs/popups are unaffected (`PopUp` remains an input barrier).

### Added

* IME / input-method composition support — §9 (pre-rebrand tracker #35): new `event.Composable` interface (`Compose`/`ComposeCommit`/`ComposeCancel`) and `event.PreeditEvent`. `widget.Entry` shows in-progress preedit text inline at the caret (underlined) without touching `Text`, `OnChanged`, undo or bindings, committing the finalized text as a single edit. **Desktop** (macOS/Linux/Windows) is wired through the forked GLFW binding (GLFW 3.4 preedit callbacks): preedit display, `GLFW_IME` mode toggled when a composable widget is focused, and candidate-window positioning via the new `event.PreeditPositioner` (pre-rebrand tracker #125). **WebAssembly** via `compositionstart`/`compositionupdate`/`compositionend` DOM events. **Mobile** Go-side seam in place (composition event + `keyboardComposing`/`keyboardComposeCommit` cgo exports + driver dispatch); native Android/iOS composition is a tracked follow-up (pre-rebrand tracker #126). Test helpers `test.Compose`/`ComposeCommit`/`ComposeCancel`.

### Changed

* Desktop GLFW binding swapped from `github.com/go-gl/glfw/v3.3/glfw` to the `github.com/belluikit/glfw` fork (vendored GLFW bumped 3.3.10 → 3.4.0), which adds the IME preedit API. No behaviour change beyond IME support.

## 2.9.0 - 24 June 2026

The 2.8.1–2.8.3 tags were CI/build patch releases; this entry covers the
feature and fix work accumulated since 2.8.3.

### Added

* RTL right-to-left polish — §8 Phase 4 (pre-rebrand tracker #21): directional icons (back/forward, submenu chevron, mail reply/forward) mirror under a right-to-left layout via a new SVG horizontal-flip; horizontal scroll containers open at their right edge and reverse wheel/drag; and Tab/Shift+Tab focus order follows the visual right-to-left arrangement. `widget.Select` Left/Right cycling flips to match.
* Live localization — locale changes now re-translate static text: `binding.NewLocalizedString` + `lang.AddLocaleChangeListener`, `lang.BindText` for non-binding text (button labels, window titles, menu items), and key/plural `binding` localized-string variants; `lang.SetLocale` re-lays-out and repaints running windows (pre-rebrand tracker #87, pre-rebrand tracker #90, pre-rebrand tracker #92, pre-rebrand tracker #93).
* `widget` rich text: per-run `StyleRun` style fields and `Entry.CaretRect` column geometry (F1/F2).

### Fixed

* WebAssembly / WebGL: per-draw vertex-attribute state for WebGL conformance (pre-rebrand tracker #102), browser event callbacks marshalled onto the main loop (pre-rebrand tracker #113), and ripple shader program initialization (panic on button tap).
* Isolated the flaky `TestPreferences_Save` (pre-rebrand tracker #94).

### Changed

* Text stack self-hosted: the `trendvidia/typesetting` and `trendvidia/render` forks are imported directly (no `go.mod` replace), rebased onto upstream, and `GOPRIVATE` dropped from CI (pre-rebrand tracker #38, pre-rebrand tracker #106, pre-rebrand tracker #107). The WebAssembly `gl-js` dependency is imported from the trendvidia fork (pre-rebrand tracker #101).

## 2.8.0 - 10 June 2026

First release under the `github.com/trendvidia/fyne/v2` module path.

### Changed

* Module path moved from `fyne.io/fyne/v2` to `github.com/trendvidia/fyne/v2`
* Geometry, event, and core interface types live canonically in `geo`, `event`, and `core` (root aliases removed)
* `App`/`Window`/`Driver`/`Preferences` interfaces decomposed; optional capabilities via extension interfaces and generic free functions
* Default theme implements the Material Design 3 color system, typography scale, and component visuals
* Demo apps removed; the MD3 gallery lives at `github.com/trendvidia/gallery`

### Added

* MD3 component set (36 widgets), DatePicker/TimePicker/DateTime widgets, TreeView, Paned, SearchField, SpinBox, Toast, Tooltip and more
* Rendering engine: persistent canvas FBO, Gaussian-blur shadows, shader ripple, stencil clipping, RepaintBoundary, multi-stop gradients, Scene3D
* Advanced text: per-glyph weight/line-height/letter-spacing, text-on-path, per-character styled text, HTML parsing, syntax-highlighted code blocks
* Dev tools package (`dev/`): inspector overlay, tree dump, trace, hot reload

### Fixed

* Popup/overlay rendering with the canvas FBO; render-target restoration after offscreen GL work
* Hover dispatch: labels no longer swallow hover from enclosing rows; TreeView row actions stay visible and clickable
* Stale-frame bleed-through on borders while scrolling (opaque canvas FBO blit)
* Data race on the font cache access timestamp; Toast auto-dismiss timer leak
* Mobile and wasm builds of the GL painter

## 2.7.3 - 21 Feb 2026

### Fixed

* systray not functional within snap sandbox (systray#64)
* A dialog with a table. Selecting a cell and closing the dialog produces a Fyne error (fyne-io/fyne#5166)
* Fix JNI crash due to invalid global reference when accessing Android file streams (fyne-io/fyne#6067)
* Low frame rate with animated rectangles on 2.7.x (fyne-io/fyne#6040)
* Random panic when launching the app (fyne-io/fyne#5981)
* Tree Widget constantly calls IsBranch and ChildrenUIs (fyne-io/fyne#4339)
* Font scanning fails in Flatpak due to broken symlinks
* Correct system tray icon on Linux when using SVG
* Button press animation sometimes leaks outside the bounds of the button (fyne-io/fyne#6096)
* SVG cannot be loaded if it has currentColor at root element (fyne-io/fyne#6102)
* Wrapped text is rendered poorly (blurred) (fyne-io/fyne#4390)
* Blurry text in mobile Linux (fyne-io/fyne#2280)
* On 2.3.0 text is fuzzy (fyne-io/fyne#3464)
* Correct presentation of HTML entities when using markdown in RichText
* Accordion kills CPU by inefficient MinSize implementation (fyne-io/fyne#6108)
* Tree with no data (with Accordion?) - triggers endless layout loop (fyne-io/fyne#6094)
* NewRichTextFromMarkdown can't handle nested lists (fyne-io/fyne#6113)


## 2.7.2 - 6 Jan 2026

### Changed

* Added Japanese translation

### Fixed

* Crash in accordion (fyne-io/fyne#3966)
* Extended list does not focus correctly when tapped (fyne-io/fyne#5997)
* TextGrid: Ensure we are refreshing the correct row (fyne-io/fyne#6023)
* Entry doesn't lose focus when clicking on button elsewhere (fyne-io/fyne#5107)
* Mouse clicks missed (fyne-io/fyne#4672)
* Possible crash when form is truncated when an Entry is focused
* Alt-Tab'ing should not open MainMenu (fyne-io/fyne#2998)
* Wayland: ALT key steals focus to the menubar if it exists (fyne-io/fyne#5960)
* Extending the build-In theme only works fully when theme is set after app has started (fyne-io/fyne#6056)
* Multi-segment RichText not right aligning correctly (fyne-io/fyne#6060)


## 2.7.1 - 14 Nov 2025

### Fixed

* Ensure tar files created in cli tool contain a root directory
* 2.7 regression in GL performance on Mac (fyne-io/fyne#6010)
* GridWrap keyboard navigation does not change to next row at the end of previous row (fyne-io/fyne#5994)
* Image border radius not always shown on image fill cover (fyne-io/fyne#5980)
* Speed up file dialog rendering


## 2.7.0 - 16 Oct 2025

### Added

* Canvas types: Arc, Polygon, Square (and Rectangle.Aspect)
* "Cover" image fill
* Fully rounded corner radius ("pill" rectangle) & per-corner
* Image corner radius
* New containers: Navigation & Clip
* New Embedded driver (for running on non-standard drvices)
* RowWrap layout
* Add Generics to List and Tree for data binding
* Support for IPv6 addresses in URIs
* Add storage.RemoveAll to recursively delete from a repository
* Added Portuguese, Russian & Chinese (Simplified)
* Support left-tap systray to show window (SetSystemTrayWindow)
* Support JSON theme with fallback
* Add RichText bullet start number
* Option to always show Entry validation

### Changed

* Massive performance increases on rendering
* optimisations galore in data handling, custom themes and TextGrid
* Smooth infinite progress by reversing animation not just looping
* Numerous memory leaks and potential race conditions addressed

### Fixed

* Theme Override container cannot be used to override layout paddings (fyne-io/fyne#5019)
* Tree widget: First selected node stays highlighted after switching selection (fyne-io/fyne#5796)
* Brave browser: Web app via fyne serve blinks and closes , works correctly in Chrome (and Edge) (fyne-io/fyne#5705)
* layout.formLayout render canvas.Text as labels and values outside/off minSize area (fyne-io/fyne#5163)
* Android: EGL_BAD_SURFACE fails to redraw app after OpenFile dialog closes (fyne-io/fyne#3541)
* Tab and Shift +Tab not behaving as expected on folder dialog (fyne-io/fyne#5974)

### New Contributors

Code in v2.7.0 contains work from the following first time contributors:

* @kruitbosdotdev
* @cognusion
* @r3quie
* @redawl
* @generikvault
* @cwarden
* @Vinci10
* @cpustejovsky
* @xfaris
* @rad756
* @ystepanoff


## 2.6.3 - 21 August 2025

### Fixed

* Resolve compile issue with Go 1.25.0 caused by golang.org/x/tools conflict


## 2.6.2 - 28 July 2025

### Changed

* Added Czechoslovakia translations

### Fixed

* bounds check panic on undo after ctrl-deleting text on last line from MultiLineEntry (fyne-io/fyne#5714)
* Entry OnChanged does not get triggered on undo and redo (fyne-io/fyne#5710)
* SetText in TextGrid leaves trailing content (fyne-io/fyne#5722)
* Desktop app with system tray hangs on app.Quit (fyne-io/fyne#5724)
* CenterOnScreen Regression (fyne-io/fyne#5733)
* TextGrid CursorLocationForPosition reports wrong location when scrolled (fyne-io/fyne#5745)
* Language is always "en" on macOS (fyne-io/fyne#5760)
* TextGrid is glitchy when calling SetText on a scrolled container. (fyne-io/fyne#5762)
* When running for the second time in window.CenterOnScreen(), it will get stuck when running on the main thread (fyne-io/fyne#5766)
* Text entry widget backspace deletes two characters on Android (fyne-io/fyne#2774)
* Secondary windows is not refreshed correctly (fyne-io/fyne#5782)
* Clicking a button rapidly causes the click animation to extend outside of the button (fyne-io/fyne#5785)
* WASM cursor was ignored
* Corrected date format for Germany
* Hide() doesn't work at startup for widgets/containers (fyne-io/fyne#5597)
* Android GBoard: first character typed into Entry is prefixed with "0" after focus (fyne-io/fyne#5666)
* Use Scaled Monitor Size For Monitor Detection (fyne-io/fyne#5802)
* Don't override user choice if a) xdg lookup fails or b) system updates (fyne-io/fyne#5851)
* Entry with mobile.NumberKeyboard does not Type comma and separators (fyne-io/fyne#5101)
* Padding value is ignored in ThemeOverride container
* Performance improvements in TextGrid and object positioning
* Improvements in WASM rendering performance


## 2.6.1 - 8 May 2025

### Changed

 * Added Russian translations

### Fixed

 * Activity indicator is light and not visible when a light theme is active (fyne-io/fyne#5661)
 * Unsafe use of map in RichText on 2.6.0 (fyne-io/fyne#5639)
 * Image translucency causes blurriness on small icons (fyne-io/fyne#5476)
 * Infinite progress bar snapping and doesn't loop nicely (fyne-io/fyne#5433)
 * RichTextSegment SizeName is not SizeNameText by default (fyne-io/fyne#5307)
 * When there is an offline netdrive, the file dialog will freeze (fyne-io/fyne#2411)
 * Correctly reset image cache when Resource goes to nil
 * Data race after migration to v2.6.0 (fyne-io/fyne#5713)

## 2.6.0 - 10 April 2025

### Added

 * Added [fyne.Do] and [fyne.DoAndWait] to call from goroutines. This makes it possible to eliminate race conditions.
 * Add "Migrations" section to FyneApp.toml to mark migrations like `fyneDo = true`
 * Add Calendar and DateEntry widgets
 * Add a third state ([Check.Partial]) to the check widget (fyne-io/fyne#3576)
 * Add ability to select label text using new [Label.Selectable]
 * Support for storage on web driver (fyne-io/fyne#4634)
 * test: Add RenderToMarkup and RenderObjectToMarkup (fyne-io/fyne#5124)
 * Add ability to choose a text size for label widget (fyne-io/fyne#5561)
 * Show soft keyboard on Web build with mobile device (fyne-io/fyne#4394)
 * APIs for testing dialogs (fyne-io/fyne#2771)
 * Add `ScrollToOffset` functions to collection widgets
 * Add Prepend method to Accordion (fyne-io/fyne#5418)
 * Support Apple intel apps on M1/2 (using Rosetta) (fyne-io/fyne#3971)
 * Ability to turn off re-scaling when a window moves between monitors for Linux (fyne-io/fyne#5164)
 * Add functions to get text location for position (and vice-versa) with a TextGrid
 * Add support for scrolling many lines in TextGrid
 * Add `Append` function to TextGrid
 * Add `Prepend` function to Accordion
 * Support custom titles in file dialogs using `SetTitleText`
 * Add utility methods to handle colouring of SVG images
 * Add preference bind APIs for list (slice) types
 * Added Greek, Ukrainian & Chinese (Simplified) translations

### Changed

 * All callbacks from Fyne drivers and widgets now call on the same goroutine
 * Shortcuts on menu items are now called before widget or canvas shortcuts (fyne-io/fyne#2627)
 * ActionItems in an Entry should now match the standard button size
 * Tidy the fyne CLI and moved to tools repo (fyne-io/fyne#4920)
 * When scroll bar is expanded, clicking above or below the bar scrolls up or down (fyne-io/fyne#4922)
 * Add generics to data binding package
 * File picker now ignores case (fyne-io/fyne#5113)
 * Consistent callback order for dialogs - data before OnClosed
 * Improve drop-shadow to show light from top position
 * load markdown images from origin when not a URL
 * Debug now disabled by default for WASM builds
 * Updated theme of inner window borders with circle style and more customisations
 * Change Accordion.OpenAll when used with single-open accordion to open the first item instead of none

### Fixed

 * Fixed all known race conditions
 * Decouple clipboard from fyne.Window enhancement (fyne-io/fyne#4418)
 * Odd looking SelectEntry with long PlaceHolder (fyne-io/fyne#4430)
 * Crash when resizing mobile simulator window (fyne-io/fyne#5397)
 * Deadlock when creating widget too fast (fyne-io/fyne#3203)
 * Application crashes on .Resize() (fyne-io/fyne#5206)
 * Linux (ubuntu) menu shortcuts not working blocker (fyne-io/fyne#5355)
 * Slider snaps back to min-value on Android (fyne-io/fyne#5430)
 * SoftwareCanvas resize only works properly if it's the last step bug (fyne-io/fyne#5548)
 * Showing a disabled menu items with a non-SVG icon generates Fyne error bug (fyne-io/fyne#5557)
 * Trying to hide subsequently created popups in a goroutine results in Fyne runtime panic (fyne-io/fyne#5564)
 * Table passes negative index to onSelected function (fyne-io/fyne#4917)
 * storage.Move() fails to move directories (fyne-io/fyne#5493)
 * Tree and Table widgets refresh full content on any scroll or resize (fyne-io/fyne#5456)
 * Memory leak from widget renderers never being destroyed blocker (fyne-io/fyne#4903)
 * On MacOS SysTray menu does not show when clicked on an active space in second monitor (fyne-io/fyne#5223)
 * On MacOs systray tooltip does not show when full window app is active (fyne-io/fyne#5282)
 * Panic when opening and closing windows quickly bug (fyne-io/fyne#3280)
 * Goroutines showing same window at similar times can forget size races (fyne-io/fyne#4535)
 * Panic when confirming or dismissing file open dialog races (fyne-io/fyne#3279)
 * richImage may freeze the application in some cases. (fyne-io/fyne#3510)
 * Memory usage increases significantly per character in Entry (fyne-io/fyne#2969)
 * Submenus not working on mobile (fyne-io/fyne#5398)
 * ListWidget with data index out of bounds when modified bound data (fyne-io/fyne#5227)
 * After scrolling, first selection in a list jumps that item to the bottom of the container (fyne-io/fyne#5605)
 * Accordion could have incorrect layout with multiple items open
 * Prevent tapping within a popup from dismissing it, even if non-modal (fyne-io/fyne#5360)
 * Resolved performance issues in text and custom theme handling


## 2.5.5 - 13 March 2025

### Fixed

* Correct wasm build for Go 1.24 onwards


## 2.5.4 - 1 February 2025

### Changed

* Added Tamil translation

### Fixed

* Checkbox not responding to click because it is too "large"? (fyne-io/fyne#5331)
* Fix progressbar not showing label until first refresh
* FyneApp.toml causes BadLength error (fyne-io/fyne#5272)
* Test suite: failure with locale/language different from 'en' (fyne-io/fyne#5362)
* fix GridWrap crash when resizing to same size without creating renderer
* Submenus not working on mobile (fyne-io/fyne#5398)
* Subtle scrolling bug in List when the last two items are of different size (fyne-io/fyne#5281)
* File picker does not ignore case (fyne-io/fyne#5113)
* Tab "OnSelected" doesn't appear to allow focussing tab content (fyne-io/fyne#5454)
* Documentation fixes


## 2.5.3 - 15 December 2024

### Changed

* Smoothly decelerate scroll on mobile
* Added Spanish translation

### Fixed

* Starting location can be wrong in file dialogs with custom repository (fyne-io/fyne#5200)
* Improve how shortcut special keys for menu items are rendered on Windows and Linux (fyne-io/fyne#5108)
* Blank page in Chrome for Android
* Mobile Entry: cursor arrows don't work (fyne-io/fyne#5258)
* FileDialog does not handle relative file URIs well. (fyne-io/fyne#5234)
* [Linux] Only change variant when color scheme changes
* [Linux] Window with list flickers in Wayland (fyne-io/fyne#5133)
* Package command fails on OpenBSD (fyne-io/fyne#5195)
* System theme fallback is not working with custom themes
* Translucency and images with Alpha channel (fyne-io/fyne#1977)
* Performance regression when scrolling inside the file dialog (fyne-io/fyne#4307)
* Empty but visible images consume high CPU on 2.4.x (fyne-io/fyne#4345)
* Improved performance of text render caching
* nil pointer dereference in dialog.Resize() for color picker (fyne-io/fyne#5236)
* Tiny files written in iOS may be empty
* Some SVG resources don't update appearance correctly with the theme (fyne-io/fyne#3900)


## 2.5.2 - 15 October 2024

### Fixed

* Sometimes fyne fails to setup dark mode on Windows (fyne-io/fyne#4758)
* Memory leak in fontMetrics cache on desktop driver (fyne-io/fyne#4010)
* Fix possible crash with badly formatted json translation
* Tree widget doesn't display higher elements until a user selects one (fyne-io/fyne#5095, fyne-io/fyne#4346)
* Update to the latest breaking API changes in go-text
* Fix wrapping / truncation of multi-font text runs (fyne-io/fyne#4998)
* Test window title is not always set (fyne-io/fyne#5116)
* Deadlock in Button CreateRenderer() (fyne-io/fyne#5114)
* Fix possible crash in theme watching for windows
* Fix issue with Movies folder on darwin file dialog
* widget.Entry: validate when pasting from clipboard (fyne-io/fyne#5058, fyne-io/fyne#5028)
* Reduce contention in some widget locks
* Add Swedish translation
* Improvements to documentation
* Improved temp check for windows/msys
* Fix split in a theme override container


## 2.5.1 - 24 August 2024

### Fixed

 * Apps with translations in new languages would not be recognised (fyne-io/fyne#5015)
 * App ID can be ignored from metadata file with go build/run
 * Typing Chinese characters in widget.Entry and perform undo/redo crashes the app (fyne-io/fyne#5001)
 * Assets would render Low-DPI before attaching to a canvas
 * Single click in file dialog enters two directories (fyne-io/fyne#5053)
 * Light/Dark mode detection no longer works on Ubuntu with Fyne 2.5 (fyne-io/fyne#5029)
 * Scroll acceleration logic causes scrolling to "jump" suddenly on macOS (fyne-io/fyne#5067)
 * SetSystemTrayMenu doesn't work when run in goroutine (fyne-io/fyne#5039)
 * stack overflow when calling SetRowHeight in table UpdateCell callback (fyne-io/fyne#5007)
 * Resizing List causes visible items to refresh instead of resize (fyne-io/fyne#4080)
 * Child widget with Hoverable() interface keeps parent widget's Tapped() function from being called. (fyne-io/fyne#3906)
 * App Translation file is ignored / tries to load BR (fyne-io/fyne#5015, fyne-io/fyne#5040)
 * Missing theme variant auto-switching (dark/light) for Windows (fyne-io/fyne#4537)
 * Get DoubleTapDelay from the OS if an API is available (fyne-io/fyne#4448)
 * Entry cursor is not visible with animations off (fyne-io/fyne#4508) 
 * Redundant justify-content properties in CSS for centered-container class (fyne-io/fyne#5045)
 * Update go-text/render to avoid crashing when rendering certain bitmap fonts (fyne-io/fyne#5042)
 * Using container.NewThemeOverride leaks memory until window closing (fyne-io/fyne#5000)


## 2.5.0 - 14 July 2024

### Added

 * Internationalisation support and translations (fyne-io/fyne#605, fyne-io/fyne#3249)
 * Look up system fonts for glyphs that cannot be found embedded (fyne-io/fyne#2572, fyne-io/fyne#1579)
 * Completed support for Wayland on Linux
 * Completed support for the Web driver (*except file handling)
 * Add support for XDG Desktop Portals when built with `-tags flatpak` on Linux
 * Activity indicator widget
 * InnerWindow and MultipleWindows containers
 * ThemeOverride container for grouping items with a different theme
 * Add `NativeWindow.RunNative` to use a native window handle (fyne-io/fyne#4483)
 * Ability to request display stays on - `SetDisableScreenBlanking` (fyne-io/fyne#4534, fyne-io/fyne#3007)
 * Add Undo/Redo support for widget.Entry (fyne-io/fyne#436)
 * Add AppendMarkdown function to RichText
 * Add option in List to hide separators (fyne-io/fyne#3756)
 * New CustomPaddedLayout for more fine-grained container padding
 * Add SizeName property to Hyperlink widget
 * Support Ctrl+[backspace/delete] to delete the word to the left or right of the cursor
 * Add IntToFloat (and FloatToInt) in bindings Data binding (fyne-io/fyne#4666)
 * Add ScrollToOffset/GetScrollOffset APIs for collection widgets
 * Add ColumnCount API to GridWrap widget
 * Disable and Enable for Slider widget (fyne-io/fyne#3551)
 * Function `Remove` added to List bindings (fyne-io/fyne#3100)
 * Form layout can now be vertical (labels above field) or adaptive for mobile
 * Add support for Bold, Italic and Underline for TextGrid (fyne-io/fyne#1237)
 * Add support for setting a custom resource as the font source for text (fyne-io/fyne#808)
 * New `test` functions `NewTempApp`, `NewTempWindow` and `TempWidgetRenderer` to free resources automatically

### Changed

 * Fyne now depends on Go 1.19 at a minimum
 * Round the corners of scroll bars with new theme value
 * Improve contrast of text on highlight background colours
 * Layout of iOS and Android apps will adapt when keyboard appears (fyne-io/fyne#566, fyne-io/fyne#2371)
 * FyneApp.toml will now be loaded with `go build` (fyne-io/fyne#4688)
 * Text wrapping will now wrap in dialogs (fyne-io/fyne#2602)
 * System tray and tray menu icons on will now match theme on macOS (fyne-io/fyne#4549)
 * Triple clicking in an Entry widget now selects current line (fyne-io/fyne#4328)
 * About menu items will now override the macOS default About
 * System tray no longer shows tooltips (until we have full support)
 * Double tapping an item in a file dialog now selects and returns
 * Widgets should now use `theme.ForWidget()` instead of `theme.Default()` or static helpers

### Fixed

 * Kannada characters not rendering correctly (fyne-io/fyne#2654)
 * Notifications are not working on iOS (fyne-io/fyne#4966)
 * Incorrect scaling on Steam Deck screen Accessibility (fyne-io/fyne#4896)
 * Sometimes the last list row that should be visible doesn't show (fyne-io/fyne#4909)
 * RichText swallowing whitespace after Markdown links (fyne-io/fyne#4613, fyne-io/fyne#4340)
 * Disabled app tabs can still be selected in popup menu (fyne-io/fyne#4935)
 * Don't show title when mouse hover on Systray menu (fyne-io/fyne#4916)
 * Trying to access a URL through canvas.NewImageFromURI() in a test results in a panic (fyne-io/fyne#4863)
 * Don't insert tab character in Entry when Shift+Tab typed
 * Select Does Not Gain Focus When Tapped (fyne-io/fyne#4767)
 * binding.Untyped crashes when set to nil bug (fyne-io/fyne#4807)
 * Label and Slider not aligned in a FormItem (fyne-io/fyne#4714)
 * Windows: App Icon in Notification (fyne-io/fyne#2592)
 * Fix possible writing of empty preference data in some quit events
 * Allow application to set default view (list/grid) of file dialog before showing it (fyne-io/fyne#4595)
 * Fix ScrollToOffset when viewport is larger than content size
 * Incorrect row header width in widget.Table (fyne-io/fyne#4370)
 * Add missed truncation mode for hyperlink (fyne-io/fyne#4335)
 * AppTab does not display blue indicator line if you create it empty and then Append items to it later.
 * Many optimisations in animation, draw speed, layout and widget size calculations
 * DocTabItem update text doesn't update the underline select bar (graphic glitch) (fyne-io/fyne#3106)


## 2.4.5 - 15 April 2024

### Fixed

* iOS files write would fail when over 16KB
* storage.Delete not supported on Android/iOS (fyne-io/fyne#2120)
* layout.formLayout do not handle canvas.Text well in second column (fyne-io/fyne#4665)
* Fix building with ios17.4 (fyne-io/fyne#4741)
* Support template icon for system tray menu icons
* Fix recognition of missing XDG user directories (fyne-io/fyne#4650)
* FileDialog.SetOnClosed not always working (fyne-io/fyne#4651)
* Upgrade GLFW for performance improvements and bug fixes
* Multiple select popups can crash during background operations (fyne-io/fyne#4730)
* Controlling a negative slider with the left arrow key blocks after 8 steps (fyne-io/fyne#4736)
* cmd/fyne: command "get" is broken with Go 1.22 (fyne-io/fyne#4684)
* Race condition during system tray menu refresh (fyne-io/fyne#4697)
* Fyne release on Linux does not set Metadata().Release to true (fyne-io/fyne#4711)
* RichText leaks memory when replacing segments (fyne-io/fyne#4723)


## 2.4.4 - 13 February 2024

### Fixed

* Spaces could be appended to linux Exec command during packaging
* Secondary mobile windows would not size correctly when padded
* Setting Icon.Resource to nil will not clear rendering
* Dismiss iOS keyboard if "Done" is tapped
* Large speed improvement in Entry and GridWrap widgets
* tests fail with macOS Assertion failure in NSMenu (fyne-io/fyne#4572)
* Fix image test failures on Apple Silicon
* High CPU use when showing CustomDialogs (fyne-io/fyne#4574)
* Entry does not show the last (few) changes when updating a binding.String in a fast succession (fyne-io/fyne#4082)
* Calling Entry.SetText and then Entry.Bind immediately will ignore the bound value (fyne-io/fyne#4235)
* Changing theme while application is running doesn't change some parameters on some widgets (fyne-io/fyne#4344)
* Check widget: hovering/tapping to the right of the label area should not activate widget (fyne-io/fyne#4527)
* Calling entry.SetPlaceHolder inside of OnChanged callback freezes app (fyne-io/fyne#4516)
* Hyperlink enhancement: underline and tappable area shouldn't be wider than the text label (fyne-io/fyne#3528)
* Fix possible compile error from go-text/typesetting


## 2.4.3 - 23 December 2023

### Fixed

* Fix OpenGL init for arm64 desktop devices 
* System tray icon on Mac is showing the app ID (fyne-io/fyne#4416)
* Failure with fyne release -os android/arm (fyne-io/fyne#4174)
* Android GoBack with forcefully close the app even if the keyboard is up (fyne-io/fyne#4257)
* *BSD systems using the wrong (and slow) window resize
* Optimisations to reduce memory allocations in List, GridWrap, driver and mime type handling
* Reduce calls to C and repeated size checks in painter and driver code


## 2.4.2 - 22 November 2023

### Fixed

* Markdown only shows one horizontal rule (fyne-io/fyne#4216)
* Spacer in HBox with hidden item will cause an additional trailing padding (fyne-io/fyne#4259)
* Application crash when fast clicking the folders inside the file dialog (fyne-io/fyne#4260)
* failed to initialise OpenGL (fyne-io/fyne#437)
* App panic when clicking on a notification panel if there's a systray icon (fyne-io/fyne#4385)
* Systray cannot be shown on Ubuntu (fyne-io/fyne#3678, fyne-io/fyne#4381)
* failed to initialise OpenGL on Windows dual-chip graphics cards (fyne-io/fyne#437)
* Reduce memory allocations for each frame painted
* RichText may not refresh if segments manually replaced
* Correct URI.Extension() documentation
* Update for security fixes to x/sys and x/net
* Inconsistent rendering of Button widget (fyne-io/fyne#4243)
* PasswordEntry initial text is not obscured (fyne-io/fyne#4312)
* Pasting text in Entry does not update cursor position display (fyne-io/fyne#4181)


## 2.4.1 - 9 October 2023

### Fixed

* Left key on tree now collapses open branch
* Avoid memory leak in Android driver code
* Entry Field on Android in Landscape Mode Shows "0" (fyne-io/fyne#4036)
* DocTabs Indicator remains visible after last tab is removed (fyne-io/fyne#4220)
* Fix mobile simulation builds on OpenBSD
* Fix alignment of menu button on mobile
* Fix Compilation with Android NDK r26
* Clicking table headers causes high CPU consumption (fyne-io/fyne#4264)
* Frequent clicking on table may cause the program to not respond (fyne-io/fyne#4210)
* Application stops responding when scrolling a table (fyne-io/fyne#4263)
* Possible crash parsing malformed JSON color (fyne-io/fyne#4270)
* NewFolderOpen: incomplete filenames (fyne-io/fyne#2165)
* Resolve issue where storage.List could crash with short URI (fyne-io/fyne#4271)
* TextTruncateEllipsis abnormally truncates strings with multi-byte UTF-8 characters (fyne-io/fyne#4283)
* Last character doesn't appear in Select when there is a special character (fyne-io/fyne#4293)
* Resolve random crash in DocTab (fyne-io/fyne#3909)
* Selecting items from a list caused the keyboard to popup on Android (fyne-io/fyne#4236)


## 2.4.0 - 1 September 2023

### Added

* Rounded corners in rectangle (fyne-io/fyne#1090)
* Support for emoji in text
* Layout debugging (with `-tags debug` build flag) (fyne-io/fyne#3314)
* GridWrap collection widget
* Add table headers (fyne-io/fyne#1658, fyne-io/fyne#3594)
* Add mobile back button handling (fyne-io/fyne#2910)
* Add option to disable UI animations (fyne-io/fyne#1813)
* Text truncation ellipsis (fyne-io/fyne#1659)
* Add support for binding tree data, include new `NewTreeWithData`
* Add support for OpenType fonts (fyne-io/fyne#3245)
* Add `Window.SetOnDropped` to handle window-wide item drop on desktop
* Add lists to the types supported by preferences API
* Keyboard focus handling for all collection widgets
* Add APIs for refreshing individual items in collections (fyne-io/fyne#3826)
* Tapping slider moves it to that position (fyne-io/fyne#3650)
* Add `OnChangeEnded` callback to `Slider` (fyne-io/fyne#3652)
* Added keyboard controls to `Slider`
* Add `NewWarningThemedResource` and `NewSuccessThemedResource` along with `NewColoredResource` (fyne-io/fyne#4040)
* Custom hyperlink callback for rich text hyperlinks (fyne-io/fyne#3335)
* Added `dialog.NewCustomWithoutButtons`, with a `SetButtons` method (fyne-io/fyne#2127, fyne-io/fyne#2782)
* Added `SetConfirmImportance` to `dialog.ConfirmDialog`.
* Added `FormDialog.Submit()` to close and submit the dialog if validation passes
* Rich Text image alignment (fyne-io/fyne#3810)
* Bring back `theme.HyperlinkColor` (fyne-io/fyne#3867)
* Added `Importance` field on `Label` to color the text
* Navigating in entry quickly with ctrl key (fyne-io/fyne#2462)
* Support `.desktop` file metadata in `FyneApp.toml` for Linux and BSD
* Support mobile simulator on FreeBSD
* Add data binding boolean operators `Not`, `And` and `Or`
* Added `Entry.Append`, `Select.SetOptions`, `Check.SetText`, `FormDialog.Submit`
* Add `ShowPopUpAtRelativePosition` and `PopUp.ShowAtRelativePosition`
* Add desktop support to get key modifiers with `CurrentKeyModifiers`
* Add geometry helpers `NewSquareSize` and `NewSquareOffsetPos`
* Add `--pprof` option to fyne build commands to enable profiling
* Support compiling from Android (termux)

### Changed

* Go 1.17 or later is now required.
* Theme updated for rounded corners on buttons and input widgets
* `widget.ButtonImportance` is now `widget.Importance`
* The `Max` container and layout have been renamed `Stack` for clarity
* Refreshing an image will now happen in app-thread not render process, apps may wish to add async image load
* Icons for macOS bundles are now padded and rounded, disable with "-use-raw-icon" (fyne-io/fyne#3752)
* Update Android target SDK to 33 for Play Store releases
* Focus handling for List/Tree/Table are now at the parent widget not child elements
* Accordion widget now fills available space - put it inside a `VBox` container for old behavior (fyne-io/fyne#4126)
* Deprecated theme.FyneLogo() for later removal (fyne-io/fyne#3296)
* Improve look of menu shortcuts (fyne-io/fyne#2722)
* iOS and macOS packages now default to using "XCWildcard" provisioning profile
* Improving performance of lookup for theme data
* Improved application startup time

### Fixed

* Rendering performance enhancements
* `dialog.NewProgressInfinite` is deprecated, but dialog.NewCustom isn't equivalent
* Mouse cursor desync with Split handle when dragging (fyne-io/fyne#3791)
* Minor graphic glitch with checkbox (fyne-io/fyne#3792)
* binding.String===>Quick refresh *b.val will appear with new data reset by a call to OnChange (fyne-io/fyne#3774)
* Fyne window becomes unresponsive when in background for a while (fyne-io/fyne#2791)
* Hangs on repeated calls to `Select.SetSelected` in table. (fyne-io/fyne#3684)
* `Select` has wrong height, padding and border (fyne-io/fyne#4142)
* `widget.ImageSegment` can't be aligned. (fyne-io/fyne#3505)
* Memory leak in font metrics cache (fyne-io/fyne#4108)
* Don't panic when loading preferences with wrong type (fyne-io/fyne#4039)
* Button with icon has wrong padding on right (fyne-io/fyne#4124)
* Preferences don't all save when written in `CloseIntercept` (fyne-io/fyne#3170)
* Text size does not update in Refresh for TextGrid
* DocTab selection underline not updated when deleting an Item (fyne-io/fyne#3905)
* Single line Entry throws away selected text on submission (fyne-io/fyne#4026)
* Significantly improve performance of large `TextGrid` and `Tree` widgets
* `List.ScrollToBottom` not scrolling to show the totality of the last Item (fyne-io/fyne#3829)
* Setting `Position1` of canvas.Circle higher than `Position2` causes panic. (fyne-io/fyne#3949)
* Enhance scroll wheel/touchpad scroll speed on desktop (fyne-io/fyne#3492)
* Possible build issue on Windows with app metadata
* `Form` hint text has confusing padding to next widget (fyne-io/fyne#4137)
* `Entry` Placeholder Style Only Applied On Click (fyne-io/fyne#4035)
* Backspace and Delete key Do not Fire OnChanged Event (fyne-io/fyne#4117)
* Fix `ProgressBar` text having the wrong color sometimes
* Window doesn't render when called for the first time from system tray and the last window was closed (fyne-io/fyne#4163)
* Possible race condition in preference change listeners
* Various vulnerabilities resolved through updating dependencies 
* Wrong background for color dialog (fyne-io/fyne#4199)


## 2.3.5 - 6 June 2023

### Fixed

* Panic with unsupported font (fyne-io/fyne#3646)
* Temporary manifest file not closed after building on Windows
* Panic when using autogenerated quit menu and having unshown windows (fyne-io/fyne#3870)
* Using `canvas.ImageScaleFastest` not working on arm64 (fyne-io/fyne#3891)
* Disabled password Entry should also disable the ActionItem (fyne-io/fyne#3908)
* Disabled RadioGroup does not display status (fyne-io/fyne#3882)
* Negative TableCellID Row (fyne-io/fyne#2857)
* Make sure we have sufficient space for the bar as well if content is tiny (fyne-io/fyne#3898)
* Leak in image painter when replacing image.Image source regularly
* Links in Markdown/Rich Text lists breaks formatting (fyne-io/fyne#2911)
* Crash when reducing window to taskbar with popup opened (fyne-io/fyne#3877)
* RichText vertical scroll will truncate long content with horizontal lines (fyne-io/fyne#3929)
* Custom metadata would not apply with `fyne release` command
* Horizontal CheckGroup overlap when having long text (fyne-io/fyne#3005)
* Fix focused colour of coloured buttons (fyne-io/fyne#3462)
* Menu separator not visible with light theme (fyne-io/fyne#3814)


## 2.3.4 - 3 May 2023

### Fixed

* Memory leak when switching theme (fyne-io/fyne#3640)
* Systray MenuItem separators not rendered in macOS root menu (fyne-io/fyne#3759)
* Systray leaks window handles on Windows (fyne-io/fyne#3760)
* RadioGroup miscalculates label widths in horizontal mode (fyne-io/fyne#3386)
* Start of selection in entry is shifted when moving too fast (fyne-io/fyne#3804)
* Performance issue in widget.List (fyne-io/fyne#3816)
* Moving canvas items (e.g. Images) does not cause canvas repaint (fyne-io/fyne#2205)
* Minor graphic glitch with checkbox (fyne-io/fyne#3792)
* VBox and HBox using heap memory that was not required
* Menu hover is slow on long menus

## 2.3.3 - 24 March 2023

### Fixed

* Linux, Windows and BSD builds could fail if gles was missing


## 2.3.2 - 20 March 2023

### Fixed

* Fyne does not run perfectly on ARM-based MacOS platforms (fyne-io/fyne#3639) *
* Panic on closing window in form submit on Мac M2 (fyne-io/fyne#3397) *
* Wobbling slider effect for very small steps (fyne-io/fyne#3648)
* Fix memory leak in test canvas refresh
* Optimise text texture memory by switching to single channel
* Packaging an android fyne app that uses tags can fail (fyne-io/fyne#3641)
* NewAdaptiveGrid(0) blanks app window on start until first resize on Windows (fyne-io/fyne#3669)
* Unnecessary refresh when sliding Split container
* Linux window resize refreshes all content
* Themed and unthemed svg resources can cache collide
* When packaging an ampersand in "Name" causes an error (fyne-io/fyne#3195)
* Svg in ThemedResource without viewBox does not match theme (fyne-io/fyne#3714)
* Missing menu icons in Windows system tray
* Systray Menu Separators don't respect the submenu placement (fyne-io/fyne#3642)
* List row focus indicator disappears on scrolling (fyne-io/fyne#3699)
* List row focus not reset when row widget is reused to display a new item (fyne-io/fyne#3700)
* Avoid panic if accidental 5th nil is passed to Border container
* Mobile simulator not compiling on Apple M1/2
* Cropped letters in certain cases with the new v2.3.0 theme (fyne-io/fyne#3500)

Many thanks indeed to [Dymium](https://dymium.io) for sponsoring an Apple
M2 device which allowed us to complete the marked (*) issues.


## 2.3.1 - 13 February 2023

### Changed

* Pad app version to ensure Windows packages correctly (fyne-io/fyne#3638)

### Fixed

* Custom shortcuts with fyne.KeyTab is not working (fyne-io/fyne#3087)
* Running a systray app with root privileges resulted in panic (fyne-io/fyne#3120)
* Markdown image with no title is not parsed (fyne-io/fyne#3577)
* Systray app on macOS panic when started while machine sleeps (fyne-io/fyne#3609)
* Runtime error with VNC on RaspbianOS (fyne-io/fyne#2972)
* Hovered background in List widget isn't reset when scrolling reuses an existing list item (fyne-io/fyne#3584)
* cmd/fyne package can't find FyneApp.toml when -src option has given (fyne-io/fyne#3459)
* TextWrapWord will cause crash in RichText unverified (fyne-io/fyne#3498)
* crash in widget.(*RichText).lineSizeToColumn (fyne-io/fyne#3292)
* Crash in widget.(*Entry).SelectedText (fyne-io/fyne#3290)
* Crash in widget.(*RichText).updateRowBounds.func1 (fyne-io/fyne#3291)
* window is max size at all times (fyne-io/fyne#3507)
* systray.Quit() is not called consistently when the app is closing (fyne-io/fyne#3597)
* Software rendering would ignore scale for text
* crash when minimize a window which contains a stroked rectangle (fyne-io/fyne#3552)
* Menu item would not appear disabled initially
* Wrong icon colour for danger and warning buttons
* Embedding Fyne apps in iFrame alignment issue
* Generated metadata can be in wrong directory
* Android RootURI may not exist when used for storage (fyne-io/fyne#3207)


## 2.3.0 - 24 December 2022

### Added

* Shiny new theme that was designed for us
* Improved text handling to support non-latin alphabets
* Add cloud storage and preference support
* Add menu icon and submenu support to system tray menus
* More button importance levels `ErrorImportance`, `WarningImportance`
* Support disabling of `AppTabs` and `DocTabs` items
* Add image support to rich text (fyne-io/fyne#2366)
* Add CheckGroup.Remove (fyne-io/fyne#3124)

### Changed

* The buttons on the default theme are no longer transparent, but we added more button importance types
* Expose a storage.ErrNotExists for non existing documents (fyne-io/fyne#3083)
* Update `go-gl/glfw` to build against latest Glfw 3.3.8
* List items in `widget.List` now implement the Focusable interface

### Fixed

* Displaying unicode or different language like Bengali doesn't work (fyne-io/fyne#598)
* Cannot disable container.TabItem (fyne-io/fyne#1904)
* Update Linux/XDG application theme to follow the FreeDesktop Dark Style Preference (fyne-io/fyne#2657)
* Running `fyne package -os android` needs NDK 16/19c (fyne-io/fyne#3066)
* Caret position lost when resizing a MultilineEntry (fyne-io/fyne#3024)
* Fix possible crash in table resize (fyne-io/fyne#3369)
* Memory usage surge when selecting/appending MultilineEntry text (fyne-io/fyne#3426)
* Fyne bundle does not support appending when parameter is a directory
* Crash parsing invalid file URI (fyne-io/fyne#3275)
* Systray apps on macOS can only be terminated via the systray menu quit button (fyne-io/fyne#3395)
* Wayland Scaling support: sizes and distances are scaled wrong (fyne-io/fyne#2850)
* Google play console minimum API level 31 (fyne-io/fyne#3375)
* Data bound entry text replacing selection is ignored (fyne-io/fyne#3340)
* Split Container does not respect item's Visible status (fyne-io/fyne#3232)
* Android - Entry - OnSubmitted is not working (fyne-io/fyne#3267)
* Can't set custom CGO_CFLAGS and CGO_LDFLAGS with "fyne package" on darwin (fyne-io/fyne#3276)
* Text line not displayed in RichText (fyne-io/fyne#3117)
* Segfault when adding items directly in form struct (fyne-io/fyne#3153)
* Preferences RemoveValue does not save (fyne-io/fyne#3229)
* Create new folder directly from FolderDialog (fyne-io/fyne#3174)
* Slider drag handle is clipped off at minimum size (fyne-io/fyne#2966)
* Entry text "flickering" while typing (fyne-io/fyne#3461)
* Rendering of not changed canvas objects after an event (fyne-io/fyne#3211)
* Form dialog not displaying hint text and validation errors (fyne-io/fyne#2781)


## 2.2.4 - 9 November 2022

### Fixes

* Iphone incorrect click coordinates in zoomed screen view (fyne-io/fyne#3122)
* CachedFontFace seems to be causing crash (fyne-io/fyne#3134)
* Fix possible compile error if "fyne build" is used without icon metadata
* Detect and use recent Android NDK toolchain
* Handle fyne package -release and fyne release properly for Android and iOS
* Fix issue with mobile simulation when systray used
* Fix incorrect size and position for radio focus indicator (fyne-io/fyne#3137)


## 2.2.3 - 8 July 2022

### Fixed

* Regression: Preferences are not parsed at program start (fyne-io/fyne#3125)
* Wrappable RichText in a Split container causes crash (fyne-io/fyne#3003, fyne-io/fyne#2961)
* meta.Version is always 1.0.0 on android & ios (fyne-io/fyne#3109)


## 2.2.2 - 30 June 2022

### Fixed

* Windows missing version metadata when packaged (fyne-io/fyne#3046)
* Fyne package would not build apps using old Fyne versions
* System tray icon may not be removed on app exit in Windows
* Emphasis in Markdown gives erroneous output in RichText (fyne-io/fyne#2974)
* When last visible window is closed, hidden window is set visible (fyne-io/fyne#3059)
* Do not close app when last window is closed but systrayMenu exists (fyne-io/fyne#3092)
* Image with ImageFillOriginal not showing (fyne-io/fyne#3102)


## 2.2.1 - 12 June 2022

### Fixed

* Fix various race conditions and compatibility issues with System tray menus
* Resolve issue where macOS systray menu may not appear
* Updated yaml dependency to fix CVE-2022-28948
* Tab buttons stop working after removing a tab (fyne-io/fyne#3050)
* os.SetEnv("FYNE_FONT") doesn't work in v2.2.0 (fyne-io/fyne#3056)


## 2.2.0 - 7 June 2022

### Added

* Add SetIcon method on ToolbarAction (fyne-io/fyne#2475)
* Access compiled app metadata using new `App.Metadata()` method
* Add support for System tray icon and menu (fyne-io/fyne#283)
* Support for Android Application Bundle (.aab) (fyne-io/fyne#2663)
* Initial support for OpenBSD and NetBSD
* Add keyboard shortcuts to menu (fyne-io/fyne#682)
* Add technical preview of web driver and `fyne serve` command
* Added `iossimulator` build target (fyne-io/fyne#1917)
* Allow dynamic themes via JSON templates (fyne-io/fyne#211)
* Custom hyperlink callback (fyne-io/fyne#2979)
* Add support for `.ico` file when compiling for windows (fyne-io/fyne#2412)
* Add binding.NewStringWithFormat (fyne-io/fyne#2890)
* Add Entry.SetMinRowsVisible
* Add Menu.Refresh() and MainMenu.Refresh() (fyne-io/fyne#2853)
* Packages for Linux and BSD now support installing into the home directory
* Add `.RemoveAll()` to containers
* Add an AllString validator for chaining together string validators

### Changed

* Toolbar item constructors now return concrete types instead of ToolbarItem
* Low importance buttons no longer draw button color as a background
* ProgressBar widget height is now consistent with other widgets
* Include check in DocTabs menu to show current tab
* Don't call OnScrolled if offset did not change (fyne-io/fyne#2646)
* Prefer ANDROID_NDK_HOME over the ANDROID_HOME ndk-bundle location (fyne-io/fyne#2920)
* Support serialisation / deserialisation of the widget tree (fyne-io/fyne#5)
* Better error reporting / handling when OpenGL is not available (fyne-io/fyne#2689)
* Memory is now better reclaimed on Android when the OS requests it
* Notifications on Linux and BSD now show the application icon
* Change listeners for preferences no longer run when setting the same value
* The file dialog now shows extensions in the list view for better readability
* Many optimisations and widget performance enhancements
* Updated various dependencies to their latest versions

### Fixed

* SendNotification does not show app name on Windows (fyne-io/fyne#1940)
* Copy-paste via keyboard don't work translated keyboard mappings on Windows (fyne-io/fyne#1220)
* OnScrolled triggered when offset hasn't changed (fyne-io/fyne#1868)
* Carriage Return (\r) is rendered as space (fyne-io/fyne#2456)
* storage.List() returns list with nil elements for empty directories (fyne-io/fyne#2858)
* Entry widget, position of cursor when clicking empty space (fyne-io/fyne#2877)
* SelectEntry cause UI hang (fyne-io/fyne#2925)
* Font cutoff with bold italics (fyne-io/fyne#3001)
* Fyne error: Preferences load error (fyne-io/fyne#2936, 3015)
* Scrolled List bad redraw when window is maximized (fyne-io/fyne#3013)
* Linux and BSD packages not being installable if the name contained spaces


## 2.1.4 - 17 March 2022

### Fixed

* SetTheme() is not fully effective for widget.Form (fyne-io/fyne#2810)
* FolderOpenDialog SetDismissText is ineffective (fyne-io/fyne#2830)
* window.Resize() does not work if SetFixedSize(true) is set after (fyne-io/fyne#2819)
* Container.Remove() race causes crash (fyne-io/fyne#2826, fyne-io/fyne#2775, fyne-io/fyne#2481)
* FixedSize Window improperly sized if contains image with ImageFillOriginal (fyne-io/fyne#2800)


## 2.1.3 - 24 February 2022

### Fixed

* The text on button can't be show correctly when use imported font (fyne-io/fyne#2512)
* Fix issues with DocTabs scrolling (fyne-io/fyne#2709)
* Fix possible crash for tapping extended Radio or Check item
* Resolve lookup of relative icons in FyneApp.toml
* Window not shown when SetFixedSize is used without Resize (fyne-io/fyne#2784)
* Text and links in markdown can be rendered on top of each other (fyne-io/fyne#2695)
* Incorrect cursor movement in a multiline entry with wrapping (fyne-io/fyne#2698)


## 2.1.2 - 6 December 2021

### Fixed

* Scrolling list bound to data programmatically causes nil pointer dereference (fyne-io/fyne#2549)
* Rich text from markdown can get newlines wrong (fyne-io/fyne#2589)
* Fix crash on 32bit operating systems (fyne-io/fyne#2603)
* Compile failure on MacOS 10.12 Sierra (fyne-io/fyne#2478)
* Don't focus widgets on mobile where keyboard should not display (fyne-io/fyne#2598)
* storage.List doesn't return complete URI on Android for "content:" scheme (fyne-io/fyne#2619)
* Last word of the line and first word of the next line are joined in markdown parse (fyne-io/fyne#2647)
* Support for building `cmd/fyne` on Windows arm64
* Fixed FreeBSD requiring installed glfw library dependency (fyne-io/fyne#1928)
* Apple M1: error when using mouse drag to resize window (fyne-io/fyne#2188)
* Struct binding panics in reload with slice field (fyne-io/fyne#2607)
* File Dialog favourites can break for certain locations (fyne-io/fyne#2595)
* Define user friendly names for Android Apps (fyne-io/fyne#2653)
* Entry validator not updating if content is changed via data binding after SetContent (fyne-io/fyne#2639)
* CenterOnScreen not working for FixedSize Window (fyne-io/fyne#2550)
* Panic in boundStringListItem.Get() (fyne-io/fyne#2643)
* Can't set an app/window icon to be an svg. (fyne-io/fyne#1196)
* SetFullScreen(false) can give error (fyne-io/fyne#2588)


## 2.1.1 - 22 October 2021

### Fixed

* Fix issue where table could select cells beyond data bound
* Some fast taps could be ignored (fyne-io/fyne#2484)
* iOS app stops re-drawing mid-frame after a while (fyne-io/fyne#950)
* Mobile simulation mode did not work on Apple M1 computers
* TextGrid background color can show gaps in render (fyne-io/fyne#2493)
* Fix alignment of files in list view of file dialog
* Crash setting visible window on macOS to fixed size (fyne-io/fyne#2488)
* fyne bundle ignores -name flag in windows (fyne-io/fyne#2395)
* Lines with nil colour would crash renderer
* Android -nm tool not found with NDK 23 (fyne-io/fyne#2498)
* Runtime panic because out of touchID (fyne-io/fyne#2407)
* Long text in Select boxes overflows out of the box (fyne-io/fyne#2522)
* Calling SetText on Label may not refresh correctly
* Menu can be triggered by # key but not always Alt
* Cursor position updates twice with delay (fyne-io/fyne#2525)
* widgets freeze after being in background and then a crash upon pop-up menu (fyne-io/fyne#2536)
* too many Refresh() calls may now cause visual artifacts in the List widget (fyne-io/fyne#2548)
* Entry.SetText may panic if called on a multiline entry with selected text (fyne-io/fyne#2482)
* TextGrid not always drawing correctly when resized (fyne-io/fyne#2501)


## 2.1.0 - 17 September 2021

### Added

* DocTabs container for handling multiple open files
* Lifecycle API for handling foreground, background and other event
* Add RichText widget and Markdown parser
* Add TabWidth to TextStyle to specify tab size in spaces
* Add CheckGroup widget for multi-select
* Add FyneApp.toml metadata file to ease build commands
* Include http and https in standard repositories
* Add selection color to themes
* Include baseline information in driver font measurement
* Document storage API (App.Storage().Create() and others)
* Add "App Files" to file dialog for apps that use document storage
* Tab overflow on AppTabs
* Add URI and Unbound type to data bindings
* Add keyboard support for menus, pop-ups and buttons
* Add SimpleRenderer to help make simple widgets (fyne-io/fyne#709)
* Add scroll functions for List, Table, Tree (fyne-io/fyne#1892)
* Add selection and disabling to MenuItem
* Add Alignment to widget.Select (fyne-io/fyne#2329)
* Expose ScanCode for keyboard events originating from hardware (fyne-io/fyne#1523)
* Support macOS GPU switching (fyne-io/fyne#2423)

### Changed

* Focusable widgets are no longer focused on tap, add canvas.Focus(obj) in Tapped handler if required
* Move to background based selection for List, Table and Tree
* Update fyne command line tool to use --posix style parameters
* Switch from gz to xz compression for unix packages
* Performance improvements with line, text and raster rendering
* Items not yet visible can no longer be focused
* Lines can now be drawn down to 1px (instead of 1dp) (fyne-io/fyne#2298)
* Support multiple lines of text on button (fyne-io/fyne#2378)
* Improved text layout speed by caching string size calculations
* Updated to require Go 1.14 so we can use some new features
* Window Resize request is now asynchronous
* Up/Down keys take cursor home/end when on first/last lines respectively

### Fixed

* Correctly align text tabs (fyne-io/fyne#1791)
* Mobile apps theme does not match system (fyne-io/fyne#472)
* Toolbar with widget.Label makes the ToolbarAction buttons higher (fyne-io/fyne#2257)
* Memory leaks in renderers and canvases cache maps (fyne-io/fyne#735)
* FileDialog SetFilter does not work on Android devices (fyne-io/fyne#2353)
* Hover fix for List and Tree with Draggable objects
* Line resize can flip slope (fyne-io/fyne#2208)
* Deadlocks when using widgets with data (fyne-io/fyne#2348)
* Changing input type with keyboard visible would not update soft keyboards
* MainMenu() Close item does NOT call function defined in SetCloseIntercept (fyne-io/fyne#2355)
* Entry cursor position with mouse is offset vertically by theme.SizeNameInputBorder (fyne-io/fyne#2387)
* Backspace key is not working on Android AOSP (fyne-io/fyne#1941)
* macOS: 'NSUserNotification' has been deprecated (fyne-io/fyne#1833)
* macOS: Native menu would add new items if refreshed
* iOS builds fail since Go 1.16
* Re-add support for 32 bit iOS devices, if built with Go 1.14
* Android builds fail on Apple M1 (fyne-io/fyne#2439)
* SetFullScreen(true) before ShowAndRun fails (fyne-io/fyne#2446)
* Interacting with another app when window.SetFullScreen(true) will cause the application to hide itself. (fyne-io/fyne#2448)
* Sequential writes to preferences does not save to file (fyne-io/fyne#2449)
* Correct Android keyboard handling (fyne-io/fyne#2447)
* MIUI-Android: The widget’s Hyperlink cannot open the URL (fyne-io/fyne#1514)
* Improved performance of data binding conversions and text MinSize


## 2.0.4 - 6 August 2021

### Changed

* Disable Form labels when the element it applys to is disabled (fyne-io/fyne#1530)
* Entry popup menu now fires shortcuts so extended widgets can intercept
* Update Android builds to SDK 30

### Fixed

* sendnotification show appID for name on windows (fyne-io/fyne#1940)
* Fix accidental removal of windows builds during cross-compile
* Removing an item from a container did not update layout
* Update title bar on Windows 10 to match OS theme (fyne-io/fyne#2184)
* Tapped triggered after Drag (fyne-io/fyne#2235)
* Improved documentation and example code for file dialog (fyne-io/fyne#2156)
* Preferences file gets unexpectedly cleared (fyne-io/fyne#2241)
* Extra row dividers rendered on using SetColumnWidth to update a table (fyne-io/fyne#2266)
* Fix resizing fullscreen issue
* Fullscreen changes my display resolution when showing a dialog (fyne-io/fyne#1832)
* Entry validation does not work for empty field (fyne-io/fyne#2179)
* Tab support for focus handling missing on mobile
* ScrollToBottom not always scrolling all the way when items added to container.Scroller
* Fixed scrollbar disappearing after changing content (fyne-io/fyne#2303)
* Calling SetContent a second time with the same content will not show
* Drawing text can panic when Color is nil (fyne-io/fyne#2347)
* Optimisations when drawing transparent rectangle or whitespace strings


## 2.0.3 - 30 April 2021

### Fixed

* Optimisations for TextGrid rendering
* Data binding with widget.List sometimes crash while scrolling (fyne-io/fyne#2125)
* Fix compilation on FreeBSD 13
* DataLists should notify only once when change.
* Keyboard will appear on Android in disabled Entry Widget (fyne-io/fyne#2139)
* Save dialog with filename for Android
* form widget can't draw hinttext of appended item. (fyne-io/fyne#2028)
* Don't create empty shortcuts (fyne-io/fyne#2148)
* Install directory for windows install command contains ".exe"
* Fix compilation for Linux Wayland apps
* Fix tab button layout on mobile (fyne-io/fyne#2117)
* Options popup does not move if a SelectEntry widget moves with popup open
* Speed improvements to Select and SelectEntry drop down
* theme/fonts has an apache LICENSE file but it should have SIL OFL (fyne-io/fyne#2193)
* Fix build requirements for target macOS platforms (fyne-io/fyne#2154)
* ScrollEvent.Position and ScrollEvent.AbsolutePosition is 0,0 (fyne-io/fyne#2199)


## 2.0.2 - 1 April 2021

### Changed

* Text can now be copied from a disable Entry using keyboard shortcuts

### Fixed

* Slider offset position could be incorrect for mobile apps
* Correct error in example code
* When graphics init fails then don't try to continue running (fyne-io/fyne#1593)
* Don't show global settings on mobile in fyne_demo as it's not supported (fyne-io/fyne#2062)
* Empty selection would render small rectangle in Entry
* Do not show validation state for disabled Entry
* dialog.ShowFileSave did not support mobile (fyne-io/fyne#2076)
* Fix issue that storage could not write to files on iOS and Android
* mobile app could crash in some focus calls
* Duplicate symbol error when compiling for Android with NDK 23 (fyne-io/fyne#2064)
* Add internet permission by default for Android apps (fyne-io/fyne#1715)
* Child and Parent support in storage were missing for mobile appps
* Various crashes with Entry and multiline selections (including fyne-io/fyne#1989)
* Slider calls OnChanged for each value between steps (fyne-io/fyne#1748)
* fyne command doesn't remove temporary binary from src (fyne-io/fyne#1910)
* Advanced Color picker on mobile keeps updating values forever after sliding (fyne-io/fyne#2075)
* exec.Command and widget.Button combination not working (fyne-io/fyne#1857)
* After clicking a link on macOS, click everywhere in the app will be linked (fyne-io/fyne#2112)
* Text selection - Shift+Tab bug (fyne-io/fyne#1787)


## 2.0.1 - 4 March 2021

### Changed

* An Entry with `Wrapping=fyne.TextWrapOff` no longer blocks scroll events from a parent

### Fixed

* Dialog.Resize() has no effect if called before Dialog.Show() (fyne-io/fyne#1863)
* SelectTab does not always correctly set the blue underline to the selected tab (fyne-io/fyne#1872)
* Entry Validation Broken when using Data binding (fyne-io/fyne#1890)
* Fix background colour not applying until theme change
* android runtime error with fyne.dialog (fyne-io/fyne#1896)
* Fix scale calculations for Wayland phones (PinePhone)
* Correct initial state of entry validation
* fix entry widget mouse drag selection when scrolled
* List widget panic when refreshing after changing content length (fyne-io/fyne#1864)
* Fix image caching that was too aggressive on resize
* Pointer and cursor misalignment in widget.Entry (fyne-io/fyne#1937)
* SIGSEGV Sometimes When Closing a Program by Clicking a Button (fyne-io/fyne#1604)
* Advanced Color Picker shows Black for custom primary color as RGBA (fyne-io/fyne#1970)
* Canvas.Focus() before window visible causes application to crash (fyne-io/fyne#1893)
* Menu over Content (fyne-io/fyne#1973)
* Error compiling fyne on Apple M1 arm64 (fyne-io/fyne#1739)
* Cells are not getting draw in correct location after column resize. (fyne-io/fyne#1951)
* Possible panic when selecting text in a widget.Entry (fyne-io/fyne#1983)
* Form validation doesn't enable submit button (fyne-io/fyne#1965)
* Creating a window shows it before calling .Show() and .Hide() does not work (fyne-io/fyne#1835)
* Dialogs are not refreshed correctly on .Show() (fyne-io/fyne#1866)
* Failed creating setting storage : no such directory (fyne-io/fyne#2023)
* Erroneous custom filter types not supported error on mobile (fyne-io/fyne#2012)
* High importance button show no hovered state (fyne-io/fyne#1785)
* List widget does not render all visible content after content data gets shorter (fyne-io/fyne#1948)
* Calling Select on List before draw can crash (fyne-io/fyne#1960)
* Dialog not resizing in newly created window (fyne-io/fyne#1692)
* Dialog not returning to requested size (fyne-io/fyne#1382)
* Entry without scrollable content prevents scrolling of outside scroller (fyne-io/fyne#1939)
* fyne_demo crash after selecting custom Theme and table (fyne-io/fyne#2018)
* Table widget crash when scrolling rapidly (fyne-io/fyne#1887)
* Cursor animation sometimes distorts the text (fyne-io/fyne#1778)
* Extended password entry panics when password revealer is clicked (fyne-io/fyne#2036)
* Data binding limited to 1024 simultaneous operations (fyne-io/fyne#1838)
* Custom theme does not refresh when variant changes (fyne-io/fyne#2006)


## 2.0 - 22 January 2021

### Changes that are not backward compatible

These changes may break some apps, please read the 
[upgrading doc](https://developer.fyne.io/api/v2.0/upgrading) for more info
The import path is now `fyne.io/fyne/v2` when you are ready to make the update.

* Coordinate system to float32
  * Size and Position units were changed from int to float32
  * `Text.TextSize` moved to float32 and `fyne.MeasureText` now takes a float32 size parameter
  * Removed `Size.Union` (use `Size.Max` instead)
  * Added fyne.Delta for difference-based X, Y float32 representation
  * DraggedEvent.DraggedX and DraggedY (int, int) to DraggedEvent.Dragged (Delta)
  * ScrollEvent.DeltaX and DeltaY (int, int) moved to ScrollEvent.Scrolled (Delta)

* Theme API update
  * `fyne.Theme` moved to `fyne.LegacyTheme` and can be load to a new theme using `theme.FromLegacy`
  * A new, more flexible, Theme interface has been created that we encourage developers to use

* The second parameter of `theme.NewThemedResource` was removed, it was previously ignored
* The desktop.Cursor definition was renamed desktop.StandardCursor to make way for custom cursors
* Button `Style` and `HideShadow` were removed, use `Importance`

* iOS apps preferences will be lost in this upgrade as we move to more advanced storage
* Dialogs no longer show when created, unless using the ShowXxx convenience methods
* Entry widget now contains scrolling so should no longer be wrapped in a scroll container

* Removed deprecated types including:
  - `dialog.FileIcon` (now `widget.FileIcon`)
  - `widget.Radio` (now `widget.RadioGroup`)
  - `widget.AccordionContainer` (now `widget.Accordion`)
  - `layout.NewFixedGridLayout()` (now `layout.NewGridWrapLayout()`)
  - `widget.ScrollContainer` (now `container.Scroll`)
  - `widget.SplitContainer` (now `container.Spilt`)
  - `widget.Group` (replaced by `widget.Card`)
  - `widget.Box` (now `container.NewH/VBox`, with `Children` field moved to `Objects`)
  - `widget.TabContainer` and `widget.AppTabs` (now `container.AppTabs`)
* Many deprecated fields have been removed, replacements listed in API docs 1.4
  - for specific information you can browse https://developer.fyne.io/api/v1.4/

### Added

* Data binding API to connect data sources to widgets and sync data
  - Add preferences data binding and `Preferences.AddChangeListener`
  - Add bind support to `Check`, `Entry`, `Label`, `List`, `ProgressBar` and `Slider` widgets
* Animation API for handling smooth element transitions
  - Add animations to buttons, tabs and entry cursor
* Storage repository API for connecting custom file sources
  - Add storage functions `Copy`, `Delete` and `Move` for `URI`
  - Add `CanRead`, `CanWrite` and `CanList` to storage APIs
* New Theme API for easier customisation of apps
  - Add ability for custom themes to support light/dark preference
  - Support for custom icons in theme definition
  - New `theme.FromLegacy` helper to use old theme API definitions
* Add fyne.Vector for managing x/y float32 coordinates
* Add MouseButtonTertiary for middle mouse button events on desktop
* Add `canvas.ImageScaleFastest` for faster, less precise, scaling
* Add new `dialog.Form` that will phase out `dialog.Entry`
* Add keyboard control for main menu
* Add `Scroll.OnScrolled` event for seeing changes in scroll container
* Add `TextStyle` and `OnSubmitted` to `Entry` widget
* Add support for `HintText` and showing validation errors in `Form` widget
* Added basic support for tab character in `Entry`, `Label` and `TextGrid`

### Changed

* Coordinate system is now float32 - see breaking changes above
* ScrollEvent and DragEvent moved to Delta from (int, int)
* Change bundled resources to use more efficient string storage
* Left and Right mouse buttons on Desktop are being moved to `MouseButtonPrimary` and `MouseButtonSecondary`
* Many optimisations and widget performance enhancements

* Moving to new `container.New()` and `container.NewWithoutLayout()` constructors (replacing `fyne.NewContainer` and `fyne.NewContainerWithoutLayout`)
* Moving storage APIs `OpenFileFromURI`, `SaveFileToURI` and `ListerForURI` to `Reader`, `Writer` and `List` functions

### Fixed

* Validating a widget in widget.Form before renderer was created could cause a panic
* Added file and folder support for mobile simulation support (fyne-io/fyne#1470)
* Appending options to a disabled widget.RadioGroup shows them as enabled (fyne-io/fyne#1697)
* Toggling toolbar icons does not refresh (fyne-io/fyne#1809)
* Black screen when slide up application on iPhone (fyne-io/fyne#1610)
* Properly align Label in FormItem (fyne-io/fyne#1531)
* Mobile dropdowns are too low (fyne-io/fyne#1771)
* Cursor does not go down to next line with wrapping (fyne-io/fyne#1737)
* Entry: while adding text beyond visible reagion there is no auto-scroll (fyne-io/fyne#912)


## 1.4.3 - 4 January 2021

### Fixed

* Fix crash when showing file open dialog on iPadOS
* Fix possible missing icon on initial show of disabled button
* Capturing a canvas on macOS retina display would not capture full resolution
* Fix the release build flag for mobile
* Fix possible race conditions for canvas capture
* Improvements to `fyne get` command downloader
* Fix tree, so it refreshes visible nodes on Refresh()
* TabContainer Panic when removing selected tab (fyne-io/fyne#1668)
* Incorrect clipping behaviour with nested scroll containers (fyne-io/fyne#1682)
* MacOS Notifications are not shown on subsequent app runs (fyne-io/fyne#1699)
* Fix the behavior when dragging the divider of split container (fyne-io/fyne#1618)


## 1.4.2 - 9 December 2020

### Added

* [fyne-cli] Add support for passing custom build tags (fyne-io/fyne#1538)

### Changed

* Run validation on content change instead of on each Refresh in widget.Entry

### Fixed

* [fyne-cli] Android: allow to specify an inline password for the keystore
* Fixed Card widget MinSize (fyne-io/fyne#1581)
* Fix missing release tag to enable BuildRelease in Settings.BuildType()
* Dialog shadow does not resize after Refresh (fyne-io/fyne#1370)
* Android Duplicate Number Entry (fyne-io/fyne#1256)
* Support older macOS by default - back to 10.11 (fyne-io/fyne#886)
* Complete certification of macOS App Store releases (fyne-io/fyne#1443)
* Fix compilation errors for early stage Wayland testing
* Fix entry.SetValidationError() not working correctly


## 1.4.1 - 20 November 2020

### Changed

* Table columns can now be different sizes using SetColumnWidth
* Avoid unnecessary validation check on Refresh in widget.Form

### Fixed

* Tree could flicker on mouse hover (fyne-io/fyne#1488)
* Content of table cells could overflow when sized correctly
* file:// based URI on Android would fail to list folder (fyne-io/fyne#1495)
* Images in iOS release were not all correct size (fyne-io/fyne#1498)
* iOS compile failed with Go 1.15 (fyne-io/fyne#1497)
* Possible crash when minimising app containing List on Windows
* File chooser dialog ignores drive Z (fyne-io/fyne#1513)
* Entry copy/paste is crashing on android 7.1 (fyne-io/fyne#1511)
* Fyne package creating invalid windows packages (fyne-io/fyne#1521)
* Menu bar initially doesn't respond to mouse input on macOS (fyne-io/fyne#505) 
* iOS: Missing CFBundleIconName and asset catalog (fyne-io/fyne#1504)
* CenterOnScreen causes crash on MacOS when called from goroutine (fyne-io/fyne#1539)
* desktop.MouseHover Button state is not reliable (fyne-io/fyne#1533)
* Initial validation status in widget.Form is not respected
* Fix nil reference in disabled buttons (fyne-io/fyne#1558)


## 1.4 - 1 November 2020

### Added (highlights)

* List (fyne-io/fyne#156), Table (fyne-io/fyne#157) and Tree collection Widgets
* Card, FileItem, Separator widgets
* ColorPicker dialog
* User selection of primary colour
* Container API package to ease using layouts and container widgets
* Add input validation
* ListableURI for working with directories etc
* Added PaddedLayout

* Window.SetCloseIntercept (fyne-io/fyne#467)
* Canvas.InteractiveArea() to indicate where widgets should avoid
* TextFormatter for ProgressBar
* FileDialog.SetLocation() (fyne-io/fyne#821)
* Added dialog.ShowFolderOpen (fyne-io/fyne#941)
* Support to install on iOS and android with 'fyne install'
* Support asset bundling with go:generate
* Add fyne release command for preparing signed apps
* Add keyboard and focus support to Radio and Select widgets 

### Changed

* Theme update - new blue highlight, move buttons to outline
* Android SDK target updated to 29
* Mobile log entries now start "Fyne" instead of "GoLog"
* Don't expand Select to its largest option (fyne-io/fyne#1247)
* Button.HideShadow replaced by Button.Importance = LowImportance

* Deprecate NewContainer in favour of NewContainerWithoutLayout
* Deprecate HBox and VBox in favour of new container APIs
* Move Container.AddObject to Container.Add matching Container.Remove
* Start move from widget.TabContainer to container.AppTabs
* Replace Radio with RadioGroup
* Deprecate WidgetRenderer.BackgroundColor

### Fixed

* Support focus traversal in dialog (fyne-io/fyne#948), (fyne-io/fyne#948)
* Add missing AbsolutePosition in some mouse events (fyne-io/fyne#1274)
* Don't let scrollbar handle become too small
* Ensure tab children are resized before being shown (fyne-io/fyne#1331)
* Don't hang if OpenURL loads browser (fyne-io/fyne#1332)
* Content not filling dialog (fyne-io/fyne#1360)
* Overlays not adjusting on orientation change in mobile (fyne-io/fyne#1334)
* Fix missing key events for some keypad keys (fyne-io/fyne#1325)
* Issue with non-english folder names in Linux favourites (fyne-io/fyne#1248)
* Fix overlays escaping screen interactive bounds (fyne-io/fyne#1358)
* Key events not blocked by overlays (fyne-io/fyne#814)
* Update scroll container content if it is changed (fyne-io/fyne#1341)
* Respect SelectEntry datta changes on refresh (fyne-io/fyne#1462)
* Incorrect SelectEntry dropdown button position (fyne-io/fyne#1361)
* don't allow both single and double tap events to fire (fyne-io/fyne#1381)
* Fix issue where long or tall images could jump on load (fyne-io/fyne#1266, fyne-io/fyne#1432)
* Weird behaviour when resizing or minimizing a ScrollContainer (fyne-io/fyne#1245)
* Fix panic on NewTextGrid().Text()
* Fix issue where scrollbar could jump after mousewheel scroll
* Add missing raster support in software render
* Respect GOOS/GOARCH in fyne command utilities
* BSD support in build tools
* SVG Cache could return the incorrect resource (fyne-io/fyne#1479)

* Many optimisations and widget performance enhancements
* Various fixes to file creation and saving on mobile devices


## 1.3.3 - 10 August 2020

### Added

* Use icons for file dialog favourites (fyne-io/fyne#1186)
* Add ScrollContainer ScrollToBottom and ScrollToTop

### Changed

* Make file filter case sensitive (fyne-io/fyne#1185)

### Fixed

* Allow popups to create dialogs (fyne-io/fyne#1176)
* Use default cursor for dragging scrollbars (fyne-io/fyne#1172)
* Correctly parse SVG files with missing X/Y for rect
* Fix visibility of Entry placeholder when text is set (fyne-io/fyne#1193)
* Fix encoding issue with Windows notifications (fyne-io/fyne#1191)
* Fix issue where content expanding on Windows could freeze (fyne-io/fyne#1189)
* Fix errors on Windows when reloading Fyne settings (fyne-io/fyne#1165)
* Dialogs not updating theme correctly (fyne-io/fyne#1201)
* Update the extended progressbar on refresh (fyne-io/fyne#1219)
* Segfault if font fails (fyne-io/fyne#1200)
* Slider rendering incorrectly when window maximized (fyne-io/fyne#1223)
* Changing form label not refreshed (fyne-io/fyne#1231)
* Files and folders starting "." show no name (fyne-io/fyne#1235)


## 1.3.2 - 11 July 2020

### Added

* Linux packaged apps now include a Makefile to aid install

### Changed

* Fyne package supports specific architectures for Android
* Reset missing textures on refresh
* Custom confirm callbacks now called on implicitly shown dialogs
* SelectEntry can update drop-down list during OnChanged callback
* TextGrid whitespace color now matches theme changes
* Order of Window Resize(), SetFixedSize() and CenterOnScreen() does no matter before Show()
* Containers now refresh their visuals as well as their Children on Refresh()

### Fixed

* Capped StrokeWidth on canvas.Line (fyne-io/fyne#831)
* Canvas lines, rectangles and circles do not resize and refresh correctly
* Black flickering on resize on MacOS and OS X (possibly not on Catalina) (fyne-io/fyne#1122)
* Crash when resizing window under macOS (fyne-io/fyne#1051, fyne-io/fyne#1140)
* Set SetFixedSize to true, the menus are overlapped (fyne-io/fyne#1105)
* Ctrl+v into text input field crashes app. Presumably clipboard is empty (fyne-io/fyne#1123, fyne-io/fyne#1132)
* Slider default value doesn't stay inside range (fyne-io/fyne#1128)
* The position of window is changed when status change from show to hide, then to show (fyne-io/fyne#1116)
* Creating a windows inside onClose handler causes Fyne to panic (fyne-io/fyne#1106)
* Backspace in entry after SetText("") can crash (fyne-io/fyne#1096)
* Empty main menu causes panic (fyne-io/fyne#1073)
* Installing using `fyne install` on Linux now works on distributions that don't use `/usr/local`
* Fix recommendations from staticcheck
* Unable to overwrite file when using dialog.ShowFileSave (fyne-io/fyne#1168)


## 1.3 - 5 June 2020

### Added

* File open and save dialogs (fyne-io/fyne#225)
* Add notifications support (fyne-io/fyne#398)
* Add text wrap support (fyne-io/fyne#332)
* Add Accordion widget (fyne-io/fyne#206)
* Add TextGrid widget (fyne-io/fyne#115)
* Add SplitContainer widget (fyne-io/fyne#205)
* Add new URI type and handlers for cross-platform data access
* Desktop apps can now create splash windows
* Add ScaleMode to images, new ImageScalePixels feature for retro graphics
* Allow widgets to influence mouse cursor style (fyne-io/fyne#726)
* Support changing the text on form submit/cancel buttons
* Support reporting CapsLock key events (fyne-io/fyne#552)
* Add OnClosed callback for Dialog
* Add new image test helpers for validating render output
* Support showing different types of soft keyboard on mobile devices (fyne-io/fyne#971, fyne-io/fyne#975)

### Changed

* Upgraded underlying GLFW library to fix various issues (fyne-io/fyne#183, fyne-io/fyne#61)
* Add submenu support and hover effects (fyne-io/fyne#395)
* Default to non-premultiplied alpha (NRGBA) across toolkit
* Rename FixedGridLayout to GridWrapLayout (deprecate old API) (fyne-io/fyne#836)
* Windows redraw and animations continue on window resize and move
* New...PopUp() methods are being replaced by Show...Popup() or New...Popup().Show()
* Apps started on a goroutine will now panic as this is not supported
* On Linux apps now simulate 120DPI instead of 96DPI
* Improved fyne_settings scale picking user interface
* Reorganised fyne_demo to accommodate growing collection of widgets and containers
* Rendering now happens on a different thread to events for more consistent drawing
* Improved text selection on mobile devices

### Fixed (highlights)

* Panic when trying to paste empty clipboard into entry (fyne-io/fyne#743)
* Scale does not match user configuration in Windows 10 (fyne-io/fyne#635)
* Copy/Paste not working on Entry Field in Windows OS (fyne-io/fyne#981)
* Select widgets with many options overflow UI without scrolling (fyne-io/fyne#675)
* android: typing in entry expands only after full refresh (fyne-io/fyne#972)
* iOS app stops re-drawing mid frame after a while (fyne-io/fyne#950)
* Too many successive GUI updates do not properly update the view (904)
* iOS apps would not build using Apple's new certificates
* Preserve aspect ratio in SVG stroke drawing (fyne-io/fyne#976)
* Fixed many race conditions in widget data handling
* Various crashes and render glitches in extended widgets
* Fix security issues reported by gosec (fyne-io/fyne#742)


## 1.2.4 - 13 April 2020

### Added

 * Added Direction field to ScrollContainer and NewHScrollContainer, NewVScrollContainer constructors (fyne-io/fyne#763)
 * Added Scroller.SetMinSize() to enable better defaults for scrolled content
 * Added "fyne vendor" subcommand to help packaging fyne dependencies in projects
 * Added "fyne version" subcommand to help with bug reporting (fyne-io/fyne#656)
 * Clipboard (cut/copy/paste) is now supported on iOS and Android (fyne-io/fyne#414)
 * Preferences.RemoveValue() now allows deletion of a stored user preference

### Changed

 * Report keys based on name not key code - fixes issue with shortcuts with AZERTY (fyne-io/fyne#790)

### Fixed

 * Mobile builds now support go modules (fyne-io/fyne#660)
 * Building for mobile would try to run desktop build first
 * Mobile apps now draw the full safe area on a screen (fyne-io/fyne#799)
 * Preferences were not stored on mobile apps (fyne-io/fyne#779)
 * Window on Windows is not controllable after exiting FullScreen mode (fyne-io/fyne#727)
 * Soft keyboard not working on some Samsung/LG smart phones (fyne-io/fyne#787)
 * Selecting a tab on extended TabContainer doesn't refresh button (fyne-io/fyne#810)
 * Appending tab to empty TabContainer causes divide by zero on mobile (fyne-io/fyne#820)
 * Application crashes on startup (fyne-io/fyne#816)
 * Form does not always update on theme change (fyne-io/fyne#842)


## 1.2.3 - 2 March 2020

### Added

 * Add media and volume icons to default themes (fyne-io/fyne#649)
 * Add Canvas.PixelCoordinateForPosition to find pixel locations if required
 * Add ProgressInfinite dialog

### Changed

 * Warn if -executable or -sourceDir flags are used for package on mobile (fyne-io/fyne#652)
 * Update scale based on device for mobile apps
 * Windows without a title will now be named "Fyne Application"
 * Revert fix to quit mobile apps - this is not allowed in guidelines

### Fixed

 * App.UniqueID() did not return current app ID
 * Fyne package ignored -name flag for ios and android builds (fyne-io/fyne#657)
 * Possible crash when appending tabs to TabContainer
 * FixedSize windows not rescaling when dragged between monitors (fyne-io/fyne#654)
 * Fix issues where older Android devices may not background or rotate (fyne-io/fyne#677)
 * Crash when setting theme before window content set (fyne-io/fyne#688)
 * Correct form extend behaviour (fyne-io/fyne#694)
 * Select drop-down width is wrong if the drop-down is too tall for the window (fyne-io/fyne#706)


## 1.2.2 - 29 January 2020

### Added

* Add SelectedText() function to Entry widget
* New mobile.Device interface exposing ShowVirtualKeyboard() (and Hide...)

### Changed

* Scale calculations are now relative to system scale - the default "1" matches the system
* Update scale on Linux to be "auto" by default (and numbers are relative to 96DPI standard) (fyne-io/fyne#595)
* When auto scaling check the monitor in the middle of the window, not top left
* bundled files now have a standard header to optimise some tools like go report card
* Shortcuts are now handled by the event queue - fixed possible deadlock

### Fixed

* Scroll horizontally when holding shift key (fyne-io/fyne#579)
* Updating text and calling refresh for widget doesn't work (fyne-io/fyne#607)
* Corrected visual behaviour of extended widgets including Entry, Select, Check, Radio and Icon (fyne-io/fyne#615)
* Entries and Selects that are extended would crash on right click.
* PasswordEntry created from Entry with Password = true has no revealer
* Dialog width not always sufficient for title
* Pasting unicode characters could panic (fyne-io/fyne#597)
* Setting theme before application start panics on macOS (fyne-io/fyne#626)
* MenuItem type conflicts with other projects (fyne-io/fyne#632)


## 1.2.1 - 24 December 2019

### Added

* Add TouchDown, TouchUp and TouchCancel API in driver/mobile for device specific events
* Add support for adding and removing tabs from a tab container (fyne-io/fyne#444)

### Fixed

* Issues when settings changes may not be monitored (fyne-io/fyne#576)
* Layout of hidden tab container contents on mobile (fyne-io/fyne#578)
* Mobile apps would not quit when Quit() was called (fyne-io/fyne#580)
* Shadows disappeared when theme changes (fyne-io/fyne#589)
* iOS apps could stop rendering after many refreshes (fyne-io/fyne#584)
* Fyne package could fail on Windows (fyne-io/fyne#586)
* Horizontal only scroll container may not refresh using scroll wheel


## 1.2 - 12 December 2019

### Added

* Mobile support - iOS and Android, including "fyne package" command
* Support for OpenGL ES and embedded linux
* New BaseWidget for building custom widgets
* Support for diagonal gradients
* Global settings are now saved and can be set using the new fyne_settings app
* Support rendering in Go playground using playground.Render() helpers
* "fyne install" command to package and install apps on the local computer
* Add horizontal scrolling to ScrollContainer
* Add preferences API
* Add show/hide password icon when created from NewPasswordEntry
* Add NewGridLayoutWithRows to specify a grid layout with a set number of rows
* Add NewAdaptiveGridLayout which uses a column grid layout when horizontal and rows in vertical


### Changed

* New Logo! Thanks to Storm for his work on this :)
* Applications no longer have a default (Fyne logo) icon
* Input events now execute one at a time to maintain the correct order
* Button and other widget callbacks no longer launch new goroutines
* FYNE_THEME and FYNE_SCALE are now overrides to the global configuration
* The first opened window no longer exits the app when closed (unless none others are open or Window.SetMaster() is called)
* "fyne package" now defaults icon to "Icon.png" so the parameter is optional
* Calling ExtendBaseWidget() sets up the renderer for extended widgets
* Entry widget now has a visible Disabled state, ReadOnly has been deprecated
* Bundled images optimised to save space
* Optimise rendering to reduce refresh on TabContainer and ScrollContainer


### Fixed

* Correct the color of Entry widget cursor if theme changes
* Error where widgets created before main() function could crash (fyne-io/fyne#490)
* App.Run panics if called without a window (fyne-io/fyne#527)
* Support context menu for disabled entry widgets (fyne-io/fyne#488)
* Fix issue where images using fyne.ImageFillOriginal may not show initially (fyne-io/fyne#558)


## 1.1.2 - 12 October 2019

### Added

### Changed

* Default scale value for canvases is now 1.0 instead of Auto (DPI based)

### Fixed

* Correct icon name in linux packages
* Fullscreen before showing a window works again
* Incorrect MinSize of FixedGrid layout in some situations
* Update text size on theme change
* Text handling crashes (fyne-io/fyne#411, fyne-io/fyne#484, fyne-io/fyne#485)
* Layout of image only buttons
* TabItem.Content changes are reflected when refreshing TabContainer (fyne-io/fyne#456)

## 1.1.1 - 17 August 2019

### Added

* Add support for custom Windows manifest files in fyne package

### Changed

* Dismiss non-modal popovers on secondary tap
* Only measure visible objects in layouts and minSize calculations (fyne-io/fyne#343)
* Don't propagate show/hide in the model - allowing children of tabs to remain hidden
* Disable cut/copy for password fields
* Correctly calculate grid layout minsize as width changes
* Select text at end of line when double tapping beyond width

### Fixed

* Scale could be too large on macOS Retina screens
* Window with fixed size changes size when un-minimized on Windows (fyne-io/fyne#300)
* Setting text on a label could crash if it was not yet shown (fyne-io/fyne#381)
* Multiple Entry widgets could have selections simultaneously (fyne-io/fyne#341)
* Hover effect of radio widget too low (fyne-io/fyne#383)
* Missing shadow on Select widget
* Incorrect rendering of subimages within Image object
* Size calculation caches could be skipped causing degraded performance


## 1.1 - 1 July 2019

### Added

* Menubar and PopUpMenu (fyne-io/fyne#41)
* PopUp widgets (regular and modal) and canvas overlay support (fyne-io/fyne#242)
* Add gradient (linear and radial) to canvas
* Add shadow support for overlays, buttons and scrollcontainer
* Text can now be selected (fyne-io/fyne#67)
* Support moving through inputs with Tab / Shift-Tab (fyne-io/fyne#82)
* canvas.Capture() to save the content of a canvas
* Horizontal layout for widget.Radio
* Select widget (fyne-io/fyne#21)
* Add support for disabling widgets (fyne-io/fyne#234)
* Support for changing icon color (fyne-io/fyne#246)
* Button hover effect
* Pointer drag event to main API
* support for desktop mouse move events
* Add a new "hints" build tag that can suggest UI improvements

### Changed

* TabContainer tab location can now be set with SetTabLocation()
* Dialog windows now appear as modal popups within a window
* Don't add a button bar to a form if it has no buttons
* Moved driver/gl package to internal/driver/gl
* Clicking/Tapping in an entry will position the cursor
* A container with no layout will not change the position or size of its content
* Update the fyne_demo app to reflect the expanding feature set

### Fixed

* Allow scrollbars to be dragged (fyne-io/fyne#133)
* Unicode char input with Option key on macOS (fyne-io/fyne#247)
* Resizng fixed size windows (fyne-io/fyne#248)
* Fixed various bugs in window sizing and padding
* Button icons do not center align if label is empty (fyne-io/fyne#284)


## 1.0.1 - 20 April 2019

### Added

* Support for go modules
* Transparent backgrounds for widgets
* Entry.OnCursorChanged()
* Radio.Append() and Radio.SetSelected() (fyne-io/fyne#229)

### Changed

* Clicking outside a focused element will unfocus it
* Handle key repeat for non-runes (fyne-io/fyne#165)

### Fixed

* Remove duplicate options from a Radio widget (fyne-io/fyne#230)
* Issue where paste shortcut is not called for Ctrl-V keyboard combination
* Cursor position when clearing text in Entry (fyne-io/fyne#214)
* Antialias of lines and circles (fyne-io/examples#14)
* Crash on centering of windows (fyne-io/fyne#220)
* Possible crash when closing secondary windows
* Possible crash when showing dialog
* Initial visibility of scroll bar in ScrollContainer
* Setting window icon when different from app icon.
* Possible panic on app.Quit() (fyne-io/fyne#175)
* Various caches and race condition issues (fyne-io/fyne#194, fyne-io/fyne#217, fyne-io/fyne#209).


## 1.0 - 19 March 2019

The first major release of the Fyne toolkit delivers a stable release of the
main functionality required to build basic GUI applications across multiple
platforms.

### Features

* Canvas API (rect, line, circle, text, image)
* Widget API (box, button, check, entry, form, group, hyperlink, icon, label, progress bar, radio, scroller, tabs and toolbar)
* Light and dark themes
* Pointer, key and shortcut APIs (generic and desktop extension)
* OpenGL driver for Linux, macOS and Windows
* Tools for embedding data and packaging releases

