package widget

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/auth"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/test"
)

// A screen reader hears a button with its text, and can press it (#2353).
func TestAuthButton_Accessible(t *testing.T) {
	test.NewTempApp(t)
	var started atomic.Int32
	prev := authenticate
	t.Cleanup(func() { authenticate = prev })
	authenticate = func(auth.OIDCConfig) (*auth.OIDCResult, error) {
		started.Add(1)
		return nil, context.Canceled
	}

	b := NewAuthButton("google", "id", nil)
	test.NewTempWindow(t, b)
	assert.Equal(t, core.RoleButton, b.AccessibleRole())
	assert.Equal(t, auth.Providers["google"].ButtonText, b.AccessibleLabel())
	assert.Contains(t, b.AccessibleLabel(), "Google")
	b.SetText("Continue with work account")
	assert.Equal(t, "Continue with work account", b.AccessibleLabel())
	b.SetText(" ") // the logo alone
	assert.Equal(t, auth.Providers["google"].ButtonText, b.AccessibleLabel())

	actions := b.AccessibleActions()
	assert.Len(t, actions, 1)
	b.Disable()
	b.PerformAccessibleAction(actions[0].Name)
	b.mu.Lock()
	assert.Zero(t, b.attempt, "a disabled button starts nothing")
	b.mu.Unlock()
	b.Enable()
	b.PerformAccessibleAction("other")
	b.PerformAccessibleAction(actions[0].Name)
	assert.Eventually(t, func() bool { return started.Load() == 1 }, 2*time.Second, 5*time.Millisecond)
}
