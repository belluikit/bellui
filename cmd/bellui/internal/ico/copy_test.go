package ico_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// This package is a copy of the toolkit's internal/ico, which the command can't
// import from a module of its own (#2127). A fix in one belongs in the other.
func TestIsTheToolkitsCopy(t *testing.T) {
	for _, name := range []string{"reader.go", "writer.go", "LICENSE-reader", "LICENSE-writer"} {
		theirs, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "internal", "ico", name))
		require.NoError(t, err)
		ours, err := os.ReadFile(name)
		require.NoError(t, err)
		assert.Equal(t, string(theirs), string(ours), "%s differs from the toolkit's internal/ico", name)
	}
}
