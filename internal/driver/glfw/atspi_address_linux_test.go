//go:build accessibility && linux && !android && !wasm && !js

package glfw

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// An address here makes libatspi leave the accessibility bus for a connection of
// its own, where it can read nothing (#2023).
func TestAtspiApplication_HasNoPrivateBus(t *testing.T) {
	addr, err := (&atspiNode{p: &atspiProvider{busName: ":1.7"}}).GetApplicationBusAddress()
	assert.Nil(t, err)
	assert.Empty(t, addr)
}
