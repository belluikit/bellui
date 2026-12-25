package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sync"
)

// browser is a Chrome that this program started and drives over the DevTools
// protocol. It talks through a pipe (--remote-debugging-pipe): no port that
// another program could use, and no WebSocket client to depend on.
type browser struct {
	cmd     *exec.Cmd
	profile string
	to      *os.File
	session string // the page's

	mu      sync.Mutex
	next    int
	waiting map[int]chan reply

	console syncBuffer    // what the page logged and threw
	gone    chan struct{} // closed when the pipe ends
	err     error         // why, once gone is closed
}

type reply struct {
	Result json.RawMessage
	Error  *struct{ Message string }
}

// findChrome is a Chrome or Chromium on this computer, or "".
func findChrome() string {
	names := []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser"}
	if runtime.GOOS == "darwin" {
		names = []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
		}
	}
	for _, n := range names {
		if path, err := exec.LookPath(n); err == nil {
			return path
		}
	}
	return ""
}

// startBrowser starts Chrome with a new, empty profile, so the walk never sees
// or changes the user's own.
func startBrowser(ctx context.Context, path string, show bool) (*browser, error) {
	if runtime.GOOS == "windows" {
		return nil, errors.New("the browser is driven through extra pipes, which Go cannot give a program on Windows")
	}
	profile, err := os.MkdirTemp("", "releasecheck-chrome-")
	if err != nil {
		return nil, err
	}
	childIn, to, err := os.Pipe()
	if err != nil {
		return nil, errors.Join(err, os.RemoveAll(profile))
	}
	from, childOut, err := os.Pipe()
	if err != nil {
		return nil, errors.Join(err, childIn.Close(), to.Close(), os.RemoveAll(profile))
	}
	args := []string{
		"--remote-debugging-pipe", "--user-data-dir=" + profile,
		"--no-first-run", "--no-default-browser-check", "--disable-extensions", "--mute-audio",
		"--force-device-scale-factor=1", "--window-size=1100,900", "--lang=en-US",
	}
	if !show {
		args = append(args, "--headless=new")
	}
	b := &browser{
		cmd: exec.CommandContext(ctx, path, append(args, "about:blank")...), profile: profile,
		to: to, waiting: map[int]chan reply{}, gone: make(chan struct{}),
	}
	b.cmd.ExtraFiles = []*os.File{childIn, childOut} // 3 and 4, where Chrome reads and writes
	err = b.cmd.Start()
	childIn.Close()
	childOut.Close()
	if err != nil {
		return nil, errors.Join(err, to.Close(), from.Close(), os.RemoveAll(profile))
	}
	go b.read(from)
	return b, nil
}

// read takes messages, each ended by a zero byte, until the browser ends.
func (b *browser) read(from *os.File) {
	defer from.Close()
	in := bufio.NewReader(from)
	for {
		data, err := in.ReadBytes(0)
		if err != nil {
			b.err = err
			close(b.gone)
			return
		}
		var m struct {
			ID     int
			Method string
			Params json.RawMessage
			reply
		}
		if err := json.Unmarshal(bytes.TrimSuffix(data, []byte{0}), &m); err != nil {
			fmt.Fprintf(&b.console, "unreadable message: %v\n", err)
			continue
		}
		if m.Method == "Runtime.consoleAPICalled" || m.Method == "Runtime.exceptionThrown" {
			fmt.Fprintf(&b.console, "%s\n", m.Params)
		}
		b.mu.Lock()
		c := b.waiting[m.ID]
		delete(b.waiting, m.ID)
		b.mu.Unlock()
		if c != nil {
			c <- m.reply
		}
	}
}

// call runs one command and waits for its answer.
func (b *browser) call(session, method string, params, result any) error {
	wait, err := b.send(session, method, params)
	if err != nil {
		return err
	}
	return wait(result)
}

// send sends one command. The function it returns waits for the answer.
func (b *browser) send(session, method string, params any) (func(result any) error, error) {
	c := make(chan reply, 1)
	b.mu.Lock()
	b.next++
	m := map[string]any{"id": b.next, "method": method, "params": params}
	if session != "" {
		m["sessionId"] = session
	}
	data, err := json.Marshal(m)
	if err == nil {
		b.waiting[b.next] = c
		_, err = b.to.Write(append(data, 0))
	}
	b.mu.Unlock()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", method, err)
	}
	return func(result any) error {
		select {
		case r := <-c:
			if r.Error != nil {
				return fmt.Errorf("%s: %s", method, r.Error.Message)
			}
			if result == nil {
				return nil
			}
			return json.Unmarshal(r.Result, result)
		case <-b.gone:
			return fmt.Errorf("%s: the browser ended: %w", method, b.err)
		}
	}, nil
}

func (b *browser) page(method string, params, result any) error {
	return b.call(b.session, method, params, result)
}

// open shows address in a new page, which the later calls drive.
func (b *browser) open(address string) error {
	var target struct{ TargetID string }
	if err := b.call("", "Target.createTarget", map[string]any{"url": "about:blank"}, &target); err != nil {
		return err
	}
	var attached struct{ SessionID string }
	if err := b.call("", "Target.attachToTarget", map[string]any{"targetId": target.TargetID, "flatten": true}, &attached); err != nil {
		return err
	}
	b.session = attached.SessionID
	if err := b.page("Runtime.enable", map[string]any{}, nil); err != nil {
		return err
	}
	return b.page("Page.navigate", map[string]any{"url": address}, nil)
}

// stop ends the browser and removes its profile.
func (b *browser) stop() {
	_ = b.to.Close()
	_ = b.cmd.Process.Kill()
	_ = b.cmd.Wait()
	_ = os.RemoveAll(b.profile)
}
