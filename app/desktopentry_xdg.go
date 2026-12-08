//go:build !android && !wasm && (linux || openbsd || freebsd || netbsd)

package app

import "strings"

// desktopExec is the Exec value that runs the program at path, with no
// arguments (#1820).
//
// A path with a % runs through env. The spec's escape, %%, is right, but
// GLib (GNOME's autostart) checks that the program exists before it expands
// field codes, so it looks for a literal "100%%" and refuses the entry. As
// env's argument the path is expanded like any other.
func desktopExec(path string) string {
	if strings.Contains(path, "%") {
		return "env " + desktopExecArg(path)
	}
	return desktopExecArg(path)
}

// desktopExecArg is s as one quoted argument of a Desktop Entry Exec key
// (#1820). An unquoted path with a space split into two arguments, and a %
// started a field code. The spec applies the string escapes (\\, \n, ...)
// before the quoting rules, so a backslash inside quotes is written as four
// of them, and ", ` and $ as \\ followed by the character.
func desktopExecArg(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"', '`', '$':
			b.WriteString(`\\`)
			b.WriteRune(r)
		case '\\':
			b.WriteString(`\\\\`)
		case '%':
			b.WriteString("%%")
		default:
			b.WriteString(desktopEscape(string(r)))
		}
	}
	b.WriteByte('"')
	return b.String()
}

// desktopEscape applies a Desktop Entry string's escapes, so a value with a
// newline cannot start another key.
func desktopEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, "\n", `\n`, "\r", `\r`, "\t", `\t`).Replace(s)
}
