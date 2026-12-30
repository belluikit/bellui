package widget

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/test"
)

// The font picker's words follow the app's language (#1750): the popup's
// buttons, the weight names, the family placeholder, the toggles' accessible
// names and the preview sample.
func TestFontPicker_FollowsLocale(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "de-DE")

	var received FontPickerConfig
	w := test.NewTempWindow(t, NewLabel(""))
	ShowFontPickerPopup(FontPickerConfig{Size: 14}, []FontFamily{{Name: "Test"}},
		func(c FontPickerConfig) { received = c }, w.Canvas())
	pop := w.Canvas().Overlays().Top().(*PopUp)
	content := pop.content.(*bellui.Container)
	fp := content.Objects()[0].(*FontPicker)
	buttons := content.Objects()[1].(*bellui.Container)
	cancel, ok := buttons.Objects()[1].(*Button), buttons.Objects()[2].(*Button)
	assert.Equal(t, "Abbrechen", cancel.text)
	assert.Equal(t, "OK", ok.text)

	assert.Equal(t, []string{
		"Dünn", "Extraleicht", "Leicht", "Normal", "Mittel",
		"Halbfett", "Fett", "Extrafett", "Schwarz",
	}, fp.weightSelect.options)
	assert.Equal(t, "Normal", fp.weightSelect.selected)
	assert.Equal(t, "Schriftfamilie", fp.familySelect.placeHolder)
	assert.Equal(t, "Schriften werden geladen…", fontPickerLoadingPlaceHolder(),
		"the placeholder shown while system fonts load")
	for btn, want := range map[*Button]string{
		fp.boldBtn: "Fett", fp.italicBtn: "Kursiv", fp.underlineBtn: "Unterstrichen",
	} {
		node, found := core.SnapshotAccessible(btn)
		require.True(t, found)
		assert.Equal(t, want, node.Label)
	}
	assert.Equal(t, "B", fp.boldBtn.text, "the toggle keeps the Latin letter")

	// A translated name is read back as its weight.
	fp.weightSelect.SetSelected("Halbfett")
	assert.Equal(t, bellui.WeightSemiBold, fp.config.Weight)
	assert.True(t, fp.config.Bold)
	test.Tap(fp.boldBtn) // off: the weight drops to Normal
	assert.Equal(t, "Normal", fp.weightSelect.selected)

	assert.True(t, strings.HasPrefix(previewText(fp), "Victor jagt"), previewText(fp))

	test.Tap(ok)
	assert.Equal(t, bellui.WeightNormal, received.Weight)
}

// A weight the list does not name shows as Normal and leaves the config
// alone, as it did when the select was matched by English text.
func TestFontPicker_UnnamedWeightShowsNormal(t *testing.T) {
	test.NewTempApp(t)
	fp := NewFontPicker(FontPickerConfig{Size: 14, Weight: 350}, nil, nil)
	assert.Equal(t, "Normal", fp.weightSelect.selected)
	assert.Equal(t, bellui.TextWeight(350), fp.config.Weight)
}

// The select reads a choice back by its text's index, so two weights with
// the same name in one language would make the second unreachable. Every
// bundled catalog names nine different weights, and names each one.
func TestFontPicker_WeightNamesDistinctInEveryCatalog(t *testing.T) {
	test.NewTempApp(t)
	entries, err := os.ReadDir("../lang/translations")
	require.NoError(t, err)
	english := weightOptions()
	seen := 0
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, "base.") || !strings.HasSuffix(name, ".pxf") {
			continue
		}
		locale := strings.ReplaceAll(strings.TrimSuffix(strings.TrimPrefix(name, "base."), ".pxf"), "_", "-")
		t.Run(locale, func(t *testing.T) {
			lang.SetLocaleForTests(t, locale)
			opts := weightOptions()
			distinct := map[string]bool{}
			for _, o := range opts {
				distinct[o] = true
			}
			assert.Len(t, distinct, len(weightNames), "%v", opts)
			if locale != "en" {
				assert.NotEqual(t, english, opts, "the catalog has no weight names")
			}
		})
		seen++
	}
	assert.Equal(t, 15, seen, "bundled catalogs found")
}

func previewText(fp *FontPicker) string {
	var parts []string
	for _, l := range fp.previewLines {
		if l.Text() != "" {
			parts = append(parts, l.Text())
		}
	}
	return strings.Join(parts, " ")
}
