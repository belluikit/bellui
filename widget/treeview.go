package widget

import (
	"fmt"
	"sync"

	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

// TreeViewNodeID represents the unique id of a tree view node.
type TreeViewNodeID = string

const (
	allTreeViewNodesID     TreeViewNodeID = "_ALLNODES"
	onlyNewTreeViewNodesID TreeViewNodeID = "_ONLYNEWNODES"
)

// Declare conformity with interfaces
var (
	_ event.Focusable  = (*TreeView)(nil)
	_ core.Widget      = (*TreeView)(nil)
	_ core.Accessible  = (*TreeView)(nil)
	_ core.Disableable = (*TreeView)(nil)
)

// AccessibleRole returns [core.RoleTree].
func (tv *TreeView) AccessibleRole() core.AccessibleRole { return core.RoleTree }

// AccessibleLabel returns an empty string; tree views have no intrinsic label.
func (tv *TreeView) AccessibleLabel() string { return "" }

// TreeViewNode describes a single node's data in a TreeView.
type TreeViewNode struct {
	ID   TreeViewNodeID
	Text string
	Icon bellui.Resource // optional; nil means no icon
	Data any             // arbitrary user data
}

type internalNode struct {
	TreeViewNode
	parent   TreeViewNodeID
	children []TreeViewNodeID
	hasMore  bool
}

// TreeView displays hierarchical data with MD3 styling.
// It supports drag-to-reorder, inline rename, delete, icons, and chunked loading.
//
// A disabled TreeView takes no input: a tap selects no node, a double tap or
// the expand button opens no branch, a drag moves no node, no context menu,
// rename or delete is offered, the wheel and a touch drag do not scroll it,
// keys do nothing and Tab skips it. The row buttons are disabled, and the
// selected row, the node icons and the default label show in the disabled
// colours. The objects CreateNode returns are the app's and are left as they
// are. Select,
// OpenBranch, MoveNode and the other calls from code still work, except
// BeginRename, which opens an editor for the user to type in.
type TreeView struct {
	DisableableWidget
	root TreeViewNodeID

	allowReorder   bool
	allowReparent  bool
	allowRename    bool
	allowDelete    bool
	showGuideLines bool
	hideSeparators bool

	createNode     func(branch bool) core.CanvasObject
	updateNode     func(id TreeViewNodeID, branch bool, node core.CanvasObject)
	contextActions func(id TreeViewNodeID) []*bellui.MenuItem

	onSelected            func(id TreeViewNodeID)
	selectedListeners     listen.List[func(id TreeViewNodeID)]
	onUnselected          func(id TreeViewNodeID)
	unselectedListeners   listen.List[func(id TreeViewNodeID)]
	onBranchOpened        func(id TreeViewNodeID)
	branchOpenedListeners listen.List[func(id TreeViewNodeID)]
	onBranchClosed        func(id TreeViewNodeID)
	branchClosedListeners listen.List[func(id TreeViewNodeID)]
	onMoved               func(id, newParentID TreeViewNodeID, index int)
	movedListeners        listen.List[func(id, newParentID TreeViewNodeID, index int)]
	onRenamed             func(id TreeViewNodeID, newName string)
	renamedListeners      listen.List[func(id TreeViewNodeID, newName string)]
	onDeleted             func(id TreeViewNodeID)
	deletedListeners      listen.List[func(id TreeViewNodeID)]
	onLoadMore            func(parentID TreeViewNodeID)
	loadMoreListeners     listen.List[func(parentID TreeViewNodeID)]

	mu           sync.RWMutex
	nodeMap      map[TreeViewNodeID]*internalNode
	rootChildren []TreeViewNodeID
	open         map[TreeViewNodeID]bool
	selected     TreeViewNodeID
	currentFocus TreeViewNodeID
	focused      bool
	offset       geo.Position
	scroller     *widget.Scroll

	branchMinSize geo.Size
	leafMinSize   geo.Size

	// Drag state
	dragSourceID TreeViewNodeID
	dragActive   bool
	dropTarget   dropPosition

	// Chunked loading
	loadingInProgress map[TreeViewNodeID]bool

	// Rename requested for a node that had no row yet, applied by the content
	// renderer once that row exists.
	pendingRename TreeViewNodeID
}

type dropLocation int

const (
	dropBefore dropLocation = iota
	dropAfter
	dropInside
)

type dropPosition struct {
	targetID TreeViewNodeID
	location dropLocation
}

// NewTreeView creates an empty TreeView.
func NewTreeView() *TreeView {
	tv := &TreeView{}
	tv.ExtendBaseWidget(tv)
	return tv
}

// NewTreeViewWithNodes creates a TreeView pre-populated with root-level nodes.
func NewTreeViewWithNodes(nodes []TreeViewNode) *TreeView {
	tv := NewTreeView()
	for _, n := range nodes {
		tv.addNodeInternal("", n)
	}
	return tv
}

// Root is the id that stands for the top of the tree, an empty one at first.
//
// Since: 2.0
func (tv *TreeView) Root() TreeViewNodeID {
	own.Check()
	return tv.root
}

// SetRoot sets the id that stands for the top of the tree. It is of no node
// shown, and [TreeView.IsBranchOpen] always reports it open.
//
// Since: 2.0
func (tv *TreeView) SetRoot(root TreeViewNodeID) {
	own.Check()
	if tv.root == root {
		return
	}
	tv.root = root
	tv.stateChanged(tree.Paint)
}

// AllowReorder is whether the user can drag a node to another place in its
// branch.
//
// Since: 2.0
func (tv *TreeView) AllowReorder() bool {
	own.Check()
	return tv.allowReorder
}

// SetAllowReorder lets the user drag a node to another place in its branch, or
// not, as at first.
//
// Since: 2.0
func (tv *TreeView) SetAllowReorder(allow bool) {
	own.Check()
	if tv.allowReorder == allow {
		return
	}
	tv.allowReorder = allow
	if !tv.allowReorder && !tv.allowReparent {
		tv.cancelDrag() // its end would not be told
	}
}

// AllowReparent is whether the user can drag a node into another branch.
//
// Since: 2.0
func (tv *TreeView) AllowReparent() bool {
	own.Check()
	return tv.allowReparent
}

// SetAllowReparent lets the user drag a node into another branch, or not, as at
// first.
//
// Since: 2.0
func (tv *TreeView) SetAllowReparent(allow bool) {
	own.Check()
	if tv.allowReparent == allow {
		return
	}
	tv.allowReparent = allow
	if !tv.allowReorder && !tv.allowReparent {
		tv.cancelDrag() // its end would not be told
	}
}

// AllowRename is whether the user can rename a node.
//
// Since: 2.0
func (tv *TreeView) AllowRename() bool {
	own.Check()
	return tv.allowRename
}

// SetAllowRename lets the user rename a node, with a double tap, its menu or the
// button on its row, or not, as at first.
//
// Since: 2.0
func (tv *TreeView) SetAllowRename(allow bool) {
	own.Check()
	if tv.allowRename == allow {
		return
	}
	tv.allowRename = allow
	tv.stateChanged(tree.Paint)
}

// AllowDelete is whether the user can delete a node.
//
// Since: 2.0
func (tv *TreeView) AllowDelete() bool {
	own.Check()
	return tv.allowDelete
}

// SetAllowDelete lets the user delete a node, with the Delete key, its menu or
// the button on its row, or not, as at first.
//
// Since: 2.0
func (tv *TreeView) SetAllowDelete(allow bool) {
	own.Check()
	if tv.allowDelete == allow {
		return
	}
	tv.allowDelete = allow
	tv.stateChanged(tree.Paint)
}

// ShowGuideLines is whether lines show how deep the nodes are.
//
// Since: 2.0
func (tv *TreeView) ShowGuideLines() bool {
	own.Check()
	return tv.showGuideLines
}

// SetShowGuideLines shows lines that tell how deep the nodes are, or not, as at
// first.
//
// Since: 2.0
func (tv *TreeView) SetShowGuideLines(show bool) {
	own.Check()
	if tv.showGuideLines == show {
		return
	}
	tv.showGuideLines = show
	tv.stateChanged(tree.Paint)
}

// HideSeparators is whether there are no lines between the rows.
//
// Since: 2.0
func (tv *TreeView) HideSeparators() bool {
	own.Check()
	return tv.hideSeparators
}

// SetHideSeparators hides the lines between the rows, or shows them, as they are
// at first.
//
// Since: 2.0
func (tv *TreeView) SetHideSeparators(hide bool) {
	own.Check()
	if tv.hideSeparators == hide {
		return
	}
	tv.hideSeparators = hide
	tv.stateChanged(tree.Paint)
}

// CreateNode is the function that makes the object a node is shown with, or nil
// for a label.
//
// Since: 2.0
func (tv *TreeView) CreateNode() func(branch bool) core.CanvasObject {
	own.Check()
	return tv.createNode
}

// SetCreateNode sets the function that makes the object a branch or a leaf is
// shown with, beside its icon, or nil for a label with its text. The TreeView
// makes only as many as it shows, and uses them again for other nodes. Setting it
// lets go of those made before. When UpdateNode has to change with it, set both
// one after the other: the new objects are made for the next frame.
//
// Since: 2.0
func (tv *TreeView) SetCreateNode(create func(branch bool) core.CanvasObject) {
	own.Check()
	if tv.createNode == nil && create == nil {
		return
	}
	tv.createNode = create
	tv.dropRows()
	tv.stateChanged(tree.Layout)
}

// UpdateNode is the function that fills in an object of CreateNode, or nil.
//
// Since: 2.0
func (tv *TreeView) UpdateNode() func(id TreeViewNodeID, branch bool, node core.CanvasObject) {
	own.Check()
	return tv.updateNode
}

// SetUpdateNode sets the function that fills in an object of CreateNode for the
// node it is to show. With nil, a label gets the text of the node, and the row
// its icon.
//
// Since: 2.0
func (tv *TreeView) SetUpdateNode(update func(id TreeViewNodeID, branch bool, node core.CanvasObject)) {
	own.Check()
	if tv.updateNode == nil && update == nil {
		return
	}
	tv.updateNode = update
	tv.stateChanged(tree.Paint)
}

// ContextActions is the function that adds entries to the menu of a node, or nil.
//
// Since: 2.0
func (tv *TreeView) ContextActions() func(id TreeViewNodeID) []*bellui.MenuItem {
	own.Check()
	return tv.contextActions
}

// SetContextActions sets the function that adds entries to the menu of a node. It
// is called with the node each time, so what it offers can depend on that. Its
// entries come after Rename and Delete, with a separator between them. With nil,
// or when it returns none, the menu has only those two.
//
// Since: 2.0
func (tv *TreeView) SetContextActions(actions func(id TreeViewNodeID) []*bellui.MenuItem) {
	own.Check()
	if tv.contextActions == nil && actions == nil {
		return
	}
	tv.contextActions = actions
}

// OnSelected is the handler [TreeView.SetOnSelected] set, or nil.
//
// Since: 2.0
func (tv *TreeView) OnSelected() func(id TreeViewNodeID) {
	own.Check()
	return tv.onSelected
}

// SetOnSelected sets the one function to call with a node that was selected, in
// place of the one it had. It belongs to whoever makes the widget; other code
// uses [TreeView.AddSelectedListener].
//
// Since: 2.0
func (tv *TreeView) SetOnSelected(selected func(id TreeViewNodeID)) {
	own.Check()
	tv.onSelected = selected
}

// AddSelectedListener adds a function to call with a node that was selected,
// after the handler and the listeners added before. The function it returns
// removes it.
//
// Since: 2.0
func (tv *TreeView) AddSelectedListener(selected func(id TreeViewNodeID)) (remove func()) {
	own.Check()
	return tv.selectedListeners.Add(selected)
}

// OnUnselected is the handler [TreeView.SetOnUnselected] set, or nil.
//
// Since: 2.0
func (tv *TreeView) OnUnselected() func(id TreeViewNodeID) {
	own.Check()
	return tv.onUnselected
}

// SetOnUnselected sets the one function to call with a node that was unselected,
// in place of the one it had. It belongs to whoever makes the widget; other code
// uses [TreeView.AddUnselectedListener].
//
// Since: 2.0
func (tv *TreeView) SetOnUnselected(unselected func(id TreeViewNodeID)) {
	own.Check()
	tv.onUnselected = unselected
}

// AddUnselectedListener adds a function to call with a node that was unselected,
// after the handler and the listeners added before. The function it returns
// removes it.
//
// Since: 2.0
func (tv *TreeView) AddUnselectedListener(unselected func(id TreeViewNodeID)) (remove func()) {
	own.Check()
	return tv.unselectedListeners.Add(unselected)
}

// OnBranchOpened is the handler [TreeView.SetOnBranchOpened] set, or nil.
//
// Since: 2.0
func (tv *TreeView) OnBranchOpened() func(id TreeViewNodeID) {
	own.Check()
	return tv.onBranchOpened
}

// SetOnBranchOpened sets the one function to call with a branch that was opened,
// in place of the one it had. It belongs to whoever makes the widget; other code
// uses [TreeView.AddBranchOpenedListener].
//
// Since: 2.0
func (tv *TreeView) SetOnBranchOpened(branchOpened func(id TreeViewNodeID)) {
	own.Check()
	tv.onBranchOpened = branchOpened
}

// AddBranchOpenedListener adds a function to call with a branch that was opened,
// after the handler and the listeners added before. The function it returns
// removes it.
//
// Since: 2.0
func (tv *TreeView) AddBranchOpenedListener(branchOpened func(id TreeViewNodeID)) (remove func()) {
	own.Check()
	return tv.branchOpenedListeners.Add(branchOpened)
}

// OnBranchClosed is the handler [TreeView.SetOnBranchClosed] set, or nil.
//
// Since: 2.0
func (tv *TreeView) OnBranchClosed() func(id TreeViewNodeID) {
	own.Check()
	return tv.onBranchClosed
}

// SetOnBranchClosed sets the one function to call with a branch that was closed,
// in place of the one it had. It belongs to whoever makes the widget; other code
// uses [TreeView.AddBranchClosedListener].
//
// Since: 2.0
func (tv *TreeView) SetOnBranchClosed(branchClosed func(id TreeViewNodeID)) {
	own.Check()
	tv.onBranchClosed = branchClosed
}

// AddBranchClosedListener adds a function to call with a branch that was closed,
// after the handler and the listeners added before. The function it returns
// removes it.
//
// Since: 2.0
func (tv *TreeView) AddBranchClosedListener(branchClosed func(id TreeViewNodeID)) (remove func()) {
	own.Check()
	return tv.branchClosedListeners.Add(branchClosed)
}

// OnMoved is the handler [TreeView.SetOnMoved] set, or nil.
//
// Since: 2.0
func (tv *TreeView) OnMoved() func(id, newParentID TreeViewNodeID, index int) {
	own.Check()
	return tv.onMoved
}

// SetOnMoved sets the one function to call with a node that was moved, the parent
// it is in now and its place there, in place of the one it had. It belongs to
// whoever makes the widget; other code uses [TreeView.AddMovedListener].
//
// Since: 2.0
func (tv *TreeView) SetOnMoved(moved func(id, newParentID TreeViewNodeID, index int)) {
	own.Check()
	tv.onMoved = moved
}

// AddMovedListener adds a function to call with a node that was moved, the parent
// it is in now and its place there, after the handler and the listeners added
// before. The function it returns removes it.
//
// Since: 2.0
func (tv *TreeView) AddMovedListener(moved func(id, newParentID TreeViewNodeID, index int)) (remove func()) {
	own.Check()
	return tv.movedListeners.Add(moved)
}

// OnRenamed is the handler [TreeView.SetOnRenamed] set, or nil.
//
// Since: 2.0
func (tv *TreeView) OnRenamed() func(id TreeViewNodeID, newName string) {
	own.Check()
	return tv.onRenamed
}

// SetOnRenamed sets the one function to call with a node that was renamed and its
// new name, in place of the one it had. It belongs to whoever makes the widget;
// other code uses [TreeView.AddRenamedListener].
//
// Since: 2.0
func (tv *TreeView) SetOnRenamed(renamed func(id TreeViewNodeID, newName string)) {
	own.Check()
	tv.onRenamed = renamed
}

// AddRenamedListener adds a function to call with a node that was renamed and its
// new name, after the handler and the listeners added before. The function it
// returns removes it.
//
// Since: 2.0
func (tv *TreeView) AddRenamedListener(renamed func(id TreeViewNodeID, newName string)) (remove func()) {
	own.Check()
	return tv.renamedListeners.Add(renamed)
}

// OnDeleted is the handler [TreeView.SetOnDeleted] set, or nil.
//
// Since: 2.0
func (tv *TreeView) OnDeleted() func(id TreeViewNodeID) {
	own.Check()
	return tv.onDeleted
}

// SetOnDeleted sets the one function to call with a node that was deleted, in
// place of the one it had. It belongs to whoever makes the widget; other code
// uses [TreeView.AddDeletedListener].
//
// Since: 2.0
func (tv *TreeView) SetOnDeleted(deleted func(id TreeViewNodeID)) {
	own.Check()
	tv.onDeleted = deleted
}

// AddDeletedListener adds a function to call with a node that was deleted, after
// the handler and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (tv *TreeView) AddDeletedListener(deleted func(id TreeViewNodeID)) (remove func()) {
	own.Check()
	return tv.deletedListeners.Add(deleted)
}

// OnLoadMore is the handler [TreeView.SetOnLoadMore] set, or nil.
//
// Since: 2.0
func (tv *TreeView) OnLoadMore() func(parentID TreeViewNodeID) {
	own.Check()
	return tv.onLoadMore
}

// SetOnLoadMore sets the one function to call with a branch that is to get more
// nodes: one marked with SetHasMore, when it is opened or its end is reached, in
// place of the one it had. It belongs to whoever makes the widget; other code
// uses [TreeView.AddLoadMoreListener].
//
// Since: 2.0
func (tv *TreeView) SetOnLoadMore(loadMore func(parentID TreeViewNodeID)) {
	own.Check()
	asked := tv.loadsMore()
	tv.onLoadMore = loadMore
	tv.askForMore(asked)
}

// AddLoadMoreListener adds a function to call with a branch that is to get more
// nodes: one marked with SetHasMore, when it is opened or its end is reached,
// after the handler and the listeners added before. The function it returns
// removes it.
//
// Since: 2.0
func (tv *TreeView) AddLoadMoreListener(loadMore func(parentID TreeViewNodeID)) (remove func()) {
	own.Check()
	asked := tv.loadsMore()
	remove = tv.loadMoreListeners.Add(loadMore)
	tv.askForMore(asked)
	return remove
}

// fireSelected tells the handler and then the listeners.
func (tv *TreeView) fireSelected(id TreeViewNodeID) {
	if f := tv.onSelected; f != nil {
		f(id)
	}
	tv.selectedListeners.Each(func(selected func(id TreeViewNodeID)) { selected(id) })
}

// fireUnselected tells the handler and then the listeners.
func (tv *TreeView) fireUnselected(id TreeViewNodeID) {
	if f := tv.onUnselected; f != nil {
		f(id)
	}
	tv.unselectedListeners.Each(func(unselected func(id TreeViewNodeID)) { unselected(id) })
}

// fireBranchOpened tells the handler and then the listeners.
func (tv *TreeView) fireBranchOpened(id TreeViewNodeID) {
	if f := tv.onBranchOpened; f != nil {
		f(id)
	}
	tv.branchOpenedListeners.Each(func(branchOpened func(id TreeViewNodeID)) { branchOpened(id) })
}

// fireBranchClosed tells the handler and then the listeners.
func (tv *TreeView) fireBranchClosed(id TreeViewNodeID) {
	if f := tv.onBranchClosed; f != nil {
		f(id)
	}
	tv.branchClosedListeners.Each(func(branchClosed func(id TreeViewNodeID)) { branchClosed(id) })
}

// fireMoved tells the handler and then the listeners.
func (tv *TreeView) fireMoved(id, newParentID TreeViewNodeID, index int) {
	if f := tv.onMoved; f != nil {
		f(id, newParentID, index)
	}
	tv.movedListeners.Each(func(moved func(id, newParentID TreeViewNodeID, index int)) { moved(id, newParentID, index) })
}

// fireRenamed tells the handler and then the listeners.
func (tv *TreeView) fireRenamed(id TreeViewNodeID, newName string) {
	if f := tv.onRenamed; f != nil {
		f(id, newName)
	}
	tv.renamedListeners.Each(func(renamed func(id TreeViewNodeID, newName string)) { renamed(id, newName) })
}

// fireDeleted tells the handler and then the listeners.
func (tv *TreeView) fireDeleted(id TreeViewNodeID) {
	if f := tv.onDeleted; f != nil {
		f(id)
	}
	tv.deletedListeners.Each(func(deleted func(id TreeViewNodeID)) { deleted(id) })
}

// fireLoadMore tells the handler and then the listeners.
func (tv *TreeView) fireLoadMore(parentID TreeViewNodeID) {
	if f := tv.onLoadMore; f != nil {
		f(parentID)
	}
	tv.loadMoreListeners.Each(func(loadMore func(parentID TreeViewNodeID)) { loadMore(parentID) })
}

// loadsMore reports whether anything hears of a branch that is to get more nodes.
func (tv *TreeView) loadsMore() bool {
	return tv.onLoadMore != nil || !tv.loadMoreListeners.Empty()
}

// askForMore draws the tree when it has its first handler or listener for more
// nodes: the branches that wait for some are found then.
func (tv *TreeView) askForMore(asked bool) {
	if !asked && tv.loadsMore() {
		tv.stateChanged(tree.Paint)
	}
}

// markLoading notes that more nodes were asked for. Hold mu.
func (tv *TreeView) markLoading(id TreeViewNodeID) {
	if tv.loadingInProgress == nil {
		tv.loadingInProgress = make(map[TreeViewNodeID]bool)
	}
	tv.loadingInProgress[id] = true
}

// dropRows lets go of the rows, shown or kept for later, with the objects
// CreateNode made.
func (tv *TreeView) dropRows() {
	r := tv.contentRenderer()
	if r == nil {
		return
	}
	for _, item := range r.items {
		unfocusInside(tv.super(), item)
	}
	clear(r.items)
	r.branchPool.drain()
	r.leafPool.drain()
}

// === Data Model Methods ===

// AddNode adds a node as the last child of parentID.
// Use "" as parentID for root-level nodes.
func (tv *TreeView) AddNode(parentID TreeViewNodeID, node TreeViewNode) error {
	tv.mu.Lock()
	defer tv.mu.Unlock()
	return tv.addNodeInternal(parentID, node)
}

func (tv *TreeView) addNodeInternal(parentID TreeViewNodeID, node TreeViewNode) error {
	tv.makeNodeMap()
	if _, exists := tv.nodeMap[node.ID]; exists {
		return fmt.Errorf("node %q already exists", node.ID)
	}
	if parentID != "" {
		if _, ok := tv.nodeMap[parentID]; !ok {
			return fmt.Errorf("parent %q does not exist", parentID)
		}
	}

	n := &internalNode{
		TreeViewNode: node,
		parent:       parentID,
	}
	tv.nodeMap[node.ID] = n

	if parentID == "" {
		tv.rootChildren = append(tv.rootChildren, node.ID)
	} else {
		p := tv.nodeMap[parentID]
		p.children = append(p.children, node.ID)
	}
	return nil
}

// makeNodeMap makes the map of the nodes. A TreeView in an app's own widget
// comes without one.
func (tv *TreeView) makeNodeMap() {
	if tv.nodeMap == nil {
		tv.nodeMap = make(map[TreeViewNodeID]*internalNode)
	}
}

// InsertNode adds a node as a child of parentID at the given index.
func (tv *TreeView) InsertNode(parentID TreeViewNodeID, index int, node TreeViewNode) error {
	tv.mu.Lock()
	defer tv.mu.Unlock()

	tv.makeNodeMap()
	if _, exists := tv.nodeMap[node.ID]; exists {
		return fmt.Errorf("node %q already exists", node.ID)
	}
	if parentID != "" {
		if _, ok := tv.nodeMap[parentID]; !ok {
			return fmt.Errorf("parent %q does not exist", parentID)
		}
	}

	n := &internalNode{
		TreeViewNode: node,
		parent:       parentID,
	}
	tv.nodeMap[node.ID] = n

	if parentID == "" {
		tv.rootChildren = insertAt(tv.rootChildren, index, node.ID)
	} else {
		p := tv.nodeMap[parentID]
		p.children = insertAt(p.children, index, node.ID)
	}
	return nil
}

// SetChildren replaces all children of parentID with the given nodes.
func (tv *TreeView) SetChildren(parentID TreeViewNodeID, nodes []TreeViewNode) {
	tv.mu.Lock()
	defer tv.mu.Unlock()

	tv.makeNodeMap()
	// Remove old children recursively
	var oldChildren []TreeViewNodeID
	if parentID == "" {
		oldChildren = tv.rootChildren
	} else if p, ok := tv.nodeMap[parentID]; ok {
		oldChildren = p.children
	}
	for _, cid := range oldChildren {
		tv.removeNodeRecursive(cid)
	}

	// Add new children
	ids := make([]TreeViewNodeID, 0, len(nodes))
	for _, n := range nodes {
		in := &internalNode{
			TreeViewNode: n,
			parent:       parentID,
		}
		tv.nodeMap[n.ID] = in
		ids = append(ids, n.ID)
	}

	if parentID == "" {
		tv.rootChildren = ids
	} else if p, ok := tv.nodeMap[parentID]; ok {
		p.children = ids
	}
}

// RemoveNode removes a node and all its descendants.
func (tv *TreeView) RemoveNode(id TreeViewNodeID) {
	tv.mu.Lock()
	defer tv.mu.Unlock()

	n, ok := tv.nodeMap[id]
	if !ok {
		return
	}

	// Remove from parent's children
	if n.parent == "" {
		tv.rootChildren = removeFrom(tv.rootChildren, id)
	} else if p, ok := tv.nodeMap[n.parent]; ok {
		p.children = removeFrom(p.children, id)
	}

	tv.removeNodeRecursive(id)
}

func (tv *TreeView) removeNodeRecursive(id TreeViewNodeID) {
	n, ok := tv.nodeMap[id]
	if !ok {
		return
	}
	for _, cid := range n.children {
		tv.removeNodeRecursive(cid)
	}
	delete(tv.nodeMap, id)
	delete(tv.open, id)
}

// UpdateNodeData updates the Text, Icon, and Data of an existing node.
func (tv *TreeView) UpdateNodeData(id TreeViewNodeID, node TreeViewNode) {
	tv.mu.Lock()
	defer tv.mu.Unlock()

	if n, ok := tv.nodeMap[id]; ok {
		n.Text = node.Text
		n.Icon = node.Icon
		n.Data = node.Data
	}
}

// GetNode returns a copy of the TreeViewNode for the given ID.
func (tv *TreeView) GetNode(id TreeViewNodeID) (TreeViewNode, bool) {
	tv.mu.RLock()
	defer tv.mu.RUnlock()

	n, ok := tv.nodeMap[id]
	if !ok {
		return TreeViewNode{}, false
	}
	return n.TreeViewNode, true
}

// ChildIDs returns the ordered list of child IDs for the given parent.
func (tv *TreeView) ChildIDs(parentID TreeViewNodeID) []TreeViewNodeID {
	tv.mu.RLock()
	defer tv.mu.RUnlock()

	if parentID == "" {
		result := make([]TreeViewNodeID, len(tv.rootChildren))
		copy(result, tv.rootChildren)
		return result
	}
	if n, ok := tv.nodeMap[parentID]; ok {
		result := make([]TreeViewNodeID, len(n.children))
		copy(result, n.children)
		return result
	}
	return nil
}

// IsBranch returns true if the node has children or hasMore is set.
func (tv *TreeView) IsBranch(id TreeViewNodeID) bool {
	tv.mu.RLock()
	defer tv.mu.RUnlock()

	n, ok := tv.nodeMap[id]
	if !ok {
		return false
	}
	return len(n.children) > 0 || n.hasMore
}

// SetHasMore marks a branch as having more children to load.
func (tv *TreeView) SetHasMore(parentID TreeViewNodeID, hasMore bool) {
	tv.mu.Lock()
	if n, ok := tv.nodeMap[parentID]; ok {
		n.hasMore = hasMore
	}
	if !hasMore {
		delete(tv.loadingInProgress, parentID)
	}
	tv.mu.Unlock()
	tv.Refresh()
}

// === Branch Control ===

// OpenBranch expands the branch with the given ID.
func (tv *TreeView) OpenBranch(id TreeViewNodeID) {
	tv.mu.Lock()
	if tv.open == nil {
		tv.open = make(map[TreeViewNodeID]bool)
	}
	tv.open[id] = true
	n, ok := tv.nodeMap[id]
	needsLoad := ok && n.hasMore && len(n.children) == 0 && !tv.loadingInProgress[id] && tv.loadsMore()
	if needsLoad {
		tv.markLoading(id)
	}
	tv.mu.Unlock()

	tv.fireBranchOpened(id)
	if needsLoad {
		tv.fireLoadMore(id)
	}
	tv.Refresh()
}

// CloseBranch collapses the branch with the given ID.
func (tv *TreeView) CloseBranch(id TreeViewNodeID) {
	tv.mu.Lock()
	if tv.open == nil {
		tv.open = make(map[TreeViewNodeID]bool)
	}
	tv.open[id] = false
	tv.mu.Unlock()

	tv.fireBranchClosed(id)
	tv.Refresh()
}

// ToggleBranch toggles the branch with the given ID.
func (tv *TreeView) ToggleBranch(id TreeViewNodeID) {
	if tv.IsBranchOpen(id) {
		tv.CloseBranch(id)
	} else {
		tv.OpenBranch(id)
	}
}

// IsBranchOpen returns true if the branch is expanded.
func (tv *TreeView) IsBranchOpen(id TreeViewNodeID) bool {
	if id == tv.root {
		return true
	}
	tv.mu.RLock()
	v := tv.open[id]
	tv.mu.RUnlock()
	return v
}

// OpenAllBranches expands all branches recursively.
func (tv *TreeView) OpenAllBranches() {
	tv.mu.Lock()
	if tv.open == nil {
		tv.open = make(map[TreeViewNodeID]bool)
	}
	for id, n := range tv.nodeMap {
		if len(n.children) > 0 || n.hasMore {
			tv.open[id] = true
		}
	}
	tv.mu.Unlock()
	tv.Refresh()
}

// CloseAllBranches collapses all branches.
func (tv *TreeView) CloseAllBranches() {
	tv.mu.Lock()
	tv.open = make(map[TreeViewNodeID]bool)
	tv.mu.Unlock()
	tv.Refresh()
}

// === Selection ===

// Select selects the node with the given ID.
func (tv *TreeView) Select(id TreeViewNodeID) {
	tv.mu.Lock()
	if tv.selected == id {
		tv.mu.Unlock()
		return
	}
	old := tv.selected
	tv.selected = id
	tv.mu.Unlock()

	if old != "" {
		tv.fireUnselected(old)
	}
	tv.fireSelected(id)
	tv.ScrollTo(id)
	tv.setItemFocus(id)
	tv.Refresh()
}

// Unselect deselects the node with the given ID.
func (tv *TreeView) Unselect(id TreeViewNodeID) {
	tv.mu.Lock()
	if tv.selected != id {
		tv.mu.Unlock()
		return
	}
	tv.selected = ""
	tv.mu.Unlock()

	tv.fireUnselected(id)
	tv.Refresh()
}

// UnselectAll clears all selection.
func (tv *TreeView) UnselectAll() {
	tv.mu.Lock()
	if tv.selected == "" {
		tv.mu.Unlock()
		return
	}
	old := tv.selected
	tv.selected = ""
	tv.mu.Unlock()

	tv.fireUnselected(old)
	tv.Refresh()
}

// Selected returns the currently selected node ID, or "" if none.
func (tv *TreeView) Selected() TreeViewNodeID {
	tv.mu.RLock()
	s := tv.selected
	tv.mu.RUnlock()
	return s
}

// === Scrolling ===

// ScrollTo scrolls to make the node with the given ID visible.
func (tv *TreeView) ScrollTo(id TreeViewNodeID) {
	tv.mu.RLock()
	_, ok := tv.nodeMap[id]
	tv.mu.RUnlock()
	if !ok {
		return
	}

	// Ensure all ancestors are open
	tv.openAncestors(id)

	if tv.scroller == nil {
		return
	}

	// Calculate Y position of the node
	y := tv.calculateNodeY(id)
	if y < 0 {
		return
	}

	viewport := tv.scroller.Size()
	if y < tv.offset.Y {
		tv.scrollToY(y)
	} else if y+tv.leafMinSize.Height > tv.offset.Y+viewport.Height {
		tv.scrollToY(y + tv.leafMinSize.Height - viewport.Height)
	}
}

// ScrollToTop scrolls to the top.
func (tv *TreeView) ScrollToTop() {
	if tv.scroller != nil {
		tv.scrollToY(0)
	}
}

// ScrollToBottom scrolls to the bottom.
func (tv *TreeView) ScrollToBottom() {
	if tv.scroller != nil {
		tv.scroller.ScrollToBottom()
	}
}

// ScrollToOffset scrolls to the given Y offset.
func (tv *TreeView) ScrollToOffset(offset float32) {
	if tv.scroller != nil {
		tv.scrollToY(offset)
	}
}

// scrollToY scrolls through the scroller, which clamps y and reports the move
// to offsetUpdated. Setting Offset.Y and refreshing did neither, so tv.offset,
// which the drop row and GetScrollOffset read, kept the old value (#1229).
func (tv *TreeView) scrollToY(y float32) {
	tv.scroller.ScrollToOffset(geo.NewPos(tv.scroller.Offset().X, y))
}

// GetScrollOffset returns the current Y scroll offset.
func (tv *TreeView) GetScrollOffset() float32 {
	return tv.offset.Y
}

// RefreshItem refreshes a single item.
func (tv *TreeView) RefreshItem(id TreeViewNodeID) {
	if r := cache.Renderer(tv.super()); r != nil {
		tvr := r.(*treeViewRenderer)
		tvr.content.refreshForID(id)
	}
}

// === Keyboard Navigation ===

// FocusGained is called when the TreeView gains focus.
func (tv *TreeView) FocusGained() {
	if tv.currentFocus == "" {
		tv.mu.RLock()
		if len(tv.rootChildren) > 0 {
			tv.currentFocus = tv.rootChildren[0]
		}
		tv.mu.RUnlock()
	}
	tv.focused = true
	tv.RefreshItem(tv.currentFocus)
}

// FocusLost is called when the TreeView loses focus.
func (tv *TreeView) FocusLost() {
	tv.focused = false
	tv.RefreshItem(tv.currentFocus)
}

// TypedRune is a no-op.
func (tv *TreeView) TypedRune(_ rune) {}

// TypedKey handles keyboard navigation.
func (tv *TreeView) TypedKey(ev *event.KeyEvent) {
	if tv.Disabled() {
		return
	}
	switch ev.Name {
	case event.KeyDown:
		tv.focusNext()
	case event.KeyUp:
		tv.focusPrevious()
	case towardChild(tv):
		tv.mu.RLock()
		n, ok := tv.nodeMap[tv.currentFocus]
		isBranch := ok && (len(n.children) > 0 || n.hasMore)
		tv.mu.RUnlock()
		if isBranch {
			if tv.IsBranchOpen(tv.currentFocus) {
				tv.focusNext() // Move into first child
			} else {
				tv.OpenBranch(tv.currentFocus)
			}
		}
	case towardParent(tv):
		tv.mu.RLock()
		n, ok := tv.nodeMap[tv.currentFocus]
		isBranch := ok && (len(n.children) > 0 || n.hasMore)
		parentID := ""
		if ok {
			parentID = n.parent
		}
		tv.mu.RUnlock()
		if isBranch && tv.IsBranchOpen(tv.currentFocus) {
			tv.CloseBranch(tv.currentFocus)
		} else if parentID != "" {
			tv.setItemFocus(parentID)
		}
	case event.KeySpace:
		if tv.currentFocus != "" {
			tv.Select(tv.currentFocus)
		}
	case event.KeyReturn:
		if tv.currentFocus != "" {
			tv.Select(tv.currentFocus)
		}
	case event.KeyDelete, event.KeyBackspace:
		tv.mu.RLock()
		sel := tv.selected
		tv.mu.RUnlock()
		if tv.allowDelete && sel != "" {
			tv.DeleteNode(sel)
		}
	}
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer.
func (tv *TreeView) CreateRenderer() core.WidgetRenderer {
	tv.ExtendBaseWidget(tv)
	c := newTreeViewContent(tv)
	s := widget.NewScroll(c)
	tv.scroller = s
	s.SetInert(tv.Disabled) // a disabled tree does not scroll (#1215)
	r := &treeViewRenderer{
		BaseRenderer: widget.NewBaseRenderer([]core.CanvasObject{s}),
		tree:         tv,
		content:      c,
		scroller:     s,
	}
	s.SetOnScrolled(tv.offsetUpdated)
	r.updateMinSizes()
	r.content.viewport = r.MinSize()
	return r
}

// MinSize returns the minimum size of this TreeView.
func (tv *TreeView) MinSize() geo.Size {
	tv.ExtendBaseWidget(tv)
	return tv.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (tv *TreeView) HeightForWidth(width float32) float32 {
	tv.ExtendBaseWidget(tv)
	return tv.BaseWidget.HeightForWidth(width)
}

// Resize handles size changes.
func (tv *TreeView) Resize(size geo.Size) {
	tv.BaseWidget.Resize(size)
}

// === Internal Helpers ===

func (tv *TreeView) offsetUpdated(pos geo.Position) {
	tv.offset = pos
	if r := cache.Renderer(tv.super()); r != nil {
		tvr := r.(*treeViewRenderer)
		tvr.content.refreshForID(onlyNewTreeViewNodesID)
	}
}

func (tv *TreeView) setItemFocus(id TreeViewNodeID) {
	old := tv.currentFocus
	tv.currentFocus = id
	if old != "" && old != id {
		tv.RefreshItem(old)
	}
	if id != "" {
		tv.RefreshItem(id)
	}
}

func (tv *TreeView) focusNext() {
	found := false
	tv.walkAll(func(uid, _ TreeViewNodeID, _ bool, _ int) {
		if found {
			return
		}
		if uid == tv.currentFocus {
			found = true
			return
		}
	})
	// Walk again to find the one after currentFocus
	next := ""
	foundCurrent := false
	tv.walkAll(func(uid, _ TreeViewNodeID, _ bool, _ int) {
		if next != "" {
			return
		}
		if foundCurrent {
			next = uid
			return
		}
		if uid == tv.currentFocus {
			foundCurrent = true
		}
	})
	if next != "" {
		tv.setItemFocus(next)
		tv.ScrollTo(next)
	}
}

func (tv *TreeView) focusPrevious() {
	prev := ""
	tv.walkAll(func(uid, _ TreeViewNodeID, _ bool, _ int) {
		if uid == tv.currentFocus {
			return
		}
		prev = uid
	})
	// Walk to find the node just before currentFocus
	prev = ""
	tv.walkAll(func(uid, _ TreeViewNodeID, _ bool, _ int) {
		if uid == tv.currentFocus {
			return // stop updating prev
		}
		prev = uid
	})
	if prev != "" {
		tv.setItemFocus(prev)
		tv.ScrollTo(prev)
	}
}

func (tv *TreeView) openAncestors(id TreeViewNodeID) {
	tv.mu.RLock()
	n, ok := tv.nodeMap[id]
	tv.mu.RUnlock()
	if !ok {
		return
	}
	if n.parent != "" {
		tv.openAncestors(n.parent)
		tv.mu.Lock()
		if tv.open == nil {
			tv.open = make(map[TreeViewNodeID]bool)
		}
		tv.open[n.parent] = true
		tv.mu.Unlock()
	}
}

func (tv *TreeView) calculateNodeY(targetID TreeViewNodeID) float32 {
	th := tv.Theme()
	pad := th.Size(theme.SizeNamePadding)
	y := float32(0)
	found := float32(-1)

	tv.walkAll(func(uid, _ TreeViewNodeID, isBranch bool, depth int) {
		if found >= 0 {
			return
		}
		if tv.root == "" && uid == "" {
			return
		}
		if y > 0 {
			y += pad // separator space
		}
		if uid == targetID {
			found = y
			return
		}
		m := tv.leafMinSize
		if isBranch {
			m = tv.branchMinSize
		}
		y += m.Height
	})
	return found
}

// walkAll walks all open nodes in pre-order DFS.
func (tv *TreeView) walkAll(fn func(uid, parentID TreeViewNodeID, isBranch bool, depth int)) {
	tv.mu.RLock()
	defer tv.mu.RUnlock()
	tv.walkChildren("", tv.rootChildren, 0, fn)
}

func (tv *TreeView) walkChildren(parentID TreeViewNodeID, children []TreeViewNodeID, depth int, fn func(uid, parentID TreeViewNodeID, isBranch bool, depth int)) {
	for _, cid := range children {
		n, ok := tv.nodeMap[cid]
		if !ok {
			continue
		}
		isBranch := len(n.children) > 0 || n.hasMore
		fn(cid, parentID, isBranch, depth)
		if isBranch && tv.open[cid] {
			tv.walkChildren(cid, n.children, depth+1, fn)
		}
	}
}

// isDescendantOf checks if candidateDescendant is a descendant of candidateAncestor.
func (tv *TreeView) isDescendantOf(candidateDescendant, candidateAncestor TreeViewNodeID) bool {
	tv.mu.RLock()
	defer tv.mu.RUnlock()

	for id := candidateDescendant; id != ""; {
		n, ok := tv.nodeMap[id]
		if !ok {
			return false
		}
		if n.parent == candidateAncestor {
			return true
		}
		id = n.parent
	}
	return false
}

// MoveNode moves a node to a new parent at the given index. Emits OnMoved.
func (tv *TreeView) MoveNode(id, newParentID TreeViewNodeID, index int) {
	tv.mu.Lock()
	n, ok := tv.nodeMap[id]
	if !ok {
		tv.mu.Unlock()
		return
	}

	// Remove from old parent
	if n.parent == "" {
		tv.rootChildren = removeFrom(tv.rootChildren, id)
	} else if p, ok := tv.nodeMap[n.parent]; ok {
		p.children = removeFrom(p.children, id)
	}

	// Insert at new parent
	n.parent = newParentID
	if newParentID == "" {
		tv.rootChildren = insertAt(tv.rootChildren, index, id)
	} else if p, ok := tv.nodeMap[newParentID]; ok {
		p.children = insertAt(p.children, index, id)
	}
	tv.mu.Unlock()

	tv.fireMoved(id, newParentID, index)
	tv.Refresh()
}

// RenameNode updates a node's text. Emits OnRenamed.
func (tv *TreeView) RenameNode(id TreeViewNodeID, newName string) {
	tv.mu.Lock()
	if n, ok := tv.nodeMap[id]; ok {
		n.Text = newName
	}
	tv.mu.Unlock()

	tv.fireRenamed(id, newName)
	tv.RefreshItem(id)
}

// BeginRename starts inline rename of a node, putting the row into the same
// editor a double-click or the context menu's Rename entry opens. Use it for a
// host-supplied menu item or toolbar button that should rename the way the
// built-in gesture does — [TreeView.RenameNode] writes the new text straight
// into the model, which is the wrong tool when the user is meant to type it.
//
// Ancestors are opened and the row scrolled into view first. A node added a
// moment earlier has no row yet, so the rename is held until the row exists and
// applied then; it is dropped if the row never appears. AllowRename gates the
// user's own rename gestures and does not apply here: calling this is the
// application asking for the editor. A disabled tree opens no editor.
//
// Since: 1.0
func (tv *TreeView) BeginRename(id TreeViewNodeID) {
	if tv.Disabled() {
		return // an editor the user cannot type in is no rename (#1215)
	}
	tv.mu.RLock()
	_, known := tv.nodeMap[id]
	tv.mu.RUnlock()
	if !known {
		return
	}

	tv.armPendingRename(id)
	tv.ScrollTo(id)

	// ScrollTo may have laid the tree out again already, in which case the row
	// exists and the layout hook has taken the request. Otherwise start it here
	// if the row is there, and leave it armed if it is not.
	if item := tv.itemForID(id); item != nil {
		switch taken := tv.takePendingRename(); taken {
		case id:
			item.startRename()
		case "":
			// The layout hook already started this rename.
		default:
			// A reentrant BeginRename superseded this one — ScrollTo fires
			// OnBranchOpened, and host code there may ask for another node.
			// The newest request wins; leave it armed.
			tv.armPendingRename(taken)
		}
	}
}

// itemForID returns the row currently rendering a node, or nil when the node
// is scrolled out of view, inside a closed branch, or not laid out yet.
func (tv *TreeView) itemForID(id TreeViewNodeID) *treeViewItem {
	return tv.items()[id]
}

// armPendingRename records a rename to start as soon as the node has a row.
func (tv *TreeView) armPendingRename(id TreeViewNodeID) {
	tv.mu.Lock()
	tv.pendingRename = id
	tv.mu.Unlock()
}

// takePendingRename returns and clears any rename [TreeView.BeginRename] could
// not start because the row did not exist yet.
func (tv *TreeView) takePendingRename() TreeViewNodeID {
	tv.mu.Lock()
	defer tv.mu.Unlock()

	id := tv.pendingRename
	tv.pendingRename = ""
	return id
}

// DeleteNode removes a node. Emits OnDeleted.
func (tv *TreeView) DeleteNode(id TreeViewNodeID) {
	tv.RemoveNode(id)
	tv.fireDeleted(id)
	tv.Refresh()
}

// Disable stops the tree taking input (see [TreeView]). A node drag in
// progress ends where it started, and an open rename editor closes without
// writing anything back.
func (tv *TreeView) Disable() {
	onMain(func() {
		if tv.Disabled() {
			return
		}
		tv.cancelDrag()
		tv.armPendingRename("")
		for _, item := range tv.items() {
			item.cancelRename()
		}
		tv.DisableableWidget.Disable()
	})
}

// items returns the rows the tree is showing, or nil before it is drawn. It
// builds no renderer: Disable runs before the first draw too.
func (tv *TreeView) items() map[TreeViewNodeID]*treeViewItem {
	if r := tv.contentRenderer(); r != nil {
		return r.items
	}
	return nil
}

// contentRenderer returns the renderer of the rows, or nil before the tree is
// drawn.
func (tv *TreeView) contentRenderer() *treeViewContentRenderer {
	cached, _ := cache.CachedRenderer(tv.super())
	shown, ok := cached.(*treeViewRenderer)
	if !ok {
		return nil
	}
	cached, _ = cache.CachedRenderer(shown.content)
	r, _ := cached.(*treeViewContentRenderer)
	return r
}

// === Drag handling ===

// cancelDrag ends a node drag in progress without moving the node.
func (tv *TreeView) cancelDrag() {
	if !tv.dragActive {
		return
	}
	tv.dropTarget = dropPosition{}
	tv.finalizeDrag()
}

func (tv *TreeView) handleDrag(sourceID TreeViewNodeID, e *event.DragEvent) {
	if !tv.dragActive {
		tv.dragSourceID = sourceID
		tv.dragActive = true
	}

	// Calculate which node the cursor is over. e.AbsolutePosition is in
	// canvas coordinates and the rows in the tree's content, so take off where
	// the tree sits on the canvas, then add the scroll (#1229).
	th := tv.Theme()
	pad := th.Size(theme.SizeNamePadding)
	treeY := bellui.CurrentApp().Driver().AbsolutePositionForObject(tv.super()).Y
	mouseY := tv.offset.Y + e.AbsolutePosition.Y - treeY

	// Walk visible nodes to find drop target
	y := float32(0)
	newDrop := dropPosition{}

	tv.walkAll(func(uid, parentID TreeViewNodeID, isBranch bool, depth int) {
		if newDrop.targetID != "" {
			return // already found
		}
		if y > 0 {
			y += pad
		}
		m := tv.leafMinSize
		if isBranch {
			m = tv.branchMinSize
		}
		nodeTop := y
		nodeBottom := y + m.Height

		if mouseY >= nodeTop && mouseY <= nodeBottom {
			// Cursor is over this node
			if uid == tv.dragSourceID {
				y += m.Height
				return // can't drop on self
			}
			// Validate: can't drop into own descendant
			if tv.isDescendantOf(uid, tv.dragSourceID) {
				y += m.Height
				return
			}

			third := m.Height / 3
			if tv.allowReparent && isBranch && mouseY > nodeTop+third && mouseY < nodeBottom-third {
				newDrop = dropPosition{targetID: uid, location: dropInside}
			} else if mouseY < nodeTop+m.Height/2 {
				newDrop = dropPosition{targetID: uid, location: dropBefore}
			} else {
				newDrop = dropPosition{targetID: uid, location: dropAfter}
			}
		}
		y += m.Height
	})

	if newDrop != tv.dropTarget {
		tv.dropTarget = newDrop
		tv.updateDropIndicator()
	}
}

func (tv *TreeView) finalizeDrag() {
	if !tv.dragActive {
		return
	}
	defer func() {
		tv.dragActive = false
		tv.dragSourceID = ""
		tv.dropTarget = dropPosition{}
		tv.hideDropIndicator()
		tv.Refresh()
	}()

	drop := tv.dropTarget
	if drop.targetID == "" {
		return
	}

	tv.mu.RLock()
	targetNode, targetOK := tv.nodeMap[drop.targetID]
	sourceNode, sourceOK := tv.nodeMap[tv.dragSourceID]
	tv.mu.RUnlock()
	if !targetOK || !sourceOK {
		return
	}

	switch drop.location {
	case dropInside:
		if !tv.allowReparent {
			return
		}
		// Move source as last child of target
		tv.MoveNode(tv.dragSourceID, drop.targetID, len(targetNode.children))
		tv.mu.Lock()
		if tv.open == nil {
			tv.open = make(map[TreeViewNodeID]bool)
		}
		tv.open[drop.targetID] = true
		tv.mu.Unlock()

	case dropBefore, dropAfter:
		newParent := targetNode.parent
		sameParent := sourceNode.parent == newParent

		if sameParent && !tv.allowReorder {
			return
		}
		if !sameParent && !tv.allowReparent {
			return
		}

		// Find index of target in its parent's children
		tv.mu.RLock()
		var siblings []TreeViewNodeID
		if newParent == "" {
			siblings = tv.rootChildren
		} else if p, ok := tv.nodeMap[newParent]; ok {
			siblings = p.children
		}
		tv.mu.RUnlock()

		idx := 0
		for i, cid := range siblings {
			if cid == drop.targetID {
				idx = i
				break
			}
		}
		if drop.location == dropAfter {
			idx++
		}
		// Adjust index if source is before target in same parent
		if sameParent {
			for i, cid := range siblings {
				if cid == tv.dragSourceID && i < idx {
					idx--
					break
				}
			}
		}

		tv.MoveNode(tv.dragSourceID, newParent, idx)
	}
}

func (tv *TreeView) updateDropIndicator() {
	if r := cache.Renderer(tv.super()); r != nil {
		tvr := r.(*treeViewRenderer)
		if cr := cache.Renderer(tvr.content); cr != nil {
			tcr := cr.(*treeViewContentRenderer)
			tcr.showDropIndicator(tv.dropTarget, tv)
		}
	}
}

func (tv *TreeView) hideDropIndicator() {
	if r := cache.Renderer(tv.super()); r != nil {
		tvr := r.(*treeViewRenderer)
		if cr := cache.Renderer(tvr.content); cr != nil {
			tcr := cr.(*treeViewContentRenderer)
			tcr.hideDropIndicator()
		}
	}
}

// === Slice helpers ===

func insertAt(slice []TreeViewNodeID, index int, id TreeViewNodeID) []TreeViewNodeID {
	if index < 0 {
		index = 0
	}
	if index >= len(slice) {
		return append(slice, id)
	}
	slice = append(slice, "")
	copy(slice[index+1:], slice[index:])
	slice[index] = id
	return slice
}

func removeFrom(slice []TreeViewNodeID, id TreeViewNodeID) []TreeViewNodeID {
	for i, s := range slice {
		if s == id {
			return append(slice[:i], slice[i+1:]...)
		}
	}
	return slice
}
