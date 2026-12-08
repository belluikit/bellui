package app

import (
	"errors"
	"net/url"
	"strings"
)

// errURLLooksLikeOption is returned by the desktop OpenURL when the URL starts
// with '-'. The desktop openers (open, xdg-open, rundll32) take the URL as a
// command-line argument, and macOS open reads "-aCalculator" as "launch the
// application Calculator" (GHSA-j7j4-f4rr-82m6).
var errURLLooksLikeOption = errors.New("refusing to open a URL that starts with '-', which the system opener would read as an option")

// openerArg returns the URL as the argument the desktop openers are given, or
// an error when there is no URL or it would be read as an option. Passing "--"
// first is not enough on its own: xdg-open refuses "--" unless
// XDG_UTILS_ENABLE_DOUBLE_HYPEN is set (xdg-utils 1.2.1), so the check is made
// here, on every desktop.
func openerArg(u *url.URL) (string, error) {
	if u == nil {
		return "", errors.New("no URL to open")
	}
	s := u.String()
	if strings.HasPrefix(s, "-") {
		return "", errURLLooksLikeOption
	}
	return s, nil
}
