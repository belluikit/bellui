package auth

import (
	"context"
	"crypto/subtle"
	"fmt"
	"html"
	"net"
	"net/http"
	"sync"
	"time"
)

// callbackServer is a temporary localhost HTTP server that receives the
// OAuth callback with the authorization code.
type callbackServer struct {
	listener net.Listener
	server   *http.Server
	codeCh   chan callbackResult

	mu    sync.Mutex
	state string // the sign-in's state; a callback without it is ignored
}

type callbackResult struct {
	Code  string
	State string
	Err   error
}

func newCallbackServer() (*callbackServer, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("listen: %w", err)
	}

	cb := &callbackServer{
		listener: listener,
		codeCh:   make(chan callbackResult, 1),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", cb.handleCallback)
	// Only local clients reach it, and it lives for one sign-in, but a client
	// that never finishes its request must not hold a connection for that long.
	cb.server = &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	go cb.server.Serve(listener)

	return cb, nil
}

// RedirectURI returns the localhost callback URL for the OAuth flow.
func (cb *callbackServer) RedirectURI() string {
	return fmt.Sprintf("http://127.0.0.1:%d/callback", cb.Port())
}

// Port returns the dynamically assigned port.
func (cb *callbackServer) Port() int {
	return cb.listener.Addr().(*net.TCPAddr).Port
}

// expect sets the state the sign-in's authorization request carries. Only a
// callback that carries it back ends WaitForCode, an error from the provider
// included (RFC 6749 §4.1.2.1 has the provider return the state with an
// error). Any other request to the port gets an error page and is ignored:
// it used to end the sign-in, so any local process, or a web page that found
// the port, could cancel one in progress (#1810). It is called before the
// browser opens, as the callback can come at once.
func (cb *callbackServer) expect(state string) {
	cb.mu.Lock()
	cb.state = state
	cb.mu.Unlock()
}

func (cb *callbackServer) isExpected(state string) bool {
	cb.mu.Lock()
	want := cb.state
	cb.mu.Unlock()
	return want != "" && subtle.ConstantTimeCompare([]byte(state), []byte(want)) == 1
}

// deliver hands the result to WaitForCode unless one is already waiting
// there: a repeated callback, from a reload say, used to block on the send
// for the life of the process (#1810).
func (cb *callbackServer) deliver(r callbackResult) {
	select {
	case cb.codeCh <- r:
	default:
	}
}

// WaitForCode blocks until the callback is received or the timeout expires.
func (cb *callbackServer) WaitForCode(timeout time.Duration) (code, state string, err error) {
	select {
	case result := <-cb.codeCh:
		return result.Code, result.State, result.Err
	case <-time.After(timeout):
		return "", "", fmt.Errorf("authentication timed out after %v", timeout)
	}
}

// Close shuts down the callback server.
func (cb *callbackServer) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cb.server.Shutdown(ctx)
}

func (cb *callbackServer) handleCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")
	errParam := r.URL.Query().Get("error")
	errDesc := r.URL.Query().Get("error_description")

	w.Header().Set("Content-Type", "text/html")
	if !cb.isExpected(state) {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `<html><body><h2>Error</h2><p>This is not the sign-in in progress.</p></body></html>`)
		return
	}

	if errParam != "" {
		msg := errParam
		if errDesc != "" {
			msg = errParam + ": " + errDesc
		}
		cb.deliver(callbackResult{Err: fmt.Errorf("%s", msg)})
		// The error params are attacker-influenced; escape before reflecting.
		fmt.Fprintf(w, `<html><body><h2>Authentication Failed</h2><p>%s</p><p>You can close this window.</p></body></html>`, html.EscapeString(msg))
		return
	}

	if code == "" {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `<html><body><h2>Error</h2><p>No authorization code received.</p></body></html>`)
		return
	}

	cb.deliver(callbackResult{Code: code, State: state})
	fmt.Fprint(w, `<html><body><h2>Authentication Successful</h2><p>You can close this window and return to the application.</p></body></html>`)
}
