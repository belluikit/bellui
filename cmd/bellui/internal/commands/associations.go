package commands

import (
	"log"
	"path/filepath"
	"strings"

	"github.com/belluikit/bellui/cmd/bellui/v2/internal/mobile"
)

// warnDroppedAssociations says which file associations the package will not
// carry. Linux, BSD, Android and iOS route files by MIME type, so an
// association without one is left out there; macOS and Windows go by its
// extensions (#1661). An app that declares what it opens itself, in its own
// AndroidManifest.xml or ios/Info.plist, has chosen and is not warned.
func (p *Packager) warnDroppedAssociations() {
	target := p.os
	switch {
	case target == "linux", target == "openbsd", target == "freebsd", target == "netbsd":
	case target == "android", strings.HasPrefix(target, "android/"):
		target = "android"
		if util.Exists(filepath.Join(p.srcDir, "AndroidManifest.xml")) {
			return
		}
	case target == "ios", target == "iossimulator":
		if mobile.DeclaresIOSDocumentTypes(p.srcDir) {
			return
		}
	default:
		return
	}
	for _, assoc := range p.FileAssociations {
		if assoc.MimeType != "" {
			continue
		}
		name := strings.Join(assoc.Extensions, ", ")
		if name == "" {
			name = assoc.Description
		}
		log.Printf("The file association for %q has no mime_type, so the %s package leaves it out "+
			"and the system will not offer the app for those files. Set mime_type in manifest.pxf.", name, target)
	}
}
