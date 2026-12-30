# Bellui v2 — the foundation: tree, layout, redraw, threading (design record)

Status: **decided (owner, 2026-12-26 and 2026-12-27) and built on branch `v2`**, as of
2026-12-30. The threading options are set out in full in
[2118-threading-protocol.md](2118-threading-protocol.md). This record places them
beside the other three, because each limits the others.

| Part | Built in | Left |
|---|---|---|
| Module path | #2152, #2170 (command, release steps, CI) | #2127, #2151 |
| Tree (T) | #2154 | the video player's use of the shown / hidden calls (#2165) |
| Layout (L) | #2161 | |
| Redraw (R) | #2162 | |
| Threading (D) | #2163 | |
| State through methods, callbacks, `With` | #2203 to #2209 | #2126 is open; `x/` modules: x/charts and x/dag are done, x/tables is #2261, x/editor #2255, x/mmedia #2256 |
| Web canvases (W) | #2129 | |

The sections below say what was decided and why. **They describe v1 as "today" and
report what the prototype measured**, unless they name a pull request. How the code
works now is in `docs/notes/widgets.md` and `docs/notes/rendering.md`, and what an app
has to change in `docs/MIGRATING-V2.md`. Three names differ from the sketches here:
`HeightFor` became `HeightForWidth`, shown and hidden became `core.Appearer` and
`core.Disappearer`, and a widget of an app's own marks itself with `Repaint()` or
`Refresh()`.

Every claim is marked **measured** (with how), **read** (in the code or an
issue) or **inferred**. The probes are on branches `probe/v2-foundation` and
`probe/v2-prototype`, not for merge.

## What the user would get

- A changed widget shows its change. No `Refresh()` to remember, and none that
  gets lost because the window had not drawn yet.
- Wrapped text gets the right height the first time, in every layout.
- A widget knows when it goes on and off screen, so timers, videos and
  connections stop and start at the right moment.
- One rule for goroutines, on every platform.

## What is decided

| Decision (owner, 2026-12-26) | Where |
|---|---|
| Exported widget fields go; state is reached through methods, with `Text()`-style getters | #2126 |
| v2 is a new module on a `v2` branch | #2126, #2127 |
| Accessors and the threading protocol are designed together | #2126 |
| A web app can draw into several `<canvas>` elements; v2 only | #2129 |
| v2 includes the tree, layout and redraw changes below | #2126 |
| `AppTabs` lists its unselected pages, and the tab buttons that don't fit, as hidden children | T1 |
| On a web page the foreground follows the page, a canvas can hold its own theme, and an unused wheel scrolls the page | W |
| `Mount(element, widget)` puts a widget in a page and returns a small handle: change the content, set the theme, unmount | W |
| A mounted widget takes its width from the page and its height from its content, and is transparent by default | W |
| A mounted widget starts light or dark as the page is (`color-scheme`); `SetTheme` overrides it | W |
| `canvas.GLView` is removed; the GL painter stays | #2145, #1625 |
| **Tree:** the canvas's node tree is the only record of parents, canvas, theme and visibility. `Container.Objects` can't be written directly | T1, option B |
| **A question right after a change** gets the up-to-date answer. Only the part that changed is brought up to date | T2 |
| **Theme and direction** are read through the parents: an override is one value on one node. `ThemeOverride` and `DirectionScope` stay | T4 |
| **Lifecycle:** an object is told when it joins or leaves a canvas, and keeps its renderer while it is on one. The one-minute expiry goes, once memory without it is measured | T3 |
| **Layout:** every object and every `Layout` answers its height at a width. Answers are kept, and an object that can't answer drops those above it when its width changes | L1, option C |
| **Redraw:** a setter marks its widget, which redraws once before the next frame. `Refresh()` stays for custom widgets | R1, option B |
| **What a setter marks:** paint or layout, and layout when a widget doesn't say (2026-12-27) | R2 |
| **Shown / hidden calls**, and an object scrolled out of view is not hidden (2026-12-27) | T3 |
| **Threading:** one goroutine, the event loop, owns every widget. Others use `bellui.Do`, and debug builds report a call that doesn't | D, the threading record's P1 |
| **Callbacks:** a setter holds the one handler of whoever creates the widget, and a separate method adds listeners. Setting the handler never removes a listener | #2126 |
| **Construction:** a constructor, then setters. `bellui.With(widget, func)` does both in one expression, for any widget | #2126 |
| gallery, player and daysong validate v2; studio can wait. v1 has no other users | #2126 |

## How Bellui works today

**The tree.** A `CanvasObject` has no parent and no canvas. Each canvas builds a
private tree of nodes (`RenderCacheNode`) while it walks, by reading
`Container.Objects` and `WidgetRenderer.Objects()`. Those nodes do have parents.
Everything outside the walk answers from maps keyed by object, most of them
global: its
canvas, its renderer, its theme override, its direction, whether it is out of
sight (**read**: `internal/cache`, `internal/driver/direction.go`,
`internal/driver/common/offscreen.go`). The maps expire entries after a minute,
and a full walk runs every 10 seconds to correct what the shortcuts missed
(`fullMinSizeEvery`).

**Layout.** `MinSize()` takes no width. Wrapped text answers with its height at
the width it was *last* given, so a layout that asks before it assigns widths
gets a stale answer, and corrects it on the next pass.

**Redraw.** A change is two steps: write state, then `Refresh()`. The renderer
copies state into its canvas objects when refreshed.

### What that has cost

| Missing | Issues (**read**) |
|---|---|
| The tree | Refresh lost before the first paint (#864), or repainting a window the widget isn't in (#1703). Renderers destroyed while on screen (#1146). Leaks (#380, #741, #1065). Hidden tabs still redrawing (#1061). Direction lost outside a walk (#749). Shown widgets never laid out (#973) |
| Width in layout | Text collapsed to one letter per line (#1195, #1198, #1199, #1202). Stale heights (#1196). A sheet's buttons under the gesture bar (#2055) |
| Redraw | Renderers that copied a list once and never looked again (#234, #761, #984). Settings that change nothing until something else does (#1433). An object shown by its `Hidden` field not painted (#619) |

Each was fixed where it showed. The fixes are most of the global maps above.

## T. The tree

### T1. Who owns the structure

| | Option | What changes for a custom widget | Notes |
|---|---|---|---|
| A | **Global maps** (today) | nothing | keeps the class of bugs above |
| **B** | **The canvas's node tree becomes the only record.** Objects are bound to their node when the canvas takes them in, and unbound when they leave. Parent, canvas, theme, direction and visibility are read from the node | nothing required; `Objects()` stays | the tree already exists. The maps go |
| C | **Each object owns its children** through `AddChild` / `RemoveChild`, and `Objects()` goes | every renderer is rewritten to declare its children | always exact, never behind. this repo has 225 `CreateRenderer` methods, player 25 (**measured**, count) |

**Decided: B** (owner, 2026-12-26).

- **What B needs to be true:** an object sits under one parent at a time.
  **Measured:** a probe on every visible walk looked for an object under two
  parents. It found none in the suites of `widget`, `container`, `dialog`,
  `layout`, the embedded, mobile and common drivers, `webview`, `dev`, and
  Player. A planted case was reported, so
  the probe works.
- **Where that is weak:** nothing moved content between places on purpose. It
  did also run clean on 26 gallery pages at three widths, with the chart, table,
  editor and DAG modules in them, and on DaySong's main screen (238 objects).
- **B's own risk:** the node tree is updated by a walk, so between a change and
  the walk it is behind. #749 and #973 are that gap. B closes it only with rule
  T2.
- **Measured with B built** (tag `v2tree`; objects hold their node, and the
  canvas, theme and direction questions read it instead of the maps):
  - **It costs nothing visible.** DaySong: static 0%, refresh −1%, resize −1%
    (20 samples). Gallery: −7% to 0%. A node is 176 bytes an object, 240 with the
    kept heights of L1. All of v1's own
    bookkeeping still ran beside it for these numbers.
  - **It was checked against the real children** on every gallery frame
    (156,000) and on DaySong's main screen, with no mismatch. Getting there took
    announcing every change of children, which is the next point.
  - **The weak point is writing `Container.Objects` directly.** Nothing tells
    the tree. This repo does it on about 40 lines outside `container.go`, player
    on 73, gallery on 4, daysong on none (**measured**, by pattern). `Table` and `RichText` also
    change children in ways only the self-check found. So in v2 **`Objects`
    should not be a writable field**, and a renderer's `SetObjects` must know
    its widget.
  - **A parent link can hold a whole old screen in memory**, when the app keeps
    one label from it. The prototype cuts the links under a subtree when it
    leaves its canvas, and joins them again when it returns.
  - **A widget lists the content it hides.** `AppTabs` lists its unselected
    pages, hidden (owner, 2026-12-26), as `Accordion` already does with closed
    details. They keep their canvas, theme and direction. Whether a tab's button
    is in the bar or behind "…" makes no difference to its page. `DocTabs`
    shares the code and does the same in the prototype.
    **Measured:** a static frame costs the same with 1, 5 or 20 pages of 100
    buttons (88, 73 and 73 µs; v1: 145, 122 and 126). At first it grew to
    1.5 ms at 20 pages, because v1's record of what is out of sight walks every
    hidden page on every frame. Reading that from the parents removes the walk.
  - **Removing that one record makes the gallery's static frame 20% cheaper**
    than v1's (median of 26 pages), since it also covered hidden parts such as a
    button's shadow.
  - **The same holds for the buttons of overflowed tabs** (owner, 2026-12-26):
    the bar lists every button and hides those behind "…". **Built**, for a
    horizontal and a vertical bar.
    - Code that works out what fits, or which tab is under a finger, must not
      take a listed button for a shown one. Measuring through the bar's layout
      would count a hidden button as nothing, and a drag to the bar's end picked
      a hidden tab until the prototype was fixed. Both have a test.
    - **Measured**, 8 tabs: a resize that leaves the same tabs showing costs
      6 µs (v1: 8). One that changes how many show costs 168 µs (v1: 105).
- **What would flip it to C:** T2 costing too much in the prototype, or real
  apps that need the exact tree inside a handler more often than T2 allows.

### T2. What happens between a change and the next frame

**Decided** (owner, 2026-12-26): **a structural change marks its parent, and a question about the
tree first brings the marked part up to date.** So `AbsolutePosition` or
`Theme` right after `Add` is correct, and a handler that asks nothing pays
nothing until the frame.

**Measured**, asking for theme and canvas right after each change, before a
frame:

| Question | v1 | Tree |
|---|---|---|
| Canvas of content set, or a widget added, this turn | none | right |
| Theme of a widget added under a `ThemeOverride` | the app's, even after a frame | right |
| Canvas of a widget just removed | still the old one, and after a frame too | none |
| Asking about each of 2000 rows as `Add` links it | — | 0.14 µs a row, whatever the count |
| The same when the child list is assigned | — | 6.5 µs a row, growing with the count |

So a question never walks the whole tree. It reads the changed parent's list.

An object no canvas has taken in yet keeps its own "changed" mark. The canvas
reads it on taking it in, so a change made before the first paint cannot be
lost (#864).

### T3. Lifecycle

Attached / detached and the renderer's life are **decided** (owner, 2026-12-26).
Shown / hidden is decided too (owner, 2026-12-27). Both are optional interfaces, called on the
owner goroutine.

- **Attached / detached:** the object joined or left a canvas. An object moved
  within one canvas gets neither, so the calls are made at the end of the
  update and not as each parent changes.
- **Shown / hidden:** it came into or went out of sight, whatever the reason: an
  ancestor hidden, a tab change, a window minimised. This names visibility and
  never "stop" (owner, #1061).

A renderer lives as long as its object is attached. The one-minute expiry goes.
List rows kept for reuse stay attached to their list, which releases them
(#740).

**An object scrolled out of view is not hidden** (owner, 2026-12-27), as
`IsOnScreen` already has it. Counting it would call often during a scroll, and
could stop a video's sound when the user only scrolled past it. An "in view"
question of its own can come later if an app needs one.

### T4. Theme and direction

**Decided** (owner, 2026-12-26). Read through the parent chain and cached on the node, so an override is one
value on one node instead of an entry per descendant. **Built and measured** in
the prototype: a row made for a list takes the list's theme by pointing at it
until it is placed, which replaces copying the scope onto it. `DirectionScope` and
`ThemeOverride` stay as API. The process-wide defaults stay as the root's.

## C. What the rules cost

**Measured** 2026-12-26 by building the same apps both ways: the rules sit
behind build tags in Bellui itself (branch `probe/v2-prototype`), so the
gallery (26 pages, phone width) and DaySong's main screen (238 objects, against
its local fake server) run unchanged. The bench uses the production canvas code
without painting. M3 Max, macOS 27.3. Runs differ by several percent by
themselves, so read anything under 5% as "no difference seen".

| Against v1 (gallery, DaySong) | Static frame | Resize | Refresh |
|---|---|---|---|
| **No locks, no check** (a v2 release build) | −6%, −7% | −3%, 0% | −2%, −11% |
| **No locks, owner check in every base accessor** | 0%, −1% | +1%, +1% | +1%, −7% |
| **A lock in every object, widgets too** | +2%, 0% | +3%, not settled | +1%, −8% |

(Gallery figures are the median page.)

- **Accessors are free.** A getter costs what the field read costs, on arm64 and
  in WebAssembly.
- **v1 already pays for locks.** Every `canvas` object takes one in `Size`,
  `Position` and `Visible`. One owner makes them unnecessary, and that pays for
  the owner check. So on the desktop the check could stay on in release builds.
- **In WebAssembly the check is not free:** 8–11 ns against 3–5 ns for the read
  (node, not a browser). There it belongs in debug builds.
- **The hop is the expensive part.** On the real macOS driver, a goroutine
  changing ten labels:

| How | Time for the goroutine (median, two runs) |
|---|---|
| Each setter hops by itself (the threading record's P2) | 25 and 60 ms |
| All ten in one `DoAndWait` | 0.2 and 0.6 ms |
| All ten in one `Do` | 0.01 and 0.04 ms |

- **Redraw once per frame.** Every widget refreshed once: −15% on the gallery,
  −8% on DaySong. Refreshed five times: **−74%** and **−39%**.
- **All rules together, tree, layout and kept heights included** (last commit of
  the prototype, two runs of 20 and 16 samples each, alternating):

  | DaySong's resize, against v1 | Run 1 | Run 2 |
  |---|---|---|
  | The prototype as it was when this record said "about 5% slower" | — | +13% |
  | Today, no kept heights | −5% | −7% |
  | **Today, kept heights** | **−13%** | **−15%** |

  So two things brought it under the 5% limit below: reading what is out of
  sight from the tree (T1), which alone took it from +13% to −1%, and keeping the
  heights, another 9%. A third run, on a busy machine, gave −9% and −21%.
  On the gallery (median page): static −16%, resize −11%, refresh −4%, five-fold
  refresh −77%. The figures that follow are from before the tree and `Card` were added.
- **Without them:** static −1% on both, refresh +3% on the gallery and −4%
  on DaySong, resize +1% on the gallery. DaySong's resize read +12% in short runs;
  timed longer (20 samples each, alternating) it is **+2%**: 2.45 ms against
  2.50. That is inside the 5% limit below, for the layouts converted so far.

**What the suites said.** With every rule off, all pass. With rules on, these
fail:

- **The tree:** nine tests in `internal/cache` that read the maps it replaces.
  One test expects v1's outdated direction, one that only the selected tab's page
  is listed, and one counts on memory being freed with no frame run. Three read
  v1's out-of-sight record, and two write a child or a tab's content
  directly with no refresh. Four `Table` pictures in markup
  differ by the size of an invisible container. One test calls a widget from two
  goroutines at once and was skipped, since the rule forbids it.
- **Redraw:** two mobile tests, one counting direction lookups and one reading
  the dirty region before a frame. The second isn't traced further.
- **Redraw with the tree:** two mobile long-press tests that touch without a
  frame in between. They pass once a frame runs, so **v2's test helpers must run
  frames**.
- **The owner check:** five tests, most of them counting allocations. They call from
  a goroutine that isn't the owner, and recording a wrong call allocates. A right call
  doesn't.

The `widget` suite barely tests redraw, since its test canvas never registers
objects.

Not in these numbers: painting, phones, a browser, the glfw window tests (CI's
tags leave them out), and setters other than the base types'.

## L. Layout

### L1. How a parent asks

| | Option | Notes |
|---|---|---|
| A | **`MinSize()` only** (today), settled by a second pass | declined to change on #1196; see below |
| B | **`MinSize()` plus optional interfaces**: `FitWidth()` (exists since 1.3) and `HeightFor(width)` | no break, but a layout or container that forgets to pass the question on breaks it for everything inside |
| **C** | **`HeightFor(width)` in the core contract**, for objects and for `Layout`, beside `MinSize()` and `FitWidth()`. The base types answer it, so a widget whose height doesn't depend on its width writes nothing | custom `Layout`s must answer it: 7 in player, 1 in gallery (**measured**, count) |
| D | **One call with constraints**, as Flutter has: `Layout(min, max) Size` | replaces `MinSize` everywhere, about 107 calls in player alone (**measured**, by method name). Can't say what an object *would like*, which is what #1195 needed |

**Decided: C** (owner, 2026-12-26).

**Why reopen #1196.** It kept two passes because live windows didn't show the
wrong height, and named what would flip that: "a live window that shows a wrong
height". #2055 is one: a sheet reads its content's height once, to size itself,
and no second pass corrects it.

**Measured** (`layout/v2probe`, M3 Max, macOS 27.3; synthetic columns of
wrapped labels, so read the ratios and not the times):

| Question | Result |
|---|---|
| Does one pass settle? | Row below a wrapped text at 160 wide: today 72.8 then 154.8. Asking by width: 154.8 the first time |
| Cost, answered by a second, separate wrap | 0.88 ms against 0.47–0.51 ms today. **Nearly double** |
| Cost, when the answer's wrap is reused by the resize that follows | 0.49 ms against 0.51 ms. **The same** |
| Nested columns, 16 deep, no cache | 16 text wraps and 120 questions, growing with the square of the depth |
| The same with a cached answer per object | 1 wrap, 29 questions |

#1196's own prototype, on DaySong's main screen, cost about 5%.

**Measured on real screens** (as in section C):

- **v1's first frame after a resize is wrong on 10 of 26 gallery pages.** A
  widget in it moves or changes size on the next refresh.
- **With `HeightFor` it is right on all 26**, misplaced objects going from 1977
  to 0. It took text, five layouts (stack, padded, border, `VBox`, `HBox`),
  `Card` and `Accordion`.
- **One widget that doesn't answer spoils everything inside it.** Before `Card`
  answered, 9 pages were still wrong, and every misplaced object traced to a
  `Card` or an `Accordion`. That is the case against option B, where answering
  is optional.
- **Without kept answers it costs 3% to 9% on DaySong's resize** (three long
  runs) and 10% on the median gallery page, alone.
- DaySong's main screen has no wrong first frame to fix.
- An app that renders without a window works around this on v1: it lays the whole
  tree out again until two pictures match (**read**).

So C carries two conditions: **text must reuse the wrap it answered with, and
answers are kept per object** until its content, theme or scale changes. They
are kept on the T1 node, which is why layout depends on the tree.

**On `v2` the gain is smaller than the prototype's below** (**measured**, #2178):
DaySong's resize is 6% faster than v1, and keeping answers made the median gallery page
2.7% slower to resize, not faster. It pays for a short scroller and for one change in a
large tree. #2198 (a width for a height) then measured 4% faster than v1.

**Kept answers: built and measured** (tag `v2heights`). An object's node keeps
its last two answers. A change drops those of the object and of all above it.

- **They pay.** DaySong's resize is 9% faster than without them, in both runs.
  One resize works out 361 heights, against 963 without them. The worst gallery page went from 46% slower than v1 to 7%.
- **They are right.** With a self-check on, every kept answer was counted again:
  656,000 on the gallery, 184,000 in the test suites and 16,000 on DaySong, none
  wrong. All 26 gallery pages keep their right first frame. The suites fail the
  same tests with and without them.
- **They need R2's split between paint and layout.** At first a resize dropped
  answers 1005 times, nearly all for a colour, a scroll bar's shadow or a
  rectangle's new size, and half the questions found nothing. A repaint now
  drops nothing, which leaves 244.
- **A widget that doesn't say its height depends on its width is still a
  hazard.** `ChipGroup` wraps its chips and doesn't say so. With the contract
  taken at its word, it, and the cards and containers around it, kept a wrong
  height (164 where 76 was right). So the rule built is: **when an object that
  can't answer by width gets another width, the answers above it go.** It is then
  a frame late, as in v1, and not wrong for good. That costs 60 of the 361.
- Not converted yet, so they fall under that rule: 11 of Bellui's 16 public
  layouts, `ChipGroup`, and player's own layouts.

**What would flip it:** more than 5% on a real DaySong or player screen in the
prototype (**not the case**: 13% to 15% faster, section C), or a layout that needs the reverse question (width for a height).
The aspect-ratio stack (#993) is the one to try first.

**The reverse question, tried and adopted** (2026-12-28, `layout/reverse_probe_test.go` on
`probe/v2-reverse-question`; a row that asks a child how wide it would like to be
at the row's height). **Decided** (owner, 2026-12-28): build it in v2, as images
sized by their height are expected in v2 apps. `HeightForWidth` stays as it is.

- **One real screen needs it** (**read**). DaySong's cover row on a short screen
  gives its square cover 206 by hand, worked out from the row's lowest height. In
  a rebuilt row, 780 wide, the cover stays 160 at every height, where 180 to 260
  would fit in rows 220 to 300 high. The gallery has no such row, and Player has
  its own ratio box.
- **Taking the width first breaks the answers** (**measured**). Beside a wrapped
  text, 338 of 540 rows then gave the text less height than it needs, though the
  row had the height `HeightForWidth` said.
- **Taking it only while every other child still fits the height breaks none**
  (**measured**, 0 of 540), and gives DaySong's row its 180 to 260.
- So it can be added beside `HeightForWidth`, which doesn't change: an optional
  interface that rows ask and containers pass on. One that doesn't pass it on
  leaves the object at its smallest width, as today, and no height is wrong.
- **Building it showed two things the probe missed** (**measured**). The height
  alone lets a square squeeze a shortened title to "…", as cut text is no taller
  when narrower; the row now protects the text's one line, and each `MinSize`.
  And a picture that is replaced changes no `MinSize`, so the frame's pass has to
  compare the width it would like too.
- **Not built:** grids, `RowWrapLayout` and vertical boxes don't ask.

## R. Redraw

### R1. Who asks for it

| | Option | Notes |
|---|---|---|
| A | **The app calls `Refresh()`** (today) | with the fields gone, every change goes through a method that knows it changed something, so the call says nothing new |
| **B** | **Setters mark the widget; the renderer reads its state once, before the next frame** | `Refresh()` stays for custom widgets, meaning "my state changed" |
| C | **Observable state**: a renderer subscribes to what it reads | precise, but a second programming model beside `data/binding` |

**Decided: B** (owner, 2026-12-26).

- **The reason is correctness, not speed.** **Measured** on single widgets: `Label.SetText` and
  `Button.SetText` cost 1–2 µs each, in a run of 100, with today's immediate
  refresh. That is 0.1–0.2 ms for the handler. That alone would not justify the change.
- **Where it does save:** a widget refreshed several times before a frame
  (section C). 100 `Add` calls on a `VBox` take 3.3 ms, because each
  lays out everything added so far, and a visible `List.Refresh` is 30 µs.
- **What B needs:** `SetText` then `MinSize` in one handler must see the new
  text. So a question brings the widget up to date first, as in T2.
- **Player calls a `Refresh()` about 558 times, gallery 30** (**measured**, by
  method name, so a few may not be Bellui's).
  They keep working and become unnecessary.
- **What would flip it:** widgets whose renderers can't be made to read
  everything at refresh time without a rewrite.

### R2. What a setter marks

**Measured:** kept heights need this split (L1).

**Decided: two marks** (owner, 2026-12-27). **Paint** (a colour) or **layout** (a
text), chosen by the setter. A widget that doesn't say gets layout, the safe
one: it is slower and never wrong.

A third mark, **structure** (a child), was proposed before the tree existed and
is not taken: the tree sees a widget's children change by itself (#2155). That it
makes the mark unnecessary is **inferred**.

**The risk** is a setter marked paint that does change a size, which leaves the
widget at its old one. So debug builds should measure again after a paint mark
and report a difference.

**What would flip it:** a widget whose children change in a way the tree
misses.

### R3. As built (#2162, PR #2192)

- **The tree sees children change with either mark** (**measured**, a test that
  swaps a widget's children with each one). So the third mark is not needed.
- **Five changes redraw a widget once, and 100 `Add` calls lay a box out once**
  (**measured**; 100 times before).
- **A question costs the update it needs and no walk.** `Size`, `Position` and
  `Visible` also bring up to date what holds the object, because that decides them.
- **Nothing waits inside an update.** A renderer reads what it refreshed right
  after. A widget on no canvas is refreshed at once, as no frame would do it.
- **The drivers settle the tree before they look at the dirty flag.** Later, each
  change draws two frames (**measured** on the real glfw driver, and in the mobile
  driver's test).
- **What the change can break: code that counted on one refresh for each call.**
  Three places in Bellui did. In an app it would be a flag set around `Refresh()`,
  or a public field read right after it that the refresh corrects. How much of
  that Player and DaySong have was **not measured**.
- **The debug check measures again only if the size was asked for since the last
  layout mark**, under the same theme, direction and size. A `Repaint` outside
  that is not checked.
- **Five of Bellui's widgets copy state when their renderer is made**
  (**measured**: a scan of 151 `CreateRenderer` methods for candidates, then each
  exported field tried or read): `AuthButton`, `Interactive`, `Slider`, `RichText`
  and `Label`, seven fields. None needs a rewrite, so R1's flip condition is not met.

## D. Threading

The [threading record](2118-threading-protocol.md) lists the options. Three things have changed since it was written.

1. **The fields go**, so its main point against methods that hop to main by
   themselves (P2), that fields stay unguarded, no longer holds for Bellui's own
   widgets. It still holds for custom ones.
2. **T2 and R1 make a question do work** on the tree. That has to happen on one
   goroutine at a time.
3. **The owner's model, state in the widget and renderers pulling it at frame
   time, was not listed.** Option R1-B is that model with one owner goroutine.
   The other form guards each widget with a lock, so any goroutine may set it.

**Measured, the lock form** (embedded driver, `-race`, a widget with two related
values, set 50 µs apart, 300 times): no data race, every getter saw its own
write, and refreshes were merged (301 for 600 calls). But **299 of 301
refreshes saw one value updated and not the other**. The gap was chosen to show
this; the rate means nothing, that it happens does. A lock per widget protects
a value, not a change made of several.

**Decided: the threading record's P1, with renderers pulling state** (owner, 2026-12-26).

- One owner, the event loop. Not a window and not a canvas (#2129).
- Other goroutines use `bellui.Do`, which also makes several changes appear
  together. The local apps already work this way: 114 `bellui.Do` calls against 9
  `DoAndWait` in player (**measured** in the threading record).
- Under the race detector or a debug tag, a widget method called from the wrong
  goroutine fails loudly and names the call.
- Before the loop starts, the goroutine building the UI is the owner. All
  drivers do this since #2128.

**This differs from the decision on #2118** (option A: every mutator and getter
hops by itself). That was made for v1, where nothing has landed: the work is
uncommitted because it hung two driver suites. **v1 does not get it** (owner,
2026-12-26).

**What would flip it:** wanting a forgotten `Do` to be slow and not wrong. P2
gives that, at 2.5–6 ms per call on macOS 27 (section C).

## What an accessor looks like

Every setter has one shape, which is why these were decided
before any field is converted:

```go
func (l *Label) SetText(s string) {
	l.own()              // debug and race builds: fails off the owner goroutine
	if l.text == s {
		return
	}
	l.text = s
	l.Changed(core.Layout) // marks; draws nothing now
}

func (l *Label) Text() string { l.own(); return l.text }
```

As built, the check is `own.Check()` and the mark `stateChanged(tree.Layout)`. `canvas` types and `Container` need the same
treatment: #2126 counts 397 fields in `widget/` and `container/`, and `canvas/`
exports about 160 more (**measured**, AST count).

**Callbacks: decided** (owner, 2026-12-26). Both forms, from the first v2:

```go
save.SetOnTapped(f)               // one handler; another call replaces it
stop := save.AddTappedListener(g) // any number; stop removes this one
```

Proposed with it: the handler runs first, then the listeners in the order they
were added, and Bellui's own code uses neither (`Bind` keeps its private hook).
Built so, and each callback also has a getter, `OnTapped()`.

**Construction: decided** (owner, 2026-12-26). A constructor takes what a widget
can't do without, setters the rest, and one helper keeps it a single expression:

```go
func With[T core.CanvasObject](o T, set func(T)) T { set(o); return o }

bellui.With(widget.NewButton("Load", load), func(b *widget.Button) {
	b.SetImportance(widget.HighImportance)
	b.SetIcon(theme.DownloadIcon())
})
```

Not chosen:

- **Setters that return the widget, to chain them.** With a widget that embeds
  `Button`, `add(b.SetText("Load"))` compiles and adds the inner `Button`, and
  `b.Hide().SetText("Load")` doesn't compile, since `Hide` is the base type's
  (**measured**, a toy program). `With` keeps the outer type.
- **A builder type per widget**, or **options in the constructor**: every setting
  exists twice.

**What would flip it:** most widgets in gallery, player and daysong setting four
or more options as they are made. That was not counted.

## W. Several canvases on one web page (#2129)

**It works, with one GPU device and one frame loop.** The prototype gives each
`<canvas>` of the page a window of its own. A page with two canvases, a text
field above them and one between them was driven in headless Chrome
with real mouse, wheel, key and input-method events (`hack/v2web`,
branch `probe/v2-prototype`).

**Measured**, all rules on:

| Check | Result |
|---|---|
| Typing, a password and a composed word | reach the focused canvas only |
| Clicks, the wheel, pop-ups, a new window | land on the canvas they belong to |
| Tab and Shift+Tab | page field, first canvas, page field, second canvas, on to the page, and the same way back |
| A resized element | its canvas follows, the other doesn't |
| Closing one canvas | the other works on |
| Asking a widget just added for its canvas | right at once; **v1's rules answer "none"** |

| Two canvases, both animating | Frames per second, each | GPU devices |
|---|---|---|
| One shared frame, one shared device | 60 | 1 |
| One shared frame, a device each | 60 | 2 |
| v1's pacing, a wait per canvas | **the page freezes** | 1 |
| v1's pacing with the freeze taken out | 29 | 1 |

With one canvas animating, the other paints nothing.

What it took, and v2 has to keep:

- **One animation frame for all canvases.** v1's frame callback blocks the page's
  only thread as soon as two frames are asked for and one is used.
- **Input is listened for on each canvas.** glfw-js listens on the whole document
  and cancels what it hears, so the page's own fields and scrolling would stop
  working. It needs this change; the prototype carries a patched copy.
- **Tab is decided inside the browser's key event**, from the focus order as it is
  then. If the app is busy, a second quick Tab is judged on the old focus
  (**inferred**).
- **The hidden text inputs stay shared**, and belong to the canvas that has the
  keyboard.

**The use case** (owner, 2026-12-26): a standard HTML page composed of several
Bellui wasm widgets. So a canvas often holds one small widget, among the page's
own text.

**Decided** (owner, 2026-12-26):

- **The foreground follows the page.** Today the app is told that it left when a
  page field takes the focus, with the page still in view (**measured**).
- **A canvas can hold its own theme**, as the root of its tree (T4). Today an
  override colours the widgets and not the canvas background (**measured**).
- **The wheel passes to the page** when nothing in the canvas uses it.
- **A pop-up that doesn't fit its canvas gets a temporary canvas of its own**,
  as large as the pop-up, over the page and removed when it closes. A dialog
  gets one as large as the page in view. This replaces "cut off at the canvas
  edge", agreed before a `Select` in a 40-pixel canvas was seen to show one
  choice only (**measured**).

**Measured** on a page of 20 one-widget canvases, 220 by 40 pixels: one GPU
device, five of them animating at 60 frames per second each, the other 15
painting nothing, 48 MB of wasm memory (39 MB with one). So many canvases are
affordable. The app is 49 MB, 14 MB gzipped, and one copy serves the page.

**Pop-ups outside their canvas: built and it works.** The pop-up stays in its
opener's tree, with its focus and keyboard. Only its painting and the pointer go
through the temporary element, which sits in the browser's top layer. Two rules
make that enough: a canvas's interactive area is the page in view, in the
canvas's coordinates, and a dialog centres and dims that area.

**Measured** in headless Chrome with real input, at 1x and 2x (`hack/v2web/pop.mjs`,
21 checks, all pass, under v1's other rules too):

| Check | Result |
|---|---|
| A menu from a 40-pixel canvas in a box that clips, over an element with a high z-index | whole, and on top |
| Picking by mouse or arrow keys, Escape | work |
| A click on the page, on a page field or on another canvas; scrolling the page | closes the menu; the click does its own work too |
| A menu at the bottom of the page | stays in view |
| A dialog | dims and covers the page, which gets no clicks; its field takes text; it follows a scroll |
| Opening one | 3 to 8 ms the first time, about 3 ms after |
| Opening twelve times | no element, GPU device or texture left behind |

What it showed besides:

- **A menu doesn't take its opener's theme**: a light `Select` opens a dark menu.
  A canvas with its own theme (above) solves that for a mounted widget. For an
  override inside a canvas, the pop-up would have to know its opener.
- **A menu moved up to stay in view covers its own field.** Opening above the
  field instead would be better; v1 does the same in a small window
  (**inferred** from the code).
- **Checks of behaviour are not enough here.** A dialog's text field took text
  while nothing of it was drawn, and every check passed. The clip mask was
  stamped at the canvas's size and not the pop-up's. The script now reads pixels.
- Toasts, drawers, sheets and submenus were not tried in the prototype, as they place
  themselves by the canvas's size. On `v2` sheets, drawers, toasts and snackbars use
  the page in view (#2175).

It needs the browser's `popover`, and a WebGPU device shared by both canvases.
Under WebGL (`-tags gl`) pop-ups are still cut off at the widget's edge (#2175).

**`Mount`: decided** (owner, 2026-12-26) **and built.** `Mount(element, widget)`
returns a handle to change the content, set the theme and unmount. The page sets
the width, the content the height (L1 answers it), and the page shows behind the
widget.

**Measured** in headless Chrome at 1x and 2x (`hack/v2web/mount.mjs`, all checks pass):

| Check | Result |
|---|---|
| A wrapped paragraph in a 400-pixel element, then a 200-pixel one | takes the height it needs each time; the page below moves |
| Changing its text | changes the height |
| The page changing the width on every frame | the button is missing in 0 of 62 frames Chrome showed (58 of 60 when hidden on purpose, as a control) |
| A button's round corners, and text | the page shows behind them |
| A `Select` with a light theme beside a dark one | opens a light menu, the other a dark one |
| An element the page hides at first | sized when it is shown |
| Mounting later, unmounting all, mounting again, the same widget twice | work; the app goes on with nothing mounted |
| 30 mounts and unmounts | no canvas left, one GPU device, no wasm memory growth |

What it showed besides:

- **An object can look its theme up before it is placed.** A menu is measured
  before it is on its canvas, so it kept the app's background under the canvas's
  text colour. The tree now refreshes an object that joins a canvas where the
  theme is another than it was told. That is a rule for all of v2, not only the web.
- **Transparent means the page's background decides whether text can be read.**
  The app's dark theme drew pale text, close to invisible on a light page (**seen**).

**So a mounted widget starts light or dark as the page is: decided** (owner,
2026-12-26) **and built.** It uses the app's theme, in the variant the browser
works out for that element, and `SetTheme` overrides it. **Measured**, live, at 1x and 2x:

| The page | The widget |
|---|---|
| declares nothing | light, even when the reader's system is dark, as the browser does for the page itself |
| turns `dark` later | dark |
| takes both, `light dark` | follows the reader's system |
| puts a class with `color-scheme: dark` on an element around it | dark, and light again without it |

**Its limit:** a page with a dark background that doesn't declare `color-scheme`
gets dark text on it. Such a page has to declare it, or the app calls `SetTheme`.

Testing it found a v1 bug, #2149: a web page froze when the system switched
between light and dark.

**An element the page removes without unmounting** was open here. Decided (owner,
2026-12-28) and built in two steps: what it draws with is freed while it is out of the
page (#2180), and the widget is usually unmounted once nothing holds the element any
more (#2182). "Usually", because Go may keep the app's reference to the element:
29 of 40 were unmounted in a test (**measured**). `Unmount` is the sure way.

**Not covered:** Safari, Firefox, a phone and screen readers. Fingers were tried in
Chrome only (#2172). A lost GPU device is drawn again since #2183, tried by destroying
it from a script and not by a real driver reset.

## What v2 leaves alone

The painters, the accessibility model, the MD3 widget set and the split between
widget and renderer. No declarative API: Player is that. `x/` modules port, and
aren't redesigned.

## Order of work

1. **Prototype**, on a branch that is thrown away (**done**).
2. **Decide** T1, L1, R1 and D from what it shows (**done**, 2026-12-26).
3. **Move the module** (#2127), then the core contracts, then widgets by group
   (**done** for the main module).
4. **Port the `x/` modules, then gallery, then player and daysong** (**under way**).
   A v1 widget can't go in a v2 window (**measured** with a toy module, #2127),
   so player can't start before all five `x/` modules it imports.

### What the prototype had to show

| Check | Fails if |
|---|---|
| Each bug in the table above, as a test | any needs a special case |
| DaySong's real main screen, layout time (**passes**, 13% to 15% faster, C) | more than 5% slower than v1 |
| A static screen | it allocates per frame, or walks everything |
| One of player's custom widgets, ported (**passes**, below) | it is rewritten and not adjusted |
| Two web canvases (**passes**, with pop-ups, `Mount` and a theme per canvas, W) | focus, pop-ups or theme land on the wrong one |
| A question right after a change (T2, R1) | it costs a full walk |

### A Player widget, ported

The widget was picked for being hard: it wraps text, moves that text between two
parents, and changed its own state while the tree was being read.

- **It was adjusted, not rewritten** (**measured**): 72 lines out and 49 in, of 395.
  The drawing, press and accessibility code didn't change. What went were
  workarounds for a public callback field that could change unseen.
- **It works both ways.** Its tests, and Player's for it in interpreted and
  compiled apps, pass with all rules on and with none.
- **Not ported, it still passes its tests, and is wrong** (**measured** on the real
  driver): once its children change, it and its text are on no canvas, for good.
  And it gives one height for every width: 49 at 120 wide, where the text needs 114.
- **So three rules for widget authors**, and the first should be checked in debug
  builds, since breaking it is silent:
  1. A renderer's `Objects()` only reads. Children change in `Refresh`.
  2. A widget whose height depends on its width answers `HeightForWidth`.
  3. A callback is set through a method.
- **A question to `HeightForWidth` has to bring the widget up to date first**, as
  `MinSize` does. The port did it by hand; `BaseWidget` should.
- The time for five setters and the update was the same, within noise (33–76 µs).

## Not measured yet

As of 2026-12-28, but for the web lines, which are of 2026-12-30.

- `MinSize` kept the same way. Containers asking it take 28% of DaySong's resize
  now (**measured**, profile), so it is the next thing to try there.
- More of player's custom widgets: one of about 20 is ported.
- Two canvases in Safari or Firefox, or on a phone (W).
- The one-parent rule while a live app moves content around.
- How many renderers in `x/` copy state at creation. In the main module five
  widgets do (R3).
- Anything here on a phone. In a browser, only W: no layout or redraw timings.
