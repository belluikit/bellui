// Command videoseekprobe is the live check for #1691's video half: on a server
// that ignores Range, a seek in a video lands where the same seek in the local
// file does, with the phone's own decoders.
//
// It serves its files itself, on loopback, and needs no network. Make them
// first (media/make.sh, with FFmpeg), then
//
//	bellui package -os android/arm64 -app-id io.bellui.videoseekprobe
//	adb install -r videoseekprobe.apk
//	adb logcat -s Bellui:I | grep videoseekprobe
//
// PASS: every seek's first picture is at the local one's time and its audio on
// the same sample (1 ms in an MKV). A picture up to a few frames off is
// counted apart, as NEAR: which picture is first depends on how far the video
// decoder runs behind the audio. The app ends itself.
package main

import (
	"embed"
	"encoding/binary"
	"fmt"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/bellui/x/mmedia/v2/internal/source"
)

//go:embed media
var media embed.FS

var files = []struct {
	name   string
	maxLag int // samples
}{{"v.mp4", 1}, {"frag.mp4", 1}, {"v.mkv", 48}, {"v.webm", 48}}

// Forward, a little on, and back.
var targets = []time.Duration{
	12300 * time.Millisecond, 13100 * time.Millisecond, 31700 * time.Millisecond,
	8400 * time.Millisecond, 0, 20 * time.Second, 21500 * time.Millisecond, 2 * time.Second, 0,
}

func serve() (string, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	go func() {
		_ = http.Serve(l, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			data, err := media.ReadFile("media" + r.URL.Path)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Length", strconv.Itoa(len(data)))
			_, _ = w.Write(data)
		}))
	}()
	return "http://" + l.Addr().String() + "/", nil
}

// landed decodes on to the first picture and a tenth of a second of audio.
func landed(src *source.FFmpegSource) (at time.Duration, pcm []float64) {
	at = -1
	src.SetVideoCallback(func(f source.VideoFrame) {
		if at < 0 {
			at = f.PTS
		}
	})
	src.SetAudioCallback(func(d []byte) {
		for f := 0; f+4 <= len(d); f += 4 {
			pcm = append(pcm, float64(int16(binary.LittleEndian.Uint16(d[f:]))))
		}
	})
	for (at < 0 || len(pcm) < 4800) && !src.HasEnded() {
		src.Decode(0)
	}
	return at, pcm
}

// lag is how many samples a is behind b, within 1000, and how alike they are.
func lag(a, b []float64) (int, float64) {
	if len(a) < 4800 || len(b) < 4800 {
		return 9999, 0
	}
	best, bestAt := math.Inf(-1), 0
	for l := -1000; l <= 1000; l++ {
		var s, ea, eb float64
		for i := 1000; i < 3800; i++ {
			s += a[i] * b[i+l]
			ea += a[i] * a[i]
			eb += b[i+l] * b[i+l]
		}
		if c := s / (math.Sqrt(ea*eb) + 1); c > best {
			best, bestAt = c, l
		}
	}
	return bestAt, best
}

func open(url string, opts ...source.URLOption) (*source.FFmpegSource, error) {
	s, err := source.NewFFmpegSourceURL(url, opts...)
	if err != nil {
		return nil, err
	}
	_ = s.SetAudioChannels(2)
	_ = s.SetAudioSampleRate(48000)
	landed(s)
	return s, nil
}

func run(base, file string, maxLag int, goReader bool) string {
	data, err := media.ReadFile("media/" + file)
	if err != nil {
		return "FAIL " + err.Error()
	}
	path := filepath.Join(os.TempDir(), file)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return "FAIL " + err.Error()
	}
	defer os.Remove(path)
	var opts []source.URLOption
	if goReader {
		opts = append(opts, source.WithBuffer(source.Buffer{}))
	}
	src, err := open(base+file, opts...)
	if err != nil {
		return "FAIL open: " + err.Error()
	}
	defer src.Close()
	loc, err := open(path)
	if err != nil {
		return "FAIL open local: " + err.Error()
	}
	defer loc.Close()

	same, near := 0, 0
	var worst, total time.Duration
	for _, t := range targets {
		start := time.Now()
		src.Seek(t)
		d := time.Since(start)
		total += d
		worst = max(worst, d)
		at, pcm := landed(src)
		loc.Seek(t)
		lat, lpcm := landed(loc)
		l, c := lag(pcm, lpcm)
		log.Printf("videoseekprobe   %s go=%v seek %v: %v, picture %v (local %v), audio lag %d (%.2f), err %v",
			file, goReader, t, d.Round(time.Millisecond), at, lat, l, c, src.Err())
		switch {
		case src.Err() != nil || l < -maxLag || l > maxLag || c < 0.6:
		case at == lat:
			same++
		case (at - lat).Abs() < 500*time.Millisecond:
			near++
		}
	}
	verdict := "PASS"
	if same+near != len(targets) {
		verdict = "FAIL"
	}
	return fmt.Sprintf("%s %d same, %d near of %d; mean %v worst %v", verdict, same, near, len(targets),
		(total / time.Duration(len(targets))).Round(time.Millisecond), worst.Round(time.Millisecond))
}

func main() {
	a := app.New()
	w := a.NewWindow("videoseekprobe")
	status := widget.NewLabel("videoseekprobe: running")
	w.SetContent(status)
	go func() {
		time.Sleep(time.Second)
		base, err := serve()
		if err != nil {
			log.Print("videoseekprobe FAIL ", err)
			return
		}
		for _, f := range files {
			for _, g := range []bool{false, true} {
				msg := fmt.Sprintf("videoseekprobe %s go=%v %s", f.name, g, run(base, f.name, f.maxLag, g))
				log.Print(msg)
				bellui.Do(func() { status.SetText(msg) })
			}
		}
		log.Print("videoseekprobe done")
		time.Sleep(time.Second)
		bellui.Do(a.Quit)
	}()
	bellui.ShowAndRun(w)
}
