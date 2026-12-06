// Command fakeapple stands in for appleid.apple.com, so hack/authprobe can
// run Sign in with Apple's web flow on an Android device without an Apple
// account (#1776). It serves an OIDC discovery document, a JWKS, and an
// authorize endpoint that checks the request the way Apple documents it
// (response_type "code id_token", response_mode fragment, no scope) and
// answers with a signed ID token in the fragment of the return URL. The return
// page it serves is auth/apple_return.html itself, with APP_URL set, so the
// template that apps host is what runs.
//
// Each attempt the app makes asks /probe/next for its mode:
//
//	ok    the authorize endpoint redirects straight back with a token
//	back  it shows a page and waits: the driver presses Back to close the tab
//	deny  it redirects back with error=user_cancelled_authorize
//
// Every request is logged with a FAKEAPPLE prefix. Run it from the repository
// root; drive.sh does.
package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

const placeholder = `var APP_URL = "myapp://signin";`

func main() {
	addr := flag.String("addr", "127.0.0.1:8765", "listen address; the device reaches it as localhost through adb reverse")
	issuer := flag.String("issuer", "http://localhost:8765", "issuer, as the device sees the server")
	page := flag.String("page", "auth/apple_return.html", "the return page template")
	appURL := flag.String("app-url", "belluiauthprobe://signin", "APP_URL to put in the return page")
	modes := flag.String("modes", "ok,back,deny,ok", "the mode of each attempt, in order")
	flag.Parse()

	tmpl, err := os.ReadFile(*page)
	if err != nil {
		log.Fatal(err)
	}
	if !strings.Contains(string(tmpl), placeholder) {
		log.Fatalf("%s no longer has the line %q this server replaces", *page, placeholder)
	}
	returnPage := strings.Replace(string(tmpl), placeholder, fmt.Sprintf("var APP_URL = %q;", *appURL), 1)

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		log.Fatal(err)
	}

	var mu sync.Mutex
	queue := strings.Split(*modes, ",")
	mode, attempt := "", 0

	http.HandleFunc("/probe/next", func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if len(queue) == 0 {
			mode = "done"
		} else {
			mode, queue = queue[0], queue[1:]
			attempt++
		}
		log.Printf("FAKEAPPLE next attempt=%d mode=%s", attempt, mode)
		fmt.Fprint(w, mode)
	})
	http.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"issuer":                 *issuer,
			"authorization_endpoint": *issuer + "/auth/authorize",
			"token_endpoint":         *issuer + "/auth/token",
			"jwks_uri":               *issuer + "/auth/keys",
		})
	})
	http.HandleFunc("/auth/keys", func(w http.ResponseWriter, _ *http.Request) {
		b64 := base64.RawURLEncoding.EncodeToString
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
			"kty": "RSA", "kid": "probe", "alg": "RS256", "use": "sig",
			"n": b64(key.N.Bytes()), "e": b64(big.NewInt(int64(key.E)).Bytes()),
		}}})
	})
	http.HandleFunc("/auth/authorize", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		mu.Lock()
		m, n := mode, attempt
		mu.Unlock()
		log.Printf("FAKEAPPLE authorize attempt=%d mode=%s query=%s", n, m, r.URL.RawQuery)
		if bad := checkRequest(q); bad != "" {
			log.Printf("FAKEAPPLE BAD REQUEST: %s", bad)
			http.Error(w, bad, http.StatusBadRequest)
			return
		}
		back := q.Get("redirect_uri") + "#"
		if m == "deny" {
			http.Redirect(w, r, back+url.Values{"error": {"user_cancelled_authorize"}, "state": {q.Get("state")}}.Encode(), http.StatusFound)
			return
		}
		tok, err := sign(key, map[string]any{
			"iss": *issuer, "aud": q.Get("client_id"), "sub": "probe-user",
			"nonce": q.Get("nonce"), "iat": time.Now().Unix(), "exp": time.Now().Add(10 * time.Minute).Unix(),
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		to := back + url.Values{"code": {fmt.Sprintf("code-%d", n)}, "id_token": {tok}, "state": {q.Get("state")}}.Encode()
		if m == "back" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprintf(w, `<!doctype html><meta name=viewport content="width=device-width"><p style="font:24px sans-serif">Fake Apple: waiting. Press Back to cancel.</p><a href="%s">Continue</a>`, to)
			return
		}
		http.Redirect(w, r, to, http.StatusFound)
	})
	http.HandleFunc("/return", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("FAKEAPPLE return page served")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, returnPage)
	})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("FAKEAPPLE unexpected %s", r.URL)
		http.NotFound(w, r)
	})
	log.Printf("FAKEAPPLE listening on %s, issuer %s, modes %s", *addr, *issuer, *modes)
	log.Fatal(http.ListenAndServe(*addr, nil))
}

// checkRequest reports what in an authorization request Apple would refuse,
// or what the web flow must not ask for.
func checkRequest(q url.Values) string {
	switch {
	case q.Get("response_type") != "code id_token":
		return "response_type must be \"code id_token\", got " + q.Get("response_type")
	case q.Get("response_mode") != "fragment":
		return "response_mode must be fragment, got " + q.Get("response_mode")
	case q.Has("scope"):
		return "scope needs response_mode form_post, which the app cannot receive"
	case q.Get("client_id") == "", q.Get("state") == "", q.Get("nonce") == "":
		return "client_id, state and nonce are all required"
	case strings.Contains(q.Get("redirect_uri"), "#") || q.Get("redirect_uri") == "":
		return "redirect_uri must be set and have no fragment"
	}
	return ""
}

func sign(key *rsa.PrivateKey, claims map[string]any) (string, error) {
	enc := func(v any) (string, error) {
		b, err := json.Marshal(v)
		return base64.RawURLEncoding.EncodeToString(b), err
	}
	h, err := enc(map[string]string{"alg": "RS256", "kid": "probe", "typ": "JWT"})
	if err != nil {
		return "", err
	}
	c, err := enc(claims)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(h + "." + c))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return h + "." + c + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}
