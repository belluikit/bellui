// A live callback server needs a loopback listener, which wasm cannot open
// (#77's split, as in oidc_flow_test.go).
//go:build !wasm

package auth

import (
	"io"
	"net/http"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// callbackClient gives up on a callback that gets no answer: one that blocked
// in the handler hung the test.
var callbackClient = &http.Client{Timeout: 2 * time.Second}

func getCallback(t *testing.T, cb *callbackServer, query string) int {
	t.Helper()
	resp, err := callbackClient.Get(cb.RedirectURI() + query)
	require.NoError(t, err, "callback %s got no answer", query)
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	return resp.StatusCode
}

// #1810: a callback that does not carry the sign-in's state is ignored, and
// the wait goes on. Any local process, or a web page that found the port,
// could end a sign-in in progress with ?error=x or ?code=zz&state=wrong.
func TestCallbackServer_IgnoresForeignState(t *testing.T) {
	cb, err := newCallbackServer()
	require.NoError(t, err)
	defer cb.Close()
	cb.expect("s1")

	for _, q := range []string{"?error=x", "?error=x&state=wrong", "?code=zz&state=wrong", "?code=zz", "?state=s1"} {
		assert.Equal(t, http.StatusBadRequest, getCallback(t, cb, q), q)
	}
	_, _, err = cb.WaitForCode(100 * time.Millisecond)
	require.Error(t, err, "nothing above may end the wait")
	assert.Contains(t, err.Error(), "timed out")

	assert.Equal(t, http.StatusOK, getCallback(t, cb, "?code=abc&state=s1"))
	code, state, err := cb.WaitForCode(time.Second)
	require.NoError(t, err)
	assert.Equal(t, "abc", code)
	assert.Equal(t, "s1", state)
}

// An error the provider sends back with the sign-in's state ends the wait.
func TestCallbackServer_ProviderError(t *testing.T) {
	cb, err := newCallbackServer()
	require.NoError(t, err)
	defer cb.Close()
	cb.expect("s1")

	getCallback(t, cb, "?error=access_denied&error_description=no&state=s1")
	_, _, err = cb.WaitForCode(time.Second)
	require.Error(t, err)
	assert.Equal(t, "access_denied: no", err.Error())
}

// #1810: a second callback, a reload of the page, say, neither blocks nor
// outlives Close. The send to the one-slot channel blocked forever, so each
// extra request held a goroutine and its connection for the life of the
// process, and Close waited out its whole 2 s deadline.
func TestCallbackServer_DuplicateCallbacks(t *testing.T) {
	before := runtime.NumGoroutine()

	cb, err := newCallbackServer()
	require.NoError(t, err)
	cb.expect("s1")
	for range 3 {
		done := make(chan struct{})
		go func() {
			defer close(done)
			getCallback(t, cb, "?code=abc&state=s1")
		}()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("a repeated callback got no response")
		}
	}
	code, _, err := cb.WaitForCode(time.Second)
	require.NoError(t, err)
	assert.Equal(t, "abc", code)

	start := time.Now()
	cb.Close()
	assert.Less(t, time.Since(start), time.Second, "Close waited on a handler")

	callbackClient.CloseIdleConnections()
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	assert.LessOrEqual(t, runtime.NumGoroutine(), before, "goroutines left after Close")
}
