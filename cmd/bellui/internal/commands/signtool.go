package commands

import (
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
)

// signtoolCommand returns the command that runs signtool with args. They go
// in a response file ("signtool @file") and not on the command line, where
// other programs of the user and process logs could read the certificate's
// password (#1860). signtool can read it no other way: it has no option for
// stdin or the environment. cleanup removes the file.
//
// ok is false when the response file cannot hold args (see ansiBytes). The
// command then carries them itself, password included.
func signtoolCommand(signtool string, args []string) (cmd *exec.Cmd, cleanup func(), ok bool, err error) {
	lines := make([]string, len(args))
	for i, a := range args {
		if strings.ContainsAny(a, "\r\n") {
			return exec.Command(signtool, args...), func() {}, false, nil
		}
		lines[i] = quoteWindowsArg(a)
	}
	content, ok := ansiBytes(strings.Join(lines, "\r\n") + "\r\n")
	if !ok {
		return exec.Command(signtool, args...), func() {}, false, nil
	}

	dir, err := os.MkdirTemp("", "bellui-sign") // private to the user
	if err != nil {
		return nil, nil, false, err
	}
	cleanup = func() { os.RemoveAll(dir) }
	file := filepath.Join(dir, "sign.rsp")
	if err := os.WriteFile(file, content, 0o600); err != nil {
		cleanup()
		return nil, nil, false, err
	}
	cmd = exec.Command(signtool, "@"+file)
	// Given a response file, signtool splits its own path at the space in
	// "Program Files" and takes the rest for a command.
	cmd.Args[0] = "signtool.exe"
	return cmd, cleanup, true, nil
}

// runThenClean runs cmd and then cleanup, also when Ctrl+C ends cmd: without
// the handler it would end this process first and leave the file behind.
func runThenClean(cmd *exec.Cmd, cleanup func()) error {
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)
	defer signal.Stop(interrupt)
	defer cleanup()
	return cmd.Run()
}

// quoteWindowsArg quotes s the way a Windows program splits its command line:
// a backslash is doubled only in front of a quote.
func quoteWindowsArg(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	slashes := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			slashes++
		case '"':
			b.WriteString(strings.Repeat(`\`, slashes+1))
			slashes = 0
		default:
			slashes = 0
		}
		b.WriteByte(s[i])
	}
	b.WriteString(strings.Repeat(`\`, slashes))
	b.WriteByte('"')
	return b.String()
}
