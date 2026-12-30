// Package lang introduces a translation and localisation API for Bellui applications
//
// # Placeholders
//
// A message names the values it shows in braces, as ICU MessageFormat does:
//
//	lang.L("Hello {Name}", map[string]any{"Name": name})
//
// Values come from a map or a struct's exported fields; methods are not
// called. Pass several values to mix them; the first that has a name fills it:
//
//	lang.L("{Name} sent {Count} files", user, map[string]any{"Count": stats.Count()})
//
// A name the data does not have is left as written; one that only a method of
// the data has is also logged once.
//
// The Go template form "{{.Name}}" is deprecated. It is still filled the same
// way, so source strings written for earlier versions keep working, and each
// spelling is logged once; write "{Name}" instead.
//
// # Translation catalogs
//
// A catalog is a PXF file named [prefix.]locale.pxf, for example
// "translations/base.fr.pxf", holding one messages map keyed by message ID:
//
//	messages = {
//	  "Cancel": "Annuler"
//	  "file.selectedCount": {
//	    one = "{Count} fichier sélectionné"
//	    other = "{Count} fichiers sélectionnés"
//	  }
//	}
//
// A string is the translation. A block holds the plural forms (zero, one,
// two, few, many, other) and may add a description and a hash. The bellui
// translate command creates and updates catalogs from an app's source.
// JSON catalogs are not read.
//
// Since: 1.0
package lang

import (
	"embed"
	"errors"
	"sync"
	"sync/atomic"

	"github.com/jeandeaual/go-locale"
	"github.com/nicksnyder/go-i18n/v2/i18n"

	"github.com/belluikit/bellui/v2"

	"golang.org/x/text/language"
)

var (
	// L is a shortcut to localize a string, similar to the gettext "_" function.
	// More info available on the `Localize` function.
	L = Localize

	// N is a shortcut to localize a string with plural forms, similar to the ngettext function.
	// More info available on the `LocalizePlural` function.
	N = LocalizePlural

	// X is a shortcut to get the localization of a string with specified key, similar to pgettext.
	// More info available on the `LocalizeKey` function.
	X = LocalizeKey

	// XN is a shortcut to get the localization plural form of a string with specified key, similar to npgettext.
	// More info available on the `LocalizePluralKey` function.
	XN = LocalizePluralKey

	bundle     *i18n.Bundle
	localizer  *i18n.Localizer
	currentTag language.Tag // resolved language tag for formatting functions
	// currentTagRTL is isRTLTag(currentTag), kept in step by setCurrentTag:
	// working it out reads the tag's script, which was most of the
	// right-to-left check every label row makes when it lays out (#492).
	currentTagRTL bool
	tagMu         sync.RWMutex
	setupOnce     sync.Once

	// localeOverride records that an explicit locale override is active —
	// [SetLocale] with a non-empty locale, or [SetLocaleForTests]. While set,
	// system locale resolution ([ResolveSystemLocale], and the updateLocalizer
	// runs triggered by AddTranslations*) must not replace the override (#282).
	localeOverride atomic.Bool

	// forcedRTL is what [systemForcesRTL] last answered. It is read again by
	// [ResolveSystemLocale], the toolkit's pickup for changes to the system.
	forcedRTL atomic.Bool

	//go:embed translations
	translations embed.FS
	translated   []language.Tag
)

// Localize asks the translation engine to translate a string, this behaves like the gettext "_" function.
// The string can hold {Name} placeholders, filled from data: a struct with exported fields,
// or a map of string keys to any suitable value.
func Localize(in string, data ...any) string {
	return LocalizeKey(in, in, data...)
}

// LocalizeKey asks the translation engine for the translation with specific ID.
// If it cannot be found then the fallback will be used.
// The string can hold {Name} placeholders, filled from data: a struct with exported fields,
// or a map of string keys to any suitable value.
func LocalizeKey(key, fallback string, data ...any) string {
	d0 := templateData(data)

	ret, err := localize(&i18n.LocalizeConfig{
		DefaultMessage: &i18n.Message{
			ID:    key,
			Other: fallback,
		},
		TemplateData: d0,
	})
	if err != nil {
		bellui.LogError("Translation failure", err)
		return fallbackWithData(key, fallback, d0)
	}
	return ret
}

// LocalizePlural asks the translation engine to translate a string from one of a number of plural forms.
// This behaves like the ngettext function, with the `count` parameter determining the plurality looked up.
// The string can hold {Name} placeholders, filled from data: a struct with exported fields,
// or a map of string keys to any suitable value.
func LocalizePlural(in string, count int, data ...any) string {
	return LocalizePluralKey(in, in, count, data...)
}

// LocalizePluralKey asks the translation engine for the translation with specific ID in plural form.
// This behaves like the npgettext function, with the `count` parameter determining the plurality looked up.
// If it cannot be found then the fallback will be used.
// The string can hold {Name} placeholders, filled from data: a struct with exported fields,
// or a map of string keys to any suitable value.
func LocalizePluralKey(key, fallback string, count int, data ...any) string {
	d0 := templateData(data)

	ret, err := localize(&i18n.LocalizeConfig{
		DefaultMessage: &i18n.Message{
			ID:    key,
			Other: fallback,
		},
		PluralCount:  count,
		TemplateData: d0,
	})
	if err != nil {
		bellui.LogError("Translation failure", err)
		return fallbackWithData(key, fallback, d0)
	}
	return ret
}

// AddTranslations allows an app to load a bundle of translations.
// The language that this relates to will be inferred from the resource name, for example "fr.pxf".
// The data is a PXF translation catalog; a JSON catalog (".json") is an error.
func AddTranslations(r bellui.Resource) error {
	defer updateLocalizer()
	return addLanguage(r.Content(), r.Name())
}

// AddTranslationsForLocale allows an app to load a bundle of translations for a specified locale.
// The data is a PXF translation catalog.
func AddTranslationsForLocale(data []byte, l bellui.Locale) error {
	defer updateLocalizer()
	return addLanguage(data, l.String()+".pxf")
}

// AddTranslationsFS supports adding all translations in one calling using an `embed.FS` setup.
// The `dir` parameter specifies the name or path of the directory containing translation files
// inside this embedded filesystem.
// Each file is a PXF translation catalog named [prefix.]lang.pxf; a JSON
// catalog (".json") is reported as an error and skipped.
func AddTranslationsFS(fs embed.FS, dir string) (retErr error) {
	files, err := fs.ReadDir(dir)
	if err != nil {
		return err
	}

	for _, f := range files {
		name := f.Name()
		data, err := fs.ReadFile(dir + "/" + name)
		if err != nil {
			if retErr == nil {
				retErr = err
			}
			continue
		}

		err = addLanguage(data, name)
		if err != nil {
			if retErr == nil {
				retErr = err
			}
			continue
		}
	}

	updateLocalizer()

	return retErr
}

func addLanguage(data []byte, name string) error {
	// Guard the shared bundle and translated slice against concurrent readers
	// (localize, newLocalizer, closestSupportedLocale) now that SetLocale is a
	// public runtime API.
	if err := checkCatalogName(name); err != nil {
		return err
	}
	tagMu.Lock()
	defer tagMu.Unlock()

	f, err := bundle.ParseMessageFileBytes(data, name)
	if err != nil {
		return err
	}

	translated = append(translated, f.Tag)
	return nil
}

func init() {
	bundle = i18n.NewBundle(language.English)
	bundle.RegisterUnmarshalFunc("pxf", unmarshalCatalog)

	translated = []language.Tag{language.Make("en")} // the first item in this list will be the fallback if none match
	err := AddTranslationsFS(translations, "translations")
	if err != nil {
		bellui.LogError("Error occurred loading built-in translations", err)
	}
}

func fallbackWithData(_, fallback string, data any) string {
	str, _ := parsePlaceholders(fallback).Execute(data)
	return str
}

// SetLocaleForTests overrides the current locale for testing purposes.
// It is exported so that widget tests in other packages can test
// locale-dependent behavior. It should not be called from production code.
//
// The locale counts as an explicit override for the duration of the test, so
// neither a toolkit re-resolve of the system locale ([ResolveSystemLocale]) nor
// an [AddTranslations] call can replace it.
//
// The previous locale — and the previous override state — is automatically
// restored via t.Cleanup when the test (or subtest) finishes, preventing locale
// state from leaking between tests.
func SetLocaleForTests(t interface{ Cleanup(func()) }, locale string) {
	prevTag := getCurrentTag()
	prevLocalizer := getLocalizer()
	prevOverride := localeOverride.Load()
	t.Cleanup(func() {
		setLocalizer(prevLocalizer)
		setCurrentTag(prevTag)
		localeOverride.Store(prevOverride)
	})
	localeOverride.Store(true)
	// Resolve the catalog the way SetLocale does, so a test sees the language
	// a user with this locale would (#342), and keep the full tag for
	// formatting and direction.
	setupLang(closestSupportedLocale([]string{locale}).LanguageString())
	if tag, err := language.Parse(locale); err == nil {
		setCurrentTag(tag)
	}
}

// SetLocale overrides the active locale used for translations, date and number
// formatting, and text direction. Pass a BCP 47 locale tag such as "ar",
// "fr-FR" or "sr-Cyrl-RS"; pass an empty locale to revert to the system locale.
//
// Translations resolve to the closest supported language, while the full tag
// (including region and script) is retained for formatting, [CurrentLocale],
// [IsRTL] and text shaping. Unlike [SystemLocale], subsequent calls to those
// helpers reflect this override.
//
// A non-empty locale also pins the app against later system-locale resolution:
// neither [ResolveSystemLocale] — which the toolkit runs itself on Android once
// the Java runtime is available — nor the localizer rebuild that
// [AddTranslations] and its variants trigger will replace it (translations added
// afterwards are still picked up for the overridden locale). Passing an empty
// locale releases the pin and reverts to tracking the system locale.
//
// When the active locale actually changes and an app is running, every running
// window is re-laid-out and repainted — re-applying locale-derived formatting
// and direction and re-rendering each widget's current text — the way a theme
// change is applied. This follows the same threading rules as
// [bellui.Settings.SetTheme], so call it on the main goroutine. If no app is
// running the new locale simply takes effect for UI built or refreshed
// afterwards.
//
// Note that the relayout repaints existing text but does not re-evaluate the
// [Localize]/[L], [LocalizeKey]/[X] and plural calls that produced it: a widget
// built from a static lang.L("Cancel") keeps the string captured at build time.
// For text that should re-translate on a live language switch, drive it from
// [github.com/belluikit/bellui/v2/data/binding.NewLocalizedString] (or another
// [AddLocaleChangeListener] subscriber) instead of a pre-resolved string.
//
// Since: 1.0
func SetLocale(l bellui.Locale) {
	prev := getCurrentTag()

	if l == "" { // revert to the system locale
		localeOverride.Store(false)
		updateLocalizer()
	} else {
		localeOverride.Store(true)
		setupOnce.Do(initRuntime)
		loc := l.String()
		setupLang(closestSupportedLocale([]string{loc}).LanguageString())
		// Retain the full locale (including region/script) as the current tag so
		// formatting and direction honour it, matching updateLocalizer.
		if tag, err := language.Parse(loc); err == nil {
			setCurrentTag(tag)
		}
	}

	if getCurrentTag() != prev {
		refreshLocaleChange()
	}
}

// ResolveSystemLocale re-runs the operating-system locale lookup and applies
// the result to translations, formatting, collation and text direction. When
// an explicit [SetLocale] (or test) override is active it leaves the locale
// alone, and when the resolved locale actually changes it triggers the same
// running-app relayout and listener notifications as [SetLocale].
//
// On Android it also re-reads the "Force RTL layout direction" developer
// option, which [IsRTLDirection] follows whatever the locale. A change there
// alone triggers the relayout but no locale listener.
//
// It exists for the Android start sequence: this package's initial lookup runs
// during the shared library's global constructor, before the Java runtime is
// attached, so it fails and settles on the English fallback (#282). The
// toolkit calls this itself once the JVM context is available — at app
// creation, again on each foregrounding to pick up a system locale changed
// while the app was backgrounded (the process survives such a change, so
// package init does not run again), and on an in-place configuration change
// (an Android 13+ per-app language change reaches a foregrounded app as
// onConfigurationChanged with no lifecycle transition, #288). Applications do
// not need to call it. Like [SetLocale] it should be called on the main
// goroutine.
//
// Since: 1.0
func ResolveSystemLocale() {
	// Before the override check: the option mirrors an app whatever language
	// the app chose for itself (#1912).
	forced := systemForcesRTL()
	forcedChanged := forcedRTL.Swap(forced) != forced

	prev := getCurrentTag()
	if !localeOverride.Load() {
		updateLocalizer()
	}
	switch {
	case getCurrentTag() != prev:
		refreshLocaleChange() // relays out the windows too
	case forcedChanged:
		refreshWindows()
	}
}

// getCurrentTag returns the current language tag under the read lock.
func getCurrentTag() language.Tag {
	tagMu.RLock()
	defer tagMu.RUnlock()
	return currentTag
}

// setCurrentTag sets the current language tag under the write lock.
func setCurrentTag(tag language.Tag) {
	tagMu.Lock()
	defer tagMu.Unlock()
	currentTag = tag
	currentTagRTL = isRTLTag(tag)
}

// localize runs a translation under the read lock. tagMu guards both the
// localizer pointer (reassigned by SetLocale) and the shared bundle that the
// localizer reads while resolving a message (mutated by AddTranslations), so the
// lock is held for the whole call. It is a read lock: concurrent translations
// proceed in parallel and only block while a writer holds tagMu, which is rare.
//
// A message missing from the user's language is not an error when go-i18n
// fell back to the default language's catalog or to the default message: it
// returns that text together with a MessageNotFoundErr, and a real tag. Only
// a lookup that found nothing at all (tag und) reports the error (#339).
func localize(cfg *i18n.LocalizeConfig) (string, error) {
	msg, _, err := localizeTracked(cfg)
	return msg, err
}

// localizeTracked is localize that also reports whether the message came from
// outside the user's languages (the default language's catalog or the default
// message), for callers that rank a fallback below a match.
//
// go-i18n reports the MessageNotFoundErr of a fallback in preference to a
// failure to execute the fallback template, so a fallback that rendered
// nothing is taken as that failure and keeps its error, as it did before #339.
func localizeTracked(cfg *i18n.LocalizeConfig) (msg string, fellBack bool, err error) {
	cfg.TemplateParser = placeholders
	tagMu.RLock()
	defer tagMu.RUnlock()
	msg, tag, err := localizer.LocalizeWithTag(cfg)
	var notFound *i18n.MessageNotFoundErr
	if errors.As(err, &notFound) && tag != language.Und && msg != "" {
		return msg, true, nil
	}
	return msg, false, err
}

// getLocalizer returns the active localizer under the read lock.
func getLocalizer() *i18n.Localizer {
	tagMu.RLock()
	defer tagMu.RUnlock()
	return localizer
}

// setLocalizer swaps the active localizer under the write lock.
func setLocalizer(l *i18n.Localizer) {
	tagMu.Lock()
	defer tagMu.Unlock()
	localizer = l
}

// newLocalizer builds a localizer for lang under the read lock, since
// i18n.NewLocalizer reads the shared bundle.
func newLocalizer(lang string) *i18n.Localizer {
	tagMu.RLock()
	defer tagMu.RUnlock()
	return i18n.NewLocalizer(bundle, lang)
}

// A utility for setting up languages - available to unit tests for overriding system
func setupLang(lang string) {
	setLocalizer(newLocalizer(lang))
	tag, _ := language.Parse(lang)
	setCurrentTag(tag)
}

// getLocales asks the system for its locales; a test swaps it.
var getLocales = locale.GetLocales

// updateLocalizer Finds the closest translation from the user's locale list and sets it up
func updateLocalizer() {
	setupOnce.Do(initRuntime)

	if localeOverride.Load() {
		// An explicit override is active: rebuild the localizer against the
		// (possibly grown) bundle so newly added translations are picked up,
		// but resolve it for the override tag and leave currentTag alone — the
		// system lookup must not clobber [SetLocale] (#282; previously an
		// AddTranslations* call after SetLocale silently reverted to the
		// system locale).
		setLocalizer(newLocalizer(closestSupportedLocaleForTags([]language.Tag{getCurrentTag()}).LanguageString()))
		return
	}

	if !systemLocalesReady() {
		// English until the system can be asked; see systemLocalesReady.
		applyUserLocales(nil)
		return
	}

	all, err := getLocales()
	if err != nil {
		bellui.LogError("Failed to load user locales", err)
		// A failed lookup still returns a value — on Android a JNI failure
		// comes back as [""], which is not a locale list; parsing it would
		// just log a second, misleading error (#271).
		all = nil
	}
	applyUserLocales(all)
}

// applyUserLocales seats the localizer and the formatting tag from the locale
// list the OS reported. Split out of updateLocalizer so that tests can drive
// the list rather than the machine's own locale (#271).
func applyUserLocales(all []string) {
	tags := parseUserLocales(all)
	if len(tags) == 0 {
		// GetLocales reports an empty list without an error in a C/POSIX
		// locale environment (e.g. LANG=C; pre-rebrand tracker #1148), and a failed or fully
		// unparseable lookup (#271) degrades the same way: English, keeping
		// tags[0] below valid.
		tags = []language.Tag{language.English}
	}
	setupLang(closestSupportedLocaleForTags(tags).LanguageString())
	// Override currentTag with the full system locale (including region) so
	// that formatting functions can use the region for CLDR lookups — the
	// first entry that parsed, not blindly the first entry reported: a
	// malformed leading entry otherwise silently degrades formatting,
	// collation and direction to the matcher's language-only tag (#271).
	setCurrentTag(tags[0])
}
