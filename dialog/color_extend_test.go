package dialog

import (
	"bytes"
	"image/color"
	"log"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/test"
)

// The advanced colour picker logged a warning for each of its fields (#2164).
func TestColorPicker_AdvancedLogsNothing(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, nil)
	var out bytes.Buffer
	log.SetOutput(&out)
	defer log.SetOutput(os.Stderr)
	picker := NewColorPicker("Color", "Pick one", func(color.Color) {}, w)
	picker.SetAdvanced(true)
	picker.Show()
	test.Frame(w.Canvas())
	assert.Empty(t, out.String())
}
