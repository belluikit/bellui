//go:build !gl

package webgpu

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGPUWatch(t *testing.T) {
	noGPU := fmt.Errorf("request adapter: %w", errNoGPU)
	for _, tc := range []struct {
		name          string
		before, after []error // the starts before and after the delay's timer is set
		want          int
	}{
		{"none", []error{noGPU}, nil, 1},
		{"none, tried for every frame", []error{noGPU, noGPU, noGPU}, []error{noGPU}, 1},
		{"one on the second try", []error{noGPU}, []error{nil}, 0},
		{"lost later", []error{nil, noGPU}, nil, 0},
		{"another failure", []error{errors.New("no surface")}, nil, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			told := 0
			var timers []func()
			g := gpuWatch{tell: func() { told++ }, after: func(d time.Duration, f func()) {
				assert.Equal(t, noGPUDelay, d)
				timers = append(timers, f)
			}}
			for _, err := range tc.before {
				g.result(err)
			}
			assert.Zero(t, told, "told before the delay")
			for _, err := range tc.after {
				g.result(err)
			}
			for _, f := range timers {
				f()
			}
			assert.Equal(t, tc.want, told)
		})
	}
	(&gpuWatch{}).result(noGPU) // nobody to tell
}
