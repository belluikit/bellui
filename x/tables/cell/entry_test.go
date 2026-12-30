package cell

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/test"
)

func TestEntry_FocusLost(t *testing.T) {
	test.NewTempApp(t)
	e := NewEntry()
	assert.Nil(t, e.OnFocusLost())
	var got []string
	remove := e.AddFocusLostListener(func() { got = append(got, "listener") })
	e.SetOnFocusLost(func() { got = append(got, "handler") })
	e.FocusLost()
	assert.Equal(t, []string{"handler", "listener"}, got)
	e.OnFocusLost()()
	assert.Equal(t, []string{"handler", "listener", "handler"}, got)
	remove()
	e.SetOnFocusLost(nil)
	e.FocusLost()
	assert.Len(t, got, 3)
	assert.Nil(t, e.OnFocusLost())
}
