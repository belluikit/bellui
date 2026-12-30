package widget

import (
	"testing"

	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/test"

	"github.com/stretchr/testify/assert"
)

type extendEntry struct {
	Entry
}

func TestEntry_Password_Extended_CreateRenderer(t *testing.T) {
	a := test.NewTempApp(t)
	w := a.NewWindow("")
	defer w.Close()
	entry := &extendEntry{}
	entry.ExtendBaseWidget(entry)
	entry.password = true
	entry.wrapping = bellui.TextWrap(bellui.TextTruncateClip)
	assert.NotNil(t, test.TempWidgetRenderer(t, entry))
	r := test.TempWidgetRenderer(t, entry).(*entryRenderer).scroll.Content().(*entryContent)
	p := test.TempWidgetRenderer(t, r).(*entryContentRenderer).provider

	w.SetContent(entry)

	test.Type(entry, "Pass")
	tree.CatchUpAll()
	texts := test.TempWidgetRenderer(t, p).(*textRenderer).Objects()
	assert.Equal(t, passwordChar+passwordChar+passwordChar+passwordChar, texts[0].(*canvas.Text).Text())
	assert.NotNil(t, entry.actionItem)
	test.Tap(entry.actionItem.(*passwordRevealer))

	texts = test.TempWidgetRenderer(t, p).(*textRenderer).Objects()
	assert.Equal(t, "Pass", texts[0].(*canvas.Text).Text())
	assert.Equal(t, entry, w.Canvas().Focused())
}

// Showing a password must not hand the field to the normal keyboard, which may
// be a third party's and learns what is typed.
func TestEntry_Password_KeepsItsKeyboardWhileShown(t *testing.T) {
	test.NewTempApp(t)
	extended := &extendEntry{}
	extended.ExtendBaseWidget(extended)
	extended.password = true

	for name, e := range map[string]interface {
		core.Widget
		Keyboard() mobile.KeyboardType
	}{
		"NewPasswordEntry": NewPasswordEntry(),
		"Password set":     &Entry{password: true},
		"extended":         extended,
		"multi-line":       &Entry{password: true, multiLine: true},
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempWindow(t, e)
			entry, ok := e.(*Entry)
			if !ok {
				entry = &extended.Entry
			}
			assert.Equal(t, mobile.PasswordKeyboard, e.Keyboard())

			test.Tap(entry.actionItem.(*passwordRevealer))
			assert.False(t, entry.password, "the password is shown")
			assert.Equal(t, mobile.PasswordKeyboard, e.Keyboard())

			test.Tap(entry.actionItem.(*passwordRevealer))
			assert.True(t, entry.password)
			assert.Equal(t, mobile.PasswordKeyboard, e.Keyboard())
		})
	}

	assert.Equal(t, mobile.SingleLineKeyboard, NewEntry().Keyboard())
	assert.Equal(t, mobile.DefaultKeyboard, NewMultiLineEntry().Keyboard())
}
