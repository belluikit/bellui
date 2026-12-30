package theme

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"image/color"
	"io"
	"strings"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/storage"
)

// FromJSON returns a Theme created from the given JSON metadata.
// Any values not present in the data will fall back to the default theme.
// If a parse error occurs it will be returned along with a default theme.
//
// Since: 1.0
//
// Deprecated: Bellui's own data formats are PXF. Use [FromPXF], which
// reads the same theme data.
func FromJSON(data string) (bellui.Theme, error) {
	return FromJSONReader(strings.NewReader(data))
}

// FromJSONWithFallback returns a Theme created from the given JSON metadata.
// Any values not present in the data will fall back to the specified theme.
// If a parse error occurs it will be returned along with a specified fallback theme.
//
// Since: 1.0
//
// Deprecated: Bellui's own data formats are PXF. Use [FromPXFWithFallback], which
// reads the same theme data.
func FromJSONWithFallback(data string, fallback bellui.Theme) (bellui.Theme, error) {
	return fromJSONWithFallback(strings.NewReader(data), fallback)
}

// FromJSONReader returns a Theme created from the given JSON metadata through the reader.
// Any values not present in the data will fall back to the default theme.
// If a parse error occurs it will be returned along with a default theme.
//
// Since: 1.0
//
// Deprecated: Bellui's own data formats are PXF. Use [FromPXFReader], which
// reads the same theme data.
func FromJSONReader(r io.Reader) (bellui.Theme, error) {
	return fromJSONWithFallback(r, DefaultTheme())
}

// FromJSONReaderWithFallback returns a Theme created from the given JSON metadata through the reader.
// Any values not present in the data will fall back to the specified theme.
// If a parse error occurs it will be returned along with a specified fallback theme.
//
// Since: 1.0
//
// Deprecated: Bellui's own data formats are PXF. Use [FromPXFReaderWithFallback], which
// reads the same theme data.
func FromJSONReaderWithFallback(r io.Reader, fallback bellui.Theme) (bellui.Theme, error) {
	return fromJSONWithFallback(r, fallback)
}

func fromJSONWithFallback(r io.Reader, fallback bellui.Theme) (bellui.Theme, error) {
	var th *schema
	if err := json.NewDecoder(r).Decode(&th); err != nil {
		return fallback, err
	}
	if th == nil {
		// The document was null: no theme data, so all of it falls back.
		th = &schema{}
	}

	return &dataTheme{data: th, fallback: fallback}, nil
}

// hexColor is a theme color given as hex, in JSON or PXF theme data.
type hexColor struct {
	color color.Color
}

func (h *hexColor) UnmarshalJSON(b []byte) error {
	var str string
	if err := json.Unmarshal(b, &str); err != nil {
		return err
	}
	return h.parseColor(str)
}

func (h *hexColor) parseColor(str string) error {
	data := str
	switch len([]rune(str)) {
	case 8, 6:
	case 9, 7: // remove # prefix
		data = str[1:]
	case 5: // remove # prefix, then double up
		data = str[1:]
		fallthrough
	case 4: // could be rgba or #rgb
		if data[0] == '#' {
			v := []rune(data[1:])
			data = string([]rune{v[0], v[0], v[1], v[1], v[2], v[2]})
			break
		}

		v := []rune(data)
		data = string([]rune{v[0], v[0], v[1], v[1], v[2], v[2], v[3], v[3]})
	case 3:
		v := []rune(str)
		data = string([]rune{v[0], v[0], v[1], v[1], v[2], v[2]})
	default:
		h.color = color.Transparent
		return errors.New("invalid color format: " + str)
	}

	digits, err := hex.DecodeString(data)
	if err != nil {
		return err
	}
	ret := &color.NRGBA{R: digits[0], G: digits[1], B: digits[2]}
	if len(digits) == 4 {
		ret.A = digits[3]
	} else {
		ret.A = 0xff
	}

	h.color = ret
	return nil
}

type uriString string

func (u uriString) resource() bellui.Resource {
	uri, err := storage.ParseURI(string(u))
	if err != nil {
		bellui.LogError("Failed to parse URI", err)
		return nil
	}
	r, err := storage.LoadResourceFromURI(uri)
	if err != nil {
		bellui.LogError("Failed to load resource from URI", err)
		return nil
	}
	return r
}

// schema is theme data as read from JSON or PXF.
type schema struct {
	Colors      map[string]hexColor `json:"Colors,omitempty"`
	DarkColors  map[string]hexColor `json:"Colors-dark,omitempty"`
	LightColors map[string]hexColor `json:"Colors-light,omitempty"`
	Sizes       map[string]float32  `json:"Sizes,omitempty"`

	Fonts map[string]uriString `json:"Fonts,omitempty"`
	Icons map[string]uriString `json:"Icons,omitempty"`
}

// dataTheme is a theme read from JSON or PXF data, falling back to another
// theme for anything the data does not set.
type dataTheme struct {
	data     *schema
	fallback bellui.Theme
}

func (t *dataTheme) Color(name bellui.ThemeColorName, variant bellui.ThemeVariant) color.Color {
	switch variant {
	case VariantLight:
		if val, ok := t.data.LightColors[string(name)]; ok {
			return val.color
		}
	case VariantDark:
		if val, ok := t.data.DarkColors[string(name)]; ok {
			return val.color
		}
	}

	if val, ok := t.data.Colors[string(name)]; ok {
		return val.color
	}

	return t.fallback.Color(name, variant)
}

func (t *dataTheme) Font(style bellui.TextStyle) bellui.Resource {
	if val, ok := t.data.Fonts[styleString(style)]; ok {
		r := val.resource()
		if r != nil {
			return r
		}
	}
	return t.fallback.Font(style)
}

func (t *dataTheme) Icon(name bellui.ThemeIconName) bellui.Resource {
	val, ok := t.data.Icons[string(name)]
	if !ok {
		// A theme file written before #1307 names the icon its old way.
		if old, renamed := legacyIconNames[name]; renamed {
			val, ok = t.data.Icons[old]
		}
	}
	if ok {
		if r := val.resource(); r != nil {
			return r
		}
	}
	return t.fallback.Icon(name)
}

func (t *dataTheme) Size(name bellui.ThemeSizeName) float32 {
	if val, ok := t.data.Sizes[string(name)]; ok {
		return val
	}

	return t.fallback.Size(name)
}

func styleString(s bellui.TextStyle) string {
	if s.Bold {
		if s.Italic {
			return "boldItalic"
		}
		return "bold"
	}
	if s.Monospace {
		return "monospace"
	}
	return "regular"
}
