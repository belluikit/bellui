//go:build !windows

package commands

// ansiBytes returns s when it is ASCII, which is the same in every ANSI code
// page. signtool itself runs on Windows only.
func ansiBytes(s string) ([]byte, bool) {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return nil, false
		}
	}
	return []byte(s), true
}
