package driver

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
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

type keysOnlyFocusable struct {
	event.Focusable
	keysOnly bool
}

func (k *keysOnlyFocusable) NoSoftKeyboard() bool { return k.keysOnly }

func TestKeysOnly(t *testing.T) {
	assert.False(t, KeysOnly(nil))
	assert.False(t, KeysOnly(&statefulFocusable{state: core.StateReadOnly}), "its text can still be read and copied")
	assert.False(t, KeysOnly(&keysOnlyFocusable{}))
	assert.True(t, KeysOnly(&keysOnlyFocusable{keysOnly: true}))
}

func TestNoSoftKeyboard(t *testing.T) {
	assert.False(t, NoSoftKeyboard(nil))
	assert.False(t, NoSoftKeyboard(plainFocusable{}), "an object that may be waiting for text")
	assert.True(t, NoSoftKeyboard(&statefulFocusable{state: core.StateReadOnly}))
	assert.True(t, NoSoftKeyboard(&keysOnlyFocusable{keysOnly: true}))
	assert.False(t, NoSoftKeyboard(&keysOnlyFocusable{}))
}
