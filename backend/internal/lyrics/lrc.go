package lyrics

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// RawLine is a parsed lyric line before transliteration.
type RawLine struct {
	TimestampMs int64
	Text        string
}

var (
	// [mm:ss], [mm:ss.x], [mm:ss.xx], [mm:ss.xxx] (":" accepted as fraction separator too)
	timeTagRe = regexp.MustCompile(`^\[(\d{1,3}):(\d{1,2})(?:[.:](\d{1,3}))?\]`)
	// [ar:...], [ti:...], [offset:+500], ...
	metaTagRe = regexp.MustCompile(`^\[([A-Za-z#]+):([^\]]*)\]\s*$`)
	// Enhanced/word-level timestamps inside the text: <mm:ss.xx>
	wordTagRe = regexp.MustCompile(`<\d{1,3}:\d{1,2}(?:[.:]\d{1,3})?>`)
)

// ParseLRC parses synced LRC lyrics. Lines with several time tags produce one
// entry per tag, metadata tags are ignored except [offset:±ms] (a positive
// offset makes lyrics appear earlier, as in the LRC format), empty-text lines
// are kept, and the result is sorted by timestamp.
func ParseLRC(text string) []RawLine {
	var out []RawLine
	var offset int64
	for _, raw := range splitLines(text) {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if m := metaTagRe.FindStringSubmatch(line); m != nil && !timeTagRe.MatchString(line) {
			if strings.EqualFold(m[1], "offset") {
				if v, err := strconv.ParseInt(strings.TrimSpace(m[2]), 10, 64); err == nil {
					offset = v
				}
			}
			continue
		}
		var stamps []int64
		rest := line
		for {
			m := timeTagRe.FindStringSubmatch(rest)
			if m == nil {
				break
			}
			stamps = append(stamps, tagToMs(m[1], m[2], m[3]))
			rest = rest[len(m[0]):]
		}
		if len(stamps) == 0 {
			continue // not a lyric line
		}
		txt := strings.TrimSpace(wordTagRe.ReplaceAllString(rest, ""))
		for _, ts := range stamps {
			out = append(out, RawLine{TimestampMs: ts, Text: txt})
		}
	}
	for i := range out {
		out[i].TimestampMs -= offset
		if out[i].TimestampMs < 0 {
			out[i].TimestampMs = 0
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].TimestampMs < out[j].TimestampMs })
	return out
}

// ParsePlain splits unsynced lyrics into lines, keeping blank lines between
// stanzas but trimming leading/trailing blank lines.
func ParsePlain(text string) []string {
	lines := splitLines(text)
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	for len(lines) > 0 && lines[0] == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func splitLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return strings.Split(s, "\n")
}

func tagToMs(mm, ss, frac string) int64 {
	m, _ := strconv.ParseInt(mm, 10, 64)
	s, _ := strconv.ParseInt(ss, 10, 64)
	var f int64
	if frac != "" {
		f, _ = strconv.ParseInt(frac, 10, 64)
		switch len(frac) {
		case 1:
			f *= 100
		case 2:
			f *= 10
		}
	}
	return (m*60+s)*1000 + f
}
