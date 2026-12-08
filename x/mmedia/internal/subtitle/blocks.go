package subtitle

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

// maxLineBytes is the longest line a subtitle file may have. A longer line
// spoils only the block holding it: the parsers skip that block and go on.
const maxLineBytes = 64 << 10

// block is a run of non-blank lines. Both SRT and WebVTT separate cues with
// blank lines, so each block parses on its own and a bad one never costs the
// cues after it (#1826).
type block struct {
	lines []string
	// tooLong is set when a line was over maxLineBytes; it is not in lines.
	tooLong bool
}

// readBlocks splits r into blocks. It returns a read error, never io.EOF;
// a line longer than maxLineBytes marks its block instead of ending the
// read, as bufio.Scanner did.
func readBlocks(r io.Reader) ([]block, error) {
	br := bufio.NewReader(r)
	var blocks []block
	var cur block
	flush := func() {
		if len(cur.lines) > 0 || cur.tooLong {
			blocks = append(blocks, cur)
		}
		cur = block{}
	}
	for {
		line, tooLong, err := readLine(br)
		if err != nil {
			flush()
			if errors.Is(err, io.EOF) {
				return blocks, nil
			}
			return blocks, err
		}
		switch {
		case tooLong:
			cur.tooLong = true
		case strings.TrimSpace(line) == "":
			flush()
		default:
			cur.lines = append(cur.lines, line)
		}
	}
}

// readLine reads one line without its line ending (\n or \r\n). A line over
// maxLineBytes is read to its end and reported as tooLong, with no text.
// err is io.EOF only when there is no line left.
func readLine(br *bufio.Reader) (line string, tooLong bool, err error) {
	var buf []byte
	read := false
	for {
		chunk, err := br.ReadSlice('\n')
		read = read || len(chunk) > 0
		if !tooLong {
			if len(buf)+len(chunk) > maxLineBytes+2 { // +2: the line ending
				tooLong, buf = true, nil
			} else {
				buf = append(buf, chunk...)
			}
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if err != nil && (!errors.Is(err, io.EOF) || !read) {
			return "", false, err
		}
		break
	}
	if tooLong {
		return "", true, nil
	}
	s := strings.TrimSuffix(string(buf), "\n")
	s = strings.TrimSuffix(s, "\r")
	if len(s) > maxLineBytes {
		return "", true, nil
	}
	return s, false, nil
}

// parseTimestamps parses "start --> end [settings]". The end time is the
// first field after the arrow; the rest are the settings (WebVTT cue
// settings, or the X1/Y1 coordinates some SRT files carry).
func parseTimestamps(line string, parseTime func(string) (time.Duration, error)) (start, end time.Duration, settings string, err error) {
	left, right, ok := strings.Cut(line, "-->")
	if !ok {
		return 0, 0, "", fmt.Errorf("invalid timestamp line: %q", line)
	}
	fields := strings.Fields(right)
	if len(fields) == 0 {
		return 0, 0, "", fmt.Errorf("missing end time: %q", line)
	}
	if start, err = parseTime(strings.TrimSpace(left)); err != nil {
		return 0, 0, "", err
	}
	if end, err = parseTime(fields[0]); err != nil {
		return 0, 0, "", err
	}
	return start, end, strings.Join(fields[1:], " "), nil
}

// parseClock parses "H:MM:SS", with an optional fraction after a period or
// comma. Each field is one or more digits; the fraction is a decimal
// fraction of a second whatever its length, so ".5" is 500 ms and ",5000"
// is too. Digits past nanoseconds are dropped.
func parseClock(s string) (time.Duration, error) {
	clock, frac, hasFrac := strings.Cut(strings.Replace(s, ",", ".", 1), ".")
	parts := strings.Split(clock, ":")
	if len(parts) != 3 {
		return 0, fmt.Errorf("invalid time: %q", s)
	}
	var fields [3]int64
	for i, p := range parts {
		n, ok := digits(p)
		if !ok {
			return 0, fmt.Errorf("invalid time: %q", s)
		}
		fields[i] = n
	}
	var nanos int64
	if hasFrac {
		if len(frac) > 9 {
			frac = frac[:9]
		}
		n, ok := digits(frac)
		if !ok {
			return 0, fmt.Errorf("invalid time: %q", s)
		}
		for i := len(frac); i < 9; i++ {
			n *= 10
		}
		nanos = n
	}
	return time.Duration(fields[0])*time.Hour +
		time.Duration(fields[1])*time.Minute +
		time.Duration(fields[2])*time.Second +
		time.Duration(nanos), nil
}

// digits parses a non-empty run of ASCII digits, refusing anything that
// would overflow a clock field.
func digits(s string) (int64, bool) {
	if s == "" || len(s) > 9 {
		return 0, false
	}
	var n int64
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int64(c-'0')
	}
	return n, true
}
