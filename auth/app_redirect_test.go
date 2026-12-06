package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A phone's browser flow returns on the app's RedirectURI when it gives one,
// whatever the provider; Google on iOS has a redirect of its own without it;
// anything else without it says what to set (#1049).
func TestPhoneRedirect(t *testing.T) {
	const google = "123-abc.apps.googleusercontent.com"
	tests := []struct {
		name                string
		cfg                 OIDCConfig
		platform            string
		wantScheme, wantURI string
		wantErr             string
	}{
		{
			"keycloak on iOS",
			OIDCConfig{Provider: "custom", RedirectURI: "com.example.app:/oauth2redirect"},
			"iOS",
			"com.example.app", "com.example.app:/oauth2redirect", "",
		},
		{
			"microsoft on Android",
			OIDCConfig{Provider: "microsoft", RedirectURI: "msauth.example://auth/cb"},
			"Android",
			"msauth.example", "msauth.example://auth/cb", "",
		},
		{
			"google on iOS derives its own",
			OIDCConfig{Provider: "google", ClientID: google},
			"iOS",
			"com.googleusercontent.apps.123-abc", "com.googleusercontent.apps.123-abc:/oauth2redirect", "",
		},
		{
			"google on iOS takes the app's",
			OIDCConfig{Provider: "google", ClientID: google, RedirectURI: "com.example.app:/cb"},
			"iOS",
			"com.example.app", "com.example.app:/cb", "",
		},
		{"no redirect on iOS", OIDCConfig{Provider: "okta"}, "iOS", "", "", `provider "okta" needs OIDCConfig.RedirectURI on iOS`},
		{"no redirect on Android", OIDCConfig{Provider: "keycloak"}, "Android", "", "", `provider "keycloak" needs OIDCConfig.RedirectURI on Android`},
		{"google has no derived redirect on Android", OIDCConfig{Provider: "google", ClientID: google}, "Android", "", "", "needs OIDCConfig.RedirectURI on Android"},
		{"https refused", OIDCConfig{Provider: "okta", RedirectURI: "https://example.com/cb"}, "iOS", "", "", "an http or https redirect is not supported"},
		{"http refused", OIDCConfig{Provider: "okta", RedirectURI: "HTTP://example.com/cb"}, "Android", "", "", "an http or https redirect is not supported"},
		{"relative refused", OIDCConfig{Provider: "okta", RedirectURI: "/cb"}, "iOS", "", "", "is not an absolute URL"},
		{"fragment refused", OIDCConfig{Provider: "okta", RedirectURI: "com.example.app:/cb#x"}, "iOS", "", "", "must not have a fragment"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scheme, uri, err := phoneRedirect(tt.cfg, tt.platform)
			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantScheme, scheme)
			assert.Equal(t, tt.wantURI, uri)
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
