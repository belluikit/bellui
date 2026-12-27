package tree

import (
	"fmt"
	"os"

	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/internal/layoutgen"
	"github.com/belluikit/bellui/internal/v2mode"
)

// An object's node keeps its last answers to "how tall are you at this width".
//
// Touch drops the answers of an object and of everything above it. It is
// called for what can change a height: a refresh, a change of children, and a
// new width for an object that can't say its height at another. Every answer
// is dropped by a change of theme, and by what package layoutgen counts (show,
// hide, a min size set), as v1's min-size pass does.
type answer struct {
	w, h float32
	gen  uint64 // 0 for none
}

var (
	heightGen uint64 = 1
	quiet     int

	// counters for the bench
	Hits, Misses, Touches int

	heightCheck = os.Getenv("V2HCHECK")
	heightSeen  = map[string]bool{}
	comparing   bool
)

func init() {
	if v2mode.Heights {
		core.Heights = heights{}
	}
}

// ResetHeights drops every answer.
func ResetHeights() { heightGen++ }

func stamp() uint64 { return heightGen + layoutgen.Epoch() }

// Touch drops the answers of n and of everything above it.
func (n *Node) Touch() {
	if !v2mode.Heights {
		return
	}
	Touches++
	if touching {
		logTouch()
	}
	for ; n != nil; n = n.parent {
		n.ans[0].gen, n.ans[1].gen = 0, 0
	}
}

// Refreshed is Touch for a refresh, unless it runs Quietly.
func (n *Node) Refreshed() {
	if v2mode.Heights && quiet == 0 {
		n.Touch()
	}
}

// Repainted is for a canvas primitive that asks to be painted again: a
// colour, a size, or other text. Only another MinSize drops answers. It is
// measured only when something above holds one.
func Repainted(o core.CanvasObject) {
	if !v2mode.Heights || quiet > 0 {
		return
	}
	n := Of(o)
	if n == nil {
		return
	}
	if !n.answered() {
		n.min = geo.NewSize(-1, -1) // not known: the next one counts as new
		return
	}
	if min := o.MinSize(); n.min != min {
		n.min = min
		n.Touch()
	}
}

// answered says whether n or anything above it holds an answer.
func (n *Node) answered() bool {
	for g := stamp(); n != nil; n = n.parent {
		if n.ans[0].gen == g || n.ans[1].gen == g {
			return true
		}
	}
	return false
}

// Quietly runs f, whose refreshes only follow a new size or paint again:
// text that wraps again gives the same answers as before.
func Quietly(f func()) { Hush(); defer Unhush(); f() }

// Hush and Unhush are Quietly for the rest of a function.
func Hush()   { quiet++ }
func Unhush() { quiet-- }

// NewWidth is for an object that got another width and can't say its height
// at a width: its height may have followed. V2STRICT trusts it not to.
func (n *Node) NewWidth() {
	if !strict {
		n.Touch()
	}
}

var strict = os.Getenv("V2STRICT") != ""

type heights struct{}

func (heights) Look(o core.CanvasObject, w float32) (float32, bool) {
	if comparing {
		return 0, false
	}
	n := Of(o)
	if n == nil {
		return 0, false
	}
	Flush()
	if n.cut {
		return 0, false // its children don't report to it
	}
	g := stamp()
	for i := range n.ans {
		if a := &n.ans[i]; a.gen == g && a.w == w {
			Hits++
			if heightCheck != "" {
				compare(o, w, a.h)
			}
			return a.h, true
		}
	}
	Misses++
	return 0, false
}

func (heights) Keep(o core.CanvasObject, w, h float32) {
	if comparing {
		return
	}
	if n := Of(o); n != nil && !n.cut {
		if n.ans[0].w != w {
			n.ans[1] = n.ans[0]
		}
		n.ans[0] = answer{w: w, h: h, gen: stamp()}
	}
}

// compare asks again, and writes each kind of wrong answer once to the file
// V2HCHECK names.
func compare(o core.CanvasObject, w, kept float32) {
	comparing = true
	now := core.HeightAt(o, w)
	comparing = false
	msg := ""
	if d := now - kept; d > 0.01 || d < -0.01 {
		msg = fmt.Sprintf("STALE %T at %.1f: kept %.1f, now %.1f", o, w, kept, now)
	} else if Hits%2000 == 1 {
		msg = fmt.Sprintf("RAN %s hits=%d misses=%d", os.Args[0], Hits, Misses)
	}
	if msg == "" || heightSeen[msg] {
		return
	}
	heightSeen[msg] = true
	if f, err := os.OpenFile(heightCheck, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		_, _ = f.WriteString(msg + "\n")
		_ = f.Close()
	}
}
