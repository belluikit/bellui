// Package drive finds the widgets of a window the way a person names them, and
// uses them through the window's own input path: "the Save button", not the
// third child of a container. Tests call it, and an automation server can pass
// it on.
//
// Experimental: this is the prototype of #2226. Nothing here is settled. Tests
// can stay with package test.
package drive

import (
	"errors"
	"fmt"
	"image"
	"reflect"
	"strings"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/accessibility"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/widget"
)

// patience is how long a lookup waits for a widget to turn up, and frame how
// long it leaves a real window to draw in between.
const (
	patience = 2 * time.Second
	frame    = 40 * time.Millisecond
)

// inputWindow is a window that takes input as if a person gave it. The windows
// of the desktop driver and of package test are.
type inputWindow interface {
	InputPointer(pos geo.Position)
	InputButton(button desktop.MouseButton, down bool, mods event.KeyModifier)
	InputScroll(dx, dy float32)
	InputKey(key event.KeyName, mods event.KeyModifier)
	InputRune(r rune)
	// InputFrame brings the window up to date and reports true, or reports
	// false when the window draws its frames by itself.
	InputFrame() bool
}

// Window is a window being driven. Its methods can be called from any
// goroutine but, on a real driver, the main one, which has to draw meanwhile.
type Window struct {
	w  bellui.Window
	in inputWindow
}

// On returns w to drive it.
func On(w bellui.Window) (*Window, error) {
	in, ok := w.(inputWindow)
	if !ok {
		return nil, fmt.Errorf("drive: a %T takes no input from a program", w)
	}
	return &Window{w: w, in: in}, nil
}

// Query says which widget is meant. What is left empty matches anything.
type Query struct {
	Role  core.AccessibleRole
	Label string
	Value string

	// Under, when not nil, keeps to what is in that widget. See [Widget].
	Under core.CanvasObject
}

// Button, Field and Text are the queries used most.
func Button(label string) Query { return Query{Role: core.RoleButton, Label: label} }

// Field is an input of any kind, by its label, or by the text of its row in a
// form.
func Field(label string) Query { return Query{Role: anyInput, Label: label} }

// Text is anything that shows s.
func Text(s string) Query { return Query{Label: s} }

const anyInput core.AccessibleRole = -1

func (q Query) String() string {
	s := "widget"
	switch q.Role {
	case core.RoleNone:
	case anyInput:
		s = "field"
	default:
		s = roleName(q.Role)
	}
	if q.Label != "" {
		s += fmt.Sprintf(" %q", q.Label)
	}
	if q.Value != "" {
		s += fmt.Sprintf(" with value %q", q.Value)
	}
	return s
}

func roleName(r core.AccessibleRole) string {
	switch r {
	case core.RoleButton:
		return "button"
	case core.RoleCheckbox:
		return "checkbox"
	case core.RoleMenuItem:
		return "menu item"
	case core.RoleTab:
		return "tab"
	case core.RoleTextBox:
		return "text box"
	}
	return fmt.Sprintf("widget of role %d", r)
}

// Element is what a widget was when it was looked up.
type Element struct {
	Role   core.AccessibleRole
	Names  []string // what a query's label is compared with, the best first
	Value  string
	State  core.AccessibleState
	Bounds geo.Rectangle // on the canvas, cut to what scrolling leaves of it

	// Object is the widget, or nil for a part of one that has no object.
	Object core.CanvasObject
	input  bool
	target geo.Position // where to click it
}

// Disabled reports whether the widget was disabled.
func (e Element) Disabled() bool { return e.State.Has(core.StateDisabled) }

// TakesInput reports whether the widget did anything when used.
func (e Element) TakesInput() bool { return e.input }

// Focused reports whether the widget had the keyboard focus.
func (e Element) Focused() bool { return e.State.Has(core.StateFocused) }

// Checked reports whether the widget was ticked or on.
func (e Element) Checked() bool { return e.State.Has(core.StateChecked) }

func (q Query) matches(e Element) bool {
	switch q.Role {
	case core.RoleNone:
	case anyInput:
		if !isField(e.Role) {
			return false
		}
	default:
		if e.Role != q.Role {
			return false
		}
	}
	if q.Value != "" && e.Value != q.Value {
		return false
	}
	if q.Under != nil && (e.Object == nil || !isIn(e.Object, q.Under)) {
		return false
	}
	if q.Label == "" {
		return true
	}
	for _, n := range e.Names {
		if n == q.Label {
			return true
		}
	}
	return false
}

func isField(r core.AccessibleRole) bool {
	switch r {
	case core.RoleCheckbox, core.RoleSwitch, core.RoleTextBox, core.RoleMultiLineTextBox, core.RolePasswordField,
		core.RoleComboBox, core.RoleSearchField, core.RoleSlider, core.RoleSpinButton, core.RoleRadioGroup:
		return true
	}
	return false
}

// All returns the visible widgets q matches, in reading order. Of a window
// with a dialog or menu open that is what is in the topmost one.
func (w *Window) All(q Query) []Element {
	w.settle()
	return w.now(q)
}

// Has reports whether there is a widget q matches.
func (w *Window) Has(q Query) bool { return len(w.All(q)) > 0 }

// Get returns the one widget q matches. It waits a moment for it, and it is an
// error when there are several.
func (w *Window) Get(q Query) (Element, error) {
	for start := time.Now(); ; time.Sleep(frame) {
		found := w.All(q)
		switch {
		case len(found) == 1:
			return found[0], nil
		case len(found) > 1:
			return Element{}, fmt.Errorf("drive: %d widgets are a %s:%s", len(found), q, kinds(found))
		case time.Since(start) > patience:
			return Element{}, fmt.Errorf("drive: no %s; there is %s", q, w.offer(q))
		}
	}
}

func kinds(es []Element) (s string) {
	for _, e := range es {
		s += fmt.Sprintf(" a %T at %v", e.Object, e.Bounds.Pos)
	}
	return s
}

// offer lists what a query could have meant.
func (w *Window) offer(q Query) string {
	var names []string
	for _, e := range w.now(Query{Role: q.Role}) {
		if len(e.Names) == 0 {
			names = append(names, fmt.Sprintf("a %T without a label", e.Object))
			continue
		}
		names = append(names, fmt.Sprintf("%q", e.Names[0]))
	}
	if len(names) == 0 {
		return "nothing of that kind"
	}
	return strings.Join(names, ", ")
}

// Click clicks the widget q means in its middle.
func (w *Window) Click(q Query) error { return w.click(q, desktop.MouseButtonPrimary) }

// SecondaryClick clicks it with the other button.
func (w *Window) SecondaryClick(q Query) error { return w.click(q, desktop.MouseButtonSecondary) }

func (w *Window) click(q Query, b desktop.MouseButton) error {
	e, err := w.Get(q)
	if err != nil {
		return err
	}
	if e.Disabled() {
		return fmt.Errorf("drive: the %s is disabled", q)
	}
	if e.Bounds.Size.Width <= 0 || e.Bounds.Size.Height <= 0 {
		return fmt.Errorf("drive: the %s is scrolled out of view", q)
	}
	return w.ClickAt(e.target, b, e.owner(q))
}

// owner is the check that a click meant for e reaches it.
func (e Element) owner(q Query) func(core.Canvas, geo.Position) error {
	return func(c core.Canvas, pos geo.Position) error {
		if e.Object == nil || !e.input {
			return nil
		}
		hit, _, _, _ := driver.FindEnabledObjectAtPositionMatching(pos, takesInput, c.Overlays().List(), c.Content())
		if hit == nil || !(isIn(hit, e.Object) || isIn(e.Object, hit)) {
			return fmt.Errorf("drive: the %s is covered by a %T", q, hit)
		}
		return nil
	}
}

// ClickAt clicks a place on the canvas, once every check agrees.
func (w *Window) ClickAt(pos geo.Position, b desktop.MouseButton, checks ...func(core.Canvas, geo.Position) error) (err error) {
	bellui.DoAndWait(func() {
		for _, check := range checks {
			if err = check(w.w.Canvas(), pos); err != nil {
				return
			}
		}
		w.in.InputPointer(pos)
		w.in.InputButton(b, true, 0)
		w.in.InputButton(b, false, 0)
	})
	return err
}

// Scroll turns the wheel over the widget q means.
func (w *Window) Scroll(q Query, dx, dy float32) error {
	e, err := w.Get(q)
	if err != nil {
		return err
	}
	bellui.DoAndWait(func() {
		w.in.InputPointer(e.Bounds.Pos.AddXY(e.Bounds.Size.Width/2, e.Bounds.Size.Height/2))
		w.in.InputScroll(dx, dy)
	})
	return nil
}

// Press presses and releases a key.
func (w *Window) Press(key event.KeyName, mods event.KeyModifier) {
	bellui.DoAndWait(func() { w.in.InputKey(key, mods) })
}

// Type types s into whatever has the focus. Each key goes to what has it then,
// and it is an error when nothing does.
func (w *Window) Type(s string) (err error) {
	for i, r := range s {
		bellui.DoAndWait(func() {
			if w.w.Canvas().Focused() == nil {
				err = fmt.Errorf("drive: typing %q: nothing has the focus before letter %d", s, i)
				return
			}
			w.in.InputRune(r)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// Fill clicks the field q means and types s in place of what is in it.
func (w *Window) Fill(q Query, s string) error {
	if err := w.Click(q); err != nil {
		return err
	}
	mod := event.KeyModifierShortcutDefault
	w.Press(event.KeyA, mod)
	w.Press(event.KeyBackspace, 0)
	return w.Type(s)
}

// Picture returns the window as drawn.
func (w *Window) Picture() (image.Image, error) {
	w.settle()
	if m := w.w.Canvas().Capture(); m != nil {
		return m, nil
	}
	return nil, errors.New("drive: the window can't be drawn, it may be hidden")
}

// settle returns when the window looks the same for two frames, or after a
// while when it never does.
func (w *Window) settle() {
	var drawn bool
	bellui.DoAndWait(func() { drawn = w.in.InputFrame() })
	if drawn {
		return
	}
	last := w.now(Query{})
	for start := time.Now(); time.Since(start) < patience; {
		time.Sleep(frame)
		next := w.now(Query{})
		if reflect.DeepEqual(last, next) {
			return
		}
		last = next
	}
}

func (w *Window) now(q Query) (found []Element) {
	bellui.DoAndWait(func() {
		for _, e := range elements(w.w.Canvas()) {
			if q.matches(e) {
				found = append(found, e)
			}
		}
	})
	return found
}

func elements(c core.Canvas) (all []Element) {
	rows := map[core.CanvasObject]string{}
	var add func(n *accessibility.Node)
	add = func(n *accessibility.Node) {
		if f, ok := n.Object.(*widget.Form); ok {
			for _, item := range f.Items() {
				rows[item.Widget] = item.Text
			}
		}
		e := Element{Role: n.Role, Value: n.Value, State: n.State, Object: n.Object, Bounds: seen(n), input: len(n.Actions) > 0}
		if n.Object != nil {
			e.input = e.input || takesInput(n.Object)
			if f, ok := n.Object.(event.Focusable); ok && f == c.Focused() {
				e.State |= core.StateFocused
			}
		}
		e.target = target(e)
		e.Names = names(n, rows)
		all = append(all, e)
		for _, child := range n.Children {
			add(child)
		}
	}
	for _, n := range accessibility.CanvasNodes(c, nil) {
		add(n)
	}
	return append(all, unnamed(c, all)...)
}

// target is where a person would click e: its middle, or for a checkbox its box
// and text, as it doesn't react beside them.
func target(e Element) geo.Position {
	size := e.Bounds.Size
	if e.Role == core.RoleCheckbox && e.Object != nil {
		size.Width = min(size.Width, e.Object.MinSize().Width)
	}
	return e.Bounds.Pos.AddXY(size.Width/2, size.Height/2)
}

// unnamed returns the widgets that take input and are in none of nodes, as they
// have no accessible role. They go by the texts they draw.
func unnamed(c core.Canvas, nodes []Element) (found []Element) {
	known := map[core.CanvasObject]bool{} // and whether what it is made of is only its looks
	for _, e := range nodes {
		if e.Object != nil {
			known[e.Object] = e.Role.ChildrenPresentational() || e.Role.NonInteractiveChildrenPresentational()
		}
	}
	for _, root := range accessibility.CanvasRoots(c) {
		inside := 0 // how many such objects the walk is in
		var open []int
		driver.WalkVisibleObjectTree(root.Object, func(o core.CanvasObject, pos, clipPos geo.Position, clipSize geo.Size) bool {
			whole, isNode := known[o]
			switch t, isText := o.(*canvas.Text); {
			case isNode:
				if whole {
					inside++
				}
			case isText:
				if k := len(open); k > 0 { // it names the innermost one
					found[open[k-1]].Names = append(found[open[k-1]].Names, t.Text())
				}
			case inside == 0 && takesInput(o):
				n := &accessibility.Node{Pos: pos, Size: o.Size()}
				if clipSize != driver.NoClipBounds {
					n.HasClip, n.Clip = true, geo.Rectangle{Pos: clipPos, Size: clipSize}
				}
				e := Element{Object: o, Bounds: seen(n), input: true}
				e.target = target(e)
				open = append(open, len(found))
				found = append(found, e)
			}
			return false
		}, func(o core.CanvasObject, _ geo.Position, _ core.CanvasObject) {
			if known[o] {
				inside--
			}
			if k := len(open); k > 0 && found[open[k-1]].Object == o {
				open = open[:k-1]
			}
		})
	}
	return found
}

// names are what a person may call n: its row in a form, its label, its
// description, or for a row of a list, what stands in it.
func names(n *accessibility.Node, rows map[core.CanvasObject]string) (names []string) {
	add := func(s string) {
		if s != "" {
			names = append(names, s)
		}
	}
	if n.Object != nil {
		add(rows[n.Object])
	}
	add(n.Label)
	add(n.Description)
	switch n.Role {
	case core.RoleListItem, core.RoleTreeItem, core.RoleTableCell:
		if n.Label == "" {
			var in []string
			for _, c := range accessibility.Flatten(n.Children) {
				if c.Label != "" {
					in = append(in, c.Label)
				}
			}
			add(strings.Join(in, " "))
		}
	}
	return names
}

// seen is what of n is not scrolled away.
func seen(n *accessibility.Node) geo.Rectangle {
	r := geo.Rectangle{Pos: n.Pos, Size: n.Size}
	if !n.HasClip {
		return r
	}
	x1, y1 := max(r.Pos.X, n.Clip.Pos.X), max(r.Pos.Y, n.Clip.Pos.Y)
	x2 := min(r.Pos.X+r.Size.Width, n.Clip.Pos.X+n.Clip.Size.Width)
	y2 := min(r.Pos.Y+r.Size.Height, n.Clip.Pos.Y+n.Clip.Size.Height)
	return geo.Rectangle{Pos: geo.NewPos(x1, y1), Size: geo.NewSize(max(0, x2-x1), max(0, y2-y1))}
}

func takesInput(o core.CanvasObject) bool {
	switch o.(type) {
	case event.Tappable, event.SecondaryTappable, event.DoubleTappable, event.Focusable, desktop.Mouseable:
		return true
	}
	return false
}

func isIn(o, outer core.CanvasObject) (in bool) {
	driver.WalkCompleteObjectTree(outer, func(x core.CanvasObject, _, _ geo.Position, _ geo.Size) bool {
		in = in || x == o
		return in
	}, nil)
	return in
}

// Widget returns the visible widget of Go type T. It is for a test that needs
// what a person can't name, such as a canvas of its own kind. Unlike a Query it
// looks beneath a dialog too.
func Widget[T core.CanvasObject](w *Window) (found T, err error) {
	w.settle()
	n := 0
	bellui.DoAndWait(func() {
		c := w.w.Canvas()
		for _, root := range append([]core.CanvasObject{c.Content()}, c.Overlays().List()...) {
			driver.WalkVisibleObjectTree(root, func(o core.CanvasObject, _, _ geo.Position, _ geo.Size) bool {
				if v, ok := o.(T); ok {
					found = v
					n++
				}
				return false
			}, nil)
		}
	})
	if n != 1 {
		return found, fmt.Errorf("drive: %d visible %T, want one", n, found)
	}
	return found, nil
}
