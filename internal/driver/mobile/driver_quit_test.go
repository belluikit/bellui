//go:build !wasm

package mobile

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// The app closes its windows on Quit unless the driver keeps them. On mobile
// the process outlives Quit, so the windows must stay (#1537).
func TestDriver_QuitKeepsWindows(t *testing.T) {
	var d any = &driver{}
	q, ok := d.(interface{ QuitKeepsWindows() bool })
	if assert.True(t, ok, "the mobile driver must tell the app to keep its windows") {
		assert.True(t, q.QuitKeepsWindows())
	}
}
