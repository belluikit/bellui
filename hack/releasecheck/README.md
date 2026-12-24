# Release check

A guided manual validation of a release on desktop, Android, iOS and the web.
It builds the [gallery](https://github.com/belluikit/gallery) from this checkout,
plus a small companion app (`app/`) for the behaviours the gallery does not show:
locale switching, right-to-left scopes and windows, theme overrides, theme padding, menus,
touch and keys, disabled widgets and containers, the navigation drawer, swipes
that start on nested widgets, and wrapping and long-pressed text.

```sh
go run ./hack/releasecheck setup -platform desktop -run   # build everything the checks open
go run ./hack/releasecheck run -platform desktop          # answer each check; writes a report
go run ./hack/releasecheck list > checklist.md            # the whole checklist, to read or print
```

Platforms: `desktop`, `android`, `ios`, `web`. `-area` narrows a run or list to
some of `smoke, widgets, touch, i18n, rtl, a11y, charts, tables, dag, media, cli,
edge`.
Checks marked SPECIAL are edge cases or the release's riskiest changes.

`run` appends every verdict to the report as it is given (a fail or a blocked
check asks what was seen), prints how to resume after `q`, and exits 1 if any
check failed. `setup -run` runs only the build steps it can; packaging and
installing on a phone, and starting the apps, are printed for you to run.

## Comparing captures with the last release

```sh
go run ./hack/releasecheck compare               # both apps, against the last tag
go run ./hack/releasecheck compare -app gallery  # leaves the mouse alone
```

It builds the companion app and the gallery twice, against the last release and
against this checkout, runs the same scripted walk on both, and lists the
captures that differ, each with a before, after and difference picture. The
gallery walk captures every page, scrolled to the bottom, in light, dark, dense
and right-to-left. The report also lists failed assertions, and every desktop
check still left to a person. The checkouts are not changed: the builds are
copies in the output directory, and the gallery is its `origin/main`
(`-gallery-ref` picks another commit).

This checkout's walk runs twice. A capture that differs between those two runs
is listed as unsteady and not compared. There is no tolerance, because one would
hide a small real change. Instead:

- Each capture waits until the window has stopped changing (`settle/`).
- What never stops, such as a spinner or an animated image, is painted grey,
  and the rest of that capture is compared. The report says how much.
- The gallery's random data has a fixed seed, and the companion app and the
  gallery's Pickers page a fixed clock.
- The gallery's Audio Player page is not opened: it plays a clip aloud.

Limits: it shows what changed since that release, not what was already wrong.
The captures come from the window's own painter, so a fault between the painter
and the screen does not show. Keep the window uncovered while it runs. It exits
1 when an assertion fails on this checkout, and 0 when captures changed, since
a release changes some on purpose: a person says which.

## The macOS probe

On a Mac, the companion app can walk the checks a script can drive by itself:

```sh
go run ./hack/releasecheck/app -probe /tmp/rc-probe   # writes report.md and captures, exits 1 on a failure
```

It posts clicks, drags and keys to the window through AppKit, so they take the
path real input does: GLFW, then the driver's hit test, focus manager and
gestures. A first step clicks an enabled button and stops the run unless the
tap arrives, so a check that expects nothing to happen cannot pass because
input never arrived. It asserts what it can read back (status lines, chip
states, focus, positions, stroke widths in pixels) for WG-01–03, WG-05,
WG-07, WG-09, RTL-04, RTL-07, SM-07–09, TK-06, TK-13, I18N-01/03/04 and ED-05, and saves
real-painter captures, listed as LOOK in the report, for a person to judge.

The driver reads a click's position from the system cursor, so **the probe
moves the mouse pointer while it runs: leave the mouse alone until it quits**
(about a minute). It needs no Accessibility permission. It does not cover the
gallery, a screen reader, sound, the OS appearance switch or dragging the
window by hand; those checks stay with `run`.

## The embedded driver

`make release-embedded` runs the driver for devices with no windowing system,
with a screen in memory (`embedded/`). It taps, types and closes windows through
the driver's own event queue, needs no display, and takes a few seconds.
No check covers a build for a device: that needs the device's own Go toolchain.

## Keeping the checks current

The checks live in `checks.go`. For each release, add what its changes need and
drop what no longer applies. The reports take the version from the newest
section of `CHANGELOG.md`. Once that version is tagged, a later checkout is
named after it with its commit, such as `v1.19.0+1a2b3c4d`.
