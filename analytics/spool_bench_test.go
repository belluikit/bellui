package analytics

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/belluikit/bellui/v2/test"
)

// benchQueue is n events shaped like a screen-view track call.
func benchQueue(n int) []Event {
	q := make([]Event, n)
	for i := range q {
		q[i] = Event{
			Kind: KindTrack, Name: "screen_view", SessionID: "lq3k2-abc123", Timestamp: time.Now(),
			Props: map[string]any{"screen": "settings", "index": i, "dark": true},
		}
	}
	return q
}

// BenchmarkSpoolMarshal compares encoding a whole spool as PXF (#523) with the
// JSON it replaced. Track no longer pays this per call: it encodes only the new
// event and joins cached pieces (#657); BenchmarkTrack measures that.
func BenchmarkSpoolMarshal(b *testing.B) {
	for _, n := range []int{DefaultBatchSize, DefaultMaxSpool} {
		q := benchQueue(n)
		b.Run(fmt.Sprintf("pxf/%d", n), func(b *testing.B) {
			for b.Loop() {
				if _, err := marshalSpool(q); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(fmt.Sprintf("json/%d", n), func(b *testing.B) {
			for b.Loop() {
				if _, err := json.Marshal(q); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkTrack is what Track costs its caller (the UI goroutine, under
// autocapture) with the queue already at n events: append, evict one, and save
// the spool, to an in-memory store so the encoding is what is measured (#657).
func BenchmarkTrack(b *testing.B) {
	for _, n := range []int{DefaultBatchSize, DefaultMaxSpool} {
		b.Run(fmt.Sprintf("queue=%d", n), func(b *testing.B) {
			tr := New(newFakeSink(), WithStore(&memStore{}), WithBatchSize(1<<30), WithMaxSpool(n)).(*tracker)
			defer tr.Close()
			tr.SetEnabled(true)
			for _, e := range benchQueue(n) {
				tr.Track(e.Name, e.Props)
			}
			props := map[string]any{"screen": "settings", "index": 7, "dark": true}
			b.ResetTimer()
			for b.Loop() {
				tr.Track("screen_view", props)
			}
		})
	}
}

// BenchmarkTrackFile is BenchmarkTrack with the spool in app storage, one Track
// per millisecond as an app's are spread out: worst-ns is the slowest call's
// wait, which the write must not be part of (#681).
func BenchmarkTrackFile(b *testing.B) {
	for _, n := range []int{DefaultBatchSize, DefaultMaxSpool} {
		b.Run(fmt.Sprintf("queue=%d", n), func(b *testing.B) {
			store := NewBelluiStore(test.NewTempApp(b))
			tr := New(newFakeSink(), WithStore(store), WithBatchSize(1<<30), WithMaxSpool(n)).(*tracker)
			defer func() { tr.Close(); _ = store.Clear() }()
			tr.SetEnabled(true)
			for _, e := range benchQueue(n) {
				tr.Track(e.Name, e.Props)
			}
			props := map[string]any{"screen": "settings", "index": 7, "dark": true}
			var took []time.Duration
			b.ResetTimer()
			for b.Loop() {
				b.StopTimer()
				time.Sleep(time.Millisecond)
				b.StartTimer()
				start := time.Now()
				tr.Track("screen_view", props)
				took = append(took, time.Since(start))
			}
			slices.Sort(took)
			b.ReportMetric(float64(took[len(took)/2]), "p50-ns")
			b.ReportMetric(float64(took[len(took)*99/100]), "p99-ns")
			b.ReportMetric(float64(took[len(took)-1]), "worst-ns")
		})
	}
}
