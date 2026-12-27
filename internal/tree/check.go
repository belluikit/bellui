package tree

import (
	"fmt"
	"os"

	"github.com/belluikit/bellui/core"
)

var (
	checkPath = os.Getenv("V2CHECK")
	checkSeen = map[string]bool{}
	checked   int
)

func checkOut(s string) {
	if f, err := os.OpenFile(checkPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		_, _ = f.WriteString(s)
		_ = f.Close()
	}
}

// Checking says whether Check does anything.
func Checking() bool { return checkPath != "" }

// Check compares the tree under root with what the objects list, and writes
// each kind of wrong link once to the file V2CHECK names.
func Check(root core.CanvasObject, c core.Canvas) {
	if checkPath == "" || root == nil {
		return
	}
	Flush()
	n := 0
	var walk func(o core.CanvasObject)
	walk = func(o core.CanvasObject) {
		n++
		p := Of(o)
		for _, k := range Children(o) {
			if k == nil {
				continue
			}
			kn := Of(k)
			msg := ""
			switch {
			case kn == nil:
				msg = fmt.Sprintf("NONODE %T under %T\n", k, o)
			case kn.parent != p:
				msg = fmt.Sprintf("WRONG %T under %T, has parent=%v\n", k, o, kn.parent != nil)
			case Canvas(k) != c:
				msg = fmt.Sprintf("CANVAS %T under %T nil=%v\n", k, o, Canvas(k) == nil)
			}
			if msg != "" && !checkSeen[msg] {
				checkSeen[msg] = true
				checkOut(msg)
			}
			walk(k)
		}
	}
	walk(root)
	checked++
	if checked == 1 || checked%200 == 0 {
		checkOut(fmt.Sprintf("RAN %s frames=%d objects=%d steals=%d\n", os.Args[0], checked, n, Steals))
	}
}
