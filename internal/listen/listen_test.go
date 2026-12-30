package listen

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func fire(l *List[func()]) { l.Each(func(f func()) { f() }) }

func TestList_CallsInTheOrderAdded(t *testing.T) {
	var l List[func()]
	var got []string
	l.Add(func() { got = append(got, "a") })
	removeB := l.Add(func() { got = append(got, "b") })
	l.Add(func() { got = append(got, "c") })

	fire(&l)
	assert.Equal(t, []string{"a", "b", "c"}, got)

	got = nil
	removeB()
	removeB()
	fire(&l)
	assert.Equal(t, []string{"a", "c"}, got)
}

func TestList_ChangedWhileItRuns(t *testing.T) {
	var l List[func()]
	var got []string
	var removeA, removeC func()
	removeA = l.Add(func() {
		got = append(got, "a")
		removeA()
		removeC()
		l.Add(func() { got = append(got, "late") })
	})
	l.Add(func() { got = append(got, "b") })
	removeC = l.Add(func() { got = append(got, "c") })

	fire(&l)
	assert.Equal(t, []string{"a", "b"}, got, "c was removed, and the late one waits")

	got = nil
	fire(&l)
	assert.Equal(t, []string{"b", "late"}, got)
}

func TestList_Empty(t *testing.T) {
	var l List[func()]
	assert.True(t, l.Empty())
	remove := l.Add(func() {})
	assert.False(t, l.Empty())
	remove()
	assert.True(t, l.Empty())
}
