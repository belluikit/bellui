//go:build !gl && (darwin || linux || windows) && !wasm

package glfw

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/painter/webgpu"
)

func init() {
	webgpu.OnNoGPU(func() {
		bellui.Do(func() {
			title := "Bellui"
			if a := bellui.CurrentApp(); a != nil && a.Metadata().Name != "" {
				title = a.Metadata().Name
			}
			go showMessage(title, driver.NoGPUMessage())
		})
	})
}
