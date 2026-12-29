package same_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/internal/same"
)

func TestValue(t *testing.T) {
	type slice struct{ s []int }
	type inner struct{ v any }
	p := &slice{}
	assert.True(t, same.Value(nil, nil))
	assert.True(t, same.Value(p, p))
	assert.True(t, same.Value(inner{1}, inner{1}))
	assert.False(t, same.Value(p, &slice{}))
	assert.False(t, same.Value(p, nil))
	assert.False(t, same.Value(nil, p))
	assert.False(t, same.Value(1, "1"))
	assert.False(t, same.Value(slice{}, slice{}), "of a type that can't be compared")
	assert.False(t, same.Value(inner{slice{}}, inner{slice{}}), "holding what can't be compared")
}
