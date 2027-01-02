package widget

import (
	"slices"

	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
)

var (
	_ core.Widget      = (*ChipGroup)(nil)
	_ core.Disableable = (*ChipGroup)(nil)
)

// ChipState is the state of one option's chip in a ChipGroup (#1383).
//
// Since: 1.3
type ChipState int

const (
	// ChipStateOff is an option neither selected nor excluded.
	ChipStateOff ChipState = iota
	// ChipStateSelected is an option in the group's [ChipGroup.Selected].
	ChipStateSelected
	// ChipStateExcluded is an option in the [ChipGroup.Excluded] of a group
	// whose chips have the excluded state (Multiple and Excludable).
	ChipStateExcluded
)

// ChipGroup is a set of filter chips to pick from, one per option, as
// CheckGroup and RadioGroup are with checkboxes and radio buttons (#1348).
// Each chip is as wide as its label, and the chips wrap onto the next row
// when the row is full, 8 dp apart at the default theme's padding, as MD3
// spaces chips.
//
// With [ChipGroup.SetMultiple] any number of chips can be selected; without it
// one can, and tapping another chip moves the selection to it. Tapping a
// selected chip deselects it, unless [ChipGroup.SetRequired] is on and it is the
// last one selected. A disabled group's chips are disabled.
//
// With both SetMultiple and [ChipGroup.SetExcludable], a chip has a third state:
// each tap moves it from off to selected, to excluded, and back to off. The
// excluded options are in [ChipGroup.Excluded], apart from [ChipGroup.Selected].
// An option is never in both. The excluded look is BellUI's own, as MD3 has no excluded
// filter chip: a leading cross, an error-coloured outline and the label
// struck through. A screen reader hears "Rock, excluded" (#1383).
//
// The group is one stop for Tab. Left, Right, Home and End move the focus between the
// chips, Up and Down to the nearest chip of the row above or below, and Space does what
// a tap does.
//
// [ChipGroup.SetAlignment] places each row of chips at the start, the center or
// the end of the group's width.
//
// Since: 1.3
type ChipGroup struct {
	DisableableWidget
	options    []string // no option twice
	selected   []string
	excluded   []string // none of selected
	multiple   bool
	required   bool
	excludable bool
	alignment  bellui.TextAlign

	onChanged             func([]string)
	changedListeners      listen.List[func([]string)]
	onStateChanged        func(option string, state ChipState)
	stateChangedListeners listen.List[func(option string, state ChipState)]

	chips []*Chip
	row   focusRow[*Chip]
}

// NewChipGroup creates a chip group with the options, picking one at a
// time unless multiple is set.
//
// Since: 1.3
func NewChipGroup(options []string, multiple bool, changed func([]string)) *ChipGroup {
	g := &ChipGroup{options: removeDuplicates(options), multiple: multiple, onChanged: changed}
	g.row.Shown = func() []*Chip { return g.chips }
	g.ExtendBaseWidget(g)
	return g
}

// Selected is the selected options, in the order they were selected. It is a
// copy.
//
// Since: 2.0
func (g *ChipGroup) Selected() []string {
	own.Check()
	return slices.Clone(g.selected)
}

// SetSelected selects these options and deselects the others, and reports it as a
// tap does. One that was excluded no longer is. [ChipGroup.SetSelectedSilently]
// doesn't report.
//
// Since: 1.3
func (g *ChipGroup) SetSelected(options []string) {
	g.change(options, without(g.excluded, options), true)
}

// SetSelectedSilently is SetSelected without a report: no handler or listener is
// called.
//
// Since: 1.3
func (g *ChipGroup) SetSelectedSilently(options []string) {
	g.change(options, without(g.excluded, options), false)
}

// Excluded is the excluded options, in the order they were excluded. It is a
// copy. They show as excluded only with both [ChipGroup.SetMultiple] and
// [ChipGroup.SetExcludable].
//
// Since: 2.0
func (g *ChipGroup) Excluded() []string {
	own.Check()
	return slices.Clone(g.excluded)
}

// SetExcluded excludes these options and no others, and reports it as a tap does.
// One that was selected no longer is. [ChipGroup.SetExcludedSilently] doesn't
// report.
//
// Since: 1.3
func (g *ChipGroup) SetExcluded(options []string) {
	g.change(without(g.selected, options), options, true)
}

// SetExcludedSilently is SetExcluded without a report: no handler or listener is
// called.
//
// Since: 1.3
func (g *ChipGroup) SetExcludedSilently(options []string) {
	g.change(without(g.selected, options), options, false)
}

// Options is the options, one chip for each. It is a copy.
//
// Since: 2.0
func (g *ChipGroup) Options() []string {
	own.Check()
	return slices.Clone(g.options)
}

// SetOptions sets the options, one chip for each. One that is there twice counts
// once. It leaves [ChipGroup.Selected] and [ChipGroup.Excluded] alone.
//
// Since: 2.0
func (g *ChipGroup) SetOptions(options []string) {
	own.Check()
	options = removeDuplicates(options)
	if slices.Equal(g.options, options) {
		return
	}
	g.options = options
	g.stateChanged(tree.Layout)
}

// Multiple is whether the user can select more than one option.
//
// Since: 2.0
func (g *ChipGroup) Multiple() bool {
	own.Check()
	return g.multiple
}

// SetMultiple lets the user select more than one option, or only one. It leaves
// [ChipGroup.Selected] alone.
//
// Since: 2.0
func (g *ChipGroup) SetMultiple(multiple bool) {
	own.Check()
	if g.multiple == multiple {
		return
	}
	g.multiple = multiple
	g.stateChanged(tree.Layout)
}

// Required is whether the user can't deselect the last option that is selected.
//
// Since: 2.0
func (g *ChipGroup) Required() bool {
	own.Check()
	return g.required
}

// SetRequired keeps the user from deselecting the last option that is selected.
// It selects none itself.
//
// Since: 2.0
func (g *ChipGroup) SetRequired(required bool) {
	own.Check()
	if g.required == required {
		return
	}
	g.required = required
}

// Excludable is whether a tap on a selected chip excludes its option.
//
// Since: 2.0
func (g *ChipGroup) Excludable() bool {
	own.Check()
	return g.excludable
}

// SetExcludable gives the chips the excluded state, which a tap on a selected
// chip reaches. It does nothing without [ChipGroup.SetMultiple].
//
// Since: 2.0
func (g *ChipGroup) SetExcludable(excludable bool) {
	own.Check()
	if g.excludable == excludable {
		return
	}
	g.excludable = excludable
	g.stateChanged(tree.Layout)
}

// Alignment is where each row of chips sits in the width of the group.
//
// Since: 2.0
func (g *ChipGroup) Alignment() bellui.TextAlign {
	own.Check()
	return g.alignment
}

// SetAlignment places each row of chips at the start of the group's width, as at
// first, in its center or at its end (#1371). Start and end follow the layout
// direction, so right-to-left the rows start at the right edge.
//
// Since: 2.0
func (g *ChipGroup) SetAlignment(alignment bellui.TextAlign) {
	own.Check()
	if g.alignment == alignment {
		return
	}
	g.alignment = alignment
	g.stateChanged(tree.Paint)
}

// OnChanged is the handler [ChipGroup.SetOnChanged] set, or nil.
//
// Since: 2.0
func (g *ChipGroup) OnChanged() func([]string) {
	own.Check()
	return g.onChanged
}

// SetOnChanged sets the one function to call with the selected options, in the
// order they were selected, when they change, in place of the one it had. It
// belongs to whoever makes the widget; other code uses
// [ChipGroup.AddChangedListener].
//
// Since: 2.0
func (g *ChipGroup) SetOnChanged(changed func([]string)) {
	own.Check()
	g.onChanged = changed
}

// AddChangedListener adds a function to call with the selected options, in the
// order they were selected, when they change, after the handler and the listeners
// added before. The function it returns removes it.
//
// Since: 2.0
func (g *ChipGroup) AddChangedListener(changed func([]string)) (remove func()) {
	own.Check()
	return g.changedListeners.Add(changed)
}

// OnStateChanged is the handler [ChipGroup.SetOnStateChanged] set, or nil.
//
// Since: 2.0
func (g *ChipGroup) OnStateChanged() func(option string, state ChipState) {
	own.Check()
	return g.onStateChanged
}

// SetOnStateChanged sets the one function to call with an option and its new
// state, for each option whose state changes, in place of the one it had. It
// belongs to whoever makes the widget; other code uses
// [ChipGroup.AddStateChangedListener]. A tap changes one option, or two when the
// selection moves. They come in the order of [ChipGroup.Options], after the
// handler of [ChipGroup.SetOnChanged] and its listeners.
//
// [ChipGroup.Selected] and [ChipGroup.Excluded] are both up to date by then. To
// refuse a change, put them back with [ChipGroup.SetSelectedSilently] and
// [ChipGroup.SetExcludedSilently].
//
// Since: 2.0
func (g *ChipGroup) SetOnStateChanged(stateChanged func(option string, state ChipState)) {
	own.Check()
	g.onStateChanged = stateChanged
}

// AddStateChangedListener adds a function to call with an option and its new
// state, for each option whose state changes, after the handler and the listeners
// added before. The function it returns removes it.
//
// Since: 2.0
func (g *ChipGroup) AddStateChangedListener(stateChanged func(option string, state ChipState)) (remove func()) {
	own.Check()
	return g.stateChangedListeners.Add(stateChanged)
}

// State returns the option's state: excluded only in a group whose chips
// have the excluded state, as that is the only place it is drawn.
//
// Since: 1.3
func (g *ChipGroup) State(option string) ChipState {
	switch {
	case slices.Contains(g.selected, option):
		return ChipStateSelected
	case g.excludes() && slices.Contains(g.excluded, option):
		return ChipStateExcluded
	}
	return ChipStateOff
}

// change sets both lists and draws the chips, and with report tells the handlers
// and listeners: of the selection, when that changed, and of each option whose
// state did. The states are compared once, before anything is called, so a function
// that puts the lists back does not cause more calls.
func (g *ChipGroup) change(sel, exc []string, report bool) {
	own.Check()
	selChanged := !slices.Equal(sel, g.selected)
	if !selChanged && slices.Equal(exc, g.excluded) {
		return
	}
	before := g.states()
	g.selected, g.excluded = slices.Clone(sel), slices.Clone(exc)
	after := g.states()
	g.stateChanged(tree.Layout)
	if !report {
		return
	}
	if selChanged {
		if g.onChanged != nil {
			g.onChanged(slices.Clone(sel))
		}
		g.changedListeners.Each(func(changed func([]string)) { changed(slices.Clone(sel)) })
	}
	for i, opt := range slices.Clone(g.options) {
		if i >= len(after) || before[i] == after[i] {
			continue
		}
		if g.onStateChanged != nil {
			g.onStateChanged(opt, after[i])
		}
		g.stateChangedListeners.Each(func(changed func(string, ChipState)) { changed(opt, after[i]) })
	}
}

// states returns each option's state, in the order of Options.
func (g *ChipGroup) states() []ChipState {
	out := make([]ChipState, len(g.options))
	for i, opt := range g.options {
		out[i] = g.State(opt)
	}
	return out
}

// without is list less the options.
func without(list, options []string) []string {
	return slices.DeleteFunc(slices.Clone(list), func(o string) bool { return slices.Contains(options, o) })
}

// excludes reports whether the group's chips have the excluded state.
func (g *ChipGroup) excludes() bool { return g.multiple && g.excludable }

// MinSize is the widest chip's width and the height the rows take.
func (g *ChipGroup) MinSize() geo.Size {
	g.ExtendBaseWidget(g)
	return g.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (g *ChipGroup) HeightForWidth(width float32) float32 {
	g.ExtendBaseWidget(g)
	return g.BaseWidget.HeightForWidth(width)
}

// CreateRenderer links the group to its renderer.
func (g *ChipGroup) CreateRenderer() core.WidgetRenderer {
	g.ExtendBaseWidget(g)
	gap := 2 * theme.Padding()
	r := &chipGroupRenderer{group: g, layout: layout.NewRowWrapLayoutWithCustomPadding(gap, gap)}
	r.BaseRenderer = widget.NewBaseRenderer(nil)
	r.sync()
	return r
}

// chipTapped applies a tap on c to the selection.
func (g *ChipGroup) chipTapped(c *Chip) {
	if g.Disabled() {
		return
	}
	if g.excludes() {
		g.cycle(c.text)
		return
	}
	opt := c.text
	sel := slices.Clone(g.selected)
	if i := slices.Index(sel, opt); i >= 0 {
		if g.required && len(sel) == 1 {
			return
		}
		sel = slices.Delete(sel, i, i+1)
	} else if g.multiple {
		sel = append(sel, opt)
	} else {
		sel = []string{opt}
	}
	g.SetSelected(sel)
}

// passFocus moves the keyboard focus from a chip whose option is gone to the last one
// left. The chip would keep it, and Space would select the option that is gone.
func (g *ChipGroup) passFocus(from *Chip) {
	c := bellui.CurrentApp().Driver().CanvasForObject(g.super())
	if c == nil || c.Focused() != event.Focusable(from) {
		return
	}
	if len(g.chips) == 0 {
		c.Unfocus()
		return
	}
	c.Focus(g.chips[len(g.chips)-1])
}

// cycle moves opt one state on, off → selected → excluded → off, and reports it
// once both lists are updated. A Required group's last selected chip stays
// selected.
func (g *ChipGroup) cycle(opt string) {
	sel, exc := g.selected, g.excluded
	switch {
	case slices.Contains(exc, opt):
		exc = slices.DeleteFunc(slices.Clone(exc), func(o string) bool { return o == opt })
	case slices.Contains(sel, opt):
		if g.required && len(sel) == 1 {
			return
		}
		sel = slices.DeleteFunc(slices.Clone(sel), func(o string) bool { return o == opt })
		exc = append(slices.Clone(exc), opt)
	default:
		sel = append(slices.Clone(sel), opt)
	}
	g.change(sel, exc, true)
}

type chipGroupRenderer struct {
	widget.BaseRenderer
	group  *ChipGroup
	layout core.Layout
}

func (r *chipGroupRenderer) Layout(size geo.Size) {
	objects := r.Objects()
	r.layout.Layout(objects, size)
	alignRows(objects, size.Width, r.group.alignment)
}

// alignRows moves each row the row-wrap layout made, the chips that share a
// y, so that it sits at the start, center or end of width. It measures each
// row's span instead of assuming the layout started it at x = 0, so it
// holds whichever edge the layout packed the row against.
func alignRows(objects []core.CanvasObject, width float32, align bellui.TextAlign) {
	start := 0
	for start < len(objects) {
		if !objects[start].Visible() {
			start++
			continue
		}
		y := objects[start].Position().Y
		minX, maxX := width, float32(0)
		end := start
		for ; end < len(objects); end++ {
			o := objects[end]
			if !o.Visible() {
				continue
			}
			if o.Position().Y != y {
				break
			}
			minX = geo.Min(minX, o.Position().X)
			maxX = geo.Max(maxX, o.Position().X+o.Size().Width)
		}
		var dx float32
		switch lang.ResolveAlign(align) {
		case bellui.TextAlignCenter:
			dx = (width-(maxX-minX))/2 - minX
		case bellui.TextAlignTrailing:
			dx = width - maxX
		default:
			dx = -minX
		}
		if dx != 0 {
			for _, o := range objects[start:end] {
				if o.Visible() {
					o.Move(o.Position().AddXY(dx, 0))
				}
			}
		}
		start = end
	}
}

func (r *chipGroupRenderer) MinSize() geo.Size {
	return r.layout.MinSize(r.Objects())
}

func (r *chipGroupRenderer) HeightForWidth(width float32) float32 {
	return r.layout.HeightForWidth(r.Objects(), width)
}

func (r *chipGroupRenderer) Refresh() {
	r.sync()
	if size := r.group.Size(); !size.IsZero() {
		r.Layout(size) // the chips' widths may have changed
	}
	canvas.Refresh(r.group.super())
}

// sync makes the chips match the options, the selection, the exclusion and
// the disabled state.
func (r *chipGroupRenderer) sync() {
	g := r.group
	chips := g.chips
	for len(chips) < len(g.options) {
		c := &Chip{style: ChipStyleFilter, row: &g.row}
		c.tapHook = func() { g.chipTapped(c) }
		c.ExtendBaseWidget(c)
		chips = append(chips, c)
	}
	gone := chips[len(g.options):]
	chips = chips[:len(g.options)]
	g.chips = chips
	for _, c := range gone {
		g.passFocus(c)
	}

	objects := make([]core.CanvasObject, len(chips))
	for i, c := range chips {
		c.text = g.options[i]
		c.selected = slices.Contains(g.selected, c.text)
		c.excluded = g.excludes() && slices.Contains(g.excluded, c.text)
		c.oneOf = !g.multiple
		switch {
		case g.Disabled() && !c.Disabled():
			c.Disable() // also drops a press or hover under way
		case !g.Disabled() && c.Disabled():
			c.Enable()
		}
		c.Refresh()
		objects[i] = c
	}
	r.SetObjects(objects)
}
