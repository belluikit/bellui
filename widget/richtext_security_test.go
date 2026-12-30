package widget

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/storage"
	"github.com/belluikit/bellui/v2/test"
)

// TestRichText_AllowRemoteContentGate verifies that an image segment is only
// fetched when the embedding RichText opts into remote content; otherwise it
// renders a broken-image placeholder and touches neither the network nor the
// disk (pre-rebrand tracker #285).
func TestRichText_AllowRemoteContentGate(t *testing.T) {
	test.NewTempApp(t)

	fileURI := storage.NewFileURI("/tmp/bellui-security-test.png")

	t.Run("blocked by default", func(t *testing.T) {
		seg := &ImageSegment{Source: fileURI}
		rt := NewRichText(seg)

		vis := rt.cachedSegmentVisual(seg, 0).(*richImage)
		assert.False(t, seg.allowRemote)
		assert.Empty(t, vis.img.File(), "must not reference a file when not allowed")
		assert.NotNil(t, vis.img.Resource(), "should fall back to placeholder resource")
	})

	t.Run("loaded when opted in", func(t *testing.T) {
		seg := &ImageSegment{Source: fileURI}
		rt := &RichText{segments: []RichTextSegment{seg}, allowRemoteContent: true}

		vis := rt.cachedSegmentVisual(seg, 0).(*richImage)
		assert.True(t, seg.allowRemote)
		assert.Equal(t, "/tmp/bellui-security-test.png", vis.img.File())
	})

	t.Run("nil source renders placeholder", func(t *testing.T) {
		seg := &ImageSegment{Source: nil}
		rt := &RichText{segments: []RichTextSegment{seg}, allowRemoteContent: true}

		vis := rt.cachedSegmentVisual(seg, 0).(*richImage)
		assert.Empty(t, vis.img.File())
		assert.NotNil(t, vis.img.Resource())
	})
}

// TestParsedLinkURL covers the link-scheme allowlist applied to links taken from
// untrusted markup (pre-rebrand tracker #285).
func TestParsedLinkURL(t *testing.T) {
	for _, tt := range []struct {
		raw     string
		allowed bool
	}{
		{"https://bellui.io/", true},
		{"http://bellui.io/", true},
		{"mailto:a@b.com", true},
		{"/relative/path", false},
		{"relative/path", false},
		{"#anchor", false},
		{"/System/Applications/Calculator.app", false},
		{"-aCalculator", false},
		{"calc.exe", false},
		{"//host/share", false},
		{"file:///etc/passwd", false},
		{"smb://host/share", false},
		{"javascript:alert(1)", false},
		{"search-ms:query=secret", false},
		{"ms-msdt:/id", false},
	} {
		u := parsedLinkURL(tt.raw)
		if tt.allowed {
			assert.NotNil(t, u, tt.raw)
		} else {
			assert.Nil(t, u, tt.raw)
		}
	}
}

// urlRecorder is an app whose OpenURL records the URL instead of opening it.
type urlRecorder struct {
	bellui.App
	opened []string
}

func (r *urlRecorder) OpenURL(u *url.URL) error {
	r.opened = append(r.opened, u.String())
	return nil
}

// TestRichText_UntrustedLinkTapNeverReachesOpenURL taps every link of untrusted
// Markdown and HTML and checks that only the http/https/mailto ones reach
// bellui.OpenURL. Links with no scheme used to get through, and the desktop
// openers launched them as local files, apps or options (GHSA-j7j4-f4rr-82m6).
func TestRichText_UntrustedLinkTapNeverReachesOpenURL(t *testing.T) {
	rec := &urlRecorder{App: test.NewTempApp(t)}
	bellui.SetCurrentApp(rec)

	hostile := []string{
		"/System/Applications/Calculator.app",
		"-aCalculator",
		"calc.exe",
		"relative/file.txt",
		"#anchor",
		"file:///etc/passwd",
	}
	safe := []string{"https://bellui.io/", "mailto:a@b.com"}

	var md, html string
	for _, dest := range append(append([]string{}, hostile...), safe...) {
		md += "[x](" + dest + ") "
		html += `<a href="` + dest + `">x</a> `
	}

	for name, rt := range map[string]*RichText{
		"markdown": NewRichTextFromMarkdown(md),
		"html":     NewRichTextFromHTML(html),
	} {
		t.Run(name, func(t *testing.T) {
			rec.opened = nil
			links := 0
			for i, seg := range rt.segments {
				links += tapLinks(t, rt, seg, i)
			}
			require.Equal(t, len(hostile)+len(safe), links, "every link must be parsed as a link")
			assert.Equal(t, safe, rec.opened)
		})
	}
}

// tapLinks taps every hyperlink in seg and its children, and returns how many
// it tapped.
func tapLinks(t *testing.T, rt *RichText, seg RichTextSegment, offset int) int {
	t.Helper()
	switch s := seg.(type) {
	case *HyperlinkSegment:
		box := rt.cachedSegmentVisual(s, offset).(*bellui.Container)
		box.Objects()[0].(*Hyperlink).fireTapped()
		return 1
	case *ParagraphSegment:
		n := 0
		for i, child := range s.Texts {
			n += tapLinks(t, rt, child, offset*1000+i)
		}
		return n
	}
	return 0
}
