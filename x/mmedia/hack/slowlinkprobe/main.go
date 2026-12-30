// Command slowlinkprobe plays a file over a link that is slow, lossy or away
// for a while, and counts the stalls, to judge how far ahead the Go https
// reader has to fetch (#1679). It opens no window and no audio device: it
// decodes as the pipeline does, a second ahead of a clock, and a stall is the
// clock reaching the end of what is decoded.
//
// Linux only, as root: it serves the file to itself over loopback, HTTP/2 over
// TLS, and shapes loopback with tc netem. run.sh runs it in a container.
//
//	slowlinkprobe -file song.mp3 -link "delay 75ms loss 2% rate 250kbit" -for 180s
//	slowlinkprobe -file song.mp3 -link "delay 25ms rate 8mbit" -outage 20s -every 60s
//	slowlinkprobe ... -ahead 60s -max 8388608
//
// It prints one RESULT line.
package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"flag"
	"fmt"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/belluikit/bellui/x/mmedia/v2/internal/source"
)

var (
	file   = flag.String("file", "", "media file to play")
	link   = flag.String("link", "", "netem parameters of the link, each way")
	outage = flag.Duration("outage", 0, "how long the link is away")
	every  = flag.Duration("every", time.Minute, "how often the link goes away")
	length = flag.Duration("for", 3*time.Minute, "how long to play")
	pre    = flag.Duration("prefetch", 0, "Buffer.Prefetch; 0 is the default")
	ahead  = flag.Duration("ahead", 0, "Buffer.Ahead; 0 is the default")
	most   = flag.Int64("max", 0, "Buffer.MaxBytes; 0 is the default")
	label  = flag.String("label", "", "label for the RESULT line")
)

// tc sets loopback's netem parameters.
func tc(verb, params string) {
	args := append([]string{"qdisc", verb, "dev", "lo", "root", "netem"}, strings.Fields(params)...)
	if out, err := exec.Command("tc", args...).CombinedOutput(); err != nil {
		log.Fatalf("tc %v: %v %s", args, err, out)
	}
}

func certificate() tls.Certificate {
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	t := &x509.Certificate{
		SerialNumber: big.NewInt(1), NotAfter: time.Now().Add(time.Hour),
		IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)},
	}
	der, err := x509.CreateCertificate(rand.Reader, t, t, &key.PublicKey, key)
	if err != nil {
		log.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

// counting counts what the client's connections receive.
type counting struct {
	net.Conn
	n *atomic.Int64
}

func (c counting) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	c.n.Add(int64(n))
	return n, err
}

// SetReadBuffer is what the reader's transport asks of a connection.
func (c counting) SetReadBuffer(n int) error { return c.Conn.(*net.TCPConn).SetReadBuffer(n) }

func main() {
	flag.Parse()
	if err := exec.Command("ip", "link", "set", "lo", "mtu", "1500").Run(); err != nil {
		log.Fatal(err)
	}
	// Segments, not 64 KB bundles, so a lost one is a packet.
	_ = exec.Command("ethtool", "-K", "lo", "tso", "off", "gso", "off", "gro", "off").Run()
	_ = exec.Command("tc", "qdisc", "del", "dev", "lo", "root").Run()
	tc("add", *link)

	var requests atomic.Int64
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			http.ServeFile(w, r, *file)
		}),
		TLSConfig: &tls.Config{Certificates: []tls.Certificate{certificate()}, NextProtos: []string{"h2", "http/1.1"}},
		ErrorLog:  log.New(os.Stderr, "server: ", 0),
	}
	go func() { _ = srv.ServeTLS(ln, "", "") }()

	var received atomic.Int64
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} // its own server
	t.ForceAttemptHTTP2 = true
	d := &net.Dialer{Timeout: 30 * time.Second}
	t.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		c, err := d.DialContext(ctx, network, addr)
		if err != nil {
			return nil, err
		}
		return counting{c, &received}, nil
	}
	source.UseGoHTTPSForProbes(&http.Client{Transport: bound(t)})

	begin := time.Now()
	s, err := open("https://" + ln.Addr().String() + "/" + "m")
	if err != nil {
		fmt.Printf("RESULT %s OPEN-FAILED after %v: %v\n", *label, time.Since(begin).Round(time.Millisecond), err)
		return
	}
	opened := time.Since(begin)
	started(s)

	var mu sync.Mutex
	var decoded time.Duration // media time decoded
	perSec := s.SampleRate() * s.Channels() * 2
	s.SetAudioCallback(func(p []byte) {
		mu.Lock()
		decoded += time.Duration(float64(len(p)) / float64(perSec) * float64(time.Second))
		mu.Unlock()
	})
	var played time.Duration // guarded by mu
	var ended atomic.Bool
	go func() {
		for !s.HasEnded() {
			mu.Lock()
			full := decoded-played > time.Second
			mu.Unlock()
			if full {
				time.Sleep(5 * time.Millisecond)
				continue
			}
			s.Decode(0)
		}
		ended.Store(true)
	}()

	if *outage > 0 {
		go func() {
			for {
				time.Sleep(*every - *outage)
				tc("change", *link+" loss 100%")
				time.Sleep(*outage)
				tc("change", *link+" loss 0%")
			}
		}()
	}

	var first time.Duration
	var stalls int
	var stalled, longest, current time.Duration
	last := time.Now()
	stop := last.Add(*length)
	for now := last; now.Before(stop); now = time.Now() {
		step := now.Sub(last)
		last = now
		mu.Lock()
		have := decoded - played
		take := min(step, have)
		played += take
		mu.Unlock()
		switch {
		case first == 0:
			if have > 0 {
				first = time.Since(begin)
			}
		case take < step && !ended.Load():
			if current == 0 {
				stalls++
			}
			current += step - take
			stalled += step - take
			longest = max(longest, current)
		default:
			current = 0
		}
		if ended.Load() && have <= 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.Lock()
	at := played
	mu.Unlock()
	fmt.Printf("RESULT %s opened=%v first=%v stalls=%d stalled=%v longest=%v played=%v received=%dKB requests=%d err=%v\n",
		*label, opened.Round(time.Millisecond), first.Round(time.Millisecond), stalls, stalled.Round(10*time.Millisecond),
		longest.Round(10*time.Millisecond), at.Round(time.Second), received.Load()>>10, requests.Load(), s.Err())
}
