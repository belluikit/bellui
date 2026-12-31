//go:build !gl && !wasm

package glfw

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The first program that can show the message is the only one asked.
func TestShowMessage(t *testing.T) {
	for _, tc := range []struct {
		name string
		exit map[string]string // the programs there are, and how each ends
		want string
	}{
		{"shown", map[string]string{"zenity": "0", "kdialog": "0"}, "zenity"},
		{"closed without its button", map[string]string{"zenity": "1", "kdialog": "0"}, "zenity"},
		{"no zenity", map[string]string{"kdialog": "0", "xmessage": "0"}, "kdialog"},
		{"zenity fails", map[string]string{"zenity": "255", "xmessage": "0"}, "zenity xmessage"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			log := filepath.Join(dir, "log")
			for name, exit := range tc.exit {
				script := "#!/bin/sh\nprintf '%s ' " + name + " >> " + log + "\nexit " + exit + "\n"
				require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755))
			}
			t.Setenv("PATH", dir)

			showMessage("App", "no graphics driver")

			got, err := os.ReadFile(log)
			require.NoError(t, err)
			assert.Equal(t, tc.want+" ", string(got))
		})
	}
}
