//go:build linux && !android && cgo

package webview

// The composited host: a real widget whose content is the CEF-rendered page.
//
// Frames arrive as BGRA pixel buffers (cefEngine.Paint) and are pushed
// through canvas.Raster's streaming path — the exact pipeline hack/cefprobe
// proved end to end. Because the content is composited like any other widget,
// the hole punch's whole limitation list dissolves: overlays and dialogs draw
// above it, Canvas.Capture sees it, and RepaintBoundary, clipping, group
// opacity and DirectionScope all apply. The price is that bellui forwards
// input and owns focus, which is most of this file.
//
// # Coordinates
//
// CEF's OSR contract is: GetViewRect and input events are in device-
// independent points, paint buffers are in pixels (points × the device scale
// factor reported through GetScreenInfo). bellui's widget coordinates are
// points and its canvas scale is the device scale, so positions cross
// unconverted and only the raster's pixel size involves the scale.
//
// # Two things naive OSR integrations miss
//
//   - Popups. A <select> dropdown renders as a second surface (PET_POPUP)
//     with its own show/rect callbacks, and must be composited over the view
//     or dropdowns are invisible. Done in composite below.
//   - HiDPI. The device scale factor must reach CEF or content rasterises at
//     1x and is scaled up blurrily. screenScale reports the canvas scale,
//     re-captured on every layout — a monitor change re-lays-out the window,
//     so the value cannot go stale.
//
// # Focus and the Tab ring
//
// Unlike widget.NativeViewHost — deliberately not a Tab stop, because the OS
// owns the keyboard once a platform view has it (WCAG 2.1.2) — this host is
// event.Focusable AND event.Tabbable (#126): while the page is focused, plain
// Tab / Shift+Tab traverse the page's own tab order (widget.Entry's multiline
// capture, applied to a browser), and Ctrl+Tab / Ctrl+Shift+Tab are the
// documented exit back to bellui's focus ring. bellui still sees every key,
// so there is no WCAG 2.1.2 trap — the exit is a documented method, exactly
// the pattern the guideline allows. An inert host (no engine) declines Tab
// capture and stays an ordinary stop.
//
// IME composition (#121): the host is event.Composable, so the driver routes
// the OS preedit here — Compose feeds Blink's inline composition
// (ImeSetComposition), the desktop driver's committed text arrives through
// TypedRune (which completes any active composition via ImeCommitText — also
// the transport for astral-plane runes), and the candidate window is anchored
// through event.PreeditPositioner from CEF's composition-range reports.

import (
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
	"github.com/belluikit/gocef"
)

type offscreenHost struct {
	widget.BaseWidget

	view   *WebView
	raster *canvas.Raster
	min    geo.Size

	attached bool

	// The view surface (base) is kept as a stable copy so the popup can be
	// re-composited over it without a fresh view frame. display is a two-slot
	// ring: SetPixels hands a buffer to the raster, whose painter may read it
	// under its own lock until the next SetPixels — so the next frame is
	// always built in the other slot, never in place.
	base         []byte
	baseW, baseH int
	display      [2][]byte
	displayIdx   int

	popup                  []byte
	popupW, popupH         int
	popupX, popupY         int // points, scaled at blit time
	popupShown             bool
	lastViewW, lastViewH   int     // points, what ViewSize answers
	scale                  float32 // canvas scale, captured at layout
	focused                bool
	composing              bool          // an IME preedit is active in the page
	imeCaret               geo.Rectangle // caret rect from the composition-range report, content points
	hovered                bool
	cursor                 desktop.StandardCursor
	buttonMask             uint32 // pressed buttons, as CEF event flags
	lastPos                geo.Position
	lastClickAt            time.Time
	lastClickX, lastClickY int
	lastClickButton        gocef.MouseButton
	clickCount             int
}

func newOffscreenHost(w *WebView) *offscreenHost {
	h := &offscreenHost{view: w, scale: 1}
	h.raster = canvas.NewRaster(nil)
	h.raster.SetStreaming(true)
	h.raster.SetScaleMode(canvas.ImageScaleFastest)
	w.eng.host = h
	h.ExtendBaseWidget(h)
	return h
}

func (h *offscreenHost) CreateRenderer() core.WidgetRenderer {
	h.ExtendBaseWidget(h)
	return &offscreenHostRenderer{host: h}
}

func (h *offscreenHost) MinSize() geo.Size {
	return h.min
}

func (h *offscreenHost) HeightForWidth(float32) float32 {
	return h.MinSize().Height
}

// Hide stops CEF compositing along with the widget.
func (h *offscreenHost) Hide() {
	h.BaseWidget.Hide()
	h.view.SetVisible(false)
}

// Show resumes compositing and asks for a full repaint, since CEF dropped
// its dirty state while hidden.
func (h *offscreenHost) Show() {
	h.BaseWidget.Show()
	h.view.SetVisible(true)
	if b := h.view.eng.browser; b != nil {
		b.Invalidate()
	}
}

// viewSize is what CEF's GetViewRect reads: the widget size in points.
func (h *offscreenHost) viewSize() (int, int) {
	return h.lastViewW, h.lastViewH
}

func (h *offscreenHost) screenScale() float32 {
	if h.scale <= 0 {
		return 1
	}
	return h.scale
}

// focusSelf drives the programmatic way into the page: canvas focus on this
// host, which FocusGained then forwards to Blink.
func (h *offscreenHost) focusSelf() bool {
	c := h.canvas()
	if c == nil || h.view.inputOff {
		return false
	}
	c.Focus(h)
	return h.focused
}

func (h *offscreenHost) unfocusSelf() {
	c := h.canvas()
	if c == nil || !h.focused {
		return
	}
	c.Unfocus()
}

func (h *offscreenHost) canvas() core.Canvas {
	app := bellui.CurrentApp()
	if app == nil || app.Driver() == nil {
		return nil
	}
	return app.Driver().CanvasForObject(h)
}

// ---------------------------------------------------------------------------
// Renderer. Layout is where the view learns its size and scale, and where the
// engine is first attached — the first moment the host is actually on a
// canvas, mirroring when a NativeViewHost attaches its platform view.

type offscreenHostRenderer struct {
	host *offscreenHost
}

func (r *offscreenHostRenderer) Objects() []core.CanvasObject {
	return []core.CanvasObject{r.host.raster}
}

func (r *offscreenHostRenderer) Layout(size geo.Size) {
	h := r.host
	h.raster.Resize(size)

	scaleChanged := false
	if c := h.canvas(); c != nil {
		if s := c.Scale(); s != h.scale {
			// The scale changed after creation — a monitor move, or a
			// settings change. CEF has to be told, or content keeps
			// rasterising at the old density. Chromium honours the answer
			// because the runtime pins the CEF process to ozone-x11 (#139,
			// cefOzonePlatformSwitches); on the pure-Wayland fallback the
			// page scale stays capped at the compositor's own output scale.
			h.scale = s
			scaleChanged = true
		}
	}

	w, hh := int(size.Width), int(size.Height)
	if w != h.lastViewW || hh != h.lastViewH || scaleChanged {
		h.lastViewW, h.lastViewH = w, hh
		if b := h.view.eng.browser; b != nil {
			// CEF re-reads the size through ViewSize — and the screen info
			// through GetScreenInfo; WasResized re-queries both, which is why
			// a pure scale change also routes through here. The fields above
			// must change before this call — that ordering is the contract.
			b.Resize(w, hh)
		}
	}

	h.attachOnce()
}

// attachOnce creates the engine the first time the host is laid out. The
// backend needs no native window handle — the browser is offscreen — so nil
// is passed through the portable Attach, which also loads the initial URL. A
// failure (typically ErrRuntimeMissing) leaves the host inert: it occupies
// its space and draws nothing, the same degradation as every other platform.
func (h *offscreenHost) attachOnce() {
	if h.attached {
		return
	}
	h.attached = true
	if err := h.view.Attach(nil); err != nil {
		bellui.LogError("webview: failed to attach the CEF backend", err)
	}
}

func (r *offscreenHostRenderer) MinSize() geo.Size {
	return r.host.min
}

func (r *offscreenHostRenderer) Refresh() {
	r.host.raster.Refresh()
}

func (r *offscreenHostRenderer) Destroy() {
	r.host.view.Destroy()
	r.host.attached = false
}

// ---------------------------------------------------------------------------
// Frames.

// enginePaint receives one CEF frame — BGRA, pixel-sized, valid only for the
// duration of the call — and publishes the composited result.
func (h *offscreenHost) enginePaint(buf []byte, w, hh int, popup bool) {
	if popup {
		n := w * hh * 4
		if cap(h.popup) < n {
			h.popup = make([]byte, n)
		}
		h.popup = h.popup[:n]
		copy(h.popup, buf)
		swizzleBGRA(h.popup)
		h.popupW, h.popupH = w, hh
	} else {
		n := w * hh * 4
		if cap(h.base) < n {
			h.base = make([]byte, n)
		}
		h.base = h.base[:n]
		copy(h.base, buf)
		swizzleBGRA(h.base)
		h.baseW, h.baseH = w, hh
	}
	h.composite()
}

func (h *offscreenHost) enginePopupShow(show bool) {
	h.popupShown = show
	if !show {
		h.popup = h.popup[:0]
		h.popupW, h.popupH = 0, 0
		h.composite()
	}
}

func (h *offscreenHost) enginePopupRect(x, y, w, hh int) {
	h.popupX, h.popupY = x, y
	_ = w // the popup's own paint carries its pixel size; the rect places it
	_ = hh
}

// composite publishes base with the popup blitted over it, into the display
// slot the raster is not currently holding.
func (h *offscreenHost) composite() {
	if h.baseW == 0 || h.baseH == 0 {
		return
	}
	n := h.baseW * h.baseH * 4
	out := h.display[h.displayIdx]
	if cap(out) < n {
		out = make([]byte, n)
	}
	out = out[:n]
	h.display[h.displayIdx] = out
	h.displayIdx = 1 - h.displayIdx

	copy(out, h.base)

	if h.popupShown && h.popupW > 0 {
		// The popup rect is in points; the buffers are pixels.
		px := int(float32(h.popupX) * h.screenScale())
		py := int(float32(h.popupY) * h.screenScale())
		blit(out, h.baseW, h.baseH, h.popup, h.popupW, h.popupH, px, py)
	}

	h.raster.SetPixels(out, h.baseW, h.baseH)
}

// blit copies src over dst at (x, y), clipped to dst. Both are RGBA rows.
func blit(dst []byte, dw, dh int, src []byte, sw, sh, x, y int) {
	for row := 0; row < sh; row++ {
		dy := y + row
		if dy < 0 || dy >= dh {
			continue
		}
		sx, dx := 0, x
		if dx < 0 {
			sx = -dx
			dx = 0
		}
		width := sw - sx
		if over := dx + width - dw; over > 0 {
			width -= over
		}
		if width <= 0 {
			continue
		}
		copy(dst[(dy*dw+dx)*4:(dy*dw+dx+width)*4], src[(row*sw+sx)*4:(row*sw+sx+width)*4])
	}
}

// swizzleBGRA converts CEF's BGRA to the premultiplied RGBA the raster wants,
// in place. ~1.9 ms at 1080p including the copy (hack/cefprobe); moving it
// into the painter's shader is part of the dirty-rect follow-up.
func swizzleBGRA(pix []byte) {
	for i := 0; i+3 < len(pix); i += 4 {
		pix[i], pix[i+2] = pix[i+2], pix[i]
	}
}

// ---------------------------------------------------------------------------
// Cursor.

func (h *offscreenHost) engineCursorChange(cursor int) {
	h.cursor = cefCursorToStandard(cursor)
}

func (h *offscreenHost) Cursor() desktop.Cursor {
	if h.view.inputOff {
		return desktop.DefaultCursor
	}
	return h.cursor
}

// cefCursorToStandard maps cef_cursor_type_t onto bellui's standard cursors.
// Anything without an equivalent falls back to the default arrow.
func cefCursorToStandard(t int) desktop.StandardCursor {
	switch t {
	case 1: // CT_CROSS
		return desktop.CrosshairCursor
	case 2: // CT_HAND
		return desktop.PointerCursor
	case 3: // CT_IBEAM
		return desktop.TextCursor
	case 6, 13, 15: // CT_EASTRESIZE, CT_WESTRESIZE, CT_EASTWESTRESIZE
		return desktop.HResizeCursor
	case 7, 10, 14: // CT_NORTHRESIZE, CT_SOUTHRESIZE, CT_NORTHSOUTHRESIZE
		return desktop.VResizeCursor
	case 37: // CT_NONE
		return desktop.HiddenCursor
	case 41: // CT_GRAB
		return desktop.GrabCursor
	case 42: // CT_GRABBING
		return desktop.GrabbingCursor
	}
	return desktop.DefaultCursor
}

// ---------------------------------------------------------------------------
// Pointer input. Positions are already in points, which is what CEF wants.

// input is the browser the user's input goes to: none while the host is
// disabled (#1279), or before there is an engine. The drivers drop most input
// inside a disabled widget themselves; the wheel they don't, and a disabled
// page swallows it, as a disabled List does (#1251).
func (h *offscreenHost) input() *gocef.Browser {
	if h.view.inputOff {
		return nil
	}
	return h.view.eng.browser
}

// releaseInput ends the input under way when the host is disabled: the page
// must not be left with a button held down or the pointer hovering. The focus
// was given up before.
func (h *offscreenHost) releaseInput() {
	b := h.view.eng.browser
	if b == nil {
		return
	}
	x, y := int(h.lastPos.X), int(h.lastPos.Y)
	for _, btn := range []gocef.MouseButton{gocef.MouseLeft, gocef.MouseMiddle, gocef.MouseRight} {
		if flag := cefButtonFlag(btn); h.buttonMask&flag != 0 {
			h.buttonMask &^= flag
			b.SendMouseClick(x, y, h.eventFlags(0), btn, true, h.clickCount)
		}
	}
	if h.hovered {
		h.hovered = false
		b.SendMouseMove(x, y, h.eventFlags(0), true)
	}
}

func (h *offscreenHost) MouseDown(ev *desktop.MouseEvent) {
	b := h.input()
	if b == nil {
		return
	}
	// No driver focuses a widget at a click, so the host asks, as Entry does;
	// without it a clicked page never got a key.
	h.focusSelf()
	btn := cefMouseButton(ev.Button)
	x, y := int(ev.Position.X), int(ev.Position.Y)
	h.buttonMask |= cefButtonFlag(btn)
	b.SendMouseClick(x, y, h.eventFlags(ev.Modifier), btn, false, h.countClick(btn, x, y))
}

func (h *offscreenHost) MouseUp(ev *desktop.MouseEvent) {
	b := h.input()
	if b == nil {
		return
	}
	btn := cefMouseButton(ev.Button)
	x, y := int(ev.Position.X), int(ev.Position.Y)
	b.SendMouseClick(x, y, h.eventFlags(ev.Modifier), btn, true, h.clickCount)
	h.buttonMask &^= cefButtonFlag(btn)
}

// countClick maintains CEF's click_count, which is how a page distinguishes
// word (2) and line (3) selection. bellui's own double-tap window is the
// authority on what counts as the same click.
func (h *offscreenHost) countClick(btn gocef.MouseButton, x, y int) int {
	const slop = 5 // points, matching typical toolkit double-click slop
	now := time.Now()
	same := btn == h.lastClickButton &&
		now.Sub(h.lastClickAt) <= bellui.DoubleTapDelay() &&
		abs(x-h.lastClickX) <= slop && abs(y-h.lastClickY) <= slop
	if same && h.clickCount < 3 {
		h.clickCount++
	} else {
		h.clickCount = 1
	}
	h.lastClickAt, h.lastClickX, h.lastClickY, h.lastClickButton = now, x, y, btn
	return h.clickCount
}

func (h *offscreenHost) HoverIn(ev *event.HoverEvent) {
	h.hovered = true
	h.sendMove(ev.Position, false)
}

func (h *offscreenHost) HoverMoved(ev *event.HoverEvent) {
	h.sendMove(ev.Position, false)
}

// HoverOut tells the page the pointer left, which is what lets it clear its
// hover state.
func (h *offscreenHost) HoverOut() {
	h.hovered = false
	h.sendMove(h.lastPos, true)
}

// Dragged keeps moves flowing while a button is held — the driver routes
// pressed-pointer movement here rather than to Hoverable, and text selection
// in the page depends on it.
func (h *offscreenHost) Dragged(ev *event.DragEvent) {
	h.sendMove(ev.Position, false)
}

func (h *offscreenHost) DragEnd() {}

func (h *offscreenHost) sendMove(pos geo.Position, leave bool) {
	b := h.input()
	if b == nil {
		return
	}
	h.lastPos = pos
	b.SendMouseMove(int(pos.X), int(pos.Y), h.eventFlags(0), leave)
}

func (h *offscreenHost) Scrolled(ev *event.ScrollEvent) {
	b := h.input()
	if b == nil {
		return
	}
	b.SendMouseWheel(int(ev.Position.X), int(ev.Position.Y),
		h.eventFlags(0), int(ev.Scrolled.DX), int(ev.Scrolled.DY))
}

func cefMouseButton(b desktop.MouseButton) gocef.MouseButton {
	switch b {
	case desktop.MouseButtonSecondary:
		return gocef.MouseRight
	case desktop.MouseButtonTertiary:
		return gocef.MouseMiddle
	}
	return gocef.MouseLeft
}

// CEF event flags (cef_event_flags_t) — the modifier vocabulary every
// send_*_event call speaks.
const (
	cefFlagShift       = 1 << 1
	cefFlagControl     = 1 << 2
	cefFlagAlt         = 1 << 3
	cefFlagLeftMouse   = 1 << 4
	cefFlagMiddleMouse = 1 << 5
	cefFlagRightMouse  = 1 << 6
	cefFlagCommand     = 1 << 7
)

func cefButtonFlag(b gocef.MouseButton) uint32 {
	switch b {
	case gocef.MouseRight:
		return cefFlagRightMouse
	case gocef.MouseMiddle:
		return cefFlagMiddleMouse
	}
	return cefFlagLeftMouse
}

// eventFlags merges the keyboard modifiers of an event with the pointer
// buttons this host knows to be down.
func (h *offscreenHost) eventFlags(mod event.KeyModifier) uint32 {
	flags := h.buttonMask
	if mod&event.KeyModifierShift != 0 {
		flags |= cefFlagShift
	}
	if mod&event.KeyModifierControl != 0 {
		flags |= cefFlagControl
	}
	if mod&event.KeyModifierAlt != 0 {
		flags |= cefFlagAlt
	}
	if mod&event.KeyModifierSuper != 0 {
		flags |= cefFlagCommand
	}
	return flags
}

// ---------------------------------------------------------------------------
// Keyboard input.

func (h *offscreenHost) FocusGained() {
	h.focused = true
	if b := h.input(); b != nil {
		b.SetFocus(true)
	}
}

func (h *offscreenHost) FocusLost() {
	if h.composing {
		// Mirror Entry's cancel-on-focus-out: the OS IME resets its own state
		// on the window side (ResetPreeditText), and a preedit left dangling
		// in the page would resurrect on the next keystroke.
		h.ComposeCancel()
	}
	h.focused = false
	if b := h.view.eng.browser; b != nil {
		b.SetFocus(false)
	}
}

// TypedRune carries the text; KeyDown/KeyUp carry the key. Chromium expects
// exactly that split — a raw key down with the key code, then a char event
// with the rune — and sending only one of them is the classic reason a page
// sees modifiers but no text, or text that no keydown handler saw.
func (h *offscreenHost) TypedRune(r rune) {
	b := h.input()
	if b == nil {
		return
	}
	if h.composing || r > 0xFFFF {
		// Two cases share one route (#121). While a composition is active, the
		// desktop driver delivers the committed text as ordinary chars
		// (window_desktop.go's design) — ImeCommitText completes the
		// composition by replacing its contents, and plain-inserts when the
		// IME already ended it, so the rule is order-independent against
		// GLFW's commit-vs-preedit-clear sequencing. And an astral-plane rune
		// cannot cross as a single UTF-16 key event at all; committing it is
		// the correct transport, which also retires the old drop-it fallback.
		b.ImeCommitText(string(r))
		h.composing = false
		return
	}
	b.SendKey(gocef.KeyChar, h.eventFlags(0), int(r), int(r), uint16(r), uint16(r), false)
}

// Compose forwards an in-progress IME preedit into the page (event.Composable):
// Blink shows it inline in the focused editable, underlined, exactly as a
// native browser would. CursorPos arrives in runes and CEF speaks UTF-16, so
// the caret converts; nil underlines let gocef draw the standard solid one.
func (h *offscreenHost) Compose(ev *event.PreeditEvent) {
	b := h.input()
	if b == nil {
		return
	}
	if ev.Text == "" {
		// The desktop driver routes empty preedits to ComposeCancel, but the
		// interface allows this form of "clear" too.
		h.ComposeCancel()
		return
	}
	b.ImeSetComposition(ev.Text, utf16Units(ev.Text, ev.CursorPos), nil)
	h.composing = true
}

// ComposeCommit finalizes a composition with the given text. The desktop
// driver never calls it (committed text arrives via TypedRune there); the
// wasm and mobile drivers do, and the interface requires it.
func (h *offscreenHost) ComposeCommit(s string) {
	b := h.input()
	if b == nil {
		return
	}
	b.ImeCommitText(s)
	h.composing = false
}

// ComposeCancel discards the in-progress composition without applying it.
// Safe to call when Blink already ended the composition itself.
func (h *offscreenHost) ComposeCancel() {
	b := h.view.eng.browser
	if b == nil {
		return
	}
	b.ImeCancelComposition()
	h.composing = false
	h.imeCaret = geo.Rectangle{}
}

// PreeditCursorRectangle reports the composition caret in the host's own
// content coordinates (event.PreeditPositioner) — where the OS positions the
// candidate window. Zero until the first composition-range report arrives
// from CEF, which the interface documents as "unknown"; that first-keystroke
// lag matches widget.Entry's behaviour.
func (h *offscreenHost) PreeditCursorRectangle() geo.Rectangle {
	return h.imeCaret
}

// engineImeCompositionRange stores the caret rect from CEF's composition-range
// report: the last character's bound marks the caret's edge. CEF documents
// the bounds in view coordinates — the DIP space input already crosses in, so
// they are bellui points as-is (probe-asserted in [ime]).
func (h *offscreenHost) engineImeCompositionRange(_ gocef.Range, bounds []gocef.Rect) {
	if len(bounds) == 0 {
		return
	}
	last := bounds[len(bounds)-1]
	h.imeCaret = geo.NewRectangle(
		float32(last.X+last.Width), float32(last.Y), 1, float32(last.Height),
	)
}

// utf16Units converts a rune index into text to a UTF-16 code-unit index —
// cef_range_t's unit. Indexes past the end clamp to the full length.
func utf16Units(text string, runeIdx int) int {
	units, i := 0, 0
	for _, r := range text {
		if i >= runeIdx {
			break
		}
		i++
		units++
		if r > 0xFFFF {
			units++ // surrogate pair
		}
	}
	return units
}

// AcceptsTab keeps plain Tab / Shift+Tab on the page (event.Tabbable): the
// driver then delivers Tab here instead of moving canvas focus, which is what
// makes the page's own tab order keyboard-reachable (#126). The documented
// exit is Ctrl+Tab / Ctrl+Shift+Tab (see KeyDown) — the standard
// embedded-browser answer, and what keeps WCAG 2.1.2 satisfied. An inert host
// (no engine, e.g. missing CEF payload) stays an ordinary Tab stop; capturing
// Tab with nothing to give it to would be a mini keyboard trap.
func (h *offscreenHost) AcceptsTab() bool {
	return h.input() != nil
}

// HandlesEscape claims Escape for the page (event.EscapeHandler) while one is
// live: a page uses it for states bellui can't see, such as an in-page modal
// or editor. So an Escape typed into the page never arms the Escape-then-Tab
// way out (#423), which would take the next Tab from the page after it had
// already been sent that Tab's key-down. Ctrl+Tab stays the exit. It also
// means Escape doesn't close a dialog around a focused web view. An inert host
// has no page to own the key, so there Escape keeps its default meaning.
func (h *offscreenHost) HandlesEscape() bool {
	return h.input() != nil
}

// TypedKey forwards Tab as the char event Chromium needs for in-page focus
// traversal — the RawDown/Up pair alone (from KeyDown/KeyUp) moves nothing.
// Shift arrives in the modifier flags and makes Blink traverse backwards.
// Every other key stays ignored here: KeyDown/KeyUp carry the key state,
// TypedRune the text. (Ctrl+Tab never reaches TypedKey: KeyDown moves focus
// on it, and the driver treats a Tab press whose KeyDown moved focus as
// handled.)
func (h *offscreenHost) TypedKey(ev *event.KeyEvent) {
	if ev.Name != event.KeyTab {
		return
	}
	b := h.input()
	if b == nil {
		return
	}
	b.SendKey(gocef.KeyChar, h.eventFlags(ev.Modifier), 0x09, ev.Physical.ScanCode, 0x09, 0x09, false)
}

// tabEscape reports whether ev is the documented way out of the page's tab
// order: Ctrl+Tab (forward) / Ctrl+Shift+Tab (backward).
func tabEscape(ev *event.KeyEvent) bool {
	return ev.Name == event.KeyTab && ev.Modifier&event.KeyModifierControl != 0
}

func (h *offscreenHost) KeyDown(ev *event.KeyEvent) {
	if tabEscape(ev) {
		// Move bellui focus and swallow the key — the page must not see half
		// an escape. The glfw driver sees that focus moved during KeyDown and
		// treats the press as handled: it does not move focus again (it makes
		// the same Ctrl+Tab escape itself for any widget that keeps Tab), and
		// runs no shortcut and no TypedKey, so the newly focused widget
		// receives nothing. That holds for an inert host too.
		if c := h.canvas(); c != nil {
			if ev.Modifier&event.KeyModifierShift != 0 {
				c.FocusPrevious()
			} else {
				c.FocusNext()
			}
		}
		return
	}
	h.sendKey(ev, gocef.KeyRawDown)
}

func (h *offscreenHost) KeyUp(ev *event.KeyEvent) {
	// The escape's release half is swallowed too: in a window where the host
	// is the only focusable, FocusNext wraps straight back to it and the
	// release would otherwise leak an orphan key-up into the page.
	if tabEscape(ev) {
		return
	}
	h.sendKey(ev, gocef.KeyUp)
}

func (h *offscreenHost) sendKey(ev *event.KeyEvent, t gocef.KeyEventType) {
	b := h.input()
	if b == nil {
		return
	}
	vk, ok := windowsKeyCode(ev.Name)
	if !ok {
		return
	}
	b.SendKey(t, h.eventFlags(ev.Modifier), vk, ev.Physical.ScanCode, 0, 0, false)
}

// vkCodes maps bellui's portable key names to the Windows virtual-key codes
// CEF's key events speak natively on every platform. Letters, digits and
// F-keys are derived in windowsKeyCode rather than listed.
var vkCodes = map[event.KeyName]int{
	event.KeyBackspace: 0x08, event.KeyTab: 0x09,
	event.KeyReturn: 0x0D, event.KeyEnter: 0x0D, event.KeyEscape: 0x1B,
	event.KeySpace: 0x20, event.KeyPageUp: 0x21, event.KeyPageDown: 0x22,
	event.KeyEnd: 0x23, event.KeyHome: 0x24,
	event.KeyLeft: 0x25, event.KeyUp: 0x26, event.KeyRight: 0x27, event.KeyDown: 0x28,
	event.KeyInsert: 0x2D, event.KeyDelete: 0x2E,
	desktop.KeyShiftLeft: 0x10, desktop.KeyShiftRight: 0x10,
	desktop.KeyControlLeft: 0x11, desktop.KeyControlRight: 0x11,
	desktop.KeyAltLeft: 0x12, desktop.KeyAltRight: 0x12,
	desktop.KeySuperLeft: 0x5B, desktop.KeySuperRight: 0x5B,
	desktop.KeyCapsLock: 0x14, desktop.KeyMenu: 0x5D, desktop.KeyPrintScreen: 0x2C,
	event.KeySemicolon: 0xBA, event.KeyEqual: 0xBB, event.KeyComma: 0xBC,
	event.KeyMinus: 0xBD, event.KeyPeriod: 0xBE, event.KeySlash: 0xBF,
	event.KeyBackTick: 0xC0, event.KeyLeftBracket: 0xDB, event.KeyBackslash: 0xDC,
	event.KeyRightBracket: 0xDD, event.KeyApostrophe: 0xDE,
}

// windowsKeyCode resolves one key name. Keys with no mapping are not
// forwarded — TypedRune still carries their text.
func windowsKeyCode(name event.KeyName) (int, bool) {
	if vk, ok := vkCodes[name]; ok {
		return vk, true
	}
	s := string(name)
	if len(s) == 1 {
		if c := s[0]; (c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') {
			return int(c), true
		}
		return 0, false
	}
	if len(s) >= 2 && len(s) <= 3 && s[0] == 'F' { // F1..F12
		n := 0
		for _, r := range s[1:] {
			if r < '0' || r > '9' {
				return 0, false
			}
			n = n*10 + int(r-'0')
		}
		if n >= 1 && n <= 12 {
			return 0x70 + n - 1, true
		}
	}
	return 0, false
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// The interfaces the host answers input through; a missing one here is a
// silently dead input path, so they are asserted.
var (
	_ core.Widget             = (*offscreenHost)(nil)
	_ desktop.Mouseable       = (*offscreenHost)(nil)
	_ desktop.Keyable         = (*offscreenHost)(nil)
	_ desktop.Cursorable      = (*offscreenHost)(nil)
	_ event.Focusable         = (*offscreenHost)(nil)
	_ event.Tabbable          = (*offscreenHost)(nil)
	_ event.Composable        = (*offscreenHost)(nil)
	_ event.PreeditPositioner = (*offscreenHost)(nil)
	_ event.Hoverable         = (*offscreenHost)(nil)
	_ event.Scrollable        = (*offscreenHost)(nil)
	_ event.Draggable         = (*offscreenHost)(nil)
)
