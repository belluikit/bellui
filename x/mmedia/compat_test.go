package mmedia

import (
	"reflect"
	"testing"

	"github.com/belluikit/bellui/event"
	"github.com/belluikit/bellui/test"
)

// AudioPlayer and TransportControls embed widget.BaseWidget directly, as
// they did in v1.6.0. #1278 had them embed widget.DisableableWidget, which
// put BaseWidget a level down: AudioPlayer{BaseWidget: …} then no longer
// compiles below go1.27, and x/mmedia is a v1 module. gorelease caught it
// before v1.7.0.
func TestDisableableKeepBaseWidget(t *testing.T) {
	for _, typ := range []reflect.Type{reflect.TypeFor[AudioPlayer](), reflect.TypeFor[TransportControls]()} {
		f, ok := typ.FieldByName("BaseWidget")
		if !ok || len(f.Index) != 1 || !f.Anonymous {
			t.Errorf("%s: BaseWidget is not an embedded field at the top level (index %v)", typ.Name(), f.Index)
		}
	}
}

// Disable drops a focus held by one of the controls. Neither type takes the
// focus itself; each part that can is disabled, and a disabled widget gives
// its focus up (#1221).
func TestTransportControlsDisableDropsFocus(t *testing.T) {
	tc := NewTransportControls()
	w := test.NewTempWindow(t, tc)
	for _, part := range []event.Focusable{tc.seekBar, tc.playBtn} {
		tc.Enable()
		w.Canvas().Focus(part)
		if w.Canvas().Focused() != part {
			t.Fatalf("%T did not take the focus: the test measures nothing", part)
		}
		tc.Disable()
		if f := w.Canvas().Focused(); f != nil {
			t.Errorf("focus on %T after Disable, want none", f)
		}
	}
}
