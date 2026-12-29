# Moving an app from Bellui v1 to v2

This page grows with each change on the `v2` branch that breaks something
([#2164](https://github.com/belluikit/bellui/issues/2164)). It covers what is
merged so far. A widget that isn't listed under "Fields are methods now" still
has its fields.

## Import paths

The module is `github.com/belluikit/bellui/v2`. A v1 widget can't go in a v2
window, so every `x/` module an app uses has to move with it.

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

Done so far: `Button`, `Label`, `Container`, and `Hidden` on every widget and
canvas shape. In a renderer, `r.mark.Hidden = !on` becomes `r.mark.Show()` or
`r.mark.Hide()`, which do nothing when nothing changes. A widget's constructor
can call `Hide()` before `ExtendBaseWidget`.

- **No `Refresh()` after a setter.** It draws the widget before the next frame.
  Setting the value it has already does nothing.
- **The compiler misses a read without its `()` where any type is accepted.**
  `assert.Equal(t, "Save", button.Text)` and `fmt.Println(button.Text)` still
  build, and get the method and not the text. Look for them by hand, also in
  files behind a build tag.
- **Call setters on the main goroutine.** From another one, wrap them in
  `bellui.Do`. `Button.SetText`, `Button.SetIcon` and `Label.SetText` used to
  switch by themselves and don't any more. A build with `-race` or
  `-tags debug` panics on a call from the wrong goroutine and names it.
- **A part of a value is not changed in place.** `TextStyle()` returns a copy.
  To change one part and keep the rest, change the copy and set it:

  ```go
  style := label.TextStyle()
  style.Bold = true
  label.SetTextStyle(style)
  ```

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

## A widget that embeds one of Bellui's

`Text`, `Style` and the others are methods of the embedded widget now, so a
method or field of the same name on your widget hides them. Rename yours if both
are needed.

## Containers

`Container.Objects` is a method that returns a copy. `Add`, `Remove` and
`SetObjects` change the children, and `bellui.NewContainer(layout, objects...)`
replaces the struct literal.

| v1 | v2 |
|---|---|
| `box.Layout = layout.NewVBoxLayout()` then `box.Refresh()` | `box.SetLayout(layout.NewVBoxLayout())` |
| `box.Layout.(*myLayout)` | `box.Layout().(*myLayout)` |
| `box.ClipToBounds = true` | `box.SetClipToBounds(true)` |
| `box.ClipCornerRadius = 8` | `box.SetClipCornerRadius(8)` |
| `box.Hidden` | `!box.Visible()` |

After a change inside a layout, such as a field of `*myLayout`, call
`box.Refresh()`. Setting the same layout again does nothing.
