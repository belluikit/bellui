package widget_test

import (
	"testing"

	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// A short message looks as it did before wrapping existed (#1106).
func TestSnackbar_ShortRenders(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, container.NewStack())
	w.Resize(geo.NewSize(360, 200))

	s := widget.NewSnackbar("Saved", "", nil)
	s.ShowOn(w.Canvas())
	defer s.Hide()
	test.AssertRendersToImage(t, "snackbar/short.png", w.Canvas())

	s = widget.NewSnackbar("Like not kept", "Retry", func() {})
	s.ShowOn(w.Canvas())
	defer s.Hide()
	test.AssertRendersToImage(t, "snackbar/short_action.png", w.Canvas())
}

// The same long message on a phone-width canvas (#1106).
func TestSnackbar_LongRenders(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, container.NewStack())
	w.Resize(geo.NewSize(360, 200))
	const message = "Like not kept: DaySong can't be reached right now. Check your connection and try again."

	s := widget.NewSnackbar(message, "", nil)
	s.ShowOn(w.Canvas())
	defer s.Hide()
	test.AssertRendersToImage(t, "snackbar/long.png", w.Canvas())

	s = widget.NewSnackbar(message, "Retry", func() {})
	s.ShowOn(w.Canvas())
	defer s.Hide()
	test.AssertRendersToImage(t, "snackbar/long_action.png", w.Canvas())
}
