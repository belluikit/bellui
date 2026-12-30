package chart

import (
	"image/color"
	"math"
	"reflect"
	"slices"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/theme"

	"github.com/belluikit/bellui/x/charts/v2/animate"
	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/component"
	"github.com/belluikit/bellui/x/charts/v2/coord"
	"github.com/belluikit/bellui/x/charts/v2/interact"
	"github.com/belluikit/bellui/x/charts/v2/internal/barlayout"
	"github.com/belluikit/bellui/x/charts/v2/internal/heatgrid"
	"github.com/belluikit/bellui/x/charts/v2/internal/pool"
	"github.com/belluikit/bellui/x/charts/v2/internal/ripple"
	"github.com/belluikit/bellui/x/charts/v2/series"
	"github.com/belluikit/bellui/x/charts/v2/style"
)

// renderState holds per-render interaction state that is atomically published
// from the renderer to the Chart under a single lock acquisition.
type renderState struct {
	hitTester        *interact.HitTester
	legendLayout     *component.LegendLayout
	seriesColors     map[int]color.Color
	zoomButtons      *component.ZoomButtonsLayout
	toolboxLayout    *component.ToolboxLayout
	breadcrumbLayout *component.BreadcrumbLayout
	coordSystems     []coord.System // for PixelToData in gesture handlers
	plotRect         coord.Rect     // plot area bounds
	lying            bool           // the axis tooltip goes by the Y axis
	rtl              bool           // laid out right to left: the chrome is mirrored (#1758)
	width            float32        // the chart's width, across which the chrome is mirrored
}

// layoutResult holds the outputs of the layout-computation phase of rebuild().
type layoutResult struct {
	plotRect         coord.Rect
	grid             Grid // the margins plotRect was laid out in
	titleObjs        []core.CanvasObject
	breadcrumbObjs   []core.CanvasObject
	legendObjs       []core.CanvasObject
	legendLayout     *component.LegendLayout
	breadcrumbLayout *component.BreadcrumbLayout
	drawingToolsTop  float32 // where the toolbox's drawing tools start below grid.Top
}

// cachedRanges stores pre-computed data ranges to avoid re-scanning
// all series data on every render (animation frames, hover, etc.).
type cachedRanges struct {
	xMin, xMax  float64
	yRanges     []yRange
	stackTotals map[string][]float64
}

type yRange struct{ min, max float64 }

// chartRenderer implements core.WidgetRenderer for the Chart widget.
type chartRenderer struct {
	// laidOut and layoutSize remember the last Layout, so a Layout at the
	// same size does not rebuild (see Layout).
	laidOut    bool
	layoutSize geo.Size

	chart      *Chart
	objects    []core.CanvasObject
	textColor  color.Color // the theme's foreground, for series labels (RenderContext.TextColor)
	rtl        bool        // the last full rebuild ran right to left (#1758)
	rebuilding bool        // re-entrancy guard to prevent refresh feedback loops
	pool       *pool.ObjectPool

	// Cached state for partial re-rendering (tooltip/brush-only updates).
	// On mouse-move events, only the interactive layer is rebuilt — the
	// base objects (background, axes, series, overlays, legend, controls)
	// are reused from the last full rebuild.
	cachedBaseObjs     []core.CanvasObject
	drawn              []series.Series // the series as the last full rebuild drew them (seriesToDraw)
	cachedSeriesColors map[int]color.Color
	cachedTooltipCfg   *component.TooltipConfig
	cachedPlotArea     component.PlotArea
	cachedYAxisSeries  map[int]pointerYAxis // where each series' Y axis is drawn, when not at the plot's left edge (see pointerPlotArea)
	cachedPalette      []color.Color
	cachedSize         geo.Size
	hasCachedBase      bool

	// builtTheme and builtVariant are what the last full rebuild drew with.
	// A theme change only calls Refresh, with no dirty flag set, so Refresh
	// compares them with the current ones to notice it (#1381).
	builtTheme   bellui.Theme
	builtVariant bellui.ThemeVariant
	hasBuiltLook bool

	// visualMap and decal are the option's, of the rebuild under way.
	visualMap []component.VisualMapConfig
	decal     *component.DecalConfig

	// ripples are the rings of the last full rebuild, which rippleTick moves
	// while there are any (EffectScatterSeries.AnimateRipple).
	ripples     *ripple.Set
	rippleTick  *bellui.Animation
	rippleStart time.Time
}

func newChartRenderer(c *Chart) *chartRenderer {
	r := &chartRenderer{chart: c, pool: pool.New()}
	c.mu.Lock()
	c.pendingDirty = dirtyFull
	c.mu.Unlock()
	r.Refresh()
	return r
}

// Layout rebuilds the chart only when its size changed. A rebuild replaces
// every child object, and the canvas lays the chart out again when its
// children change — so rebuilding on every Layout made a loop that rebuilt
// every chart on every frame. For 3D charts each rebuild is a new Scene3D with
// a new GPU texture, which ran a phone's browser out of GPU memory in seconds
// (#396). Content changes go through Refresh and its dirty flags.
func (r *chartRenderer) Layout(size geo.Size) {
	if r.laidOut && size == r.layoutSize {
		return
	}
	r.laidOut, r.layoutSize = true, size
	r.fullRebuild(size)
}

// seriesRenderContext builds the context every series renderer receives, so the
// wiring common to all three render sites — the object pool, the animation
// state and the asynchronous-repaint seam — is declared once.
func (r *chartRenderer) seriesRenderContext(s series.Series, coordSys coord.System, plotRect coord.Rect,
	c color.Color, idx int, animActive bool, animProgress float32,
) series.RenderContext {
	return series.RenderContext{
		Series:       s,
		Coord:        coordSys,
		Viewport:     plotRect,
		Color:        c,
		SeriesIndex:  idx,
		Animate:      animActive,
		AnimProgress: animProgress,
		Pool:         r.pool,
		TextColor:    r.textColor,
		Ripples:      r.ripples,
		Items:        r.itemStyles(idx),
		Invalidate:   r.invalidate,
	}
}

// invalidate requests a full re-render from off the render goroutine. It is
// handed to series renderers as RenderContext.Invalidate so an asynchronous
// loader (the choropleth's GeoJSON fetch) can draw its data as soon as it
// arrives, rather than waiting for an unrelated refresh.
func (r *chartRenderer) invalidate() {
	c := r.chart
	bellui.Do(func() { c.refreshDirty(dirtyFull) })
}

func (r *chartRenderer) MinSize() geo.Size {
	return r.chart.MinSize()
}

func (r *chartRenderer) Objects() []core.CanvasObject {
	return r.objects
}

func (r *chartRenderer) Refresh() {
	size := r.chart.Size()

	// Consume pending dirty flags.
	r.chart.mu.Lock()
	dirty := r.chart.pendingDirty
	r.chart.pendingDirty = 0
	animActive := r.chart.animCtrl.Active
	r.chart.mu.Unlock()

	// A theme change (variant flip or a replaced theme) sets no dirty flag:
	// the theme walk just calls Refresh. Rebuild if the look changed.
	if r.lookChanged() {
		dirty |= dirtyFull
	}

	// Nothing to do — skip redundant rebuilds (e.g., bellui.Do callbacks
	// that arrive after the pending flags were already consumed).
	if dirty == 0 {
		return
	}

	// Partial refresh: only rebuild tooltip + brush when data/layout haven't changed.
	canPartial := dirty&dirtyFull == 0 && !animActive && r.hasCachedBase && size == r.cachedSize

	if canPartial {
		r.refreshInteractive()
	} else {
		r.fullRebuild(size)
	}
}

// lookChanged reports whether the theme, variant or direction differs from what the last
// full rebuild drew with. Before any rebuild there is nothing to compare, so it
// reports false and the dirty flags decide.
func (r *chartRenderer) lookChanged() bool {
	if !r.hasBuiltLook {
		return false
	}
	if r.directionChanged() {
		return true
	}
	variant := bellui.CurrentApp().Settings().ThemeVariant()
	if variant != r.builtVariant {
		return true
	}
	th := r.chart.Theme()
	if same, ok := sameTheme(th, r.builtTheme); ok {
		return !same
	}
	// A theme of the same type that cannot be compared: fall back to the
	// colours the chart's frame is drawn in.
	return themeColors(th, variant) != themeColors(r.builtTheme, variant)
}

// directionChanged reports whether the chart now sits in the other direction
// from the one its last full rebuild ran in (#1758). Refresh runs in the
// chart's own direction, so a scope around it counts, and the app's toggle and
// a scope's SetDirection both refresh it. Before any rebuild there is nothing
// to compare.
func (r *chartRenderer) directionChanged() bool {
	return r.hasBuiltLook && lang.IsRTLDirection() != r.rtl
}

// sameTheme reports whether a and b are the same theme, and ok=false when
// that cannot be told because their type cannot be compared (a struct holding
// a map, say), where == would panic.
func sameTheme(a, b bellui.Theme) (same, ok bool) {
	if a == nil || b == nil {
		return a == b, true
	}
	ta, tb := reflect.TypeOf(a), reflect.TypeOf(b)
	if ta != tb {
		return false, true
	}
	defer func() {
		if recover() != nil {
			same, ok = false, false
		}
	}()
	return a == b, true
}

// themeColors is the background, foreground and primary colour th gives for
// variant, as comparable RGBA values.
func themeColors(th bellui.Theme, variant bellui.ThemeVariant) [3][4]uint32 {
	var out [3][4]uint32
	for i, name := range []bellui.ThemeColorName{theme.ColorNameBackground, theme.ColorNameForeground, theme.ColorNamePrimary} {
		cr, cg, cb, ca := th.Color(name, variant).RGBA()
		out[i] = [4]uint32{cr, cg, cb, ca}
	}
	return out
}

// refreshInteractive rebuilds only the interactive layer (tooltip + brush)
// using cached base objects from the last full rebuild. This avoids the cost
// of recomputing axes, series geometry, and the hit tester on every mouse move.
func (r *chartRenderer) refreshInteractive() {
	if r.rebuilding {
		return
	}
	r.rebuilding = true
	defer func() { r.rebuilding = false }()

	// Read fresh interaction state.
	r.chart.mu.RLock()
	tooltipState := r.chart.tooltipState
	brushState := r.chart.brushState
	drawingGesture := r.chart.drawingGesture
	capturing := r.chart.capturing
	r.chart.mu.RUnlock()

	// Create theme resolver (cheap — reads theme colors).
	th := r.chart.Theme()
	variant := bellui.CurrentApp().Settings().ThemeVariant()
	resolver := style.NewResolver(th, variant)
	if len(r.cachedPalette) > 0 {
		resolver.SetPalette(r.cachedPalette)
	}

	// Cached coordinate systems from last full rebuild.
	var coordSystems []coord.System
	var plotRect coord.Rect
	snap := r.chart.renderSnap
	if snap != nil {
		coordSystems = snap.coordSystems
		plotRect = snap.plotRect
	}

	// Rebuild only interactive layer objects.
	objects := make([]core.CanvasObject, 0, len(r.cachedBaseObjs)+32)
	objects = append(objects, r.cachedBaseObjs...)
	base := len(objects)

	// Drawing preview + measure overlay.
	if drawingGesture.Active && len(coordSystems) > 0 {
		objects = append(objects, component.RenderDrawingPreview(
			&drawingGesture, tooltipState.MousePos, coordSystems, plotRect, resolver,
		)...)
	}
	if drawingGesture.MeasureActive && len(coordSystems) > 0 {
		objects = append(objects, component.RenderMeasureOverlay(
			drawingGesture.MeasureStart, drawingGesture.MeasureEnd, coordSystems,
		)...)
	}

	objects = append(objects, renderBrushOverlay(&brushState)...)
	if !capturing { // as in fullRebuild
		tooltipObjs := component.RenderTooltip(
			&tooltipState, r.cachedTooltipCfg, resolver,
			r.hitColors(tooltipState.Hits, r.cachedSeriesColors), r.cachedSize,
			pointerPlotArea(r.cachedPlotArea, r.cachedYAxisSeries, &tooltipState),
		)
		objects = append(objects, tooltipObjs...)
	}

	if r.rtl { // the base is pinned already
		pinLeftToRight(objects[base:], nil)
	}
	r.objects = objects
	canvas.Refresh(r.chart)
}

func (r *chartRenderer) Destroy() { r.stopRipple() }

// syncRipple starts or stops the ripple for the rings just drawn, and puts them
// where it has got to, so a rebuild doesn't jump.
func (r *chartRenderer) syncRipple() {
	if r.ripples.Len() == 0 || !bellui.CurrentApp().Settings().ShowAnimations() {
		r.stopRipple()
		return
	}
	if r.rippleTick == nil {
		r.rippleStart = time.Now()
		r.rippleTick = &bellui.Animation{
			Duration:    time.Second, // irrelevant: it ticks on every frame
			RepeatCount: bellui.AnimationRepeatForever,
			Curve:       bellui.AnimationLinear,
			Tick:        func(float32) { r.tickRipple() },
		}
		r.rippleTick.Start()
	}
	r.ripples.Place(ripple.Phase(r.rippleStart, time.Now()), nil)
}

// tickRipple moves the rings, and only them: the chart is not drawn again.
func (r *chartRenderer) tickRipple() {
	if r.rebuilding || !bellui.IsOnScreen(r.chart) {
		return
	}
	r.ripples.Place(ripple.Phase(r.rippleStart, time.Now()), func(c *canvas.Circle) { canvas.Refresh(c) })
}

func (r *chartRenderer) stopRipple() {
	if r.rippleTick != nil {
		r.rippleTick.Stop()
		r.rippleTick = nil
	}
}

func (r *chartRenderer) fullRebuild(size geo.Size) {
	if size.Width <= 0 || size.Height <= 0 {
		return
	}
	if r.rebuilding {
		return
	}
	r.rebuilding = true
	defer func() { r.rebuilding = false }()
	r.pool.Reset()
	r.ripples = &ripple.Set{}
	defer r.syncRipple()

	r.chart.mu.Lock()
	opt := r.chart.option
	opt.Series = r.chart.seriesToDraw()
	r.drawn = opt.Series
	dataUpdated := r.chart.dataUpdated
	r.chart.dataUpdated = false
	if r.chart.rangeDirty {
		// Data that changes from here on is for the next draw, and so is the
		// mark it sets.
		r.chart.rangeCache, r.chart.rangeDirty = nil, false
	}
	tooltipState := r.chart.tooltipState
	brushState := r.chart.brushState
	capturing := r.chart.capturing
	drawingTool := r.chart.drawingTool
	animProgress := r.chart.animCtrl.Progress
	animActive := r.chart.animCtrl.Active
	var zoomWindow interact.DataWindow
	if r.chart.zoomState != nil {
		zoomWindow = r.chart.zoomState.Window
	} else {
		zoomWindow = interact.FullWindow()
	}
	r.chart.mu.Unlock()

	// Trigger entrance animation on first render
	if opt.Animation && !r.chart.animStarted {
		r.chart.animStarted = true
		r.chart.animCtrl.Enter(animate.DefaultEntranceDuration)
		animProgress = 0
		animActive = true
	}

	th := r.chart.Theme()
	variant := bellui.CurrentApp().Settings().ThemeVariant()
	resolver := style.NewResolver(th, variant)
	if len(opt.Color) > 0 {
		resolver.SetPalette(opt.Color)
	}
	r.textColor = resolver.TitleColor() // series labels on the plot (#343)
	// Right to left the chrome mirrors and the plot's text is pinned left to
	// right (#1758; direction.go). Layout and Refresh run in the chart's
	// own direction, a scope around it included.
	mirrored := lang.IsRTLDirection()
	r.rtl = mirrored
	r.builtTheme, r.builtVariant, r.hasBuiltLook = th, variant, true

	var objects []core.CanvasObject

	// Background
	bg := canvas.NewRectangle(resolver.BackgroundColor())
	bg.Resize(size)
	objects = append(objects, bg)

	// Classify series: cartesian (line, bar, scatter, candlestick) vs self-layout (pie, radar, gauge) vs 3D
	r.visualMap, r.decal = opt.VisualMap, opt.Decal
	var cartesianSeries []series.Series
	var selfLayoutSeries []series.Series
	var threeDSeries []series.Series

	for _, s := range opt.Series {
		switch s.SeriesType() {
		case series.TypeBar3D, series.TypeScatter3D, series.TypeSurface, series.TypeLine3D:
			threeDSeries = append(threeDSeries, s)
		case series.TypePie, series.TypeRadar, series.TypeGauge, series.TypeHeatmap,
			series.TypeFunnel, series.TypeTreemap, series.TypeSankey,
			series.TypeSunburst, series.TypeGraph, series.TypeTree,
			series.TypeParallel, series.TypeCustom,
			series.TypeMap, series.TypeGeoScatter, series.TypeChoropleth, series.TypeGeoLines:
			selfLayoutSeries = append(selfLayoutSeries, s)
		default:
			cartesianSeries = append(cartesianSeries, s)
		}
	}

	// Compute layout (title, breadcrumb, legend, plotRect)
	allNonCartesian := append(selfLayoutSeries, threeDSeries...)
	layout := r.computeLayout(size, opt, resolver, cartesianSeries, allNonCartesian)
	objects = append(objects, layout.titleObjs...)
	objects = append(objects, layout.breadcrumbObjs...)

	plotRect := layout.plotRect
	if plotRect.W <= 0 || plotRect.H <= 0 {
		r.objects = objects
		return
	}

	// Reset hit tester
	hitTester := interact.NewHitTester()
	seriesColors := make(map[int]color.Color)

	// Render cartesian series
	var cartesianCoords []*coord.Cartesian2D
	if len(cartesianSeries) > 0 {
		objs, cs := r.renderCartesian(opt, cartesianSeries, plotRect, layout.grid.Left, size.Width, resolver, hitTester, seriesColors, zoomWindow, animActive, animProgress)
		objects = append(objects, objs...)
		cartesianCoords = cs
	}

	// Render self-layout series (pie, radar, gauge, etc.)
	if len(selfLayoutSeries) > 0 {
		objs := r.renderSelfLayout(selfLayoutSeries, plotRect, resolver, hitTester, seriesColors, animActive, animProgress)
		objects = append(objects, objs...)
	}

	// Render 3D series (bar3d, scatter3d, surface)
	if len(threeDSeries) > 0 {
		objs := r.render3DSeries(threeDSeries, plotRect, resolver, seriesColors, animActive, animProgress)
		objects = append(objects, objs...)
	}

	// Render overlays, legend, zoom buttons, toolbox (static controls)
	controlObjs, chromeStart, zoomButtonsLayout, toolboxLayout := r.renderOverlaysAndControls(
		opt, plotRect, size, resolver, cartesianCoords,
		layout, hitTester, seriesColors, capturing, drawingTool,
	)
	objects = append(objects, controlObjs...)
	var chrome map[core.CanvasObject]bool
	if mirrored {
		chrome = mirrorChrome(size.Width, layout.titleObjs, layout.breadcrumbObjs, controlObjs[chromeStart:])
	}

	// Build coord.System slice for renderState and drawing rendering.
	coordIfaces := make([]coord.System, len(cartesianCoords))
	for i, cs := range cartesianCoords {
		coordIfaces[i] = cs
	}

	// Render committed drawings (part of the base layer).
	r.chart.mu.RLock()
	var drawings []interact.Drawing
	var selectedID interact.DrawingID
	if r.chart.drawingStore != nil {
		drawings = r.chart.drawingStore.All()
	}
	selectedID = r.chart.selectedID
	drawingGesture := r.chart.drawingGesture
	r.chart.mu.RUnlock()

	if len(drawings) > 0 && len(coordIfaces) > 0 {
		drawingObjs := component.RenderDrawings(drawings, selectedID, coordIfaces, plotRect, resolver)
		objects = append(objects, drawingObjs...)
	}

	// Cache base objects (everything above) for partial re-rendering.
	baseObjs := make([]core.CanvasObject, len(objects))
	copy(baseObjs, objects)

	plotArea := component.PlotArea{X: plotRect.X, Y: plotRect.Y, W: plotRect.W, H: plotRect.H}
	var ySeries map[int]pointerYAxis
	if len(cartesianSeries) > 0 {
		plotArea.XAxisTop, plotArea.XAxisOffset, ySeries = r.pointerAxisSides(opt, cartesianSeries)
	}

	if dataUpdated {
		tooltipState.Hits = r.chart.updateHits(hitTester)
	}

	// Interactive layer: drawing preview + measure + brush + tooltip.
	if drawingGesture.Active && len(coordIfaces) > 0 {
		objects = append(objects, component.RenderDrawingPreview(
			&drawingGesture, tooltipState.MousePos, coordIfaces, plotRect, resolver,
		)...)
	}
	if drawingGesture.MeasureActive && len(coordIfaces) > 0 {
		objects = append(objects, component.RenderMeasureOverlay(
			drawingGesture.MeasureStart, drawingGesture.MeasureEnd, coordIfaces,
		)...)
	}
	objects = append(objects, renderBrushOverlay(&brushState)...)
	if !capturing { // a saved image leaves the tooltip and axis pointer out
		tooltipObjs := component.RenderTooltip(&tooltipState, opt.Tooltip, resolver, r.hitColors(tooltipState.Hits, seriesColors), size,
			pointerPlotArea(plotArea, ySeries, &tooltipState))
		objects = append(objects, tooltipObjs...)
	}

	// Store interaction state back on the chart atomically.
	snap := &renderState{
		hitTester:        hitTester,
		legendLayout:     layout.legendLayout,
		seriesColors:     seriesColors,
		zoomButtons:      zoomButtonsLayout,
		toolboxLayout:    toolboxLayout,
		breadcrumbLayout: layout.breadcrumbLayout,
		coordSystems:     coordIfaces,
		plotRect:         plotRect,
		lying:            r.showsLying(cartesianSeries, cartesianCoords),
		rtl:              mirrored,
		width:            size.Width,
	}
	r.chart.mu.Lock()
	r.chart.renderSnap = snap
	r.chart.mu.Unlock()

	// Persist cached state for future partial refreshes.
	r.cachedBaseObjs = baseObjs
	r.cachedSeriesColors = seriesColors
	r.cachedTooltipCfg = opt.Tooltip
	r.cachedPlotArea = plotArea
	r.cachedYAxisSeries = ySeries
	r.cachedPalette = opt.Color
	r.cachedSize = size
	r.hasCachedBase = true

	if mirrored {
		pinLeftToRight(objects, chrome)
	}
	r.objects = objects
	canvas.Refresh(r.chart)
}

// computeLayout computes the grid, title, breadcrumb, and legend sizing.
// It returns a layoutResult with the plotRect and component objects.
func (r *chartRenderer) computeLayout(
	size geo.Size,
	opt Option,
	resolver *style.Resolver,
	cartesianSeries []series.Series,
	selfLayoutSeries []series.Series,
) layoutResult {
	// Compute grid
	grid := chartGrid(opt)
	if len(cartesianSeries) == 0 && len(selfLayoutSeries) > 0 && opt.Grid == nil {
		grid = Grid{Left: 20, Right: 20, Top: 10, Bottom: 10}
	}

	// Title
	titleCfg := (*component.TitleConfig)(nil)
	if opt.Title != nil {
		titleCfg = &component.TitleConfig{Text: opt.Title.Text, SubText: opt.Title.SubText}
	}
	titleObjs, titleHeight := component.RenderTitle(titleCfg, resolver, grid.Left, grid.Top, size.Width-grid.Left-grid.Right)

	// Breadcrumb trail (shown when drilldown stack is non-empty)
	r.chart.mu.RLock()
	drilldownPath := make([]string, len(r.chart.drilldownStack))
	for i, e := range r.chart.drilldownStack {
		drilldownPath[i] = e.Label
	}
	r.chart.mu.RUnlock()

	var breadcrumbObjs []core.CanvasObject
	var breadcrumbLayout *component.BreadcrumbLayout
	breadcrumbHeight := float32(0)
	if len(drilldownPath) > 0 {
		bcY := grid.Top + titleHeight
		breadcrumbObjs, breadcrumbLayout, breadcrumbHeight = component.RenderBreadcrumb(
			drilldownPath, resolver, grid.Left, bcY, size.Width-grid.Left-grid.Right,
		)
	}

	// Legend (rendered at the bottom, reserve space)
	legendItems := r.buildLegendItems(opt, resolver)
	legendHeight := float32(0)
	var legendObjs []core.CanvasObject
	var legendLayout *component.LegendLayout

	showLegend := opt.Legend != nil || len(opt.Series) > 1 || len(legendItems) > 1
	if showLegend && len(legendItems) > 0 {
		legendY := size.Height - grid.Bottom
		// The first pass only measures the legend's height.
		_, _, legendHeight = component.RenderLegend(
			legendItems, opt.Legend, grid.Left, legendY, size.Width-grid.Left-grid.Right, resolver,
		)
		// Adjust legend Y to be above the bottom margin
		legendY = size.Height - legendHeight - 5
		legendObjs, legendLayout, legendHeight = component.RenderLegend(
			legendItems, opt.Legend, grid.Left, legendY, size.Width-grid.Left-grid.Right, resolver,
		)
	}

	// The plot starts below the title, or below the zoom and toolbox buttons
	// when they reach lower (#663): they sit at the top right, over the plot's
	// first rows otherwise.
	header := titleHeight + breadcrumbHeight
	if bottom := buttonRowsBottom(opt); bottom > 0 && bottom+controlsGap > header {
		header = bottom + controlsGap
	}
	// The toolbox's drawing tools take rows of their own across the chart,
	// below the title and the buttons, and the plot starts below them (#796).
	var drawingToolsTop float32
	if tools := component.DrawingToolsHeight(opt.Toolbox, size.Width-grid.Left-grid.Right); tools > 0 {
		drawingToolsTop = max(header, controlsTop)
		header = drawingToolsTop + tools + controlsGap
	}
	var room axisSpace
	if len(cartesianSeries) > 0 {
		room = axisRoom(opt, grid, header, legendHeight > 0, resolver.LabelTextSize())
	}
	roomTop, roomBottom, roomLeft, roomRight := room.top, room.bottom, room.left, room.right
	plotRect := coord.Rect{
		X: grid.Left + roomLeft,
		Y: grid.Top + header + roomTop,
		W: size.Width - grid.Left - grid.Right - roomLeft - roomRight,
		H: size.Height - grid.Top - grid.Bottom - header - legendHeight - roomTop - roomBottom,
	}

	return layoutResult{
		plotRect:         plotRect,
		grid:             grid,
		titleObjs:        titleObjs,
		breadcrumbObjs:   breadcrumbObjs,
		legendObjs:       legendObjs,
		legendLayout:     legendLayout,
		breadcrumbLayout: breadcrumbLayout,
		drawingToolsTop:  drawingToolsTop,
	}
}

// axisSpace is extra room on each side of the plot, beyond grid.
type axisSpace struct{ top, bottom, left, right float32 }

// axisRoom is how much further in than grid, the header and the legend
// already put it each of the plot's edges must move, so the axis text drawn
// beyond them stays clear of the title, breadcrumb, controls and legend and
// inside the chart. Text above the plot sits between the header and the plot,
// or within grid.Top when there is no header. An axis's Offset moves it, and
// its text, that much further out, so the room grows by the largest Offset on
// each side.
func axisRoom(opt Option, grid Grid, header float32, legend bool, labelSize float32) axisSpace {
	var top, bottom, left, right float32
	x := axis.DefaultConfig(axis.TypeCategory)
	if len(opt.XAxis) > 0 {
		x = opt.XAxis[0]
	}
	ys := opt.YAxis
	if len(ys) == 0 {
		ys = []axis.Config{axis.DefaultConfig(axis.TypeValue)}
	}

	if e := axisTopExtent(x, ys, labelSize); header > 0 {
		top = e
	} else {
		top = max(0, e-grid.Top)
	}

	// A bottom X axis's tick labels and name live in grid.Bottom, the legend
	// sitting 5 px above the chart's bottom edge. A grid.Bottom too small for
	// them moves the plot up, so the labels stay clear of the legend and
	// inside the chart: a grid Bottom of 10 put the legend over the first
	// label (#1765). An axis drawing neither takes no room.
	// An Offset moves the whole axis, so it needs that much more room on top
	// of what the axis needed before.
	if !xAxisOnTop(x) {
		bottom = axisOffset(x)
		if !x.Hide.Labels || x.Name != "" {
			avail := grid.Bottom
			if legend {
				avail -= 5
			}
			bottom += max(0, xAxisExtent(x, labelSize)-avail)
		}
	}

	// A left Y axis's labels fill the grid.Left band beside it, so an offset
	// left axis needs its Offset more. A right Y axis's labels need their
	// own width beyond grid.Right, plus the Offset.
	rightReach := float32(-1)
	for i, y := range ys {
		if yAxisOnRight(y, i) {
			rightReach = max(rightReach, axisOffset(y)+axisLabelGap+yRightLabelWidth)
		} else {
			left = max(left, axisOffset(y))
		}
	}
	if rightReach >= 0 {
		right = max(0, rightReach-grid.Right)
	}
	return axisSpace{top: top, bottom: bottom, left: left, right: right}
}

// axisOffset is how far an axis is drawn outward from its plot edge: its
// Offset, or 0 for a negative one.
func axisOffset(cfg axis.Config) float32 { return max(0, cfg.Offset) }

// chartGrid is the grid opt asks for: opt.Grid, or DefaultGrid. A chart with
// no cartesian series may lay its plot out in a tighter one (computeLayout).
func chartGrid(opt Option) Grid {
	if opt.Grid != nil {
		return *opt.Grid
	}
	return DefaultGrid()
}

// The zoom buttons and the toolbox sit at the top right, below grid.Top.
const (
	controlsTop     float32 = 2  // the first row's offset below grid.Top
	controlsRowStep float32 = 26 // the toolbox row's offset below the zoom row
	controlsGap     float32 = 4  // space between the lowest row and the plot
)

// buttonRowsBottom is how far below grid.Top the zoom and toolbox buttons
// reach, or 0 when the chart shows neither.
func buttonRowsBottom(opt Option) float32 {
	zoom := opt.DataZoom != nil && opt.DataZoom.Enabled
	toolbox := opt.Toolbox.HasButtons()
	switch {
	case zoom && toolbox:
		return controlsTop + controlsRowStep + component.ToolboxButtonHeight
	case zoom:
		return controlsTop + component.ZoomButtonHeight
	case toolbox:
		return controlsTop + component.ToolboxButtonHeight
	}
	return 0
}

// renderOverlaysAndControls renders overlays, legend, zoom buttons, and toolbox.
// Brush and tooltip are rendered separately as the "interactive layer".
func (r *chartRenderer) renderOverlaysAndControls(
	opt Option,
	plotRect coord.Rect,
	size geo.Size,
	resolver *style.Resolver,
	cartesianCoords []*coord.Cartesian2D,
	layout layoutResult,
	hitTester *interact.HitTester,
	seriesColors map[int]color.Color,
	hideControls bool, // lay the zoom buttons and toolbox out, but do not draw them (a capture)
	drawingTool interact.DrawingToolMode, // the active tool, highlighted in the toolbox's drawing tools
) (objects []core.CanvasObject, chromeStart int, _ *component.ZoomButtonsLayout, _ *component.ToolboxLayout) {
	// Overlays (reference lines, bands, annotations) — after series, before legend
	if len(opt.Overlays) > 0 && len(cartesianCoords) > 0 {
		var oLines []component.OverlayReferenceLine
		var oBands []component.OverlayReferenceBand
		var oAnns []component.OverlayAnnotation
		for _, ov := range opt.Overlays {
			switch o := ov.(type) {
			case *ReferenceLine:
				oLines = append(oLines, component.OverlayReferenceLine{
					Axis: int(o.Axis), Value: o.Value, YAxisIndex: o.YAxisIndex,
					Color: o.Color, Width: o.Width, Dashed: o.Dashed,
					DashPattern: o.DashPattern, Label: o.Label,
				})
			case *ReferenceBand:
				oBands = append(oBands, component.OverlayReferenceBand{
					Axis: int(o.Axis), From: o.From, To: o.To, YAxisIndex: o.YAxisIndex,
					Color: o.Color, Label: o.Label,
				})
			case *Annotation:
				oAnns = append(oAnns, component.OverlayAnnotation{
					X: o.X, Y: o.Y, YAxisIndex: o.YAxisIndex,
					Text: o.Text, Color: o.Color, TextSize: o.TextSize, Arrow: o.Arrow,
				})
			}
		}
		coordIfaces := make([]coord.System, len(cartesianCoords))
		for i, cs := range cartesianCoords {
			coordIfaces[i] = cs
		}
		overlayObjs := component.RenderOverlays(oLines, oBands, oAnns, coordIfaces, plotRect, resolver)
		objects = append(objects, overlayObjs...)
	}

	// Legend objects (on top of chart). The chrome starts here: the legend,
	// the buttons and the toolbox, which mirror right to left (#1758).
	chromeStart = len(objects)
	objects = append(objects, layout.legendObjs...)

	// The buttons go in the grid the plot was laid out in, which for a chart
	// with no cartesian series may be tighter than chartGrid (computeLayout):
	// the header reserved for them is measured from its top.
	grid := layout.grid

	// Zoom buttons at top-right, horizontal (if DataZoom enabled)
	var zoomButtonsLayout *component.ZoomButtonsLayout
	if opt.DataZoom != nil && opt.DataZoom.Enabled {
		btnRightX := size.Width - grid.Right
		btnY := grid.Top + controlsTop
		btnObjs, btnLayout := component.RenderZoomButtons(btnRightX, btnY, resolver)
		if !hideControls {
			objects = append(objects, btnObjs...)
		}
		zoomButtonsLayout = btnLayout
	}

	// Toolbox (below zoom buttons if present)
	var toolboxLayout *component.ToolboxLayout
	if opt.Toolbox != nil {
		tbX := size.Width - grid.Right - 100
		tbY := grid.Top + controlsTop
		if zoomButtonsLayout != nil {
			tbY += controlsRowStep // below zoom buttons
		}
		tbObjs, tbLayout := component.RenderToolbox(opt.Toolbox, tbX, tbY, resolver)
		if !hideControls {
			objects = append(objects, tbObjs...)
		}
		toolboxLayout = tbLayout

		// The drawing tools, in rows across the chart under those buttons.
		dtY := grid.Top + layout.drawingToolsTop
		dtObjs := component.RenderDrawingTools(opt.Toolbox, drawingTool, grid.Left, dtY,
			size.Width-grid.Left-grid.Right, resolver, toolboxLayout)
		if !hideControls {
			objects = append(objects, dtObjs...)
		}
	}

	return objects, chromeStart, zoomButtonsLayout, toolboxLayout
}

// legendEntry is a legend item: a series, or a data row of a radar that names
// its rows.
type legendEntry struct {
	name   string
	series int // index in Option.Series
	row    int // of a RadarSeries' Data, or -1
}

// legendEntries lists what the legend shows, in order: every named series, with
// a radar's named data rows in its place.
func legendEntries(opt Option) []legendEntry {
	var entries []legendEntry
	for i, s := range opt.Series {
		if rs, ok := s.(*series.RadarSeries); ok && len(rs.DataNames) > 0 {
			for row, name := range rs.DataNames {
				if name != "" && row < len(rs.Data) {
					entries = append(entries, legendEntry{name: name, series: i, row: row})
				}
			}
			continue
		}
		if name := s.Name(); name != "" {
			entries = append(entries, legendEntry{name: name, series: i, row: -1})
		}
	}
	return entries
}

func (r *chartRenderer) buildLegendItems(opt Option, resolver *style.Resolver) []component.LegendItem {
	entries := legendEntries(opt)
	items := make([]component.LegendItem, 0, len(entries))
	for _, e := range entries {
		// A colour the series sets for itself is the one it is drawn in, so
		// the legend shows it too; it used to show the palette colour (#343).
		c := resolver.SeriesColor(e.series)
		if cs, ok := opt.Series[e.series].(series.ColoredSeries); ok {
			if own := cs.SeriesColor(); own != nil {
				c = own
			}
		}
		if e.row >= 0 {
			c = series.DefaultPalette[e.row%len(series.DefaultPalette)] // the radar's
		}
		items = append(items, component.LegendItem{
			Name:    e.name,
			Color:   c,
			Visible: r.chart.IsSeriesVisible(e.name),
			Decal:   legendDecal(opt, e),
		})
	}
	return items
}

// shownSeries is s without what the legend hides of it: nil for a hidden
// series, and a radar without its hidden data rows.
func (r *chartRenderer) shownSeries(s series.Series) series.Series {
	rs, ok := s.(*series.RadarSeries)
	if !ok || len(rs.DataNames) == 0 {
		if !r.chart.IsSeriesVisible(s.Name()) {
			return nil
		}
		return s
	}
	shown := *rs
	shown.Data = slices.Clone(rs.Data)
	for row := range shown.Data {
		if row < len(rs.DataNames) && rs.DataNames[row] != "" && !r.chart.IsSeriesVisible(rs.DataNames[row]) {
			shown.Data[row] = nil // keeps the others' places in the palette
		}
	}
	return &shown
}

// seriesYAxisIndex returns the YAxisIndex for a series.
func seriesYAxisIndex(s series.Series) int {
	if yi, ok := s.(series.YAxisIndexer); ok {
		return yi.GetYAxisIndex()
	}
	return 0
}

func (r *chartRenderer) renderCartesian(
	opt Option,
	seriesList []series.Series,
	plotRect coord.Rect,
	leftBand float32, // the grid's left margin, where a left Y axis puts its labels
	chartWidth float32, // the chart's own width, which a Y axis name stays inside
	resolver *style.Resolver,
	hitTester *interact.HitTester,
	seriesColors map[int]color.Color,
	zoomWindow interact.DataWindow,
	animActive bool, animProgress float32,
) ([]core.CanvasObject, []*coord.Cartesian2D) {
	var objects []core.CanvasObject

	xConfigs := opt.XAxis
	if len(xConfigs) == 0 {
		xConfigs = []axis.Config{axis.DefaultConfig(axis.TypeCategory)}
	}
	yConfigs := opt.YAxis
	if len(yConfigs) == 0 {
		yConfigs = []axis.Config{axis.DefaultConfig(axis.TypeValue)}
	}

	// Build one X scale (shared)
	xScale := axis.NewScale(xConfigs[0])

	// Build one Y scale per Y axis config
	yScales := make([]axis.Scale, len(yConfigs))
	for i, cfg := range yConfigs {
		yScales[i] = axis.NewScale(cfg)
	}

	// Use cached data ranges if available; recompute only when dirty.
	cached := r.getOrBuildRangeCache(seriesList, xScale, yScales)
	xMin, xMax := cached.xMin, cached.xMax
	yRanges := cached.yRanges
	_ = cached.stackTotals // stack totals are already reflected in yRanges

	// Apply zoom window to X range
	fullXSpan := xMax - xMin
	zoomedXMin := xMin + zoomWindow.Start*fullXSpan
	zoomedXMax := xMin + zoomWindow.End*fullXSpan
	xScale.SetRange(zoomedXMin, zoomedXMax)

	fullRanges := yRanges
	rescaled := opt.DataZoom != nil && opt.DataZoom.RescaleY && zoomWindow != interact.FullWindow()
	if rescaled {
		yRanges = r.rangesInView(seriesList, yRanges, xScale, yScales)
	}
	for i, yr := range yRanges {
		if rescaled {
			yr = withinBounds(yr, fullRanges[i], yConfigs[i])
		}
		if math.IsInf(yr.min, 1) {
			yr.min, yr.max = 0, 1
		}
		yScales[i].SetRange(yr.min, yr.max)
	}

	// Build one coordinate system per Y axis, all sharing the same X scale and
	// bounds. An Inverse axis reverses the mapping itself, so series, hit
	// testing and pixel-to-data conversion all follow it.
	coordSystems := make([]*coord.Cartesian2D, len(yScales))
	for i, ys := range yScales {
		cs := coord.NewCartesian2D(xScale, ys)
		cs.SetBounds(plotRect)
		cs.SetInvert(xConfigs[0].Inverse, yConfigs[i].Inverse)
		coordSystems[i] = cs
	}

	// Render axes. By default the first Y axis draws the grid lines; it sits
	// on the left and every other Y axis on the right (see yAxisOnRight).
	objects = append(objects, r.renderXAxis(xConfigs[0], xScale, plotRect, resolver)...)
	for i, ys := range yScales {
		objects = append(objects, r.renderYAxis(yConfigs[i], ys, i, xConfigs[0], plotRect, leftBand, chartWidth, resolver)...)
	}

	// Shared stack offsets for stacked bar/line series
	stackOffsets := make(map[string][]float64)
	slots := r.barSlots(seriesList, xScale, yScales)

	// Render series
	for _, s := range seriesList {
		idx := r.seriesIndex(s)
		c := resolver.SeriesColor(idx)
		seriesColors[idx] = c

		if !r.chart.IsSeriesVisible(s.Name()) {
			continue
		}

		yIdx := seriesYAxisIndex(s)
		if yIdx >= len(coordSystems) {
			yIdx = 0
		}
		coordSys := coordSystems[yIdx]

		renderer := series.NewRenderer(s.SeriesType())
		if renderer == nil {
			continue
		}
		// Where the series is drawn, for its renderer and its hit areas. The
		// base is copied, as the totals move on below.
		placed := barlayout.Coord{System: coordSys}
		ctx := r.seriesRenderContext(s, coordSys, plotRect, c, idx, animActive, animProgress)
		placed.Size = ctx.Items.Size
		if slot, ok := slots[s]; ok {
			placed.Slot = &slot
			ctx.Coord = placed // the others, an app's own among them, get the plain one
		}
		if st, ok := s.(series.Stackable); ok && st.StackGroup() != "" {
			placed.Base = slices.Clone(stackOffsets[st.StackGroup()])
		}
		ctx.StackOffsets = stackOffsets
		objects = append(objects, renderer.Render(ctx)...)

		// Update stack offsets after rendering (for stacked bar/line)
		if st, ok := s.(series.Stackable); ok {
			group := st.StackGroup()
			data := st.StackData()
			if group != "" && len(data) > 0 {
				stackOffsets[group] = addToStack(stackOffsets[group], data)
			}
		}

		// Register hit areas via HitRegistrar interface
		if hr, ok := s.(series.HitRegistrar); ok {
			hr.RegisterHitAreas(hitTester, idx, placed, plotRect)
		}
	}

	return objects, coordSystems
}

// addToStack adds a series' values to its stack's totals, which grow to the
// longest series. A missing value (NaN) adds nothing.
func addToStack(totals, data []float64) []float64 {
	if n := len(data) - len(totals); n > 0 {
		totals = append(totals, make([]float64, n)...)
	}
	for i, v := range data {
		if !math.IsNaN(v) {
			totals[i] += v
		}
	}
	return totals
}

// barSlots places the visible bar series side by side in their category,
// upright and lying ones apart. One the legend hides leaves its room to
// the others.
func (r *chartRenderer) barSlots(seriesList []series.Series, xScale axis.Scale, yScales []axis.Scale) map[series.Series]barlayout.Slot {
	slots := make(map[series.Series]barlayout.Slot)
	for _, lying := range [2]bool{false, true} {
		var shown []series.Series
		var bars []barlayout.Bar
		for _, s := range seriesList {
			b, ok := s.(*series.BarSeries)
			if ok && r.chart.IsSeriesVisible(b.SeriesName) && lies(s, xScale, yScales) == lying {
				shown = append(shown, s)
				bars = append(bars, barlayout.Bar{Stack: b.Stack, Width: b.BarWidth, Gap: b.BarGap})
			}
		}
		for i, slot := range barlayout.Slots(bars, series.DefaultBarWidth) {
			slots[shown[i]] = slot
		}
	}
	return slots
}

// lies reports whether s lies along the X axis, its Y axis having the
// categories (#764, #1676).
func lies(s series.Series, xScale axis.Scale, yScales []axis.Scale) bool {
	if !byIndex(s) || len(yScales) == 0 {
		return false
	}
	yIdx := seriesYAxisIndex(s)
	if yIdx >= len(yScales) {
		yIdx = 0 // as renderCartesian falls back
	}
	return barlayout.Horizontal(xScale, yScales[yIdx])
}

// byIndex reports whether s has a value per index, which is on whichever axis
// has the categories. A scatter's points say where they are on both.
func byIndex(s series.Series) bool {
	switch s.(type) {
	case *series.BarSeries, *series.LineSeries, *series.PictorialSeries,
		*series.BoxplotSeries, *series.CandlestickSeries:
		return true
	}
	return false
}

// categoryName is the name of the category hit is in, or "" when its series
// is not drawn by category or the axis names none. The categories are on the X
// axis, or on the series' Y axis when it lies along the X axis, as lies says.
func categoryName(opt Option, hit *interact.HitResult) string {
	if hit.SeriesIndex < 0 || hit.SeriesIndex >= len(opt.Series) || len(opt.XAxis) == 0 {
		return "" // a chart with no X axis config has categories without names
	}
	s := opt.Series[hit.SeriesIndex]
	if !byIndex(s) {
		return ""
	}
	cfg := opt.XAxis[0]
	if cfg.Type != axis.TypeCategory && len(opt.YAxis) > 0 {
		yIdx := seriesYAxisIndex(s)
		if yIdx >= len(opt.YAxis) {
			yIdx = 0 // as renderCartesian falls back
		}
		cfg = opt.YAxis[yIdx]
	}
	if cfg.Type != axis.TypeCategory || hit.DataIndex < 0 || hit.DataIndex >= len(cfg.Data) {
		return ""
	}
	return cfg.Data[hit.DataIndex]
}

// showsLying reports whether any visible series lies along the X axis.
func (r *chartRenderer) showsLying(seriesList []series.Series, coords []*coord.Cartesian2D) bool {
	if len(coords) == 0 {
		return false
	}
	yScales := make([]axis.Scale, len(coords))
	for i, c := range coords {
		yScales[i] = c.YScale()
	}
	return slices.ContainsFunc(seriesList, func(s series.Series) bool {
		return r.chart.IsSeriesVisible(s.Name()) && lies(s, coords[0].XScale(), yScales)
	})
}

func (r *chartRenderer) renderSelfLayout(
	selfLayoutSeries []series.Series,
	plotRect coord.Rect,
	resolver *style.Resolver,
	hitTester *interact.HitTester,
	seriesColors map[int]color.Color,
	animActive bool, animProgress float32,
) []core.CanvasObject {
	var objects []core.CanvasObject

	noneCoord := coord.NewNone()
	noneCoord.SetBounds(plotRect)

	// Build a shared GeoCoord if any MapSeries exists, so all geo series align
	var sharedGeo *coord.GeoCoord
	for _, s := range selfLayoutSeries {
		if ms, ok := s.(*series.MapSeries); ok {
			sharedGeo = coord.NewGeoCoord(ms.Center[0], ms.Center[1], ms.Zoom)
			sharedGeo.SetBounds(plotRect)
			break
		}
	}

	for _, s := range selfLayoutSeries {
		idx := r.seriesIndex(s)
		c := resolver.SeriesColor(idx)
		seriesColors[idx] = c

		shown := r.shownSeries(s)
		renderer := series.NewRenderer(s.SeriesType())
		if renderer == nil || shown == nil {
			continue
		}
		// Use shared GeoCoord for geo series so they align with the map tiles
		coordSys := coord.System(noneCoord)
		if sharedGeo != nil {
			switch s.SeriesType() {
			case series.TypeMap, series.TypeGeoScatter, series.TypeGeoLines, series.TypeChoropleth:
				coordSys = sharedGeo
			}
		}

		ctx := r.seriesRenderContext(shown, coordSys, plotRect, c, idx, animActive, animProgress)
		rendered := renderer.Render(ctx)
		objects = append(objects, rendered...)

		// Register pie hit testing
		if ps, ok := s.(*series.PieSeries); ok {
			r.registerPieHitTest(hitTester, idx, ps, plotRect)
		}
		if hs, ok := s.(*series.HeatmapSeries); ok {
			cells := heatgrid.Layout(plotRect, hs.XLabels, hs.YLabels) // where the renderer draws them
			hitTester.AddHeatmapSeries(idx, hs.SeriesName, cells, hs.Rows, hs.Cols, hs.Data, hs.XLabels, hs.YLabels)
		}

		// Choropleth regions register themselves, at each region's centre in
		// the GeoJSON, with or without a map sharing its projection (#343).
		if cs, ok := s.(*series.ChoroplethSeries); ok {
			cs.RegisterHitAreas(hitTester, idx, coordSys, plotRect)
		}

		// So do a geo scatter's points, at their longitude and latitude.
		if gs, ok := s.(*series.GeoScatterSeries); ok {
			gs.RegisterHitAreas(hitTester, idx, coordSys, plotRect)
		}

		// Capture shared GeoCoord for pan/zoom interaction
		if sharedGeo != nil {
			r.chart.mu.Lock()
			r.chart.geoCoord = sharedGeo
			r.chart.isGeo = true
			r.chart.mu.Unlock()
		}
	}

	return objects
}

// render3DSeries renders 3D series (Bar3D, Scatter3D, Surface) and captures
// the 3D scene for orbit camera controls. 3D series don't participate in
// hit testing, so no hitTester is needed.
func (r *chartRenderer) render3DSeries(
	threeDSeries []series.Series,
	plotRect coord.Rect,
	resolver *style.Resolver,
	seriesColors map[int]color.Color,
	animActive bool, animProgress float32,
) []core.CanvasObject {
	var objects []core.CanvasObject

	noneCoord := coord.NewNone()
	noneCoord.SetBounds(plotRect)

	var shared *canvas.Scene3D // the chart's single 3D scene, from the first series that renders one
	for _, s := range threeDSeries {
		idx := r.seriesIndex(s)
		c := resolver.SeriesColor(idx)
		seriesColors[idx] = c

		renderer := series.NewRenderer(s.SeriesType())
		if renderer == nil {
			continue
		}
		ctx := r.seriesRenderContext(s, noneCoord, plotRect, c, idx, animActive, animProgress)
		rendered := renderer.Render(ctx)

		// All 3D series share one scene: a later series adds its meshes to
		// the first series' scene instead of drawing a scene of its own. With
		// a scene per series, orbiting moved only the last one and the series
		// could not occlude each other in depth (#399).
		kept := rendered[:0:0]
		for _, obj := range rendered {
			if scene, ok := obj.(*canvas.Scene3D); ok && shared != nil {
				shared.SetMeshes(append(shared.Meshes(), scene.Meshes()...))
				continue
			}
			kept = append(kept, obj)
		}
		objects = append(objects, kept...)

		// Capture 3D scene for orbit controls
		for _, obj := range kept {
			if scene, ok := obj.(*canvas.Scene3D); ok {
				shared = scene
				r.chart.mu.Lock()
				if r.chart.orbitCam != nil {
					// Preserve existing orbit state across rebuilds
					scene.SetCamera(r.chart.orbitCam.Camera(scene.Camera().FOV, scene.Camera().Near, scene.Camera().Far))
				} else {
					r.chart.orbitCam = canvas.NewOrbitCamera(scene.Camera())
				}
				r.chart.scene3D = scene
				r.chart.is3D = true
				r.chart.mu.Unlock()
			}
		}
	}

	return objects
}

func (r *chartRenderer) registerPieHitTest(hitTester *interact.HitTester, idx int, ps *series.PieSeries, vp coord.Rect) {
	layout := ps.ComputePieLayout(vp)
	if layout == nil {
		return
	}

	startAngle := layout.StartAngle
	var sectors []interact.PieSectorData
	for i, d := range ps.Data {
		fraction := d.Value / layout.Total
		sweep := float32(fraction * 360)
		sectors = append(sectors, interact.MakePieSector(i, startAngle, startAngle+sweep, d.Name, d.Value))
		startAngle += sweep
	}

	hitTester.AddPieSeries(idx, ps.SeriesName, geo.NewPos(layout.CenterX, layout.CenterY), layout.OuterR, sectors)
}

func (r *chartRenderer) seriesIndex(s series.Series) int {
	for i, os := range r.drawn {
		if os == s {
			return i
		}
	}
	return 0
}

// pointerYAxis is where a series' Y axis is drawn, for its pointer tag: on
// which side of the plot, and how far out. categories says that the series
// lies along the X axis: its hits have the category for X and the value for Y.
type pointerYAxis struct {
	right      bool
	offset     float32
	categories bool
}

// pointerAxisSides reports where the axes the pointer tags sit beside are
// drawn: whether the X axis is on top and its Offset, and for each cartesian
// series (by series index) plotted against a Y axis on the right or offset
// from its edge, that axis's side and Offset. It resolves a series' Y axis as
// renderCartesian does, so the tag follows the axis the series is drawn
// against.
func (r *chartRenderer) pointerAxisSides(opt Option, cartesian []series.Series) (xTop bool, xOffset float32, ySeries map[int]pointerYAxis) {
	if len(opt.XAxis) > 0 {
		xTop = xAxisOnTop(opt.XAxis[0])
		xOffset = axisOffset(opt.XAxis[0])
	}
	ys := opt.YAxis
	for _, s := range cartesian {
		yIdx := seriesYAxisIndex(s)
		if yIdx < 0 || yIdx >= len(ys) {
			yIdx = 0 // as renderCartesian falls back
		}
		if yIdx >= len(ys) {
			continue
		}
		at := pointerYAxis{right: yAxisOnRight(ys[yIdx], yIdx), offset: axisOffset(ys[yIdx])}
		if byIndex(s) && len(opt.XAxis) > 0 {
			at.categories = barlayout.Horizontal(axis.NewScale(opt.XAxis[0]), axis.NewScale(ys[yIdx]))
		}
		if at == (pointerYAxis{}) {
			continue
		}
		if ySeries == nil {
			ySeries = make(map[int]pointerYAxis)
		}
		ySeries[r.seriesIndex(s)] = at
	}
	return xTop, xOffset, ySeries
}

// pointerPlotArea is the plot area the tooltip draws the pointer tags
// against: base, with YAxisRight, YAxisOffset and YAxisCategories set for the
// Y axis of the first hit's series.
func pointerPlotArea(base component.PlotArea, ySeries map[int]pointerYAxis, state *component.TooltipState) component.PlotArea {
	if state != nil && len(state.Hits) > 0 {
		at := ySeries[state.Hits[0].SeriesIndex]
		base.YAxisRight, base.YAxisOffset, base.YAxisCategories = at.right, at.offset, at.categories
	}
	return base
}

// xAxisOnTop reports whether an X axis is drawn along the top of the plot:
// for PositionTop. Any other position draws it along the bottom.
func xAxisOnTop(cfg axis.Config) bool {
	return cfg.Position == axis.PositionTop
}

// yAxisOnRight reports whether the Y axis at index is drawn on the right of
// the plot. PositionLeft and PositionRight choose a side; anything else —
// including the zero value, PositionBottom, which means nothing for a Y axis
// — keeps the default: the first Y axis on the left, every other one on the
// right.
func yAxisOnRight(cfg axis.Config, index int) bool {
	switch cfg.Position {
	case axis.PositionLeft:
		return false
	case axis.PositionRight:
		return true
	}
	return index > 0
}

// Axis text sits in rows of one label's height, the first a gap beyond the
// axis line.
const axisLabelGap float32 = 6

func axisRow(labelSize float32) float32 { return labelSize + 4 }

// yRightLabelWidth is the width of a right-hand Y axis's tick label boxes.
const yRightLabelWidth float32 = 50

// xAxisExtent is how far an X axis's tick labels, and its name when it has
// one, reach beyond the plot edge it is drawn along.
func xAxisExtent(cfg axis.Config, labelSize float32) float32 {
	e := axisLabelGap + axisRow(labelSize)
	if cfg.Name != "" {
		e += axisRow(labelSize)
	}
	return e
}

// yNameRise is how far a Y axis name's row sits above the top of the plot.
func yNameRise(labelSize float32) float32 { return labelSize + 8 }

// axisTopExtent is how far the axis text drawn above the plot reaches: an X
// axis at the top, then the Y axis names above that.
func axisTopExtent(x axis.Config, ys []axis.Config, labelSize float32) float32 {
	var e float32
	if xAxisOnTop(x) {
		e = axisOffset(x) + xAxisExtent(x, labelSize)
	}
	for _, y := range ys {
		if y.Name != "" {
			return e + yNameRise(labelSize)
		}
	}
	return e
}

// axisColors resolves an axis's line and label colours: the config's when
// set, the theme's otherwise.
func axisColors(cfg axis.Config, resolver *style.Resolver) (line, label color.Color) {
	line, label = cfg.LineColor, cfg.LabelColor
	if line == nil {
		line = resolver.AxisLineColor()
	}
	if label == nil {
		label = resolver.AxisLabelColor()
	}
	return line, label
}

// tickNorm is a tick's position along its axis in [0, 1], reversed for an
// Inverse axis.
// fittingTicks is every n-th tick of a category axis w wide, n the smallest
// that keeps its labels from running into each other. Which ones stay goes by
// the category, not by what is in view, so panning doesn't swap them.
func fittingTicks(ticks []axis.Tick, w, labelSize float32) []axis.Tick {
	if len(ticks) < 2 {
		return ticks
	}
	var widest float32
	for _, t := range ticks {
		widest = max(widest, bellui.MeasureText(t.Label, labelSize, bellui.TextStyle{}).Width)
	}
	apart := float32(math.Abs(ticks[1].Norm-ticks[0].Norm)) * w
	if widest == 0 || apart <= 0 {
		return ticks
	}
	const gap = 4
	step := int(math.Ceil(float64((widest + gap) / apart)))
	if step < 2 {
		return ticks
	}
	var fit []axis.Tick
	for _, t := range ticks {
		if int(math.Round(t.Value))%step == 0 {
			fit = append(fit, t)
		}
	}
	return fit
}

func tickNorm(t axis.Tick, inverse bool) float32 {
	if inverse {
		return float32(1 - t.Norm)
	}
	return float32(t.Norm)
}

// textWidth estimates the drawn width of s at size, as the tick labels do.
func textWidth(s string, size float32) float32 {
	return float32(len(s)) * size * 0.6
}

// renderXAxis draws an X axis along the bottom or top of the plot, moved
// out by its Offset: the axis line, a tick mark and label per tick, and the
// axis name centred beyond the labels, less the parts cfg.Hide hides. With
// SplitLineShow it also draws vertical grid lines across the plot where
// splitTicks puts them: at its ticks, or between the bands of a category axis.
func (r *chartRenderer) renderXAxis(cfg axis.Config, xScale axis.Scale, plotRect coord.Rect, resolver *style.Resolver) []core.CanvasObject {
	var objects []core.CanvasObject
	labelSize := resolver.LabelTextSize()
	lineColor, labelColor := axisColors(cfg, resolver)
	top := xAxisOnTop(cfg)

	y := plotRect.Y + plotRect.H + axisOffset(cfg)
	dir := float32(1) // away from the plot: down for the bottom axis
	if top {
		y = plotRect.Y - axisOffset(cfg)
		dir = -1
	}

	// labelY places a box of height h at distance gap beyond the axis line.
	labelY := func(gap, h float32) float32 {
		if top {
			return y - gap - h
		}
		return y + gap
	}

	// One pass over the ticks: grid lines go under the axis line, tick marks
	// and labels over it.
	var splits, marks []core.CanvasObject
	splitLines := cfg.SplitLine == axis.SplitLineShow
	gridColor := resolver.GridLineColor()
	if splitLines {
		for _, tick := range splitTicks(cfg, xScale) {
			px := plotRect.X + tickNorm(tick, cfg.Inverse)*plotRect.W
			splits = append(splits, bellui.With(canvas.NewLine(gridColor), func(l *canvas.Line) {
				l.SetPosition1(geo.NewPos(px, plotRect.Y))
				l.SetPosition2(geo.NewPos(px, plotRect.Y+plotRect.H))
				l.SetStrokeWidth(0.5)
			}))
		}
	}
	ticks := xScale.Ticks()
	if cfg.Type == axis.TypeCategory {
		ticks = fittingTicks(ticks, plotRect.W, labelSize)
	}
	for _, tick := range ticks {
		px := plotRect.X + tickNorm(tick, cfg.Inverse)*plotRect.W

		if !cfg.Hide.Ticks {
			marks = append(marks, bellui.With(canvas.NewLine(lineColor), func(l *canvas.Line) {
				l.SetPosition1(geo.NewPos(px, y))
				l.SetPosition2(geo.NewPos(px, y+4*dir))
				l.SetStrokeWidth(1)
			}))
		}

		if !cfg.Hide.Labels {
			label := canvas.NewText(tick.Label, labelColor)
			label.SetTextSize(labelSize)
			label.SetAlignment(bellui.TextAlignCenter)
			estWidth := textWidth(tick.Label, labelSize)
			label.Move(geo.NewPos(px-estWidth/2, labelY(axisLabelGap, axisRow(labelSize))))
			label.Resize(geo.NewSize(estWidth, axisRow(labelSize)))
			marks = append(marks, label)
		}
	}

	objects = append(objects, splits...)
	if !cfg.Hide.Line {
		objects = append(objects, bellui.With(canvas.NewLine(lineColor), func(l *canvas.Line) {
			l.SetPosition1(geo.NewPos(plotRect.X, y))
			l.SetPosition2(geo.NewPos(plotRect.X+plotRect.W, y))
			l.SetStrokeWidth(1)
		}))
	}
	objects = append(objects, marks...)

	if cfg.Name != "" {
		name := canvas.NewText(cfg.Name, labelColor)
		name.SetTextSize(labelSize)
		name.SetAlignment(bellui.TextAlignCenter)
		name.Move(geo.NewPos(plotRect.X, labelY(axisLabelGap+axisRow(labelSize), axisRow(labelSize))))
		name.Resize(geo.NewSize(plotRect.W, axisRow(labelSize)))
		objects = append(objects, name)
	}

	return objects
}

// splitTicks returns where an axis's grid lines go. A value, log or time axis
// draws them at its ticks. A category axis puts its ticks at the band centres,
// where its bars and points sit, so it draws its grid lines between the bands
// instead: n-1 lines for n visible categories, none at the plot edges (#757).
func splitTicks(cfg axis.Config, scale axis.Scale) []axis.Tick {
	ticks := scale.Ticks()
	if cfg.Type != axis.TypeCategory {
		return ticks
	}
	var between []axis.Tick
	for i := 1; i < len(ticks); i++ {
		between = append(between, axis.Tick{
			Value: (ticks[i-1].Value + ticks[i].Value) / 2,
			Norm:  (ticks[i-1].Norm + ticks[i].Norm) / 2,
		})
	}
	return between
}

// ySplitLines reports whether the Y axis at index draws grid lines: by
// default only the first one does.
func ySplitLines(cfg axis.Config, index int) bool {
	switch cfg.SplitLine {
	case axis.SplitLineShow:
		return true
	case axis.SplitLineHide:
		return false
	}
	return index == 0
}

// renderYAxis draws the Y axis at index on the side yAxisOnRight picks,
// moved out from the plot edge by its Offset: the axis line, a label per tick
// and the axis name above the axis, clear of an X axis drawn at the top
// (topX), less the parts cfg.Hide hides. A right-hand axis also draws tick
// marks. A left-hand axis's labels and name fill a band leftBand wide (the
// grid's left margin) ending at the axis. A name too wide for that moves
// along its row to stay inside the chart, 0 to chartWidth. The first Y axis,
// or any with SplitLineShow, also draws horizontal grid lines where
// splitTicks puts them.
func (r *chartRenderer) renderYAxis(cfg axis.Config, yScale axis.Scale, index int, topX axis.Config, plotRect coord.Rect, leftBand, chartWidth float32, resolver *style.Resolver) []core.CanvasObject {
	var objects []core.CanvasObject
	labelSize := resolver.LabelTextSize()
	lineColor, labelColor := axisColors(cfg, resolver)
	gridColor := resolver.GridLineColor()
	right := yAxisOnRight(cfg, index)
	splitLines := ySplitLines(cfg, index)

	x := plotRect.X - axisOffset(cfg)
	if right {
		x = plotRect.X + plotRect.W + axisOffset(cfg)
	}

	if !cfg.Hide.Line {
		objects = append(objects, bellui.With(canvas.NewLine(lineColor), func(l *canvas.Line) {
			l.SetPosition1(geo.NewPos(x, plotRect.Y))
			l.SetPosition2(geo.NewPos(x, plotRect.Y+plotRect.H))
			l.SetStrokeWidth(1)
		}))
	}

	gridLine := func(tick axis.Tick) {
		// Screen Y grows downwards, so the top of the axis is norm 1.
		py := plotRect.Y + (1-tickNorm(tick, cfg.Inverse))*plotRect.H
		objects = append(objects, bellui.With(canvas.NewLine(gridColor), func(l *canvas.Line) {
			l.SetPosition1(geo.NewPos(plotRect.X, py))
			l.SetPosition2(geo.NewPos(plotRect.X+plotRect.W, py))
			l.SetStrokeWidth(0.5)
		}))
	}
	// A category axis's grid lines sit between its ticks, so they are drawn
	// first. Any other axis draws each one with its tick, in the order it
	// always did (TestAxisLiteralConfigs_RenderAsBefore).
	atTicks := splitLines && cfg.Type != axis.TypeCategory
	if splitLines && !atTicks {
		for _, tick := range splitTicks(cfg, yScale) {
			gridLine(tick)
		}
	}

	for _, tick := range yScale.Ticks() {
		// Screen Y grows downwards, so the top of the axis is norm 1.
		py := plotRect.Y + (1-tickNorm(tick, cfg.Inverse))*plotRect.H

		if atTicks {
			gridLine(tick)
		}

		if right && !cfg.Hide.Ticks {
			objects = append(objects, bellui.With(canvas.NewLine(lineColor), func(l *canvas.Line) {
				l.SetPosition1(geo.NewPos(x, py))
				l.SetPosition2(geo.NewPos(x+4, py))
				l.SetStrokeWidth(1)
			}))
		}
		if cfg.Hide.Labels {
			continue
		}
		label := canvas.NewText(tick.Label, labelColor)
		label.SetTextSize(labelSize)
		if right {
			label.SetAlignment(bellui.TextAlignLeading)
			label.Move(geo.NewPos(x+axisLabelGap, py-labelSize/2))
			label.Resize(geo.NewSize(yRightLabelWidth, axisRow(labelSize)))
		} else {
			label.SetAlignment(bellui.TextAlignTrailing)
			label.Move(geo.NewPos(x-leftBand, py-labelSize/2))
			label.Resize(geo.NewSize(leftBand-resolver.Padding(), labelSize+4))
		}
		objects = append(objects, label)
	}

	if cfg.Name != "" {
		name := canvas.NewText(cfg.Name, labelColor)
		name.SetTextSize(labelSize)
		ny := plotRect.Y - yNameRise(labelSize)
		if xAxisOnTop(topX) {
			ny -= axisOffset(topX) + xAxisExtent(topX, labelSize)
		}
		// The name starts at a right axis and ends at a left one. One wider
		// than the room beyond the axis moves in along its row, which is
		// clear of the plot, so it is not drawn past the chart's edge and
		// clipped there (#1836).
		w := bellui.MeasureText(cfg.Name, labelSize, bellui.TextStyle{}).Width
		if right {
			name.SetAlignment(bellui.TextAlignLeading)
			name.Move(geo.NewPos(max(0, min(x, chartWidth-w)), ny))
			name.Resize(geo.NewSize(w, labelSize+4))
		} else {
			band := max(leftBand, w)
			name.SetAlignment(bellui.TextAlignTrailing)
			name.Move(geo.NewPos(max(0, x-band), ny))
			name.Resize(geo.NewSize(band, labelSize+4))
		}
		objects = append(objects, name)
	}

	return objects
}

// updateRange takes v into the range, unless it is the infinite bound that a
// series without any value reports (#1685).
func updateRange(min, max *float64, v float64) {
	if math.IsInf(v, 0) {
		return
	}
	if v < *min {
		*min = v
	}
	if v > *max {
		*max = v
	}
}

// withoutData reports whether a cartesian series has no data at all.
func withoutData(s series.Series) bool {
	switch s := s.(type) {
	case *series.LineSeries:
		return len(s.Data) == 0
	case *series.BarSeries:
		return len(s.Data) == 0
	case *series.PictorialSeries:
		return len(s.Data) == 0
	case *series.CandlestickSeries:
		return len(s.Data) == 0
	case *series.BoxplotSeries:
		return len(s.Data) == 0
	case *series.ScatterSeries:
		return s.PointCount() == 0
	case *series.EffectScatterSeries:
		return s.PointCount() == 0
	}
	return false
}

// getOrBuildRangeCache returns cached data ranges, rebuilding if missing.
func (r *chartRenderer) getOrBuildRangeCache(seriesList []series.Series, xScale axis.Scale, yScales []axis.Scale) *cachedRanges {
	numYAxes := len(yScales)
	r.chart.mu.RLock()
	cache := r.chart.rangeCache
	r.chart.mu.RUnlock()

	if cache != nil && len(cache.yRanges) == numYAxes {
		return cache
	}

	// Build fresh cache
	xMin, xMax := math.Inf(1), math.Inf(-1)
	yrs := make([]yRange, numYAxes)
	for i := range yrs {
		yrs[i] = yRange{math.Inf(1), math.Inf(-1)}
	}
	stackTotals := make(map[string][]float64)
	// The range each stack's values are in: its Y axis's, or the X axis's
	// when the stack lies.
	type span struct{ min, max *float64 }
	stackSpan := make(map[string]span)

	// A series without data reports zeros, which are a range only while no
	// series has any (#1685).
	counts := func(s series.Series) bool { return r.chart.IsSeriesVisible(s.Name()) && !withoutData(s) }
	if !slices.ContainsFunc(seriesList, counts) {
		counts = func(s series.Series) bool { return r.chart.IsSeriesVisible(s.Name()) }
	}

	for _, s := range seriesList {
		if !counts(s) {
			continue
		}
		yIdx := seriesYAxisIndex(s)
		if yIdx >= numYAxes {
			yIdx = 0
		}
		valueSpan := span{&yrs[yIdx].min, &yrs[yIdx].max}
		indexSpan := span{&xMin, &xMax}
		if lies(s, xScale, yScales) {
			valueSpan, indexSpan = indexSpan, valueSpan
		}
		// Stack totals
		if st, ok := s.(series.Stackable); ok {
			group := st.StackGroup()
			data := st.StackData()
			if group != "" && slices.ContainsFunc(data, func(v float64) bool { return !math.IsNaN(v) }) {
				stackTotals[group] = addToStack(stackTotals[group], data)
				stackSpan[group] = valueSpan
			}
		}
		// Data ranges
		if dr, ok := s.(series.DataRanger); ok {
			sxMin, sxMax, syMin, syMax := dr.DataRange()
			updateRange(indexSpan.min, indexSpan.max, sxMin)
			updateRange(indexSpan.min, indexSpan.max, sxMax)
			updateRange(valueSpan.min, valueSpan.max, syMin)
			updateRange(valueSpan.min, valueSpan.max, syMax)
		}
	}

	// Include stack totals in the range of the axis the stack's values are on
	for group, totals := range stackTotals {
		for _, t := range totals {
			updateRange(stackSpan[group].min, stackSpan[group].max, t)
		}
	}

	if math.IsInf(xMin, 1) {
		xMin, xMax = 0, 1
	}

	cache = &cachedRanges{
		xMin:        xMin,
		xMax:        xMax,
		yRanges:     yrs,
		stackTotals: stackTotals,
	}

	r.chart.mu.Lock()
	r.chart.rangeCache = cache
	r.chart.mu.Unlock()

	return cache
}
