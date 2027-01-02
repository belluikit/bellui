# internal/rasterx — vendored from github.com/srwiley/rasterx

Vendored at commit `2ab79fcdd4ef` (module version
`v0.0.0-20220730225603-2ab79fcdd4ef`, the last upstream release).

**Copyright (c) 2018, Steven R Wiley.** BSD 3-Clause — see `LICENSE`, retained
in full. Only the package import path was changed; the code is otherwise
upstream's.

## Why vendored

Upstream has been dormant since 2022-07-30. rasterx is the software painter's
2-D rasterizer (fills, strokes, dashes, caps, joins, gradients) and depends only
on `golang.org/x/image`, which bellui already requires — so vendoring adds no
modules and lets us patch it directly instead of carrying a fork repo.

Note `golang.org/x/image/vector` supplies the underlying scanline fill; rasterx
adds the stroking/dashing layer on top, which is why x/image alone is not a
drop-in replacement.

## Updating

Upstream is effectively frozen. Treat this as owned code: patch here and note
the change below.

### Local modifications
* Import path only (`github.com/srwiley/rasterx` → this package).
* Reformatted with `gofumpt`/`goimports` to match this repo's enforced house style.
* Cleared `staticcheck` (15 findings), the analyzer counterpart to the gofumpt
  pass above. All mechanical, no behaviour change:
  - `x == false` → `!x` in `dash.go`, `geomx.go`, `gradient.go`, `stroke.go`
    (S1002). Only the ten *code* occurrences; the identical phrasing inside
    doc comments ("returns with `intersects == false` if …") is prose and was
    left alone.
  - dropped a redundant trailing `return` in `stroke.go` `StrokeGap` (S1023).
  - `image.ZR` → `image.Rectangle{}` in `scan.go` and `rasterx_test.go`
    (SA1019, deprecated since Go 1.13). In the two `scan.go` comparisons the
    literal needs parentheses — `== (image.Rectangle{})` — since a bare
    composite literal in an `if` condition is ambiguous with the block brace.

  Verified by this package's tests plus its downstream consumers
  (`internal/render`, `internal/oksvg`, `internal/painter/...`, whose
  golden-image tests would catch any rasterization change).

  Still outstanding: three functions exceed the repo's cyclomatic-complexity
  limit (`readStyleAttr` 47, `addSeg` 44 in oksvg; `strokeEdge` 43 here). They
  are scoped out of the gocyclo gate pending a real refactor — tracked in #18,
  deliberately not attempted alongside a mechanical cleanup.
* `ScannerGV` rasterizes each path within its own extent (#1137). Upstream
  sized `vector.Rasterizer` to the whole image and drew every path over every
  pixel, so a 2 px dot cost as much as the page: DaySong's 22 making layers
  took 13.9 s at 720 px, 0.33 s after. The scanner now records a path's points
  and, at `Draw`, sizes the rasterizer to their pixel extent (clipped to the
  bounds) and replays them shifted to its origin — what upstream's
  commented-out lines under `Draw` described. Below 512 px the masks are
  identical to upstream's (`TestScannerGV_MatchesWholeImage`). Above it,
  `vector` switches a whole-image raster to float math while a path's small
  raster keeps fixed-point, so large images differ in anti-aliasing by
  rounding: both are equally far from a 2× supersampled render. Pixels a path
  does not reach are no longer written, so their colour no longer drifts
  through a premultiplied round trip per path.
* The tests write the images they draw into `t.TempDir()` (#450). Upstream
  saved them over files in `testdata/`, which no test compares against, so
  every test run rewrote tracked files. Those outputs, and the
  `testdata/readme.txt` that said they go there, are no longer tracked.
