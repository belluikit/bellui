//go:build accessibility && mobile && (!windows || !ci) && !wasm

package mobile

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// VoiceOver and TalkBack activate the password button without a touch. The
// password shows on the first activation and hides on the second (#1952).
func TestMobileA11yActivate_PasswordButtonShowsAndHides(t *testing.T) {
	w, password, _, tap := passwordWindow(t)
	waitAndCheck(1, func() {
		tap(password)
		activate := func(label string) {
			nodes, _ := w.mobileA11yGather()
			for _, n := range nodes {
				if n.label == label {
					mobileA11yDispatchOnMain(n.handle, mobileA11yActionActivate)
					return
				}
			}
			t.Errorf("no %q button", label)
		}
		activate("Show password")
		assert.False(t, password.Password(), "shown")
		activate("Hide password")
		assert.True(t, password.Password(), "hidden")
	})
	mobileA11yForgetWindow(w)
}
