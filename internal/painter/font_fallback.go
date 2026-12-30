package painter

import (
	"sync"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/typesetting/font"
)

func init() {
	bellui.SetFontFallbackRegister(registerFallback)
}

var (
	fallbackMu    sync.RWMutex
	fallbackFaces []fallbackFace
)

// fallbackFace is a registered fallback with the family and aspect its font
// declares.
type fallbackFace struct {
	face   *font.Face
	family string
	aspect font.Aspect
}

// registerFallback loads res and appends it to the global fallback chain. It
// backs [bellui.RegisterFontFallback].
func registerFallback(res bellui.Resource) {
	face := loadMeasureFont(res)
	if face == nil {
		return
	}
	desc := face.Font.Describe()

	fallbackMu.Lock()
	fallbackFaces = append(fallbackFaces, fallbackFace{
		face:   face,
		family: font.NormalizeFamily(desc.Family),
		aspect: desc.Aspect,
	})
	fallbackMu.Unlock()

	// dynamicFontMaps consult the registry live, but cached measurements
	// (advances) for runes that were previously uncovered are now stale.
	ClearFontCache()
	cache.ResetThemeCaches()
}

// resolveFallback returns the registered fallback face that covers r for text
// of the given aspect, or nil when none covers r.
//
// Registration order decides the family: the first registered face that
// covers r names it, so a later family cannot win only by having the weight.
// Among that family's faces covering r, as in CSS font matching, the width
// asked for is preferred, then the style (normal width and upright when none
// is asked for), and then the
// weight closest to the one asked for, by the rule fontscan uses for system
// fonts. A variable face is drawn at that weight (#1741).
// resolveColourFallback returns the first registered fallback with a colour
// glyph for r, or nil (#1803).
func resolveColourFallback(r rune) *font.Face {
	fallbackMu.RLock()
	defer fallbackMu.RUnlock()
	for _, f := range fallbackFaces {
		if hasColourGlyph(f.face, r) {
			return f.face
		}
	}
	return nil
}

func resolveFallback(r rune, aspect font.Aspect) *font.Face {
	fallbackMu.RLock()
	defer fallbackMu.RUnlock()

	family, found := "", false
	var candidates []fallbackFace
	for _, f := range fallbackFaces {
		if found && f.family != family {
			continue
		}
		if _, ok := f.face.NominalGlyph(r); !ok {
			continue
		}
		family, found = f.family, true
		candidates = append(candidates, f)
	}
	if !found {
		return nil
	}

	stretch := aspect.Stretch
	if stretch == 0 {
		stretch = font.StretchNormal
	}
	candidates = preferAspect(candidates, func(a font.Aspect) bool { return a.Stretch == stretch })
	style := aspect.Style
	if style == 0 {
		style = font.StyleNormal
	}
	candidates = preferAspect(candidates, func(a font.Aspect) bool { return a.Style == style })

	want := aspect.Weight
	if want == 0 {
		want = font.WeightNormal
	}
	weights := make([]font.Weight, len(candidates))
	for i, f := range candidates {
		weights[i] = f.aspect.Weight
	}
	best := closestWeight(weights, want)
	for _, f := range candidates {
		if f.aspect.Weight == best {
			return weighted(f.face, aspect.Weight)
		}
	}
	return weighted(candidates[0].face, aspect.Weight)
}

// preferAspect returns the faces whose aspect has the property, or all of
// them when none has it.
func preferAspect(faces []fallbackFace, has func(font.Aspect) bool) []fallbackFace {
	var kept []fallbackFace
	for _, f := range faces {
		if has(f.aspect) {
			kept = append(kept, f)
		}
	}
	if len(kept) == 0 {
		return faces
	}
	return kept
}

// closestWeight picks from have the weight that best matches want, by the
// CSS font-matching rule (https://drafts.csswg.org/css-fonts/#font-style-matching),
// as fontscan matches system fonts: an exact match; else for 400 to 500 the
// heavier ones up to 500, then lighter, then heavier; below 400 lighter, then
// heavier; above 500 heavier, then lighter. Each side takes the closest.
func closestWeight(have []font.Weight, want font.Weight) font.Weight {
	var heavier, lighter font.Weight
	for _, w := range have {
		switch {
		case w == want:
			return w
		case w > want:
			if heavier == 0 || w < heavier {
				heavier = w
			}
		default:
			if w > lighter {
				lighter = w
			}
		}
	}
	switch {
	case want >= 400 && want <= 500:
		if heavier != 0 && heavier <= 500 {
			return heavier
		}
		if lighter != 0 {
			return lighter
		}
		return heavier
	case want < 400:
		if lighter != 0 {
			return lighter
		}
		return heavier
	default:
		if heavier != 0 {
			return heavier
		}
		return lighter
	}
}
