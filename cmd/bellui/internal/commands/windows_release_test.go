package commands

import (
	"archive/zip"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v2"
)

// `bellui release -os windows --name X` packs X.exe into the .appx, and its
// manifest names it, when the module is called something else. The appx
// step copied the executable by its name before packaging renamed it, and the
// release failed (#1770). This takes a real build, the Windows SDK's makeappx
// and signtool, and a self-signed certificate made for the test.
func TestReleaseWindowsAppxHoldsTheRenamedExe(t *testing.T) {
	if runtime.GOOS != "windows" {
		if os.Getenv(requireWindowsPackageEnv) == "1" {
			t.Fatalf("%s=1 but this is %s, not Windows", requireWindowsPackageEnv, runtime.GOOS)
		}
		t.Skip("releases a Windows app with the host's C compiler and the Windows SDK")
	}
	prevUtil := util
	util = defaultUtil{}
	t.Cleanup(func() { util = prevUtil })
	prevExiter := cli.OsExiter
	cli.OsExiter = func(int) {}
	t.Cleanup(func() { cli.OsExiter = prevExiter })

	dir := ownManifestApp(t, "") // module example.com/credit: credit.exe
	writeTestIcon(t, filepath.Join(dir, "icon.png"))
	const subject, password = "CN=BelluiTest1770", "bellui-test-1770"
	pfx := filepath.Join(dir, "test.pfx")
	makeTestCodeSigningCert(t, subject, password, pfx)

	app := &cli.App{Name: "bellui", Commands: []*cli.Command{Release()}}
	require.NoError(t, app.Run([]string{
		"bellui", "release", "-os", "windows", "--app-id", "com.example.renamed", "--name", "Renamed",
		"--app-version", "1.0.0", "--app-build", "1", "--icon", "icon.png",
		"--developer", subject, "--certificate", pfx, "--password", password,
	}))

	zr, err := zip.OpenReader(filepath.Join(dir, "Renamed.appx"))
	require.NoError(t, err)
	defer zr.Close()
	var names []string
	manifest := ""
	for _, f := range zr.File {
		names = append(names, f.Name)
		if strings.EqualFold(f.Name, "AppxManifest.xml") {
			rc, err := f.Open()
			require.NoError(t, err)
			b, err := io.ReadAll(rc)
			rc.Close()
			require.NoError(t, err)
			manifest = string(b)
		}
	}
	assert.Contains(t, names, "Renamed.exe")
	assert.NotContains(t, names, "credit.exe")
	assert.Contains(t, manifest, `Executable="Renamed.exe"`)
}

// writeTestIcon writes a plain 256×256 PNG.
func writeTestIcon(t *testing.T, path string) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 256, 256))
	for i := range img.Pix {
		img.Pix[i] = 0xff
	}
	img.Set(128, 128, color.NRGBA{A: 0xff})
	f, err := os.Create(path)
	require.NoError(t, err)
	require.NoError(t, png.Encode(f, img))
	require.NoError(t, f.Close())
}

// makeTestCodeSigningCert makes a self-signed code-signing certificate for
// subject in the user's store, exports it with its key to pfx, and removes it
// from the store when the test ends.
func makeTestCodeSigningCert(t *testing.T, subject, password, pfx string) {
	t.Helper()
	script := `$c = New-SelfSignedCertificate -Type Custom -Subject '` + subject + `' -KeyUsage DigitalSignature ` +
		`-FriendlyName 'bellui test' -CertStoreLocation Cert:\CurrentUser\My ` +
		`-TextExtension @('2.5.29.37={text}1.3.6.1.5.5.7.3.3', '2.5.29.19={text}'); ` +
		`$p = ConvertTo-SecureString -String '` + strings.ReplaceAll(password, "'", "''") + `' -Force -AsPlainText; ` +
		`Export-PfxCertificate -Cert $c -FilePath '` + pfx + `' -Password $p | Out-Null; ` +
		`Write-Output $c.Thumbprint`
	out, err := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script).CombinedOutput()
	require.NoError(t, err, "making a test certificate: %s", out)
	thumb := strings.TrimSpace(string(out))
	require.Regexp(t, `^[0-9A-F]{40}$`, thumb, "the certificate's thumbprint")
	t.Cleanup(func() {
		_ = exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command",
			`Remove-Item -Path 'Cert:\CurrentUser\My\`+thumb+`'`).Run()
	})
}
