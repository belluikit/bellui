//go:build accessibility

package glfw

import (
	"testing"
	"unicode/utf8"

	"github.com/belluikit/bellui/v2/geo"
	"github.com/stretchr/testify/assert"
)

func TestA11yTextEditDiff(t *testing.T) {
	for name, tt := range map[string]struct {
		prev, cur         string
		deleted, inserted string
	}{
		"backspace one char":      {"hello", "hell", "o", ""},
		"backspace mid":           {"hello", "helo", "l", ""},
		"delete a space at end":   {"ab ", "ab", " ", ""},
		"type one char":           {"hell", "hello", "", "o"},
		"insert mid":              {"helo", "hello", "", "l"},
		"replace selection":       {"hello world", "hello there", "world", "there"},
		"clear all":               {"abc", "", "abc", ""},
		"set from empty":          {"", "abc", "", "abc"},
		"no change":               {"same", "same", "", ""},
		"multibyte delete":        {"héllo", "hllo", "é", ""},
		"multibyte insert":        {"hllo", "héllo", "", "é"},
		"emoji backspace":         {"hi👋", "hi", "👋", ""},
		"ambiguous repeat delete": {"aaa", "aa", "a", ""},
	} {
		t.Run(name, func(t *testing.T) {
			deleted, inserted := a11yTextEditDiff(tt.prev, tt.cur)
			assert.Equal(t, tt.deleted, deleted)
			assert.Equal(t, tt.inserted, inserted)
			assert.True(t, utf8.ValidString(deleted))
			assert.True(t, utf8.ValidString(inserted))
		})
	}
}

func TestIntersectRect(t *testing.T) {
	rect := func(x, y, w, h float32) geo.Rectangle {
		return geo.Rectangle{Pos: geo.NewPos(x, y), Size: geo.NewSize(w, h)}
	}

	// Partial overlap trims to the shared area — the pre-rebrand tracker #1003 case of a range
	// rectangle extending past the node's ancestor clip.
	got, ok := intersectRect(rect(10, 10, 100, 40), rect(0, 0, 60, 30))
	assert.True(t, ok)
	assert.Equal(t, rect(10, 10, 50, 20), got)

	// Fully inside the clip: unchanged.
	got, ok = intersectRect(rect(5, 5, 10, 10), rect(0, 0, 100, 100))
	assert.True(t, ok)
	assert.Equal(t, rect(5, 5, 10, 10), got)

	// Disjoint: empty.
	_, ok = intersectRect(rect(0, 0, 10, 10), rect(20, 20, 5, 5))
	assert.False(t, ok)

	// Edge-touching (zero-area intersection) counts as empty.
	_, ok = intersectRect(rect(0, 0, 10, 10), rect(10, 0, 5, 5))
	assert.False(t, ok)
}
