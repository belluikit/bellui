// Command oidcprobe verifies sign-in with an OIDC provider that has no sheet
// of the platform's own (#1049) on a phone, end to end against a real
// Keycloak: the PKCE flow in ASWebAuthenticationSession on iOS or a Custom Tab
// on Android, the provider's redirect to this app's own scheme
// (OIDCConfig.RedirectURI), the code exchange, and the ID token's
// verification (signature against Keycloak's keys, issuer, audience, nonce).
// Closing the browser must give auth.ErrCancelled. Built with an https
// redirect (drive.sh https), it checks the same through Chrome's Auth Tab on
// Android and ASWebAuthenticationSession's HTTPS callback on iOS (#1792).
//
// It makes one Authenticate call per mode in plan and prints a RESULT line for
// each (stdout; logcat tag Bellui on Android, prefix OIDCPROBE). The app's own
// URL handler must never fire: an OIDCPROBE LEAK line means the return URL
// reached it. drive.sh starts Keycloak, builds, runs and checks it.
//
// The issuer is issuer.txt, embedded at build time: drive.sh writes it, since
// an Android phone reaches Keycloak at localhost through adb reverse and an
// iPad at the Mac's address.
package main

import (
	_ "embed"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/auth"
	"github.com/belluikit/bellui/v2/widget"
)

//go:embed issuer.txt
var issuerFile string

// redirectFile is the RedirectURI, one the Keycloak client allows: by default
// belluioidcprobe:/cb, in the scheme manifest.pxf registers; drive.sh writes
// https://daysong.app/oidcprobe/cb for an https build (#1792).
//
//go:embed redirect.txt
var redirectFile string

// plan is what each attempt expects of whoever drives the browser:
//
//	back   close the browser without signing in: ErrCancelled. First,
//	       while Keycloak has no session: once it has one, it redirects
//	       before anyone can close the page
//	login  sign in on Keycloak's form
//	sso    nothing: Keycloak still has the session from the sign-in and
//	       redirects at once, with no user gesture on the page
//
// drive.sh ends the user's Keycloak sessions before a run (kc-logout).
var plan = []string{"back", "login", "sso"}

func logf(format string, args ...any) {
	fmt.Printf("OIDCPROBE "+format+"\n", args...)
}

func main() {
	a := app.NewWithID("com.trendvidia.oidcprobe")
	if oh, ok := a.(bellui.OpenHandlerApp); ok {
		oh.SetOnURLOpened(func(u *url.URL) { logf("LEAK the app's URL handler got %s", u) })
	}
	status := widget.NewLabel("oidcprobe (#1049)")
	var once sync.Once
	a.Lifecycle().SetOnStarted(func() { once.Do(func() { go run(status) }) })
	w := a.NewWindow("oidcprobe")
	w.SetContent(status)
	bellui.ShowAndRun(w)
}

func run(status *widget.Label) {
	issuer := strings.TrimSpace(issuerFile)
	redirect := strings.TrimSpace(redirectFile)
	logf("issuer %s redirect %s", issuer, redirect)
	for i, mode := range plan {
		n := i + 1
		time.Sleep(3 * time.Second)
		logf("attempt %d mode=%s", n, mode)
		bellui.Do(func() { status.SetText(fmt.Sprintf("attempt %d: %s", n, mode)) })
		r, err := auth.Authenticate(auth.OIDCConfig{
			Provider:    "keycloak",
			Issuer:      issuer,
			ClientID:    "oidcprobe",
			RedirectURI: redirect,
			Nonce:       fmt.Sprintf("nonce-%d", n),
			Timeout:     2 * time.Minute,
		})
		switch {
		case errors.Is(err, auth.ErrCancelled):
			logf("RESULT %d mode=%s cancelled", n, mode)
		case err != nil:
			logf("RESULT %d mode=%s error: %v", n, mode, err)
		default:
			logf("RESULT %d mode=%s ok sub=%s email=%s token=%t", n, mode, r.Sub, r.Email, r.IDToken != "")
		}
	}
	logf("DONE")
	bellui.Do(func() { status.SetText("done") })
}
