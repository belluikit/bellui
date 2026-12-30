package editor

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/test"
)

// Placing the caret reports where it was put and nothing between: moving the
// row and then the column would report the old column in the new row first.
func TestSetCursorPos_ReportsOnePlace(t *testing.T) {
	test.NewTempApp(t)
	e := NewEditor()
	e.SetText("a long first line\nab\nanother long line")
	test.NewTempWindow(t, e)
	e.SetCursorPos(0, 12)

	var got [][2]int
	e.SetOnCursorChanged(func(row, col int) { got = append(got, [2]int{row, col}) })
	e.SetCursorPos(1, 1)
	e.SetCursorPos(2, 9)
	assert.Equal(t, [][2]int{{1, 1}, {2, 9}}, got)
}
