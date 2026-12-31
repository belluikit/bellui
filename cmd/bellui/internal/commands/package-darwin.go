package commands

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/belluikit/bellui/cmd/bellui/v2/internal/metadata"
	"github.com/belluikit/bellui/cmd/bellui/v2/internal/mobile"
	"github.com/belluikit/bellui/cmd/bellui/v2/internal/templates"
	"github.com/fogleman/gg"
	"github.com/nfnt/resize"

	"github.com/jackmordaunt/icns/v2"
)

type darwinData struct {
	Name, ExeName string
	AppID         string
	Version       string
	Build         int
	Category      string
	Languages     []string
	// DevelopmentRegion is the language of the Info.plist's own texts, set when
	// the bundle also has them in others. Without it macOS takes one of those
	// for a Mac in a language the app has nothing in: an app with German texts
	// showed them on an English Mac.
	DevelopmentRegion string
	Credit            string // NSHumanReadableCopyright: the default icon's attribution

	FileAssociations  []darwinFileAssociation
	URLSchemes        []string
	UsageDescriptions []darwinUsageDescription
}

// darwinUsageDescription is a single Info.plist NS*UsageDescription entry. macOS
// only delivers location/camera/microphone access to a bundle whose Info.plist
// declares the matching usage string, mirroring the iOS path — the keys are the
// same NS* keys, so the darwin bundle reuses the app's IOSUsageDescriptions
// (pre-rebrand appviewer tracker #157).
type darwinUsageDescription struct {
	Key   string
	Value string
}

// darwinUsageDescriptions converts the portable usage-description map into
// Info.plist entries, sorted by key for deterministic output.
func darwinUsageDescriptions(m map[string]string) []darwinUsageDescription {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	r := make([]darwinUsageDescription, len(keys))
	for i, k := range keys {
		r[i] = darwinUsageDescription{Key: k, Value: m[k]}
	}
	return r
}

// darwinFileAssociation is a single CFBundleDocumentTypes entry.
type darwinFileAssociation struct {
	Name       string
	Role       string
	Extensions []string
	MimeTypes  []string
	Icon       string
}

// darwinFileAssociations converts the portable metadata into CFBundleDocumentTypes entries.
func darwinFileAssociations(assocs []metadata.FileAssociation) []darwinFileAssociation {
	if len(assocs) == 0 {
		return nil
	}

	r := make([]darwinFileAssociation, 0, len(assocs))
	for _, a := range assocs {
		name := a.Description
		if name == "" && len(a.Extensions) > 0 {
			name = a.Extensions[0]
		}
		role := a.Role
		if role == "" {
			role = "Editor"
		}
		var mimeTypes []string
		if a.MimeType != "" {
			mimeTypes = []string{a.MimeType}
		}
		r = append(r, darwinFileAssociation{
			Name:       name,
			Role:       role,
			Extensions: a.Extensions,
			MimeTypes:  mimeTypes,
			Icon:       a.Icon,
		})
	}
	return r
}

func darwinLangs(langs []string) []string {
	r := make([]string, len(langs))
	for n, lang := range langs {
		r[n] = strings.Replace(lang, "-", "_", 1)
	}
	return r
}

func (p *Packager) packageDarwin() error {
	if err := p.writeDarwinApp(); err != nil {
		return err
	}
	// Last, once the bundle is complete: relinking signs the executable
	// again, which seals the bundle's resources as they are then (#1101).
	contentsDir := filepath.Join(p.dir, p.Name+".app", "Contents")
	bin := filepath.Join(contentsDir, "MacOS", filepath.Base(p.exe))
	if err := bundleDarwinLibs(p.exe, bin, contentsDir); err != nil {
		return fmt.Errorf("failed to bundle the shared libraries the executable needs: %w", err)
	}
	return nil
}

// writeDarwinApp writes the .app bundle: Info.plist, the executable and the
// icon.
func (p *Packager) writeDarwinApp() (err error) {
	appDir := util.EnsureSubDir(p.dir, p.Name+".app")
	exeName := filepath.Base(p.exe)

	contentsDir := util.EnsureSubDir(appDir, "Contents")
	info := filepath.Join(contentsDir, "Info.plist")
	var plist bytes.Buffer
	if err := templates.InfoPlistDarwin.Execute(&plist, p.darwinInfo(exeName)); err != nil {
		return fmt.Errorf("failed to write plist template: %w", err)
	}
	if err := os.WriteFile(info, plist.Bytes(), 0o644); err != nil {
		return fmt.Errorf("failed to write Info.plist: %w", err)
	}

	macOSDir := util.EnsureSubDir(contentsDir, "MacOS")
	binName := filepath.Join(macOSDir, exeName)
	if err := util.CopyExeFile(p.exe, binName); err != nil {
		return fmt.Errorf("failed to copy executable: %w", err)
	}

	resDir := util.EnsureSubDir(contentsDir, "Resources")
	if err := p.writeDarwinUsageTranslations(resDir, plist.Bytes()); err != nil {
		return err
	}
	icnsPath := filepath.Join(resDir, "icon.icns")

	img, err := os.Open(p.icon)
	if err != nil {
		return fmt.Errorf("failed to open source image \"%s\": %w", p.icon, err)
	}
	defer img.Close()
	srcImg, _, err := image.Decode(img)
	if err != nil {
		return fmt.Errorf("failed to decode source image: %w", err)
	}
	dest, err := os.Create(icnsPath)
	if err != nil {
		return fmt.Errorf("failed to open destination file: %w", err)
	}
	defer func() {
		if r := dest.Close(); r != nil && err == nil {
			err = r
		}
	}()
	if !p.rawIcon {
		srcImg = processMacOSIcon(srcImg)
	}
	if err := icns.Encode(dest, srcImg); err != nil {
		return fmt.Errorf("failed to encode icns: %w", err)
	}

	return nil
}

// writeDarwinUsageTranslations writes the usage descriptions in other languages
// to <lang>.lproj/InfoPlist.strings, where macOS looks for them (bellui#2049).
// The bundle may be one an earlier run left, so the files that run wrote go
// first: a language since taken out of the manifest would otherwise stay.
func (p *Packager) writeDarwinUsageTranslations(resDir string, infoPlist []byte) error {
	files, err := mobile.MacLocalizedInfoStrings(p.srcDir, infoPlist, p.IOSLocalizedUsageDescriptions)
	if err != nil {
		return err
	}
	old, err := fs.Glob(os.DirFS(resDir), "*.lproj/InfoPlist.strings")
	if err != nil {
		return err
	}
	for _, name := range old {
		f := filepath.Join(resDir, filepath.FromSlash(name))
		data, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		if !bytes.HasPrefix(data, []byte(mobile.InfoStringsHeader)) {
			continue
		}
		if err := os.Remove(f); err != nil {
			return err
		}
		_ = os.Remove(filepath.Dir(f)) // fails, as it should, if the folder holds more
	}
	for lang, data := range files {
		dir := filepath.Join(resDir, lang+".lproj")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "InfoPlist.strings"), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func processMacOSIcon(in image.Image) image.Image {
	size := 1024
	border := 100
	radius := 185.4

	innerSize := int(float64(size) - float64(border*2)) // how many pixels inside border
	sized := resize.Resize(uint(innerSize), uint(innerSize), in, resize.Lanczos3)

	dc := gg.NewContext(size, size)
	dc.DrawRoundedRectangle(float64(border), float64(border), float64(innerSize), float64(innerSize), radius)
	dc.SetColor(color.Black)
	dc.Fill()
	mask := dc.AsMask()

	dc = gg.NewContext(size, size)
	_ = dc.SetMask(mask) // ignore error if size was not equal, as it is
	dc.DrawImage(sized, border, border)

	return dc.Image()
}

// darwinInfo is the data for the bundle's Info.plist.
func (p *Packager) darwinInfo(exeName string) darwinData {
	region := ""
	if len(p.IOSLocalizedUsageDescriptions) > 0 {
		region = "en" // as the iOS bundle declares
	}
	return darwinData{
		DevelopmentRegion: region,
		Name:              p.Name, ExeName: exeName, AppID: p.AppID, Version: p.AppVersion, Build: p.AppBuild,
		Category: strings.ToLower(p.category), Languages: darwinLangs(p.langs),
		FileAssociations: darwinFileAssociations(p.FileAssociations), URLSchemes: p.URLSchemes,
		UsageDescriptions: darwinUsageDescriptions(p.IOSUsageDescriptions),
		Credit:            p.iconCredit(), // the default icon's attribution (#362)
	}
}
