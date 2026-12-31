//go:build !gl && android && !wasm

package mobile

import (
	"github.com/belluikit/bellui/v2"
	intdriver "github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/app"
	"github.com/belluikit/bellui/v2/internal/painter/webgpu"
)

// iOS has no such message: every device it runs on has Metal.
func init() {
	webgpu.OnNoGPU(func() {
		bellui.Do(func() { go app.ShowMessage(intdriver.NoGPUMessage()) })
	})
}
