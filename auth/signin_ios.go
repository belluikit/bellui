//go:build ios

package auth

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AuthenticationServices -framework UIKit -framework Foundation
#include <stdint.h>
#include <stdlib.h>

void belluiAuthAppleSignIn(uint64_t token, const char *nonce);
void belluiAuthWebSession(uint64_t token, const char *url, const char *scheme, const char *host, const char *path);
void belluiAuthWebCancel(uint64_t token);
char *belluiAuthBundleID(void);
*/
import "C"

import (
	"fmt"
	"time"
	"unsafe"
)

func init() {
	nativeSheets["apple"] = nativeSheet{
		run:             appleSheet,
		hashNonce:       true,
		defaultClientID: bundleID,
	}
	newRedirectFlow = newWebAuthFlow
	loopbackFlows = false
}

//export belluiAuthAppleDone
func belluiAuthAppleDone(token C.uint64_t, status C.int, idToken, code, email, name, msg *C.char) {
	complete(uint64(token), nativeDone{
		status:   int(status),
		idToken:  C.GoString(idToken),
		authCode: C.GoString(code),
		email:    C.GoString(email),
		name:     C.GoString(name),
		msg:      C.GoString(msg),
	})
}

//export belluiAuthWebDone
func belluiAuthWebDone(token C.uint64_t, status C.int, callback, msg *C.char) {
	complete(uint64(token), nativeDone{status: int(status), url: C.GoString(callback), msg: C.GoString(msg)})
}

func bundleID() string {
	c := C.belluiAuthBundleID()
	if c == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(c))
	return C.GoString(c)
}

// appleSheet shows Sign in with Apple. The sheet takes nonce as given, so the
// caller hands it the hash it expects in the token.
func appleSheet(req sheetRequest) (*nativeCredential, error) {
	token, ch := register()
	cNonce := C.CString(req.nonce)
	defer C.free(unsafe.Pointer(cNonce))
	C.belluiAuthAppleSignIn(C.uint64_t(token), cNonce)

	select {
	case d := <-ch:
		switch d.status {
		case nativeOK:
			return &nativeCredential{IDToken: d.idToken, AuthorizationCode: d.authCode, Email: d.email, Name: d.name}, nil
		case nativeCancelled:
			return nil, ErrCancelled
		default:
			return nil, fmt.Errorf("sign in with Apple failed: %s", d.msg)
		}
	case <-time.After(req.timeout):
		forget(token)
		return nil, fmt.Errorf("authentication timed out after %v", req.timeout)
	}
}

// webAuthFlow runs the authorization in ASWebAuthenticationSession, which
// catches the redirect to the client's own URL scheme, or to its https URL
// (#1792).
type webAuthFlow struct{ ret phoneReturn }

// newWebAuthFlow uses the app's RedirectURI when it gives one (#1049). Google's
// iOS client has a redirect of its own, its client ID reversed into a scheme,
// so "google" needs none.
func newWebAuthFlow(cfg OIDCConfig) (redirectFlow, error) {
	ret, err := phoneRedirect(cfg, "iOS")
	if err != nil {
		return nil, err
	}
	return webAuthFlow{ret: ret}, nil
}

func (f webAuthFlow) RedirectURI() string { return f.ret.uri }

func (f webAuthFlow) Authorize(authURL string, timeout time.Duration) (code, state string, err error) {
	token, ch := register()
	cURL, cScheme := C.CString(authURL), C.CString(f.ret.scheme)
	cHost, cPath := C.CString(f.ret.httpsHost), C.CString(f.ret.httpsPath)
	defer C.free(unsafe.Pointer(cURL))
	defer C.free(unsafe.Pointer(cScheme))
	defer C.free(unsafe.Pointer(cHost))
	defer C.free(unsafe.Pointer(cPath))
	C.belluiAuthWebSession(C.uint64_t(token), cURL, cScheme, cHost, cPath)

	var d nativeDone
	select {
	case d = <-ch:
	case <-time.After(timeout):
		forget(token)
		C.belluiAuthWebCancel(C.uint64_t(token))
		return "", "", fmt.Errorf("authentication timed out after %v", timeout)
	}
	switch d.status {
	case nativeOK:
	case nativeCancelled:
		return "", "", ErrCancelled
	default:
		return "", "", fmt.Errorf("browser session failed: %s", d.msg)
	}

	return parseRedirectReturn(d.url)
}

func (f webAuthFlow) Close() {}
