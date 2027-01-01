package widget

import (
	"fmt"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/same"
	"github.com/belluikit/bellui/v2/internal/tree"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

const (
	badgePillHeightRatio float32 = 0.4 // pill height as a fraction of icon button size
	badgeTextPadH        float32 = 8   // horizontal padding around badge text
)

// Badge is an MD3 notification indicator (dot or count) attached to a widget.
type Badge struct {
	BaseWidget
	count   int
	content core.CanvasObject
}

var _ core.Accessible = (*Badge)(nil)

// AccessibleRole returns [core.RoleBadge].
func (b *Badge) AccessibleRole() core.AccessibleRole { return core.RoleBadge }

// AccessibleLabel returns the badge count as a string, or "new" for dot-only badges.
func (b *Badge) AccessibleLabel() string {
	if b.count > 0 {
		return fmt.Sprintf("%d", b.count)
	}
	return "new"
}

// NewBadge creates a dot badge on the given content.
func NewBadge(content core.CanvasObject) *Badge {
	b := &Badge{content: content}
	b.ExtendBaseWidget(b)
	return b
}

// NewBadgeWithCount creates a numbered badge on the given content.
func NewBadgeWithCount(content core.CanvasObject, count int) *Badge {
	b := &Badge{content: content, count: count}
	b.ExtendBaseWidget(b)
	return b
}

// Count is the number the badge shows, or 0 for a dot.
//
// Since: 2.0
func (b *Badge) Count() int {
	own.Check()
	return b.count
}

// SetCount sets the number the badge shows. 0 shows a dot, and more than 999
// shows "999+".
//
// Since: 2.0
func (b *Badge) SetCount(count int) {
	own.Check()
	if b.count == count {
		return
	}
	b.count = count
	b.stateChanged(tree.Paint)
}

// Content is the object the badge is attached to.
//
// Since: 2.0
func (b *Badge) Content() core.CanvasObject {
	own.Check()
	return b.content
}

// SetContent sets the object the badge is attached to.
//
// Since: 2.0
func (b *Badge) SetContent(content core.CanvasObject) {
	own.Check()
	if same.Value(b.content, content) {
		return
	}
	b.content = content
	b.stateChanged(tree.Layout)
}

func (b *Badge) MinSize() geo.Size {
	b.ExtendBaseWidget(b)
	return b.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (b *Badge) HeightForWidth(width float32) float32 {
	b.ExtendBaseWidget(b)
	return b.BaseWidget.HeightForWidth(width)
}

func (b *Badge) CreateRenderer() core.WidgetRenderer {
	b.ExtendBaseWidget(b)
	dot := &canvas.Circle{}
	pill := canvas.NewRectangle(nil)
	label := canvas.NewText("", nil)
	style := label.TextStyle()
	style.Bold = true
	label.SetTextStyle(style)

	r := &badgeRenderer{dot: dot, pill: pill, label: label, badge: b}
	r.Refresh()
	return r
}

type badgeRenderer struct {
	internalWidget.BaseRenderer
	dot   *canvas.Circle
	pill  *canvas.Rectangle
	label *canvas.Text
	badge *Badge
}

func (r *badgeRenderer) MinSize() geo.Size {
	if r.badge.content != nil {
		return r.badge.content.MinSize()
	}
	return geo.NewSize(0, 0)
}

func (r *badgeRenderer) HeightForWidth(width float32) float32 {
	if r.badge.content != nil {
		return r.badge.content.HeightForWidth(width)
	}
	return 0
}

func (r *badgeRenderer) Layout(size geo.Size) {
	if r.badge.content != nil {
		r.badge.content.Resize(size)
		r.badge.content.Move(geo.NewPos(0, 0))
	}

	th := r.badge.Theme()
	iconBtnSize := th.Size(theme.SizeNameIconButtonSize)
	labelSmall := th.Size(theme.SizeNameLabelSmall)

	// The badge indicator goes at the top-right quadrant of the widget.
	// For a 40x40 IconButton with 24x24 icon centered, the icon's
	// top-right corner is at approximately (32, 8).
	// We want the badge to overlap that corner.

	if r.badge.count > 0 {
		text := fmt.Sprintf("%d", r.badge.count)
		if r.badge.count > 999 {
			text = "999+"
		}
		r.label.SetText(text)
		r.label.SetTextSize(labelSmall)
		r.label.Show()
		r.dot.Hide()

		pillH := iconBtnSize * badgePillHeightRatio
		textSize := measureText(r.badge, text, labelSmall, bellui.TextStyle{Bold: true})
		badgeW := geo.Max(pillH, textSize.Width+badgeTextPadH)
		badgeH := pillH

		// Top-right of widget, shifted left so it overlaps the icon.
		bx := size.Width - badgeW + 4
		by := size.Height*0.15 - badgeH/2
		if by < 0 {
			by = 0
		}

		r.pill.SetCornerRadius(badgeH / 2)
		r.pill.Resize(geo.NewSize(badgeW, badgeH))
		r.pill.Move(geo.NewPos(bx, by))
		r.pill.Show()

		r.label.Move(geo.NewPos(
			bx+(badgeW-textSize.Width)/2,
			by+(badgeH-textSize.Height)/2,
		))
	} else {
		r.label.Hide()
		r.pill.Hide()
		r.dot.Show()
		dotSize := iconBtnSize * 0.2
		// Top-right corner, overlapping the icon area.
		bx := size.Width*0.75 - dotSize/2
		by := size.Height*0.15 - dotSize/2
		if by < 0 {
			by = 0
		}
		r.dot.Resize(geo.NewSize(dotSize, dotSize))
		r.dot.Move(geo.NewPos(bx, by))
	}

	// Under RTL the indicator moves to the leading (top-left) corner; the
	// full-width content maps onto itself. The pill and its centred label
	// reflect together so the count stays centred.
	mirrorIfRTL(r.Objects(), size.Width)
}

func (r *badgeRenderer) Refresh() {
	objects := make([]core.CanvasObject, 0, 4)
	if r.badge.content != nil {
		objects = append(objects, r.badge.content)
	}
	r.SetObjects(append(objects, r.dot, r.pill, r.label))

	th := r.badge.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	errColor := th.Color(theme.ColorNameError, v)
	r.dot.SetFillColor(errColor)
	r.dot.Refresh()

	r.pill.SetFillColor(errColor)
	r.pill.Refresh()

	r.label.SetColor(th.Color(theme.ColorNameForegroundOnError, v))
	r.label.Refresh()

	if r.badge.content != nil {
		r.badge.content.Refresh()
	}

	r.Layout(r.badge.Size())
	canvas.Refresh(r.badge.super())
}
