package widget

import (
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/painter"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
)

var (
	_ core.Widget      = (*FontPicker)(nil)
	_ core.Disableable = (*FontPicker)(nil)
)

const fontPickerMaxLines = 3

// fontPickerPreviewText is the sample the preview draws. It follows the app's
// language, because what a preview shows is whether the font covers that
// language's letters: an English pangram says nothing about a font chosen for
// Greek or Czech. A catalog without the key shows the English sentence.
func fontPickerPreviewText() string {
	return lang.X("font_picker.preview", "The quick brown fox jumps over the lazy dog")
}

// FontFamily represents a selectable font family.
type FontFamily struct {
	Name     string          // Display name
	Resource bellui.Resource // Font file bytes (nil = resolve from system at preview time)
}

// FontPickerConfig holds the current font selection state.
type FontPickerConfig struct {
	Family    string
	Size      float64
	Weight    bellui.TextWeight
	Bold      bool
	Italic    bool
	Underline bool
}

// TextStyle converts the config to a bellui.TextStyle.
func (c FontPickerConfig) TextStyle() bellui.TextStyle {
	s := bellui.TextStyle{
		Bold:      c.Bold,
		Italic:    c.Italic,
		Underline: c.Underline,
	}
	if c.Weight > 0 {
		s.Weight = bellui.Ptr(c.Weight)
	}
	return s
}

const (
	fontPickerMinSize = 1
	fontPickerMaxSize = 200
)

// inRange is c with a size the picker has: 14 for none, and otherwise the
// nearest.
func (c FontPickerConfig) inRange() FontPickerConfig {
	if c.Size <= 0 {
		c.Size = 14
	}
	c.Size = min(max(c.Size, fontPickerMinSize), fontPickerMaxSize)
	return c
}

// weightNames lists the weight select's options in order: the catalog key and
// English name each is shown by, and the weight it stands for. The select
// shows translated names, so a choice is read back by its index, never by its
// text.
var weightNames = []struct {
	key, name string
	weight    bellui.TextWeight
}{
	{"font_picker.weight.thin", "Thin", bellui.WeightThin},
	{"font_picker.weight.extra_light", "ExtraLight", bellui.WeightExtraLight},
	{"font_picker.weight.light", "Light", bellui.WeightLight},
	{"font_picker.weight.normal", "Normal", bellui.WeightNormal},
	{"font_picker.weight.medium", "Medium", bellui.WeightMedium},
	{"font_picker.weight.semi_bold", "SemiBold", bellui.WeightSemiBold},
	{"font_picker.weight.bold", "Bold", bellui.WeightBold},
	{"font_picker.weight.extra_bold", "ExtraBold", bellui.WeightExtraBold},
	{"font_picker.weight.black", "Black", bellui.WeightBlack},
}

// weightNormalIndex is where weightNames holds [bellui.WeightNormal], the
// option shown for a weight the list does not name.
const weightNormalIndex = 3

// weightOptions returns the weight names in the app's language.
func weightOptions() []string {
	opts := make([]string, len(weightNames))
	for i, wn := range weightNames {
		opts[i] = lang.X(wn.key, wn.name)
	}
	return opts
}

// weightFromIndex returns the weight at option index i, and
// [bellui.WeightNormal] when nothing is selected.
func weightFromIndex(i int) bellui.TextWeight {
	if i < 0 || i >= len(weightNames) {
		return bellui.WeightNormal
	}
	return weightNames[i].weight
}

// indexFromWeight returns the option index for w, and the Normal option's
// for a weight the list does not name.
func indexFromWeight(w bellui.TextWeight) int {
	for i, wn := range weightNames {
		if wn.weight == w {
			return i
		}
	}
	return weightNormalIndex
}

// FontPicker is a composite widget for selecting font family, size, weight, and style.
//
// The Bold and Italic buttons are disabled for a system family that has no
// bold or italic file. The picker never takes such a style out of [Config]: it
// stays set, and comes back into effect when a family that has it is picked.
type FontPicker struct {
	DisableableWidget

	config   FontPickerConfig
	families []FontFamily // nil for the system's

	onChanged        func(FontPickerConfig)
	changedListeners listen.List[func(FontPickerConfig)]

	familySelect *SearchSelect
	sizeSpinBox  *SpinBox
	weightSelect *Select
	boldBtn      *Button
	italicBtn    *Button
	underlineBtn *Button

	// Preview: up to 3 canvas.Text lines in a fixed-height container.
	previewLines [fontPickerMaxLines]*canvas.Text
	previewBox   *bellui.Container
	content      *bellui.Container

	fontCacheMu sync.RWMutex
	fontCache   map[string]bellui.Resource

	// familyFiles maps family name -> filesystem paths per variant
	familyFiles           map[string]string
	familyBoldFiles       map[string]string
	familyItalicFiles     map[string]string
	familyBoldItalicFiles map[string]string

	// recentFonts tracks recently selected font families for the preferred section.
	recentFonts []string

	cancelled    atomic.Bool // the picker is not shown, or has no use for the system's fonts
	loading      bool        // the system's fonts are still to come
	settingValue bool
}

// NewFontPicker creates a font picker with an explicit font family list.
func NewFontPicker(config FontPickerConfig, families []FontFamily, changed func(FontPickerConfig)) *FontPicker {
	fp := &FontPicker{
		config:    config.inRange(),
		families:  slices.Clone(families),
		onChanged: changed,
		fontCache: make(map[string]bellui.Resource),
	}
	fp.ExtendBaseWidget(fp)
	fp.setupUI()
	return fp
}

// NewFontPickerWithSystemFonts creates a font picker that enumerates system fonts.
// The font list loads asynchronously.
func NewFontPickerWithSystemFonts(config FontPickerConfig, changed func(FontPickerConfig)) *FontPicker {
	fp := &FontPicker{
		config:                config.inRange(),
		onChanged:             changed,
		fontCache:             make(map[string]bellui.Resource),
		familyFiles:           make(map[string]string),
		familyBoldFiles:       make(map[string]string),
		familyItalicFiles:     make(map[string]string),
		familyBoldItalicFiles: make(map[string]string),
	}
	fp.ExtendBaseWidget(fp)
	fp.setupUI()
	fp.loadSystemFontsAsync()
	return fp
}

// Config is the font picked.
//
// Since: 2.0
func (fp *FontPicker) Config() FontPickerConfig {
	own.Check()
	return fp.config
}

// SetConfig picks a font and shows it in every control. A size of zero is 14, and
// any other is kept between 1 and 200. It reports the change as the user's own
// does. [FontPicker.SetConfigSilently] doesn't.
//
// Since: 2.0
func (fp *FontPicker) SetConfig(config FontPickerConfig) {
	if fp.setConfig(config) {
		fp.fireChanged()
	}
}

// SetConfigSilently is SetConfig without a report: no handler or listener is called.
//
// Since: 2.0
func (fp *FontPicker) SetConfigSilently(config FontPickerConfig) {
	fp.setConfig(config)
}

func (fp *FontPicker) setConfig(config FontPickerConfig) (changed bool) {
	own.Check()
	config = config.inRange()
	if fp.config == config {
		return false
	}
	fp.config = config
	if fp.content != nil {
		fp.syncControls()
	}
	fp.stateChanged(tree.Layout)
	return true
}

// Families is the fonts to pick from that the app gave, or nil. It is a copy.
//
// Since: 2.0
func (fp *FontPicker) Families() []FontFamily {
	own.Check()
	return slices.Clone(fp.families)
}

// SetFamilies sets the fonts to pick from, in place of those there were, the
// system's too. It leaves [FontPicker.Config] alone.
func (fp *FontPicker) SetFamilies(families []FontFamily) {
	own.Check()
	if (fp.families == nil) == (families == nil) && slices.EqualFunc(fp.families, families, func(a, b FontFamily) bool {
		return a.Name == b.Name && sameResource(a.Resource, b.Resource)
	}) {
		return
	}
	fp.families = slices.Clone(families)
	fp.loading = false
	fp.cancelled.Store(true)
	fp.familyFiles, fp.familyBoldFiles, fp.familyItalicFiles, fp.familyBoldItalicFiles = nil, nil, nil, nil
	if fp.content == nil {
		return
	}
	opts := make([]string, len(families))
	for i, f := range families {
		opts[i] = f.Name
	}
	fp.familySelect.SetPlaceHolder(fontPickerFamilyPlaceHolder())
	fp.familySelect.SetOptions(opts)
	fp.familySelect.SetPreferred(fp.recentFonts)
	if fp.config.Family != "" {
		// Restoring the selection is not a user's pick: it neither reports
		// a change nor adds the family to the recent fonts.
		fp.familySelect.SetSelectedSilently(fp.config.Family)
	}
	fp.syncStyleButtons()
	fp.syncPreview()
	fp.stateChanged(tree.Layout)
}

// OnChanged is the handler [FontPicker.SetOnChanged] set, or nil.
//
// Since: 2.0
func (fp *FontPicker) OnChanged() func(FontPickerConfig) {
	own.Check()
	return fp.onChanged
}

// SetOnChanged sets the one function to call with the font that is picked, in
// place of the one it had. It belongs to whoever makes the widget; other code
// uses [FontPicker.AddChangedListener].
//
// Since: 2.0
func (fp *FontPicker) SetOnChanged(changed func(FontPickerConfig)) {
	own.Check()
	fp.onChanged = changed
}

// AddChangedListener adds a function to call with the font that is picked, after
// the handler and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (fp *FontPicker) AddChangedListener(changed func(FontPickerConfig)) (remove func()) {
	own.Check()
	return fp.changedListeners.Add(changed)
}

// fireChanged tells the handler and then the listeners.
func (fp *FontPicker) fireChanged() {
	if f := fp.onChanged; f != nil {
		f(fp.config)
	}
	fp.changedListeners.Each(func(changed func(FontPickerConfig)) { changed(fp.config) })
}

// CreateRenderer returns the renderer for the font picker.
func (fp *FontPicker) CreateRenderer() core.WidgetRenderer {
	fp.ExtendBaseWidget(fp)
	if fp.content == nil {
		fp.setupUI()
	}
	if fp.loading && fp.cancelled.Load() {
		fp.loadSystemFontsAsync() // it left its window before they came
	}
	return &fontPickerRenderer{content: fp.content, picker: fp}
}

type fontPickerRenderer struct {
	content core.CanvasObject
	picker  *FontPicker
}

func (r *fontPickerRenderer) Destroy()                     { r.picker.cancelled.Store(true) }
func (r *fontPickerRenderer) MinSize() geo.Size            { return r.content.MinSize() }
func (r *fontPickerRenderer) Objects() []core.CanvasObject { return []core.CanvasObject{r.content} }
func (r *fontPickerRenderer) SetObjects(o []core.CanvasObject) {
	if len(o) > 0 {
		r.content = o[0]
	}
}

func (r *fontPickerRenderer) Layout(s geo.Size) {
	before := r.picker.previewBox.Size().Width
	r.content.Resize(s)
	if r.picker.previewBox.Size().Width != before {
		r.picker.syncPreview() // its lines were wrapped for another width
	}
}

func (r *fontPickerRenderer) Refresh() { r.content.Refresh() }

// MinSize returns the minimum size of the font picker.
func (fp *FontPicker) MinSize() geo.Size {
	fp.ExtendBaseWidget(fp)
	return fp.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (fp *FontPicker) HeightForWidth(width float32) float32 {
	fp.ExtendBaseWidget(fp)
	return fp.BaseWidget.HeightForWidth(width)
}

// Enable enables the font picker and all sub-widgets.
func (fp *FontPicker) Enable() {
	fp.DisableableWidget.Enable()
	if fp.familySelect != nil {
		fp.familySelect.Enable()
		fp.sizeSpinBox.Enable()
		fp.weightSelect.Enable()
		fp.underlineBtn.Enable()
		// Bold and Italic also depend on the family having the style.
		fp.syncStyleButtons()
	}
}

// Disable disables the font picker and all sub-widgets.
func (fp *FontPicker) Disable() {
	fp.DisableableWidget.Disable()
	if fp.familySelect != nil {
		fp.familySelect.Disable()
		fp.sizeSpinBox.Disable()
		fp.weightSelect.Disable()
		fp.boldBtn.Disable()
		fp.italicBtn.Disable()
		fp.underlineBtn.Disable()
	}
}

func (fp *FontPicker) setupUI() {
	// Create all widgets first before wiring callbacks that reference them.
	familyOpts := make([]string, len(fp.families))
	for i, f := range fp.families {
		familyOpts[i] = f.Name
	}
	fp.familySelect = NewSearchSelect(familyOpts, nil)
	fp.familySelect.placeHolder = fontPickerFamilyPlaceHolder()

	fp.sizeSpinBox = NewSpinBox(fontPickerMinSize, fontPickerMaxSize, 1)

	fp.weightSelect = NewSelect(weightOptions(), nil)

	// The toggles show the Latin B, I and U, as most editors do whatever
	// their language; a screen reader names each by what it does.
	fp.boldBtn = NewButton("B", fp.toggleBold)
	fp.boldBtn.style = fp.toggleStyle(fp.config.Bold)
	fp.boldBtn.SetAccessibilityLabel(lang.X("font_picker.style.bold", "Bold"))

	fp.italicBtn = NewButton("I", fp.toggleItalic)
	fp.italicBtn.style = fp.toggleStyle(fp.config.Italic)
	fp.italicBtn.SetAccessibilityLabel(lang.X("font_picker.style.italic", "Italic"))

	fp.underlineBtn = NewButton("U", fp.toggleUnderline)
	fp.underlineBtn.style = fp.toggleStyle(fp.config.Underline)
	fp.underlineBtn.SetAccessibilityLabel(lang.X("font_picker.style.underline", "Underline"))

	// Preview: 3 canvas.Text lines.
	fg := fp.Theme().Color(theme.ColorNameForeground, bellui.CurrentApp().Settings().ThemeVariant())
	for i := range fp.previewLines {
		fp.previewLines[i] = canvas.NewText("", fg)
	}

	// Set initial values (settingValue guard prevents callback firing).
	fp.settingValue = true
	if fp.config.Family != "" {
		fp.familySelect.SetSelected(fp.config.Family)
	}
	fp.config = fp.config.inRange()
	fp.sizeSpinBox.SetValue(fp.config.Size)
	fp.weightSelect.SetSelectedIndex(indexFromWeight(fp.config.Weight))
	fp.settingValue = false

	// Wire callbacks after all widgets exist.
	fp.familySelect.onChanged = func(selected string) {
		if fp.settingValue {
			return
		}
		fp.config.Family = selected
		fp.addRecentFont(selected)
		fp.syncStyleButtons()
		fp.syncPreview()
		fp.fireChanged()
	}
	fp.sizeSpinBox.onChanged = func(val float64) {
		if fp.settingValue {
			return
		}
		fp.config.Size = val
		fp.syncPreview()
		fp.fireChanged()
	}
	fp.weightSelect.onChanged = func(string) {
		if fp.settingValue {
			return
		}
		w := weightFromIndex(fp.weightSelect.SelectedIndex())
		fp.config.Weight = w
		fp.settingValue = true
		fp.config.Bold = w >= bellui.WeightSemiBold
		fp.updateToggleStyle(fp.boldBtn, fp.config.Bold)
		fp.settingValue = false
		fp.syncPreview()
		fp.fireChanged()
	}

	// Layout: two rows + fixed-height preview
	row1 := bellui.NewContainer(layout.NewBorderLayout(nil, nil, nil, fp.sizeSpinBox), fp.sizeSpinBox, fp.familySelect)

	sep := NewSeparator()
	row2 := bellui.NewContainer(layout.NewHBoxLayout(), fp.weightSelect, sep, fp.boldBtn, fp.italicBtn, fp.underlineBtn)

	// Fixed-height preview area with clipping.
	previewLines := bellui.NewContainer(layout.NewVBoxLayout(),
		fp.previewLines[0], fp.previewLines[1], fp.previewLines[2],
	)
	fp.previewBox = bellui.NewContainer(&fixedHeightLayout{height: fp.previewHeight()}, previewLines)
	fp.previewBox.SetClipToBounds(true)
	previewCard := &Card{content: fp.previewBox, style: CardStyleOutlined}

	fp.content = bellui.NewContainer(layout.NewVBoxLayout(), row1, row2, previewCard)

	// Initial preview render.
	fp.syncPreview()
}

// previewHeight returns a fixed height for the preview area (3 lines at default text size).
func (fp *FontPicker) previewHeight() float32 {
	lineHeight := theme.Size(theme.SizeNameText) * 1.6
	return lineHeight*fontPickerMaxLines + theme.Padding()*2
}

func (fp *FontPicker) toggleBold() {
	fp.config.Bold = !fp.config.Bold
	fp.updateToggleStyle(fp.boldBtn, fp.config.Bold)

	fp.settingValue = true
	if fp.config.Bold {
		if fp.config.Weight < bellui.WeightSemiBold {
			fp.config.Weight = bellui.WeightBold
		}
	} else {
		if fp.config.Weight >= bellui.WeightSemiBold {
			fp.config.Weight = bellui.WeightNormal
		}
	}
	fp.weightSelect.SetSelectedIndex(indexFromWeight(fp.config.Weight))
	fp.settingValue = false

	fp.syncPreview()
	fp.fireChanged()
}

func (fp *FontPicker) toggleItalic() {
	fp.config.Italic = !fp.config.Italic
	fp.updateToggleStyle(fp.italicBtn, fp.config.Italic)
	fp.syncPreview()
	fp.fireChanged()
}

func (fp *FontPicker) toggleUnderline() {
	fp.config.Underline = !fp.config.Underline
	fp.updateToggleStyle(fp.underlineBtn, fp.config.Underline)
	fp.syncPreview()
	fp.fireChanged()
}

// hasBold returns true if the selected font has a bold variant.
func (fp *FontPicker) hasBold() bool {
	return fp.familyBoldFiles[fp.config.Family] != "" || fp.familyBoldItalicFiles[fp.config.Family] != ""
}

// hasItalic returns true if the selected font has an italic variant.
func (fp *FontPicker) hasItalic() bool {
	return fp.familyItalicFiles[fp.config.Family] != "" || fp.familyBoldItalicFiles[fp.config.Family] != ""
}

// styleAvailable reports whether the selected family can be drawn bold and
// italic. A family without a system font file of its own (none selected, one
// the app provides, or the system fonts not loaded yet) offers both.
func (fp *FontPicker) styleAvailable() (bold, italic bool) {
	family := fp.config.Family
	if family == "" {
		return true, true
	}
	if _, fromSystem := fp.familyFiles[family]; !fromSystem {
		return true, true
	}
	return fp.hasBold(), fp.hasItalic()
}

// syncStyleButtons enables the Bold and Italic buttons when the picker is
// enabled and the selected family has the style, and disables them
// otherwise. It never changes [FontPickerConfig.Bold] or
// [FontPickerConfig.Italic]: a style the family lacks stays in the config,
// with its button disabled, so it is back when a family that has it is
// picked (#1916).
func (fp *FontPicker) syncStyleButtons() {
	bold, italic := fp.styleAvailable()
	setEnabled(fp.boldBtn, bold && !fp.Disabled())
	setEnabled(fp.italicBtn, italic && !fp.Disabled())
}

func (fp *FontPicker) toggleStyle(active bool) ButtonStyle {
	if active {
		return ButtonStyleFilledTonal
	}
	return ButtonStyleOutlined
}

func (fp *FontPicker) updateToggleStyle(btn *Button, active bool) {
	btn.style = fp.toggleStyle(active)
	btn.Refresh()
}

// syncPreview updates the preview text lines with current font, size, and style.
func (fp *FontPicker) syncPreview() {
	if fp.previewLines[0] == nil {
		return
	}

	textSize := float32(fp.config.Size)
	style := fp.config.TextStyle()
	fg := fp.Theme().Color(theme.ColorNameForeground, bellui.CurrentApp().Settings().ThemeVariant())

	// Word-wrap the preview text into up to 3 lines.
	availWidth := fp.availablePreviewWidth()
	lines := fp.wordWrap(fontPickerPreviewText(), availWidth, textSize, style)

	for i := 0; i < fontPickerMaxLines; i++ {
		t := fp.previewLines[i]
		if i < len(lines) {
			text := lines[i]
			if i == fontPickerMaxLines-1 && len(lines) > fontPickerMaxLines {
				text += "..."
			}
			t.SetText(text)
		} else {
			t.SetText("")
		}
		t.SetTextSize(textSize)
		t.SetTextStyle(style)
		t.SetColor(fg)
		t.SetFontSource(fp.currentFontResource())
		t.Refresh()
	}
}

// availablePreviewWidth estimates the width available for preview text.
func (fp *FontPicker) availablePreviewWidth() float32 {
	if fp.previewBox != nil {
		s := fp.previewBox.Size()
		if s.Width > 0 {
			return s.Width - theme.Padding()*2
		}
	}
	// Fallback: use a reasonable default.
	return 300
}

// wordWrap splits text into lines that fit within maxWidth at the given size and style.
func (fp *FontPicker) wordWrap(text string, maxWidth, textSize float32, style bellui.TextStyle) []string {
	if maxWidth <= 0 {
		return []string{text}
	}

	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{""}
	}

	var lines []string
	currentLine := words[0]

	for _, word := range words[1:] {
		candidate := currentLine + " " + word
		w := fp.measureText(candidate, textSize, style)
		if w <= maxWidth {
			currentLine = candidate
		} else {
			lines = append(lines, currentLine)
			currentLine = word
		}
	}
	lines = append(lines, currentLine)
	return lines
}

// currentFontResource returns the font resource for the current family and style.
// It picks the bold or italic variant file when available.
func (fp *FontPicker) currentFontResource() bellui.Resource {
	family := fp.config.Family
	if family == "" {
		return nil
	}

	// Check user-provided families (no variant support).
	for _, f := range fp.families {
		if f.Name == family && f.Resource != nil {
			return f.Resource
		}
	}

	// Pick the right variant file.
	filePath := fp.familyFiles[family]
	bold := fp.config.Bold
	italic := fp.config.Italic
	switch {
	case bold && italic:
		if f := fp.familyBoldItalicFiles[family]; f != "" {
			filePath = f
		}
	case bold:
		if f := fp.familyBoldFiles[family]; f != "" {
			filePath = f
		}
	case italic:
		if f := fp.familyItalicFiles[family]; f != "" {
			filePath = f
		}
	}
	if filePath == "" {
		return nil
	}

	return fp.loadFontFile(filePath)
}

// measureText returns the width of text at the given size and style.
func (fp *FontPicker) measureText(text string, textSize float32, style bellui.TextStyle) float32 {
	s, _ := bellui.CurrentApp().Driver().RenderedTextSize(text, textSize, style, fp.currentFontResource())
	return s.Width
}

// loadFontFile loads a font file from disk, caching the result.
func (fp *FontPicker) loadFontFile(filePath string) bellui.Resource {
	fp.fontCacheMu.RLock()
	res, ok := fp.fontCache[filePath]
	fp.fontCacheMu.RUnlock()
	if ok {
		return res
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil
	}

	res = bellui.NewStaticResource(filePath, data)
	fp.fontCacheMu.Lock()
	fp.fontCache[filePath] = res
	fp.fontCacheMu.Unlock()
	return res
}

func (fp *FontPicker) syncControls() {
	fp.settingValue = true
	defer func() { fp.settingValue = false }()

	fp.familySelect.SetSelected(fp.config.Family)
	fp.sizeSpinBox.SetValue(fp.config.Size)
	fp.weightSelect.SetSelectedIndex(indexFromWeight(fp.config.Weight))
	fp.updateToggleStyle(fp.boldBtn, fp.config.Bold)
	fp.updateToggleStyle(fp.italicBtn, fp.config.Italic)
	fp.updateToggleStyle(fp.underlineBtn, fp.config.Underline)
	fp.syncStyleButtons()
	fp.syncPreview()
}

const maxRecentFonts = 5

// addRecentFont adds a font to the recent list and updates the preferred section.
func (fp *FontPicker) addRecentFont(family string) {
	if family == "" {
		return
	}
	// Remove if already present.
	for i, f := range fp.recentFonts {
		if f == family {
			fp.recentFonts = append(fp.recentFonts[:i], fp.recentFonts[i+1:]...)
			break
		}
	}
	// Prepend.
	fp.recentFonts = append([]string{family}, fp.recentFonts...)
	if len(fp.recentFonts) > maxRecentFonts {
		fp.recentFonts = fp.recentFonts[:maxRecentFonts]
	}
	fp.familySelect.SetPreferred(fp.recentFonts)
}

func (fp *FontPicker) loadSystemFontsAsync() {
	fp.loading = true
	fp.cancelled.Store(false)
	fp.familySelect.placeHolder = fontPickerLoadingPlaceHolder()
	fp.familySelect.Refresh()

	go func() {
		families := painter.SystemFontFamilies()

		if fp.cancelled.Load() {
			return
		}

		names := make([]string, len(families))
		fileMap := make(map[string]string, len(families))
		boldMap := make(map[string]string, len(families))
		italicMap := make(map[string]string, len(families))
		boldItalicMap := make(map[string]string, len(families))
		for i, fi := range families {
			names[i] = fi.Name
			fileMap[fi.Name] = fi.File
			if fi.BoldFile != "" {
				boldMap[fi.Name] = fi.BoldFile
			}
			if fi.ItalicFile != "" {
				italicMap[fi.Name] = fi.ItalicFile
			}
			if fi.BoldItalicFile != "" {
				boldItalicMap[fi.Name] = fi.BoldItalicFile
			}
		}

		bellui.Do(func() {
			if !fp.loading || fp.cancelled.Load() {
				return
			}
			fp.applySystemFamilies(names, fileMap, boldMap, italicMap, boldItalicMap)
		})
	}()
}

// applySystemFamilies takes the scanned system fonts: their names, and each
// family's regular, bold, italic and bold-italic file. It runs on the main
// goroutine. Loading is not a user's edit, so it reports no change and leaves
// the config alone; it only brings the buttons and the preview in line with
// the families now known.
func (fp *FontPicker) applySystemFamilies(names []string, files, bold, italic, boldItalic map[string]string) {
	fp.loading = false
	fp.familyFiles = files
	fp.familyBoldFiles = bold
	fp.familyItalicFiles = italic
	fp.familyBoldItalicFiles = boldItalic
	fp.familySelect.SetOptions(names)
	fp.familySelect.SetPreferred(fp.recentFonts)
	fp.familySelect.placeHolder = fontPickerFamilyPlaceHolder()
	if fp.config.Family != "" {
		fp.settingValue = true
		fp.familySelect.SetSelected(fp.config.Family)
		fp.settingValue = false
	}
	fp.syncStyleButtons()
	fp.familySelect.Refresh()
	fp.syncPreview()
}

// ShowFontPickerPopup shows the font picker in a modal popup with OK/Cancel buttons.
func ShowFontPickerPopup(config FontPickerConfig, families []FontFamily, changed func(FontPickerConfig), c core.Canvas) {
	ShowFontPickerPopupWithDirection(config, families, changed, bellui.DirectionAuto, c)
}

// ShowFontPickerPopupWithDirection is [ShowFontPickerPopup] with the
// direction the picker takes, as [NavigationDrawer.Direction] describes it:
// the picker is shown on a canvas, outside any direction scope around the
// widget that opens it, so a scope does not reach it.
//
// Since: 1.11
func ShowFontPickerPopupWithDirection(config FontPickerConfig, families []FontFamily, changed func(FontPickerConfig), dir bellui.Direction, c core.Canvas) {
	var picker *FontPicker
	if families != nil {
		picker = NewFontPicker(config, families, nil)
	} else {
		picker = NewFontPickerWithSystemFonts(config, nil)
	}

	var popUp *PopUp
	okBtn := NewButton(lang.L("OK"), func() {
		if changed != nil {
			changed(picker.config)
		}
		if popUp != nil {
			popUp.Hide()
		}
	})
	okBtn.style = ButtonStyleFilled

	cancelBtn := NewButton(lang.L("Cancel"), func() {
		if popUp != nil {
			popUp.Hide()
		}
	})
	cancelBtn.style = ButtonStyleText

	buttons := bellui.NewContainer(layout.NewHBoxLayout(), layout.NewSpacer(), cancelBtn, okBtn)

	content := bellui.NewContainer(layout.NewVBoxLayout(), picker, buttons)

	popUp = showPickerPopUp(content, dir, c)
}

// fontPickerFamilyPlaceHolder is the family select's placeholder, in the
// app's language.
func fontPickerFamilyPlaceHolder() string {
	return lang.X("font_picker.family", "Font Family")
}

// fontPickerLoadingPlaceHolder is the family select's placeholder while the
// system fonts load, in the app's language.
func fontPickerLoadingPlaceHolder() string {
	return lang.X("font_picker.loading", "Loading fonts...")
}

// fixedHeightLayout constrains its children to a fixed height while using full width.
type fixedHeightLayout struct {
	height float32
}

func (l *fixedHeightLayout) Layout(objects []core.CanvasObject, size geo.Size) {
	for _, o := range objects {
		o.Resize(geo.NewSize(size.Width, l.height))
		o.Move(geo.NewPos(0, 0))
	}
}

func (l *fixedHeightLayout) MinSize(_ []core.CanvasObject) geo.Size {
	return geo.NewSize(0, l.height)
}

func (l *fixedHeightLayout) HeightForWidth([]core.CanvasObject, float32) float32 { return l.height }

var _ core.Layout = (*fixedHeightLayout)(nil)
