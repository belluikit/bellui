package widget

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/listen"
	internalwidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/theme"
)

var (
	_ core.Widget      = (*SearchField)(nil)
	_ core.Disableable = (*SearchField)(nil)
	_ core.Accessible  = (*SearchField)(nil)
)

// SearchField is an Entry with a search icon at its start and a clear button at its
// end. [Entry.SetOnChanged] is for a live filter, and [SearchField.SetOnSearched] for
// a search when the user presses Enter.
//
// Since: 1.0
type SearchField struct {
	Entry

	onSearched        func(string)
	searchedListeners listen.List[func(string)]

	clearBtn *entryActionButton
}

// NewSearchField creates a search input with the given callback fired on each text change.
//
// Since: 1.0
func NewSearchField(changed func(string)) *SearchField {
	sf := &SearchField{}
	sf.onChanged = changed
	sf.ExtendBaseWidget(sf)
	sf.setUp()
	sf.placeHolder = "Search..."
	return sf
}

// AccessibleRole returns [core.RoleSearchField].
func (sf *SearchField) AccessibleRole() core.AccessibleRole { return core.RoleSearchField }

// AccessibleLabel returns the placeholder text.
func (sf *SearchField) AccessibleLabel() string { return sf.placeHolder }

// CreateRenderer returns a new renderer for this search field.
func (sf *SearchField) CreateRenderer() core.WidgetRenderer {
	sf.ExtendBaseWidget(sf)

	sf.setUp()
	return sf.Entry.CreateRenderer()
}

// setUp hooks into the Entry, leaving its handler and its validator to the app: a
// validator draws a ✓ and keeps room for it beside the ✕ (#1411).
func (sf *SearchField) setUp() {
	sf.textHook = func(bool) { sf.updateClearButtonVisibility() }
	sf.defaultIcon = func() bellui.Resource { return sf.Theme().Icon(theme.IconNameSearch) }
	sf.makeAction = func() core.CanvasObject {
		sf.clearBtn = sf.setupClearButton()
		sf.updateClearButtonVisibility()
		return sf.clearBtn
	}
}

// TypedKey intercepts Enter/Return to fire OnSearched, then delegates to Entry.
func (sf *SearchField) TypedKey(key *event.KeyEvent) {
	if (key.Name == event.KeyReturn || key.Name == event.KeyEnter) && !sf.Disabled() && !sf.composing {
		sf.fireSearched(sf.syncDeferredTextNotify())
	}
	sf.Entry.TypedKey(key)
}

// MinSize returns the minimal size of the search field.
func (sf *SearchField) MinSize() geo.Size {
	sf.ExtendBaseWidget(sf)
	return sf.Entry.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (sf *SearchField) HeightForWidth(width float32) float32 {
	sf.ExtendBaseWidget(sf)
	return sf.Entry.HeightForWidth(width)
}

func (sf *SearchField) setupClearButton() *entryActionButton {
	return newEntryActionButton(sf.Theme().Icon(theme.IconNameCancel), lang.L("Clear search"), func() {
		if sf.isReadOnly() {
			return
		}
		sf.SetText("")
	}) // icon only, named for a screen reader (#1956)
}

func (sf *SearchField) updateClearButtonVisibility() {
	if sf.clearBtn == nil {
		return
	}
	internalwidget.ShowIf(sf.clearBtn, sf.text != "")
}
