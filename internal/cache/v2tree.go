package cache

import (
	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/internal/tree"
)

func init() {
	tree.Children = func(o core.CanvasObject) []core.CanvasObject {
		switch c := o.(type) {
		case *bellui.Container:
			return c.Objects
		case core.Widget:
			if r, ok := PeekRenderer(c); ok && r != nil {
				return r.Objects()
			}
		}
		return nil
	}
}

func treeScope(o core.CanvasObject) *overrideScope {
	s, _ := tree.ThemeOf(o).(*overrideScope)
	return s
}

// treeOverride starts scope s at o. owner, if any, ends the one it had elsewhere.
func treeOverride(o core.CanvasObject, s *overrideScope, owner core.CanvasObject) {
	if _, ok := o.(interface{ SetDeviceIsMobile(bool) }); ok {
		return
	}
	ResetThemeCaches()
	n := tree.SetTheme(o, s)
	if owner == nil {
		return
	}
	if on := tree.Of(owner); on != nil {
		if was := on.Themed; was != nil && was != n {
			tree.SetTheme(was.Obj(), nil)
		}
		on.Themed = n
	}
}

// OverrideCanvasTheme gives everything on c its own theme; nil ends that.
func OverrideCanvasTheme(c core.Canvas, th bellui.Theme) {
	ResetThemeCaches()
	if th == nil {
		tree.SetCanvasTheme(c, nil)
		return
	}
	tree.SetCanvasTheme(c, newScope(th))
}
