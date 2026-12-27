package widget

import (
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/storage"
	"github.com/belluikit/bellui/v2/test"
)

// countingMimeURI counts MimeType calls, which may read the file or ask a
// server.
type countingMimeURI struct {
	bellui.URI
	calls *int
}

func (u countingMimeURI) MimeType() string {
	*u.calls++
	return "text/plain"
}

// A refresh does not look the type up again for the same URI: each one read
// the file, or made a request for a remote URI, on the main goroutine
// (#1817).
func TestFileIcon_LooksUpTheTypeOncePerURI(t *testing.T) {
	test.NewTempApp(t)
	calls := 0
	u := countingMimeURI{storage.NewFileURI("/tmp/noext"), &calls}
	icon := NewFileIcon(u)
	test.TempWidgetRenderer(t, icon)
	for range 5 {
		icon.Refresh()
	}
	if calls != 1 {
		t.Errorf("MimeType called %d times for one URI, want 1", calls)
	}
	icon.SetURI(countingMimeURI{storage.NewFileURI("/tmp/other"), &calls})
	if calls != 2 {
		t.Errorf("MimeType called %d times after a new URI, want 2", calls)
	}
}
