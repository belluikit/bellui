package cache

import (
	"strconv"
	"sync/atomic"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/tree"
)

var overrideCount atomic.Uint64

// themeScope is a theme for part of a screen, as the object tree holds it.
type themeScope struct {
	th      bellui.Theme
	cacheID string
}

func scopeOf(o core.CanvasObject) *themeScope {
	t := tree.ThemeOf(o)
	if t == nil {
		return nil
	}
	return t.Value.(*themeScope)
}

// OverrideTheme makes o, and what it holds now or later, use th and not the
// app's theme. An override further in wins there. Called again, it replaces
// the theme, and what is drawn or measured under the old one is dropped.
//
// Since: 1.0
func OverrideTheme(o core.CanvasObject, th bellui.Theme) {
	dropMeasured() // and no kept heights: SetTheme sees to those it touches
	id := overrideCount.Add(1)
	tree.SetTheme(o, &tree.Theme{ID: id, Value: &themeScope{th: th, cacheID: strconv.FormatUint(id, 10)}})
}

// OverrideCanvasTheme makes everything on c use th and not the app's theme,
// pop-ups included, or with nil the app's again.
func OverrideCanvasTheme(c core.Canvas, th bellui.Theme) {
	ResetThemeCaches()
	if th == nil {
		tree.SetCanvasTheme(c, nil)
		return
	}
	id := overrideCount.Add(1)
	tree.SetCanvasTheme(c, &tree.Theme{ID: id, Value: &themeScope{th: th, cacheID: strconv.FormatUint(id, 10)}})
}

// CanvasTheme is the theme OverrideCanvasTheme gave c, or nil.
func CanvasTheme(c core.Canvas) bellui.Theme {
	if t := tree.ThemeOfCanvas(c); t != nil {
		return t.Value.(*themeScope).th
	}
	return nil
}

// OverrideThemeMatchingScope gives o, made for parent and not placed yet, the
// theme override parent is in, and reports whether it is in one. Placing o
// settles which it is in from then on.
func OverrideThemeMatchingScope(o, parent core.CanvasObject) bool {
	if tree.ThemeOf(parent) == nil {
		return false
	}
	tree.MadeFor(o, parent)
	return true
}

// WidgetScopeID names the theme override o is in, for a cache key. It is empty
// when o is in none.
func WidgetScopeID(o core.CanvasObject) string {
	if s := scopeOf(o); s != nil {
		return s.cacheID
	}
	return ""
}

// WidgetTheme is the theme of the override o is in, or nil.
func WidgetTheme(o core.CanvasObject) bellui.Theme {
	if s := scopeOf(o); s != nil {
		return s.th
	}
	return nil
}
