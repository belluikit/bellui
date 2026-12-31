package commands

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v2"

	realUtil "github.com/belluikit/bellui/cmd/bellui/v2/internal/util"
)

// `bellui release -os android/arm64 --android-format apk` builds a real .apk
// and signs it with the release key --key-name names (#738). apksigner verifies it with that
// certificate as the only signer (not the debug key the APK writer signs
// with), the native library still sits on a 16 KB boundary after the release
// zipalign, and no .idsig or aside copy is left next to it.
func TestReleaseAndroidAPK(t *testing.T) {
	androidNDKOrSkip(t)
	keytool, err := exec.LookPath("keytool")
	if err != nil {
		if os.Getenv(requireAndroidNDKEnv) == "1" {
			t.Fatalf("%s=1 but there is no JDK keytool on PATH", requireAndroidNDKEnv)
		}
		t.Skip("no JDK keytool on PATH")
	}
	prevUtil := util
	util = defaultUtil{}
	t.Cleanup(func() { util = prevUtil })

	// Two keys, so apksigner signs with the one --key-name names: given a
	// keystore of several keys and no alias, it refuses.
	keyStore := filepath.Join(t.TempDir(), "release.keystore")
	var out []byte
	for _, alias := range []string{"other", "upload"} {
		gen := exec.Command(keytool, "-genkeypair", "-keystore", keyStore, "-storetype", "PKCS12",
			"-storepass:env", "BELLUI_KEYSTORE_PASS", "-keypass:env", "BELLUI_KEYSTORE_PASS",
			"-alias", alias, "-keyalg", "RSA", "-keysize", "2048", "-validity", "1", "-dname", "CN=bellui "+alias+" key")
		gen.Env = append(os.Environ(), "BELLUI_KEYSTORE_PASS="+testStorePass)
		out, err = gen.CombinedOutput()
		require.NoError(t, err, string(out))
	}

	dir := ownManifestApp(t, "")
	// A tool that fails returns an error with an exit code, which the CLI
	// would exit the test binary with; report it as this test's failure.
	prevExiter := cli.OsExiter
	cli.OsExiter = func(int) {}
	t.Cleanup(func() { cli.OsExiter = prevExiter })
	app := &cli.App{Name: "bellui", Commands: []*cli.Command{Release()}}
	require.NoError(t, app.Run([]string{
		"bellui", "release", "-os", "android/arm64", "--android-format", "apk",
		"--app-id", "com.example.release", "--name", "Release", "--app-version", "1.0.0", "--app-build", "1",
		"--keystore", keyStore, "--keystore-pass", testStorePass, "--key-name", "upload", "--key-pass", testStorePass,
	}))

	apk := filepath.Join(dir, "Release.apk")
	require.FileExists(t, apk)
	assert.NoFileExists(t, apk+".idsig")
	assert.NoFileExists(t, filepath.Join(dir, "unaligned.apk"))
	assert.NoFileExists(t, filepath.Join(dir, "Release.aab"))

	tools := util.AndroidBuildToolsPath()
	verify, err := realUtil.Command(filepath.Join(tools, realUtil.BuildToolFile("apksigner")), "verify", "--print-certs", apk)
	require.NoError(t, err)
	out, err = verify.CombinedOutput()
	require.NoError(t, err, string(out))
	// apksigner's wording differs between build-tools versions ("Signer #1
	// certificate DN: …", "V3.0 Signer: certificate DN: …"), but every signer
	// it lists has a "certificate DN:" line: each must be the release key.
	dns := regexp.MustCompile(`certificate DN: (.*)`).FindAllStringSubmatch(string(out), -1)
	require.NotEmpty(t, dns, string(out))
	for _, dn := range dns {
		assert.Equal(t, "CN=bellui upload key", strings.TrimSpace(dn[1]), "the release key is the only signer")
	}
	assert.NotContains(t, string(out), "gomobile", "the debug key's signature is gone")

	check := exec.Command(filepath.Join(tools, realUtil.BuildToolFile("zipalign")), "-c", "-P", "16", "-v", "4", apk)
	out, err = check.CombinedOutput()
	require.NoError(t, err, string(out))
	assert.True(t, strings.Contains(string(out), "lib/arm64-v8a/") && strings.Contains(string(out), "(OK)"), string(out))
}
