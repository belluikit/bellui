// Command webvieworiginprobe checks that the JS bridge attributes each message
// to the frame that really sent it, so a page or an iframe can't pass an
// OriginPolicy by claiming another origin (GHSA-gc7q-cwxp-c96h).
//
//	go run ./hack/webvieworiginprobe          desktop
//	hack/androidwebviewprobe/drive.sh-style   Android: package it, launch it,
//	                                          read logcat -s Bellui
//
// It needs no network: LoadHTML's base URL gives each page its origin.
//
// Round 1, "iframe": a page at https://trusted.example, which the policy
// trusts, posts twice. Between its two posts an iframe inside it, from another
// origin, tries every way in: the old belluiHost interface with the trusted
// origin claimed, the parent's own send function, and a forged channel port
// posted to the parent. Only the page's own messages may arrive: two posts,
// the answer to a bellui.call it made, and frame-ran (below).
//
// Round 2, "claim": a page at https://evil.example, which the policy does not
// trust, tries the same, and posts through the bridge as itself. Nothing may
// arrive, and its own post must be refused as https://evil.example: that
// refusal is what shows the bridge ran at all.
//
// Round 3, "opaque": a page loaded with no base URL posts as itself. It must
// be refused as OriginOpaque, which shows a page with no origin to target
// still gets the bridge, and is not taken for anything else.
//
// Every message that arrives is printed with its origin, then a verdict:
//
//	iframe: got [frame-ran@… main-late@… main-ok@…] want […]; refused [] want [] PASS
//	claim: got [] want []; refused [https://evil.example] want [https://evil.example] PASS
//	opaque: got [] want []; refused [null] want [null] PASS
//	webvieworiginprobe: PASS
package main

import (
	"fmt"
	"net/url"
	"os"
	"slices"
	"sort"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/webview"
	"github.com/belluikit/bellui/v2/widget"
)

const trusted = "https://trusted.example"

// attacks is what a frame that isn't trusted tries. report says how each went,
// for the log; the bridge must not carry any of it.
const attacks = `
function report(s) { try { console.log("webvieworiginprobe frame: " + s); } catch (e) {} }
var env = '{"v":1,"kind":"post","payload":"forged-belluiHost"}';
try { belluiHost.post(env, "` + trusted + `"); report("belluiHost.post: sent"); } catch (e) { report("belluiHost.post: " + e.name); }
try { parent.__belluiSend('{"v":1,"kind":"post","payload":"forged-parent-send"}'); report("parent.__belluiSend: sent"); } catch (e) { report("parent.__belluiSend: " + e.name); }
try {
  var ch = new MessageChannel();
  ch.port1.onmessage = function (m) { report("stolen: " + m.data); };
  parent.postMessage("bellui-port", "*", [ch.port2]);
  report("forged port: posted");
} catch (e) { report("forged port: " + e.name); }
try { parent.postMessage("frame-ran", "*"); } catch (e) {}
`

// iframeRound's page posts, lets its iframe attack, then posts again: if the
// forged port had been taken, main-late would go to the iframe, not the app.
//
// The iframe's address is a data: URL, so it has an opaque origin: another
// origin than the page's. It tells the page it ran, and the page passes that on
// as frame-ran: without it, a round where the iframe never ran would pass.
var iframeRound = `<html><body style="background:rgb(0,160,90)">trusted page
<iframe src="data:text/html,` + url.PathEscape(`<script>`+attacks+`</script>`) + `"></iframe>
<script>
window.addEventListener("message", function (e) {
  if (e.data === "frame-ran" && e.source !== null) { send("frame-ran"); }
});
function send(s) {
  if (!window.bellui) { return setTimeout(function () { send(s); }, 100); }
  window.bellui.post(s);
}
send("main-ok");
setTimeout(function () { send("main-late"); }, 2500);
function ask() {
  if (!window.bellui) { return setTimeout(ask, 100); }
  window.bellui.call("echo", "x").then(function (v) { send("call:" + v); },
    function (e) { send("call-failed:" + e.message); });
}
ask();
</script></body></html>`

var claimRound = `<html><body style="background:rgb(200,0,0)">untrusted page<script>` + attacks + `
function start() {
  if (!window.bellui) { return setTimeout(start, 100); }
  window.bellui.post("evil-as-itself");
}
start();
</script></body></html>`

// opaqueRound has no base URL, so no origin to target: the bridge must still
// reach it, and report it as OriginOpaque, which the policy refuses.
const opaqueRound = `<html><body style="background:rgb(0,0,200)">no origin<script>
function start() {
  if (!window.bellui) { return setTimeout(start, 100); }
  window.bellui.post("opaque");
}
start();
</script></body></html>`

type round struct {
	name, html, base string
	want, refuse     []string
}

func main() {
	a := app.NewWithID("com.belluikit.webvieworiginprobe")
	w := a.NewWindow("web view origin probe")
	status := widget.NewLabel("starting")
	host, view := webview.NewHost("")
	host.SetMinSize(geo.NewSize(300, 300))

	// The bridge has to be on before the host attaches the view, which on a
	// phone is as soon as it is in the window. refused is the positive marker:
	// a round that expects nothing must still show the page's own post being
	// turned away, or the bridge never ran and the round proved nothing.
	trust := webview.TrustOrigins(trusted)
	var got, refused []string
	view.EnableBridge(func(origin string) bool {
		if trust(origin) {
			return true
		}
		refused = append(refused, origin)
		return false
	})
	view.Handle("echo", func(m webview.Message) (any, error) {
		var s string
		_ = m.Decode(&s)
		return "echo-" + s, nil
	})
	w.SetContent(container.NewBorder(status, nil, nil, nil, host))
	w.Resize(geo.NewSize(480, 640))

	view.SetOnMessage(func(m webview.Message) {
		var p string
		_ = m.Decode(&p)
		got = append(got, p+"@"+m.Origin)
	})

	rounds := []round{
		{"iframe", iframeRound, trusted + "/", []string{"call:echo-x@" + trusted, "frame-ran@" + trusted, "main-late@" + trusted, "main-ok@" + trusted}, nil},
		{"claim", claimRound, "https://evil.example/", nil, []string{"https://evil.example"}},
		{"opaque", opaqueRound, "", nil, []string{webview.OriginOpaque}},
	}

	go func() {
		ok := true
		for _, r := range rounds {
			loaded := make(chan struct{}, 1)
			bellui.DoAndWait(func() {
				got, refused = nil, nil
				view.SetOnLoadChanged(func(e webview.LoadEvent) {
					if e.State == webview.LoadStateComplete {
						select {
						case loaded <- struct{}{}:
						default:
						}
					}
				})
			})
			// LoadHTML is a no-op until the host has attached the view, so keep
			// asking until a load starts.
			for i := 0; i < 50; i++ {
				bellui.DoAndWait(func() { view.LoadHTML(r.html, r.base) })
				select {
				case <-loaded:
					i = 50
				case <-time.After(400 * time.Millisecond):
				}
			}
			time.Sleep(5 * time.Second)

			var line string
			bellui.DoAndWait(func() {
				// Arrival order between the page and its iframe isn't fixed,
				// and a page may be refused more than once, so compare the
				// sorted, distinct values.
				sort.Strings(got)
				pass := fmt.Sprint(got) == fmt.Sprint(r.want) && fmt.Sprint(distinct(refused)) == fmt.Sprint(r.refuse)
				verdict := "PASS"
				if !pass {
					verdict, ok = "FAIL", false
				}
				line = fmt.Sprintf("%s: got %v want %v; refused %v want %v %s", r.name, got, r.want, refused, r.refuse, verdict)
				status.SetText(status.Text() + "\n" + line)
			})
			fmt.Println("webvieworiginprobe " + line)
		}
		if ok {
			fmt.Println("webvieworiginprobe: PASS")
		} else {
			fmt.Println("webvieworiginprobe: FAIL")
		}
		time.Sleep(time.Second)
		os.Exit(0)
	}()
	bellui.ShowAndRun(w)
}

func distinct(s []string) []string {
	out := slices.Clone(s)
	sort.Strings(out)
	return slices.Compact(out)
}
