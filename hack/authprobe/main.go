// Command authprobe verifies Sign in with Apple's web flow on Android (#1776)
// end to end, against hack/authprobe/fakeapple instead of Apple: the Custom
// Tab, Apple's redirect to the return page, the page forwarding the fragment
// to this app's scheme, GoNativeActivity handing that URL to the auth package
// instead of the app, and the ID token's verification (signature, issuer,
// audience, nonce). Closing the tab must give auth.ErrCancelled.
//
// It makes one Authenticate call per mode fakeapple hands out, and prints a
// RESULT line for each (logcat tag Bellui, prefix AUTHPROBE). The app's own
// URL handler must never fire: an AUTHPROBE LEAK line means the return URL
// reached it. drive.sh builds, runs and checks all of it.
package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/auth"
	"github.com/belluikit/bellui/v2/widget"
)

// server is fakeapple as the device reaches it, through adb reverse.
const server = "http://localhost:8765"

func logf(format string, args ...any) {
	fmt.Printf("AUTHPROBE "+format+"\n", args...)
}

func main() {
	a := app.NewWithID("com.trendvidia.authprobe")
	if oh, ok := a.(bellui.OpenHandlerApp); ok {
		oh.SetOnURLOpened(func(u *url.URL) { logf("LEAK the app's URL handler got %s", u) })
	}
	status := widget.NewLabel("authprobe (#1776)")
	// Once: an app built before #1786 had the return link re-create the
	// activity, and OnStarted fired again.
	var once sync.Once
	a.Lifecycle().SetOnStarted(func() { once.Do(func() { go run(status) }) })
	w := a.NewWindow("authprobe")
	w.SetContent(status)
	bellui.ShowAndRun(w)
}

func run(status *widget.Label) {
	for i := 1; ; i++ {
		time.Sleep(2 * time.Second)
		mode, err := next()
		if err != nil {
			logf("ERROR asking fakeapple for the next mode: %v", err)
			return
		}
		if mode == "done" {
			logf("DONE")
			return
		}
		logf("attempt %d mode=%s", i, mode)
		bellui.Do(func() { status.SetText(fmt.Sprintf("attempt %d: %s", i, mode)) })
		r, err := auth.Authenticate(auth.OIDCConfig{
			Provider:    "apple",
			Issuer:      server,
			ClientID:    "com.trendvidia.authprobe.web",
			RedirectURI: server + "/return",
			Nonce:       fmt.Sprintf("nonce-%d", i),
			Timeout:     time.Minute,
		})
		switch {
		case errors.Is(err, auth.ErrCancelled):
			logf("RESULT %d mode=%s cancelled", i, mode)
		case err != nil:
			logf("RESULT %d mode=%s error: %v", i, mode, err)
		default:
			logf("RESULT %d mode=%s ok sub=%s code=%s token=%t", i, mode, r.Sub, r.AuthorizationCode, r.IDToken != "")
		}
	}
}

func next() (string, error) {
	resp, err := http.Get(server + "/probe/next")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return string(b), err
}
