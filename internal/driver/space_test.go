package driver

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
)

func TestOpeningSpace(t *testing.T) {
	var s OpeningSpace
	assert.False(t, s.Drops(' '), "the zero value drops nothing")

	s.Pressed(event.KeySpace, true, false)
	assert.True(t, s.Drops(' '))
	s.Pressed(event.KeySpace, false, true)
	assert.True(t, s.Drops(' '), "held, the key repeats into the new widget")
	s.Pressed(desktop.KeyShiftLeft, false, false)
	assert.True(t, s.Drops(' '), "Option+Space is a space too")
	s.Released(event.KeyA)
	assert.True(t, s.Drops(' '), "another key's release does not end it")
	s.Released(event.KeySpace)
	assert.False(t, s.Drops(' '))

	s.Pressed(event.KeySpace, true, false)
	s.Pressed(event.KeySpace, false, false)
	assert.False(t, s.Drops(' '), "a second press is a new one, with or without a release between")

	s.Pressed(event.KeySpace, true, false)
	assert.False(t, s.Drops('a'), "another character is typed")
	assert.False(t, s.Drops(' '), "and ends it")

	s.Pressed(event.KeySpace, true, false)
	s.Reset()
	assert.False(t, s.Drops(' '))

	s.Pressed(event.KeyK, true, false)
	assert.False(t, s.Drops(' '), "only Space is held back")
	s.Pressed(event.KeySpace, false, false)
	assert.False(t, s.Drops(' '), "only when it moved the focus")
	s.Pressed(event.KeySpace, false, true)
	assert.False(t, s.Drops(' '), "also when it repeats")
}
