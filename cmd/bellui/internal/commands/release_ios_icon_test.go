package commands

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An iOS store build refuses an app icon with an alpha channel before it
// builds anything: App Store Connect refused it at upload, after the whole
// build (#1725). An opaque icon and the default icon get past the check; the
// signing identity is looked up after it, and fails or not by machine.
func TestReleaserValidateIOSIconAlpha(t *testing.T) {
	prevUtil := util
	util = defaultUtil{}
	t.Cleanup(func() { util = prevUtil })

	rgba := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	rgba.SetNRGBA(0, 0, color.NRGBA{R: 0xff, A: 0x80})
	opaque := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for i := range opaque.Pix {
		opaque.Pix[i] = 0xff
	}
	for _, tt := range []struct {
		name    string
		icon    image.Image // nil: no Icon.png, so the default icon
		refused bool
	}{
		{"own icon with alpha", rgba, true},
		{"own opaque icon", opaque, false},
		{"default icon", nil, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/app\n\ngo 1.25.0\n"), 0o644))
			require.NoError(t, os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644))
			if tt.icon != nil {
				var buf bytes.Buffer
				require.NoError(t, png.Encode(&buf, tt.icon))
				require.NoError(t, os.WriteFile(filepath.Join(dir, "Icon.png"), buf.Bytes(), 0o644))
			}
			t.Chdir(dir)
			r := &Releaser{Packager: Packager{
				appData: &appData{Name: "App", AppID: "com.example.app", AppVersion: "1.0.0", AppBuild: 1},
				os:      "ios", profile: "App Store",
			}}
			err := r.validate()
			t.Cleanup(func() { _ = os.RemoveAll(r.tempDir) })
			if tt.refused {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "Icon.png") // the path itself may be spelled differently on Windows
				assert.Contains(t, err.Error(), "alpha channel")
				return
			}
			if err != nil {
				assert.NotContains(t, err.Error(), "alpha channel")
			}
		})
	}
}
