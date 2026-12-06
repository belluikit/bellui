package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A phone's browser flow returns on the app's RedirectURI when it gives one,
// whatever the provider; Google on iOS has a redirect of its own without it;
// anything else without it says what to set (#1049). An https RedirectURI is
// matched on its host and path (#1792).
func TestPhoneRedirect(t *testing.T) {
	const google = "123-abc.apps.googleusercontent.com"
	tests := []struct {
		name     string
		cfg      OIDCConfig
		platform string
		want     phoneReturn
		wantErr  string
	}{
		{
			"keycloak on iOS",
			OIDCConfig{Provider: "custom", RedirectURI: "com.example.app:/oauth2redirect"},
			"iOS",
			phoneReturn{uri: "com.example.app:/oauth2redirect", scheme: "com.example.app"},
			"",
		},
		{
			"microsoft on Android",
			OIDCConfig{Provider: "microsoft", RedirectURI: "msauth.example://auth/cb"},
			"Android",
			phoneReturn{uri: "msauth.example://auth/cb", scheme: "msauth.example"},
			"",
		},
		{
			"google on iOS derives its own",
			OIDCConfig{Provider: "google", ClientID: google},
			"iOS",
			phoneReturn{uri: "com.googleusercontent.apps.123-abc:/oauth2redirect", scheme: "com.googleusercontent.apps.123-abc"},
			"",
		},
		{
			"google on iOS takes the app's",
			OIDCConfig{Provider: "google", ClientID: google, RedirectURI: "com.example.app:/cb"},
			"iOS",
			phoneReturn{uri: "com.example.app:/cb", scheme: "com.example.app"},
			"",
		},
		{
			"https",
			OIDCConfig{Provider: "okta", RedirectURI: "https://example.com/auth/cb?x=1"},
			"iOS",
			phoneReturn{uri: "https://example.com/auth/cb?x=1", httpsHost: "example.com", httpsPath: "/auth/cb"},
			"",
		},
		{
			"https with no path",
			OIDCConfig{Provider: "okta", RedirectURI: "HTTPS://Example.com"},
			"Android",
			phoneReturn{uri: "HTTPS://Example.com", httpsHost: "Example.com", httpsPath: "/"},
			"",
		},
		{
			"https escaped path",
			OIDCConfig{Provider: "okta", RedirectURI: "https://example.com/a%20b"},
			"Android",
			phoneReturn{uri: "https://example.com/a%20b", httpsHost: "example.com", httpsPath: "/a%20b"},
			"",
		},
		{"no redirect on iOS", OIDCConfig{Provider: "okta"}, "iOS", phoneReturn{}, `provider "okta" needs OIDCConfig.RedirectURI on iOS`},
		{"no redirect on Android", OIDCConfig{Provider: "keycloak"}, "Android", phoneReturn{}, `provider "keycloak" needs OIDCConfig.RedirectURI on Android`},
		{"google has no derived redirect on Android", OIDCConfig{Provider: "google", ClientID: google}, "Android", phoneReturn{}, "needs OIDCConfig.RedirectURI on Android"},
		{"http refused", OIDCConfig{Provider: "okta", RedirectURI: "HTTP://example.com/cb"}, "Android", phoneReturn{}, "never plain http"},
		{"https port refused", OIDCConfig{Provider: "okta", RedirectURI: "https://example.com:8443/cb"}, "iOS", phoneReturn{}, "names a host and no port"},
		{"https no host refused", OIDCConfig{Provider: "okta", RedirectURI: "https:///cb"}, "iOS", phoneReturn{}, "names a host and no port"},
		{"relative refused", OIDCConfig{Provider: "okta", RedirectURI: "/cb"}, "iOS", phoneReturn{}, "is not an absolute URL"},
		{"fragment refused", OIDCConfig{Provider: "okta", RedirectURI: "com.example.app:/cb#x"}, "iOS", phoneReturn{}, "must not have a fragment"},
		{"https fragment refused", OIDCConfig{Provider: "okta", RedirectURI: "https://example.com/cb#x"}, "iOS", phoneReturn{}, "must not have a fragment"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := phoneRedirect(tt.cfg, tt.platform)
			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseRedirectReturn(t *testing.T) {
	code, state, err := parseRedirectReturn("com.example.app:/cb?code=c-1&state=s-1&session_state=x")
	require.NoError(t, err)
	assert.Equal(t, "c-1", code)
	assert.Equal(t, "s-1", state)

	_, _, err = parseRedirectReturn("com.example.app:/cb?error=access_denied&error_description=no&state=s-1")
	assert.ErrorContains(t, err, "provider returned access_denied: no")

	_, _, err = parseRedirectReturn("com.example.app:/cb?state=s-1")
	assert.ErrorContains(t, err, "carries no code")
}

func TestAuthURLState(t *testing.T) {
	s, err := authURLState("https://idp.example/auth?client_id=c&state=abc%2Bd&nonce=n")
	require.NoError(t, err)
	assert.Equal(t, "abc+d", s)

	_, err = authURLState("https://idp.example/auth?client_id=c")
	assert.ErrorContains(t, err, "no state")
}
