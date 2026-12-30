package container

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/same"
	intTheme "github.com/belluikit/bellui/v2/internal/theme"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/widget"
)

// ThemeOverride is a container where the child widgets are themed by the specified theme.
// Containers will be traversed and all child widgets will reflect the theme in this container.
// This should be used sparingly to avoid a jarring user experience.
//
// Since: 1.0
type ThemeOverride struct {
	widget.BaseWidget

	content      core.CanvasObject
	contentTheme bellui.Theme

	holder *bellui.Container

	mobile bool
}

// NewThemeOverride provides a container where the child widgets are themed by the specified theme.
// Containers will be traversed and all child widgets will reflect the theme in this container.
// This should be used sparingly to avoid a jarring user experience.
//
// Items added to the content later, at any depth, take the theme too.
//
// Since: 1.0
func NewThemeOverride(obj core.CanvasObject, th bellui.Theme) *ThemeOverride {
	t := &ThemeOverride{content: obj, contentTheme: th, holder: NewStack(obj)}
	t.ExtendBaseWidget(t)

	t.override()
	obj.Refresh() // required as the widgets passed in could have been initially rendered with default theme
	return t
}

// override gives what the holder holds the theme. It is the holder's and not
// the content's, so content that is replaced or moved elsewhere leaves it.
func (t *ThemeOverride) override() {
	cache.OverrideTheme(t.holder, addFeatures(t.contentTheme, t))
}

// Content returns what is themed.
//
// Since: 2.0
func (t *ThemeOverride) Content() core.CanvasObject {
	own.Check()
	return t.content
}

// SetContent changes what is themed. Setting the content it has already does
// nothing.
//
// Since: 2.0
func (t *ThemeOverride) SetContent(content core.CanvasObject) {
	own.Check()
	if t.content == content {
		return
	}
	t.content = content
	t.Refresh()
}

// ContentTheme returns the theme the content is given. Theme, as on every
// widget, is the theme in effect where the ThemeOverride itself is.
//
// Since: 2.0
func (t *ThemeOverride) ContentTheme() bellui.Theme {
	own.Check()
	return t.contentTheme
}

// SetContentTheme changes the theme the content is given. Setting the theme it
// has already does nothing. After a change inside that theme, call Refresh.
//
// Since: 2.0
func (t *ThemeOverride) SetContentTheme(th bellui.Theme) {
	own.Check()
	if same.Value(t.contentTheme, th) {
		return
	}
	t.contentTheme = th
	t.Refresh()
}

func (t *ThemeOverride) CreateRenderer() core.WidgetRenderer {
	t.override()

	return &overrideRenderer{parent: t, objs: []core.CanvasObject{t.holder}}
}

func (t *ThemeOverride) Refresh() {
	if kids.Of(t.holder)[0] != t.content {
		kids.SetAt(t.holder, 0, t.content)
		t.holder.Refresh()
	}

	t.override()
	t.content.Refresh()
	t.BaseWidget.Refresh()
}

// SetDeviceIsMobile allows a ThemeOverride container to shape the contained widgets as a mobile device.
// This will impact containers such as AppTabs and DocTabs, and more in the future, to display a layout
// that would automatically be used for a mobile device runtime.
//
// Since: 1.0
func (t *ThemeOverride) SetDeviceIsMobile(on bool) {
	t.mobile = on
	tree.ResetHeights() // tabs inside ask for it
	t.BaseWidget.Refresh()
}

type featureTheme struct {
	bellui.Theme

	over *ThemeOverride
}

func addFeatures(th bellui.Theme, o *ThemeOverride) bellui.Theme {
	return &featureTheme{Theme: th, over: o}
}

func (f *featureTheme) DeviceIsMobile() bool {
	return f.over.mobile
}

func (f *featureTheme) RenderStyle() intTheme.RenderStyle {
	if rs, ok := f.Theme.(intTheme.RenderStyleTheme); ok {
		return rs.RenderStyle()
	}
	return intTheme.RenderStyleClassic
}

type overrideRenderer struct {
	parent *ThemeOverride

	objs []core.CanvasObject
}

func (r *overrideRenderer) Destroy() {
}

func (r *overrideRenderer) Layout(s geo.Size) {
	intTheme.PushRenderingTheme(r.parent.contentTheme)
	defer intTheme.PopRenderingTheme()

	r.parent.holder.Resize(s)
}

func (r *overrideRenderer) MinSize() geo.Size {
	intTheme.PushRenderingTheme(r.parent.contentTheme)
	defer intTheme.PopRenderingTheme()

	return r.parent.content.MinSize()
}

func (r *overrideRenderer) HeightForWidth(width float32) float32 {
	intTheme.PushRenderingTheme(r.parent.contentTheme)
	defer intTheme.PopRenderingTheme()

	return r.parent.content.HeightForWidth(width)
}

func (r *overrideRenderer) WidthForHeight(height float32) float32 {
	intTheme.PushRenderingTheme(r.parent.contentTheme)
	defer intTheme.PopRenderingTheme()

	if f, ok := r.parent.content.(core.WidthForHeighter); ok {
		return f.WidthForHeight(height)
	}
	return 0
}

func (r *overrideRenderer) Objects() []core.CanvasObject {
	return r.objs
}

func (r *overrideRenderer) Refresh() {
}
