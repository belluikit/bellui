package subtitle

import (
	"bufio"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

func cueTexts(tr *Track) []string {
	var out []string
	for _, c := range tr.Cues {
		out = append(out, c.Text)
	}
	return out
}

// A bad cue, or one with a line over 64 KiB, is skipped and the rest are
// kept. Either one used to end the parse with no error (#1826).
func TestParse_BadCueKeepsTheRest(t *testing.T) {
	long := strings.Repeat("x", maxLineBytes+1)
	srt := "1\n00:00:01,000 --> 00:00:02,000\none\n\n" +
		"2\n00:00:0x,000 --> 00:00:04,000\nbad time\n\n" +
		"3\n00:00:05,000 --> 00:00:06,000\n" + long + "\n\n" +
		"4\n00:00:07,000\nno arrow\n\n" +
		"5\n00:00:09,000 --> 00:00:10,000\nfive\n"
	vtt := "WEBVTT\n\n00:01.000 --> 00:02.000\none\n\n" +
		"00:0x.000 --> 00:04.000\nbad time\n\n" +
		"00:05.000 --> 00:06.000\n" + long + "\n\n" +
		"ident\nno timing here\n\n" +
		"00:09.000 --> 00:10.000\nfive\n"
	for name, parse := range map[string]func() (*Track, error){
		"srt": func() (*Track, error) { return ParseSRT(strings.NewReader(srt)) },
		"vtt": func() (*Track, error) { return ParseWebVTT(strings.NewReader(vtt)) },
	} {
		tr, err := parse()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := strings.Join(cueTexts(tr), "|"); got != "one|five" {
			t.Errorf("%s cues = %q, want one|five", name, got)
		}
		if last := tr.Cues[len(tr.Cues)-1]; last.Start != 9*time.Second || last.End != 10*time.Second {
			t.Errorf("%s last cue = %v..%v, want 9s..10s", name, last.Start, last.End)
		}
	}
	// An SRT cue keeps its own counter; a WebVTT cue is numbered in order.
	tr, _ := ParseSRT(strings.NewReader(srt))
	if got := tr.Cues[1].Index; got != 5 {
		t.Errorf("SRT cue 5's Index = %d, want 5", got)
	}
	tr, _ = ParseWebVTT(strings.NewReader(vtt))
	if got := tr.Cues[1].Index; got != 2 {
		t.Errorf("WebVTT second cue's Index = %d, want 2", got)
	}
}

// A fraction is a decimal fraction of a second, whatever its length: ".5"
// was read as 5 ms and ",5000" as 5 s (#1826).
func TestParseClock_FractionScalesByDigits(t *testing.T) {
	for in, want := range map[string]time.Duration{
		"00:00:01.5":          1500 * time.Millisecond,
		"00:00:01,5000":       1500 * time.Millisecond,
		"00:00:01.05":         1050 * time.Millisecond,
		"00:00:01,500":        1500 * time.Millisecond,
		"00:00:01.000001":     time.Second + time.Microsecond,
		"00:00:01.1234567891": time.Second + 123456789*time.Nanosecond,
		"00:00:01":            time.Second,
		"100:02:03,004":       100*time.Hour + 2*time.Minute + 3*time.Second + 4*time.Millisecond,
	} {
		got, err := parseClock(in)
		if err != nil || got != want {
			t.Errorf("parseClock(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	for _, in := range []string{"", "1:2", "00:00:01.", "00:00:01.5x", "-1:00:00", "00:0x:01", "00::01", "1:2:3:4", "00:00:01.-5", "9999999999:00:00"} {
		if got, err := parseClock(in); err == nil {
			t.Errorf("parseClock(%q) = %v, want an error", in, got)
		}
	}
}

// The end time is the first field after the arrow: SRT files with X1/Y1
// coordinates and WebVTT cues with settings both still parse.
func TestParse_TextAfterTheEndTime(t *testing.T) {
	tr, err := ParseSRT(strings.NewReader("1\n00:00:01,000 --> 00:00:02,500 X1:100 X2:200 Y1:10 Y2:20\nhi\n"))
	if err != nil || tr.Cues[0].End != 2500*time.Millisecond {
		t.Fatalf("SRT with coordinates: %+v, %v", tr, err)
	}
	tr, err = ParseWebVTT(strings.NewReader("WEBVTT\n\n1\n00:01.000 --> 00:02.500 align:start line:0\nhi\n"))
	if err != nil {
		t.Fatal(err)
	}
	if c := tr.Cues[0]; c.End != 2500*time.Millisecond || c.Settings != "align:start line:0" || c.Text != "hi" {
		t.Errorf("WebVTT cue = %+v", c)
	}
}

func TestParse_CRLFAndHeaderLines(t *testing.T) {
	tr, err := ParseSRT(strings.NewReader("1\r\n00:00:01,000 --> 00:00:02,000\r\na\r\nb\r\n\r\n2\r\n00:00:03,000 --> 00:00:04,000\r\nc\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cueTexts(tr), "|"); got != "a\nb|c" {
		t.Errorf("CRLF cues = %q", got)
	}
	tr, err = ParseWebVTT(strings.NewReader("\xEF\xBB\xBFWEBVTT - title\nKind: captions\nLanguage: en\n\nNOTE a\ncomment\n\nNOTE\n00:03.000 --> 00:04.000 commented out\n\nSTYLE\n::cue {}\n\n00:01.000 --> 00:02.000\nx\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cueTexts(tr), "|"); got != "x" {
		t.Errorf("WebVTT cues = %q, want x", got)
	}
	if _, err := ParseWebVTT(strings.NewReader("00:01.000 --> 00:02.000\nx\n\n00:03.000 --> 00:04.000\ny\n")); err == nil {
		t.Error("WebVTT without its header parsed")
	}
}

type failingReader struct{ data string }

var errRead = errors.New("read failed")

func (r *failingReader) Read(p []byte) (int, error) {
	if r.data == "" {
		return 0, errRead
	}
	n := copy(p, r.data)
	r.data = r.data[n:]
	return n, nil
}

// A read error is returned, not taken for the end of the file.
func TestParse_ReadErrorIsReturned(t *testing.T) {
	in := "1\n00:00:01,000 --> 00:00:02,000\none\n\n2\n00:00:03,0"
	if _, err := ParseSRT(&failingReader{data: in}); !errors.Is(err, errRead) {
		t.Errorf("SRT err = %v, want %v", err, errRead)
	}
	if _, err := ParseWebVTT(&failingReader{data: "WEBVTT\n\n" + in}); !errors.Is(err, errRead) {
		t.Errorf("WebVTT err = %v, want %v", err, errRead)
	}
}

func TestReadLine_Limit(t *testing.T) {
	exact := strings.Repeat("a", maxLineBytes)
	over := exact + "b"
	in := exact + "\r\n" + over + "\n" + "tail"
	br := bufio.NewReader(strings.NewReader(in))
	for i, want := range []struct {
		line    string
		tooLong bool
	}{{exact, false}, {"", true}, {"tail", false}} {
		line, tooLong, err := readLine(br)
		if err != nil || line != want.line || tooLong != want.tooLong {
			t.Fatalf("line %d: len %d, tooLong %v, err %v; want len %d, tooLong %v", i, len(line), tooLong, err, len(want.line), want.tooLong)
		}
	}
	if _, _, err := readLine(br); !errors.Is(err, io.EOF) {
		t.Errorf("after the last line err = %v, want EOF", err)
	}
	// An over-long last line without a newline is still reported, once.
	br = bufio.NewReader(strings.NewReader(over))
	if _, tooLong, err := readLine(br); err != nil || !tooLong {
		t.Errorf("over-long last line: tooLong %v, err %v", tooLong, err)
	}
	if _, _, err := readLine(br); !errors.Is(err, io.EOF) {
		t.Errorf("after it err = %v, want EOF", err)
	}
}
