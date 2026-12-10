package textbuf

import (
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Splices that each add a chunk cost what they rebuild, not a copy of the
// chunk list and its index each: both grow with headroom (#1851). Exact-size
// growth copied the whole spine on every such splice, so n of them into a
// document of c chunks allocated n×c entries.
func TestSpliceGrowsTheSpineAmortized(t *testing.T) {
	b := FromString(strings.Repeat(strings.Repeat("a", 63)+"\n", 64000)) // 4 MB, ~1000 full chunks
	chunks := len(b.chunks)
	require.Greater(t, chunks, 900)

	const n = 2000
	step := b.Len() / (n + 1)
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	for i := n; i >= 1; i-- { // right to left, so each offset still lands in an unsplit chunk
		b.Splice(i*step, i*step, []rune("x\n"))
		b.LineOfPos(i * step) // reads the index, which the next splice rebuilds
	}
	runtime.ReadMemStats(&after)
	require.Greater(t, len(b.chunks), chunks+n/4, "the splices added chunks, or this tests nothing")

	perSplice := (after.TotalAlloc - before.TotalAlloc) / n
	t.Logf("%d splices into %d chunks: %d bytes each", n, chunks, perSplice)
	// what one splice rebuilds is about three copies of a chunk; a copy of the
	// spine and its index alone would be ~60 KB here
	assert.Less(t, perSplice, uint64(6*chunkMax))
}
