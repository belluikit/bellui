package auth

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// A phone has no loopback listener its providers accept, so a provider with
// no sheet of the platform's own redirects to a URL the app supplies in
// OIDCConfig.RedirectURI (#1049). In a scheme the app owns, the platform's
// browser session hands it back: ASWebAuthenticationSession catches it on
// iOS, and on Android the Custom Tab's return reaches GoNativeActivity, which
// hands it to this package by the request's state. An https URL (#1792) is
// caught by ASWebAuthenticationSession's HTTPS callback on iOS 17.4 and later,
// and by Chrome's Auth Tab on Android, each after checking that the domain's
// site files name the app.

// phoneReturn is where a phone's browser flow expects the provider's
// redirect: a URL in a scheme the app owns, or an https URL on a domain whose
// site files name the app (#1792).
type phoneReturn struct {
	uri string
	// scheme is the custom scheme, for a redirect that is not https.
	scheme string
	// httpsHost and httpsPath are the https redirect's host and path, which
	// ASWebAuthenticationSession and Chrome's Auth Tab match it on.
	httpsHost, httpsPath string
}

// appRedirect checks a RedirectURI for a phone's browser flow.
func appRedirect(redirectURI string) (phoneReturn, error) {
	u, err := url.Parse(redirectURI)
	if err != nil || u.Scheme == "" {
		return phoneReturn{}, fmt.Errorf("RedirectURI %q is not an absolute URL", redirectURI)
	}
	if u.Fragment != "" || u.RawFragment != "" {
		return phoneReturn{}, fmt.Errorf("RedirectURI %q must not have a fragment", redirectURI)
	}
	switch strings.ToLower(u.Scheme) {
	case "http":
		return phoneReturn{}, fmt.Errorf("RedirectURI %q: a phone's sign-in returns to an https URL "+
			"or a URL in a scheme the app owns, never plain http", redirectURI)
	case "https":
		if u.Hostname() == "" || u.Port() != "" {
			return phoneReturn{}, fmt.Errorf("RedirectURI %q: an https redirect names a host and no port", redirectURI)
		}
		path := u.EscapedPath()
		if path == "" {
			path = "/"
		}
		return phoneReturn{uri: redirectURI, httpsHost: u.Hostname(), httpsPath: path}, nil
	}
	return phoneReturn{uri: redirectURI, scheme: u.Scheme}, nil
}

// phoneRedirect picks the redirect a phone's browser flow listens for: the
// app's RedirectURI when it gives one, or for "google" on iOS the redirect its
// iOS client ID implies.
func phoneRedirect(cfg OIDCConfig, platform string) (phoneReturn, error) {
	if cfg.RedirectURI != "" {
		return appRedirect(cfg.RedirectURI)
	}
	if platform == "iOS" && cfg.Provider == "google" {
		scheme, uri, err := googleIOSRedirect(cfg.ClientID)
		if err != nil {
			return phoneReturn{}, err
		}
		return phoneReturn{uri: uri, scheme: scheme}, nil
	}
	return phoneReturn{}, needsRedirectURI(cfg.Provider, platform)
}

// needsRedirectURI is the error for a provider with no flow of its own on a
// phone and no RedirectURI to return to.
func needsRedirectURI(provider, platform string) error {
	return fmt.Errorf("provider %q needs OIDCConfig.RedirectURI on %s: a URL in a scheme the app owns, "+
		"or an https URL on a domain associated with the app, registered with the provider as a redirect URI",
		provider, platform)
}

// parseRedirectReturn reads the code and state a provider's redirect carries
// in its query, or the error it sent instead.
func parseRedirectReturn(raw string) (code, state string, err error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", "", fmt.Errorf("redirect: %w", err)
	}
	q := u.Query()
	if e := q.Get("error"); e != "" {
		return "", "", errors.New("provider returned " + e + ": " + q.Get("error_description"))
	}
	if q.Get("code") == "" {
		return "", "", fmt.Errorf("redirect %s carries no code", u.Redacted())
	}
	return q.Get("code"), q.Get("state"), nil
}

// authURLState is the state an authorization URL carries, which the platform
// side matches the return against.
func authURLState(authURL string) (string, error) {
	u, err := url.Parse(authURL)
	if err != nil {
		return "", fmt.Errorf("authorization URL: %w", err)
	}
	s := u.Query().Get("state")
	if s == "" {
		return "", errors.New("authorization URL carries no state")
	}
	return s, nil
}
