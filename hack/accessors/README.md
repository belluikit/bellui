# accessors

Turns the exported fields of widgets into methods, across the whole module, and
finds what such a change left behind (#2126). It is a module of its own, so that
the toolkit doesn't depend on `golang.org/x/tools`.

Build it, then run it from the top of the checkout. Each run loads the module once
for each platform and set of tags it is built with, which takes about a minute.
`-j` says how many it loads at a time.

`-only 'tags=ci;tags=mobile,ci'` loads just the configurations with those names, for
a quicker first conversion. A run without it has to follow, and report no places.

```bash
(cd hack/accessors && go build -o /tmp/accessors .)
```

## Look for what is left

```bash
/tmp/accessors
```

With no `-types` it looks for accessors that were not called, for every type. A
field read that a merge brought in, such as `assert.Equal(t, "Go", b.Text)`, still
compiles where any type is accepted. So **run it after each rebase on `v2`**, and
with `-write` to have it add the `()`.

## Convert types

First the struct literals, in a run of their own, while the fields still exist:

```bash
/tmp/accessors -types Slider,Switch -literals -write \
  -ctors 'Slider=NewSlider(Min,Max);Switch=NewSwitch(OnChanged)' \
  -silent Slider.Value,Switch.On
```

Then the rest, with the same `-types` and `-silent`:

```bash
/tmp/accessors -types Slider,Switch -silent Slider.Value,Switch.On -write
```

- Outside the package of the types, a read `x.Text` becomes `x.Text()` and a write
  `x.SetText(v)`. For the fields in `-silent` it becomes `x.SetTextSilently(v)`: a
  write to a field never reported a change, so the setter that doesn't takes its
  place.
- Inside it, `x.Text` becomes `x.text`, in the declaration too, and struct tags go.
- The accessors themselves are written by hand, and so is a method that now has the
  name of a field.

## What it prints

- `BY HAND`: what it left alone, such as `x.Value += 1` or the address of a field.
- `NOT LOADED`: files that use the package and that no configuration builds, such as
  those that need a C compiler for Linux. Look through these yourself.
- On standard error, the errors of each configuration. Those for another system
  have some, as its cgo packages don't build here. The types of the rest are known
  all the same.

Run `gofumpt` and `goimports` afterwards.
