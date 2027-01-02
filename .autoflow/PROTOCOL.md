# What a session in bellui has to meet

Appended to every unattended fix session. `CONTRIBUTING.md`, "Contributing
code", is the contract for checks and style. This is the part a session gets
wrong when nobody is watching.

## Nothing here needs a person or a device

No phone, tablet, simulator, second machine or person is available, and the
display may be asleep. A change that can only be shown to work on a device,
in a real window or by looking at the screen is not finished by a unit test
that passes. Park it with `needs-decision`, and say what would have to be
checked and where.

A test that opens a real glfw window goes in a file built with `!ci`. CI
builds the package with `-tags ci`, where `createWindow` does not exist.

## The checks, before every push

Run them in every module you changed. `x/charts`, `x/dag`, `x/editor`,
`x/mmedia`, `x/tables` and `cmd/bellui` are separate Go modules: `cd` into
them.

- Tests: `make test-pkg PKG=./<pkg>/` for each package you changed and for
  those that import it, or `make test-x X=<name>` for an `x/` module.
- Formatting: `go run mvdan.cc/gofumpt@latest -l <dirs>` and
  `go run golang.org/x/tools/cmd/goimports@latest -l <dirs>` print nothing.
  The binaries installed on this machine are older than CI's.
- `go vet ./...`, and `go vet -tags gl ./...` if you touched rendering code.
- `go run honnef.co/go/tools/cmd/staticcheck@latest ./...`, with `-tags gl`
  as well for rendering code.
- `go run github.com/fzipp/gocyclo/cmd/gocyclo@latest -over 30 -ignore 'internal/oksvg|internal/rasterx|internal/render|^x/' .`
- A file behind build tags is checked under each of its tag sets. For example,
  vet and staticcheck a `mobile` file with `-tags mobile,ci` too.
- `go run ./hack/changelog check`.

Do not run `make tools`, and do not install anything else: that changes the
machine.

## Golden images

A test run leaves tracked images alone: tests write what they draw into
`t.TempDir()` or an ignored file, and a failed comparison into the ignored
`testdata/failed`. Tracked images change only when a run is asked to regenerate
them (`UPDATE_TESTDATA=1`, or a test's own switch such as
`BELLUI_COLORSYNC_REGEN=1`). Commit a changed image only when the change is
about that image, and say why in the PR.

## Changelog

A change users would notice adds one file to `changelog.d/`, named
`<issue>.<category>.md` (see `changelog.d/README.md`). A change to tests,
CI or internal tooling adds none.

## Stop rather than guess

An issue that lists options and says nothing was chosen is waiting for the
owner. Park it. So is a new public API, a change to a data format, and
anything that would amend `docs/design/` or `docs/notes/`.

## Say what you ran

Each check, and what it printed. Failures word for word. If a check could not
run, say so and why.
