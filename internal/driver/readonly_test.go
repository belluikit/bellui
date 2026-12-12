package driver

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/event"
)

type statefulFocusable struct {
	event.Focusable
	state core.AccessibleState
}

func (s *statefulFocusable) AccessibleState() core.AccessibleState { return s.state }

func TestIsReadOnly(t *testing.T) {
	assert.False(t, IsReadOnly(nil))
	assert.False(t, IsReadOnly(plainFocusable{}), "an object that reports no state")
	assert.False(t, IsReadOnly(&statefulFocusable{state: core.StateDisabled}))
	assert.True(t, IsReadOnly(&statefulFocusable{state: core.StateFocused | core.StateReadOnly}))
}
