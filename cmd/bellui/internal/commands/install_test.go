package commands

import (
	"errors"
	"os"
	"testing"

	"github.com/belluikit/bellui/cmd/bellui/v2/internal/mobile"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetPackageAndBranch(t *testing.T) {
	for _, test := range []struct {
		input  string
		pkg    string
		branch string
	}{
		{"foo", "foo", ""},
		{"foo@bar", "foo", "bar"},
	} {
		pkg, branch := getPackageAndBranch(test.input)
		assert.Equal(t, test.pkg, pkg)
		assert.Equal(t, test.branch, branch)
	}
}

func TestGetInstallBaseDir(t *testing.T) {
	for _, test := range []struct {
		path string
		pkg  string
		root string
		want string
	}{
		{"dir1", "example.com/foo", "example.com/foo", "dir1"},
		{"dir2", "example.com/foo/cmd/bar", "example.com/foo", "dir2/cmd/bar"},
		{"dir3", "", "", "dir3"},
		{"dir4", "example.com", "", "dir4"},
		{"dir5", "", "example.com", "dir5"},
	} {
		assert.Equal(t, test.want, getInstallBaseDir(test.path, test.pkg, test.root))
	}
}

// A failed package is an install error. installAndroid and installIOS
// returned nil, so the install reported success with nothing installed
// (#1821).
func TestInstallMobile_ReportsAFailedPackage(t *testing.T) {
	boom := errors.New("package failed")
	saved := packageForInstall
	t.Cleanup(func() { packageForInstall = saved })
	packageForInstall = func(*Packager) error { return boom }

	for _, osName := range []string{"android", "ios", "iossimulator"} {
		p := &Packager{appData: &appData{}, os: osName}
		p.Name = "probe"
		i := &Installer{os: osName, Packager: p}
		var err error
		if osName == "android" {
			err = i.installAndroid()
		} else {
			err = i.installIOS()
		}
		assert.ErrorIs(t, err, boom, osName)
	}
}

// An APK already there is rebuilt, not installed as it is (#1821).
func TestInstallAndroid_RebuildsAnExistingAPK(t *testing.T) {
	t.Chdir(t.TempDir())
	p := &Packager{appData: &appData{}, os: "android"}
	p.Name = "probe"
	require.NoError(t, os.WriteFile(mobile.AppOutputName("android", p.Name, p.distribution), []byte("stale"), 0o644))

	saved := packageForInstall
	t.Cleanup(func() { packageForInstall = saved })
	built := 0
	packageForInstall = func(*Packager) error { built++; return errors.New("stop before adb") }

	_ = (&Installer{os: "android", Packager: p}).installAndroid()
	assert.Equal(t, 1, built, "the stale APK was installed without a rebuild")
}
