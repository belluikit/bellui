package subtitle

import (
	"fmt"
	"io"
	"strings"
	"time"
)

// ParseWebVTT parses a WebVTT subtitle file from a reader.
//
// WebVTT format:
//
//	WEBVTT
//
//	00:01:23.456 --> 00:01:25.789 position:50% align:center
//	First line of text
//	Second line of text
//
//	NOTE This is a comment
//
// A cue that does not parse is skipped, and so is one holding a line over
// 64 KiB; the cues around it are kept. An error is returned when reading r
// fails, when the header is missing, or when no cue parses.
func ParseWebVTT(r io.Reader) (*Track, error) {
	blocks, err := readBlocks(r)
	if err != nil {
		return nil, fmt.Errorf("vtt: %w", err)
	}
	if len(blocks) == 0 || blocks[0].tooLong {
		return nil, fmt.Errorf("vtt: empty file")
	}
	// The header block: "WEBVTT" (after an optional BOM), then optional
	// header lines.
	first := strings.TrimPrefix(strings.TrimSpace(blocks[0].lines[0]), "\xEF\xBB\xBF")
	if !strings.HasPrefix(first, "WEBVTT") {
		return nil, fmt.Errorf("vtt: missing WEBVTT header")
	}

	track := &Track{}
	for _, b := range blocks[1:] {
		if cue, ok := parseVTTBlock(b, len(track.Cues)+1); ok {
			track.Cues = append(track.Cues, cue)
		}
	}
	if len(track.Cues) == 0 {
		return nil, fmt.Errorf("vtt: no cues found")
	}
	return track, nil
}

// parseVTTBlock parses one cue: an optional identifier line, the timing
// line and the text. NOTE, STYLE and REGION blocks are not cues.
func parseVTTBlock(b block, index int) (Cue, bool) {
	if b.tooLong {
		return Cue{}, false
	}
	first := strings.TrimSpace(b.lines[0])
	for _, kw := range []string{"NOTE", "STYLE", "REGION"} {
		if strings.HasPrefix(first, kw) {
			return Cue{}, false
		}
	}
	ts := 0
	if !strings.Contains(first, "-->") {
		ts = 1 // a cue identifier, then the timing line
		if len(b.lines) < 2 || !strings.Contains(b.lines[1], "-->") {
			return Cue{}, false
		}
	}
	start, end, settings, err := parseTimestamps(strings.TrimSpace(b.lines[ts]), parseVTTTime)
	if err != nil {
		return Cue{}, false
	}
	return Cue{
		Index:    index,
		Start:    start,
		End:      end,
		Settings: settings,
		Text:     stripVTTFormatting(strings.Join(b.lines[ts+1:], "\n")),
	}, true
}

// parseVTTTime parses "00:01:23.456" or "01:23.456" (hours optional in WebVTT).
func parseVTTTime(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)

	parts := strings.Split(s, ":")
	switch len(parts) {
	case 3:
		// HH:MM:SS.mmm
		return parseSRTTime(s)
	case 2:
		// MM:SS.mmm (no hours)
		return parseSRTTime("00:" + s)
	default:
		return 0, fmt.Errorf("vtt: invalid time: %q", s)
	}
}

// stripVTTFormatting removes WebVTT tags (<b>, <i>, <c.classname>, <v Speaker>, etc).
func stripVTTFormatting(s string) string {
	return stripSRTFormatting(s)
}
