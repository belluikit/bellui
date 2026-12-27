package driver

import (
	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/internal/tree"
	"github.com/belluikit/bellui/internal/uidir"
)

// treeDirection is what the scopes above n set, read through its parents and
// kept on them while at stays the same.
func treeDirection(n *tree.Node, at uint64) (uidir.Scope, bool) {
	if n.DirAt != at {
		var s uidir.Scope
		in := false
		if p := n.Parent(); p != nil {
			s, in = treeDirection(p, at)
			if own, ok := scopeOf(p.Obj()); ok {
				s, in = own.Within(s), true
			}
		}
		n.DirAt, n.Dir, n.Text, n.DirIn = at, int(s.Dir), int(s.Text), in
	}
	return uidir.Scope{Dir: bellui.Direction(n.Dir), Text: bellui.Direction(n.Text)}, n.DirIn
}
