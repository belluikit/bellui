package tree

import (
	"os"
	"runtime"
	"strings"
)

// TouchLog counts who drops answers, when V2TOUCH is set. For the bench.
var (
	touching = os.Getenv("V2TOUCH") != ""
	TouchLog = map[string]int{}
)

func logTouch() {
	var pcs [14]uintptr
	fr := runtime.CallersFrames(pcs[:runtime.Callers(3, pcs[:])])
	var path []string
	for len(path) < 6 {
		f, more := fr.Next()
		path = append(path, f.Function[strings.LastIndex(f.Function, "/")+1:])
		if !more {
			break
		}
	}
	TouchLog[strings.Join(path, " < ")]++
}
