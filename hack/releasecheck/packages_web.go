package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

// web is CLI-04 and CLI-11.
func (p *packager) web() []*scripted {
	names := &scripted{id: "CLI-04"}
	secure := &scripted{id: "CLI-11", left: "Open the plain and the https address on a phone; and try --tunnel, if cloudflared is installed."}
	// Each records into its own, since they run at the same time.
	gallery := &scripted{}
	together(
		func() {
			p.served(gallery, "gallery", p.gallery, func(server) {})
		},
		func() {
			p.served(names, "companion app", p.companion, func(server) {})
			p.servedSecurely(secure)
		},
	)
	names.facts = append(names.facts, gallery.facts...)
	return []*scripted{names, secure}
}

// server is a running bellui serve.
type server struct {
	printed string // what it said when it came up
	port    string
	client  *http.Client
}

func (p *packager) served(s *scripted, name, dir string, look func(server), args ...string) {
	scheme := "http"
	if len(args) > 0 {
		scheme = "https"
	}
	port, err := freePort()
	if !s.succeeds("a port is free", err) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), packageTimeout)
	defer cancel()
	c := exec.CommandContext(ctx, p.bellui, append([]string{"serve", "--http-port", port}, args...)...)
	c.Dir, c.Env = dir, p.env
	var out syncBuffer
	c.Stdout, c.Stderr = &out, &out
	if !s.succeeds("bellui serve starts for the "+name, c.Start()) {
		return
	}
	ended := make(chan error, 1)
	go func() { ended <- c.Wait() }()

	sv := server{port: port, client: &http.Client{
		Timeout:   30 * time.Second,
		Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}, // self-signed; servedSecurely compares it
	}}
	base := scheme + "://localhost:" + port
	for up := false; !up; {
		select {
		case err := <-ended:
			s.expect(false, "bellui serve keeps running for the "+name, fmt.Sprintf("%v\n%s", err, out.String()))
			return
		case <-time.After(200 * time.Millisecond):
			_, err := sv.get(base + "/")
			up = err == nil
		}
	}
	sv.printed = out.String()

	id := manifestID(dir)
	s.expect(id != "" && strings.Contains(sv.printed, "Serving "+id+" at: "+base+"\n"), "bellui serve names the "+name+" and its address", sv.printed)
	page, err := sv.get(base + "/")
	if s.succeeds("the "+name+"'s page is served", err) {
		s.expect(bytes.Contains(page, []byte("wasm_exec.js")), "the page starts a WebAssembly app", string(page))
	}
	if wasm, err := one(filepath.Join(dir, "wasm"), "*.wasm"); s.succeeds("there is one WebAssembly file", err) {
		program, err := sv.get(base + "/" + url.PathEscape(filepath.Base(wasm)))
		if s.succeeds("the "+name+"'s program is served", err) {
			s.expect(bytes.HasPrefix(program, []byte("\x00asm")), "it is a WebAssembly program", fmt.Sprintf("%d bytes, starting %q", len(program), program[:min(8, len(program))]))
		}
	}
	look(sv)

	if runtime.GOOS == "windows" {
		_ = c.Process.Kill() // Windows has no Ctrl-C to send to one process
		<-ended
		return
	}
	_ = c.Process.Signal(os.Interrupt)
	select {
	case err := <-ended:
		s.succeeds("Ctrl-C stops bellui serve", err)
	case <-time.After(10 * time.Second):
		s.expect(false, "Ctrl-C stops bellui serve", "still running after 10 seconds")
		_ = c.Process.Kill()
		<-ended
	}
}

var fingerprintLine = regexp.MustCompile(`SHA-256 fingerprint: ([0-9A-F:]+)`)

// servedSecurely checks what a phone is told and given over https. The phone
// itself is left to a person.
func (p *packager) servedSecurely(s *scripted) {
	p.served(s, "companion app", p.companion, func(sv server) {
		page, err := sv.get("https://localhost:" + sv.port + "/")
		if s.succeeds("the page can be read", err) {
			s.expect(bytes.Contains(page, []byte("WebGPU needs a secure page")), "the page can say that WebGPU needs a secure page", string(page))
		}
		print := ""
		if m := fingerprintLine.FindStringSubmatch(sv.printed); m != nil {
			print = m[1]
		}
		addrs, err := networkAddresses()
		if !s.succeeds("this computer's addresses can be listed", err) {
			return
		}
		if len(addrs) == 0 {
			s.blocked = "this computer has no network address"
			return
		}
		for _, ip := range addrs {
			at := "https://" + net.JoinHostPort(ip, sv.port)
			s.expect(strings.Contains(sv.printed, at+"\n"), "bellui serve prints "+at, sv.printed)
			conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 10 * time.Second}, "tcp", net.JoinHostPort(ip, sv.port), &tls.Config{InsecureSkipVerify: true})
			if !s.succeeds(at+" answers", err) {
				continue
			}
			cert := conn.ConnectionState().PeerCertificates[0]
			conn.Close()
			sum := sha256.Sum256(cert.Raw)
			got := strings.ReplaceAll(fmt.Sprintf("% X", sum[:]), " ", ":")
			s.expect(print == got, "the printed fingerprint is the certificate's", "printed "+print+", served "+got)
			s.succeeds("the certificate is for "+ip, cert.VerifyHostname(ip))
		}
	}, "--https")
}

func (s server) get(address string) ([]byte, error) {
	resp, err := s.client.Get(address)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New(address + ": " + resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// freePort is a port nothing listens on now.
func freePort() (string, error) {
	l, err := net.Listen("tcp", ":0")
	if err != nil {
		return "", err
	}
	defer l.Close()
	_, port, err := net.SplitHostPort(l.Addr().String())
	return port, err
}

// networkAddresses are the IPv4 addresses another device could reach this
// computer at.
func networkAddresses() ([]string, error) {
	addrs, err := net.InterfaceAddrs()
	var out []string
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && !n.IP.IsLoopback() && !n.IP.IsLinkLocalUnicast() {
			out = append(out, n.IP.String())
		}
	}
	return out, err
}

var idLine = regexp.MustCompile(`(?m)^\s*id\s*=\s*"([^"]+)"`)

// manifestID is the id in an app's manifest.pxf.
func manifestID(dir string) string {
	data, _ := os.ReadFile(filepath.Join(dir, "manifest.pxf"))
	if m := idLine.FindSubmatch(data); m != nil {
		return string(m[1])
	}
	return ""
}

// syncBuffer collects a running program's output while it is read.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}
