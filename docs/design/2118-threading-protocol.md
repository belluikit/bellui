# #2118 — Threading protocol: who owns widget state, and how others reach it (design record)

Status: **P1 decided for v2 (owner, 2026-12-26), and built on branch `v2`.** One
goroutine, the event loop, owns every widget. Other goroutines use `bellui.Do`.
Renderers read state once per frame, and a build with `-race` or `-tags debug` panics
on a call from the wrong goroutine (#2163, PR #2187). Before the loop starts, the
goroutine that builds the UI is the owner (#2128). **v1 stays as it is**: its widget
methods are for the main goroutine only, and #2118's plan to make them all hop was
dropped (owner, 2026-12-26).

What the decision rests on besides this record is in section D of
[v2-foundation.md](v2-foundation.md).

**The rest is the comparison as it was written on 2026-12-26, before the decision.**
It describes v1. "Today" means that date. Every claim is marked **measured** (with how)
or **inferred**.

## What the user would get

One rule for touching widgets from a goroutine, the same on every driver, and
no hangs when an app builds its UI before the event loop starts. Today there
are three rules, and which one applies depends on the widget and the method.

## How Bellui works today

- **Main goroutine only, reached with `bellui.Do` / `bellui.DoAndWait`.** This
  is the rule CLAUDE.md states, and it is the Fyne 2.6 model Bellui inherited.
  A call from the wrong goroutine logs "should have been called in
  bellui.Do[AndWait]" (`internal/async.EnsureMain`), except under the
  `migrated_belluido` tag, which turns the checks off. The main test legs
  (`platform_tests.yml`) set that tag. Only `local_glfw_suite.yml` runs the
  glfw driver tests with the checks on (#646).
- **Some methods move to main by themselves.** Of the 341 exported mutators on
  widget types in `widget/` and `container/`, 39 wrap their body in `onMain`
  (`bellui.RunOnMain`), `Label.SetText` among them. 22 take a lock instead, and
  280 do neither (**measured**: an AST inventory on main at 549a7a66, #2118).
  The README calls this "goroutine-safe widget APIs".
- **Some widgets lock instead.** `TreeView` guards its maps with `tv.mu`, and
  `canvas` objects guard position and size with `propMu` (ROADMAP §1).
- **"Main" means a goroutine ID registered by the driver**, and each driver
  registers it at a different moment. Embedded registers it inside `Run()`
  (`internal/driver/embedded/driver.go:181`). Mobile registers it when the loop
  starts (`internal/driver/mobile/driver.go:426`), and runs a waiting call
  inline before then if the caller is main.

### What went wrong (measured, #2118)

Wrapping every mutator and getter in `onMain`, as option A of #2118 asked, made
two driver test packages hang until the 20-minute timeout. Three ways:

1. **Before the loop starts, nobody owns the state, but the hop waits for an
   owner.** An embedder's goroutine sets up the UI, a wrapped method runs
   `DoAndWait`, and the call is queued for a loop that the same goroutine will
   start only after setup returns
   (`TestNoOSDriver_PopUpRelativeBeforeFirstFrame`, via
   `PopUp.ShowAtRelativePosition`). This affects every method that hops,
   `Label.SetText` included. The tests just never called those this way.
2. **The toolkit calls its own public methods.** A button renderer reads
   `Disabled()`, and the touch handler reads `ToolTip()`. A hop meant for
   outside callers then runs inside the owner.
3. **Identity is not context.** A loop running on a goroutine that was never
   registered (`Test_driver_BusyAppTap` calls `runLoop` directly) looks like an
   outsider to itself, and waits on itself. In a real app `Run()` registers
   it (**inferred** from the code, not run on a device).

### Constraints any option must meet

- **One loop may serve many canvases.** A wasm app is to render widgets into
  several `<canvas>` elements on one page (#2129), all driven by one JS
  thread. Ownership therefore belongs to the event loop, never to a window or
  canvas, and nothing may find "the" canvas by assuming there is only one.

- **Cross-thread wakes are slow on macOS 26+.** A `Do` lands 0.35–7 ms after
  the call, and back-to-back `DoAndWait` calls from one goroutine run at about
  145 a second. Decision on #1033 (owner, 2026-11-11): accept it, and apps
  batch work instead of making many calls (`docs/notes/platform.md`, "macOS
  26+: late wakes"). **Measured** in #1033.
- **Some work has to run on the OS main thread, not just on one goroutine at a
  time.** AppKit, UIKit and CEF calls must come from the thread the driver
  keeps locked (`docs/notes/native-embedding.md`: "every CEF call must come
  from the thread that initialized it"). A lock alone does not move work to
  that thread.
- **The main-goroutine check is cheap only where `getg` has assembly.** It
  takes 2 ns there and 1.45 µs where it parses a stack trace (android/arm,
  android/386). **Measured**: `internal/thread` `BenchmarkGoroutineID` /
  `BenchmarkStackGoroutineID`, M-series Mac.
- **How consumers use it today.** Non-test code in the local checkouts calls
  `bellui.Do` 114 times in player, 79 in studio and 11 in gallery, and
  `DoAndWait` 9 times, all in player. **Measured**: `git grep -c` over each
  repo, 2026-12-26. Whether other consumers exist, and how they call Bellui, is
  not known from here.

### Decided input: exported fields are deprecated (owner, 2026-12-26, #2126)

Widget state is to be reached through methods only. That changes what the
options below can promise. Once fields are gone, every access goes through a
method, so a protocol applied at the methods covers the whole API, not half
of it. It also makes it possible to keep state in the widget and let rendering
pull it at its own pace: setters change state at once, getters read it, and
renderers read it under the widget's guard at frame time. The owner raised
that model, and it is not yet listed below as an option. The steps, getter
naming, callbacks, construction and the removal release, are open on #2126.

**Decided (owner, 2026-12-26):** in v2, the accessors and this protocol are
designed together, before any field is converted.

## The decisions

### D1. What makes code the owner of widget state

| | Option | What changes | Reverts by | Notes |
|---|---|---|---|---|
| A | **The registered main goroutine** (today) | nothing | — | hang 3 stays; hang 1 stays on every driver without mobile's pre-loop rule |
| **B** | **The main goroutine once the loop runs; before that, the setup goroutine** (the glfw and mobile rule, on every driver) | the embedded driver runs a call from its setup goroutine inline until its loop starts, and stops blocking `Do` on an unbuffered queue (#2128) | revert | fixes hang 1. glfw (`loop.go:83`) and mobile (#890) already do this. Other goroutines still wait for the loop, since running them inline would race the setup (#890). **Measured** on embedded at 84c949de: before `Run`, both `Do` and `DoAndWait` block (#2128). |
| C | **Whoever holds a UI lock.** The loop holds it while handling events and drawing; any goroutine may take it (Shirei's frame lock; Bellui's test driver already works this way with `doMutex`) | new lock, held by every driver's loop; methods take the lock instead of hopping | migration (drivers, every hop site) | removes the wake latency (no cross-thread wake, only a mutex) and hangs 1 and 3 (the lock exists before the loop and isn't tied to identity). Doesn't move work to the OS main thread, so platform calls still hop. Needs re-entrancy: a callback run under the lock that calls a method would deadlock on a plain mutex. The test driver solves this by owner goroutine ID, which brings identity back. |

### D2. How code outside the owner reaches widget state

| | Option | What changes | Reverts by | Notes |
|---|---|---|---|---|
| A | **Every exported method moves to main by itself and waits** (#2118 option A) | about 330 methods wrapped; internal callers must change (D3) | revert | the friendliest API. Every call from a goroutine pays a cross-thread wake: about 7 ms on macOS 26, so 100 setters in a loop take about 0.7 s (**inferred** from #1033's rate). A goroutine the owner is waiting on that calls a method deadlocks (hang 2's shape). |
| **B** | **Explicit post: the app wraps its changes in `bellui.Do` (or `DoAndWait` when it needs a result)**; methods don't hop (Shirei's `Post`) | the README claim is withdrawn. The 44 methods that hop today either keep hopping as a convenience or stop (D2-B1 / D2-B2). | revert | how the local consumers already work (204 `Do` against 9 `DoAndWait`). One call batches many changes, which #1033 already asks apps to do. Nothing hangs, because `Do` never waits. Easy to forget: a missing `Do` is a data race (D4). |
| C | **Setters post by themselves without waiting; getters are owner-only** | setters become `Do(func(){…})` | revert | no blocking and no wake per setter for the caller, but a getter after a setter on the same goroutine sees the old value, and a later `Do` may run before an earlier setter's post (**inferred**). Breaks read-your-writes, which apps assume. |

### D3. How the toolkit's own code reaches widget state

| | Option | What changes | Reverts by | Notes |
|---|---|---|---|---|
| A | **Through the public methods** (today) | nothing | — | only safe while public methods don't hop (D2-B) |
| B | **Through unexported owner-side code**: `SetText` is the boundary, `setText` the implementation, and renderers, drivers and a11y call only the latter | split every wrapped method; move every internal caller | revert, but large | required by D2-A. Hang 2 was found by tests. Others may sit in code no test reaches (**inferred**). |

### D4. How a wrong-goroutine call is caught

| | Option | What changes | Reverts by | Notes |
|---|---|---|---|---|
| A | **Log in non-migrated builds** (today) | nothing | — | only the glfw driver suite runs with the checks on (#646); the rest of CI sets `migrated_belluido`, and a log line fails nothing |
| **B** | **Check in every public widget method under the race detector or a debug tag, and fail loudly** | one check per method, compiled out of release builds | revert | cheap where it runs (2 ns with `getg`); off by default on 32-bit Android, where the check costs 1.45 µs. Turns the data race D2-B allows into a message that names the call. |
| C | **Race detector only** (Shirei) | nothing | — | catches a race only when both sides run while the detector is on |

## Bundles

The decisions interact, so three coherent combinations:

- **P1, owner plus explicit post:** D1-B, D2-B, D3-A, D4-B. The smallest
  change, and close to Shirei's model. It matches how the consumers already
  call Bellui and what #1033 asks of them. Cost: apps must use `Do`, and the
  README's "goroutine-safe" claim goes.
- **P2, self-hopping boundary:** D1-B, D2-A, D3-B, D4-B. What #2118 option A
  asked for. **Its real advantage:** code that forgets `Do` is correct but
  slow, where under P1 it is a silent data race. It also keeps read-your-writes
  on the caller's goroutine. And it contains P1: work wrapped in `Do` runs on
  main, where the methods run inline, so an app that batches pays no more than
  under P1. **Its limit:** the guarantee covers methods only. Widget types in
  `widget/` and `container/` also export 397 fields, 129 of them callbacks
  such as `OnChanged` (**measured**: AST count on main at 84c949de), against
  about 330 wrapped methods. Add the `CanvasObject` methods that can't hop
  (`Show`, `Hide`, `Move`, `Resize`, `Size`, `Position`, `Visible`, `Theme`:
  hangs 1–3 and the 32-bit Android cost) and an app's own widgets, which
  don't hop unless their author wraps them. Apps therefore still need P1's
  rule for about half of what they touch, and P2 adds a second rule beside
  it. Cost: the internal split (D3-B), a wake per call from a goroutine (7 ms
  on macOS 26), and a deadlock whenever the owner waits on a goroutine that
  calls a widget method.
- **P3, UI lock:** D1-C, D2-A (methods take the lock instead of hopping), D3-B,
  D4-B. Cost: no wake latency, but every driver's loop changes, and
  re-entrancy and the OS-thread rule need their own answers. **Inferred**
  throughout; nothing about it has been built or measured.

**Leaning: P1**, classified *changes the documented threading contract
(ADR-level), reversible by a revert, the hangs measured, the rest inferred,
live* (player, studio and gallery call Bellui from goroutines today). Evidence
for it: consumers already work this way, and #1033 already tells apps to batch
into one call. The pre-loop rule (D1-B) is the only part tested: glfw and mobile
already have it, and with it the mutators-only variant passed the mobile
driver suite. The embedded driver lacks it; that is #2128, fixed on v1.

**P1 against P2, in one line:** P2 makes a forgotten `Do` safe for methods
only; P1 with D4-B makes a forgotten `Do` loud, for methods, under the race
detector or debug tag. Fields stay unguarded under either.

**What would flip it:**
- a consumer that calls widget methods from goroutines without `Do` and relies
  on them hopping. That would make P2's convenience something already in use;
  the local consumers are counted above, others are unknown.
- D1-B failing the embedded suite once built.
- macOS losing the 7 ms wake grid (#1033's re-measure), which would make P2's
  cost per call small.

## Not measured yet

- D1-B on the embedded driver (#2128).
- How many internal call sites read or write widgets through public methods
  (D3-B's size).
- P3 at all.
- Whether consumers outside the local checkouts call widget methods from
  goroutines.
