package lang

import (
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/trendvidia/protowire-go/encoding/pxf"
)

// A translation catalog is PXF (#522): one messages map, keyed by message ID,
// whose values are go-i18n's messages. A string is the translation; a block
// holds the plural forms (zero, one, two, few, many, other) and the optional
// description and hash; a map of IDs nests a namespace, as "." does in an ID.
//
//	messages = {
//	  "Cancel": "Abbrechen"
//	  "file.selectedCount": {
//	    one = "{Count} Datei ausgewählt"
//	    other = "{Count} Dateien ausgewählt"
//	  }
//	}

// errJSONCatalog is returned for a catalog file named .json: JSON catalogs
// are not read since #522.
var errJSONCatalog = errors.New("lang: JSON translation catalogs are not supported; convert the catalog to PXF (see the lang package documentation)")

// checkCatalogName rejects a catalog file that is not PXF, by its name.
func checkCatalogName(name string) error {
	switch path.Ext(name) {
	case ".pxf":
		return nil
	case ".json":
		return fmt.Errorf("%s: %w", name, errJSONCatalog)
	}
	return fmt.Errorf("lang: %s: a translation catalog is a .pxf file named [prefix.]locale.pxf", name)
}

// ReadCatalog reads a PXF translation catalog, the contents of a
// [prefix.]locale.pxf file, into the nested map go-i18n reads: each message ID
// maps to its translation (a string), to its plural forms and other fields (a
// map of strings), or, for a namespace, to a map of IDs. A catalog with no
// messages map reads as an empty map. A key set twice, or anything but one
// messages = { … } map, is an error.
//
// It is the reader the toolkit loads catalogs with, exported so a tool that
// edits catalogs reads them exactly as an app will (#667).
//
// Since: 1.8
func ReadCatalog(data []byte) (map[string]any, error) {
	doc, err := pxf.Parse(data)
	if err != nil {
		return nil, err
	}
	var messages *pxf.BlockVal
	for _, e := range doc.Entries {
		a, ok := e.(*pxf.Assignment)
		if !ok || a.Key != "messages" {
			return nil, fmt.Errorf("lang: catalog: unexpected %s; a catalog holds one messages = { … } map", entryName(e))
		}
		if messages != nil {
			return nil, errors.New("lang: catalog: messages is set twice")
		}
		block, ok := a.Value.(*pxf.BlockVal)
		if !ok {
			return nil, errors.New("lang: catalog: messages must be a { … } map")
		}
		messages = block
	}
	if messages == nil {
		return map[string]any{}, nil
	}
	return catalogMap(messages.Entries, "messages")
}

// unmarshalCatalog is go-i18n's reader for PXF catalogs: ReadCatalog, storing
// the map in v, which go-i18n passes as a *any, as the JSON reader did.
func unmarshalCatalog(data []byte, v any) error {
	out, ok := v.(*any)
	if !ok {
		return fmt.Errorf("lang: catalog reader needs a *any, got %T", v)
	}
	m, err := ReadCatalog(data)
	if err != nil {
		return err
	}
	*out = m
	return nil
}

// catalogMap converts a block's entries, "key: value", "key = value" or
// "key { … }", to a map of strings and nested maps. A key set twice, in any
// of these forms, is an error.
func catalogMap(entries []pxf.Entry, at string) (map[string]any, error) {
	m := make(map[string]any, len(entries))
	for _, e := range entries {
		var key string
		var val pxf.Value
		switch e := e.(type) {
		case *pxf.MapEntry:
			key, val = e.Key, e.Value
		case *pxf.Assignment:
			key, val = e.Key, e.Value
		case *pxf.Block:
			key, val = e.Name, &pxf.BlockVal{Entries: e.Entries}
		default:
			return nil, fmt.Errorf("lang: catalog: %s: unexpected %s", at, entryName(e))
		}
		if _, dup := m[key]; dup {
			return nil, fmt.Errorf("lang: catalog: %s: %q is set twice", at, key)
		}
		switch v := val.(type) {
		case *pxf.StringVal:
			m[key] = v.Value
		case *pxf.BlockVal:
			nested, err := catalogMap(v.Entries, at+"."+key)
			if err != nil {
				return nil, err
			}
			m[key] = nested
		default:
			return nil, fmt.Errorf("lang: catalog: %s.%s: a message is a string or a { … } block", at, key)
		}
	}
	return m, nil
}

func entryName(e pxf.Entry) string {
	switch e := e.(type) {
	case *pxf.Assignment:
		return strings.TrimSpace(e.Key + " =")
	case *pxf.MapEntry:
		return fmt.Sprintf("%q:", e.Key)
	case *pxf.Block:
		return e.Name + " { … }"
	}
	return fmt.Sprintf("%T", e)
}
