package commands

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/nfnt/resize"

	"github.com/belluikit/bellui/cmd/bellui/v2/internal/templates"
)

// appxData fills appxmanifest.XML. Every string is XML-escaped already: the
// template is text/template, which escapes nothing.
type appxData struct {
	AppID, Developer, DeveloperName, Name, Version, Arch, Executable string

	FileTypes  []appxFileType
	URLSchemes []string
}

// appxFileType is one uap:FileTypeAssociation: one manifest.pxf file
// association, its extensions written ".ext".
type appxFileType struct {
	Name, DisplayName, ContentType string
	Extensions                     []string
}

// appxLogos are the images the manifest names, by the size they are drawn
// at: the Start menu tile, the taskbar and app list, and the package's own
// logo (Settings, the installer).
var appxLogos = map[string]int{
	"Square150x150Logo.png": 150,
	"Square44x44Logo.png":   44,
	"StoreLogo.png":         50,
}

// appxIdentityName is what Windows takes as a package's Identity Name.
var appxIdentityName = regexp.MustCompile(`^[A-Za-z0-9.-]{3,50}$`)

// appxArch is the package's ProcessorArchitecture: the architecture the
// executable is built for, which `bellui package` takes from GOARCH.
func appxArch() string {
	arch, ok := os.LookupEnv("GOARCH")
	if !ok {
		arch = runtime.GOARCH
	}
	switch arch {
	case "amd64":
		return "x64"
	case "386":
		return "x86"
	}
	return arch // arm64 and arm keep their Go names
}

// appxManifestData is the manifest of the package of r.exe (#1662): the app
// to start, and what manifest.pxf says it opens.
func (r *Releaser) appxManifestData() appxData {
	d := appxData{
		AppID:         encodeXMLString(r.AppID),
		Developer:     encodeXMLString(r.developer),
		DeveloperName: encodeXMLString(r.nameFromCertInfo(r.developer)),
		Name:          encodeXMLString(r.Name),
		Version:       r.combinedVersion(),
		Arch:          appxArch(),
		Executable:    encodeXMLString(filepath.Base(r.exe)),
	}

	used := map[string]bool{}
	for _, assoc := range r.FileAssociations {
		var exts []string
		for _, ext := range assoc.Extensions {
			ext = strings.ToLower(strings.TrimPrefix(ext, "."))
			if ext != "" {
				exts = append(exts, encodeXMLString("."+ext))
			}
		}
		if len(exts) == 0 {
			continue
		}
		// The association's name is Windows' key for it: lowercase, and
		// unique within the package.
		base := appxName(strings.TrimPrefix(exts[0], "."))
		name := base
		for n := 2; used[name]; n++ {
			name = fmt.Sprintf("%s-%d", base, n)
		}
		used[name] = true
		d.FileTypes = append(d.FileTypes, appxFileType{
			Name:        name,
			DisplayName: encodeXMLString(assoc.Description),
			ContentType: encodeXMLString(assoc.MimeType),
			Extensions:  exts,
		})
	}
	for _, scheme := range r.URLSchemes {
		if scheme = strings.ToLower(scheme); scheme != "" {
			d.URLSchemes = append(d.URLSchemes, encodeXMLString(scheme))
		}
	}
	return d
}

// appxName is s with every character a file type association's name cannot
// hold replaced by "-".
func appxName(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			return r
		}
		return '-'
	}, s)
	if s == "" {
		return "file"
	}
	return s
}

// writeAppxPayload fills payload with what the package holds: its manifest,
// the executable and the DLLs `bellui package` put beside it, and the logos
// the manifest names, drawn from the app's icon.
func (r *Releaser) writeAppxPayload(payload string) error {
	manifest, err := os.Create(filepath.Join(payload, "appxmanifest.xml"))
	if err != nil {
		return err
	}
	err = templates.AppxManifestWindows.Execute(manifest, r.appxManifestData())
	if cerr := manifest.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fmt.Errorf("writing the package manifest: %w", err)
	}

	if err := util.CopyExeFile(r.exe, filepath.Join(payload, filepath.Base(r.exe))); err != nil {
		return fmt.Errorf("copying %s into the package: %w", filepath.Base(r.exe), err)
	}
	libs, err := bundleWindowsLibs(r.exe)
	if err != nil {
		return err
	}
	for _, lib := range libs {
		if err := util.CopyExeFile(filepath.Join(filepath.Dir(r.exe), lib), filepath.Join(payload, lib)); err != nil {
			return fmt.Errorf("copying %s into the package: %w", lib, err)
		}
	}

	return writeAppxLogos(r.icon, filepath.Join(payload, "Assets"))
}

// writeAppxLogos draws each of appxLogos from the icon at iconPath into dir.
func writeAppxLogos(iconPath, dir string) error {
	f, err := os.Open(iconPath)
	if err != nil {
		return fmt.Errorf("opening the icon: %w", err)
	}
	icon, _, err := image.Decode(f)
	f.Close()
	if err != nil {
		return fmt.Errorf("decoding the icon %s: %w", iconPath, err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for name, size := range appxLogos {
		out, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		err = png.Encode(out, resize.Resize(uint(size), uint(size), icon, resize.Lanczos3))
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return fmt.Errorf("writing %s: %w", name, err)
		}
	}
	return nil
}
