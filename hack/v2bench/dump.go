package v2bench

import (
	"fmt"
	"os"
	"strings"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/internal/cache"
)

func dump(o core.CanvasObject, d int) {
	if o == nil || d > 26 {
		return
	}
	extra := ""
	var ch []core.CanvasObject
	switch v := o.(type) {
	case *bellui.Container:
		extra = fmt.Sprintf("%T", v.Layout)
		ch = v.Objects
	case core.Widget:
		if r, ok := cache.PeekRenderer(v); ok {
			ch = r.Objects()
		}
	}
	fmt.Fprintf(os.Stderr, "TREE %s%T %s vis=%v pos=%v size=%v\n", strings.Repeat(" ", d), o, extra, o.Visible(), o.Position(), o.Size())
	if o.Visible() {
		for _, c := range ch {
			dump(c, d+1)
		}
	}
}
