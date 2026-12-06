package auth

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The request is the one Apple documents for platforms without its SDK: code
// and id_token in the fragment, and no scope, which Apple allows only with a
// form POST to a server.
func TestAppleWebAuthURL(t *testing.T) {
	raw, err := appleWebAuthURL("https://appleid.apple.com/auth/authorize", "com.example.web",
		"https://example.com/auth/apple", "st", "hashed-nonce")
	require.NoError(t, err)
	u, err := url.Parse(raw)
	require.NoError(t, err)
	assert.Equal(t, "https://appleid.apple.com/auth/authorize", u.Scheme+"://"+u.Host+u.Path)
	assert.Equal(t, url.Values{
		"client_id":     {"com.example.web"},
		"redirect_uri":  {"https://example.com/auth/apple"},
		"response_type": {"code id_token"},
		"response_mode": {"fragment"},
		"state":         {"st"},
		"nonce":         {"hashed-nonce"},
	}, u.Query())
}

func TestAppleWebAuthURL_RefusesBadRedirect(t *testing.T) {
	for name, tc := range map[string]struct{ endpoint, redirect, want string }{
		"missing":     {"https://a/authorize", "", "needs OIDCConfig.RedirectURI"},
		"relative":    {"https://a/authorize", "/auth/apple", "not an absolute URL"},
		"fragment":    {"https://a/authorize", "https://example.com/r#x", "must not have a fragment"},
		"no endpoint": {"", "https://example.com/r", "authorization_endpoint"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := appleWebAuthURL(tc.endpoint, "id", tc.redirect, "st", "n")
			assert.ErrorContains(t, err, tc.want)
		})
	}
}

func TestParseAppleWebReturn(t *testing.T) {
	t.Run("fragment, as Apple sends it", func(t *testing.T) {
		c, err := parseAppleWebReturn("myapp://signin#code=c1&id_token=a.b.c&state=st", "st")
		require.NoError(t, err)
		assert.Equal(t, "a.b.c", c.IDToken)
		assert.Equal(t, "c1", c.AuthorizationCode)
	})
	t.Run("query, from a page that moved it", func(t *testing.T) {
		c, err := parseAppleWebReturn("https://example.com/app?code=c1&id_token=a.b.c&state=st", "st")
		require.NoError(t, err)
		assert.Equal(t, "a.b.c", c.IDToken)
	})
	t.Run("escaped values", func(t *testing.T) {
		c, err := parseAppleWebReturn("myapp://signin#id_token=a.b.c&state=s%2Bt%3D", "s+t=")
		require.NoError(t, err)
		assert.Equal(t, "a.b.c", c.IDToken)
	})
	t.Run("another request's state", func(t *testing.T) {
		_, err := parseAppleWebReturn("myapp://signin#id_token=a.b.c&state=other", "st")
		assert.ErrorContains(t, err, "state mismatch")
	})
	t.Run("user cancelled on Apple's page", func(t *testing.T) {
		_, err := parseAppleWebReturn("myapp://signin#error=user_cancelled_authorize&state=st", "st")
		assert.ErrorIs(t, err, ErrCancelled)
	})
	t.Run("other error", func(t *testing.T) {
		_, err := parseAppleWebReturn("myapp://signin#error=invalid_request&state=st", "st")
		assert.ErrorContains(t, err, "invalid_request")
		assert.NotErrorIs(t, err, ErrCancelled)
	})
	t.Run("page dropped the fragment", func(t *testing.T) {
		_, err := parseAppleWebReturn("myapp://signin?state=st", "st")
		assert.ErrorContains(t, err, "no id_token")
	})
}

// A sheet that is a web page gets the app's return URL and the provider's
// authorization endpoint from discovery.
func TestAuthenticate_NativeSheetGetsRedirectAndEndpoint(t *testing.T) {
	p := newFakeProvider(t)
	var got sheetRequest
	useSheet(t, "native", nativeSheet{run: func(req sheetRequest) (*nativeCredential, error) {
		got = req
		return &nativeCredential{IDToken: p.token(t, req.clientID, req.nonce, nil)}, nil
	}})
	_, err := Authenticate(OIDCConfig{
		Provider: "native", Issuer: p.issuer, ClientID: "client", Nonce: "n-1",
		RedirectURI: "https://example.com/auth/apple",
	})
	require.NoError(t, err)
	assert.Equal(t, "https://example.com/auth/apple", got.redirectURI)
	assert.Equal(t, p.issuer+"/authorize", got.authEndpoint)
}
