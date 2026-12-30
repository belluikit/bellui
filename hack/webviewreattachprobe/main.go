// Command webviewreattachprobe checks that a web view destroyed and attached
// again still answers its native callbacks (GHSA-mx4f-rc9h-xhcg).
//
//	go run ./hack/webviewreattachprobe
//
// It attaches a view, loads a page that posts a bridge message and then tries
// to navigate to a host OnNavigate refuses, destroys the view, attaches it again
// and does the same. Each round prints what arrived:
//
//	round 1: message=true load=true navigate-asked=true navigated-away=false PASS
//
// Before the fix, the second round printed message=false load=false
// navigate-asked=false: the token the native callbacks carry had been dropped
// by Destroy and never registered again, so nothing reached Go and the
// navigation went through unchecked. The probe exits when both rounds are done,
// or after 20 s per round. On a phone it runs by itself; read it from logcat
// (tag Bellui) or the devicectl console.
package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/webview"
	"github.com/belluikit/bellui/v2/widget"
)

const blocked = "https://blocked.invalid/"

// page posts once, then tries to leave for a host the probe refuses. The
// navigation waits a little so the message is seen first. It waits for
// window.bellui too: on Android the shim arrives after the page's own first
// lines have run.
const page = `<html><body style="background:rgb(255,0,170)"><script>
function start() {
  if (!window.bellui) { return setTimeout(start, 100); }
  bellui.post('hello');
  setTimeout(function () { location.href = '` + blocked + `'; }, 300);
}
start();
</script></body></html>`

type round struct {
	message, load, asked, away bool
}

func main() {
	a := app.NewWithID("com.belluikit.webviewreattachprobe")
	w := a.NewWindow("web view re-attach probe")
	status := widget.NewLabel("starting")
	w.SetContent(status)
	w.Resize(geo.NewSize(480, 320))

	view := webview.New("")
	view.EnableBridge(webview.TrustAllOrigins())

	var cur *round
	view.SetOnMessage(func(webview.Message) { cur.message = true })
	view.SetOnLoadChanged(func(e webview.LoadEvent) {
		if e.State == webview.LoadStateComplete {
			cur.load = true
		}
		if strings.HasPrefix(e.URL, blocked) && e.State != webview.LoadStateFailed {
			cur.away = true
		}
	})
	view.SetOnNavigate(func(r webview.NavigationRequest) bool {
		if strings.HasPrefix(r.URL, blocked) {
			cur.asked = true
			return false
		}
		return true
	})

	report := func(n int, r *round) bool {
		ok := r.message && r.load && r.asked && !r.away
		verdict := "FAIL"
		if ok {
			verdict = "PASS"
		}
		line := fmt.Sprintf("round %d: message=%t load=%t navigate-asked=%t navigated-away=%t %s",
			n, r.message, r.load, r.asked, r.away, verdict)
		fmt.Println(line)
		status.SetText(status.Text() + "\n" + line)
		return ok
	}

	run := func(n int) bool {
		var err error
		bellui.DoAndWait(func() {
			cur = &round{}
			if err = view.Attach(w); err == nil {
				view.LoadHTML(page, "")
			}
		})
		if err != nil {
			fmt.Printf("round %d: attach failed: %v\n", n, err)
			return false
		}
		// Wait on the bellui goroutine's terms: callbacks arrive through it.
		deadline := time.Now().Add(20 * time.Second)
		for time.Now().Before(deadline) {
			done := make(chan bool)
			go func() {
				time.Sleep(200 * time.Millisecond)
				bellui.DoAndWait(func() { done <- cur.message && cur.load && cur.asked })
			}()
			if <-done {
				// Give a navigation that slipped past OnNavigate time to land.
				time.Sleep(time.Second)
				break
			}
		}
		var ok bool
		bellui.DoAndWait(func() { ok = report(n, cur) })
		return ok
	}

	go func() {
		time.Sleep(time.Second)
		ok1 := run(1)
		bellui.DoAndWait(view.Destroy)
		ok2 := run(2)
		bellui.DoAndWait(view.Destroy)
		if ok1 && ok2 {
			fmt.Println("webviewreattachprobe: PASS")
		} else {
			fmt.Println("webviewreattachprobe: FAIL")
		}
		time.Sleep(time.Second) // let the last line reach logcat
		os.Exit(0)
	}()
	bellui.ShowAndRun(w)
}
