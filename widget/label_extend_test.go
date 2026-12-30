package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/internal/cache"
)

type extendedLabel struct {
	Label
}

func newExtendedLabel(text string) *extendedLabel {
	label := &extendedLabel{}
	label.text = text
	label.ExtendBaseWidget(label)
	return label
}

func TestLabel_Extended_SetText(t *testing.T) {
	label := newExtendedLabel("Start")
	rich := cache.Renderer(label).Objects()[0].(*RichText)
	objs := cache.Renderer(rich).Objects()
	assert.Len(t, objs, 1)
	assert.Equal(t, "Start", objs[0].(*canvas.Text).Text())

	label.SetText("Replace")
	objs = cache.Renderer(rich).Objects()
	assert.Equal(t, "Replace", objs[0].(*canvas.Text).Text())
}
