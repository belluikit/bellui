//go:build (darwin && !wasm) || android

package webview

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/test"
)

// TestRegistry_ReattachKeepsCallbacks destroys a view and attaches it again,
// then decides navigations the way a native callback does: through the token
// registry. Before GHSA-mx4f-rc9h-xhcg the token was dropped by Destroy and
// never registered again, so the hook found no view and allowed everything.
//
// The test window has no native handle, so Attach fails after re-registering.
// That is enough: registering is attachRaw's first step, before the window is
// looked at.
func TestRegistry_ReattachKeepsCallbacks(t *testing.T) {
	test.NewTempApp(t)

	w := New("")
	var seen []string
	w.SetOnNavigate(func(r NavigationRequest) bool {
		seen = append(seen, r.URL)
		return r.URL == "https://app.example/"
	})

	w.Destroy()
	old := w.token
	assert.Nil(t, lookupView(old), "Destroy drops the token")

	_ = w.Attach(test.NewTempWindow(t, nil))
	assert.Same(t, w, lookupView(w.token), "Attach registers the view again")
	assert.NotEqual(t, old, w.token, "with a new token, so a late callback for the old view finds nothing")
	assert.Nil(t, lookupView(old))

	assert.True(t, navigationAllowed(w.token, NavigationRequest{URL: "https://app.example/", MainFrame: true}),
		"OnNavigate is consulted again, and its yes is kept")
	assert.False(t, navigationAllowed(w.token, NavigationRequest{URL: "https://evil.example/", MainFrame: true}),
		"and so is its no")
	assert.Equal(t, []string{"https://app.example/", "https://evil.example/"}, seen)

	w.Destroy()
}

// TestRegistry_UnknownTokenRefusesNavigation pins the fail-closed default: a
// navigation reported for a token that names no view is refused, not allowed
// (GHSA-mx4f-rc9h-xhcg).
func TestRegistry_UnknownTokenRefusesNavigation(t *testing.T) {
	w := New("")
	w.SetOnNavigate(func(NavigationRequest) bool { return true })
	tok := w.token
	w.Destroy()

	assert.False(t, navigationAllowed(tok, NavigationRequest{URL: "https://app.example/", MainFrame: true}))
}
