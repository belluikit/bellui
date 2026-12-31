package toolkit

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/mod/modfile"
)

const (
	v1 = "github.com/belluikit/bellui"
	v2 = "github.com/belluikit/bellui/v2"
)

func TestUsed(t *testing.T) {
	for name, tt := range map[string]struct {
		main    string
		require []Module
		want    string
	}{
		"a v1 app":                         {"example.com/app", []Module{{v1, false}}, v1},
		"a v2 app":                         {"example.com/app", []Module{{v2, false}}, v2},
		"both imported":                    {"example.com/app", []Module{{v1, false}, {v2, false}}, v2},
		"a v1 app, a dependency on v2":     {"example.com/app", []Module{{v2, true}, {v1, false}}, v1},
		"a v2 app, a dependency on v1":     {"example.com/app", []Module{{v1, true}, {v2, false}}, v2},
		"only indirect":                    {"example.com/app", []Module{{v1, true}}, v1},
		"bellui itself":                    {v2, nil, v2},
		"an x/ module is not bellui":       {"example.com/app", []Module{{v1 + "/x/charts", false}}, ""},
		"a major version nobody has built": {"example.com/app", []Module{{v1 + "/v9", false}}, ""},
		"no bellui":                        {"example.com/app", []Module{{"example.com/other", false}}, ""},
	} {
		assert.Equal(t, tt.want, Used(tt.main, tt.require), name)
	}
}

func TestUsedBy(t *testing.T) {
	assert.Equal(t, v2, UsedBy([]byte("module example.com/app\n\nrequire (\n\t"+v1+" v1.20.0 // indirect\n\t"+v2+" v2.0.0\n)\n")))
	assert.Equal(t, v1, UsedBy([]byte("module example.com/app\n\nrequire "+v1+" v1.20.0\n")))
	assert.Equal(t, Default, UsedBy([]byte("module example.com/app\n")))
	assert.Equal(t, Default, UsedBy([]byte("not a go.mod")))
}

func TestInternalPackage(t *testing.T) {
	for path, want := range map[string]string{
		v1 + "/internal/driver/mobile/app":                       "internal/driver/mobile/app",
		v2 + "/internal/driver/mobile/app":                       "internal/driver/mobile/app",
		"example.com/a/vendor/" + v2 + "/internal/driver/mobile": "internal/driver/mobile",
		v2 + "/widget":                          "",
		v1 + "/cmd/bellui/internal/commands":    "",
		v1 + "/cmd/bellui/v2/internal/commands": "",
		"example.com/internal/driver/mobile":    "",
	} {
		assert.Equal(t, want, InternalPackage(path), path)
	}
}

// The checkout's own path must be one the command knows, or no app of the
// toolkit beside it gets its metadata (#2151).
func TestPathsHoldTheCheckout(t *testing.T) {
	goMod, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "go.mod"))
	require.NoError(t, err)
	assert.True(t, Is(modfile.ModulePath(goMod)), "%s is not in Paths", modfile.ModulePath(goMod))
	assert.True(t, Is(Default), "%s is not in Paths", Default)
	assert.Equal(t, modfile.ModulePath(goMod), Default, "the command is built with another major version than the toolkit beside it")
}
