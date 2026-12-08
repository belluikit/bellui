//go:build !android && !wasm && (linux || openbsd || freebsd || netbsd)

package app

import "testing"

func TestDesktopExecArg(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{`/usr/bin/app`, `"/usr/bin/app"`},
		{`/opt/My App/app`, `"/opt/My App/app"`},
		{`/opt/100%/app`, `"/opt/100%%/app"`},
		{`/opt/a"b/app`, `"/opt/a\\"b/app"`},
		{"/opt/a`b$c/app", "\"/opt/a\\\\`b\\\\$c/app\""},
		{`/opt/a\b/app`, `"/opt/a\\\\b/app"`},
		{"/opt/a\nb/app", `"/opt/a\nb/app"`},
	} {
		if got := desktopExecArg(c.in); got != c.want {
			t.Errorf("desktopExecArg(%q) = %s, want %s", c.in, got, c.want)
		}
	}
}

func TestDesktopExec(t *testing.T) {
	if got, want := desktopExec("/opt/My App/app"), `"/opt/My App/app"`; got != want {
		t.Errorf("desktopExec = %s, want %s", got, want)
	}
	if got, want := desktopExec("/opt/100%/app"), `env "/opt/100%%/app"`; got != want {
		t.Errorf("desktopExec = %s, want %s", got, want)
	}
}

func TestDesktopEscape(t *testing.T) {
	if got, want := desktopEscape("My\nApp\\"), `My\nApp\\`; got != want {
		t.Errorf("desktopEscape = %s, want %s", got, want)
	}
}
