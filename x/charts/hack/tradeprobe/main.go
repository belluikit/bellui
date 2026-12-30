// Command tradeprobe is a small trading screen under load: six live candlestick
// charts beside a 500-row price table, fed with made-up prices. It shows what a
// busy screen costs, which no unit test does (#2127, #2234).
//
//	go run .                          # just the screen, until it is closed
//	go run . -measure                 # 5 s of frame rate, CPU and waiting times
//	go run . -hold 6                  # the heap every 15 s, 6 times, then stopped
//	go run . -scope charts -rate 10000 -hold 2
//	go run -tags notable . -measure   # built without x/tables
//
// x/tables is still on v1, whose widgets can't go in a v2 window, so for now it
// builds only with -tags notable (#2127).
//
// Keep the window in view: a covered window may stop drawing. Run one -measure at
// a time, as another would share its CPU. -hold runs can share the machine.
//
// Memory of the whole process says little while a window draws on macOS, where
// the graphics driver takes hundreds of MB (#2222). Compare the heap.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"math/rand"
	"os"
	"runtime"
	"runtime/pprof"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/chart"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

const (
	symbolCount = 500
	chartCount  = 6
	candleCount = 120
)

var (
	scope   = flag.String("scope", "all", "what the prices update: all, charts or table")
	rate    = flag.Int("rate", 1000, "price updates a second")
	each    = flag.Bool("each", false, "redraw for each update, instead of at most every 16 ms")
	measure = flag.Bool("measure", false, "measure speed for 5 s, print one RESULT line and quit")
	hold    = flag.Int("hold", 0, "print the heap every 15 s this many times, stop the prices, print it again and quit")
	shot    = flag.String("shot", "", "with -measure, save a picture of the window to this PNG")
	profile = flag.String("cpuprofile", "", "with -measure, write a CPU profile to this file")
)

// quote is one row of the table.
type quote struct {
	symbol                  string
	bid, ask, last, percent float64
	volume                  int
	at                      time.Time
}

// tick is one price change.
type tick struct {
	symbol int
	price  float64
}

// The model and the widgets belong to the main goroutine once the app runs.
var (
	quotes   [symbolCount]*quote
	candles  [chartCount][]series.CandlestickData
	averages [chartCount][]float64
	charts   [chartCount]*chart.Chart
	marker   *canvas.Raster

	started       = time.Now()
	frames        atomic.Int64
	sent, applied atomic.Int64
)

func main() {
	flag.Parse()
	if *scope != "all" && *scope != "charts" && *scope != "table" {
		fail("unknown -scope %q", *scope)
	}
	random := rand.New(rand.NewSource(1))
	fillModel(random)
	prices := lastPrices()

	a := app.NewWithID("io.bellui.tradeprobe")
	w := a.NewWindow("tradeprobe")
	// A raster is asked for its picture on each frame that redraws it, so this
	// one counts the frames.
	marker = canvas.NewRaster(func(int, int) image.Image {
		frames.Add(1)
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	})
	cells := make([]core.CanvasObject, chartCount)
	for i := range charts {
		charts[i] = chart.New(chartOption(i))
		cells[i] = charts[i]
	}
	split := container.NewHSplit(newTable(), container.NewGridWithColumns(3, cells...))
	split.SetOffset(.36)
	w.SetContent(container.NewBorder(marker, nil, nil, nil, split))
	w.Resize(geo.NewSize(1600, 960))
	if d, ok := w.(desktop.Window); ok && (*measure || *hold > 0) {
		d.RequestAlwaysOnTop()
	}

	go func() {
		time.Sleep(2500 * time.Millisecond) // the first frames
		stop := make(chan struct{})
		go feed(random, prices, stop)
		switch {
		case *hold > 0:
			holdRun(stop)
		case *measure:
			measureRun(w, stop)
		}
	}()
	bellui.ShowAndRun(w)
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "FAIL "+format+"\n", args...)
	os.Exit(1)
}

func fillModel(random *rand.Rand) {
	for i := range quotes {
		quotes[i] = &quote{symbol: fmt.Sprintf("SYM%03d", i), last: 100, bid: 99.99, ask: 100.01, at: time.Now()}
	}
	for i := range candles {
		price := 100.0
		for range candleCount {
			open := price
			price += random.NormFloat64()
			candles[i] = append(candles[i], series.CandlestickData{
				Open: open, Close: price,
				High: max(open, price) + .4, Low: min(open, price) - .4,
			})
		}
		for j := range candles[i] {
			averages[i] = append(averages[i], average(i, j+1))
		}
	}
}

func lastPrices() []float64 {
	prices := make([]float64, symbolCount)
	for i := range prices {
		prices[i] = 100
		if i < chartCount {
			prices[i] = candles[i][candleCount-1].Close
		}
	}
	return prices
}

// average is the mean close of the 20 candles of chart i before end.
func average(i, end int) float64 {
	last := candles[i][max(0, end-20):end]
	sum := 0.0
	for _, c := range last {
		sum += c.Close
	}
	return sum / float64(len(last))
}

func chartOption(i int) chart.Option {
	return chart.Option{
		Title: &chart.Title{Text: quotes[i].symbol},
		Grid:  &chart.Grid{Left: 50, Right: 12, Top: 36, Bottom: 28},
		XAxis: []axis.Config{{Type: axis.TypeValue, SplitCount: 6}},
		YAxis: []axis.Config{{Type: axis.TypeValue, SplitCount: 5}},
		Series: []series.Series{
			&series.CandlestickSeries{SeriesName: "Price", Data: slices.Clone(candles[i])},
			&series.LineSeries{
				SeriesName: "MA20", Data: slices.Clone(averages[i]),
				LineStyle: series.LineStyle{Color: color.NRGBA{R: 255, G: 170, A: 255}},
			},
		},
	}
}

// apply puts a price in the model. For a charted symbol it changes the last
// candle, as a live price does.
func apply(t tick) {
	q := quotes[t.symbol]
	q.last, q.bid, q.ask, q.at = t.price, t.price-.01, t.price+.01, time.Now()
	q.volume++
	q.percent = (t.price/100 - 1) * 100
	if t.symbol < chartCount {
		c := &candles[t.symbol][candleCount-1]
		c.Close, c.High, c.Low = t.price, max(c.High, t.price), min(c.Low, t.price)
		averages[t.symbol][candleCount-1] = average(t.symbol, candleCount)
	}
	applied.Add(1)
}

// draw shows the prices of ticks already applied. There is no call yet that
// changes one candle, so a chart gets its whole option again (#2235).
func draw(ticks []tick) {
	var changed [chartCount]bool
	for _, t := range ticks {
		if t.symbol < chartCount {
			changed[t.symbol] = true
		}
	}
	if *scope != "table" {
		for i, c := range changed {
			if c {
				charts[i].SetOption(chartOption(i))
			}
		}
	}
	if *scope != "charts" {
		refreshTable()
	}
	marker.Refresh()
}

// feed makes the prices until stop is closed. A fifth of them go to the charted
// symbols, the rest to any.
func feed(random *rand.Rand, prices []float64, stop <-chan struct{}) {
	var lock sync.Mutex
	var waiting []tick
	if !*each {
		go func() {
			for {
				select {
				case <-stop:
					return
				case <-time.After(16 * time.Millisecond):
				}
				lock.Lock()
				ticks := waiting
				waiting = nil
				lock.Unlock()
				if len(ticks) == 0 {
					continue
				}
				bellui.DoAndWait(func() {
					for _, t := range ticks {
						apply(t)
					}
					draw(ticks)
				})
			}
		}()
	}
	begin := time.Now()
	for {
		select {
		case <-stop:
			return
		case <-time.After(time.Millisecond):
		}
		for want := int64(time.Since(begin).Seconds() * float64(*rate)); sent.Load() < want; sent.Add(1) {
			symbol := random.Intn(symbolCount)
			if random.Intn(5) == 0 {
				symbol = random.Intn(chartCount)
			}
			prices[symbol] += random.NormFloat64() * .05
			t := tick{symbol, prices[symbol]}
			if *each {
				bellui.Do(func() {
					apply(t)
					draw([]tick{t})
				})
				continue
			}
			lock.Lock()
			waiting = append(waiting, t)
			lock.Unlock()
		}
	}
}

// holdRun shows whether memory grows. A minute is not enough to tell a leak from
// a cache that lets go after a minute: use -hold 6 for that.
func holdRun(stop chan struct{}) {
	last := frames.Load()
	report := func(state string) {
		runtime.GC()
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		fmt.Printf("HOLD %s %s rate=%d t=%s heap=%.0fMB objects=%dk frames=%d applied=%d\n",
			*scope, state, *rate, time.Since(started).Round(time.Second),
			float64(m.HeapAlloc)/1e6, m.HeapObjects/1000, frames.Load(), applied.Load())
	}
	for range *hold {
		time.Sleep(15 * time.Second)
		report("running")
		now := frames.Load()
		if now == last {
			fail("no frame in 15 s: is the window covered?")
		}
		last = now
	}
	close(stop)
	time.Sleep(3 * time.Second)
	report("stopped")
	os.Exit(0)
}

// measureRun prints how the screen keeps up. wait is how long the main goroutine
// takes to get to new work, which is what a click would feel.
func measureRun(w bellui.Window, stop chan struct{}) {
	time.Sleep(1500 * time.Millisecond)
	if *profile != "" {
		f, err := os.Create(*profile)
		if err != nil {
			fail("%v", err)
		}
		defer f.Close()
		if err := pprof.StartCPUProfile(f); err != nil {
			fail("%v", err)
		}
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	cpu, painted, done, begin := cpuTime(), frames.Load(), applied.Load(), time.Now()
	var waits []float64
	for time.Since(begin) < 5*time.Second {
		asked := time.Now()
		bellui.DoAndWait(func() {})
		waits = append(waits, time.Since(asked).Seconds()*1000)
		time.Sleep(20 * time.Millisecond)
	}
	seconds := time.Since(begin).Seconds()
	cpu, painted, done = cpuTime()-cpu, frames.Load()-painted, applied.Load()-done
	runtime.ReadMemStats(&after)
	if *profile != "" {
		pprof.StopCPUProfile()
	}
	behind := sent.Load() - applied.Load()
	close(stop)
	if painted == 0 {
		fail("no frame in 5 s: is the window covered?")
	}
	if *shot != "" {
		if err := savePicture(w); err != nil {
			fail("%v", err)
		}
	}
	slices.Sort(waits)
	fmt.Printf("RESULT %s rate=%d each=%t fps=%.0f applied/s=%.0f behind=%d cpu=%.0f%% cpu_ms_frame=%.1f wait_p50=%.1f wait_p99=%.1f wait_max=%.1f alloc=%.0fMB/s\n",
		*scope, *rate, *each, float64(painted)/seconds, float64(done)/seconds, behind,
		cpu.Seconds()/seconds*100, cpu.Seconds()*1000/float64(painted),
		waits[len(waits)/2], waits[int(math.Ceil(float64(len(waits))*.99))-1], waits[len(waits)-1],
		float64(after.TotalAlloc-before.TotalAlloc)/seconds/1e6)
	os.Exit(0)
}

func savePicture(w bellui.Window) error {
	var img image.Image
	bellui.DoAndWait(func() { img = w.Canvas().Capture() })
	if img == nil {
		return fmt.Errorf("the window gave no picture")
	}
	f, err := os.Create(*shot)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
