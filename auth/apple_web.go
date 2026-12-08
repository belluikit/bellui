package auth

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// Sign in with Apple's web flow, for platforms without Apple's own sheet
// (#1776). The app opens Apple's authorize page in a browser tab. Apple sends
// the browser to the app's HTTPS return page with the answer in the fragment
// (#code=…&id_token=…&state=…). That page forwards the fragment to the app,
// and the platform side hands back the URL the app was opened with. This file
// builds the request and reads that URL; the platform side moves them.
//
// The request asks for code and id_token in the fragment and no scopes. Apple
// allows scopes only with response_mode=form_post, which would need a server
// to receive the POST. Without scopes the token carries no email, and Apple
// gives no name.

// appleUserCancelled is the error Apple's authorize page returns when the
// user cancels on it.
const appleUserCancelled = "user_cancelled_authorize"

// appleWebAuthURL builds the authorization request. clientID is the Services
// ID, redirectURI the return page registered for it, and nonce the value the
// token is to carry.
func appleWebAuthURL(endpoint, clientID, redirectURI, state, nonce string) (string, error) {
	if redirectURI == "" {
		return "", errors.New("sign in with Apple here needs OIDCConfig.RedirectURI: " +
			"the HTTPS page registered as the Services ID's return URL, which forwards Apple's answer to the app")
	}
	r, err := url.Parse(redirectURI)
	if err != nil || r.Scheme == "" || r.Host == "" {
		return "", fmt.Errorf("RedirectURI %q is not an absolute URL", redirectURI)
	}
	if r.Fragment != "" || r.RawFragment != "" {
		// Apple refuses a return URL with a fragment: the answer goes there.
		return "", fmt.Errorf("RedirectURI %q must not have a fragment", redirectURI)
	}
	if !strings.EqualFold(r.Scheme, "https") {
		// The page Apple returns to carries the ID token; appRedirect refuses
		// plain http on phones for the same reason (#1812).
		return "", fmt.Errorf("RedirectURI %q must be an https URL", redirectURI)
	}
	if endpoint == "" {
		return "", errors.New("discovery document has no authorization_endpoint")
	}
	v := url.Values{
		"client_id":     {clientID},
		"redirect_uri":  {redirectURI},
		"response_type": {"code id_token"},
		"response_mode": {"fragment"},
		"state":         {state},
		"nonce":         {nonce},
	}
	return endpoint + "?" + v.Encode(), nil
}

// parseAppleWebReturn reads the URL the return page opened the app with. The
// answer's parameters are in its fragment, as Apple sent them; a page that
// moved them to the query works too. state must be the request's.
func parseAppleWebReturn(raw, state string) (*nativeCredential, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("return URL: %w", err)
	}
	params := u.Query()
	if frag, err := url.ParseQuery(u.EscapedFragment()); err == nil {
		for k, vs := range frag {
			params[k] = vs
		}
	}
	if params.Get("state") != state {
		return nil, errors.New("state mismatch (CSRF protection)")
	}
	if e := params.Get("error"); e != "" {
		if e == appleUserCancelled {
			return nil, ErrCancelled
		}
		return nil, fmt.Errorf("apple returned %s", e)
	}
	idToken := params.Get("id_token")
	if idToken == "" {
		return nil, errors.New("the return URL has no id_token: the return page must forward the fragment Apple sent it")
	}
	return &nativeCredential{IDToken: idToken, AuthorizationCode: params.Get("code")}, nil
}
