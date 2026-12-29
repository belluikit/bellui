package widget

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/auth"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/test"
	"github.com/stretchr/testify/assert"
)

// A tap on a drawn AuthButton starts the sign-in and returns. It used to show
// its press while holding the lock its press shape takes, so the first tap
// hung the main goroutine.
func TestAuthButton_TapDrawnButtonReturns(t *testing.T) {
	test.NewTempApp(t)
	var started atomic.Int32
	prevAuth := authenticate
	t.Cleanup(func() { authenticate = prevAuth })
	authenticate = func(auth.OIDCConfig) (*auth.OIDCResult, error) {
		started.Add(1)
		return nil, context.Canceled
	}
	b := NewAuthButton("google", "id", nil)
	test.NewTempWindow(t, b)

	done := make(chan struct{})
	go func() {
		bellui.DoAndWait(func() { test.Tap(b) })
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Tapped did not return: the press and the tap took one lock twice")
	}
	assert.Eventually(t, func() bool { return started.Load() == 1 }, time.Second, 5*time.Millisecond)
}

// The button saves its token through SaveTokenFor with its own Issuer, so two
// buttons for one provider with different issuers keep separate tokens
// (#356); auth decides that a preset issuer keys like no issuer.
func TestAuthButton_SavesTokenUnderItsIssuer(t *testing.T) {
	prevAuth, prevSave := authenticate, saveToken
	t.Cleanup(func() { authenticate, saveToken = prevAuth, prevSave })
	authenticate = func(auth.OIDCConfig) (*auth.OIDCResult, error) {
		return &auth.OIDCResult{RefreshToken: "refresh", Email: "a@example.com"}, nil
	}
	var saved []string
	saveToken = func(provider, issuer, refresh, email string) error {
		saved = append(saved, provider+" "+issuer+" "+refresh)
		return nil
	}

	realm := &AuthButton{provider: "keycloak", issuer: "https://sso.example.com/realms/a"}
	realm.authenticate(context.Background(), realm.config())
	google := &AuthButton{provider: "google"}
	google.authenticate(context.Background(), google.config())

	assert.Equal(t, []string{
		"keycloak https://sso.example.com/realms/a refresh",
		"google  refresh",
	}, saved)
}

// A sign-in that was cancelled leaves the one started after it alone, and each
// uses what was set when it was tapped (#2205).
func TestAuthButton_OneSignInAtATimeAfterCancel(t *testing.T) {
	test.NewTempApp(t)
	prevAuth := authenticate
	t.Cleanup(func() { authenticate = prevAuth })
	type signIn struct {
		cfg    auth.OIDCConfig
		finish chan error
	}
	started := make(chan signIn, 3)
	authenticate = func(cfg auth.OIDCConfig) (*auth.OIDCResult, error) {
		s := signIn{cfg, make(chan error)}
		started <- s
		return nil, <-s.finish
	}
	next := func() signIn {
		select {
		case s := <-started:
			return s
		case <-time.After(5 * time.Second):
			t.Fatal("no sign-in started")
			return signIn{}
		}
	}
	b := NewAuthButton("google", "first", nil)
	b.SetScopes("a b")
	heard := make(chan error, 3)
	b.AddErrorListener(func(err error) { heard <- err })
	b.Tapped(&event.PointEvent{})
	first := next()
	b.SetClientID("second")
	b.SetProvider("github")
	assert.Equal(t, auth.OIDCConfig{Provider: "google", ClientID: "first", Scopes: []string{"a", "b"}}, first.cfg)

	b.CancelAuth()
	b.Tapped(&event.PointEvent{})
	second := next()
	assert.Equal(t, "second", second.cfg.ClientID)
	assert.Equal(t, "github", second.cfg.Provider)
	first.finish <- context.Canceled
	time.Sleep(50 * time.Millisecond) // the first one's end
	b.Tapped(&event.PointEvent{})
	select {
	case <-started:
		t.Error("a third sign-in started beside the second")
	case <-time.After(50 * time.Millisecond):
	}

	second.finish <- assert.AnError
	select {
	case err := <-heard:
		assert.Equal(t, assert.AnError, err, "the listener hears of the second one only")
	case <-time.After(5 * time.Second):
		t.Fatal("the listener heard nothing")
	}
}
