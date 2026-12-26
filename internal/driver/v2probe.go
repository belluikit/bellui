package driver

// Probe for docs/design/v2-foundation.md, not for merge: after a visible walk
// from a root, records objects that sit under two parents in one tree, or
// twice under one. Writes to the file V2PROBE names.

import (
	"fmt"
	"os"
	"sync"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/internal/cache"
)

var (
	probePath = os.Getenv("V2PROBE")
	probeMu   sync.Mutex
	probeSeen = map[string]bool{}
	probeN    int
)

func probeWrite(s string) {
	f, err := os.OpenFile(probePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err == nil {
		_, _ = f.WriteString(s)
		_ = f.Close()
	}
}

func probeTree(root core.CanvasObject) {
	if probePath == "" || root == nil {
		return
	}
	parents := map[core.CanvasObject]core.CanvasObject{}
	var walk func(o, p core.CanvasObject, depth int)
	walk = func(o, p core.CanvasObject, depth int) {
		if o == nil || !o.Visible() || depth > 500 {
			return
		}
		if q, ok := parents[o]; ok {
			k := fmt.Sprintf("DUP %T under %T and %T same=%v\n", o, q, p, q == p)
			probeMu.Lock()
			if !probeSeen[k] {
				probeSeen[k] = true
				probeWrite(k)
			}
			probeMu.Unlock()
			return
		}
		parents[o] = p
		switch c := o.(type) {
		case *bellui.Container:
			for _, ch := range c.Objects {
				walk(ch, o, depth+1)
			}
		case core.Widget:
			if r, ok := cache.PeekRenderer(c); ok && r != nil {
				for _, ch := range r.Objects() {
					walk(ch, o, depth+1)
				}
			}
		}
	}
	walk(root, nil, 0)
	probeMu.Lock()
	probeN++
	if probeN == 1 || probeN%200 == 0 { // positive marker that the probe ran
		probeWrite(fmt.Sprintf("RAN %s trees=%d objects=%d\n", os.Args[0], probeN, len(parents)))
	}
	probeMu.Unlock()
}
