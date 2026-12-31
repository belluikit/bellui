package mobile

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/cmd/bellui/v2/internal/toolkit"
)

// A phone package is refused unless nm finds the mobile driver in the app's
// library, whichever major version of bellui it comes from (#2151).
func TestTheDriverIsFoundInAnyMajorVersion(t *testing.T) {
	for line, want := range map[string]string{
		"00a1b2c3 t github.com/belluikit/bellui/internal/driver/mobile/app.main":                         mobileAppPkg,
		"00a1b2c3 t github.com/belluikit/bellui/v2/internal/driver/mobile/app.main":                      mobileAppPkg,
		"00a1b2c3 t _github.com/belluikit/bellui/v2/internal/driver/mobile/app.main":                     mobileAppPkg,
		"00a1b2c3 t example.com/a/vendor/github.com/belluikit/bellui/v2/internal/driver/mobile/app.main": mobileAppPkg,
		"00a1b2c3 t github.com/belluikit/bellui/v2/internal/driver/mobile/exp/audio/al.Error":            openALPkg,
	} {
		m := nmRE.FindStringSubmatch(line)
		require.NotNil(t, m, line)
		assert.Equal(t, want, toolkit.InternalPackage(m[1]), line)
	}
	assert.Nil(t, nmRE.FindStringSubmatch("00a1b2c3 t github.com/belluikit/bellui/v2/widget.NewLabel"))
}

// The command's own version is no advice for an app on another major version.
func TestLibraryToMoveTo(t *testing.T) {
	assert.True(t, strings.HasPrefix(libraryToMoveTo(toolkit.Default), toolkit.Default+" "))
	assert.True(t, strings.HasPrefix(libraryToMoveTo(""), toolkit.Default+" "))
	for _, p := range toolkit.Paths {
		if p != toolkit.Default {
			assert.Equal(t, "a newer "+p, libraryToMoveTo(p))
		}
	}
}
