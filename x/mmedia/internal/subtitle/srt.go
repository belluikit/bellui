package subtitle

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// ParseSRT parses an SRT subtitle file from a reader.
//
// SRT format:
//
//	1
//	00:01:23,456 --> 00:01:25,789
//	First line of text
//	Second line of text
//
//	2
//	...
//
// A cue that does not parse is skipped, and so is one holding a line over
// 64 KiB; the cues around it are kept. An error is returned when reading r
// fails or when no cue parses.
func ParseSRT(r io.Reader) (*Track, error) {
	blocks, err := readBlocks(r)
	if err != nil {
		return nil, fmt.Errorf("srt: %w", err)
	}
	track := &Track{}
	for _, b := range blocks {
		if cue, ok := parseSRTBlock(b, len(track.Cues)+1); ok {
			track.Cues = append(track.Cues, cue)
		}
	}
	if len(track.Cues) == 0 {
		return nil, fmt.Errorf("srt: no cues found")
	}
	return track, nil
}

// parseSRTBlock parses one cue: its counter, its timestamp line and its
// text. A block without a counter line still parses, numbered next.
func parseSRTBlock(b block, next int) (Cue, bool) {
	if b.tooLong {
		return Cue{}, false
	}
	ts := -1
	for i, line := range b.lines {
		if strings.Contains(line, "-->") {
			ts = i
			break
		}
	}
	if ts < 0 {
		return Cue{}, false
	}
	cue := Cue{Index: next}
	if ts > 0 {
		if idx, err := strconv.Atoi(strings.TrimSpace(b.lines[ts-1])); err == nil {
			cue.Index = idx
		}
	}
	start, end, _, err := parseTimestamps(strings.TrimSpace(b.lines[ts]), parseSRTTime)
	if err != nil {
		return Cue{}, false
	}
	cue.Start, cue.End = start, end
	cue.Text = stripSRTFormatting(strings.Join(b.lines[ts+1:], "\n"))
	return cue, true
}

// parseSRTTime parses "00:01:23,456" or "00:01:23.456".
func parseSRTTime(s string) (time.Duration, error) {
	d, err := parseClock(s)
	if err != nil {
		return 0, fmt.Errorf("srt: %w", err)
	}
	return d, nil
}

// stripSRTFormatting removes HTML-like tags from SRT text.
// Common tags: <b>, <i>, <u>, <font color="...">.
func stripSRTFormatting(s string) string {
	var result strings.Builder
	inTag := false
	for _, ch := range s {
		if ch == '<' {
			inTag = true
			continue
		}
		if ch == '>' {
			inTag = false
			continue
		}
		if !inTag {
			result.WriteRune(ch)
		}
	}
	return result.String()
}
