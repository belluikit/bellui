package cache

import (
	"testing"

	"github.com/belluikit/bellui/v2/internal/uidir"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/stretchr/testify/assert"
)

func TestTextCacheGet(t *testing.T) {
	ResetThemeCaches()
	assert.Equal(t, 0, fontSizeCache.Len())

	bound, base := GetFontMetrics("hi", 10, bellui.TextStyle{}, nil)
	assert.True(t, bound.IsZero())
	assert.Equal(t, float32(0), base)

	SetFontMetrics("hi", 10, bellui.TextStyle{}, nil, geo.NewSize(10, 10), 8)
	assert.Equal(t, 1, fontSizeCache.Len())

	bound, base = GetFontMetrics("hi", 10, bellui.TextStyle{}, nil)
	assert.Equal(t, geo.NewSize(10, 10), bound)
	assert.Equal(t, float32(8), base)
}

// TestThemeCacheGeneration verifies the generation counter is bumped by every
// ResetThemeCaches so a widget-level measurement memo can invalidate in lock-step
// with the global metrics cache (pre-rebrand tracker #896).
func TestThemeCacheGeneration(t *testing.T) {
	before := ThemeCacheGeneration()
	ResetThemeCaches()
	assert.Greater(t, ThemeCacheGeneration(), before)
	// A second reset advances it again — memos comparing an old generation always
	// see the change.
	mid := ThemeCacheGeneration()
	ResetThemeCaches()
	assert.Greater(t, ThemeCacheGeneration(), mid)
}

// TestTextCacheKeyShapingFields ensures TextStyle fields that influence shaping
// (and thus measurement) are part of the cache key, so styles differing only by
// one of them do not collide. Covers Direction (pre-rebrand tracker #70) and Language (pre-rebrand tracker #22).
func TestTextCacheKeyShapingFields(t *testing.T) {
	ResetThemeCaches()

	rtl := bellui.TextStyle{Direction: bellui.TextDirectionRTL}
	serbian := bellui.TextStyle{Language: "sr-Cyrl"}

	SetFontMetrics("hi", 10, bellui.TextStyle{}, nil, geo.NewSize(10, 10), 8)
	SetFontMetrics("hi", 10, rtl, nil, geo.NewSize(20, 20), 16)
	SetFontMetrics("hi", 10, serbian, nil, geo.NewSize(30, 30), 24)

	// Three distinct keys for the same text/size means the fields are keyed.
	assert.Equal(t, 3, fontSizeCache.Len())

	bound, base := GetFontMetrics("hi", 10, rtl, nil)
	assert.Equal(t, geo.NewSize(20, 20), bound, "Direction must not collide with the default style")
	assert.Equal(t, float32(16), base)

	bound, base = GetFontMetrics("hi", 10, serbian, nil)
	assert.Equal(t, geo.NewSize(30, 30), bound, "Language must not collide with the default style")
	assert.Equal(t, float32(24), base)
}

// TestTextCacheKeyDecorations guards that the underline and strikethrough
// decoration bits are part of the cache key, so a toggled decoration is not
// served a stale texture from an otherwise-identical entry (the pre-rebrand tracker #70 lesson).
func TestTextCacheKeyDecorations(t *testing.T) {
	ResetThemeCaches()

	plain := bellui.TextStyle{}
	underline := bellui.TextStyle{Underline: true}
	strike := bellui.TextStyle{Strikethrough: true}

	SetFontMetrics("hi", 10, plain, nil, geo.NewSize(10, 10), 8)
	SetFontMetrics("hi", 10, underline, nil, geo.NewSize(11, 11), 9)
	SetFontMetrics("hi", 10, strike, nil, geo.NewSize(12, 12), 10)

	assert.Equal(t, 3, fontSizeCache.Len(), "underline and strikethrough must key distinctly")

	bound, _ := GetFontMetrics("hi", 10, strike, nil)
	assert.Equal(t, geo.NewSize(12, 12), bound, "Strikethrough must not collide with the default style")
}

// A text texture is keyed by the direction scopes in effect where it is
// drawn: inside a direction scope, or a scope that makes text take its
// direction from its letters, the same text and style draw differently, and
// must not reuse a texture drawn outside one (#1733).
func TestNewFontCacheEntry_KeysTheDrawnDirection(t *testing.T) {
	bellui.SetLayoutDirection(bellui.DirectionLTR)
	t.Cleanup(func() { bellui.SetLayoutDirection(bellui.DirectionAuto) })
	key := func(text string, dir bellui.TextDirection) FontCacheEntry {
		return NewFontCacheEntry(text, 14, bellui.TextStyle{Direction: dir}, "", nil, nil)
	}
	const arabic, latin = "مرحبا!", "Hello!"
	plain := key(arabic, bellui.TextDirectionAuto)

	uidir.Push(bellui.DirectionRTL)
	inRTL := key(arabic, bellui.TextDirectionAuto)
	uidir.Pop(bellui.DirectionRTL)
	assert.NotEqual(t, plain, inRTL, "a layout scope reused the texture drawn outside it")

	fs := uidir.ScopeOf(bellui.TextDirectionFirstStrong)
	uidir.PushScope(fs)
	inFS, latinFS := key(arabic, bellui.TextDirectionAuto), key(latin, bellui.TextDirectionAuto)
	uidir.PopScope(fs)
	assert.NotEqual(t, plain, inFS, "a first-strong scope reused the texture drawn outside it")
	assert.NotEqual(t, inRTL, inFS)
	assert.NotEqual(t, key(latin, bellui.TextDirectionAuto), latinFS)
	assert.Equal(t, plain, key(arabic, bellui.TextDirectionAuto), "outside every scope the key is as it was")
}
