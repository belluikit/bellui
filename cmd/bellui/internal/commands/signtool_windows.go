package commands

import (
	"unicode/utf8"
	"unsafe"

	"golang.org/x/sys/windows"
)

var procWideCharToMultiByte = windows.NewLazySystemDLL("kernel32.dll").NewProc("WideCharToMultiByte")

// ansiBytes returns s in the system's ANSI code page, the only encoding
// signtool reads a response file in: it takes UTF-8 letters for others, and
// refuses a file in UTF-16 or with a byte order mark (measured with SDK
// 10.0.26100, code page 1252). It reports false when the code page lacks a
// character, or needs two bytes for one, which was not measured.
func ansiBytes(s string) ([]byte, bool) {
	wide, err := windows.UTF16FromString(s)
	if err != nil {
		return nil, false
	}
	wide = wide[:len(wide)-1] // the final NUL
	if len(wide) == 0 {
		return nil, true
	}
	acp := windows.GetACP()
	out := make([]byte, 4*len(wide))
	n, _, _ := procWideCharToMultiByte.Call(uintptr(acp), 0,
		uintptr(unsafe.Pointer(&wide[0])), uintptr(len(wide)),
		uintptr(unsafe.Pointer(&out[0])), uintptr(len(out)), 0, 0)
	if int(n) != utf8.RuneCountInString(s) {
		return nil, false
	}
	out = out[:n]
	// Windows puts a look-alike or a "?" for a character it lacks.
	back := make([]uint16, len(wide)+1)
	m, err := windows.MultiByteToWideChar(acp, 0, &out[0], int32(len(out)), &back[0], int32(len(back)))
	if err != nil || windows.UTF16ToString(back[:m]) != s {
		return nil, false
	}
	return out, true
}
