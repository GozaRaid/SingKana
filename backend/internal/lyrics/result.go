// Package lyrics finds lyrics on LRCLIB, parses LRC, and builds the
// transliterated response served by GET /api/lyrics/:key.
package lyrics

import (
	"context"
	"math"
	"sort"
	"strconv"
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
	// Meta describes the song for keys that carry no metadata of their own
	// (lrclib:{id}); it is omitted for Spotify and local-file keys.
	Meta *Meta `json:"meta,omitempty"`
}

// Meta is the song an LRCLIB record belongs to.
type Meta struct {
	Title      string `json:"title"`
	Artist     string `json:"artist"`
	Album      string `json:"album"`
	DurationMs int64  `json:"duration_ms"`
}

func metaOf(r *Record) *Meta {
	return &Meta{
		Title:      r.TrackName,
		Artist:     r.ArtistName,
		Album:      r.AlbumName,
		DurationMs: int64(math.Round(r.Duration * 1000)),
	}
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

// FetchByID loads one LRCLIB record by ID (a song picked from search
// results) and transliterates it. A missing record yields not_found.
func (f *Fetcher) FetchByID(ctx context.Context, key string, id int64) (*Result, error) {
	rec, err := f.client.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	res := Build(key, rec)
	if rec != nil {
		res.Meta = metaOf(rec)
	}
	return res, nil
}

// SearchHit is one search result, without the lyrics themselves.
type SearchHit struct {
	Key          string `json:"key"`
	Title        string `json:"title"`
	Artist       string `json:"artist"`
	Album        string `json:"album"`
	DurationMs   int64  `json:"duration_ms"`
	Synced       bool   `json:"synced"`
	Instrumental bool   `json:"instrumental"`
	IsJapanese   bool   `json:"is_japanese"`
}

// MaxSearchHits caps the number of search results returned.
const MaxSearchHits = 20

// Search looks songs up by free text. Records without lyrics are left out,
// and duplicates (same title, artist and duration) are collapsed, keeping
// the one with synced lyrics. Japanese lyrics come first (this is a
// Japanese lyrics site); otherwise LRCLIB's relevance order is kept.
func (f *Fetcher) Search(ctx context.Context, query string) ([]SearchHit, error) {
	recs, err := f.client.Search(ctx, query)
	if err != nil {
		return nil, err
	}
	hits := []SearchHit{}
	seen := map[string]int{}
	for i := range recs {
		r := &recs[i]
		if r.ID <= 0 || !r.usable() {
			continue
		}
		m := metaOf(r)
		synced := strings.TrimSpace(r.SyncedLyrics) != ""
		dup := strings.ToLower(m.Title) + "\x00" + strings.ToLower(m.Artist) + "\x00" + strconv.FormatInt(m.DurationMs/1000, 10)
		if j, ok := seen[dup]; ok {
			if synced && !hits[j].Synced {
				hits[j] = hitOf(r, m, synced)
			}
			continue
		}
		if len(hits) == MaxSearchHits {
			continue
		}
		seen[dup] = len(hits)
		hits = append(hits, hitOf(r, m, synced))
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].IsJapanese && !hits[j].IsJapanese })
	return hits, nil
}

func hitOf(r *Record, m *Meta, synced bool) SearchHit {
	text := r.SyncedLyrics + r.PlainLyrics
	return SearchHit{
		Key:          "lrclib:" + strconv.FormatInt(r.ID, 10),
		Title:        m.Title,
		Artist:       m.Artist,
		Album:        m.Album,
		DurationMs:   m.DurationMs,
		Synced:       synced,
		Instrumental: r.Instrumental && strings.TrimSpace(text) == "",
		IsJapanese:   transliterate.HasKana(text) || transliterate.HasJapanese(r.TrackName),
	}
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
