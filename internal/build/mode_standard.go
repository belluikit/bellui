//go:build !debug && !release

package build

import "github.com/belluikit/bellui/v2"

// Mode is the application's build mode.
const Mode = bellui.BuildStandard
