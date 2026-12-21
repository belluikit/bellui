package metadata

// BelluiApp describes the top level metadata for building a bellui application.
// It is serialized to and from the manifest.pxf file via the textual PXF format;
// the wire schema lives in belluiapppb/belluiapp.proto and the mapping in convert.go.
type BelluiApp struct {
	Website      string
	Description  string
	Details      AppDetails
	AdaptiveIcon *AdaptiveIcon

	Development map[string]string
	Release     map[string]string
	Source      *AppSource
	CanOpen     *CanOpen
	LinuxAndBSD *LinuxAndBSD
	Languages   []string
	Migrations  map[string]bool
}

// AppDetails describes the build information, this group may be OS or arch specific
type AppDetails struct {
	Icon     string
	Name, ID string
	Version  string
	Build    int

	// FileAssociations declares document types that this application can open.
	// The packaging metadata emitted from these entries is what asks the OS to
	// route matching files to the app (macOS CFBundleDocumentTypes, Android
	// ACTION_VIEW intent-filters, Linux desktop MimeType, Windows registry).
	FileAssociations []FileAssociation

	// URLSchemes declares custom URL schemes (without the "://") that this
	// application registers as a handler for, e.g. "myapp" for myapp://open.
	URLSchemes []string

	// IOSUsageDescriptions maps iOS Info.plist usage-description keys (e.g.
	// "NSCameraUsageDescription") to the purpose string the system shows in the
	// permission prompt. The packaging tool injects these into the generated
	// Info.plist for `bellui package -os ios`; iOS rejects an app that prompts for
	// a permission without its usage string. Ignored on other platforms.
	IOSUsageDescriptions map[string]string

	// AssociatedDomains declares the domains this app is associated with, without
	// the "applinks:" prefix (e.g. "example.com"). On iOS the packaging tool emits
	// an Associated Domains entitlement so tapped https://<domain>/… links
	// (Universal Links) route to the app.
	AssociatedDomains []string

	// IOSLocalizedUsageDescriptions are the usage descriptions in other
	// languages: language tag ("de", "pt-BR", "zh-Hans") to Info.plist key to
	// text. The packaging tool writes each language's texts to
	// <lang>.lproj/InfoPlist.strings in an iOS app, where iOS reads the text for
	// the phone's language; a language without a key shows the Info.plist text.
	// Every key must also be in the app's Info.plist, from IOSUsageDescriptions
	// or the app's ios/Info.plist. Ignored on other platforms.
	IOSLocalizedUsageDescriptions map[string]map[string]string
}

// FileAssociation declares a single document type that the application can open.
// It maps to per-platform handler metadata emitted by the packaging commands.
type FileAssociation struct {
	// Extensions is the set of file extensions, without the leading dot, that
	// belong to this type (e.g. ["txt", "md"]).
	Extensions []string
	// MimeType is the canonical MIME type for this document type, e.g. "text/plain".
	// Linux, BSD, Android and iOS route files by it: an association without one is
	// left out of those packages, and packaging says so.
	MimeType string
	// Description is a human readable name for the type, e.g. "Text Document".
	Description string
	// Role is the macOS CFBundleTypeRole for the type: one of "Editor", "Viewer",
	// "Shell" or "None". Defaults to "Editor" when empty. Ignored on other platforms.
	Role string
	// Icon is an optional per-type icon file. Ignored where the platform has no
	// per-document-type icon slot.
	Icon string
}

type AdaptiveIcon struct {
	Foreground string
	Background string
	Monochrome string
}

type AppSource struct {
	Repo, Dir string
}

// LinuxAndBSD describes specific metadata for desktop files on Linux and BSD.
type LinuxAndBSD struct {
	GenericName string
	Categories  []string
	Comment     string
	Keywords    []string
	ExecParams  string

	// CEFLocales are the languages the bundled web engine keeps, by Chromium's
	// locale name ("de", "pt-BR"). Empty keeps them all, and en-US is always
	// kept. A user of any other language gets the engine's own text in English,
	// and web pages are told the user's language is en-US.
	CEFLocales []string
}

// CanOpen represents a selection of file types (mime etc) that this application can open.
type CanOpen struct {
	MimeTypes string
}
