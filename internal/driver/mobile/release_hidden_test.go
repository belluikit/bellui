//go:build !wasm

package mobile

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/internal/driver/mobile/app"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/lifecycle"
	"github.com/belluikit/bellui/v2/internal/gpu"
)

// hidingPainter counts ReleaseWhileHidden calls.
type hidingPainter struct {
	gpu.Painter
	released int
}

func (p *hidingPainter) ReleaseWhileHidden() { p.released++ }

// silentApp drops the paint request a lifecycle crossing sends.
type silentApp struct{ app.App }

func (silentApp) Send(any) {}

// Test_mobileDriver_HiddenAppReleasesGPUMemory: leaving the screen releases
// every window's full-screen textures, once, and losing only the focus, as
// under a system dialog, releases none (#1949).
func Test_mobileDriver_HiddenAppReleasesGPUMemory(t *testing.T) {
	d := &driver{app: silentApp{}}
	first, second := d.CreateWindow("first").(*window), d.CreateWindow("second").(*window)
	p1, p2 := &hidingPainter{}, &hidingPainter{}
	first.canvas.SetPainter(p1)
	second.canvas.SetPainter(p2)
	released := func() []int { return []int{p1.released, p2.released} }
	cross := func(from, to lifecycle.Stage) {
		d.handleLifecycle(lifecycle.Event{From: from, To: to}, second)
	}

	cross(lifecycle.StageAlive, lifecycle.StageVisible)
	assert.Equal(t, []int{0, 0}, released(), "shown")
	cross(lifecycle.StageFocused, lifecycle.StageVisible)
	assert.Equal(t, []int{0, 0}, released(), "still on screen")
	cross(lifecycle.StageVisible, lifecycle.StageAlive)
	assert.Equal(t, []int{1, 1}, released(), "hidden")
	cross(lifecycle.StageAlive, lifecycle.StageVisible)
	assert.Equal(t, []int{1, 1}, released(), "shown again")
	cross(lifecycle.StageVisible, lifecycle.StageAlive)
	assert.Equal(t, []int{2, 2}, released(), "hidden again")
}
