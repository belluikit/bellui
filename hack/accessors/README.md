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

For the toolkit itself. First the struct literals, in a run of their own, while the
fields still exist:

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

## Convert an app

[The guide for moving an app to v2](../../docs/MIGRATING-V2.md) says what has to change.
This does the larger part of it: in Bellui's gallery about 950 places, and the compiler
then found 35 more on 28 lines, and 7 in the tests.

Commit first. Then run this at the top of the app, **while it is still on v1**, as the
types are read from the fields. `/tmp/accessors` is the tool, built as above.

```bash
v1=github.com/belluikit/bellui
convert() { /tmp/accessors -pkg "$v1$1" -types "$2" -silent "$3" -write; }

convert "" Container
convert /widget Accordion,AuthButton,Badge,BottomAppBar,BottomSheet,Button,ButtonGroup,Card,Carousel,Check,CheckGroup,Chip,ChipGroup,CompletionPopup,ContextMenu,DateEntry,DatePicker,DateTimeEntry,DateTimePicker,Entry,FAB,FABMenu,FileIcon,FileTree,FontPicker,Form,GridWrap,Hyperlink,Icon,IconButton,Interactive,Label,List,ListEditor,LoadingIndicator,Menu,NavigationBar,NavigationDrawer,NavigationRail,NumericEntry,PopUp,ProgressBar,RadioGroup,RangeSlider,RichEntry,RichText,ScrollIndicator,SearchField,SearchSelect,SegmentedButton,Select,SelectEntry,SideSheet,Slider,Snackbar,SpinBox,SplitButton,StatusBar,StatusBarLabel,SwipeArea,Switch,Table,TableEditor,TextGrid,ThemeSelector,TimePicker,Toast,Toolbar,ToolbarAction,Tooltip,TopAppBar,Tree,TreeView,TwoStateToolbarAction,WheelPicker Carousel.CurrentItem,Check.Checked,CheckGroup.Selected,Chip.Selected,ChipGroup.Excluded,ChipGroup.Selected,DateEntry.Selected,DatePicker.Selected,DateTimeEntry.Selected,DateTimePicker.Selected,Entry.Text,FontPicker.Config,NavigationBar.Selected,NavigationDrawer.Selected,NavigationRail.Selected,RadioGroup.Selected,SearchSelect.Selected,SegmentedButton.Selected,Select.Selected,Slider.Value,SpinBox.Value,Switch.On,ThemeSelector.Selection,WheelPicker.Selected
convert /container AppTabs,Clip,DirectionScope,DocTabs,InnerWindow,MultipleWindows,Navigation,Opacity,Paned,PathClip,RepaintBoundary,Split,ThemeOverride
convert /canvas Arc,BackdropBlur,BoxShadow,Circle,Image,Line,LinearGradient,Path,Polygon,RadialGradient,Raster,Rectangle,Ripple,Scene3D,StyledText,Text,TextOnPath
convert /layout Spacer
convert /dialog ColorPickerDialog
convert /x/mmedia CaptureSelect,TransportControls
convert /webview WebView
convert /x/charts/chart Chart
convert /x/charts/component TimelineControls,TimelineState
convert /x/tables DataGrid
convert /x/tables/sparkline Sparkline
convert /x/editor BreakpointGutter,CurrentLineDecorator,DiagnosticGutter,Editor,FoldGutter,LineNumberGutter,SearchHighlightDecorator,SearchMatchSpanDecorator,StaticSpanDecorator
convert /x/dag/dagwidget AnnotationWidget,CommandStack,DAGCanvas,EdgeWidget,GroupEdgeWidget,GroupWidget,LinkEdgeWidget,NodeWidget,Palette,PortWidget,PropertiesPanel
```

Leave out the packages that the app doesn't use. **The app no longer builds after the
first of these.** The later ones work all the same.

**Then** the struct literals. For an app they come last, unlike for the toolkit itself:
they become `bellui.With(...)`, which v1 doesn't have, so a variable made with one has no
type any more, and the writes to its fields are not found. Name the constructors for the
types your app has literals of. The runs above list each as `BY HAND ... literal of`:

```bash
/tmp/accessors -pkg $v1/widget -types Button,Entry -literals -write \
  -ctors 'Button=NewButtonWithIcon(Text,Icon,OnTapped);Entry=NewEntry()' \
  -silent Entry.Text
```

Now change the import paths and `go.mod` to v2, as the guide says, run `gofumpt`, and
build. What is left is mostly:

- the lines under `BY HAND`: two fields assigned at once, `label.Text += "x"`, and a part
  of a value such as `grid.Options.ShowStatusBar = true`
- `SetObjects` and `SetWeights`, which take their values one by one: add `...` to a slice
- methods that changed their name or their arguments
- `container.Scroll`, which this doesn't convert
- the two values of a `RangeSlider`, which one method sets: `SetValuesSilently(low, high)`
- what the guide lists under "What compiles and does nothing", which no compiler finds

## What it prints

- `BY HAND`: what it left alone, such as `x.Value += 1` or the address of a field.
- `NOT LOADED`: files that use the package and that no configuration builds, such as
  those that need a C compiler for Linux. Look through these yourself.
- With `-v`, on standard error: what each configuration loaded, and its first errors.
  Errors are normal. Those for another system have some, as its cgo packages don't build
  here, and an app that is half converted has many. The types of the rest are known all
  the same.

Run `gofumpt` and `goimports` afterwards.
