package async_test

import (
	"image/color"
	"runtime"
	"sync"
	"testing"
	"weak"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/async"
)

func TestQueue(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		q := async.NewCanvasObjectQueue()
		if q.Out() != nil {
			t.Fatalf("dequeue empty queue returns non-nil")
		}
	})

	t.Run("length", func(t *testing.T) {
		q := async.NewCanvasObjectQueue()
		if q.Len() != 0 {
			t.Fatalf("empty queue has non-zero length")
		}

		obj := canvas.NewRectangle(color.Black)

		q.In(obj)
		if q.Len() != 1 {
			t.Fatalf("count of enqueue wrong, want %d, got %d.", 1, q.Len())
		}

		q.Out()
		if q.Len() != 0 {
			t.Fatalf("count of dequeue wrong, want %d, got %d", 0, q.Len())
		}
	})

	t.Run("in-out", func(t *testing.T) {
		q := async.NewCanvasObjectQueue()

		want := []core.CanvasObject{
			canvas.NewRectangle(color.Black),
			canvas.NewRectangle(color.Black),
			canvas.NewRectangle(color.Black),
		}

		for i := 0; i < len(want); i++ {
			q.In(want[i])
		}

		var x []core.CanvasObject
		for {
			e := q.Out()
			if e == nil {
				break
			}
			x = append(x, e)
		}

		for i := 0; i < len(want); i++ {
			if x[i] != want[i] {
				t.Fatalf("input does not match output, want %+v, got %+v", want[i], x[i])
			}
		}
	})

	// #1075: a value Out returned is not held by the queue, though nothing is
	// queued after it. The head used to keep the last, and an idle app
	// refreshes nothing more.
	t.Run("lets go of what it returned", func(t *testing.T) {
		q := async.NewCanvasObjectQueue()
		a, b := canvas.NewRectangle(color.Black), canvas.NewRectangle(color.White)
		q.In(a)
		q.In(b)
		q.Out()
		q.Out()

		wa, wb := weak.Make(a), weak.Make(b)
		a, b = nil, nil
		runtime.GC()
		runtime.GC()
		if wa.Value() != nil || wb.Value() != nil {
			t.Fatalf("a returned value is still held: first %v, last %v", wa.Value() != nil, wb.Value() != nil)
		}
		runtime.KeepAlive(q)
	})
}

// #1814: In may be called from any number of goroutines while one calls Out.
// Out hands the node it unlinks to a shared pool, and concurrent Ins could
// still hold it as the tail: a node reused under a producer broke the list,
// and the paint loop crashed on a nil next.
func TestQueue_manyProducers(t *testing.T) {
	const producers, each = 8, 2000
	q := async.NewCanvasObjectQueue()
	objs := make([]core.CanvasObject, producers*each)
	for i := range objs {
		objs[i] = canvas.NewRectangle(color.Black)
	}

	var wg sync.WaitGroup
	for p := 0; p < producers; p++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			for i := 0; i < each; i++ {
				q.In(objs[p*each+i])
			}
		}(p)
	}
	produced := make(chan struct{})
	go func() { wg.Wait(); close(produced) }()

	seen := make(map[core.CanvasObject]int, len(objs))
	maxLen := uint64(0)
	for done := false; ; {
		if l := q.Len(); l > maxLen {
			maxLen = l
		}
		if o := q.Out(); o != nil {
			seen[o]++
			continue
		}
		if done {
			break
		}
		select {
		case <-produced:
			done = true // one more pass takes what the last In linked
		default:
			runtime.Gosched() // wasm does not preempt: let the producers run
		}
	}

	if len(seen) != len(objs) {
		t.Fatalf("took %d distinct objects out, put %d in", len(seen), len(objs))
	}
	for o, n := range seen {
		if n != 1 {
			t.Fatalf("object %p came out %d times", o, n)
		}
	}
	// Len counts a value before it can be taken, so it never goes below zero
	// (it wrapped to MaxUint64) and never counts more than was put in.
	if maxLen > uint64(len(objs)) {
		t.Fatalf("Len reached %d with %d put in", maxLen, len(objs))
	}
	if q.Len() != 0 {
		t.Fatalf("Len is %d with the queue empty", q.Len())
	}
}
