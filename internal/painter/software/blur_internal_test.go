package software

import (
	"math"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/require"
)

// gaussianBlur against its definition: each sample is the sum of those within 3
// sigma of it, weighted, along one axis and then along the other.
func TestGaussianBlur_AsDefined(t *testing.T) {
	rnd := rand.New(rand.NewSource(1))
	defined := func(at func(x, y int) float64, w, h, dx, dy int, sigma float64) []float64 {
		radius := int(math.Ceil(3 * sigma))
		out := make([]float64, w*h)
		for y := range h {
			for x := range w {
				var sum, weights float64
				for d := -radius; d <= radius; d++ {
					weight := math.Exp(-float64(d*d) / (2 * sigma * sigma))
					weights += weight
					if px, py := x+d*dx, y+d*dy; px >= 0 && px < w && py >= 0 && py < h {
						sum += weight * at(px, py)
					}
				}
				out[y*w+x] = sum / weights
			}
		}
		return out
	}
	for _, size := range [][2]int{{1, 1}, {7, 3}, {3, 50}, {60, 41}} {
		for _, sigma := range []float64{0.3, 1, 2.5, 6, 20} {
			w, h := size[0], size[1]
			plane := make([]float32, w*h)
			for i := range plane {
				if y := i / w; y%5 != 0 { // and some lines with nothing in them
					plane[i] = rnd.Float32()
				}
			}
			across := defined(func(x, y int) float64 { return float64(plane[y*w+x]) }, w, h, 1, 0, sigma)
			want := defined(func(x, y int) float64 { return across[y*w+x] }, w, h, 0, 1, sigma)
			gaussianBlur(plane, w, h, sigma)
			for i := range want {
				require.InDelta(t, want[i], plane[i], 1e-5, "%dx%d, sigma %v, sample %d", w, h, sigma, i)
			}
		}
	}
}
