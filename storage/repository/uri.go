package repository

import (
	"errors"
	"io"
	"mime"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/belluikit/bellui/v2"
)

// EqualURI returns true if the two URIs are equal.
//
// Since: 1.0
func EqualURI(t1, t2 bellui.URI) bool {
	if t1 == nil || t2 == nil {
		return t1 == t2
	}

	u1, ok1 := t1.(*uri)
	u2, ok2 := t2.(*uri)
	if ok1 && ok2 {
		// Knowing the type, pointers are either the same or fields are the same.
		return u1 == u2 || *u1 == *u2
	}

	return t1 == t2 || t1.String() == t2.String()
}

// Declare conformance with bellui.URI interface.
var _ bellui.URI = &uri{}

type uri struct {
	scheme    string
	authority string
	path      string
	query     string
	fragment  string
}

func (u *uri) Extension() string {
	return path.Ext(u.path)
}

func (u *uri) Name() string {
	return path.Base(u.path)
}

func (u *uri) MimeType() string {
	mimeTypeFull := mime.TypeByExtension(u.Extension())
	if mimeTypeFull == "" {
		mimeTypeFull = "text/plain"

		repo, err := ForURI(u)
		if err != nil {
			return "application/octet-stream"
		}

		readCloser, err := repo.Reader(u)
		if err == nil {
			defer readCloser.Close()
			// A server says what it sent; the body is not read for it.
			if typed, ok := readCloser.(interface{ ContentType() string }); ok {
				if ct := typed.ContentType(); ct != "" {
					mimeType, _, _ := strings.Cut(ct, ";")
					return strings.TrimSpace(mimeType)
				}
			}
			if !looksLikeText(readCloser) {
				mimeTypeFull = "application/octet-stream"
			}
		}
	}

	mimeType, _, _ := strings.Cut(mimeTypeFull, ";")
	return mimeType
}

func (u *uri) Scheme() string {
	return u.scheme
}

func (u *uri) String() string {
	// NOTE: this string reconstruction is mandated by IETF RFC3986,
	// section 5.3, pp. 35.
	s := strings.Builder{}
	s.Grow(len(u.scheme) + len(u.authority) + len(u.path) + len(u.query) + len(u.fragment) + len("://?#"))

	s.WriteString(u.scheme)
	s.WriteString("://")
	s.WriteString(u.authority)
	s.WriteString(u.path)

	if len(u.query) > 0 {
		s.WriteByte('?')
		s.WriteString(u.query)
	}
	if len(u.fragment) > 0 {
		s.WriteByte('#')
		s.WriteString(u.fragment)
	}
	return s.String()
}

func (u *uri) Authority() string {
	return u.authority
}

func (u *uri) Path() string {
	return u.path
}

func (u *uri) Query() string {
	return u.query
}

func (u *uri) Fragment() string {
	return u.fragment
}

// sniffLen is how much of a file looksLikeText reads, as much as
// http.DetectContentType considers.
const sniffLen = 512

// looksLikeText reads the start of r and reports whether it is text: valid
// UTF-8 with no control bytes but whitespace. It used to check only that
// the first line was valid UTF-8, so a file of 0xFF bytes, or "ok\n" and
// then binary, was text (#1817).
func looksLikeText(r io.Reader) bool {
	buf := make([]byte, sniffLen)
	n, err := io.ReadFull(r, buf)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return false
	}
	buf = buf[:n]
	if n == sniffLen {
		// The read may have cut the last rune short; that is not binary.
		for i := 0; i < utf8.UTFMax && len(buf) > 0 && !utf8.Valid(buf); i++ {
			buf = buf[:len(buf)-1]
		}
	}
	if !utf8.Valid(buf) {
		return false
	}
	for _, b := range buf {
		if b < 0x20 && b != '\t' && b != '\n' && b != '\r' && b != '\f' && b != 0x1B {
			return false
		}
	}
	return true
}
