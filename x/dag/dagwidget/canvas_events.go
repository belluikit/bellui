package dagwidget

import "github.com/belluikit/bellui/v2/event"

// The canvas's events. Each has a handler, which SetOn replaces, and listeners,
// which Add adds: the handler is called first, then the listeners in the order they
// were added.
//
// The SecondaryTapped events fire on a right-click or long-tap of an element, for
// example to show a context menu at ev.AbsolutePosition. The tap selects the
// element first, as a menu acts on what is under the pointer, so the matching
// Selected event comes before. With no handler the tap still selects. A secondary
// tap on empty canvas is ignored: selection and focus stay. The Menu key and
// Shift+F10 fire them for the current selection too, without a Selected event.

// OnNodeSelected returns the handler of SetOnNodeSelected.
func (c *DAGCanvas) OnNodeSelected() func(nodeID string) { return c.nodeSelected.handler }

// SetOnNodeSelected sets the handler that fires when a node becomes the selection.
func (c *DAGCanvas) SetOnNodeSelected(f func(nodeID string)) {
	c.nodeSelected.set(f, f != nil)
}

// AddNodeSelectedListener adds a function that is called after the handler of
// SetOnNodeSelected, and returns what removes it.
func (c *DAGCanvas) AddNodeSelectedListener(f func(nodeID string)) (remove func()) {
	return c.nodeSelected.add(f)
}

func (c *DAGCanvas) fireNodeSelected(id string) {
	c.nodeSelected.fire(func(f func(string)) { f(id) })
}

// OnEdgeSelected returns the handler of SetOnEdgeSelected.
func (c *DAGCanvas) OnEdgeSelected() func(edgeID string) { return c.edgeSelected.handler }

// SetOnEdgeSelected sets the handler that fires when an edge becomes the selection.
func (c *DAGCanvas) SetOnEdgeSelected(f func(edgeID string)) {
	c.edgeSelected.set(f, f != nil)
}

// AddEdgeSelectedListener adds a function that is called after the handler of
// SetOnEdgeSelected, and returns what removes it.
func (c *DAGCanvas) AddEdgeSelectedListener(f func(edgeID string)) (remove func()) {
	return c.edgeSelected.add(f)
}

func (c *DAGCanvas) fireEdgeSelected(id string) {
	c.edgeSelected.fire(func(f func(string)) { f(id) })
}

// OnGroupSelected returns the handler of SetOnGroupSelected.
func (c *DAGCanvas) OnGroupSelected() func(groupID string) { return c.groupSelected.handler }

// SetOnGroupSelected sets the handler that fires when a group becomes the
// selection.
func (c *DAGCanvas) SetOnGroupSelected(f func(groupID string)) {
	c.groupSelected.set(f, f != nil)
}

// AddGroupSelectedListener adds a function that is called after the handler of
// SetOnGroupSelected, and returns what removes it.
func (c *DAGCanvas) AddGroupSelectedListener(f func(groupID string)) (remove func()) {
	return c.groupSelected.add(f)
}

func (c *DAGCanvas) fireGroupSelected(id string) {
	c.groupSelected.fire(func(f func(string)) { f(id) })
}

// OnLinkEdgeSelected returns the handler of SetOnLinkEdgeSelected.
func (c *DAGCanvas) OnLinkEdgeSelected() func(linkEdgeID string) { return c.linkEdgeSelected.handler }

// SetOnLinkEdgeSelected sets the handler that fires when a link edge becomes the
// selection.
func (c *DAGCanvas) SetOnLinkEdgeSelected(f func(linkEdgeID string)) {
	c.linkEdgeSelected.set(f, f != nil)
}

// AddLinkEdgeSelectedListener adds a function that is called after the handler of
// SetOnLinkEdgeSelected, and returns what removes it.
func (c *DAGCanvas) AddLinkEdgeSelectedListener(f func(linkEdgeID string)) (remove func()) {
	return c.linkEdgeSelected.add(f)
}

func (c *DAGCanvas) fireLinkEdgeSelected(id string) {
	c.linkEdgeSelected.fire(func(f func(string)) { f(id) })
}

// OnAnnotationSelected returns the handler of SetOnAnnotationSelected.
func (c *DAGCanvas) OnAnnotationSelected() func(annotationID string) {
	return c.annotationSelected.handler
}

// SetOnAnnotationSelected sets the handler that fires when an annotation becomes
// the selection.
func (c *DAGCanvas) SetOnAnnotationSelected(f func(annotationID string)) {
	c.annotationSelected.set(f, f != nil)
}

// AddAnnotationSelectedListener adds a function that is called after the handler of
// SetOnAnnotationSelected, and returns what removes it.
func (c *DAGCanvas) AddAnnotationSelectedListener(f func(annotationID string)) (remove func()) {
	return c.annotationSelected.add(f)
}

func (c *DAGCanvas) fireAnnotationSelected(id string) {
	c.annotationSelected.fire(func(f func(string)) { f(id) })
}

// OnNodeActivated returns the handler of SetOnNodeActivated.
func (c *DAGCanvas) OnNodeActivated() func(nodeID string) { return c.nodeActivated.handler }

// SetOnNodeActivated sets the handler that fires on a double-tap of a node, and on
// Enter while one is selected, for example to open its source. Activation selects
// first, so OnNodeSelected fires before it.
func (c *DAGCanvas) SetOnNodeActivated(f func(nodeID string)) {
	c.nodeActivated.set(f, f != nil)
}

// AddNodeActivatedListener adds a function that is called after the handler of
// SetOnNodeActivated, and returns what removes it.
func (c *DAGCanvas) AddNodeActivatedListener(f func(nodeID string)) (remove func()) {
	return c.nodeActivated.add(f)
}

func (c *DAGCanvas) fireNodeActivated(id string) {
	c.nodeActivated.fire(func(f func(string)) { f(id) })
}

// OnGroupActivated returns the handler of SetOnGroupActivated.
func (c *DAGCanvas) OnGroupActivated() func(groupID string) { return c.groupActivated.handler }

// SetOnGroupActivated sets the handler that fires on a double-tap of a group, and
// on Enter while one is selected, for example to open its blueprint. Activation
// selects first, so OnGroupSelected fires before it.
func (c *DAGCanvas) SetOnGroupActivated(f func(groupID string)) {
	c.groupActivated.set(f, f != nil)
}

// AddGroupActivatedListener adds a function that is called after the handler of
// SetOnGroupActivated, and returns what removes it.
func (c *DAGCanvas) AddGroupActivatedListener(f func(groupID string)) (remove func()) {
	return c.groupActivated.add(f)
}

func (c *DAGCanvas) fireGroupActivated(id string) {
	c.groupActivated.fire(func(f func(string)) { f(id) })
}

// OnNodeSecondaryTapped returns the handler of SetOnNodeSecondaryTapped.
func (c *DAGCanvas) OnNodeSecondaryTapped() func(nodeID string, ev *event.PointEvent) {
	return c.nodeSecondaryTapped.handler
}

// SetOnNodeSecondaryTapped sets the handler that fires on a right-click or long-tap
// of a node, and on the Menu key while one is selected.
func (c *DAGCanvas) SetOnNodeSecondaryTapped(f func(nodeID string, ev *event.PointEvent)) {
	c.nodeSecondaryTapped.set(f, f != nil)
}

// AddNodeSecondaryTappedListener adds a function that is called after the handler
// of SetOnNodeSecondaryTapped, and returns what removes it.
func (c *DAGCanvas) AddNodeSecondaryTappedListener(f func(nodeID string, ev *event.PointEvent)) (remove func()) {
	return c.nodeSecondaryTapped.add(f)
}

func (c *DAGCanvas) fireNodeSecondaryTapped(id string, ev *event.PointEvent) {
	c.nodeSecondaryTapped.fire(func(f func(string, *event.PointEvent)) { f(id, ev) })
}

// OnEdgeSecondaryTapped returns the handler of SetOnEdgeSecondaryTapped.
func (c *DAGCanvas) OnEdgeSecondaryTapped() func(edgeID string, ev *event.PointEvent) {
	return c.edgeSecondaryTapped.handler
}

// SetOnEdgeSecondaryTapped sets the handler that fires on a right-click or long-tap
// of an edge, and on the Menu key while one is selected.
func (c *DAGCanvas) SetOnEdgeSecondaryTapped(f func(edgeID string, ev *event.PointEvent)) {
	c.edgeSecondaryTapped.set(f, f != nil)
}

// AddEdgeSecondaryTappedListener adds a function that is called after the handler
// of SetOnEdgeSecondaryTapped, and returns what removes it.
func (c *DAGCanvas) AddEdgeSecondaryTappedListener(f func(edgeID string, ev *event.PointEvent)) (remove func()) {
	return c.edgeSecondaryTapped.add(f)
}

func (c *DAGCanvas) fireEdgeSecondaryTapped(id string, ev *event.PointEvent) {
	c.edgeSecondaryTapped.fire(func(f func(string, *event.PointEvent)) { f(id, ev) })
}

// OnGroupSecondaryTapped returns the handler of SetOnGroupSecondaryTapped.
func (c *DAGCanvas) OnGroupSecondaryTapped() func(groupID string, ev *event.PointEvent) {
	return c.groupSecondaryTapped.handler
}

// SetOnGroupSecondaryTapped sets the handler that fires on a right-click or
// long-tap of a group, and on the Menu key while one is selected.
func (c *DAGCanvas) SetOnGroupSecondaryTapped(f func(groupID string, ev *event.PointEvent)) {
	c.groupSecondaryTapped.set(f, f != nil)
}

// AddGroupSecondaryTappedListener adds a function that is called after the handler
// of SetOnGroupSecondaryTapped, and returns what removes it.
func (c *DAGCanvas) AddGroupSecondaryTappedListener(f func(groupID string, ev *event.PointEvent)) (remove func()) {
	return c.groupSecondaryTapped.add(f)
}

func (c *DAGCanvas) fireGroupSecondaryTapped(id string, ev *event.PointEvent) {
	c.groupSecondaryTapped.fire(func(f func(string, *event.PointEvent)) { f(id, ev) })
}

// OnLinkEdgeSecondaryTapped returns the handler of SetOnLinkEdgeSecondaryTapped.
func (c *DAGCanvas) OnLinkEdgeSecondaryTapped() func(linkEdgeID string, ev *event.PointEvent) {
	return c.linkEdgeSecondaryTapped.handler
}

// SetOnLinkEdgeSecondaryTapped sets the handler that fires on a right-click or
// long-tap of a link edge, and on the Menu key while one is selected.
func (c *DAGCanvas) SetOnLinkEdgeSecondaryTapped(f func(linkEdgeID string, ev *event.PointEvent)) {
	c.linkEdgeSecondaryTapped.set(f, f != nil)
}

// AddLinkEdgeSecondaryTappedListener adds a function that is called after the
// handler of SetOnLinkEdgeSecondaryTapped, and returns what removes it.
func (c *DAGCanvas) AddLinkEdgeSecondaryTappedListener(f func(linkEdgeID string, ev *event.PointEvent)) (remove func()) {
	return c.linkEdgeSecondaryTapped.add(f)
}

func (c *DAGCanvas) fireLinkEdgeSecondaryTapped(id string, ev *event.PointEvent) {
	c.linkEdgeSecondaryTapped.fire(func(f func(string, *event.PointEvent)) { f(id, ev) })
}

// OnAnnotationSecondaryTapped returns the handler of
// SetOnAnnotationSecondaryTapped.
func (c *DAGCanvas) OnAnnotationSecondaryTapped() func(annotationID string, ev *event.PointEvent) {
	return c.annotationSecondaryTapped.handler
}

// SetOnAnnotationSecondaryTapped sets the handler that fires on a right-click or
// long-tap of an annotation, and on the Menu key while one is selected.
func (c *DAGCanvas) SetOnAnnotationSecondaryTapped(f func(annotationID string, ev *event.PointEvent)) {
	c.annotationSecondaryTapped.set(f, f != nil)
}

// AddAnnotationSecondaryTappedListener adds a function that is called after the
// handler of SetOnAnnotationSecondaryTapped, and returns what removes it.
func (c *DAGCanvas) AddAnnotationSecondaryTappedListener(f func(annotationID string, ev *event.PointEvent)) (remove func()) {
	return c.annotationSecondaryTapped.add(f)
}

func (c *DAGCanvas) fireAnnotationSecondaryTapped(id string, ev *event.PointEvent) {
	c.annotationSecondaryTapped.fire(func(f func(string, *event.PointEvent)) { f(id, ev) })
}

// OnSelectionCleared returns the handler of SetOnSelectionCleared.
func (c *DAGCanvas) OnSelectionCleared() func() { return c.selectionCleared.handler }

// SetOnSelectionCleared sets the handler that fires when a click on empty space or
// a deletion leaves nothing selected.
func (c *DAGCanvas) SetOnSelectionCleared(f func()) {
	c.selectionCleared.set(f, f != nil)
}

// AddSelectionClearedListener adds a function that is called after the handler of
// SetOnSelectionCleared, and returns what removes it.
func (c *DAGCanvas) AddSelectionClearedListener(f func()) (remove func()) {
	return c.selectionCleared.add(f)
}

func (c *DAGCanvas) fireSelectionCleared() {
	c.selectionCleared.fire(func(f func()) { f() })
}

// OnGraphChanged returns the handler of SetOnGraphChanged.
func (c *DAGCanvas) OnGraphChanged() func() { return c.graphChanged.handler }

// SetOnGraphChanged sets the handler that fires once after each change to the
// graph: by the user, by the canvas's Add and Remove methods, and by the command
// stack, undo and redo included.
func (c *DAGCanvas) SetOnGraphChanged(f func()) {
	c.graphChanged.set(f, f != nil)
}

// AddGraphChangedListener adds a function that is called after the handler of
// SetOnGraphChanged, and returns what removes it.
func (c *DAGCanvas) AddGraphChangedListener(f func()) (remove func()) {
	return c.graphChanged.add(f)
}

// fireGraphChanged runs once for each change: the exported Add and Remove methods
// call it themselves, and what goes through the command stack is reported by the
// stack. So commands and gestures use the unexported variants, and never call it.
func (c *DAGCanvas) fireGraphChanged() {
	c.graphChanged.fire(func(f func()) { f() })
}
