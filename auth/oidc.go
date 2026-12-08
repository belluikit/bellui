// Package auth provides OIDC and OAuth 2.0 authentication.
//
// On a desktop the package implements the Authorization Code flow with PKCE,
// which is the recommended flow for native/desktop applications. It opens the
// user's system browser for authentication and receives the callback on a
// temporary localhost HTTP server.
//
// On phones the same [Authenticate] call uses the platform's own sign-in:
//
//   - "apple" on iOS shows the Sign in with Apple sheet. The app needs the
//     com.apple.developer.applesignin entitlement in ios/Entitlements.plist.
//   - "google" on Android uses Credential Manager. The app ships the
//     androidx.credentials and googleid libraries in android/libs, and
//     ClientID is the Web client ID: the audience of the token Google returns.
//   - "google" on iOS runs the PKCE flow in ASWebAuthenticationSession, with
//     ClientID the iOS client ID and the redirect on its reversed-ID scheme.
//   - "apple" on Android opens Apple's sign-in page in a Custom Tab, as
//     Apple documents for platforms without its SDK. ClientID is the Services
//     ID, which is the token's audience, and RedirectURI the HTTPS page
//     registered as its return URL; that page forwards Apple's answer to the
//     app (see [OIDCConfig.RedirectURI]). The result carries the ID token and
//     the authorization code but no email or name: Apple gives those only when
//     scopes are asked for, and then only by POST to a server.
//   - Any other OIDC provider (Microsoft, Okta, Keycloak, a custom one) runs
//     the PKCE flow in ASWebAuthenticationSession on iOS and in a Custom Tab
//     on Android. The provider redirects to [OIDCConfig.RedirectURI]: a URL
//     in a scheme the app owns, or an https URL on a domain associated with
//     the app, which Android catches in Chrome's Auth Tab.
//
// "github" returns an error on phones: its OAuth flow needs the loopback
// listener.
//
// Supported providers: Google, Microsoft (Entra ID), Apple, GitHub, Okta,
// Keycloak, and any custom OIDC-compliant provider.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// OIDCConfig configures an authentication flow.
type OIDCConfig struct {
	// Provider is a known provider key ("google", "microsoft", "apple",
	// "github", "okta", "keycloak") or "custom" for arbitrary OIDC providers.
	Provider string

	// Issuer is the OIDC issuer URL. For known providers this is set
	// automatically from the preset. Required for "okta", "keycloak",
	// and "custom" providers.
	Issuer string

	// ClientID is the OAuth 2.0 client identifier.
	ClientID string

	// Scopes to request. Defaults to ["openid", "email", "profile"], or to
	// ["user:email", "read:user"] for GitHub.
	Scopes []string

	// Nonce, when set, is the nonce sent in the authorization request; the
	// flow then requires the ID token to carry it. A server that issued it
	// can check the token against it, so a captured token cannot be replayed
	// against another request. Empty means a random nonce, checked the same
	// way but known only to this flow.
	//
	// Since: 1.3
	Nonce string

	// RedirectURI is the address the provider sends the browser back to, for
	// a sign-in on a phone, which has no loopback listener its providers
	// accept. A desktop ignores it, and so do the platforms' own sheets.
	//
	//   - Most providers (Microsoft, Okta, Keycloak, a custom one): a URL in a
	//     scheme the app owns, such as com.example.app:/oauth2redirect,
	//     registered with the provider as a redirect URI. On iOS
	//     ASWebAuthenticationSession catches it. On Android the browser hands it
	//     to the app, so the scheme must also be in the app's url_schemes.
	//   - Or, for those providers, an https URL on a domain associated with the
	//     app, such as https://example.com/auth/callback. The browser catches
	//     the redirect on its host and path, so the domain never serves that
	//     page. iOS needs iOS 17.4 or later and webcredentials:<host> in the
	//     app's associated domains (ios/Entitlements.plist), with the domain's
	//     apple-app-site-association listing the app under webcredentials.
	//     iOS reads that file through Apple's CDN, which can serve a copy
	//     hours old: a device that read one without the app refuses the link
	//     until it checks again, and every sign-in ends as ErrCancelled.
	//     Android needs a default browser with an Auth Tab (Chrome 137 or
	//     later), and the domain's assetlinks.json naming the app and its
	//     signing key. Plain http is refused.
	//   - "google" on iOS: optional. Without it the redirect is the iOS
	//     client ID reversed into a scheme, which Google registers for it.
	//   - "apple" on Android: the HTTPS page registered as the Services ID's
	//     return URL. Apple sends the answer to that page in its fragment, and
	//     the page forwards the fragment to the app at a URL in the app's
	//     url_schemes: see auth/apple_return.html for a page to host.
	//
	// The app's own URL handler never sees the URL the sign-in returns on;
	// Authenticate takes it.
	//
	// Since: 1.14
	RedirectURI string

	// Timeout for the entire flow. Defaults to 5 minutes.
	Timeout time.Duration
}

// OIDCResult contains the authenticated user's information.
type OIDCResult struct {
	Email        string `json:"email"`
	Name         string `json:"name"`
	Picture      string `json:"picture"`
	Sub          string `json:"sub"` // unique user identifier
	AccessToken  string `json:"-"`
	RefreshToken string `json:"-"`
	IDToken      string `json:"-"`

	// AuthorizationCode is the one-time code a native sign-in sheet returns
	// beside the ID token. Sign in with Apple on iOS gives one: the app's
	// server redeems it with Apple for the user's refresh token. The sheet
	// gives no access or refresh token itself. Empty for the other flows,
	// which redeem their code themselves.
	//
	// Since: 1.3
	AuthorizationCode string `json:"-"`
}

// ErrCancelled is the error Authenticate returns when the user closes the
// sign-in sheet or browser session without signing in. It is told apart with
// errors.Is. The desktop flow, which cannot see the browser tab close, never
// returns it.
//
// Since: 1.3
var ErrCancelled = errors.New("auth: sign-in cancelled")

// Authenticate runs the full OIDC Authorization Code + PKCE flow.
// It opens the system browser, waits for the callback, exchanges the
// code for tokens, and returns the user's claims.
//
// On iOS and Android it uses the platform's own sign-in where the package has
// one (see the package documentation), and returns the same verified claims.
// A user who closes the sheet gets [ErrCancelled].
func Authenticate(cfg OIDCConfig) (*OIDCResult, error) {
	// Apply defaults. Scopes are defaulted after the GitHub branch below:
	// GitHub is OAuth 2.0, not OpenID Connect, and has its own defaults.
	if cfg.Timeout == 0 {
		cfg.Timeout = 5 * time.Minute
	}

	// Resolve provider preset.
	preset, hasPreset := Providers[cfg.Provider]
	if hasPreset && cfg.Issuer == "" {
		cfg.Issuer = preset.Issuer
	}

	// GitHub uses a custom OAuth flow, not OIDC, and only over the loopback
	// listener.
	if cfg.Provider == "github" {
		if !loopbackFlows {
			return nil, fmt.Errorf("auth: provider %q has no sign-in flow on this platform", cfg.Provider)
		}
		return authenticateGitHub(cfg)
	}

	if len(cfg.Scopes) == 0 {
		cfg.Scopes = []string{"openid", "email", "profile"}
	}

	if cfg.Issuer == "" {
		return nil, fmt.Errorf("auth: issuer is required for provider %q", cfg.Provider)
	}

	nonce := cfg.Nonce
	if nonce == "" {
		var err error
		if nonce, err = randomString(32); err != nil {
			return nil, err
		}
	}

	if sheet, ok := nativeSheets[cfg.Provider]; ok {
		return authenticateNative(cfg, sheet, nonce)
	}

	// Step 1: OIDC Discovery.
	disc, err := discover(cfg.Issuer)
	if err != nil {
		return nil, fmt.Errorf("auth: discovery failed: %w", err)
	}

	// Step 2: Generate PKCE.
	verifier, challenge, err := generatePKCE()
	if err != nil {
		return nil, fmt.Errorf("auth: PKCE generation failed: %w", err)
	}

	// Step 3: Prepare the redirect: the loopback listener on a desktop.
	flow, err := newRedirectFlow(cfg)
	if err != nil {
		return nil, fmt.Errorf("auth: %w", err)
	}
	defer flow.Close()

	redirectURI := flow.RedirectURI()

	// Step 4: Build authorization URL.
	state, err := randomString(32)
	if err != nil {
		return nil, err
	}

	authURL := buildAuthURL(disc.AuthorizationEndpoint, cfg.ClientID, redirectURI,
		cfg.Scopes, state, nonce, challenge)

	// Steps 5 and 6: Show the user the URL and wait for the redirect.
	code, callbackState, err := flow.Authorize(authURL, cfg.Timeout)
	if err != nil {
		if errors.Is(err, ErrCancelled) {
			return nil, err
		}
		return nil, fmt.Errorf("auth: %w", err)
	}
	if callbackState != state {
		return nil, fmt.Errorf("auth: state mismatch (CSRF protection)")
	}

	// Step 7: Exchange code for tokens.
	tokenResp, err := exchangeCode(disc.TokenEndpoint, cfg.ClientID, code,
		redirectURI, verifier)
	if err != nil {
		return nil, fmt.Errorf("auth: token exchange failed: %w", err)
	}

	// Step 8: Verify the ID token signature and validate its claims. The
	// discovery document's issuer is authoritative for the `iss` check, and its
	// jwks_uri (required by OIDC) is used to verify the signature — fail closed
	// if it is absent rather than accepting an unverifiable token.
	if disc.JwksURI == "" {
		return nil, fmt.Errorf("auth: discovery document is missing jwks_uri; cannot verify ID token signature")
	}
	wantIssuer := disc.Issuer
	if wantIssuer == "" {
		wantIssuer = cfg.Issuer
	}
	result, err := parseIDToken(tokenResp.IDToken, idTokenChecks{
		issuer:   wantIssuer,
		clientID: cfg.ClientID,
		nonce:    nonce,
		jwksURI:  disc.JwksURI,
	})
	if err != nil {
		return nil, fmt.Errorf("auth: ID token validation failed: %w", err)
	}
	result.AccessToken = tokenResp.AccessToken
	result.RefreshToken = tokenResp.RefreshToken
	result.IDToken = tokenResp.IDToken

	return result, nil
}

// discoveryDoc holds the relevant fields from the OIDC discovery document.
type discoveryDoc struct {
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
	UserinfoEndpoint      string `json:"userinfo_endpoint"`
	JwksURI               string `json:"jwks_uri"`
	Issuer                string `json:"issuer"`
}

func discover(issuer string) (*discoveryDoc, error) {
	if err := requireHTTPS("issuer", issuer); err != nil {
		return nil, err
	}
	wellKnown := strings.TrimSuffix(issuer, "/") + "/.well-known/openid-configuration"
	resp, err := httpClient.Get(wellKnown)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("discovery returned %d", resp.StatusCode)
	}

	var doc discoveryDoc
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return nil, fmt.Errorf("decode discovery: %w", err)
	}

	// OIDC requires the discovery document's own issuer to match the issuer we
	// requested it from — this defends against a substituted discovery document
	// pointing us at attacker-controlled endpoints.
	if !issuerMatches(doc.Issuer, issuer) {
		return nil, fmt.Errorf("discovery issuer %q does not match requested issuer %q", doc.Issuer, issuer)
	}
	for _, e := range []struct{ name, url string }{
		{"authorization_endpoint", doc.AuthorizationEndpoint},
		{"token_endpoint", doc.TokenEndpoint},
		{"jwks_uri", doc.JwksURI},
	} {
		if e.url == "" {
			continue // each flow says which ones it needs
		}
		if err := requireHTTPS(e.name, e.url); err != nil {
			return nil, err
		}
	}
	return &doc, nil
}

// requireHTTPS refuses an OIDC URL that is not https, as Discovery 1.0 §3
// requires of the issuer and the endpoints (#1812). Plain http is allowed only
// on a loopback host, where nothing leaves the machine: a local identity
// provider in development, and the tests' servers. The authorization endpoint
// is also what openBrowser is handed, so this limits that to web URLs.
func requireHTTPS(name, raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("%s %q: %w", name, raw, err)
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		if u.Host == "" {
			return fmt.Errorf("%s %q has no host", name, raw)
		}
		return nil
	case "http":
		if isLoopbackHost(u.Hostname()) {
			return nil
		}
	}
	return fmt.Errorf("%s %q must be an https URL", name, raw)
}

// isLoopbackHost reports whether host names this machine.
func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// issuerMatches reports whether a discovery document's issuer matches the issuer
// we requested. Multi-tenant providers (Microsoft's /common endpoint) publish a
// templated issuer such as ".../{tenantid}/v2.0"; the concrete tenant is only
// known once the ID token arrives. Such an issuer is accepted only as the
// template of the one requested, with {tenantid} standing for one path segment
// of it, and the token's iss check then fills the template from the token's
// tid claim (tokenIssuerMatches). Any issuer containing "{" used to pass here,
// and the token was then compared with the template itself, which no
// Microsoft token could match (#1809).
func issuerMatches(discovered, requested string) bool {
	if !strings.Contains(discovered, "{") {
		return discovered == requested
	}
	_, ok := tenantSegment(discovered, requested)
	return ok
}

// tokenIssuerMatches reports whether an ID token's iss is the issuer wanted.
// A templated issuer is filled from the token's own tid claim, as Microsoft
// documents for multi-tenant apps.
func tokenIssuerMatches(c idTokenClaims, want string) bool {
	if !strings.Contains(want, "{") {
		return c.Iss == want
	}
	tenant, ok := tenantSegment(want, c.Iss)
	return ok && tenant == c.Tid
}

// tenantPlaceholder is the one issuer template Bellui fills: Microsoft's.
const tenantPlaceholder = "{tenantid}"

// tenantSegment returns the part of issuer that stands where template has
// {tenantid}, and whether issuer is the template filled with one non-empty
// path segment. A template with any other placeholder, or more than one,
// matches nothing.
func tenantSegment(template, issuer string) (string, bool) {
	prefix, suffix, ok := strings.Cut(template, tenantPlaceholder)
	if !ok || strings.Contains(prefix, "{") || strings.Contains(suffix, "{") {
		return "", false
	}
	// The placeholder is a whole path segment of an absolute URL: a bare
	// "{tenantid}" would make any issuer its own template.
	if u, err := url.Parse(prefix); err != nil || u.Scheme == "" || u.Host == "" || !strings.HasSuffix(prefix, "/") {
		return "", false
	}
	if suffix != "" && suffix[0] != '/' {
		return "", false
	}
	if len(issuer) <= len(prefix)+len(suffix) || !strings.HasPrefix(issuer, prefix) || !strings.HasSuffix(issuer, suffix) {
		return "", false
	}
	segment := issuer[len(prefix) : len(issuer)-len(suffix)]
	if strings.ContainsAny(segment, "/{}") {
		return "", false
	}
	return segment, true
}

// tokenResponse holds the token endpoint response.
type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	IDToken      string `json:"id_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
}

func exchangeCode(tokenEndpoint, clientID, code, redirectURI, verifier string) (*tokenResponse, error) {
	data := url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {clientID},
		"code":          {code},
		"redirect_uri":  {redirectURI},
		"code_verifier": {verifier},
	}

	resp, err := httpClient.PostForm(tokenEndpoint, data)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token exchange returned %d: %s", resp.StatusCode, string(body))
	}

	var tr tokenResponse
	if err := json.Unmarshal(body, &tr); err != nil {
		return nil, fmt.Errorf("decode token response: %w", err)
	}
	return &tr, nil
}

// idTokenChecks holds the values an ID token is validated against.
type idTokenChecks struct {
	issuer   string // expected `iss` (from OIDC discovery)
	clientID string // expected to appear in `aud`
	nonce    string // expected `nonce` (replay protection)
	jwksURI  string // JWKS endpoint for signature verification; "" skips it
}

// idTokenClaims are the registered/standard claims we read from an ID token.
type idTokenClaims struct {
	Sub     string          `json:"sub"`
	Email   string          `json:"email"`
	Name    string          `json:"name"`
	Picture string          `json:"picture"`
	Iss     string          `json:"iss"`
	Aud     json.RawMessage `json:"aud"` // string or []string per JWT spec
	Azp     string          `json:"azp"`
	Nbf     int64           `json:"nbf"`
	Exp     int64           `json:"exp"`
	Nonce   string          `json:"nonce"`
	// Tid is Microsoft's tenant ID. It fills a templated issuer such as
	// ".../{tenantid}/v2.0" for the iss check (#1809).
	Tid string `json:"tid"`
}

// clockSkewLeeway tolerates small clock differences when checking expiry.
const clockSkewLeeway = 2 * time.Minute

// parseIDToken validates a JWT ID token's signature and standard claims.
//
// When checks.jwksURI is set, the token's signature is cryptographically
// verified against the provider's JWKS first (rejecting alg:none and HMAC
// confusion); the signature step is skipped only when no JWKS endpoint is
// available. The registered claims are then validated: `iss` must match the
// discovered issuer, `aud` must contain our client ID, `exp` must be in the
// future, and `nonce` must round-trip the value sent in the auth request.
func parseIDToken(idToken string, checks idTokenChecks) (*OIDCResult, error) {
	parts := strings.Split(idToken, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid JWT format")
	}

	if checks.jwksURI != "" {
		if err := verifyJWTSignature(idToken, checks.jwksURI); err != nil {
			return nil, fmt.Errorf("signature verification failed: %w", err)
		}
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("decode JWT payload: %w", err)
	}

	var claims idTokenClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, fmt.Errorf("decode claims: %w", err)
	}

	if err := validateClaims(claims, checks); err != nil {
		return nil, err
	}

	return &OIDCResult{
		Sub:     claims.Sub,
		Email:   claims.Email,
		Name:    claims.Name,
		Picture: claims.Picture,
	}, nil
}

// validateClaims enforces the registered-claim checks in idTokenChecks.
func validateClaims(c idTokenClaims, checks idTokenChecks) error {
	if checks.issuer != "" && !tokenIssuerMatches(c, checks.issuer) {
		if strings.Contains(checks.issuer, "{") {
			return fmt.Errorf("issuer mismatch: token %q with tid %q, expected %q", c.Iss, c.Tid, checks.issuer)
		}
		return fmt.Errorf("issuer mismatch: token %q, expected %q", c.Iss, checks.issuer)
	}
	if checks.clientID != "" && !audienceContains(c.Aud, checks.clientID) {
		return fmt.Errorf("audience does not include client ID")
	}
	if c.Exp == 0 {
		return fmt.Errorf("missing exp claim")
	}
	if time.Now().After(time.Unix(c.Exp, 0).Add(clockSkewLeeway)) {
		return fmt.Errorf("ID token expired")
	}
	if checks.nonce != "" && c.Nonce != checks.nonce {
		return fmt.Errorf("nonce mismatch (replay protection)")
	}
	return validateAudienceAndNbf(c, checks)
}

// validateAudienceAndNbf applies the OIDC Core §3.1.3.7 checks that
// validateClaims did not (#1812): an audience other than the client is one
// the client does not trust, so the token is refused (step 3, a MUST); with
// more than one audience, azp must name the client (steps 4 and 5); and a
// token is not used before its nbf.
//
// azp is checked only with more than one audience. Google's Android sign-in
// returns a token whose aud is the web client and whose azp is the Android
// client, and it must keep passing.
func validateAudienceAndNbf(c idTokenClaims, checks idTokenChecks) error {
	if checks.clientID != "" {
		auds, err := audiences(c.Aud)
		if err != nil {
			return err
		}
		for _, a := range auds {
			if a != checks.clientID {
				return fmt.Errorf("ID token names an audience other than the client: %q", a)
			}
		}
		if len(auds) > 1 && c.Azp != checks.clientID {
			return fmt.Errorf("ID token has %d audiences and azp %q is not the client", len(auds), c.Azp)
		}
	}
	if c.Nbf != 0 && time.Now().Add(clockSkewLeeway).Before(time.Unix(c.Nbf, 0)) {
		return fmt.Errorf("ID token not valid yet")
	}
	return nil
}

// audienceContains reports whether the JWT `aud` claim (a string or an array
// of strings) includes the given client ID.
func audienceContains(raw json.RawMessage, clientID string) bool {
	if len(raw) == 0 {
		return false
	}
	var single string
	if err := json.Unmarshal(raw, &single); err == nil {
		return single == clientID
	}
	var multi []string
	if err := json.Unmarshal(raw, &multi); err == nil {
		for _, a := range multi {
			if a == clientID {
				return true
			}
		}
	}
	return false
}

// audiences decodes the aud claim, a string or an array of strings.
func audiences(raw json.RawMessage) ([]string, error) {
	var single string
	if err := json.Unmarshal(raw, &single); err == nil {
		return []string{single}, nil
	}
	var multi []string
	if err := json.Unmarshal(raw, &multi); err != nil {
		return nil, fmt.Errorf("decode aud claim: %w", err)
	}
	return multi, nil
}

// PKCE helpers.

func generatePKCE() (verifier, challenge string, err error) {
	verifier, err = randomString(64)
	if err != nil {
		return "", "", err
	}
	h := sha256.Sum256([]byte(verifier))
	challenge = base64.RawURLEncoding.EncodeToString(h[:])
	return verifier, challenge, nil
}

func randomString(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b)[:n], nil
}

func buildAuthURL(endpoint, clientID, redirectURI string, scopes []string, state, nonce, challenge string) string {
	v := url.Values{
		"response_type":         {"code"},
		"client_id":             {clientID},
		"redirect_uri":          {redirectURI},
		"scope":                 {strings.Join(scopes, " ")},
		"state":                 {state},
		"nonce":                 {nonce}, // bound into the ID token for replay protection
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
		"access_type":           {"offline"}, // request refresh token
		"prompt":                {"consent"}, // ensure refresh token for Google
	}
	return endpoint + "?" + v.Encode()
}

var httpClient = &http.Client{Timeout: 30 * time.Second}
