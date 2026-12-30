package widget

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/test"
)

func TestFontPicker_Creation(t *testing.T) {
	families := []FontFamily{{Name: "Arial"}, {Name: "Roboto"}}
	config := FontPickerConfig{Family: "Roboto", Size: 16, Weight: bellui.WeightNormal}
	fp := NewFontPicker(config, families, nil)

	assert.NotNil(t, fp)
	assert.Equal(t, "Roboto", fp.config.Family)
	assert.Equal(t, 16.0, fp.config.Size)
	assert.Equal(t, bellui.WeightNormal, fp.config.Weight)
	assert.NotNil(t, fp.familySelect)
	assert.NotNil(t, fp.sizeSpinBox)
	assert.NotNil(t, fp.weightSelect)
	assert.NotNil(t, fp.boldBtn)
	assert.NotNil(t, fp.italicBtn)
	assert.NotNil(t, fp.underlineBtn)
	assert.NotNil(t, fp.previewLines[0])
}

func TestFontPicker_DefaultSize(t *testing.T) {
	fp := NewFontPicker(FontPickerConfig{}, nil, nil)
	assert.Equal(t, 14.0, fp.config.Size, "Default size should be 14")
}

func TestFontPicker_SetConfig(t *testing.T) {
	fp := NewFontPicker(FontPickerConfig{Size: 12}, nil, nil)
	w := test.NewTempWindow(t, fp)
	_ = w

	fp.SetConfig(FontPickerConfig{
		Family: "Arial",
		Size:   24,
		Weight: bellui.WeightBold,
		Bold:   true,
		Italic: true,
	})

	assert.Equal(t, "Arial", fp.config.Family)
	assert.Equal(t, 24.0, fp.config.Size)
	assert.Equal(t, bellui.WeightBold, fp.config.Weight)
	assert.True(t, fp.config.Bold)
	assert.True(t, fp.config.Italic)
}

func TestFontPicker_FamilySelect(t *testing.T) {
	families := []FontFamily{{Name: "Arial"}, {Name: "Roboto"}, {Name: "Courier"}}
	var received FontPickerConfig
	fp := NewFontPicker(FontPickerConfig{Size: 14}, families, func(c FontPickerConfig) {
		received = c
	})
	w := test.NewTempWindow(t, fp)
	_ = w

	fp.familySelect.SetSelected("Courier")
	assert.Equal(t, "Courier", fp.config.Family)
	assert.Equal(t, "Courier", received.Family)
}

func TestFontPicker_SizeChange(t *testing.T) {
	var received FontPickerConfig
	fp := NewFontPicker(FontPickerConfig{Size: 14}, nil, func(c FontPickerConfig) {
		received = c
	})
	w := test.NewTempWindow(t, fp)
	_ = w

	fp.sizeSpinBox.SetValue(24)
	assert.Equal(t, 24.0, fp.config.Size)
	assert.Equal(t, 24.0, received.Size)
}

func TestFontPicker_WeightSelect(t *testing.T) {
	var received FontPickerConfig
	fp := NewFontPicker(FontPickerConfig{Size: 14}, nil, func(c FontPickerConfig) {
		received = c
	})
	w := test.NewTempWindow(t, fp)
	_ = w

	fp.weightSelect.SetSelected("Bold")
	assert.Equal(t, bellui.WeightBold, fp.config.Weight)
	assert.True(t, fp.config.Bold, "Bold should auto-activate when weight >= SemiBold")
	assert.Equal(t, bellui.WeightBold, received.Weight)
}

func TestFontPicker_WeightSelectLight(t *testing.T) {
	fp := NewFontPicker(FontPickerConfig{Size: 14, Weight: bellui.WeightBold, Bold: true}, nil, nil)
	w := test.NewTempWindow(t, fp)
	_ = w

	fp.weightSelect.SetSelected("Light")
	assert.Equal(t, bellui.WeightLight, fp.config.Weight)
	assert.False(t, fp.config.Bold, "Bold should deactivate when weight < SemiBold")
}

func TestFontPicker_BoldToggle(t *testing.T) {
	fp := NewFontPicker(FontPickerConfig{Size: 14}, nil, nil)
	w := test.NewTempWindow(t, fp)
	_ = w

	assert.False(t, fp.config.Bold)
	test.Tap(fp.boldBtn)
	assert.True(t, fp.config.Bold)
	assert.Equal(t, bellui.WeightBold, fp.config.Weight)

	test.Tap(fp.boldBtn)
	assert.False(t, fp.config.Bold)
	assert.Equal(t, bellui.WeightNormal, fp.config.Weight)
}

func TestFontPicker_ItalicToggle(t *testing.T) {
	fp := NewFontPicker(FontPickerConfig{Size: 14}, nil, nil)
	w := test.NewTempWindow(t, fp)
	_ = w

	assert.False(t, fp.config.Italic)
	test.Tap(fp.italicBtn)
	assert.True(t, fp.config.Italic)

	test.Tap(fp.italicBtn)
	assert.False(t, fp.config.Italic)
}

func TestFontPicker_UnderlineToggle(t *testing.T) {
	fp := NewFontPicker(FontPickerConfig{Size: 14}, nil, nil)
	w := test.NewTempWindow(t, fp)
	_ = w

	assert.False(t, fp.config.Underline)
	test.Tap(fp.underlineBtn)
	assert.True(t, fp.config.Underline)

	test.Tap(fp.underlineBtn)
	assert.False(t, fp.config.Underline)
}

func TestFontPicker_BoldWeightSync(t *testing.T) {
	fp := NewFontPicker(FontPickerConfig{Size: 14}, nil, nil)
	w := test.NewTempWindow(t, fp)
	_ = w

	// Selecting SemiBold should activate bold
	fp.weightSelect.SetSelected("SemiBold")
	assert.True(t, fp.config.Bold)
	assert.Equal(t, ButtonStyleFilledTonal, fp.boldBtn.style)

	// Selecting Normal should deactivate bold
	fp.weightSelect.SetSelected("Normal")
	assert.False(t, fp.config.Bold)
	assert.Equal(t, ButtonStyleOutlined, fp.boldBtn.style)
}

func TestFontPicker_OnChanged(t *testing.T) {
	callCount := 0
	fp := NewFontPicker(FontPickerConfig{Size: 14}, nil, func(c FontPickerConfig) {
		callCount++
	})
	w := test.NewTempWindow(t, fp)
	_ = w

	test.Tap(fp.boldBtn)
	assert.Equal(t, 1, callCount)

	test.Tap(fp.italicBtn)
	assert.Equal(t, 2, callCount)

	fp.sizeSpinBox.SetValue(20)
	assert.Equal(t, 3, callCount)
}

func TestFontPicker_SystemFontsDoNotNotifyOnLoad(t *testing.T) {
	test.NewTempApp(t)
	const family = "Example Font"
	var fp *FontPicker
	var changes []FontPickerConfig
	bellui.DoAndWait(func() {
		fp = NewFontPickerWithSystemFonts(FontPickerConfig{Family: family}, func(config FontPickerConfig) {
			changes = append(changes, config)
		})
	})
	t.Cleanup(func() { fp.cancelled.Store(true) })

	require.Eventually(t, func() bool {
		var loaded bool
		bellui.DoAndWait(func() { loaded = fp.familySelect.placeHolder == fontPickerFamilyPlaceHolder() })
		return loaded
	}, 5*time.Second, 5*time.Millisecond)
	assert.Empty(t, changes, "loading system fonts is not a user edit")
	assert.Equal(t, family, fp.familySelect.selected)

	bellui.DoAndWait(func() { test.Tap(fp.underlineBtn) })
	require.Len(t, changes, 1)
	assert.True(t, changes[0].Underline)
}

func TestFontPickerConfig_TextStyle(t *testing.T) {
	config := FontPickerConfig{
		Bold:      true,
		Italic:    true,
		Underline: true,
		Weight:    bellui.WeightBold,
	}

	style := config.TextStyle()
	assert.True(t, style.Bold)
	assert.True(t, style.Italic)
	assert.True(t, style.Underline)
	assert.Equal(t, bellui.WeightBold, style.ResolvedWeight())
}

func TestFontPicker_Disable(t *testing.T) {
	fp := NewFontPicker(FontPickerConfig{Size: 14}, nil, nil)
	w := test.NewTempWindow(t, fp)
	_ = w

	fp.Disable()
	assert.True(t, fp.Disabled())
	assert.True(t, fp.familySelect.Disabled())
	assert.True(t, fp.sizeSpinBox.Disabled())
	assert.True(t, fp.weightSelect.Disabled())
	assert.True(t, fp.boldBtn.Disabled())

	fp.Enable()
	assert.False(t, fp.Disabled())
	assert.False(t, fp.familySelect.Disabled())
}

func TestFontPicker_SetFamilies(t *testing.T) {
	fp := NewFontPicker(FontPickerConfig{Size: 14, Family: "Roboto"}, nil, nil)
	w := test.NewTempWindow(t, fp)
	_ = w

	fp.SetFamilies([]FontFamily{{Name: "Arial"}, {Name: "Helvetica"}, {Name: "Roboto"}})
	assert.Equal(t, 3, len(fp.familySelect.options))
	assert.Equal(t, "Roboto", fp.familySelect.selected)
}

func TestFontPicker_PreviewUpdates(t *testing.T) {
	fp := NewFontPicker(FontPickerConfig{Size: 14}, nil, nil)
	w := test.NewTempWindow(t, fp)
	_ = w

	test.Tap(fp.boldBtn)
	assert.True(t, fp.previewLines[0].TextStyle().Bold)
	assert.Equal(t, float32(14), fp.previewLines[0].TextSize())

	test.Tap(fp.italicBtn)
	assert.True(t, fp.previewLines[0].TextStyle().Italic)

	fp.sizeSpinBox.SetValue(32)
	assert.Equal(t, float32(32), fp.previewLines[0].TextSize())
}

func TestShowFontPickerPopup(t *testing.T) {
	w := test.NewTempWindow(t, NewLabel(""))
	var received FontPickerConfig
	called := false

	ShowFontPickerPopup(
		FontPickerConfig{Size: 16, Family: "Test"},
		[]FontFamily{{Name: "Test"}, {Name: "Other"}},
		func(c FontPickerConfig) {
			called = true
			received = c
		},
		w.Canvas(),
	)

	// Popup should be visible on the canvas overlay
	assert.NotNil(t, w.Canvas().Overlays().Top())

	// Find and tap OK button by searching the overlay
	pop := w.Canvas().Overlays().Top().(*PopUp)
	assert.NotNil(t, pop)

	// The popup content is a container with [picker, buttons]
	// We can verify it's showing by checking the overlay
	pop.Hide()
	assert.Nil(t, w.Canvas().Overlays().Top())

	_ = received
	_ = called
}

// loadFakeSystemFamilies gives fp two system families, as the font scan
// would: "Full" has a bold and an italic file, "Plain" has neither. The paths
// do not exist; the preview then draws with the default font.
func loadFakeSystemFamilies(fp *FontPicker) {
	fp.applySystemFamilies(
		[]string{"Full", "Plain"},
		map[string]string{"Full": "/nonexistent/full.ttf", "Plain": "/nonexistent/plain.ttf"},
		map[string]string{"Full": "/nonexistent/full-bold.ttf"},
		map[string]string{"Full": "/nonexistent/full-italic.ttf"},
		map[string]string{},
	)
}

// newSystemFontPicker is a picker with system fonts that are never scanned:
// the test loads its families with loadFakeSystemFamilies.
func newSystemFontPicker(t *testing.T, config FontPickerConfig, changed func(FontPickerConfig)) *FontPicker {
	t.Helper()
	fp := &FontPicker{
		config:      config,
		onChanged:   changed,
		fontCache:   make(map[string]bellui.Resource),
		familyFiles: make(map[string]string),
	}
	fp.ExtendBaseWidget(fp)
	fp.setupUI()
	test.NewTempWindow(t, fp)
	return fp
}

// A disabled picker keeps Bold and Italic disabled when the fonts load and
// when the config is set, although the family has both styles (#1916).
func TestFontPicker_DisabledStaysDisabledThroughLoadAndSetConfig(t *testing.T) {
	var changes []FontPickerConfig
	fp := newSystemFontPicker(t, FontPickerConfig{Family: "Full", Size: 14}, func(c FontPickerConfig) {
		changes = append(changes, c)
	})
	fp.Disable()

	loadFakeSystemFamilies(fp)
	assert.True(t, fp.boldBtn.Disabled(), "Bold after the load")
	assert.True(t, fp.italicBtn.Disabled(), "Italic after the load")

	fp.SetConfig(FontPickerConfig{Family: "Full", Size: 14})
	assert.True(t, fp.boldBtn.Disabled(), "Bold after SetConfig")
	assert.True(t, fp.italicBtn.Disabled(), "Italic after SetConfig")

	test.Tap(fp.boldBtn)
	assert.False(t, fp.config.Bold, "a tap on a disabled Bold changes nothing")
	assert.Empty(t, changes)

	fp.Enable()
	assert.False(t, fp.boldBtn.Disabled(), "Bold once enabled, the family has it")
	assert.False(t, fp.italicBtn.Disabled(), "Italic once enabled, the family has it")
}

// Enabling the picker does not enable a style the family has no file for
// (#1916).
func TestFontPicker_EnableKeepsMissingStylesDisabled(t *testing.T) {
	fp := newSystemFontPicker(t, FontPickerConfig{Family: "Plain", Size: 14}, nil)
	loadFakeSystemFamilies(fp)
	require.True(t, fp.boldBtn.Disabled())

	fp.Disable()
	fp.Enable()
	assert.True(t, fp.boldBtn.Disabled(), "Bold after Disable and Enable")
	assert.True(t, fp.italicBtn.Disabled(), "Italic after Disable and Enable")
	assert.False(t, fp.underlineBtn.Disabled(), "Underline does not depend on the family")

	test.Tap(fp.boldBtn)
	assert.False(t, fp.config.Bold)
}

// The buttons follow the family after the load; without the sync there,
// they keep the state they had before the families were known (#1916).
func TestFontPicker_LoadSyncsStyleButtons(t *testing.T) {
	fp := newSystemFontPicker(t, FontPickerConfig{Family: "Plain", Size: 14}, nil)
	require.False(t, fp.boldBtn.Disabled(), "before the load nothing is known about the family")

	loadFakeSystemFamilies(fp)
	assert.True(t, fp.boldBtn.Disabled())
	assert.True(t, fp.italicBtn.Disabled())
}

// A style the family has no file for stays in the config, through the load,
// SetConfig and the user's pick of a family; only its button is disabled.
// Decided by the owner on #1916.
func TestFontPicker_MissingStyleStaysInConfig(t *testing.T) {
	var changes []FontPickerConfig
	config := FontPickerConfig{Family: "Plain", Size: 14, Weight: bellui.WeightBold, Bold: true, Italic: true}
	fp := newSystemFontPicker(t, config, func(c FontPickerConfig) {
		changes = append(changes, c)
	})

	loadFakeSystemFamilies(fp)
	assert.Equal(t, config, fp.config, "the load")
	assert.True(t, fp.boldBtn.Disabled())
	assert.True(t, fp.italicBtn.Disabled())
	assert.Equal(t, ButtonStyleFilledTonal, fp.boldBtn.style, "the button still shows Bold is on")
	assert.Empty(t, changes, "the load reports nothing")

	fp.SetConfig(config)
	assert.Equal(t, config, fp.config, "SetConfig")
	assert.True(t, fp.boldBtn.Disabled())

	fp.familySelect.SetSelected("Full")
	require.Len(t, changes, 1)
	assert.True(t, changes[0].Bold, "Bold is back with a family that has it")
	assert.True(t, changes[0].Italic)
	assert.False(t, fp.boldBtn.Disabled())

	fp.familySelect.SetSelected("Plain")
	require.Len(t, changes, 2)
	assert.True(t, changes[1].Bold, "picking a family without bold keeps Bold")
	assert.True(t, changes[1].Italic, "picking a family without italic keeps Italic")
	assert.True(t, fp.boldBtn.Disabled())
	assert.True(t, fp.italicBtn.Disabled())
}

// SetFamilies restores the selection without reporting a change or adding
// the family to the recent fonts (#1916).
func TestFontPicker_SetFamiliesIsNotAPick(t *testing.T) {
	var changes []FontPickerConfig
	fp := NewFontPicker(FontPickerConfig{Size: 14, Family: "Sans"}, nil, func(c FontPickerConfig) {
		changes = append(changes, c)
	})
	test.NewTempWindow(t, fp)

	fp.SetFamilies([]FontFamily{{Name: "Sans"}, {Name: "Serif"}})
	assert.Equal(t, "Sans", fp.familySelect.selected)
	assert.Empty(t, changes)
	assert.Empty(t, fp.recentFonts)

	fp.familySelect.SetSelected("Serif")
	require.Len(t, changes, 1, "a user's pick still reports")
	assert.Equal(t, []string{"Serif"}, fp.recentFonts)
}
