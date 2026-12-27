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
bool belluiAuthTabInit(uintptr_t jniEnv, uintptr_t ctx);
void belluiAuthTabSignIn(uintptr_t jniEnv, uint64_t token, const char *url, const char *host, const char *path);
*/
import "C"

import (
	"errors"
	"fmt"
	"time"
	"unsafe"

	"github.com/belluikit/bellui/v2/driver"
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
// hands that URL to GoNativeActivity, which passes it here by its state. An
// https RedirectURI runs in Chrome's Auth Tab instead (#1792), which catches
// the redirect itself once the domain's assetlinks.json names the app.
type customTabFlow struct{ ret phoneReturn }

func newCustomTabFlow(cfg OIDCConfig) (redirectFlow, error) {
	ret, err := phoneRedirect(cfg, "Android")
	if err != nil {
		return nil, err
	}
	return customTabFlow{ret: ret}, nil
}

func (f customTabFlow) RedirectURI() string { return f.ret.uri }

func (f customTabFlow) Authorize(authURL string, timeout time.Duration) (code, state string, err error) {
	var returned string
	if f.ret.httpsHost != "" {
		returned, err = openAuthTab(authURL, f.ret.httpsHost, f.ret.httpsPath, timeout)
	} else {
		state, err = authURLState(authURL)
		if err != nil {
			return "", "", err
		}
		returned, err = openCustomTab(authURL, state, timeout)
	}
	if err != nil {
		if errors.Is(err, errTabFailed) {
			return "", "", fmt.Errorf("browser session failed: %w", err)
		}
		return "", "", err
	}
	return parseRedirectReturn(returned)
}

func (customTabFlow) Close() {}

// errTabFailed wraps what the browser tab's side reported as a failure.
var errTabFailed = errors.New("browser tab")

// openCustomTab opens authURL in a Custom Tab and returns the URL the app was
// opened with whose state is state. Closing the tab, which the app sees as
// its activity resuming with no answer, is ErrCancelled.
func openCustomTab(authURL, state string, timeout time.Duration) (string, error) {
	cURL, cState := C.CString(authURL), C.CString(state)
	defer C.free(unsafe.Pointer(cURL))
	defer C.free(unsafe.Pointer(cState))
	return runTab(timeout, "browser sign-in", func(env, ctx C.uintptr_t, token C.uint64_t) bool {
		if !bool(C.belluiAuthWebInit(env, ctx)) {
			return false
		}
		C.belluiAuthWebSignIn(env, token, cURL, cState)
		return true
	})
}

// openAuthTab opens authURL in Chrome's Auth Tab (#1792), which catches the
// redirect to https://host/path once Digital Asset Links say the domain
// belongs to this app, and returns that URL. Closing the tab is ErrCancelled.
func openAuthTab(authURL, host, path string, timeout time.Duration) (string, error) {
	cURL, cHost, cPath := C.CString(authURL), C.CString(host), C.CString(path)
	defer C.free(unsafe.Pointer(cURL))
	defer C.free(unsafe.Pointer(cHost))
	defer C.free(unsafe.Pointer(cPath))
	return runTab(timeout, "an https redirect", func(env, ctx C.uintptr_t, token C.uint64_t) bool {
		if !bool(C.belluiAuthWebInit(env, ctx)) || !bool(C.belluiAuthTabInit(env, ctx)) {
			return false
		}
		C.belluiAuthTabSignIn(env, token, cURL, cHost, cPath)
		return true
	})
}

// runTab starts a browser tab through start on the main thread and waits for
// GoNativeActivity's answer. start reports false when the app's embedded
// Android support predates what it needs; feature names that for the error.
func runTab(timeout time.Duration, feature string, start func(env, ctx C.uintptr_t, token C.uint64_t) bool) (string, error) {
	token, ch := register()
	started := false
	err := driver.RunNative(func(ctx any) error {
		android, ok := ctx.(*driver.AndroidContext)
		if !ok {
			return errors.New("no Android context")
		}
		started = start(C.uintptr_t(android.Env), C.uintptr_t(android.Ctx), C.uint64_t(token))
		return nil
	})
	if err == nil && !started {
		err = fmt.Errorf("this app's embedded Android support predates %s; rebuild it with a newer bellui", feature)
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
