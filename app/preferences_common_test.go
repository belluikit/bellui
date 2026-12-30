package app

import (
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
)

// Preferences tests that hold on every platform, wasm included — no on-disk
// store, so nothing here reaches the `!wasm` file helpers (#77). The
// filesystem-backed cases live in preferences_test.go.

func TestPreferences_EmptyLoad(t *testing.T) {
	p := newPreferences(&belluiApp{uniqueID: ""})

	count := 0
	p.ReadValues(func(v map[string]any) {
		for range v {
			count++
		}
	})

	assert.Zero(t, count)
}

// #1818: a legacy JSON store with a list whose items are not all of one
// supported type loads without it, and keeps every other value. The
// conversion asserted each item to the first one's type, so ["a", 1]
// panicked at every launch and on every reload of the file.
func TestPreferences_LegacyJSONMixedList(t *testing.T) {
	p := newPreferences(&belluiApp{uniqueID: ""})
	err := p.loadFromStorage(io.NopCloser(strings.NewReader(`{
		"strNum": ["a", 1],
		"numStr": [1, "a"],
		"boolStr": [true, "a"],
		"nested": [[1], [2]],
		"nulls": [null],
		"strings": ["a", "b"],
		"numbers": [1, 2.5],
		"bools": [true, false],
		"empty": [],
		"name": "kept"
	}`)))
	require.NoError(t, err)

	for _, k := range []string{"strNum", "numStr", "boolStr", "nested", "nulls"} {
		_, ok := p.Value(k)
		assert.False(t, ok, "%s is dropped", k)
	}
	assert.Equal(t, []string{"a", "b"}, bellui.PrefListOr(p, "strings", []string(nil)))
	assert.Equal(t, []float64{1, 2.5}, bellui.PrefListOr(p, "numbers", []float64(nil)))
	assert.Equal(t, []bool{true, false}, bellui.PrefListOr(p, "bools", []bool(nil)))
	assert.Equal(t, "kept", bellui.PrefOr(p, "name", ""))
	_, ok := p.Value("empty")
	assert.True(t, ok, "an empty list is kept")
}
