package bellui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// loadButton is an app's own widget, built on a Button.
type loadButton struct {
	widget.Button
	loads int
}

func TestWith_KeepsTheTypeOfAWidgetThatEmbedsAnother(t *testing.T) {
	test.NewTempApp(t)
	made := &loadButton{}
	made.ExtendBaseWidget(made)

	got := bellui.With(made, func(b *loadButton) {
		b.SetText("Load")
		b.loads = 2
	})

	assert.Same(t, made, got)
	assert.Equal(t, "Load", got.Text())
	assert.Equal(t, 2, got.loads)
}
