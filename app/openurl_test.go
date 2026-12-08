package app

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestOpenerArg pins the check every desktop OpenURL makes before handing a URL
// to the system opener (GHSA-j7j4-f4rr-82m6).
func TestOpenerArg(t *testing.T) {
	for _, raw := range []string{"-aCalculator", "-a Calculator", "--args"} {
		u, err := url.Parse(raw)
		if !assert.NoError(t, err, raw) {
			continue
		}
		_, err = openerArg(u)
		assert.ErrorIs(t, err, errURLLooksLikeOption, raw)
	}

	_, err := openerArg(nil)
	assert.Error(t, err)

	for _, raw := range []string{"https://bellui.io/", "mailto:a@b.com", "file:///tmp/x"} {
		u, _ := url.Parse(raw)
		got, err := openerArg(u)
		assert.NoError(t, err, raw)
		assert.Equal(t, raw, got)
	}
}
