package webview

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOnMessage_HandlerThenListeners(t *testing.T) {
	w := New("")
	w.EnableBridge(TrustOrigins("https://ok.example"))
	assert.Nil(t, w.OnMessage())

	var got []string
	note := func(who string) func(Message) {
		return func(m Message) { got = append(got, who+string(m.Payload)) }
	}
	const post = `{"v":1,"kind":"post","payload":1}`

	remove := w.AddMessageListener(note("a"))
	w.AddMessageListener(note("b"))
	w.deliverMessage("https://ok.example", post)
	assert.Equal(t, []string{"a1", "b1"}, got, "a listener needs no handler")

	got = nil
	w.SetOnMessage(note("handler"))
	require.NotNil(t, w.OnMessage())
	w.deliverMessage("https://ok.example", post)
	assert.Equal(t, []string{"handler1", "a1", "b1"}, got)

	got = nil
	remove()
	w.SetOnMessage(nil)
	w.deliverMessage("https://ok.example", post)
	assert.Equal(t, []string{"b1"}, got)
}

// A listener hears no more than the handler: nothing of an origin that the policy
// refuses, and nothing while the bridge is off.
func TestAddMessageListener_ObeysTheOriginPolicy(t *testing.T) {
	const post = `{"v":1,"kind":"post","payload":1}`
	heard := func(Message) { t.Error("heard a message it must not hear") }

	off := New("")
	off.AddMessageListener(heard)
	off.deliverMessage("https://ok.example", post)

	w := New("")
	w.EnableBridge(TrustOrigins("https://ok.example"))
	w.AddMessageListener(heard)
	w.deliverMessage("https://evil.example", post)
}

func TestOnLoadChanged_HandlerThenListeners(t *testing.T) {
	w := New("")
	assert.Nil(t, w.OnLoadChanged())
	var got []string
	remove := w.AddLoadChangedListener(func(ev LoadEvent) { got = append(got, "listener "+ev.URL) })
	w.SetOnLoadChanged(func(ev LoadEvent) { got = append(got, "handler "+ev.URL) })
	require.NotNil(t, w.OnLoadChanged())

	w.reportLoad(LoadStateComplete, "https://a.example", nil)
	assert.Equal(t, []string{"handler https://a.example", "listener https://a.example"}, got)

	got = nil
	remove()
	w.SetOnLoadChanged(nil)
	w.reportLoad(LoadStateComplete, "https://b.example", nil)
	assert.Empty(t, got)
	assert.Equal(t, LoadStateComplete, w.LoadState())
}

// A listener learns of a navigation that was refused, and has no say in it.
func TestSetOnNavigate_ReplacesTheOneBefore(t *testing.T) {
	w := New("")
	assert.Nil(t, w.OnNavigate())
	req := NavigationRequest{URL: "https://evil.example", MainFrame: true}

	w.SetOnNavigate(func(NavigationRequest) bool { return false })
	require.NotNil(t, w.OnNavigate())
	var failed int
	w.AddLoadChangedListener(func(ev LoadEvent) {
		assert.ErrorIs(t, ev.Err, ErrNavigationCancelled)
		failed++
	})
	assert.False(t, w.decideNavigation(req))
	assert.Equal(t, 1, failed)

	// A rule added to the one that is there.
	first := w.OnNavigate()
	w.SetOnNavigate(func(r NavigationRequest) bool { return first(r) && r.URL != "" })
	assert.False(t, w.decideNavigation(req))

	w.SetOnNavigate(nil)
	assert.True(t, w.decideNavigation(req))
}
