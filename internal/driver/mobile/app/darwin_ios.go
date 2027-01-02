// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build darwin && ios

package app

/*
#cgo CFLAGS: -x objective-c -DGL_SILENCE_DEPRECATION
#cgo LDFLAGS: -framework Foundation -framework UIKit -framework CoreGraphics -framework MobileCoreServices -framework GLKit -framework OpenGLES -framework QuartzCore -framework UserNotifications -framework UniformTypeIdentifiers
#include <sys/utsname.h>
#include <stdint.h>
#include <stdbool.h>
#include <pthread.h>
#include <UIKit/UIDevice.h>
#import <GLKit/GLKit.h>

extern struct utsname sysInfo;

void runApp(void);
void makeCurrentContext(GLintptr ctx);
void swapBuffers(GLintptr ctx);
uint64_t threadID();

UIEdgeInsets getDevicePadding();
bool isDark();
void localTimeZone(void **data, int *len, char **abbr, int *offset);
void showKeyboard(int keyboardType);
void hideKeyboard();
void setKeyboardState(char* text, int selStart, int selEnd);
void setSystemBarIcons(bool dark);
void setKeyboardUndoState(int canUndo, int canRedo);
int belluiEditMenuAvailable(void);
void belluiShowEditMenu(int menu, char *labels, double x, double y, double w, double h);
void belluiHideEditMenu(void);

void showFileOpenPicker(char* mimes, char *exts);
void showFileOpenMultiPicker(char* mimes, char *exts);
void showFileSavePicker(char* mimes, char *exts, char *filename);
void closeFileResource(void* urlPtr);
*/
import "C"

import (
	"log"
	"runtime"
	"strings"
	"time"
	"unsafe"

	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/key"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/lifecycle"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/paint"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/scroll"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/size"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/touch"
)

var initThreadID uint64

func init() {
	// Lock the goroutine responsible for initialization to an OS thread.
	// This means the goroutine running main (and calling the run function
	// below) is locked to the OS thread that started the program. This is
	// necessary for the correct delivery of UIKit events to the process.
	//
	// A discussion on this topic:
	// https://groups.google.com/forum/#!msg/golang-nuts/IiWZ2hUuLDA/SNKYYZBelsYJ
	runtime.LockOSThread()
	initThreadID = uint64(C.threadID())

	// Neither drawtick nor drawloop presents anything when it takes a frame:
	// the WebGPU painter or the GLKView does that. The handshake only paces
	// the paint loop, so stop waiting for it when the display link stops, as
	// it does while the screen is locked. Waiting longer parks the main loop
	// and with it every bellui.Do until the device wakes (#910). The bound
	// matches drawloop's own.
	publishWait = 100 * time.Millisecond

	time.Local = deviceLocation()
}

// deviceLocation is the device's time zone. Go's time package leaves
// time.Local at UTC on iOS, since the app sandbox has no zoneinfo for it to
// read, so ask Foundation instead (#944). The zone's own TZif rules keep
// daylight saving right for other dates; if Foundation cannot hand them over,
// fall back to the current offset, as the Android driver does.
func deviceLocation() *time.Location {
	var data unsafe.Pointer
	var n, offset C.int
	var abbr *C.char
	C.localTimeZone(&data, &n, &abbr, &offset)
	defer C.free(unsafe.Pointer(abbr))
	if data != nil {
		tzif := C.GoBytes(data, n)
		C.free(data)
		if loc, err := time.LoadLocationFromTZData("Local", tzif); err == nil {
			return loc
		}
	}
	return time.FixedZone(C.GoString(abbr), int(offset))
}

func main(f func(App)) {
	//if tid := uint64(C.threadID()); tid != initThreadID {
	//	log.Fatalf("app.Run called on thread %d, but app.init ran on %d", tid, initThreadID)
	//}

	go func() {
		f(theApp)
		// TODO(crawshaw): trigger runApp to return
	}()
	C.runApp()
	panic("unexpected return from app.runApp")
}

var (
	pixelsPerPt float32
	// screenScale is [UIScreen mainScreen].nativeScale: physical pixels per
	// point. It is 1, 2 or 3 unless Display Zoom is on (or the screen is
	// downsampled, as on the Plus models), when it is fractional (#1016).
	screenScale float32
)

// ScreenScale is the screen's physical pixels per point, 0 before the screen
// is set up.
func ScreenScale() float32 { return screenScale }

var DisplayMetrics struct {
	WidthPx  int
	HeightPx int
}

func GoBack() {
	// Apple do not permit apps to exit in any way other than user pressing home button / gesture
}

//export setDisplayMetrics
func setDisplayMetrics(width, height int, scale int) {
	DisplayMetrics.WidthPx = width
	DisplayMetrics.HeightPx = height
}

//export setScreen
func setScreen(scale float32) {
	C.uname(&C.sysInfo)
	name := C.GoString(&C.sysInfo.machine[0])

	var v float32

	switch {
	case strings.HasPrefix(name, "iPhone"):
		v = 163
	case strings.HasPrefix(name, "iPad"):
		// TODO: is there a better way to distinguish the iPad Mini?
		switch name {
		case "iPad2,5", "iPad2,6", "iPad2,7", "iPad4,4", "iPad4,5", "iPad4,6", "iPad4,7":
			v = 163 // iPad Mini
		default:
			v = 132
		}
	default:
		v = 163 // names like i386 and x86_64 are the simulator
	}

	if v == 0 {
		log.Printf("unknown machine: %s", name)
		v = 163 // emergency fallback
	}

	pixelsPerPt = v * scale / 72
	screenScale = scale
}

//export updateConfig
func updateConfig(width, height, orientation int32) {
	o := size.OrientationUnknown
	switch orientation {
	case C.UIDeviceOrientationPortrait, C.UIDeviceOrientationPortraitUpsideDown:
		o = size.OrientationPortrait
	case C.UIDeviceOrientationLandscapeLeft, C.UIDeviceOrientationLandscapeRight:
		o = size.OrientationLandscape
		width, height = height, width
	}
	insets := C.getDevicePadding()

	theApp.events.In() <- size.Event{
		WidthPx:       int(width),
		HeightPx:      int(height),
		WidthPt:       float32(width) / pixelsPerPt,
		HeightPt:      float32(height) / pixelsPerPt,
		InsetTopPx:    int(float32(insets.top) * screenScale),
		InsetBottomPx: int(float32(insets.bottom) * screenScale),
		InsetLeftPx:   int(float32(insets.left) * screenScale),
		InsetRightPx:  int(float32(insets.right) * screenScale),
		PixelsPerPt:   pixelsPerPt,
		Orientation:   o,
		DarkMode:      bool(C.isDark()),
	}
	theApp.events.In() <- paint.Event{External: true}
}

// touchIDs maps the UITouch pointers of the touches that are down to the
// small, stable ids the rest of bellui sees.
var touchIDs touchSlots

// touchesBegin is called once per touchesBegan, before the touches that are
// beginning are reported, with the n UITouch pointers at live: every touch
// still down other than those. It cancels the ids of touches whose end UIKit
// never reported (#426).
//
//export touchesBegin
func touchesBegin(live unsafe.Pointer, n C.int) {
	var down []uintptr
	if n > 0 {
		down = unsafe.Slice((*uintptr)(live), int(n))
	}
	lost := touchIDs.begin(down)
	traceBegin(down, lost)
	sendTouchEvents(lost)
}

// sendTouch reports one UITouch. precise is set for a pointer (a mouse or a
// trackpad) or the Pencil, whose position is exact, unlike a finger's (#1532).
// age is how long ago, in seconds, UIKit saw the touch change: the system
// uptime less the touch's timestamp, which counts on that clock (#752).
//
//export sendTouch
func sendTouch(cTouch, cTouchType uintptr, x, y float32, precise uintptr, age float64) {
	if dropTouch(cTouch, touch.Type(cTouchType), x) {
		return
	}
	events := touchIDs.events(cTouch, touch.Type(cTouchType), x, y, precise != 0)
	traceTouch(cTouch, touch.Type(cTouchType), events)
	at := eventTime(time.Now(), time.Duration(age*float64(time.Second)))
	for i := range events {
		events[i].Time = at
	}
	sendTouchEvents(events)
}

//export sendScroll
func sendScroll(x, y, dx, dy float32, touchpad bool, phase int) {
	e := scroll.Event{X: x, Y: y, Touchpad: touchpad, Phase: scroll.Phase(phase)}
	if e.Phase != scroll.PhaseEnded {
		e.DX, e.DY = dx, dy
	}
	if !touchpad && e.DX == 0 && e.DY == 0 {
		return
	}
	theApp.events.In() <- e
}

func sendTouchEvents(events []touch.Event) {
	for _, e := range events {
		theApp.events.In() <- e
	}
}

//export lifecycleDead
func lifecycleDead() { theApp.sendLifecycle(lifecycle.StageDead) }

//export lifecycleAlive
func lifecycleAlive() { theApp.sendLifecycle(lifecycle.StageAlive) }

//export lifecycleVisible
func lifecycleVisible() { theApp.sendLifecycle(lifecycle.StageVisible) }

//export lifecycleFocused
func lifecycleFocused() { theApp.sendLifecycle(lifecycle.StageFocused) }

//export lifecycleMemoryWarning
func lifecycleMemoryWarning() {
	cleanCaches()
}

//export drawloop
func drawloop() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	for workAvailable := theApp.worker.WorkAvailable(); ; {
		select {
		case <-workAvailable:
			theApp.worker.DoWork()
		case <-theApp.publish:
			theApp.publishResult <- PublishResult{}
			return
		case <-time.After(100 * time.Millisecond): // in case the method blocked!!
			return
		}
	}
}

// drawtick is the WebGPU frame-service tick, driven every frame by the manual
// CADisplayLink (render:). It drains any pending GL-worker calls and completes a
// pending Publish handshake, all NON-blocking, so it never stalls the main
// thread. It replaces relying on the GLKView's drawInRect -> drawloop (blocking,
// 100 ms) to service the handshake: drawInRect stops being called when a bare
// UIView<UITextInput> first responder raises the native selection/keyboard UI,
// which deadlocked the paint goroutine in the (vestigial-under-WebGPU) blocking
// gl.Flush inside app.Publish (pre-rebrand tracker #1124/#1125). render: keeps firing regardless, so
// servicing the handshake here keeps the frame barrier alive — and thus its
// pacing — without the GLKView dependency.
//
//export drawtick
func drawtick() {
	// Service at most one pending Publish per tick. Under WebGPU the frame is
	// already presented to the CAMetalLayer by the bellui painter and NO GL work
	// is ever enqueued (app.Publish skips its GLES flush; the mobile/gl context
	// is unused), so this touches no GL — it is a pure Go channel handshake. The
	// paint goroutine parks on the unbuffered `publish` send until a tick
	// receives it, so servicing it here from the always-firing render:
	// CADisplayLink paces the paint loop to the display refresh — the frame
	// barrier the (drawInRect-driven, now-unreliable) drawloop used to provide.
	select {
	case <-theApp.publish:
		theApp.publishResult <- PublishResult{}
	default:
	}
}

//export startloop
func startloop(ctx C.GLintptr) {
	go theApp.loop(ctx)
}

// loop is the primary drawing loop.
//
// After UIKit has captured the initial OS thread for processing UIKit
// events in runApp, it starts loop on another goroutine. It is locked
// to an OS thread for its OpenGL context.
func (a *app) loop(ctx C.GLintptr) {
	runtime.LockOSThread()
	// Under -tags webgpu the view is owned by wgpu via a CAMetalLayer, so the
	// GLES context/present are skipped (and the iOS-Simulator GLES path, which
	// is broken, is avoided); the bellui painter presents instead.
	if !webgpuBackend {
		C.makeCurrentContext(ctx)
	}

	workAvailable := a.worker.WorkAvailable()

	for {
		select {
		case <-workAvailable:
			a.worker.DoWork()
		case <-theApp.publish:
		loop1:
			for {
				select {
				case <-workAvailable:
					a.worker.DoWork()
				default:
					break loop1
				}
			}
			if !webgpuBackend {
				C.swapBuffers(ctx)
			}
			theApp.publishResult <- PublishResult{}
		}
	}
}

func cStringsForFilter(filter *FileFilter) (*C.char, *C.char) {
	mimes := strings.Join(filter.MimeTypes, "|")

	// extensions must have the '.' removed for UTI lookups on iOS
	extList := []string{}
	for _, ext := range filter.Extensions {
		extList = append(extList, ext[1:])
	}
	exts := strings.Join(extList, "|")

	return C.CString(mimes), C.CString(exts)
}

// driverShowVirtualKeyboard requests the driver to show a virtual keyboard for text input
func driverShowVirtualKeyboard(keyboard KeyboardType) {
	C.showKeyboard(C.int(int32(keyboard)))
}

// SetSystemBarIcons has the status bar's icons drawn dark, for a light background, or
// light. iOS picks the home indicator's shade by what is under it.
func SetSystemBarIcons(dark bool) { C.setSystemBarIcons(C.bool(dark)) }

// SetKeyboardState mirrors the focused editor's real text and selection (rune
// offsets) into the iOS input view's document (pre-rebrand tracker #771), so the IME composes marked
// text against real content (fixes CJK composition, pre-rebrand tracker #747) and the field's
// selection round-trips (fixes type-over-selection, pre-rebrand tracker #748). The ObjC side skips
// the write while an IME composition is active (the IME owns the field then, as
// on Android) and converts the rune offsets to UTF-16 positions.
func SetKeyboardState(text string, selStart, selEnd int) {
	ctext := C.CString(text)
	defer C.free(unsafe.Pointer(ctext))
	C.setKeyboardState(ctext, C.int(int32(selStart)), C.int(int32(selEnd)))
}

// SetKeyboardUndoState mirrors the focused editor's undo/redo availability into
// the input view's NSUndoManager (pre-rebrand tracker #1134, the Flutter FlutterUndoManagerPlugin
// model): the native manager holds only proxy actions reflecting this state —
// so the iPad keyboard's undo/redo bar keys, three-finger gestures and
// shake-to-undo light up — and an invoked proxy calls back into bellui
// (keyboardUndoRedo), which owns the actual history.
func SetKeyboardUndoState(canUndo, canRedo bool) {
	cu, cr := 0, 0
	if canUndo {
		cu = 1
	}
	if canRedo {
		cr = 1
	}
	C.setKeyboardUndoState(C.int(int32(cu)), C.int(int32(cr)))
}

// EditMenuAvailable reports whether iOS has the edit menu bellui shows for
// text, UIEditMenuInteraction: iOS 16 and later (#2034).
func EditMenuAvailable() bool { return C.belluiEditMenuAvailable() != 0 }

// ShowEditMenu shows iOS's edit menu with labels, for the rectangle at x, y of
// size w×h in screen pixels. A pick comes back as an EditMenuActionEvent and
// the close as an EditMenuDismissedEvent, both carrying menu.
func ShowEditMenu(menu int, labels []string, x, y, w, h int) {
	clabels := C.CString(strings.Join(labels, "\n"))
	defer C.free(unsafe.Pointer(clabels))
	C.belluiShowEditMenu(C.int(int32(menu)), clabels, C.double(x), C.double(y), C.double(w), C.double(h))
}

// HideEditMenu closes the edit menu if it is up.
func HideEditMenu() { C.belluiHideEditMenu() }

// KeyboardEditorChanged is a no-op on iOS (pre-rebrand tracker #966): BelluiTextInputView keeps no
// per-editor diff state — its whole mirror is reseeded by setKeyboardState —
// and UIKit ends the marked-text session itself when the served text changes out from under
// the view, so there is no cross-push session state to reset the way Android's
// composing flag + echo filters require.
func KeyboardEditorChanged() {}

// KeyboardInputMethod is Android's: iOS hands no hardware key to bellui that its
// keyboard also writes.
func KeyboardInputMethod() string { return "" }

// DeadChar is Android's: iOS composes its own dead keys.
func DeadChar(accent, c rune) rune { return 0 }

// keyboardCommand delivers an editing shortcut or Tab from a hardware keyboard
// (see keyCommands in darwin_ios.m, #1927). r is the key's character.
//
//export keyboardCommand
func keyboardCommand(r, shift, control, command C.int) {
	code := getCodeFromRune(rune(r))
	if r == '\t' {
		code = key.CodeTab
	}
	var mod key.Modifiers
	if shift != 0 {
		mod |= key.ModShift
	}
	if control != 0 {
		mod |= key.ModControl
	}
	if command != 0 {
		mod |= key.ModMeta
	}
	theApp.events.In() <- key.Event{Code: code, Modifiers: mod, Direction: key.DirPress}
	theApp.events.In() <- key.Event{Code: code, Modifiers: mod, Direction: key.DirRelease}
}

// keyboardPress delivers one hardware key, pressed (down != 0) or released, from
// a view that takes keys outside the text system: the key view, which has the
// native focus while no field does, and the input view's key command for
// Escape (#1935). code is the key's USB HID usage, which key.Code numbers
// follow; r is the character it types, or 0.
//
//export keyboardPress
func keyboardPress(code, r, shift, control, alt, command, down C.int) {
	var mod key.Modifiers
	if shift != 0 {
		mod |= key.ModShift
	}
	if control != 0 {
		mod |= key.ModControl
	}
	if alt != 0 {
		mod |= key.ModAlt
	}
	if command != 0 {
		mod |= key.ModMeta
	}
	dir := key.DirRelease
	if down != 0 {
		dir = key.DirPress
	}
	theApp.events.In() <- key.Event{Code: key.Code(code), Rune: rune(r), Modifiers: mod, Direction: dir}
}

// driverHideVirtualKeyboard requests the driver to hide any visible virtual keyboard
func driverHideVirtualKeyboard() {
	C.hideKeyboard()
}

var fileCallback func(string, func())

//export filePickerReturned
func filePickerReturned(str *C.char, urlPtr unsafe.Pointer) {
	if fileCallback == nil {
		// No session to hand it to: still release the URL the delegate
		// retained, or its security scope is stranded.
		C.closeFileResource(urlPtr)
		return
	}

	fileCallback(C.GoString(str), func() {
		C.closeFileResource(urlPtr)
	})
	fileCallback = nil
}

func driverShowFileOpenPicker(callback func(string, func()), filter *FileFilter) {
	fileCallback = callback

	mimeStr, extStr := cStringsForFilter(filter)
	defer C.free(unsafe.Pointer(mimeStr))
	defer C.free(unsafe.Pointer(extStr))

	C.showFileOpenPicker(mimeStr, extStr)
}

// The multi-select picker session (#255). The delegate appends each picked
// URL, then completes; all three exported hooks run sequentially on the UIKit
// main thread, so the accumulation needs no locking. A cancelled picker
// completes with nothing appended, delivering the empty list that signals
// cancellation.
var (
	fileMultiCallback func([]string, []func())
	fileMultiURLs     []string
	fileMultiClosers  []func()
)

//export filePickerMultiAppend
func filePickerMultiAppend(str *C.char, urlPtr unsafe.Pointer) {
	if fileMultiCallback == nil {
		// No session to hand it to: still release the URL the delegate
		// retained, or its security scope is stranded.
		C.closeFileResource(urlPtr)
		return
	}

	fileMultiURLs = append(fileMultiURLs, C.GoString(str))
	fileMultiClosers = append(fileMultiClosers, func() {
		C.closeFileResource(urlPtr)
	})
}

//export filePickerMultiComplete
func filePickerMultiComplete() {
	if fileMultiCallback == nil {
		return
	}

	callback, urls, closers := fileMultiCallback, fileMultiURLs, fileMultiClosers
	fileMultiCallback, fileMultiURLs, fileMultiClosers = nil, nil, nil
	callback(urls, closers)
}

func driverShowFileOpenMultiplePicker(callback func([]string, []func()), filter *FileFilter) {
	fileMultiCallback = callback

	mimeStr, extStr := cStringsForFilter(filter)
	defer C.free(unsafe.Pointer(mimeStr))
	defer C.free(unsafe.Pointer(extStr))

	C.showFileOpenMultiPicker(mimeStr, extStr)
}

func driverShowFileSavePicker(callback func(string, func()), filter *FileFilter, filename string) {
	fileCallback = callback

	mimeStr, extStr := cStringsForFilter(filter)
	defer C.free(unsafe.Pointer(mimeStr))
	defer C.free(unsafe.Pointer(extStr))

	nameStr := C.CString(filename)
	defer C.free(unsafe.Pointer(nameStr))

	C.showFileSavePicker(mimeStr, extStr, nameStr)
}
