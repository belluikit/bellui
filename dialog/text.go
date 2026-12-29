package dialog

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

const (
	// absolute max width of text dialogs
	// (prevent them from looking unnaturally large on desktop)
	maxTextDialogAbsoluteWidth float32 = 600

	// max width of text dialogs as a percentage of the current window width
	maxTextDialogWinPcntWidth float32 = .9
)

func newTextDialog(title, message string, icon bellui.Resource, parent bellui.Window) *dialog {
	d := &dialog{
		title:    title,
		icon:     icon,
		parent:   parent,
		content:  newCenterWrappedLabel(message),
		windowed: true,
	}
	d.beforeShowHook = createBeforeShowHook(d, message)

	return d
}

// returns a beforeShowHook that sets the desired width of the dialog to the min of:
// - width needed to show message without wrapping
// - maxTextDialogAbsoluteWidth
// - current window width * maxTextDialogWinPcntWidth
func createBeforeShowHook(d *dialog, message string) func() {
	// Until pre-rebrand issue #4648 is resolved, we need to create a label here
	// rather than just using bellui.MeasureText, because the label's minsize
	// also depends on the internal padding that label adds, which is unknown here
	bodyWidth := measureLabel(message).Width + padWidth
	return func() {
		if d.desiredSize.IsZero() {
			noWrapWidth := bodyWidth + d.frameWidth()
			maxWinWitth := driver.PopUpRoom(d.parent.Canvas()).Size.Width * maxTextDialogWinPcntWidth
			w := geo.Min(geo.Min(noWrapWidth, maxTextDialogAbsoluteWidth), maxWinWitth)
			// No height: the surface takes the one its content needs at the
			// width it gets, which can be more than w (#2161).
			d.desiredSize = geo.NewSize(w, 0)
		}
	}
}

// frameWidth is the width the surface the dialog is shown in takes around its
// body: the window's padding when it opens in a window of its own, otherwise
// what the pop-up adds, its padding or, in the default windowed mode, the
// frame drawn around the body, which is wider. Assuming the padding in the
// windowed mode gave the message 8 less than it needed, so a one-word message
// broke inside the word (#1745).
func (d *dialog) frameWidth() float32 {
	if d.windowHosted && windowHostSupported {
		return theme.Padding() * 2 // as hostSize adds
	}
	return d.win.MinSize().Width - d.body.MinSize().Width
}

func newCenterWrappedLabel(message string) core.CanvasObject {
	l := bellui.With(widget.NewLabel(message), func(l *widget.Label) {
		l.SetAlignment(bellui.TextAlignCenter)
		l.SetWrapping(bellui.TextWrapWord)
	})
	return l
}
