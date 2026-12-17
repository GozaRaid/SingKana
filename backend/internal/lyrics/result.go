// Package lyrics finds lyrics on LRCLIB, parses LRC, and builds the
// transliterated response served by GET /api/lyrics/:key.
package lyrics

import (
	"context"
	"strings"

	"github.com/singkana/backend/internal/transliterate"
)

// Status values.
const (
	StatusSynced       = "synced"
	StatusPlain        = "plain"
	StatusInstrumental = "instrumental"
	StatusNotFound     = "not_found"
)

// Line is one lyric line. TimestampMs is nil for plain lyrics.
type Line struct {
	TimestampMs *int64 `json:"timestamp_ms"`
	transliterate.Line
}

// Result is the lyrics response for one track.
type Result struct {
	Key        string `json:"key"`
	Status     string `json:"status"`
	Source     string `json:"source"`
	IsJapanese bool   `json:"is_japanese"`
	Lines      []Line `json:"lines"`
}

// IsNegative reports whether the result should be cached with the short
// negative TTL.
func (r *Result) IsNegative() bool { return r == nil || r.Status == StatusNotFound }

// Fetcher looks up and processes lyrics.
type Fetcher struct {
	client *Client
}

// NewFetcher creates a Fetcher.
func NewFetcher(c *Client) *Fetcher { return &Fetcher{client: c} }

// Fetch looks up lyrics on LRCLIB and transliterates them. A missing track
// yields a not_found result, not an error; errors mean LRCLIB failed.
func (f *Fetcher) Fetch(ctx context.Context, key string, q Query) (*Result, error) {
	if strings.TrimSpace(q.Name) == "" {
		return nil, ErrNoMetadata
	}
	rec, err := f.client.Find(ctx, q)
	if err != nil {
		return nil, err
	}
	return Build(key, rec), nil
}

// dropParallelLines removes lines that share a timestamp with a Japanese
// line but contain no Japanese themselves. Some LRCLIB entries interleave a
// ready-made romanization or a translation at the same timestamp, which
// would otherwise show every line twice.
func dropParallelLines(raw []RawLine) []RawLine {
	hasJP := map[int64]bool{}
	for _, l := range raw {
		if transliterate.HasJapanese(l.Text) {
			hasJP[l.TimestampMs] = true
		}
	}
	out := raw[:0:0]
	for _, l := range raw {
		if hasJP[l.TimestampMs] && !transliterate.HasJapanese(l.Text) {
			continue
		}
		out = append(out, l)
	}
	return out
}

// Build converts an LRCLIB record (nil = not found) into a Result.
func Build(key string, rec *Record) *Result {
	res := &Result{Key: key, Status: StatusNotFound, Lines: []Line{}}
	if rec == nil {
		return res
	}
	res.Source = "lrclib"

	var raw []RawLine
	timed := false
	if s := strings.TrimSpace(rec.SyncedLyrics); s != "" {
		raw = ParseLRC(s)
		timed = len(raw) > 0
	}
	if !timed {
		if p := strings.TrimSpace(rec.PlainLyrics); p != "" {
			for _, l := range ParsePlain(p) {
				raw = append(raw, RawLine{Text: l})
			}
		}
	}
	switch {
	case timed:
		res.Status = StatusSynced
	case len(raw) > 0:
		res.Status = StatusPlain
	case rec.Instrumental:
		res.Status = StatusInstrumental
		return res
	default:
		res.Status = StatusNotFound
		res.Source = ""
		return res
	}

	for _, l := range raw {
		if transliterate.HasKana(l.Text) {
			res.IsJapanese = true
			break
		}
	}
	if timed && res.IsJapanese {
		raw = dropParallelLines(raw)
	}

	res.Lines = make([]Line, len(raw))
	for i, l := range raw {
		var tl transliterate.Line
		if res.IsJapanese {
			tl = transliterate.TransliterateLine(l.Text)
		} else {
			t := transliterate.Normalize(l.Text)
			tl = transliterate.Line{Original: t, Romaji: t, RomajiPlain: t, Tokens: []transliterate.Token{}}
		}
		line := Line{Line: tl}
		if timed {
			ts := l.TimestampMs
			line.TimestampMs = &ts
		}
		res.Lines[i] = line
	}
	return res
}
