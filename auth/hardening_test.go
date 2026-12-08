// These fetch JWKS and discovery documents from in-process httptest servers,
// which cannot listen inside a browser (#77's split, as in jwks_test.go).
//go:build !wasm

package auth

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// #1812: the issuer and the endpoints discovery returns are https, or plain
// http on a loopback host only (Discovery 1.0 §3).
func TestRequireHTTPS(t *testing.T) {
	for _, ok := range []string{
		"https://accounts.google.com", "http://127.0.0.1:8080/x", "http://localhost:9000", "http://[::1]:1/",
	} {
		assert.NoError(t, requireHTTPS("issuer", ok), ok)
	}
	for _, bad := range []string{
		"http://accounts.google.com", "http://10.0.0.1", "file:///etc/passwd", "javascript:alert(1)", "https://", "accounts.google.com",
	} {
		assert.Error(t, requireHTTPS("issuer", bad), bad)
	}
}

func TestDiscover_RefusesPlainHTTP(t *testing.T) {
	_, err := discover("http://issuer.example.com")
	require.Error(t, err, "a plain http issuer is refused before it is fetched")
	assert.Contains(t, err.Error(), "must be an https URL")

	for _, doc := range []discoveryDoc{
		{AuthorizationEndpoint: "http://idp.example.com/auth"},
		{TokenEndpoint: "http://idp.example.com/token"},
		{JwksURI: "http://idp.example.com/keys"},
	} {
		uri := discoveryServer(t, doc)
		doc.Issuer = uri
		uri = discoveryServer(t, doc)
		_, err := discover(uri)
		assert.Error(t, err, "%+v", doc)
	}
}

// signEC signs claims with priv under the header alg given, with the digest
// that alg names, as a token from a hostile or broken provider could.
func signEC(t *testing.T, priv *ecdsa.PrivateKey, alg string, h crypto.Hash, kid string, claims map[string]any) string {
	t.Helper()
	si := signingInput(map[string]any{"alg": alg, "typ": "JWT", "kid": kid}, claims)
	d := h.New()
	d.Write([]byte(si))
	r, s, err := ecdsa.Sign(rand.Reader, priv, d.Sum(nil))
	require.NoError(t, err)
	size := (priv.Curve.Params().BitSize + 7) / 8
	out := make([]byte, 2*size)
	r.FillBytes(out[:size])
	s.FillBytes(out[size:])
	return si + "." + b64(out)
}

func p384JWK(t *testing.T, kid string, pub *ecdsa.PublicKey) jwk {
	t.Helper()
	raw, err := pub.Bytes()
	require.NoError(t, err)
	return jwk{Kty: "EC", Kid: kid, Crv: "P-384", X: b64(raw[1:49]), Y: b64(raw[49:97])}
}

// #1812: an EC key is used only with the algorithm defined on its curve
// (RFC 7518 §3.4). An ES256 token signed with a P-384 key verified.
func TestVerify_CurveMustMatchAlg(t *testing.T) {
	defaultJWKS.reset()
	priv, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	require.NoError(t, err)
	uri := jwksServer(t, p384JWK(t, "k", &priv.PublicKey))

	assert.Error(t, verifyJWTSignature(signEC(t, priv, "ES256", crypto.SHA256, "k", map[string]any{"sub": "x"}), uri))
	assert.NoError(t, verifyJWTSignature(signEC(t, priv, "ES384", crypto.SHA384, "k", map[string]any{"sub": "x"}), uri))
}

// #1812: a key marked for encryption, or for another algorithm, does not
// verify a signature.
func TestVerify_KeyUseAndAlg(t *testing.T) {
	priv := newRSAKey(t)
	tok := signRS256(t, priv, "k", map[string]any{"sub": "x"})

	enc := rsaJWK("k", &priv.PublicKey)
	enc.Use = "enc"
	defaultJWKS.reset()
	assert.Error(t, verifyJWTSignature(tok, jwksServer(t, enc)), "use=enc")

	other := rsaJWK("k", &priv.PublicKey)
	other.Alg = "RS384"
	defaultJWKS.reset()
	assert.Error(t, verifyJWTSignature(tok, jwksServer(t, other)), "alg=RS384")

	sig := rsaJWK("k", &priv.PublicKey)
	sig.Use = "sig"
	defaultJWKS.reset()
	assert.NoError(t, verifyJWTSignature(tok, jwksServer(t, sig)))
}

// #1812: with two keys under one kid, each is tried. The last one listed won
// alone, so the right key listed first never verified.
func TestVerify_DuplicateKid(t *testing.T) {
	defaultJWKS.reset()
	right, wrong := newRSAKey(t), newRSAKey(t)
	uri := jwksServer(t, rsaJWK("k", &right.PublicKey), rsaJWK("k", &wrong.PublicKey))
	assert.NoError(t, verifyJWTSignature(signRS256(t, right, "k", map[string]any{"sub": "x"}), uri))
	assert.Error(t, verifyJWTSignature(signRS256(t, newRSAKey(t), "k", map[string]any{"sub": "x"}), uri))
}

// #1812: an RSA key under 2048 bits is refused (RFC 7518 §3.3).
func TestVerify_ShortRSAKey(t *testing.T) {
	defaultJWKS.reset()
	priv, err := rsa.GenerateKey(rand.Reader, 1024)
	require.NoError(t, err)
	err = verifyJWTSignature(signRS256(t, priv, "k", map[string]any{"sub": "x"}), jwksServer(t, rsaJWK("k", &priv.PublicKey)))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "under 2048")
}

// #1812: OIDC Core §3.1.3.7 audience and azp checks, and nbf.
func TestValidateClaims_AudienceAzpNbf(t *testing.T) {
	checks := idTokenChecks{clientID: "client"}
	claims := func(aud any, azp string, nbf int64) idTokenClaims {
		raw, _ := json.Marshal(aud)
		return idTokenClaims{Aud: raw, Azp: azp, Nbf: nbf, Exp: time.Now().Add(time.Hour).Unix()}
	}
	now := time.Now()

	assert.NoError(t, validateClaims(claims("client", "", 0), checks))
	assert.NoError(t, validateClaims(claims("client", "android-client", 0), checks),
		"one audience: azp is not checked (Google's Android sign-in names its Android client there)")
	assert.NoError(t, validateClaims(claims([]string{"client", "client"}, "client", 0), checks))
	assert.NoError(t, validateClaims(claims("client", "", now.Add(-time.Hour).Unix()), checks))
	assert.NoError(t, validateClaims(claims("client", "", now.Add(time.Minute).Unix()), checks), "within the clock leeway")

	assert.Error(t, validateClaims(claims([]string{"client", "other"}, "client", 0), checks), "an audience the client does not trust")
	assert.Error(t, validateClaims(claims([]string{"client", "client"}, "other", 0), checks), "two audiences and azp is another client")
	assert.Error(t, validateClaims(claims([]string{"client", "client"}, "", 0), checks), "two audiences and no azp")
	assert.Error(t, validateClaims(claims("client", "", now.Add(time.Hour).Unix()), checks), "not valid before an hour from now")
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// #1812: GitHub's code and PKCE verifier go in the form body of the POST, not
// in its URL (RFC 6749 §4.1.3).
func TestExchangeGitHubCode_FormBody(t *testing.T) {
	var got *http.Request
	var body string
	orig := httpClient
	httpClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		got = r
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		return &http.Response{
			StatusCode: 200,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{"access_token":"at"}`)),
		}, nil
	})}
	defer func() { httpClient = orig }()

	_, err := exchangeGitHubCode("cid", "the-code", "http://127.0.0.1:1/callback", "the-verifier")
	require.NoError(t, err)
	assert.Equal(t, http.MethodPost, got.Method)
	assert.Empty(t, got.URL.RawQuery, "nothing in the URL")
	assert.Equal(t, "application/x-www-form-urlencoded", got.Header.Get("Content-Type"))
	assert.Contains(t, body, "code=the-code")
	assert.Contains(t, body, "code_verifier=the-verifier")
}

// #1812: Sign in with Apple on the web returns its ID token to RedirectURI,
// which must be https, as appRedirect requires on phones.
func TestAppleWebAuthURL_RefusesHTTP(t *testing.T) {
	_, err := appleWebAuthURL("https://appleid.apple.com/auth/authorize", "svc", "http://example.com/return", "s", "n")
	assert.Error(t, err)
	_, err = appleWebAuthURL("https://appleid.apple.com/auth/authorize", "svc", "https://example.com/return", "s", "n")
	assert.NoError(t, err)
}
