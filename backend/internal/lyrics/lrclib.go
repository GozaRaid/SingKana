package lyrics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Record is an LRCLIB lyrics record.
type Record struct {
	ID           int64   `json:"id"`
	TrackName    string  `json:"trackName"`
	ArtistName   string  `json:"artistName"`
	AlbumName    string  `json:"albumName"`
	Duration     float64 `json:"duration"` // seconds
	Instrumental bool    `json:"instrumental"`
	PlainLyrics  string  `json:"plainLyrics"`
	SyncedLyrics string  `json:"syncedLyrics"`
}

func (r *Record) usable() bool {
	return r.Instrumental || strings.TrimSpace(r.SyncedLyrics) != "" || strings.TrimSpace(r.PlainLyrics) != ""
}

// Query describes the track to look up.
type Query struct {
	Name       string
	Artist     string
	Album      string
	DurationMs int64
}

// Limiter bounds concurrent outgoing requests (see ratelimit.Semaphore).
type Limiter interface {
	Acquire(ctx context.Context) error
	Release()
}

// Client talks to the LRCLIB API.
type Client struct {
	baseURL   string
	userAgent string
	http      *http.Client
	limiter   Limiter
}

// DurationTolerance is how far a search result's duration may differ from
// the Spotify track's duration.
const DurationTolerance = 2 * time.Second

// NewClient creates an LRCLIB client. limiter may be nil.
func NewClient(baseURL, userAgent string, limiter Limiter) *Client {
	return &Client{
		baseURL:   strings.TrimRight(baseURL, "/"),
		userAgent: userAgent,
		http:      &http.Client{Timeout: 5 * time.Second},
		limiter:   limiter,
	}
}

// Find runs the lookup chain: exact get → field search → free-text search.
// It returns (nil, nil) when nothing suitable was found.
func (c *Client) Find(ctx context.Context, q Query) (*Record, error) {
	artist := PrimaryArtist(q.Artist)
	clean := CleanTitle(q.Name)

	params := url.Values{}
	params.Set("track_name", q.Name)
	params.Set("artist_name", artist)
	if q.Album != "" {
		params.Set("album_name", q.Album)
	}
	if q.DurationMs > 0 {
		params.Set("duration", strconv.FormatInt(int64(math.Round(float64(q.DurationMs)/1000)), 10))
	}
	var rec Record
	found, err := c.getJSON(ctx, "/api/get", params, &rec)
	if err != nil {
		return nil, err
	}
	if found && rec.usable() {
		return &rec, nil
	}

	searches := []url.Values{
		{"track_name": {clean}, "artist_name": {artist}},
		{"q": {strings.TrimSpace(artist + " " + clean)}},
	}
	for _, p := range searches {
		var results []Record
		if _, err := c.getJSON(ctx, "/api/search", p, &results); err != nil {
			return nil, err
		}
		if best := pickBest(results, q.DurationMs); best != nil {
			return best, nil
		}
	}
	return nil, nil
}

// GetByID fetches one LRCLIB record by its ID. It returns (nil, nil) when
// the record does not exist.
func (c *Client) GetByID(ctx context.Context, id int64) (*Record, error) {
	var rec Record
	found, err := c.getJSON(ctx, "/api/get/"+strconv.FormatInt(id, 10), url.Values{}, &rec)
	if err != nil || !found {
		return nil, err
	}
	return &rec, nil
}

// Search runs a free-text LRCLIB search (title, artist or any keywords).
func (c *Client) Search(ctx context.Context, query string) ([]Record, error) {
	var results []Record
	if _, err := c.getJSON(ctx, "/api/search", url.Values{"q": {query}}, &results); err != nil {
		return nil, err
	}
	return results, nil
}

// pickBest chooses the result whose duration is within ±2 s, preferring
// synced lyrics, then plain lyrics, then instrumental markers. When the
// track duration is unknown, any duration is accepted.
func pickBest(results []Record, durationMs int64) *Record {
	rank := func(r *Record) int {
		switch {
		case strings.TrimSpace(r.SyncedLyrics) != "":
			return 3
		case strings.TrimSpace(r.PlainLyrics) != "":
			return 2
		case r.Instrumental:
			return 1
		}
		return 0
	}
	var best *Record
	bestRank := 0
	for i := range results {
		r := &results[i]
		if durationMs > 0 {
			diff := math.Abs(r.Duration*1000 - float64(durationMs))
			if diff > float64(DurationTolerance.Milliseconds()) {
				continue
			}
		}
		if rk := rank(r); rk > bestRank {
			best, bestRank = r, rk
		}
	}
	return best
}

// getJSON performs a GET and decodes the body into out. It returns
// found=false (and no error) on 404.
func (c *Client) getJSON(ctx context.Context, path string, params url.Values, out any) (bool, error) {
	if c.limiter != nil {
		if err := c.limiter.Acquire(ctx); err != nil {
			return false, err
		}
		defer c.limiter.Release()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path+"?"+params.Encode(), nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return false, fmt.Errorf("lrclib %s: %w", path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		_, _ = io.Copy(io.Discard, resp.Body)
		return false, nil
	}
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return false, fmt.Errorf("lrclib %s: unexpected status %d", path, resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(out); err != nil {
		return false, fmt.Errorf("lrclib %s: decode: %w", path, err)
	}
	return true, nil
}

// ErrNoMetadata is returned when a lookup has no track name.
var ErrNoMetadata = errors.New("track name is required")
