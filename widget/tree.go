package widget

import (
	"fmt"

	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/data/binding"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

// TreeNodeID represents the unique id of a tree node.
type TreeNodeID = string

const (
	// allTreeNodesID represents all tree nodes when refreshing requested nodes
	allTreeNodesID     TreeNodeID = "_ALLNODES"
	onlyNewTreeNodesID TreeNodeID = "_ONLYNEWNODES"
)

// Declare conformity with interfaces
var (
	_ event.Focusable  = (*Tree)(nil)
	_ core.Accessible  = (*Tree)(nil)
	_ core.Widget      = (*Tree)(nil)
	_ core.Disableable = (*Tree)(nil)
)

// Tree widget displays hierarchical data.
// Each node of the tree must be identified by a Unique TreeNodeID.
//
// A disabled Tree takes no input: a tap selects no node and opens no branch,
// the wheel and a touch drag do not scroll it, keys do nothing and Tab skips
// it. The selected node and the expand icons show in the disabled colours. The
// objects CreateNode returns are the app's and are left as they are. Select,
// OpenBranch and the other calls from code still work.
//
// Since: 1.0
type Tree struct {
	DisableableWidget
	root           TreeNodeID
	hideSeparators bool

	childUIDs  func(uid TreeNodeID) []TreeNodeID
	isBranch   func(uid TreeNodeID) bool
	createNode func(branch bool) core.CanvasObject
	updateNode func(uid TreeNodeID, branch bool, node core.CanvasObject)

	onBranchClosed        func(uid TreeNodeID)
	branchClosedListeners listen.List[func(uid TreeNodeID)]
	onBranchOpened        func(uid TreeNodeID)
	branchOpenedListeners listen.List[func(uid TreeNodeID)]
	onSelected            func(uid TreeNodeID)
	selectedListeners     listen.List[func(uid TreeNodeID)]
	onUnselected          func(uid TreeNodeID)
	unselectedListeners   listen.List[func(uid TreeNodeID)]
	// branchClosedHook and branchOpenedHook are what a FileTree does then,
	// before the handlers.
	branchClosedHook, branchOpenedHook func(uid TreeNodeID)

	branchMinSize  geo.Size
	currentFocus   TreeNodeID
	focused        bool
	leafMinSize    geo.Size
	offset         geo.Position
	open           map[TreeNodeID]bool
	scroller       *widget.Scroll
	selected       []TreeNodeID
	flatNodes      []TreeNodeID // cached visible-order list for keyboard navigation
	flatNodesDirty bool         // true when flatNodes needs rebuild
}

// AccessibleRole returns [core.RoleTree].
func (t *Tree) AccessibleRole() core.AccessibleRole { return core.RoleTree }

// AccessibleLabel returns an empty string; trees have no intrinsic label.
func (t *Tree) AccessibleLabel() string { return "" }

// NewTree returns a new performant tree widget defined by the passed functions.
// childUIDs returns the child TreeNodeIDs of the given node.
// isBranch returns true if the given node is a branch, false if it is a leaf.
// create returns a new template object that can be cached.
// update is used to apply data at specified data location to the passed template CanvasObject.
//
// Since: 1.0
func NewTree(childUIDs func(TreeNodeID) []TreeNodeID, isBranch func(TreeNodeID) bool, create func(bool) core.CanvasObject, update func(TreeNodeID, bool, core.CanvasObject)) *Tree {
	t := &Tree{childUIDs: childUIDs, isBranch: isBranch, createNode: create, updateNode: update}
	t.ExtendBaseWidget(t)
	return t
}

// NewTreeWithData creates a new tree widget that will display the contents of the provided data.
//
// Since: 1.0
func NewTreeWithData(data binding.DataTree, createItem func(bool) core.CanvasObject, updateItem func(binding.DataItem, bool, core.CanvasObject)) *Tree {
	t := NewTree(
		data.ChildIDs,
		func(id TreeNodeID) bool {
			children := data.ChildIDs(id)
			return len(children) > 0
		},
		createItem,
		func(i TreeNodeID, branch bool, o core.CanvasObject) {
			item, err := data.GetItem(i)
			if err != nil {
				bellui.LogError(fmt.Sprintf("Error getting data item %s", i), err)
				return
			}
			updateItem(item, branch, o)
		},
	)

	data.AddListener(binding.NewDataListener(t.Refresh))
	return t
}

// NewTreeWithStrings creates a new tree with the given string map.
// Data must contain a mapping for the root, which defaults to empty string ("").
//
// Since: 1.0
func NewTreeWithStrings(data map[string][]string) (t *Tree) {
	t = &Tree{
		childUIDs: func(uid string) (c []string) {
			c = data[uid]
			return c
		},
		isBranch: func(uid string) (b bool) {
			_, b = data[uid]
			return b
		},
		createNode: func(branch bool) core.CanvasObject {
			return NewLabel("Template Object")
		},
		updateNode: func(uid string, branch bool, node core.CanvasObject) {
			node.(*Label).SetText(uid)
		},
	}
	t.ExtendBaseWidget(t)
	return t
}

// Root is the node at the top of the tree, an empty id at first.
//
// Since: 2.0
func (t *Tree) Root() TreeNodeID {
	own.Check()
	return t.root
}

// SetRoot sets the node at the top of the tree. One with an empty id is not shown
// itself, only what is in it.
//
// Since: 2.0
func (t *Tree) SetRoot(root TreeNodeID) {
	own.Check()
	if t.root == root {
		return
	}
	t.root = root
	t.flatNodesDirty = true
	t.stateChanged(tree.Layout)
}

// ChildUIDs is the function that lists the nodes in a branch, or nil.
//
// Since: 2.0
func (t *Tree) ChildUIDs() func(uid TreeNodeID) []TreeNodeID {
	own.Check()
	return t.childUIDs
}

// SetChildUIDs sets the function that lists the nodes in a branch, in the order
// to show them. Call Refresh when it would answer something else than before.
//
// Since: 2.0
func (t *Tree) SetChildUIDs(children func(uid TreeNodeID) []TreeNodeID) {
	own.Check()
	if t.childUIDs == nil && children == nil {
		return
	}
	t.childUIDs = children
	t.flatNodesDirty = true
	t.stateChanged(tree.Layout)
}

// IsBranch is the function that says whether a node is a branch, or nil. For the
// answer, call it: t.IsBranch()(uid).
//
// Since: 2.0
func (t *Tree) IsBranch() func(uid TreeNodeID) bool {
	own.Check()
	return t.isBranch
}

// SetIsBranch sets the function that says whether a node is a branch, which can
// have nodes in it, or a leaf. Call Refresh when it would answer something else
// than before.
//
// Since: 2.0
func (t *Tree) SetIsBranch(isBranch func(uid TreeNodeID) bool) {
	own.Check()
	if t.isBranch == nil && isBranch == nil {
		return
	}
	t.isBranch = isBranch
	t.flatNodesDirty = true
	t.stateChanged(tree.Layout)
}

// CreateNode is the function that makes the object a node is shown with, or nil.
//
// Since: 2.0
func (t *Tree) CreateNode() func(branch bool) core.CanvasObject {
	own.Check()
	return t.createNode
}

// SetCreateNode sets the function that makes the object a branch or a leaf is
// shown with. The Tree makes only as many as it shows, and uses them again for
// other nodes. Setting it lets go of those made before. When UpdateNode has to
// change with it, set both one after the other: the new objects are made for the
// next frame.
//
// Since: 2.0
func (t *Tree) SetCreateNode(create func(branch bool) core.CanvasObject) {
	own.Check()
	if t.createNode == nil && create == nil {
		return
	}
	t.createNode = create
	t.dropNodes()
	t.stateChanged(tree.Layout)
}

// UpdateNode is the function that fills in an object of CreateNode, or nil.
//
// Since: 2.0
func (t *Tree) UpdateNode() func(uid TreeNodeID, branch bool, node core.CanvasObject) {
	own.Check()
	return t.updateNode
}

// SetUpdateNode sets the function that fills in an object of CreateNode for the
// node it is to show.
//
// Since: 2.0
func (t *Tree) SetUpdateNode(update func(uid TreeNodeID, branch bool, node core.CanvasObject)) {
	own.Check()
	if t.updateNode == nil && update == nil {
		return
	}
	t.updateNode = update
	t.stateChanged(tree.Paint)
}

// HideSeparators is whether there are no lines between the nodes.
//
// Since: 2.0
func (t *Tree) HideSeparators() bool {
	own.Check()
	return t.hideSeparators
}

// SetHideSeparators hides the lines between the nodes, or shows them, as they are
// at first.
//
// Since: 2.0
func (t *Tree) SetHideSeparators(hide bool) {
	own.Check()
	if t.hideSeparators == hide {
		return
	}
	t.hideSeparators = hide
	t.stateChanged(tree.Paint)
}

// OnBranchOpened is the handler [Tree.SetOnBranchOpened] set, or nil.
//
// Since: 2.0
func (t *Tree) OnBranchOpened() func(uid TreeNodeID) {
	own.Check()
	return t.onBranchOpened
}

// SetOnBranchOpened sets the one function to call with a branch that was opened,
// in place of the one it had. It belongs to whoever makes the widget; other code
// uses [Tree.AddBranchOpenedListener].
//
// Since: 2.0
func (t *Tree) SetOnBranchOpened(branchOpened func(uid TreeNodeID)) {
	own.Check()
	t.onBranchOpened = branchOpened
}

// AddBranchOpenedListener adds a function to call with a branch that was opened,
// after the handler and the listeners added before. The function it returns
// removes it.
//
// Since: 2.0
func (t *Tree) AddBranchOpenedListener(branchOpened func(uid TreeNodeID)) (remove func()) {
	own.Check()
	return t.branchOpenedListeners.Add(branchOpened)
}

// OnBranchClosed is the handler [Tree.SetOnBranchClosed] set, or nil.
//
// Since: 2.0
func (t *Tree) OnBranchClosed() func(uid TreeNodeID) {
	own.Check()
	return t.onBranchClosed
}

// SetOnBranchClosed sets the one function to call with a branch that was closed,
// in place of the one it had. It belongs to whoever makes the widget; other code
// uses [Tree.AddBranchClosedListener].
//
// Since: 2.0
func (t *Tree) SetOnBranchClosed(branchClosed func(uid TreeNodeID)) {
	own.Check()
	t.onBranchClosed = branchClosed
}

// AddBranchClosedListener adds a function to call with a branch that was closed,
// after the handler and the listeners added before. The function it returns
// removes it.
//
// Since: 2.0
func (t *Tree) AddBranchClosedListener(branchClosed func(uid TreeNodeID)) (remove func()) {
	own.Check()
	return t.branchClosedListeners.Add(branchClosed)
}

// OnSelected is the handler [Tree.SetOnSelected] set, or nil.
//
// Since: 2.0
func (t *Tree) OnSelected() func(uid TreeNodeID) {
	own.Check()
	return t.onSelected
}

// SetOnSelected sets the one function to call with a node that was selected, in
// place of the one it had. It belongs to whoever makes the widget; other code
// uses [Tree.AddSelectedListener].
//
// Since: 2.0
func (t *Tree) SetOnSelected(selected func(uid TreeNodeID)) {
	own.Check()
	t.onSelected = selected
}

// AddSelectedListener adds a function to call with a node that was selected,
// after the handler and the listeners added before. The function it returns
// removes it.
//
// Since: 2.0
func (t *Tree) AddSelectedListener(selected func(uid TreeNodeID)) (remove func()) {
	own.Check()
	return t.selectedListeners.Add(selected)
}

// OnUnselected is the handler [Tree.SetOnUnselected] set, or nil.
//
// Since: 2.0
func (t *Tree) OnUnselected() func(uid TreeNodeID) {
	own.Check()
	return t.onUnselected
}

// SetOnUnselected sets the one function to call with a node that was unselected,
// in place of the one it had. It belongs to whoever makes the widget; other code
// uses [Tree.AddUnselectedListener].
//
// Since: 2.0
func (t *Tree) SetOnUnselected(unselected func(uid TreeNodeID)) {
	own.Check()
	t.onUnselected = unselected
}

// AddUnselectedListener adds a function to call with a node that was unselected,
// after the handler and the listeners added before. The function it returns
// removes it.
//
// Since: 2.0
func (t *Tree) AddUnselectedListener(unselected func(uid TreeNodeID)) (remove func()) {
	own.Check()
	return t.unselectedListeners.Add(unselected)
}

// fireBranchOpened tells the handler and then the listeners.
func (t *Tree) fireBranchOpened(uid TreeNodeID) {
	if t.branchOpenedHook != nil {
		t.branchOpenedHook(uid)
	}
	if f := t.onBranchOpened; f != nil {
		f(uid)
	}
	t.branchOpenedListeners.Each(func(branchOpened func(uid TreeNodeID)) { branchOpened(uid) })
}

// fireBranchClosed tells the handler and then the listeners.
func (t *Tree) fireBranchClosed(uid TreeNodeID) {
	if t.branchClosedHook != nil {
		t.branchClosedHook(uid)
	}
	if f := t.onBranchClosed; f != nil {
		f(uid)
	}
	t.branchClosedListeners.Each(func(branchClosed func(uid TreeNodeID)) { branchClosed(uid) })
}

// fireSelected tells the handler and then the listeners.
func (t *Tree) fireSelected(uid TreeNodeID) {
	if f := t.onSelected; f != nil {
		f(uid)
	}
	t.selectedListeners.Each(func(selected func(uid TreeNodeID)) { selected(uid) })
}

// fireUnselected tells the handler and then the listeners.
func (t *Tree) fireUnselected(uid TreeNodeID) {
	if f := t.onUnselected; f != nil {
		f(uid)
	}
	t.unselectedListeners.Each(func(unselected func(uid TreeNodeID)) { unselected(uid) })
}

// knowsBranch reports whether IsBranch says that uid is a branch.
func (t *Tree) knowsBranch(uid TreeNodeID) bool {
	return t.isBranch != nil && t.isBranch(uid)
}

// dropNodes lets go of the objects CreateNode made, shown or kept for later.
func (t *Tree) dropNodes() {
	if t.scroller == nil {
		return
	}
	cached, _ := cache.CachedRenderer(t.scroller.Content().(*treeContent))
	r, ok := cached.(*treeContentRenderer)
	if !ok {
		return
	}
	for _, b := range r.branches {
		unfocusInside(t.super(), b)
	}
	for _, l := range r.leaves {
		unfocusInside(t.super(), l)
	}
	clear(r.branches)
	clear(r.leaves)
	r.branchPool.drain()
	r.leafPool.drain()
}

// CloseAllBranches closes all branches in the tree.
func (t *Tree) CloseAllBranches() {
	t.open = make(map[TreeNodeID]bool)
	t.flatNodesDirty = true
	t.Refresh()
}

// CloseBranch closes the branch with the given TreeNodeID.
func (t *Tree) CloseBranch(uid TreeNodeID) {
	t.ensureOpenMap()
	t.open[uid] = false
	t.flatNodesDirty = true
	t.fireBranchClosed(uid)
	t.Refresh()
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer.
func (t *Tree) CreateRenderer() core.WidgetRenderer {
	t.ExtendBaseWidget(t)
	c := newTreeContent(t)
	s := widget.NewScroll(c)
	t.scroller = s
	s.SetInert(t.Disabled) // a disabled tree does not scroll (#1215)
	r := &treeRenderer{
		BaseRenderer: widget.NewBaseRenderer([]core.CanvasObject{s}),
		tree:         t,
		content:      c,
		scroller:     s,
	}
	s.SetOnScrolled(t.offsetUpdated)
	r.updateMinSizes()
	r.content.viewport = r.MinSize()
	return r
}

// IsBranchOpen returns true if the branch with the given TreeNodeID is expanded.
func (t *Tree) IsBranchOpen(uid TreeNodeID) bool {
	if uid == t.root {
		return true // Root is always open
	}
	t.ensureOpenMap()
	return t.open[uid]
}

// FocusGained is called after this Tree has gained focus.
func (t *Tree) FocusGained() {
	if t.currentFocus == "" {
		if childUIDs := t.childUIDs; childUIDs != nil {
			if ids := childUIDs(""); len(ids) > 0 {
				t.setItemFocus(ids[0])
			}
		}
	}

	t.focused = true
	t.RefreshItem(t.currentFocus)
}

// FocusLost is called after this Tree has lost focus.
func (t *Tree) FocusLost() {
	t.focused = false
	t.Refresh() // Item(t.currentFocus)
}

// MinSize returns the size that this widget should not shrink below.
func (t *Tree) MinSize() geo.Size {
	t.ExtendBaseWidget(t)
	return t.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (t *Tree) HeightForWidth(width float32) float32 {
	t.ExtendBaseWidget(t)
	return t.BaseWidget.HeightForWidth(width)
}

// RefreshItem refreshes a single item, specified by the item ID passed in.
//
// Since: 1.0
func (t *Tree) RefreshItem(id TreeNodeID) {
	t.flatNodesDirty = true
	if t.scroller == nil {
		return
	}
	t.scroller.Content().(*treeContent).refreshForID(id)
}

// focusedItemObject returns the realized tree node (branch or leaf) for the
// currently focused row, or nil when it is not currently laid out. It lets
// keyboard activation report the same node object the pointer path hit-tests
// (pre-rebrand tracker #834).
func (t *Tree) focusedItemObject() core.CanvasObject {
	if t.scroller == nil {
		return nil
	}
	tc, ok := t.scroller.Content().(*treeContent)
	if !ok {
		return nil
	}
	r, ok := cache.Renderer(tc).(*treeContentRenderer)
	if !ok {
		return nil
	}
	if b, ok := r.branches[t.currentFocus]; ok {
		return b
	}
	if l, ok := r.leaves[t.currentFocus]; ok {
		return l
	}
	return nil
}

// OpenAllBranches opens all branches in the tree.
func (t *Tree) OpenAllBranches() {
	t.ensureOpenMap()
	t.walkAll(func(uid, parent TreeNodeID, branch bool, depth int) {
		if branch {
			t.open[uid] = true
		}
	})
	t.flatNodesDirty = true
	t.Refresh()
}

// OpenBranch opens the branch with the given TreeNodeID.
func (t *Tree) OpenBranch(uid TreeNodeID) {
	t.ensureOpenMap()
	t.open[uid] = true
	t.flatNodesDirty = true
	t.fireBranchOpened(uid)
	t.Refresh()
}

// Resize sets a new size for a widget.
func (t *Tree) Resize(size geo.Size) {
	if size == t.Size() {
		return
	}
	t.BaseWidget.Resize(size)
	if t.scroller == nil {
		return
	}
	t.scroller.Content().(*treeContent).refreshForID(onlyNewTreeNodesID)
}

// ScrollToBottom scrolls to the bottom of the tree.
//
// Since: 1.0
func (t *Tree) ScrollToBottom() {
	if t.scroller == nil {
		return
	}

	t.scroller.ScrollToBottom()
	t.offsetUpdated(t.scroller.Offset())
}

// ScrollTo scrolls to the node with the given id.
// If the node is inside a closed branch, all ancestor branches are opened first.
//
// Since: 1.0
func (t *Tree) ScrollTo(uid TreeNodeID) {
	if t.scroller == nil {
		return
	}

	t.openAncestors(uid)

	y, size, ok := t.offsetAndSize(uid)
	if !ok {
		return
	}

	newY := t.scroller.Offset().Y
	if y < t.scroller.Offset().Y {
		newY = y
	} else if y+size.Height > t.scroller.Offset().Y+t.scroller.Size().Height {
		newY = y + size.Height - t.scroller.Size().Height
	}

	t.scroller.ScrollToOffset(geo.NewPos(t.scroller.Offset().X, newY))
	t.offsetUpdated(t.scroller.Offset())
}

// ScrollToOffset scrolls the tree to the given offset position.
//
// Since: 1.0
func (t *Tree) ScrollToOffset(offset float32) {
	if t.scroller == nil {
		return
	}
	if offset < 0 {
		offset = 0
	}

	t.scroller.ScrollToOffset(geo.NewPos(t.scroller.Offset().X, offset))
	t.offsetUpdated(t.scroller.Offset())
}

// ScrollToTop scrolls to the top of the tree.
//
// Since: 1.0
func (t *Tree) ScrollToTop() {
	if t.scroller == nil {
		return
	}

	t.scroller.ScrollToTop()
	t.offsetUpdated(t.scroller.Offset())
}

// Select marks the specified node to be selected.
func (t *Tree) Select(uid TreeNodeID) {
	t.setItemFocus(uid)
	if len(t.selected) > 0 {
		if uid == t.selected[0] {
			return // no change
		}
		t.fireUnselected(t.selected[0])
	}
	t.selected = []TreeNodeID{uid}
	t.Refresh()
	t.ScrollTo(uid)
	t.fireSelected(uid)
}

func (t *Tree) setItemFocus(uid TreeNodeID) {
	if t.currentFocus == uid {
		return
	}

	previous := t.currentFocus
	t.currentFocus = uid
	t.RefreshItem(previous)
	t.ScrollTo(t.currentFocus)
	t.RefreshItem(t.currentFocus)
}

// ToggleBranch flips the state of the branch with the given TreeNodeID.
func (t *Tree) ToggleBranch(uid string) {
	if t.IsBranchOpen(uid) {
		t.CloseBranch(uid)
	} else {
		t.OpenBranch(uid)
	}
}

// towardParent is the arrow that points from a row toward its parent's
// indent: Left, or Right under right-to-left, where rows indent from the
// right (#779). It closes an open branch or moves to the parent.
func towardParent(obj core.CanvasObject) event.KeyName {
	if isRTLAt(obj) {
		return event.KeyRight
	}
	return event.KeyLeft
}

// towardChild is the other horizontal arrow: it opens a branch or moves into
// its first child.
func towardChild(obj core.CanvasObject) event.KeyName {
	if isRTLAt(obj) {
		return event.KeyLeft
	}
	return event.KeyRight
}

// TypedKey is called if a key event happens while this Tree is focused.
func (t *Tree) TypedKey(ev *event.KeyEvent) {
	if t.Disabled() {
		return
	}
	switch ev.Name {
	case event.KeySpace:
		t.Select(t.currentFocus)
		// Report the realized tree node (RoleTreeItem) so keyboard activation
		// matches the pointer path, which hit-tests the node (pre-rebrand tracker #834, pre-rebrand tracker #700).
		if node := t.focusedItemObject(); node != nil {
			core.NotifyActivation(node, true)
		}
	case event.KeyDown:
		t.ensureFlatNodes()
		if idx := t.flatIndex(t.currentFocus); idx >= 0 && idx+1 < len(t.flatNodes) {
			t.setItemFocus(t.flatNodes[idx+1])
		}
	case towardParent(t):
		// If the current focus is on a branch which is open, just close it
		if t.knowsBranch(t.currentFocus) && t.IsBranchOpen(t.currentFocus) {
			t.CloseBranch(t.currentFocus)
		} else {
			// Every other case should move the focus to the current parent node
			t.walk(t.root, "", 0, func(id, p TreeNodeID, _ bool, _ int) {
				if id == t.currentFocus && p != "" {
					t.setItemFocus(p)
				}
			})
		}
	case towardChild(t):
		if t.knowsBranch(t.currentFocus) {
			t.OpenBranch(t.currentFocus)
		}
		children := []TreeNodeID{}
		if childUIDs := t.childUIDs; childUIDs != nil {
			children = childUIDs(t.currentFocus)
		}

		if len(children) > 0 {
			t.setItemFocus(children[0])
		}
	case event.KeyUp:
		t.ensureFlatNodes()
		if idx := t.flatIndex(t.currentFocus); idx > 0 {
			t.setItemFocus(t.flatNodes[idx-1])
		}
	}
}

// TypedRune is called if a text event happens while this Tree is focused.
func (t *Tree) TypedRune(_ rune) {
	// intentionally left blank
}

// Unselect marks the specified node to be not selected.
func (t *Tree) Unselect(uid TreeNodeID) {
	if len(t.selected) == 0 || t.selected[0] != uid {
		return
	}

	t.selected = nil
	t.Refresh()
	t.fireUnselected(uid)
}

// UnselectAll sets all nodes to be not selected.
//
// Since: 1.0
func (t *Tree) UnselectAll() {
	if len(t.selected) == 0 {
		return
	}

	selected := t.selected
	t.selected = nil
	t.Refresh()
	for _, uid := range selected {
		t.fireUnselected(uid)
	}
}

// findPath returns the list of ancestor IDs from root to uid (exclusive of uid).
// Returns nil if uid is not found in the tree.
func (t *Tree) findPath(uid TreeNodeID) []TreeNodeID {
	if t.childUIDs == nil || t.isBranch == nil {
		return nil
	}
	var path []TreeNodeID
	if t.findPathRecursive(t.root, uid, &path) {
		return path
	}
	return nil
}

func (t *Tree) findPathRecursive(current, target TreeNodeID, path *[]TreeNodeID) bool {
	if current == target {
		return true
	}
	if !t.knowsBranch(current) {
		return false
	}
	if t.childUIDs == nil {
		return false
	}
	*path = append(*path, current)
	for _, child := range t.childUIDs(current) {
		if t.findPathRecursive(child, target, path) {
			return true
		}
	}
	*path = (*path)[:len(*path)-1]
	return false
}

// openAncestors opens all ancestor branches of the given node, if they aren't already open.
func (t *Tree) openAncestors(uid TreeNodeID) {
	path := t.findPath(uid)
	if len(path) == 0 {
		return
	}
	t.ensureOpenMap()
	opened := false
	for _, ancestor := range path {
		if !t.open[ancestor] {
			t.open[ancestor] = true
			t.fireBranchOpened(ancestor)
			opened = true
		}
	}
	if opened {
		t.Refresh()
	}
}

func (t *Tree) ensureOpenMap() {
	if t.open == nil {
		t.open = make(map[string]bool)
	}
}

func (t *Tree) offsetAndSize(uid TreeNodeID) (y float32, size geo.Size, found bool) {
	pad := t.Theme().Size(theme.SizeNamePadding)

	t.walkAll(func(id, _ TreeNodeID, branch bool, _ int) {
		m := t.leafMinSize
		if branch {
			m = t.branchMinSize
		}
		if id == uid {
			found = true
			size = m
		} else if !found {
			// Root node is not rendered unless it has been customized
			if t.root == "" && id == "" {
				// This is root node, skip
				return
			}
			// If this is not the first item, add a separator
			if y > 0 {
				y += pad
			}

			y += m.Height
		}
	})
	return y, size, found
}

func (t *Tree) offsetUpdated(pos geo.Position) {
	if t.offset == pos {
		return
	}
	t.offset = pos
	t.scroller.Content().(*treeContent).refreshForID(onlyNewTreeNodesID)
}

// ensureFlatNodes rebuilds the cached flat node list if it is dirty.
func (t *Tree) ensureFlatNodes() {
	if !t.flatNodesDirty && t.flatNodes != nil {
		return
	}
	t.flatNodes = t.flatNodes[:0]
	t.walkAll(func(id, _ TreeNodeID, _ bool, _ int) {
		t.flatNodes = append(t.flatNodes, id)
	})
	t.flatNodesDirty = false
}

// flatIndex returns the index of the given node ID in the flat node list, or -1.
func (t *Tree) flatIndex(id TreeNodeID) int {
	for i, nid := range t.flatNodes {
		if nid == id {
			return i
		}
	}
	return -1
}

func (t *Tree) walk(uid, parent TreeNodeID, depth int, onNode func(TreeNodeID, TreeNodeID, bool, int)) {
	if isBranch := t.isBranch; isBranch != nil {
		if isBranch(uid) {
			onNode(uid, parent, true, depth)
			if t.IsBranchOpen(uid) {
				if childUIDs := t.childUIDs; childUIDs != nil {
					for _, c := range childUIDs(uid) {
						t.walk(c, uid, depth+1, onNode)
					}
				}
			}
		} else {
			onNode(uid, parent, false, depth)
		}
	}
}

// walkAll visits every open node of the tree and calls the given callback with TreeNodeID, whether node is branch, and the depth of node.
func (t *Tree) walkAll(onNode func(TreeNodeID, TreeNodeID, bool, int)) {
	t.walk(t.root, "", 0, onNode)
}

var _ core.WidgetRenderer = (*treeRenderer)(nil)

type treeRenderer struct {
	widget.BaseRenderer
	tree     *Tree
	content  *treeContent
	scroller *widget.Scroll
}

func (r *treeRenderer) MinSize() (min geo.Size) {
	min = r.scroller.MinSize()
	min = min.Max(r.tree.branchMinSize)
	min = min.Max(r.tree.leafMinSize)
	return min
}

func (r *treeRenderer) Layout(size geo.Size) {
	r.content.viewport = size
	r.scroller.Resize(size)
	r.tree.offsetUpdated(r.scroller.Offset())
}

func (r *treeRenderer) Refresh() {
	r.tree.flatNodesDirty = true
	r.updateMinSizes()
	s := r.tree.Size()
	if s.IsZero() {
		r.tree.Resize(r.tree.MinSize())
	} else {
		r.Layout(s)
	}
	r.scroller.Refresh()
	r.content.Refresh()
	canvas.Refresh(r.tree.super())
}

func (r *treeRenderer) updateMinSizes() {
	var branch, leaf core.CanvasObject // none is a row with its icon only
	if f := r.tree.createNode; f != nil {
		branch = createItemAndApplyThemeScope(func() core.CanvasObject { return f(true) }, r.tree)
		leaf = createItemAndApplyThemeScope(func() core.CanvasObject { return f(false) }, r.tree)
	}
	r.tree.branchMinSize = measureTemplate(newBranch(r.tree, branch))
	r.tree.leafMinSize = measureTemplate(newLeaf(r.tree, leaf))
}

var _ core.Widget = (*treeContent)(nil)

type treeContent struct {
	BaseWidget
	tree     *Tree
	viewport geo.Size

	nextRefreshID TreeNodeID
}

func newTreeContent(tree *Tree) (c *treeContent) {
	c = &treeContent{
		tree: tree,
	}
	c.ExtendBaseWidget(c)
	return c
}

func (c *treeContent) CreateRenderer() core.WidgetRenderer {
	return &treeContentRenderer{
		BaseRenderer: widget.BaseRenderer{},
		treeContent:  c,
		branches:     make(map[string]*branch),
		leaves:       make(map[string]*leaf),
	}
}

func (c *treeContent) Resize(size geo.Size) {
	if size == c.Size() {
		return
	}

	c.size = size

	c.Refresh() // trigger a redraw
}

func (c *treeContent) refreshForID(id TreeNodeID) {
	c.nextRefreshID = id
	c.BaseWidget.Refresh()
}

func (c *treeContent) Refresh() {
	c.nextRefreshID = allTreeNodesID
	c.BaseWidget.Refresh()
}

var _ core.WidgetRenderer = (*treeContentRenderer)(nil)

type treeContentRenderer struct {
	widget.BaseRenderer
	treeContent *treeContent
	separators  []core.CanvasObject
	objects     []core.CanvasObject
	branches    map[string]*branch
	leaves      map[string]*leaf
	branchPool  rowPool[*branch]
	leafPool    rowPool[*leaf]

	wasVisible   []TreeNodeID
	visible      []TreeNodeID
	minSizeCache geo.Size
}

func (r *treeContentRenderer) Layout(size geo.Size) {
	th := r.treeContent.Theme()
	r.objects = nil
	branches := make(map[string]*branch)
	leaves := make(map[string]*leaf)

	pad := th.Size(theme.SizeNamePadding)
	offsetY := r.treeContent.tree.offset.Y
	viewport := r.treeContent.viewport
	width := geo.Max(size.Width, viewport.Width)
	separatorCount := 0
	separatorThickness := th.Size(theme.SizeNameSeparatorThickness)
	separatorSize := geo.NewSize(width, separatorThickness)
	separatorOff := (pad + separatorThickness) / 2
	hideSeparators := r.treeContent.tree.hideSeparators
	y := float32(0)

	r.wasVisible, r.visible = r.visible, r.wasVisible
	r.visible = r.visible[:0]

	// walkAll open branches and obtain nodes to render in scroller's viewport
	r.treeContent.tree.walkAll(func(uid, _ string, isBranch bool, depth int) {
		// Root node is not rendered unless it has been customized
		if r.treeContent.tree.root == "" {
			depth = depth - 1
			if uid == "" {
				// This is root node, skip
				return
			}
		}

		// If this is not the first item, add a separator
		// separatorCount counts the separators shown, so that only as many are
		// kept as the viewport needs, not one per node above it (#722).
		addSeparator := y > 0
		if addSeparator {
			y += pad
		}

		m := r.treeContent.tree.leafMinSize
		if isBranch {
			m = r.treeContent.tree.branchMinSize
		}
		if y+m.Height < offsetY {
			// Node is above viewport and not visible
		} else if y > offsetY+viewport.Height {
			// Node is below viewport and not visible
		} else {
			// Node is in viewport
			r.visible = append(r.visible, uid)

			if addSeparator && !hideSeparators {
				var separator core.CanvasObject
				if separatorCount < len(r.separators) {
					// a parked separator missed any override applied since
					separator = matchThemeScope(r.separators[separatorCount], r.treeContent.tree)
					separator.Show() // it may previously have been hidden
				} else {
					separator = keptBy(matchThemeScope(NewSeparator(), r.treeContent.tree), r.treeContent)
					r.separators = append(r.separators, separator)
				}
				separator.Move(geo.NewPos(0, y-separatorOff))
				separator.Resize(separatorSize)
				mirrorIfRTL([]core.CanvasObject{separator}, size.Width)
				r.objects = append(r.objects, separator)
				separatorCount++
			}

			var n core.CanvasObject
			if isBranch {
				b, ok := r.branches[uid]
				if !ok {
					b = r.getBranch()
					if f := r.treeContent.tree.updateNode; f != nil {
						f(uid, true, b.Content())
					}
					b.update(uid, depth)
				} else if b.depth != depth {
					b.update(uid, depth) // it moved, or the root did
				}
				branches[uid] = b
				n = b
				r.objects = append(r.objects, b)
			} else {
				l, ok := r.leaves[uid]
				if !ok {
					l = r.getLeaf()
					if f := r.treeContent.tree.updateNode; f != nil {
						f(uid, false, l.Content())
					}
					l.update(uid, depth)
				} else if l.depth != depth {
					l.update(uid, depth) // it moved, or the root did
				}
				leaves[uid] = l
				n = l
				r.objects = append(r.objects, l)
			}
			if n != nil {
				n.Move(geo.NewPos(0, y))
				n.Resize(geo.NewSize(width, m.Height))
				// Rows are at least as wide as the viewport, so left-to-right
				// they reach past the content under the strip the Scroll keeps
				// for its vertical bar. Right-to-left that strip is on the
				// left (#1496): mirrored across the content, they reach under
				// it there.
				mirrorIfRTL([]core.CanvasObject{n}, size.Width)
			}
		}
		y += m.Height
	})

	if hideSeparators {
		// start below iteration from 0 to hide all separators
		separatorCount = 0
	}
	// Hide any separators that haven't been reused
	for ; separatorCount < len(r.separators); separatorCount++ {
		r.separators[separatorCount].Hide()
	}

	// Release any nodes that haven't been reused
	for uid, b := range r.branches {
		if _, ok := branches[uid]; !ok {
			unfocusInside(r.treeContent.tree.super(), b)
			r.branchPool.put(b, r.treeContent)
		}
	}
	for uid, l := range r.leaves {
		if _, ok := leaves[uid]; !ok {
			unfocusInside(r.treeContent.tree.super(), l)
			r.leafPool.put(l, r.treeContent)
		}
	}

	r.branches = branches
	r.leaves = leaves
}

func (r *treeContentRenderer) MinSize() (min geo.Size) {
	if !r.minSizeCache.IsZero() {
		return r.minSizeCache
	}
	th := r.treeContent.Theme()
	pad := th.Size(theme.SizeNamePadding)
	iconSize := th.Size(theme.SizeNameInlineIcon)

	r.treeContent.tree.walkAll(func(uid, _ string, isBranch bool, depth int) {
		// Root node is not rendered unless it has been customized
		if r.treeContent.tree.root == "" {
			depth = depth - 1
			if uid == "" {
				// This is root node, skip
				return
			}
		}

		// If this is not the first item, add a separator
		if min.Height > 0 {
			min.Height += pad
		}

		m := r.treeContent.tree.leafMinSize
		if isBranch {
			m = r.treeContent.tree.branchMinSize
		}
		m.Width += float32(depth) * (iconSize + pad)
		min.Width = geo.Max(min.Width, m.Width)
		min.Height += m.Height
	})

	r.minSizeCache = min
	return min
}

// Destroy releases the renderers of the separators the content keeps for
// reuse: those it is not showing are not among its objects, so destroying the
// tree's renderers would not reach them (#722).
func (r *treeContentRenderer) Destroy() {
	for _, s := range r.separators {
		releaseRenderer(s)
	}
}

func (r *treeContentRenderer) Objects() []core.CanvasObject {
	return r.objects
}

func (r *treeContentRenderer) Refresh() {
	r.minSizeCache = geo.Size{}
	r.refreshForID(r.treeContent.nextRefreshID)
	for _, s := range r.separators {
		s.Refresh()
	}
}

func (r *treeContentRenderer) refreshForID(toDraw TreeNodeID) {
	s := r.treeContent.Size()
	if s.IsZero() {
		r.treeContent.Resize(r.treeContent.MinSize().Max(r.treeContent.tree.Size()))
	} else {
		r.Layout(s)
	}

	if toDraw == onlyNewTreeNodesID {
		for id, b := range r.branches {
			if contains(r.visible, id) && !contains(r.wasVisible, id) {
				b.Refresh()
			}
		}
		return
	}

	for id, b := range r.branches {
		if toDraw != allTreeNodesID && id != toDraw {
			continue
		}

		b.Refresh()
	}
	for id, l := range r.leaves {
		if toDraw != allTreeNodesID && id != toDraw {
			continue
		}

		l.Refresh()
	}
	canvas.Refresh(r.treeContent.super())
}

func (r *treeContentRenderer) getBranch() *branch {
	b, ok := r.branchPool.get()
	if !ok {
		var content core.CanvasObject
		if f := r.treeContent.tree.createNode; f != nil {
			content = createItemAndApplyThemeScope(func() core.CanvasObject { return f(true) }, r.treeContent.tree)
		}
		b = newBranch(r.treeContent.tree, content)
	}
	return matchThemeScope(b, r.treeContent.tree)
}

func (r *treeContentRenderer) getLeaf() *leaf {
	l, ok := r.leafPool.get()
	if !ok {
		var content core.CanvasObject
		if f := r.treeContent.tree.createNode; f != nil {
			content = createItemAndApplyThemeScope(func() core.CanvasObject { return f(false) }, r.treeContent.tree)
		}
		l = newLeaf(r.treeContent.tree, content)
	}
	return matchThemeScope(l, r.treeContent.tree)
}

var (
	_ event.Hoverable   = (*treeNode)(nil)
	_ core.CanvasObject = (*treeNode)(nil)
	_ event.Tappable    = (*treeNode)(nil)
)

type treeNode struct {
	BaseWidget
	pressTarget
	tree     *Tree
	uid      string
	depth    int
	hovered  bool
	icon     core.CanvasObject
	isBranch bool
	content  core.CanvasObject
}

func (n *treeNode) Content() core.CanvasObject {
	return n.content
}

func (n *treeNode) CreateRenderer() core.WidgetRenderer {
	th := n.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	background := canvas.NewRectangle(th.Color(theme.ColorNameHover, v))
	background.SetCornerRadius(th.Size(theme.SizeNameSelectionRadius))
	background.Hide()
	r := &treeNodeRenderer{
		BaseRenderer: widget.BaseRenderer{},
		treeNode:     n,
		background:   background,
		ripple:       widget.AttachPress(&n.pressTarget, n.pressShape),
	}
	if icon, ok := n.icon.(*branchIcon); ok {
		r.iconRipple = widget.AttachPress(&icon.pressTarget, n.iconPressShape)
	}
	return r
}

// pressShape is the whole row, while the tree is enabled.
func (n *treeNode) pressShape() (widget.PressShape, bool) {
	if n.tree.Disabled() {
		return widget.PressShape{}, false
	}
	return rowPressShape(n.Theme(), n.Size()), true
}

// iconPressShape is a circle around a branch's expand icon, as for an icon
// button: a press on it toggles the branch and does not select the row.
func (n *treeNode) iconPressShape() (widget.PressShape, bool) {
	if n.tree.Disabled() {
		return widget.PressShape{}, false
	}
	th := n.Theme()
	icon := n.icon.Size()
	d := geo.Min(n.Size().Height, th.Size(theme.SizeNameInlineIcon)+2*th.Size(theme.SizeNamePadding))
	s := rowPressShape(th, geo.NewSquareSize(d))
	s.Pos = n.icon.Position().Add(geo.NewPos((icon.Width-d)/2, (icon.Height-d)/2))
	s.CornerRadius = d / 2
	s.FromCenter = true
	return s, true
}

func (n *treeNode) Indent() float32 {
	th := n.Theme()
	return float32(n.depth) * (th.Size(theme.SizeNameInlineIcon) + th.Size(theme.SizeNamePadding))
}

// HoverIn is called when a pointer enters the widget.
func (n *treeNode) HoverIn(*event.HoverEvent) {
	if n.tree.Disabled() {
		return
	}
	n.hovered = true
	n.partialRefresh()
}

// HoverMoved is called when a pointer hovers over the widget.
func (n *treeNode) HoverMoved(*event.HoverEvent) {
}

// HoverOut is called when a pointer exits the widget.
func (n *treeNode) HoverOut() {
	n.hovered = false
	n.cancelIconPress()
	widget.CancelPress(&n.pressTarget)
	n.partialRefresh()
}

// MouseUp ends the row's pressed state. A press on the expand icon that was
// released off it, on the row, ends too: the icon is not Hoverable, so it is
// told of neither.
func (n *treeNode) MouseUp(ev *desktop.MouseEvent) {
	n.cancelIconPress()
	n.pressTarget.MouseUp(ev)
}

func (n *treeNode) cancelIconPress() {
	if icon, ok := n.icon.(*branchIcon); ok {
		widget.CancelPress(&icon.pressTarget)
	}
}

func (n *treeNode) Tapped(ev *event.PointEvent) {
	if n.tree.Disabled() {
		return
	}
	widget.TapPress(&n.pressTarget, ev)
	n.tree.Select(n.uid)
	canvas := bellui.CurrentApp().Driver().CanvasForObject(n.tree.super())
	if canvas != nil && canvas.Focused() != n.tree {
		if !bellui.CurrentDevice().IsMobile() {
			canvas.Focus(n.tree.super().(event.Focusable))
		}
	}
	n.Refresh()
}

// AccessibleRole returns [core.RoleTreeItem].
func (n *treeNode) AccessibleRole() core.AccessibleRole { return core.RoleTreeItem }

// AccessibleLabel returns an empty string; the node's template content
// provides its own semantics as child nodes.
func (n *treeNode) AccessibleLabel() string { return "" }

// AccessibleState reports the selected state and, for branches, whether
// the branch is expanded.
func (n *treeNode) AccessibleState() core.AccessibleState {
	var state core.AccessibleState
	for _, sel := range n.tree.selected {
		if sel == n.uid {
			state |= core.StateSelected
			break
		}
	}
	if n.isBranch && n.tree.IsBranchOpen(n.uid) {
		state |= core.StateExpanded
	}
	return state
}

// AccessibleActions returns "select", plus "expand"/"collapse" for branches.
func (n *treeNode) AccessibleActions() []core.AccessibleAction {
	actions := []core.AccessibleAction{{Name: core.ActionSelect, Description: "Select this item"}}
	if n.isBranch {
		if n.tree.IsBranchOpen(n.uid) {
			actions = append(actions, core.AccessibleAction{Name: core.ActionCollapse, Description: "Collapse this branch"})
		} else {
			actions = append(actions, core.AccessibleAction{Name: core.ActionExpand, Description: "Expand this branch"})
		}
	}
	return actions
}

// PerformAccessibleAction selects the node or toggles branch expansion.
func (n *treeNode) PerformAccessibleAction(name string) {
	if n.tree.Disabled() {
		return
	}
	switch name {
	case core.ActionSelect:
		n.tree.Select(n.uid)
	case core.ActionExpand:
		if n.isBranch {
			n.tree.OpenBranch(n.uid)
		}
	case core.ActionCollapse:
		if n.isBranch {
			n.tree.CloseBranch(n.uid)
		}
	}
}

// AccessibleLevel returns the node's 1-based nesting level; rendered trees
// lay rows out flat, so this carries the outline structure.
func (n *treeNode) AccessibleLevel() int { return n.depth + 1 }

func (n *treeNode) partialRefresh() {
	if r := cache.Renderer(n.super()); r != nil {
		// Hover reaches here outside a layout walk, so the row is laid out
		// in its own direction (#779).
		inDirectionOf(n.super(), r.(*treeNodeRenderer).partialRefresh)
	}
}

func (n *treeNode) update(uid string, depth int) {
	n.uid = uid
	n.depth = depth
	n.hidden = false
	n.partialRefresh()
}

var _ core.WidgetRenderer = (*treeNodeRenderer)(nil)

type treeNodeRenderer struct {
	widget.BaseRenderer
	treeNode   *treeNode
	background *canvas.Rectangle
	ripple     *canvas.Ripple
	iconRipple *canvas.Ripple // a branch's, for its expand icon
}

func (r *treeNodeRenderer) Layout(size geo.Size) {
	th := r.treeNode.Theme()
	pad := th.Size(theme.SizeNamePadding)
	iconSize := th.Size(theme.SizeNameInlineIcon)
	x := pad + r.treeNode.Indent()
	y := float32(0)
	r.background.Resize(size)
	if r.treeNode.icon != nil {
		r.treeNode.icon.Move(geo.NewPos(x, y))
		r.treeNode.icon.Resize(geo.NewSize(iconSize, size.Height))
	}
	x += iconSize
	x += pad
	if r.treeNode.content != nil {
		r.treeNode.content.Move(geo.NewPos(x, y))
		r.treeNode.content.Resize(geo.NewSize(size.Width-x, size.Height))
	}
	// Right-to-left, the indent and the expand icon are on the right, and
	// the content ends at the icon (#779). The background is full width.
	var objs []core.CanvasObject
	if r.treeNode.icon != nil {
		objs = append(objs, r.treeNode.icon)
	}
	if r.treeNode.content != nil {
		objs = append(objs, r.treeNode.content)
	}
	mirrorIfRTL(objs, size.Width)
}

func (r *treeNodeRenderer) MinSize() (min geo.Size) {
	if r.treeNode.content != nil {
		min = r.treeNode.content.MinSize()
	}
	th := r.treeNode.Theme()
	iconSize := th.Size(theme.SizeNameInlineIcon)

	min.Width += th.Size(theme.SizeNameInnerPadding) + r.treeNode.Indent() + iconSize
	min.Height = geo.Max(min.Height, iconSize)
	return min
}

func (r *treeNodeRenderer) Objects() (objects []core.CanvasObject) {
	objects = append(objects, r.background, r.ripple)
	if r.treeNode.content != nil {
		objects = append(objects, r.treeNode.content)
	}
	if r.iconRipple != nil {
		objects = append(objects, r.iconRipple)
	}
	if r.treeNode.icon != nil {
		objects = append(objects, r.treeNode.icon)
	}
	return objects
}

func (r *treeNodeRenderer) Refresh() {
	if c := r.treeNode.content; c != nil {
		if f := r.treeNode.tree.updateNode; f != nil {
			f(r.treeNode.uid, r.treeNode.isBranch, c)
		}
	}
	r.partialRefresh()
}

func (r *treeNodeRenderer) partialRefresh() {
	th := r.treeNode.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	if r.treeNode.icon != nil {
		r.treeNode.icon.Refresh()
	}
	disabled := r.treeNode.tree.Disabled()
	if disabled {
		r.treeNode.hovered = false
	}
	r.background.SetCornerRadius(th.Size(theme.SizeNameSelectionRadius))
	if len(r.treeNode.tree.selected) > 0 && r.treeNode.uid == r.treeNode.tree.selected[0] {
		r.background.SetFillColor(th.Color(theme.ColorNameSelection, v))
		if disabled {
			r.background.SetFillColor(th.Color(theme.ColorNameDisabledButton, v))
		}
		r.background.Show()
	} else if !disabled && (r.treeNode.hovered || (r.treeNode.tree.focused && r.treeNode.tree.currentFocus == r.treeNode.uid)) {
		r.background.SetFillColor(th.Color(theme.ColorNameHover, v))
		r.background.Show()
	} else {
		r.background.Hide()
	}
	r.background.Refresh()
	r.Layout(r.treeNode.Size())
	canvas.Refresh(r.treeNode.super())
}

var _ core.Widget = (*branch)(nil)

type branch struct {
	*treeNode
}

func newBranch(tree *Tree, content core.CanvasObject) (b *branch) {
	b = &branch{
		treeNode: &treeNode{
			tree:     tree,
			icon:     newBranchIcon(tree),
			isBranch: true,
			content:  content,
		},
	}
	b.ExtendBaseWidget(b)

	if cache.OverrideThemeMatchingScope(b, tree) {
		b.Refresh()
	}
	return b
}

func (b *branch) update(uid string, depth int) {
	b.treeNode.update(uid, depth)
	b.icon.(*branchIcon).update(uid)
}

var _ event.Tappable = (*branchIcon)(nil)

type branchIcon struct {
	Icon
	pressTarget // its node attaches it, and draws the ripple
	tree        *Tree
	uid         string
}

func newBranchIcon(tree *Tree) (i *branchIcon) {
	i = &branchIcon{
		tree: tree,
	}
	i.ExtendBaseWidget(i)
	return i
}

func (i *branchIcon) Refresh() {
	if i.tree.IsBranchOpen(i.uid) {
		i.resource = theme.MoveDownIcon()
	} else {
		i.resource = theme.NavigateNextIcon()
	}
	if i.tree.Disabled() {
		i.resource = theme.NewDisabledResource(i.resource)
	}
	i.Icon.Refresh()
}

func (i *branchIcon) Tapped(ev *event.PointEvent) {
	if i.tree.Disabled() {
		return
	}
	widget.TapPress(&i.pressTarget, nil)
	i.tree.ToggleBranch(i.uid)
}

func (i *branchIcon) update(uid string) {
	i.uid = uid
	i.Refresh()
}

var _ core.Widget = (*leaf)(nil)

type leaf struct {
	*treeNode
}

func newLeaf(tree *Tree, content core.CanvasObject) (l *leaf) {
	l = &leaf{
		&treeNode{
			tree:     tree,
			content:  content,
			isBranch: false,
		},
	}
	l.ExtendBaseWidget(l)

	if cache.OverrideThemeMatchingScope(l, tree) {
		l.Refresh()
	}
	return l
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
