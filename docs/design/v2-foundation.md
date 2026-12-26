# Bellui v2 — the foundation: tree, layout, redraw, threading (design proposal)

Status: **scope decided (owner, 2026-12-26); the shapes below are open, owner to
decide.** Nothing is built. Tracks #2126, #2127, #2129 and #2118. The threading
options are set out in full in the record of #2125; this one places them beside
the other three, because each limits the others.

Every claim is marked **measured** (with how), **read** (in the code or an
issue) or **inferred**. The probes are on branch `probe/v2-foundation`, not for
merge.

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
| `canvas.GLView` is removed; the GL painter stays | #2145, #1625 |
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

**Leaning: B.**

- **What B needs to be true:** an object sits under one parent at a time.
  **Measured:** a probe on every visible walk looked for an object under two
  parents. It found none in the suites of `widget`, `container`, `dialog`,
  `layout`, the embedded, mobile and common drivers, `webview`, `dev`, and
  player's `engine`, `registry` and `catalog`. A planted case was reported, so
  the probe works.
- **Where that is weak:** test trees are small. The DaySong render it also ran
  on was the empty shell of the main screen (237 objects, network blocked). The
  gallery, `x/`, and a live app moving content around were not covered.
- **B's own risk:** the node tree is updated by a walk, so between a change and
  the walk it is behind. #749 and #973 are that gap. B closes it only with rule
  T2.
- **What would flip it to C:** T2 costing too much in the prototype, or real
  apps that need the exact tree inside a handler more often than T2 allows.

### T2. What happens between a change and the next frame

Proposed rule: **a structural change marks its parent, and a question about the
tree first brings the marked part up to date.** So `AbsolutePosition` or
`Theme` right after `Add` is correct, and a handler that asks nothing pays
nothing until the frame. Cost **inferred**.

An object no canvas has taken in yet keeps its own "changed" mark. The canvas
reads it on taking it in, so a change made before the first paint cannot be
lost (#864).

### T3. Lifecycle

Proposed: two optional interfaces, called on the owner goroutine.

- **Attached / detached:** the object joined or left a canvas. An object moved
  within one canvas gets neither, so the calls are made at the end of the
  update and not as each parent changes.
- **Shown / hidden:** it came into or went out of sight, whatever the reason: an
  ancestor hidden, a tab change, a window minimised. This names visibility and
  never "stop" (owner, #1061).

A renderer lives as long as its object is attached. The one-minute expiry goes.
List rows kept for reuse stay attached to their list, which releases them
(#740).

**Open:** whether an object scrolled out of view counts as hidden (#1061 left
it open).

### T4. Theme and direction

Read through the parent chain and cached on the node, so an override is one
value on one node instead of an entry per descendant. `DirectionScope` and
`ThemeOverride` stay as API. The process-wide defaults stay as the root's.

## L. Layout

### L1. How a parent asks

| | Option | Notes |
|---|---|---|
| A | **`MinSize()` only** (today), settled by a second pass | declined to change on #1196; see below |
| B | **`MinSize()` plus optional interfaces**: `FitWidth()` (exists since 1.3) and `HeightFor(width)` | no break, but a layout or container that forgets to pass the question on breaks it for everything inside |
| **C** | **`HeightFor(width)` in the core contract**, for objects and for `Layout`, beside `MinSize()` and `FitWidth()`. The base types answer it, so a widget whose height doesn't depend on its width writes nothing | custom `Layout`s must answer it: 7 in player, 1 in gallery (**measured**, count) |
| D | **One call with constraints**, as Flutter has: `Layout(min, max) Size` | replaces `MinSize` everywhere, about 107 calls in player alone (**measured**, by method name). Can't say what an object *would like*, which is what #1195 needed |

**Leaning: C.**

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

So C carries two conditions: **text must reuse the wrap it answered with, and
answers are cached per object** until its content, theme or scale changes. The
cache belongs on the T1 node, which is why layout depends on the tree.

**What would flip it:** more than 5% on a real DaySong or player screen in the
prototype, or a layout that needs the reverse question (width for a height).
The aspect-ratio stack (#993) is the one to try first.

## R. Redraw

### R1. Who asks for it

| | Option | Notes |
|---|---|---|
| A | **The app calls `Refresh()`** (today) | with the fields gone, every change goes through a method that knows it changed something, so the call says nothing new |
| **B** | **Setters mark the widget; the renderer reads its state once, before the next frame** | `Refresh()` stays for custom widgets, meaning "my state changed" |
| C | **Observable state**: a renderer subscribes to what it reads | precise, but a second programming model beside `data/binding` |

**Leaning: B.**

- **The reason is correctness, not speed.** **Measured:** `Label.SetText` and
  `Button.SetText` cost 1–2 µs each, in a run of 100, with today's immediate
  refresh. That is 0.1–0.2 ms for the handler. That alone would not justify the change.
- **Where it does save:** 100 `Add` calls on a `VBox` take 3.3 ms, because each
  lays out everything added so far, and a visible `List.Refresh` is 30 µs.
- **What B needs:** `SetText` then `MinSize` in one handler must see the new
  text. So a question brings the widget up to date first, as in T2.
- **Player calls a `Refresh()` about 558 times, gallery 30** (**measured**, by
  method name, so a few may not be Bellui's).
  They keep working and become unnecessary.
- **What would flip it:** widgets whose renderers can't be made to read
  everything at refresh time without a rewrite.

### R2. What a setter marks

Proposed: **paint** (a colour), **layout** (a text), or **structure** (a
child), chosen by the setter. A widget that doesn't say gets layout, the safe
one.

## D. Threading

#2125 lists the options. Three things have changed since it was written.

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

**Leaning: #2125's P1, with renderers pulling state.**

- One owner, the event loop. Not a window and not a canvas (#2129).
- Other goroutines use `bellui.Do`, which also makes several changes appear
  together. The local apps already work this way: 114 `bellui.Do` calls against 9
  `DoAndWait` in player (**measured** in #2125).
- Under the race detector or a debug tag, a widget method called from the wrong
  goroutine fails loudly and names the call.
- Before the loop starts, the goroutine building the UI is the owner. All
  drivers do this since #2128.

**This differs from the decision on #2118** (option A: every mutator and getter
hops by itself). That was made for v1, where nothing has landed: the work is
uncommitted because it hung two driver suites. **Whether v1 still gets it is
open**, and separate from v2.

**What would flip it:** wanting a forgotten `Do` to be slow and not wrong. P2
gives that, at up to 7 ms per call on macOS 26 and later (#1033).

## What an accessor looks like

If the leanings hold, every setter has one shape, which is why these are decided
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

The names are placeholders. `canvas` types and `Container` need the same
treatment: #2126 counts 397 fields in `widget/` and `container/`, and `canvas/`
exports about 160 more (**measured**, AST count).

**Still open on #2126:** callbacks (a setter, or a subscription that several
listeners can share) and construction.

## What v2 leaves alone

The painters, the accessibility model, the MD3 widget set and the split between
widget and renderer. No declarative API: Player is that. `x/` modules port, and
aren't redesigned.

## Order of work

1. **Prototype**, on a branch that is thrown away: `Label`, `Button`, `Entry`,
   `VBox`, `HBox`, a sheet, `List`, and one `x/charts` chart. On the desktop,
   and in one web page with two canvases.
2. **Decide** T1, L1, R1 and D from what it shows.
3. **Move the module** (#2127), then the core contracts, then widgets by group.
4. **Port the `x/` modules player needs, then gallery, then player and daysong.**
   A v1 widget can't go in a v2 window (**measured** with a toy module, #2127),
   so player can't start before all five `x/` modules it imports.

### What the prototype must show

| Check | Fails if |
|---|---|
| Each bug in the table above, as a test | any needs a special case |
| DaySong's real main screen, layout time | more than 5% slower than v1 |
| A static screen | it allocates per frame, or walks everything |
| One of player's custom widgets, ported | it is rewritten and not adjusted |
| Two web canvases | focus, pop-ups or theme land on the wrong one |
| A question right after a change (T2, R1) | it costs a full walk |

## Not measured yet

- T2's cost, and the whole of option B on a real driver.
- The one-parent rule on the gallery, the `x/` modules and a live, signed-in
  DaySong.
- `HeightFor` inside `Entry`, `RichText` with images, and `DataGrid`.
- How many of the 225 renderers copy state at creation.
- Anything here on a phone or in a browser.
