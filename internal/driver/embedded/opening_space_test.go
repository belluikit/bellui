package embedded_test

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/driver/embedded"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	intNoos "github.com/belluikit/bellui/v2/internal/driver/embedded"
	"github.com/belluikit/bellui/v2/widget"
)

// A Space that opens a field is not typed into it (#1924), whether or not the
// host sends key releases.
func TestNoOSDriver_SpaceThatMovesTheFocus(t *testing.T) {
	down := &embedded.KeyEvent{Name: event.KeySpace}
	up := &embedded.KeyEvent{Name: event.KeySpace, Direction: embedded.KeyReleased}
	char := &embedded.CharacterEvent{Rune: ' '}
	for name, tt := range map[string]struct {
		events []embedded.Event
		want   string
	}{
		"the press":                  {[]embedded.Event{down, char}, ""},
		"a second press":             {[]embedded.Event{down, char, up, down, char}, " "},
		"a second one, no releases":  {[]embedded.Event{down, char, down, char}, " "},
		"a character after it alone": {[]embedded.Event{down, char, up, char}, " "},
	} {
		t.Run(name, func(t *testing.T) {
			queue := make(chan embedded.Event, len(tt.events))
			size := func() geo.Size { return geo.NewSquareSize(100) }
			d := intNoos.NewNoOSDriver(func(image.Image) {}, func(f func()) { f() }, queue, size)
			w := d.CreateWindow("Test")
			entry := widget.NewEntry()
			button := widget.NewButton("open", func() { w.Canvas().Focus(entry) })
			w.SetContent(container.NewVBox(button, entry))
			w.Canvas().Focus(button)
			for _, e := range tt.events {
				queue <- e
			}
			close(queue)
			d.Run()
			assert.Equal(t, event.Focusable(entry), w.Canvas().Focused())
			assert.Equal(t, tt.want, entry.Text())
		})
	}
}
