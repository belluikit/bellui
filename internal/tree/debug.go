package tree

import "fmt"

// Debug says what the lists still hold.
func Debug() string {
	s := fmt.Sprintf("pending=%d moved=%d roots=%d:", len(pending), len(moved), len(roots))
	for _, n := range pending {
		s += fmt.Sprintf(" p:%T", n.obj)
	}
	for _, n := range moved {
		s += fmt.Sprintf(" m:%T", n.obj)
	}
	return s
}
