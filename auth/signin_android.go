//go:build android

package auth

/*
#include <stdbool.h>
#include <stdint.h>
#include <stdlib.h>

bool belluiAuthInit(uintptr_t jniEnv, uintptr_t ctx);
void belluiAuthGoogleSignIn(uintptr_t jniEnv, uint64_t token, const char *serverClientID, const char *nonce);
bool belluiAuthWebInit(uintptr_t jniEnv, uintptr_t ctx);
void belluiAuthWebSignIn(uintptr_t jniEnv, uint64_t token, const char *url, const char *state);
void belluiAuthWebCancel(uintptr_t jniEnv, uint64_t token);
*/
import "C"

import (
	"errors"
	"fmt"
	"time"
	"unsafe"

	"github.com/belluikit/bellui/driver"
)

func init() {
	nativeSheets["google"] = nativeSheet{run: googleSheet}
	// Apple's web page takes the nonce as given and puts it in the token. The
	// hash goes there, as on iOS, so a server checks both platforms' tokens
	// the same way.
	nativeSheets["apple"] = nativeSheet{run: appleWebSheet, hashNonce: true}
	newRedirectFlow = newCustomTabFlow
	loopbackFlows = false
}

// googleLibraries names what an app ships in android/libs to sign in with
// Google, for the error an app without them gets.
const googleLibraries = "androidx.credentials:credentials, androidx.credentials:credentials-play-services-auth " +
	"and com.google.android.libraries.identity.googleid:googleid, with their dependencies"

//export belluiAuthWebDone
func belluiAuthWebDone(token C.uint64_t, status C.int, returned, msg *C.char) {
	complete(uint64(token), nativeDone{status: int(status), url: C.GoString(returned), msg: C.GoString(msg)})
}

//export belluiAuthGoogleDone
func belluiAuthGoogleDone(token C.uint64_t, status C.int, idToken, email, name, msg *C.char) {
	complete(uint64(token), nativeDone{
		status:  int(status),
		idToken: C.GoString(idToken),
		email:   C.GoString(email),
		name:    C.GoString(name),
		msg:     C.GoString(msg),
	})
}

// appleWebSheet signs in with Apple's web page in a Custom Tab (#1776). The
// return page forwards Apple's answer to a URL the app registered;
// GoNativeActivity recognises it by its state and hands it here instead of to
// the app.
func appleWebSheet(req sheetRequest) (*nativeCredential, error) {
	state, err := randomString(32)
	if err != nil {
		return nil, err
	}
	authURL, err := appleWebAuthURL(req.authEndpoint, req.clientID, req.redirectURI, state, req.nonce)
	if err != nil {
		return nil, err
	}
	returned, err := openCustomTab(authURL, state, req.timeout)
	if err != nil {
		if errors.Is(err, errTabFailed) {
			return nil, fmt.Errorf("sign in with Apple failed: %w", err)
		}
		return nil, err
	}
	return parseAppleWebReturn(returned, state)
}

// customTabFlow runs the authorization in a Custom Tab, for a provider with
// no sheet of the platform's own (#1049). The provider redirects to the app's
// RedirectURI, a URL in a scheme the app registers (url_schemes), and Chrome
// hands that URL to GoNativeActivity, which passes it here by its state.
type customTabFlow struct{ uri string }

func newCustomTabFlow(cfg OIDCConfig) (redirectFlow, error) {
	_, uri, err := phoneRedirect(cfg, "Android")
	if err != nil {
		return nil, err
	}
	return customTabFlow{uri: uri}, nil
}

func (f customTabFlow) RedirectURI() string { return f.uri }

func (f customTabFlow) Authorize(authURL string, timeout time.Duration) (code, state string, err error) {
	state, err = authURLState(authURL)
	if err != nil {
		return "", "", err
	}
	returned, err := openCustomTab(authURL, state, timeout)
	if err != nil {
		if errors.Is(err, errTabFailed) {
			return "", "", fmt.Errorf("browser session failed: %w", err)
		}
		return "", "", err
	}
	return parseRedirectReturn(returned)
}

func (customTabFlow) Close() {}

// errTabFailed wraps what the Custom Tab's side reported as a failure.
var errTabFailed = errors.New("custom tab")

// openCustomTab opens authURL in a Custom Tab and returns the URL the app was
// opened with whose state is state. Closing the tab, which the app sees as
// its activity resuming with no answer, is ErrCancelled.
func openCustomTab(authURL, state string, timeout time.Duration) (string, error) {
	token, ch := register()
	cURL, cState := C.CString(authURL), C.CString(state)
	defer C.free(unsafe.Pointer(cURL))
	defer C.free(unsafe.Pointer(cState))
	started := false
	err := driver.RunNative(func(ctx any) error {
		android, ok := ctx.(*driver.AndroidContext)
		if !ok {
			return errors.New("no Android context")
		}
		if !bool(C.belluiAuthWebInit(C.uintptr_t(android.Env), C.uintptr_t(android.Ctx))) {
			return nil
		}
		started = true
		C.belluiAuthWebSignIn(C.uintptr_t(android.Env), C.uint64_t(token), cURL, cState)
		return nil
	})
	if err == nil && !started {
		err = errors.New("this app's embedded Android support predates browser sign-in; rebuild it with a newer bellui")
	}
	if err != nil {
		forget(token)
		return "", err
	}

	select {
	case d := <-ch:
		switch d.status {
		case nativeOK:
			return d.url, nil
		case nativeCancelled:
			return "", ErrCancelled
		default:
			return "", fmt.Errorf("%w: %s", errTabFailed, d.msg)
		}
	case <-time.After(timeout):
		forget(token)
		_ = driver.RunNative(func(ctx any) error {
			if android, ok := ctx.(*driver.AndroidContext); ok {
				C.belluiAuthWebCancel(C.uintptr_t(android.Env), C.uint64_t(token))
			}
			return nil
		})
		return "", fmt.Errorf("authentication timed out after %v", timeout)
	}
}

// googleSheet signs in through Credential Manager. clientID is the server's
// (Web) client ID, which Credential Manager puts in the token's audience.
func googleSheet(req sheetRequest) (*nativeCredential, error) {
	token, ch := register()
	cID, cNonce := C.CString(req.clientID), C.CString(req.nonce)
	defer C.free(unsafe.Pointer(cID))
	defer C.free(unsafe.Pointer(cNonce))

	started := false
	err := driver.RunNative(func(ctx any) error {
		android, ok := ctx.(*driver.AndroidContext)
		if !ok {
			return errors.New("no Android context")
		}
		if !bool(C.belluiAuthInit(C.uintptr_t(android.Env), C.uintptr_t(android.Ctx))) {
			return nil
		}
		started = true
		C.belluiAuthGoogleSignIn(C.uintptr_t(android.Env), C.uint64_t(token), cID, cNonce)
		return nil
	})
	if err == nil && !started {
		err = errors.New("this app's embedded Android support predates native sign-in; rebuild it with a newer bellui")
	}
	if err != nil {
		forget(token)
		return nil, err
	}

	select {
	case d := <-ch:
		switch d.status {
		case nativeOK:
			return &nativeCredential{IDToken: d.idToken, Email: d.email, Name: d.name}, nil
		case nativeCancelled:
			return nil, ErrCancelled
		case nativeMissing:
			return nil, fmt.Errorf("sign in with Google needs %s in android/libs (missing %s)", googleLibraries, d.msg)
		default:
			return nil, fmt.Errorf("sign in with Google failed: %s", d.msg)
		}
	case <-time.After(req.timeout):
		forget(token)
		return nil, fmt.Errorf("authentication timed out after %v", req.timeout)
	}
}
