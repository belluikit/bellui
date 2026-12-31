package commands

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/belluikit/bellui/cmd/bellui/v2/internal/ico"
	"github.com/belluikit/bellui/cmd/bellui/v2/internal/templates"
	"github.com/belluikit/bellui/v2"
	"github.com/josephspurrier/goversioninfo"
)

type windowsData struct {
	Name            string
	CombinedVersion string
}

func (p *Packager) packageWindows(tags []string) error {
	exePath := filepath.Dir(p.exe)

	// convert icon
	img, err := os.Open(p.icon)
	if err != nil {
		return fmt.Errorf("failed to open source image: %w", err)
	}
	defer img.Close()
	srcImg, _, err := image.Decode(img)
	if err != nil {
		return fmt.Errorf("failed to decode source image: %w", err)
	}

	icoPath := filepath.Join(exePath, "BelluiApp.ico")
	file, err := os.Create(icoPath)
	if err != nil {
		return fmt.Errorf("failed to open image file: %w", err)
	}

	err = ico.Encode(file, srcImg)
	if err != nil {
		return fmt.Errorf("failed to encode icon: %w", err)
	}

	err = file.Close()
	if err != nil {
		return fmt.Errorf("failed to close image file: %w", err)
	}

	// write manifest
	manifest := p.exe + ".manifest"
	manifestGenerated := false
	if _, err := os.Stat(manifest); os.IsNotExist(err) {
		manifestGenerated = true
		manifestFile, err := os.Create(manifest)
		if err != nil {
			return fmt.Errorf("failed to create manifest file: %w", err)
		}

		tplData := windowsData{
			Name:            encodeXMLString(p.Name),
			CombinedVersion: p.combinedVersion(),
		}
		if err := templates.ManifestWindows.Execute(manifestFile, tplData); err != nil {
			manifestFile.Close()
			return fmt.Errorf("failed to write manifest template: %w", err)
		}
		if err := manifestFile.Close(); err != nil {
			return fmt.Errorf("failed to finish writing the manifest: %w", err)
		}
	}

	// launch rsrc to generate the object file
	outPath := filepath.Join(p.srcDir, "bellui.syso")

	vi := p.windowsVersionInfo(icoPath, manifest)
	vi.Build()
	vi.Walk()

	arch, ok := os.LookupEnv("GOARCH")
	if !ok {
		arch = runtime.GOARCH
	}

	err = vi.WriteSyso(outPath, arch)
	if err != nil {
		return fmt.Errorf("failed to write .syso file: %w", err)
	}
	defer os.Remove(outPath)

	err = os.Remove(icoPath)
	if err != nil {
		return fmt.Errorf("failed to remove icon: %w", err)
	} else if manifestGenerated {
		err := os.Remove(manifest)
		if err != nil {
			return fmt.Errorf("failed to remove manifest: %w", err)
		}
	}

	_, err = p.buildPackage(nil, tags)
	if err != nil {
		return fmt.Errorf("failed to rebuild after adding metadata: %w", err)
	}

	p.exe, err = renameWindowsExe(p.exe, p.Name)
	if err != nil {
		return err
	}
	libs, err := bundleWindowsLibs(p.exe)
	if err != nil {
		return fmt.Errorf("failed to bundle the DLLs the executable needs: %w", err)
	}

	if p.install {
		appName := filepath.Base(p.exe)
		err = runAsAdminWindows(adminCopyScript(p.exe, filepath.Join(p.dir, appName)))
		if err != nil {
			return fmt.Errorf("failed to run as administrator: %w", err)
		}
		for _, lib := range libs {
			if err := runAsAdminWindows(adminCopyScript(filepath.Join(filepath.Dir(p.exe), lib), filepath.Join(p.dir, lib))); err != nil {
				return fmt.Errorf("failed to run as administrator: %w", err)
			}
		}
	}
	return nil
}

// renameWindowsExe renames the built executable exe to the app's name, with
// .exe added when name lacks it, in the same folder, and returns its new
// path. The Packager's exe must follow the rename: `bellui release` packs the
// executable it names into the .appx, and its manifest names it, so a stale
// path failed the release whenever --name differed from the module's name
// (#1770).
func renameWindowsExe(exe, name string) (string, error) {
	appName := name
	if filepath.Ext(appName) != ".exe" {
		appName += ".exe"
	}
	renamed := filepath.Join(filepath.Dir(exe), appName)
	if renamed == exe {
		return exe, nil
	}
	if err := os.Rename(exe, renamed); err != nil {
		return exe, fmt.Errorf("failed to rename the executable to %s: %w", appName, err)
	}
	return renamed, nil
}

// psQuote is s as a PowerShell single-quoted string, in which nothing
// expands; a quote is written twice. PowerShell also takes the typographic
// single quotes as quotes, so they are doubled too.
func psQuote(s string) string {
	var b strings.Builder
	b.WriteByte('\'')
	for _, r := range s {
		switch r {
		case '\'', '\u2018', '\u2019', '\u201a', '\u201b':
			b.WriteRune(r)
		}
		b.WriteRune(r)
	}
	b.WriteByte('\'')
	return b.String()
}

// psEncode is script as -EncodedCommand takes it: base64 of UTF-16LE. It
// holds only base64 characters, so no shell or quoting layer can change it.
func psEncode(script string) string {
	u := utf16.Encode([]rune(script))
	b := make([]byte, 2*len(u))
	for i, c := range u {
		binary.LittleEndian.PutUint16(b[2*i:], c)
	}
	return base64.StdEncoding.EncodeToString(b)
}

// adminMkdirScript and adminCopyScript are the steps an install runs as
// administrator. Each path is a single-quoted literal, and .NET does the
// work, so nothing in a path is a wildcard, a variable or a command.
func adminMkdirScript(dir string) string {
	return "[System.IO.Directory]::CreateDirectory(" + psQuote(dir) + ") | Out-Null"
}

func adminCopyScript(src, dst string) string {
	return "[System.IO.File]::Copy(" + psQuote(src) + ", " + psQuote(dst) + ", $true)"
}

// elevatedScript is the PowerShell that runs script in a second PowerShell,
// started with verb ("runAs" asks for elevation), waits for it and exits
// with its exit code. The second one runs in a window of its own, so it
// writes the message of an error that stops it to errFile.
func elevatedScript(script, errFile, verb string) string {
	inner := "$ErrorActionPreference = 'Stop'\ntry {\n" + script + "\n} catch {\n" +
		"Set-Content -LiteralPath " + psQuote(errFile) + " -Value $_.Exception.Message\nexit 1\n}"
	start := "Start-Process powershell.exe -Wait -PassThru -WindowStyle Hidden" +
		" -ArgumentList '-NoProfile','-NonInteractive','-EncodedCommand','" + psEncode(inner) + "'"
	if verb != "" {
		start += " -Verb " + verb
	}
	return "$ErrorActionPreference = 'Stop'\n$p = " + start + "\nexit $p.ExitCode"
}

// runPowerShell runs script, elevated through verb when it is not empty.
//
// The step used to go through cmd.exe, as a command line built by wrapping
// each argument in quotes without escaping: an app name with a ' ended the
// PowerShell string and failed the install, and a %VAR% in it was expanded
// by cmd. Start-Process did not wait either, so the copy could still be
// running, or have failed, when the install went on (#1821).
func runPowerShell(script, verb string) error {
	f, err := os.CreateTemp("", "bellui-admin-*.txt")
	if err != nil {
		return err
	}
	errFile := f.Name()
	f.Close()
	defer os.Remove(errFile)

	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive",
		"-EncodedCommand", psEncode(elevatedScript(script, errFile, verb)))
	if err := cmd.Run(); err != nil {
		if msg, _ := os.ReadFile(errFile); len(bytes.TrimSpace(msg)) > 0 {
			return fmt.Errorf("%w: %s", err, bytes.TrimSpace(msg))
		}
		return err
	}
	return nil
}

func runAsAdminWindows(script string) error {
	return runPowerShell(script, "runAs")
}

func stripPreReleaseAndBuildInfo(v string) string {
	s := strings.Split(v, "-")[0]
	return strings.Split(s, "+")[0]
}

func fixedVersionInfo(ver string) (ret goversioninfo.FileVersion) {
	ret.Build = 1 // as 0,0,0,0 is not valid
	if len(ver) == 0 {
		return ret
	}
	refs := []*int{&ret.Major, &ret.Minor, &ret.Patch, &ret.Build}
	split := strings.Split(ver, ".")
	for n, s := range split {
		if n >= len(refs) {
			break
		}
		setVersionField(refs[n], stripPreReleaseAndBuildInfo(s))
	}
	return ret
}

func setVersionField(to *int, ver string) {
	num, err := strconv.Atoi(ver)
	if err != nil {
		bellui.LogError("Failed to parse app version field", err)
		return
	}

	*to = num
}

// windowsVersionInfo is the exe's version resource. Its Comments carry the
// default icon's attribution, which Windows shows in the file's Properties
// (#362).
func (p *Packager) windowsVersionInfo(icoPath, manifest string) *goversioninfo.VersionInfo {
	vi := &goversioninfo.VersionInfo{}
	vi.ProductName = p.Name
	vi.IconPath = icoPath
	vi.ManifestPath = manifest
	vi.StringFileInfo.ProductVersion = p.combinedVersion()
	vi.StringFileInfo.FileDescription = p.Name
	vi.StringFileInfo.Comments = p.iconCredit()
	vi.FixedFileInfo.FileVersion = fixedVersionInfo(p.combinedVersion())
	return vi
}
