package auth

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// A phone has no loopback listener its providers accept, so a provider with
// no sheet of the platform's own redirects to a URL the app supplies in
// OIDCConfig.RedirectURI (#1049): one in a scheme the app owns, which the
// platform's browser session hands back to the app. ASWebAuthenticationSession
// catches it on iOS; on Android the Custom Tab's return reaches
// GoNativeActivity, which hands it to this package by the request's state.

// appSchemeRedirect checks a RedirectURI for a phone's browser flow and
// returns its scheme. An https URL would need a universal link or an App Link,
// which the flow cannot take yet (#1792).
func appSchemeRedirect(redirectURI string) (scheme string, err error) {
	u, err := url.Parse(redirectURI)
	if err != nil || u.Scheme == "" {
		return "", fmt.Errorf("RedirectURI %q is not an absolute URL", redirectURI)
	}
	if u.Fragment != "" || u.RawFragment != "" {
		return "", fmt.Errorf("RedirectURI %q must not have a fragment", redirectURI)
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		return "", fmt.Errorf("RedirectURI %q: sign-in on a phone returns to a URL in a scheme the app owns, "+
			"such as com.example.app:/oauth2redirect; an http or https redirect is not supported here", redirectURI)
	}
	return u.Scheme, nil
}

// phoneRedirect picks the redirect a phone's browser flow listens for: the
// app's RedirectURI when it gives one, or for "google" on iOS the redirect its
// iOS client ID implies. It returns the URL's scheme, which iOS's session
// listens on, and the URL itself.
func phoneRedirect(cfg OIDCConfig, platform string) (scheme, uri string, err error) {
	if cfg.RedirectURI != "" {
		scheme, err := appSchemeRedirect(cfg.RedirectURI)
		if err != nil {
			return "", "", err
		}
		return scheme, cfg.RedirectURI, nil
	}
	if platform == "iOS" && cfg.Provider == "google" {
		return googleIOSRedirect(cfg.ClientID)
	}
	return "", "", needsRedirectURI(cfg.Provider, platform)
}

// needsRedirectURI is the error for a provider with no flow of its own on a
// phone and no RedirectURI to return to.
func needsRedirectURI(provider, platform string) error {
	return fmt.Errorf("provider %q needs OIDCConfig.RedirectURI on %s: a URL in a scheme the app owns, "+
		"registered with the provider as a redirect URI", provider, platform)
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
