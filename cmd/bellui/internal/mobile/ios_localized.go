package mobile

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// An iOS app shows a permission prompt's text in the phone's language when
// the app has <lang>.lproj/InfoPlist.strings with that key (bellui#2048).
// manifest.pxf's ios_localized_usage_descriptions holds those texts; the
// build writes each language's file into the Xcode project as a variant of
// one InfoPlist.strings, which Xcode compiles and copies to the app's root
// and signs with the rest of the bundle.

// InfoStringsHeader is the first line of every InfoPlist.strings bellui writes.
const InfoStringsHeader = "/* Written by bellui package from ios_localized_usage_descriptions in manifest.pxf. */"

// iosLanguageTag is what a language's key must look like: a BCP 47 tag of
// letters, digits and hyphens ("de", "pt-BR", "zh-Hans"). It names a folder in
// the app, so nothing else is let through.
var iosLanguageTag = regexp.MustCompile(`^[A-Za-z]{2,8}(-[A-Za-z0-9]{1,8})*$`)

// iosLocalization is one language's InfoPlist.strings in the Xcode project.
type iosLocalization struct {
	// Lang is the language tag, which names the <Lang>.lproj folder.
	Lang string
	// FileRef is its PBXFileReference ID in the project, B5E1F0E1 and the
	// language's index. The template gives the variant group B5E1F0E0… and its
	// Resources build file B5E1F0E2….
	FileRef string
}

// iosLocalizedInfoStrings checks the per-language usage descriptions against
// the app's Info.plist and returns each language's InfoPlist.strings, by
// language, and the project's entries for them, in language order. A key the
// Info.plist lacks is an error: iOS takes the key's presence from Info.plist,
// so a text for it alone would never be shown, and asking for that
// permission would end the app.
func iosLocalizedInfoStrings(infoPlist []byte, loc map[string]map[string]string) (map[string][]byte, []iosLocalization, error) {
	if len(loc) == 0 {
		return nil, nil, nil
	}
	info, err := parsePlist(infoPlist)
	if err != nil {
		return nil, nil, fmt.Errorf("generated Info.plist: %w", err)
	}
	langs := make([]string, 0, len(loc))
	for lang := range loc {
		langs = append(langs, lang)
	}
	sort.Strings(langs)

	files := map[string][]byte{}
	var entries []iosLocalization
	seen := map[string]string{}
	for i, lang := range langs {
		if !iosLanguageTag.MatchString(lang) {
			return nil, nil, fmt.Errorf("ios_localized_usage_descriptions: %q is not a language tag (like de, pt-BR or zh-Hans)", lang)
		}
		// The folders of one app must differ by more than case: the build
		// may run on a case-insensitive disk.
		if other, ok := seen[strings.ToLower(lang)]; ok {
			return nil, nil, fmt.Errorf("ios_localized_usage_descriptions: %s and %s are the same language", other, lang)
		}
		seen[strings.ToLower(lang)] = lang
		texts := loc[lang]
		if len(texts) == 0 {
			return nil, nil, fmt.Errorf("ios_localized_usage_descriptions: %s has no texts", lang)
		}
		for key := range texts {
			if info.get(key) == nil {
				return nil, nil, fmt.Errorf("ios_localized_usage_descriptions: %s translates %s, which the app's Info.plist does not have: add it to ios_usage_descriptions in manifest.pxf (or to ios/Info.plist)", lang, key)
			}
		}
		files[lang] = encodeInfoPlistStrings(texts)
		entries = append(entries, iosLocalization{Lang: lang, FileRef: fmt.Sprintf("B5E1F0E1%016X", i)})
	}
	return files, entries, nil
}

// writeIOSLocalizations writes each language's InfoPlist.strings to
// dir/<lang>.lproj/, dir being the project's main folder, and returns the
// project's entries for them.
func writeIOSLocalizations(dir string, infoPlist []byte, loc map[string]map[string]string) ([]iosLocalization, error) {
	files, locs, err := iosLocalizedInfoStrings(infoPlist, loc)
	if err != nil {
		return nil, err
	}
	pf := make([]projectFile, len(locs))
	for i, l := range locs {
		pf[i] = projectFile{dir + "/" + l.Lang + ".lproj/InfoPlist.strings", files[l.Lang]}
	}
	return locs, writeProjectFiles(pf)
}

// MacLocalizedInfoStrings returns each language's InfoPlist.strings for a macOS
// bundle, by language, checked against the bundle's Info.plist as an iOS app's
// are (bellui#2049). A key only the app's ios/Info.plist has is left out: it is
// an iOS permission the macOS bundle does not declare. appDir is the directory
// of the app's main package.
func MacLocalizedInfoStrings(appDir string, infoPlist []byte, loc map[string]map[string]string) (map[string][]byte, error) {
	if len(loc) == 0 {
		return nil, nil
	}
	info, err := parsePlist(infoPlist)
	if err != nil {
		return nil, fmt.Errorf("generated Info.plist: %w", err)
	}
	ios, err := readIOSFragment(appDir, iosInfoPlistFragment)
	if err != nil {
		return nil, err
	}
	mac := make(map[string]map[string]string, len(loc))
	for lang, texts := range loc {
		kept := make(map[string]string, len(texts))
		for key, text := range texts {
			if info.get(key) == nil && ios != nil && ios.get(key) != nil {
				continue
			}
			kept[key] = text
		}
		if len(kept) > 0 || len(texts) == 0 {
			mac[lang] = kept
		}
	}
	files, _, err := iosLocalizedInfoStrings(infoPlist, mac)
	return files, err
}

// encodeInfoPlistStrings writes texts as a .strings file, by key, in UTF-8.
func encodeInfoPlistStrings(texts map[string]string) []byte {
	keys := make([]string, 0, len(texts))
	for k := range texts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString(InfoStringsHeader + "\n")
	for _, k := range keys {
		fmt.Fprintf(&b, "%s = %s;\n", quoteStringsValue(k), quoteStringsValue(texts[k]))
	}
	return []byte(b.String())
}

// quoteStringsValue quotes s for a .strings file: backslash and double quote
// escaped, and control characters written as escapes, so a text cannot end
// its string or the file's line.
func quoteStringsValue(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, `\U%04x`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
