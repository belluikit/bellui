package listen

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func fire(c *Callback[func()]) { c.Fire(func(f func()) { f() }) }

func TestCallback_ChangedWhileItRuns(t *testing.T) {
	var c Callback[func()]
	assert.False(t, c.Heard())
	var got []string
	var removeA, removeC func()
	removeA = c.Add(func() {
		got = append(got, "a")
		removeA()
		removeC()
		c.Add(func() { got = append(got, "late") })
	})
	c.Add(func() { got = append(got, "b") })
	removeC = c.Add(func() { got = append(got, "c") })
	assert.True(t, c.Heard())
	assert.False(t, c.Handled())

	fire(&c)
	assert.Equal(t, []string{"a", "b"}, got, "c was removed, and the late one waits")

	got = nil
	removeA()
	c.Set(func() { got = append(got, "handler") }, true)
	assert.True(t, c.Handled())
	fire(&c)
	assert.Equal(t, []string{"handler", "b", "late"}, got)
}
