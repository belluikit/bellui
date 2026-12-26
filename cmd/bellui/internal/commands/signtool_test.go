package commands

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQuoteWindowsArg(t *testing.T) {
	for in, want := range map[string]string{
		"":              `""`,
		"plain":         `"plain"`,
		"two words":     `"two words"`,
		`quo"te`:        `"quo\"te"`,
		`back\slash\`:   `"back\slash\\"`,
		`C:\a b\c.pfx`:  `"C:\a b\c.pfx"`,
		`slash quote\"`: `"slash quote\\\""`,
	} {
		assert.Equal(t, want, quoteWindowsArg(in), in)
	}
}

// The password must not be on signtool's command line, where other programs
// and process logs can read it (#1860).
func TestSigntoolCommandHidesThePassword(t *testing.T) {
	const password = `se cret"1`
	cmd, cleanup, ok, err := signtoolCommand(`C:\Program Files\Kits\signtool.exe`,
		[]string{"sign", "/p", password, "My App.appx"})
	require.NoError(t, err)
	require.True(t, ok)
	require.Len(t, cmd.Args, 2)
	assert.Equal(t, "signtool.exe", cmd.Args[0], "a path with a space would be split")
	assert.NotContains(t, strings.Join(cmd.Args, " "), "cret")
	for _, e := range cmd.Env {
		assert.NotContains(t, e, "cret")
	}

	file := strings.TrimPrefix(cmd.Args[1], "@")
	content, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, "\"sign\"\r\n\"/p\"\r\n\"se cret\\\"1\"\r\n\"My App.appx\"\r\n", string(content))

	require.Error(t, runThenClean(exec.Command("bellui-no-such-program"), cleanup))
	assert.NoFileExists(t, file, "removed also when signing fails")
}

func TestSigntoolCommandFallsBackToArguments(t *testing.T) {
	for _, password := range []string{"日本 Жы", "two\r\n/lines"} {
		args := []string{"sign", "/p", password}
		cmd, cleanup, ok, err := signtoolCommand("signtool.exe", args)
		require.NoError(t, err)
		cleanup()
		assert.False(t, ok, password)
		assert.Equal(t, args, cmd.Args[1:])
	}
}
