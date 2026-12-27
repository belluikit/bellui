package test

import (
	"fmt"
	"image/color"
	"reflect"
	"sort"
	"strings"
	"unsafe"

	"github.com/belluikit/bellui/v2"
	belluicanvas "github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	col "github.com/belluikit/bellui/v2/internal/color"
	intdriver "github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
)

type markupRenderer struct {
	indentation int
	w           strings.Builder
}

// snapshot creates a new snapshot of the current render tree.
func snapshot(c core.Canvas) string {
	r := markupRenderer{}
	r.writeCanvas(c)
	return r.w.String()
}

func (r *markupRenderer) setAlignmentAttr(attrs map[string]*string, name string, a bellui.TextAlign) {
	var value string
	switch a {
	case bellui.TextAlignLeading:
		// default mode, don’t add an attr
	case bellui.TextAlignCenter:
		value = "center"
	case bellui.TextAlignTrailing:
		value = "trailing"
	default:
		value = fmt.Sprintf("unknown alignment: %d", a)
	}
	r.setStringAttr(attrs, name, value)
}

func (r *markupRenderer) setBoolAttr(attrs map[string]*string, name string, b bool) {
	if !b {
		return
	}
	attrs[name] = nil
}

func (r *markupRenderer) setColorAttr(attrs map[string]*string, name string, c color.Color) {
	r.setColorAttrWithDefault(attrs, name, c, color.Transparent)
}

func (r *markupRenderer) setColorAttrWithDefault(attrs map[string]*string, name string, c color.Color, d color.Color) {
	if c == nil || c == d {
		return
	}

	if value := knownColor(c); value != "" {
		r.setStringAttr(attrs, name, value)
		return
	}

	rd, g, b, a := col.ToNRGBA(c)
	r.setStringAttr(attrs, name, fmt.Sprintf("rgba(%d,%d,%d,%d)", uint8(rd), uint8(g), uint8(b), uint8(a)))
}

func (r *markupRenderer) setFillModeAttr(attrs map[string]*string, name string, m belluicanvas.ImageFill) {
	var fillMode string
	switch m {
	case belluicanvas.ImageFillStretch:
		// default mode, don’t add an attr
	case belluicanvas.ImageFillContain:
		fillMode = "contain"
	case belluicanvas.ImageFillOriginal:
		fillMode = "original"
	default:
		fillMode = fmt.Sprintf("unknown fill mode: %d", m)
	}
	r.setStringAttr(attrs, name, fillMode)
}

func (r *markupRenderer) setFloatAttr(attrs map[string]*string, name string, f float64) {
	r.setFloatAttrWithDefault(attrs, name, f, 0)
}

func (r *markupRenderer) setFloatAttrWithDefault(attrs map[string]*string, name string, f float64, d float64) {
	if f == d {
		return
	}
	value := fmt.Sprintf("%g", f)
	attrs[name] = &value
}

func (r *markupRenderer) setFloatsAttr(attrs map[string]*string, name string, values []float32) {
	if len(values) == 0 {
		return
	}
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = fmt.Sprintf("%g", v)
	}
	r.setStringAttr(attrs, name, strings.Join(parts, ","))
}

func (r *markupRenderer) setFillRuleAttr(attrs map[string]*string, name string, f belluicanvas.FillRule) {
	var value string
	switch f {
	case belluicanvas.FillRuleWinding:
		// default rule, don’t add an attr
	case belluicanvas.FillRuleEvenOdd:
		value = "evenOdd"
	default:
		value = fmt.Sprintf("unknown fill rule: %d", f)
	}
	r.setStringAttr(attrs, name, value)
}

func (r *markupRenderer) setLineCapAttr(attrs map[string]*string, name string, c belluicanvas.LineCap) {
	var value string
	switch c {
	case belluicanvas.LineCapButt:
		// default cap, don’t add an attr
	case belluicanvas.LineCapRound:
		value = "round"
	case belluicanvas.LineCapSquare:
		value = "square"
	default:
		value = fmt.Sprintf("unknown line cap: %d", c)
	}
	r.setStringAttr(attrs, name, value)
}

func (r *markupRenderer) setLineJoinAttr(attrs map[string]*string, name string, j belluicanvas.LineJoin) {
	var value string
	switch j {
	case belluicanvas.LineJoinMiter:
		// default join, don’t add an attr
	case belluicanvas.LineJoinRound:
		value = "round"
	case belluicanvas.LineJoinBevel:
		value = "bevel"
	default:
		value = fmt.Sprintf("unknown line join: %d", j)
	}
	r.setStringAttr(attrs, name, value)
}

// setPathAttr encodes path elements the way SVG's "d" does — a command letter
// followed by its control points — so a master stays readable and diffs point
// at the segment that moved.
func (r *markupRenderer) setPathAttr(attrs map[string]*string, name string, elements []belluicanvas.PathElement) {
	if len(elements) == 0 {
		return
	}

	var d strings.Builder
	for i, e := range elements {
		if i > 0 {
			d.WriteRune(' ')
		}
		switch e.Cmd() {
		case belluicanvas.PathMoveTo:
			fmt.Fprintf(&d, "M%s", formatPoint(e.Point(0)))
		case belluicanvas.PathLineTo:
			fmt.Fprintf(&d, "L%s", formatPoint(e.Point(0)))
		case belluicanvas.PathQuadTo:
			fmt.Fprintf(&d, "Q%s %s", formatPoint(e.Point(0)), formatPoint(e.Point(1)))
		case belluicanvas.PathCubicTo:
			fmt.Fprintf(&d, "C%s %s %s", formatPoint(e.Point(0)), formatPoint(e.Point(1)), formatPoint(e.Point(2)))
		case belluicanvas.PathClose:
			d.WriteRune('Z')
		default:
			fmt.Fprintf(&d, "unknown path command: %d", e.Cmd())
		}
	}
	r.setStringAttr(attrs, name, d.String())
}

func (r *markupRenderer) setTextStyleAttrs(attrs map[string]*string, s bellui.TextStyle) {
	r.setBoolAttr(attrs, "bold", s.Bold)
	r.setBoolAttr(attrs, "italic", s.Italic)
	r.setBoolAttr(attrs, "monospace", s.Monospace)
	r.setBoolAttr(attrs, "symbol", s.Symbol)
	r.setBoolAttr(attrs, "underline", s.Underline)
	r.setBoolAttr(attrs, "strikethrough", s.Strikethrough)
}

func (r *markupRenderer) setVec3Attr(attrs map[string]*string, name string, v belluicanvas.Vec3) {
	if v == (belluicanvas.Vec3{}) {
		return
	}
	value := fmt.Sprintf("%g,%g,%g", v.X, v.Y, v.Z)
	attrs[name] = &value
}

func formatPoint(p geo.Position) string {
	return fmt.Sprintf("%g,%g", p.X, p.Y)
}

func (r *markupRenderer) setFloatPosAttr(attrs map[string]*string, name string, x, y float64) {
	if x == 0 && y == 0 {
		return
	}
	value := fmt.Sprintf("%g,%g", x, y)
	attrs[name] = &value
}

func (r *markupRenderer) setSizeAttrWithDefault(attrs map[string]*string, name string, i float32, d float32) {
	if int(i) == int(d) {
		return
	}
	value := fmt.Sprintf("%d", int(i))
	attrs[name] = &value
}

func (r *markupRenderer) setPosAttr(attrs map[string]*string, name string, pos geo.Position) {
	if int(pos.X) == 0 && int(pos.Y) == 0 {
		return
	}
	value := fmt.Sprintf("%d,%d", int(pos.X), int(pos.Y))
	attrs[name] = &value
}

func (r *markupRenderer) setResourceAttr(attrs map[string]*string, name string, rsc bellui.Resource) {
	if rsc == nil {
		return
	}

	named := false
	if value := knownResource(rsc); value != "" {
		r.setStringAttr(attrs, name, value)
		named = true
	}

	var variant string
	switch t := rsc.(type) {
	case *theme.DisabledResource:
		variant = "disabled"
	case *theme.ErrorThemedResource:
		variant = "error"
	case *theme.InvertedThemedResource:
		variant = "inverted"
	case *theme.PrimaryThemedResource:
		variant = "primary"
	case *theme.ThemedResource:
		variant = string(t.ColorName)
		if variant == "" {
			variant = "foreground"
		}
	default:
		r.setStringAttr(attrs, name, rsc.Name())
		return
	}

	if !named {
		// That’s some magic to access the private `source` field of the themed resource.
		v := reflect.ValueOf(rsc).Elem().Field(0)
		src := reflect.NewAt(v.Type(), unsafe.Pointer(v.UnsafeAddr())).Elem().Interface().(bellui.Resource)
		r.setResourceAttr(attrs, name, src)
	}
	r.setStringAttr(attrs, "themed", variant)
}

func (r *markupRenderer) setScaleModeAttr(attrs map[string]*string, name string, m belluicanvas.ImageScale) {
	var scaleMode string
	switch m {
	case belluicanvas.ImageScaleSmooth:
		// default mode, don’t add an attr
	case belluicanvas.ImageScalePixels:
		scaleMode = "pixels"
	default:
		scaleMode = fmt.Sprintf("unknown scale mode: %d", m)
	}
	r.setStringAttr(attrs, name, scaleMode)
}

func (r *markupRenderer) setSizeAttr(attrs map[string]*string, name string, size geo.Size) {
	value := fmt.Sprintf("%dx%d", int(size.Width), int(size.Height))
	attrs[name] = &value
}

func (r *markupRenderer) setStringAttr(attrs map[string]*string, name string, s string) {
	if s == "" {
		return
	}
	attrs[name] = &s
}

func (r *markupRenderer) writeCanvas(c core.Canvas) {
	attrs := map[string]*string{}
	r.setSizeAttr(attrs, "size", c.Size())
	if tc, ok := c.(WindowlessCanvas); ok {
		r.setBoolAttr(attrs, "padded", tc.Padded())
	}
	r.writeTag("canvas", false, attrs)
	r.w.WriteRune('\n')
	r.indentation++
	r.writeTag("content", false, nil)
	r.w.WriteRune('\n')
	r.indentation++
	intdriver.WalkVisibleObjectTree(c.Content(), r.writeCanvasObject, r.writeCloseCanvasObject)
	r.indentation--
	r.writeIndent()
	r.writeCloseTag("content")
	for _, o := range c.Overlays().List() {
		r.writeTag("overlay", false, nil)
		r.w.WriteRune('\n')
		r.indentation++
		intdriver.WalkVisibleObjectTree(o, r.writeCanvasObject, r.writeCloseCanvasObject)
		r.indentation--
		r.writeIndent()
		r.writeCloseTag("overlay")
	}
	r.indentation--
	r.writeIndent()
	r.writeCloseTag("canvas")
}

func (r *markupRenderer) writeCanvasObject(obj core.CanvasObject, _, _ geo.Position, _ geo.Size) bool {
	attrs := map[string]*string{}
	r.setPosAttr(attrs, "pos", obj.Position())
	r.setSizeAttr(attrs, "size", obj.Size())
	switch o := obj.(type) {
	case *belluicanvas.Circle:
		r.writeCircle(o, attrs)
	case *belluicanvas.Image:
		r.writeImage(o, attrs)
	case *belluicanvas.Line:
		r.writeLine(o, attrs)
	case *belluicanvas.LinearGradient:
		r.writeLinearGradient(o, attrs)
	case *belluicanvas.RadialGradient:
		r.writeRadialGradient(o, attrs)
	case *belluicanvas.Raster:
		r.writeRaster(o, attrs)
	case *belluicanvas.Polygon:
		r.writePolygon(o, attrs)
	case *belluicanvas.Rectangle:
		r.writeRectangle(o, attrs)
	case *belluicanvas.Text:
		r.writeText(o, attrs)
	case *bellui.Container:
		r.writeContainer(o, attrs)
	case core.Widget:
		r.writeWidget(o, attrs)
	case *layout.Spacer:
		r.writeSpacer(o, attrs)
	case *belluicanvas.Arc:
		r.writeArc(o, attrs)
	case *belluicanvas.BoxShadow:
		r.writeBoxShadow(o, attrs)
	case *belluicanvas.Path:
		r.writePath(o, attrs)
	case *belluicanvas.TextOnPath:
		r.writeTextOnPath(o, attrs)
	case *belluicanvas.StyledText:
		r.writeStyledText(o, attrs)
	case *belluicanvas.BackdropBlur:
		r.writeBackdropBlur(o, attrs)
	case *belluicanvas.Ripple:
		r.writeRipple(o, attrs)
	case *belluicanvas.Scene3D:
		r.writeScene3D(o, attrs)
	//lint:ignore SA1019 deprecated, but the GL painter draws it and the others must handle it (#1625)
	case *belluicanvas.GLView:
		r.writeGLView(o, attrs)
	default:
		panic(fmt.Sprint("please add support for ", reflect.TypeOf(o)))
	}

	return false
}

func (r *markupRenderer) writeArc(a *belluicanvas.Arc, attrs map[string]*string) {
	r.setColorAttr(attrs, "fillColor", a.FillColor)
	r.setFloatAttr(attrs, "cutoutRatio", float64(a.CutoutRatio))
	r.setFloatAttr(attrs, "startAngle", float64(a.StartAngle))
	r.setFloatAttr(attrs, "endAngle", float64(a.EndAngle))
	r.setFloatAttr(attrs, "radius", float64(a.CornerRadius))
	r.setColorAttr(attrs, "strokeColor", a.StrokeColor)
	r.setFloatAttr(attrs, "strokeWidth", float64(a.StrokeWidth))
	r.writeTag("arc", true, attrs)
}

func (r *markupRenderer) writeCircle(c *belluicanvas.Circle, attrs map[string]*string) {
	r.setColorAttr(attrs, "fillColor", c.FillColor)
	r.setColorAttr(attrs, "strokeColor", c.StrokeColor)
	r.setFloatAttr(attrs, "strokeWidth", float64(c.StrokeWidth))
	r.writeTag("circle", true, attrs)
}

func (r *markupRenderer) writeCloseCanvasObject(o core.CanvasObject, _ geo.Position, _ core.CanvasObject) {
	switch o.(type) {
	case *bellui.Container:
		r.indentation--
		r.writeIndent()
		r.writeCloseTag("container")
	case core.Widget:
		r.indentation--
		r.writeIndent()
		r.writeCloseTag("widget")
	}
}

func (r *markupRenderer) writeCloseTag(name string) {
	r.w.WriteString("</")
	r.w.WriteString(name)
	r.w.WriteString(">\n")
}

func (r *markupRenderer) writeContainer(_ *bellui.Container, attrs map[string]*string) {
	r.writeTag("container", false, attrs)
	r.w.WriteRune('\n')
	r.indentation++
}

func (r *markupRenderer) writeIndent() {
	for i := 0; i < r.indentation; i++ {
		r.w.WriteRune('\t')
	}
}

func (r *markupRenderer) writeImage(i *belluicanvas.Image, attrs map[string]*string) {
	r.setStringAttr(attrs, "file", i.File)
	r.setResourceAttr(attrs, "rsc", i.Resource)
	if i.File == "" && i.Resource == nil {
		r.setBoolAttr(attrs, "img", i.Image != nil)
	}
	r.setFloatAttr(attrs, "translucency", i.Translucency)
	r.setFillModeAttr(attrs, "fillMode", i.FillMode)
	r.setScaleModeAttr(attrs, "scaleMode", i.ScaleMode)
	if i.Size().Width == theme.IconInlineSize() && i.Size().Height == i.Size().Width {
		r.setStringAttr(attrs, "size", "iconInlineSize")
	}
	r.writeTag("image", true, attrs)
}

func (r *markupRenderer) writeLine(l *belluicanvas.Line, attrs map[string]*string) {
	r.setColorAttr(attrs, "strokeColor", l.StrokeColor)
	r.setFloatAttrWithDefault(attrs, "strokeWidth", float64(l.StrokeWidth), 1)
	r.writeTag("line", true, attrs)
}

func (r *markupRenderer) writeLinearGradient(g *belluicanvas.LinearGradient, attrs map[string]*string) {
	r.setColorAttr(attrs, "startColor", g.StartColor)
	r.setColorAttr(attrs, "endColor", g.EndColor)
	r.setFloatAttr(attrs, "angle", g.Angle)
	r.writeTag("linearGradient", true, attrs)
}

func (r *markupRenderer) writeRadialGradient(g *belluicanvas.RadialGradient, attrs map[string]*string) {
	r.setColorAttr(attrs, "startColor", g.StartColor)
	r.setColorAttr(attrs, "endColor", g.EndColor)
	r.setFloatPosAttr(attrs, "centerOffset", g.CenterOffsetX, g.CenterOffsetY)
	r.writeTag("radialGradient", true, attrs)
}

func (r *markupRenderer) writeRaster(rst *belluicanvas.Raster, attrs map[string]*string) {
	r.setFloatAttr(attrs, "translucency", rst.Translucency)
	r.writeTag("raster", true, attrs)
}

func (r *markupRenderer) writePolygon(rct *belluicanvas.Polygon, attrs map[string]*string) {
	r.setColorAttr(attrs, "fillColor", rct.FillColor)
	r.setColorAttr(attrs, "strokeColor", rct.StrokeColor)
	r.setFloatAttr(attrs, "strokeWidth", float64(rct.StrokeWidth))
	r.setFloatAttr(attrs, "radius", float64(rct.CornerRadius))
	r.setFloatAttr(attrs, "angle", float64(rct.Angle))
	r.setFloatAttr(attrs, "sides", float64(rct.Sides))
	r.writeTag("polygon", true, attrs)
}

func (r *markupRenderer) writeRectangle(rct *belluicanvas.Rectangle, attrs map[string]*string) {
	r.setColorAttr(attrs, "fillColor", rct.FillColor)
	r.setColorAttr(attrs, "strokeColor", rct.StrokeColor)
	r.setFloatAttr(attrs, "strokeWidth", float64(rct.StrokeWidth))
	r.setFloatAttr(attrs, "radius", float64(rct.CornerRadius))
	r.setFloatAttr(attrs, "aspect", float64(rct.Aspect))
	r.setFloatAttr(attrs, "topRightRadius", float64(rct.TopRightCornerRadius))
	r.setFloatAttr(attrs, "topLeftRadius", float64(rct.TopLeftCornerRadius))
	r.setFloatAttr(attrs, "bottomRightRadius", float64(rct.BottomRightCornerRadius))
	r.setFloatAttr(attrs, "bottomLeftRadius", float64(rct.BottomLeftCornerRadius))
	r.writeTag("rectangle", true, attrs)
}

func (r *markupRenderer) writeBoxShadow(s *belluicanvas.BoxShadow, attrs map[string]*string) {
	r.setColorAttr(attrs, "color", s.Color)
	r.setFloatAttr(attrs, "blurRadius", float64(s.BlurRadius))
	r.setFloatAttr(attrs, "cornerRadius", float64(s.CornerRadius))
	r.setFloatAttr(attrs, "offsetX", float64(s.OffsetX))
	r.setFloatAttr(attrs, "offsetY", float64(s.OffsetY))
	r.writeTag("boxShadow", true, attrs)
}

func (r *markupRenderer) writePath(p *belluicanvas.Path, attrs map[string]*string) {
	r.setColorAttr(attrs, "fillColor", p.FillColor)
	r.setFillRuleAttr(attrs, "fillRule", p.FillRule)
	r.setColorAttr(attrs, "strokeColor", p.StrokeColor)
	r.setFloatAttr(attrs, "strokeWidth", float64(p.StrokeWidth))
	r.setLineCapAttr(attrs, "lineCap", p.LineCap)
	r.setLineJoinAttr(attrs, "lineJoin", p.LineJoin)
	r.setFloatAttr(attrs, "miterLimit", float64(p.MiterLimit))
	r.setFloatsAttr(attrs, "dash", p.DashPattern)
	r.setFloatAttr(attrs, "dashOffset", float64(p.DashOffset))
	r.setPathAttr(attrs, "d", p.Elements())
	r.writeTag("path", true, attrs)
}

func (r *markupRenderer) writeTextOnPath(t *belluicanvas.TextOnPath, attrs map[string]*string) {
	r.setColorAttrWithDefault(attrs, "color", t.Color, theme.Color(theme.ColorNameForeground))
	r.setSizeAttrWithDefault(attrs, "textSize", t.TextSize, theme.TextSize())
	r.setTextStyleAttrs(attrs, t.TextStyle)
	r.setResourceAttr(attrs, "font", t.FontSource)
	r.setFloatAttr(attrs, "offset", float64(t.Offset))
	r.setFloatAttr(attrs, "baselineShift", float64(t.BaselineShift))
	r.setPathAttr(attrs, "d", t.Elements())
	r.writeTag("textOnPath", false, attrs)
	r.w.WriteString(t.Text)
	r.writeCloseTag("textOnPath")
}

func (r *markupRenderer) writeStyledText(st *belluicanvas.StyledText, attrs map[string]*string) {
	r.setColorAttrWithDefault(attrs, "color", st.Color, theme.Color(theme.ColorNameForeground))
	r.setAlignmentAttr(attrs, "alignment", st.Alignment)
	r.setSizeAttrWithDefault(attrs, "textSize", st.TextSize, theme.TextSize())
	r.writeTag("styledText", false, attrs)
	r.w.WriteRune('\n')

	r.indentation++
	for _, run := range st.Runs {
		runAttrs := map[string]*string{}
		// A run inherits colour, size and font from the parent when its own
		// are unset, so an absent attribute here means "inherited".
		r.setColorAttr(runAttrs, "color", run.Color)
		r.setSizeAttrWithDefault(runAttrs, "textSize", run.TextSize, 0)
		r.setTextStyleAttrs(runAttrs, run.TextStyle)
		r.setResourceAttr(runAttrs, "font", run.FontSource)
		r.writeTag("run", false, runAttrs)
		r.w.WriteString(run.Text)
		r.writeCloseTag("run")
	}
	r.indentation--

	r.writeIndent()
	r.writeCloseTag("styledText")
}

func (r *markupRenderer) writeBackdropBlur(b *belluicanvas.BackdropBlur, attrs map[string]*string) {
	r.setFloatAttr(attrs, "blurRadius", float64(b.BlurRadius))
	r.writeTag("backdropBlur", true, attrs)
}

func (r *markupRenderer) writeRipple(rp *belluicanvas.Ripple, attrs map[string]*string) {
	r.setFloatPosAttr(attrs, "center", float64(rp.Center.X), float64(rp.Center.Y))
	r.setFloatAttr(attrs, "radius", float64(rp.Radius))
	r.setColorAttr(attrs, "color", rp.Color)
	r.setFloatAttr(attrs, "opacity", float64(rp.Opacity))
	r.setFloatAttr(attrs, "cornerRadius", float64(rp.CornerRadius))
	r.writeTag("ripple", true, attrs)
}

func (r *markupRenderer) writeScene3D(s *belluicanvas.Scene3D, attrs map[string]*string) {
	r.setColorAttr(attrs, "background", s.Background)
	r.setBoolAttr(attrs, "backfaceCulling", s.BackfaceCulling)
	// Mesh geometry is far too large to assert on; the counts plus the camera
	// are what a markup master can meaningfully pin down.
	r.setFloatAttr(attrs, "meshes", float64(len(s.Meshes)))
	r.setFloatAttr(attrs, "lights", float64(len(s.Lights)))
	r.setVec3Attr(attrs, "cameraPos", s.Camera.Position)
	r.setVec3Attr(attrs, "cameraTarget", s.Camera.Target)
	r.setFloatAttr(attrs, "fov", float64(s.Camera.FOV))
	r.writeTag("scene3D", true, attrs)
}

// writeGLView records only that a GLView is present. Its content is drawn by
// an application callback into a live GL context, which the software painter
// behind these tests does not have — there is nothing else to serialise.
//
//lint:ignore SA1019 deprecated, but the GL painter draws it and the others must handle it (#1625)
func (r *markupRenderer) writeGLView(v *belluicanvas.GLView, attrs map[string]*string) {
	r.setBoolAttr(attrs, "render", v.Render != nil)
	r.writeTag("glView", true, attrs)
}

func (r *markupRenderer) writeSpacer(_ *layout.Spacer, attrs map[string]*string) {
	r.writeTag("spacer", true, attrs)
}

func (r *markupRenderer) writeTag(name string, isEmpty bool, attrs map[string]*string) {
	r.writeIndent()
	r.w.WriteRune('<')
	r.w.WriteString(name)
	for _, key := range sortedKeys(attrs) {
		r.w.WriteRune(' ')
		r.w.WriteString(key)
		if attrs[key] != nil {
			r.w.WriteString("=\"")
			r.w.WriteString(*attrs[key])
			r.w.WriteRune('"')
		}

	}
	if isEmpty {
		r.w.WriteString("/>\n")
	} else {
		r.w.WriteRune('>')
	}
}

func (r *markupRenderer) writeText(t *belluicanvas.Text, attrs map[string]*string) {
	r.setColorAttrWithDefault(attrs, "color", t.Color, theme.Color(theme.ColorNameForeground))
	r.setAlignmentAttr(attrs, "alignment", t.Alignment)
	r.setSizeAttrWithDefault(attrs, "textSize", t.TextSize, theme.TextSize())
	r.setBoolAttr(attrs, "bold", t.TextStyle.Bold)
	r.setBoolAttr(attrs, "italic", t.TextStyle.Italic)
	r.setBoolAttr(attrs, "monospace", t.TextStyle.Monospace)
	r.writeTag("text", false, attrs)
	r.w.WriteString(t.Text)
	r.writeCloseTag("text")
}

func (r *markupRenderer) writeWidget(w core.Widget, attrs map[string]*string) {
	r.setStringAttr(attrs, "type", reflect.TypeOf(w).String())
	r.writeTag("widget", false, attrs)
	r.w.WriteRune('\n')
	r.indentation++
}

func nrgbaColor(c color.Color) color.NRGBA {
	// using ColorToNRGBA to avoid problems with colors with 16-bit components or alpha values that aren't 0 or the maximum possible alpha value
	r, g, b, a := col.ToNRGBA(c)
	return color.NRGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: uint8(a)}
}

//gocyclo:ignore
func knownColor(c color.Color) string {
	switch nrgbaColor(c) {
	case nrgbaColor(theme.Color(theme.ColorNameBackground)):
		return "background"
	case nrgbaColor(theme.Color(theme.ColorNameButton)):
		return "button"
	case nrgbaColor(theme.Color(theme.ColorNameDisabledButton)):
		return "disabled button"
	case nrgbaColor(theme.Color(theme.ColorNameDisabled)):
		return "disabled"
	case nrgbaColor(theme.Color(theme.ColorNameError)):
		return "error"
	case nrgbaColor(theme.Color(theme.ColorNameFocus)):
		return "focus"
	case nrgbaColor(theme.Color(theme.ColorNameForeground)):
		return "foreground"
	case nrgbaColor(theme.Color(theme.ColorNameForegroundOnError)):
		return "foregroundOnError"
	case nrgbaColor(theme.Color(theme.ColorNameForegroundOnPrimary)):
		return "foregroundOnPrimary"
	case nrgbaColor(theme.Color(theme.ColorNameForegroundOnSuccess)):
		return "foregroundOnSuccess"
	case nrgbaColor(theme.Color(theme.ColorNameForegroundOnWarning)):
		return "foregroundOnWarning"
	case nrgbaColor(theme.Color(theme.ColorNameHeaderBackground)):
		return "headerBackground"
	case nrgbaColor(theme.Color(theme.ColorNameHover)):
		return "hover"
	case nrgbaColor(theme.Color(theme.ColorNameHyperlink)):
		return "hyperlink"
	case nrgbaColor(theme.Color(theme.ColorNameInputBackground)):
		return "inputBackground"
	case nrgbaColor(theme.Color(theme.ColorNameInputBorder)):
		return "inputBorder"
	case nrgbaColor(theme.Color(theme.ColorNameMenuBackground)):
		return "menuBackground"
	case nrgbaColor(theme.Color(theme.ColorNameOverlayBackground)):
		return "overlayBackground"
	case nrgbaColor(theme.Color(theme.ColorNamePlaceHolder)):
		return "placeholder"
	case nrgbaColor(theme.Color(theme.ColorNamePressed)):
		return "pressed"
	case nrgbaColor(theme.Color(theme.ColorNamePrimary)):
		return "primary"
	case nrgbaColor(theme.Color(theme.ColorNameScrollBar)):
		return "scrollbar"
	case nrgbaColor(theme.Color(theme.ColorNameScrollBarBackground)):
		return "scrollbarBackground"
	case nrgbaColor(theme.Color(theme.ColorNameSelection)):
		return "selection"
	case nrgbaColor(theme.Color(theme.ColorNameSeparator)):
		return "separator"
	case nrgbaColor(theme.Color(theme.ColorNameSuccess)):
		return "success"
	case nrgbaColor(theme.Color(theme.ColorNameShadow)):
		return "shadow"
	case nrgbaColor(theme.Color(theme.ColorNameWarning)):
		return "warning"
	default:
		return ""
	}
}

//gocyclo:ignore
func knownResource(rsc bellui.Resource) string {
	switch rsc {
	case theme.CancelIcon():
		return "cancelIcon"
	case theme.CheckButtonCheckedIcon():
		return "checkButtonCheckedIcon"
	case theme.CheckButtonFillIcon():
		return "checkButtonFillIcon"
	case theme.CheckButtonIcon():
		return "checkButtonIcon"
	case theme.ColorAchromaticIcon():
		return "colorAchromaticIcon"
	case theme.ColorChromaticIcon():
		return "colorChromaticIcon"
	case theme.ColorPaletteIcon():
		return "colorPaletteIcon"
	case theme.ComputerIcon():
		return "computerIcon"
	case theme.ConfirmIcon():
		return "confirmIcon"
	case theme.ContentAddIcon():
		return "contentAddIcon"
	case theme.ContentClearIcon():
		return "contentClearIcon"
	case theme.ContentCopyIcon():
		return "contentCopyIcon"
	case theme.ContentCutIcon():
		return "contentCutIcon"
	case theme.ContentPasteIcon():
		return "contentPasteIcon"
	case theme.ContentRedoIcon():
		return "contentRedoIcon"
	case theme.ContentRemoveIcon():
		return "contentRemoveIcon"
	case theme.ContentUndoIcon():
		return "contentUndoIcon"
	case theme.DeleteIcon():
		return "deleteIcon"
	case theme.DesktopIcon():
		return "desktopIcon"
	case theme.DocumentCreateIcon():
		return "documentCreateIcon"
	case theme.DocumentIcon():
		return "documentIcon"
	case theme.DocumentPrintIcon():
		return "documentPrintIcon"
	case theme.DocumentSaveIcon():
		return "documentSaveIcon"
	case theme.DownloadIcon():
		return "downloadIcon"
	case theme.ErrorIcon():
		return "errorIcon"
	case theme.FileApplicationIcon():
		return "fileApplicationIcon"
	case theme.FileAudioIcon():
		return "fileAudioIcon"
	case theme.FileIcon():
		return "fileIcon"
	case theme.FileImageIcon():
		return "fileImageIcon"
	case theme.FileTextIcon():
		return "fileTextIcon"
	case theme.FileVideoIcon():
		return "fileVideoIcon"
	case theme.FolderIcon():
		return "folderIcon"
	case theme.FolderNewIcon():
		return "folderNewIcon"
	case theme.FolderOpenIcon():
		return "folderOpenIcon"
	case theme.HelpIcon():
		return "helpIcon"
	case theme.FavoriteIcon():
		return "favoriteIcon"
	case theme.FavoriteBorderIcon():
		return "favoriteBorderIcon"
	case theme.BookmarkIcon():
		return "bookmarkIcon"
	case theme.BookmarkBorderIcon():
		return "bookmarkBorderIcon"
	case theme.NotificationsIcon():
		return "notificationsIcon"
	case theme.ClosedCaptionIcon():
		return "closedCaptionIcon"
	case theme.ClosedCaptionOffIcon():
		return "closedCaptionOffIcon"
	case theme.ShoppingCartIcon():
		return "shoppingCartIcon"
	case theme.AddShoppingCartIcon():
		return "addShoppingCartIcon"
	case theme.StorefrontIcon():
		return "storefrontIcon"
	case theme.ShoppingBagIcon():
		return "shoppingBagIcon"
	case theme.WorkspacePremiumIcon():
		return "workspacePremiumIcon"
	case theme.DiamondIcon():
		return "diamondIcon"
	case theme.AutorenewIcon():
		return "autorenewIcon"
	case theme.CardMembershipIcon():
		return "cardMembershipIcon"
	case theme.CreditCardIcon():
		return "creditCardIcon"
	case theme.ReceiptLongIcon():
		return "receiptLongIcon"
	case theme.LockIcon():
		return "lockIcon"
	case theme.ShareIcon():
		return "shareIcon"
	case theme.AccountCancelIcon():
		return "accountCancelIcon"
	case theme.PlaceIcon():
		return "placeIcon"
	case theme.PeopleIcon():
		return "peopleIcon"
	case theme.ChildIcon():
		return "childIcon"
	case theme.HistoryIcon():
		return "historyIcon"
	case theme.HomeIcon():
		return "homeIcon"
	case theme.InfoIcon():
		return "infoIcon"
	case theme.MailAttachmentIcon():
		return "mailAttachementIcon"
	case theme.MailComposeIcon():
		return "mailComposeIcon"
	case theme.MailForwardIcon():
		return "mailForwardIcon"
	case theme.MailReplyAllIcon():
		return "mailReplyAllIcon"
	case theme.MailReplyIcon():
		return "mailReplyIcon"
	case theme.MailSendIcon():
		return "mailSendIcon"
	case theme.MediaFastForwardIcon():
		return "mediaFastForwardIcon"
	case theme.MediaFastRewindIcon():
		return "mediaFastRewindIcon"
	case theme.MediaPauseIcon():
		return "mediaPauseIcon"
	case theme.MediaPlayIcon():
		return "mediaPlayIcon"
	case theme.MediaRecordIcon():
		return "mediaRecordIcon"
	case theme.MediaReplayIcon():
		return "mediaReplayIcon"
	case theme.MediaSkipNextIcon():
		return "mediaSkipNextIcon"
	case theme.MediaSkipPreviousIcon():
		return "mediaSkipPreviousIcon"
	case theme.MenuDropDownIcon():
		return "menuDropDownIcon"
	case theme.MenuDropUpIcon():
		return "menuDropUpIcon"
	case theme.MenuExpandIcon():
		return "menuExpandIcon"
	case theme.MenuIcon():
		return "menuIcon"
	case theme.MoveDownIcon():
		return "moveDownIcon"
	case theme.MoveUpIcon():
		return "moveUpIcon"
	case theme.NavigateBackIcon():
		return "navigateBackIcon"
	case theme.NavigateNextIcon():
		return "navigateNextIcon"
	case theme.QuestionIcon():
		return "questionIcon"
	case theme.RadioButtonCheckedIcon():
		return "radioButtonCheckedIcon"
	case theme.RadioButtonFillIcon():
		return "radioButtonFillIcon"
	case theme.RadioButtonIcon():
		return "radioButtonIcon"
	case theme.SearchIcon():
		return "searchIcon"
	case theme.SearchReplaceIcon():
		return "searchReplaceIcon"
	case theme.SettingsIcon():
		return "settingsIcon"
	case theme.StorageIcon():
		return "storageIcon"
	case theme.ViewFullScreenIcon():
		return "viewFullScreenIcon"
	case theme.ViewRefreshIcon():
		return "viewRefreshIcon"
	case theme.ViewRestoreIcon():
		return "viewRestoreIcon"
	case theme.VisibilityIcon():
		return "visibilityIcon"
	case theme.VisibilityOffIcon():
		return "visibilityOffIcon"
	case theme.VolumeDownIcon():
		return "volumeDownIcon"
	case theme.VolumeMuteIcon():
		return "volumeMuteIcon"
	case theme.VolumeUpIcon():
		return "volumeUpIcon"
	case theme.WarningIcon():
		return "warningIcon"
	case theme.ZoomFitIcon():
		return "zoomFitIcon"
	case theme.ZoomInIcon():
		return "zoomInIcon"
	case theme.ZoomOutIcon():
		return "zoomOutIcon"
	default:
		return ""
	}
}

func sortedKeys(m map[string]*string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
