package webview

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// The Windows backend is the one whose engine reports a document URI rather
// than an origin, so it has to derive one — and getting that wrong would widen
// the OriginPolicy silently. These run on every platform because the reduction
// is portable, which is the whole reason it lives outside the backend.
func TestSerializeOrigin(t *testing.T) {
	for _, tt := range []struct {
		uri  string
		want string
	}{
		{"https://example.com/a/b?c=d#e", "https://example.com"},
		{"http://localhost:8080/index.html", "http://localhost:8080"},
		{"HTTPS://Example.COM/", "https://example.com"},

		// A default port is not part of the serialization, so naming the origin
		// with or without it has to mean the same thing.
		{"https://example.com:443/", "https://example.com"},
		{"http://example.com:80/", "http://example.com"},
		{"https://example.com:8443/", "https://example.com:8443"},

		{"http://[::1]:3000/", "http://[::1]:3000"},

		// Local content reports the scheme alone, matching what a
		// WKSecurityOrigin serializes to on the darwin backends.
		{"file:///C:/app/index.html", "file://"},

		// Content with no origin of its own must never be attributed to one:
		// a policy has to name OriginOpaque to accept any of these.
		{"about:blank", OriginOpaque},
		{"data:text/html,<p>hi", OriginOpaque},
		{"blob:https://example.com/1234", OriginOpaque},
		{"javascript:alert(1)", OriginOpaque},
		{"https:///nohost", OriginOpaque},
		{"", OriginOpaque},
		{"::not a url::", OriginOpaque},
	} {
		assert.Equal(t, tt.want, serializeOrigin(tt.uri), "origin of %q", tt.uri)
	}
}

// A policy naming an origin must not be satisfied by a URL that merely starts
// with it — the path is not a security boundary, and a full URL compared as an
// origin would make it one.
func TestSerializeOrigin_PathIsNotPartOfTheOrigin(t *testing.T) {
	policy := TrustOrigins("https://trusted.example")

	assert.True(t, policy(serializeOrigin("https://trusted.example/anything")))
	assert.False(t, policy(serializeOrigin("https://attacker.example/https://trusted.example")))
	assert.False(t, policy(serializeOrigin("https://trusted.example.attacker.test/")))
}

// WebKit's own origin form, as the macOS and iOS backends build it, reaches a
// policy as the other backends would report the same frame. A custom scheme
// was passed through as "scheme://host", so a policy naming it matched only
// on macOS and iOS (#1830).
func TestWebkitOrigin_MatchesTheOtherBackends(t *testing.T) {
	for _, tc := range []struct{ webkit, want string }{
		{"https://example.com", "https://example.com"},
		{"http://localhost:8080", "http://localhost:8080"},
		{"file://", "file://"},
		{"null", OriginOpaque},
		{"app://local", OriginOpaque},
		{"x-custom://example.com:9", OriginOpaque},
	} {
		assert.Equal(t, tc.want, webkitOrigin(tc.webkit), "WebKit origin %q", tc.webkit)
		if tc.webkit != "null" && tc.webkit != "file://" {
			assert.Equal(t, serializeOrigin(tc.webkit+"/page"), webkitOrigin(tc.webkit),
				"the same frame on Windows (a URI) and on WebKit (an origin) for %q", tc.webkit)
		}
	}
}
