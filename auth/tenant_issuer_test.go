// The flow needs in-process httptest servers, which cannot listen inside a
// browser (#77's split, as in oidc_flow_test.go).
//go:build !wasm

package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testTenant = "9188040d-6c67-4c5b-b112-36a304b66dad"

// TestAuthenticate_TemplatedIssuer drives the whole flow against a fake
// Microsoft: discovery at .../common/v2.0 publishes the templated issuer
// .../{tenantid}/v2.0, and the ID token names the user's tenant in iss and
// tid. #1809: the token's iss was compared with the template itself, so no
// Microsoft sign-in could pass.
func TestAuthenticate_TemplatedIssuer(t *testing.T) {
	key := newRSAKey(t)

	for _, tc := range []struct {
		name   string
		claims func(base string) map[string]any
		ok     bool
	}{
		{"the user's tenant", func(base string) map[string]any {
			return map[string]any{"iss": base + "/" + testTenant + "/v2.0", "tid": testTenant}
		}, true},
		{"iss of another tenant than tid", func(base string) map[string]any {
			return map[string]any{"iss": base + "/other-tenant/v2.0", "tid": testTenant}
		}, false},
		{"the template itself", func(base string) map[string]any {
			return map[string]any{"iss": base + "/{tenantid}/v2.0", "tid": testTenant}
		}, false},
		{"no tid", func(base string) map[string]any {
			return map[string]any{"iss": base + "/" + testTenant + "/v2.0"}
		}, false},
		{"another issuer", func(string) map[string]any {
			return map[string]any{"iss": "https://evil.example.com/" + testTenant + "/v2.0", "tid": testTenant}
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var nonce string
			srv := httptest.NewServer(nil)
			defer srv.Close()
			mux := http.NewServeMux()
			mux.HandleFunc("/common/v2.0/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
				_ = json.NewEncoder(w).Encode(discoveryDoc{
					Issuer:                srv.URL + "/{tenantid}/v2.0",
					AuthorizationEndpoint: srv.URL + "/authorize",
					TokenEndpoint:         srv.URL + "/token",
					JwksURI:               srv.URL + "/keys",
				})
			})
			mux.HandleFunc("/keys", func(w http.ResponseWriter, _ *http.Request) {
				_ = json.NewEncoder(w).Encode(jwksDoc{Keys: []jwk{rsaJWK("k1", &key.PublicKey)}})
			})
			mux.HandleFunc("/token", func(w http.ResponseWriter, _ *http.Request) {
				claims := tc.claims(srv.URL)
				claims["sub"], claims["aud"], claims["nonce"] = "user-1", "client", nonce
				claims["exp"] = time.Now().Add(time.Hour).Unix()
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"access_token":"at","id_token":%q}`, signRS256(t, key, "k1", claims))
			})
			srv.Config.Handler = mux

			orig := openBrowser
			openBrowser = func(u string) error {
				auth, err := url.Parse(u)
				if err != nil {
					return err
				}
				q := auth.Query()
				nonce = q.Get("nonce")
				cb := q.Get("redirect_uri") + "?code=c&state=" + url.QueryEscape(q.Get("state"))
				go func() {
					if resp, err := http.Get(cb); err == nil {
						resp.Body.Close()
					}
				}()
				return nil
			}
			defer func() { openBrowser = orig }()

			res, err := Authenticate(OIDCConfig{
				Provider: "custom", Issuer: srv.URL + "/common/v2.0", ClientID: "client", Timeout: 10 * time.Second,
			})
			if tc.ok {
				require.NoError(t, err)
				assert.Equal(t, "user-1", res.Sub)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), "issuer mismatch")
		})
	}
}

// #1809: a templated discovery issuer is accepted only as the template of the
// issuer requested, with {tenantid} standing for one path segment. Any issuer
// containing "{" used to pass.
func TestIssuerMatches_Templated(t *testing.T) {
	const ms = "https://login.microsoftonline.com"
	assert.True(t, issuerMatches(ms+"/{tenantid}/v2.0", ms+"/common/v2.0"))
	assert.True(t, issuerMatches(ms+"/{tenantid}/v2.0", ms+"/organizations/v2.0"))
	assert.True(t, issuerMatches(ms+"/{tenantid}/v2.0", ms+"/"+testTenant+"/v2.0"))

	assert.False(t, issuerMatches("https://evil.example.com/{tenantid}/v2.0", ms+"/common/v2.0"))
	assert.False(t, issuerMatches(ms+"/{tenantid}/v2.0", ms+"/common/v1.0"))
	assert.False(t, issuerMatches(ms+"/{tenantid}/v2.0", ms+"/a/b/v2.0"))
	assert.False(t, issuerMatches(ms+"/{tenantid}/v2.0", ms+"//v2.0"))
	assert.False(t, issuerMatches(ms+"/{other}/v2.0", ms+"/common/v2.0"))
	assert.False(t, issuerMatches("{tenantid}", "anything"))
	assert.False(t, issuerMatches(ms+"/{tenantid}/{tenantid}", ms+"/a/b"))
	assert.False(t, issuerMatches(ms+"/x{tenantid}/v2.0", ms+"/xcommon/v2.0"), "the placeholder is a whole segment")
	assert.False(t, issuerMatches(ms+"/{tenantid}x/v2.0", ms+"/commonx/v2.0"), "the placeholder is a whole segment")
}

// The token's iss check fills the template from the token's own tid.
func TestValidateClaims_TemplatedIssuer(t *testing.T) {
	const tmpl = "https://login.microsoftonline.com/{tenantid}/v2.0"
	checks := idTokenChecks{issuer: tmpl}
	claims := func(iss, tid string) idTokenClaims {
		return idTokenClaims{Iss: iss, Tid: tid, Exp: time.Now().Add(time.Hour).Unix()}
	}
	assert.NoError(t, validateClaims(claims(strings.Replace(tmpl, "{tenantid}", testTenant, 1), testTenant), checks))
	assert.Error(t, validateClaims(claims(strings.Replace(tmpl, "{tenantid}", "x", 1), testTenant), checks))
	assert.Error(t, validateClaims(claims(tmpl, ""), checks), "an empty tid fills nothing in")
	assert.Error(t, validateClaims(claims("https://login.microsoftonline.com/a/b/v2.0", "a/b"), checks), "a tid is one path segment")
}
