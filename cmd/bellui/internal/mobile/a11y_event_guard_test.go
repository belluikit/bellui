package mobile

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Android throws "Accessibility off. Did you forget to check that?" for an
// accessibility event sent while no service is on, and the app crashes. An app
// built with accessibility sent one at every start, from the setup's first
// snapshot, and couldn't open on a phone without a screen reader (#1653). Every
// method of the activity that sends one asks isAccessibilityEnabled() first.
// The activity reaches apps compiled into dex.go, so this reads its source.
func TestEveryAccessibilityEventIsSentOnlyWhileAccessibilityIsOn(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "internal", "driver", "mobile", "app", "GoNativeActivity.java"))
	if err != nil {
		t.Fatal(err)
	}
	// a method: its signature, up to the next one at the same indent
	methods := regexp.MustCompile(`(?m)^    (?:(?:private|public|protected|static|final|synchronized) )+[\w<>\[\], ]+ (\w+)\([^)]*\)[^{;]*\{`).FindAllSubmatchIndex(src, -1)
	sends := 0
	for i, m := range methods {
		end := len(src)
		if i+1 < len(methods) {
			end = methods[i+1][0]
		}
		body := string(src[m[1]:end])
		name := string(src[m[2]:m[3]])
		at := strings.Index(body, "requestSendAccessibilityEvent(")
		if at < 0 {
			continue
		}
		sends++
		if guard := strings.Index(body, "isAccessibilityEnabled()"); guard < 0 || guard > at {
			t.Errorf("%s sends an accessibility event without asking isAccessibilityEnabled() first", name)
		}
	}
	// positive marker: the method that sends them was found
	if sends == 0 {
		t.Fatal("no method of GoNativeActivity.java sends an accessibility event: the pattern no longer finds them")
	}
	t.Logf("%d method(s) send accessibility events, each only while accessibility is on", sends)
}
