package spotify

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	spotifyapi "github.com/zmb3/spotify/v2"
)

// Client is a per-user Spotify API client.
type Client struct {
	http    *http.Client
	api     *spotifyapi.Client
	baseURL string
}

// Track is the track information the app needs.
type Track struct {
	Key        string   `json:"key"`
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Artist     string   `json:"artist"`
	Artists    []string `json:"artists"`
	Album      string   `json:"album"`
	AlbumArt   string   `json:"album_art"`
	DurationMs int64    `json:"duration_ms"`
	IsLocal    bool     `json:"is_local"`
}

// Playback is the result of the currently-playing call.
type Playback struct {
	IsPlaying  bool
	Type       string // "", "track", "episode", "ad", "unknown"; "" = nothing playing
	ProgressMs int64
	Track      *Track
}

// LocalKey builds the cache key for a local file (which has no Spotify ID).
func LocalKey(artist, title string, durationMs int64) string {
	return fmt.Sprintf("local:%s|%s|%d", artist, title, durationMs)
}

type apiImage struct {
	URL   string `json:"url"`
	Width int    `json:"width"`
}

type apiTrack struct {
	ID         *string `json:"id"`
	Name       string  `json:"name"`
	DurationMs int64   `json:"duration_ms"`
	IsLocal    bool    `json:"is_local"`
	Artists    []struct {
		Name string `json:"name"`
	} `json:"artists"`
	Album struct {
		Name   string     `json:"name"`
		Images []apiImage `json:"images"`
	} `json:"album"`
}

type apiCurrentlyPlaying struct {
	IsPlaying            bool            `json:"is_playing"`
	ProgressMs           *int64          `json:"progress_ms"`
	CurrentlyPlayingType string          `json:"currently_playing_type"`
	Item                 json.RawMessage `json:"item"`
}

// CurrentlyPlaying queries GET /me/player/currently-playing.
func (c *Client) CurrentlyPlaying(ctx context.Context) (*Playback, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"me/player/currently-playing?additional_types=track,episode", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, classify(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNoContent:
		return &Playback{}, nil
	case http.StatusUnauthorized:
		return nil, ErrUnauthorized
	case http.StatusForbidden:
		return nil, ErrForbidden
	case http.StatusTooManyRequests:
		return nil, &RateLimitError{RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After"))}
	default:
		return nil, fmt.Errorf("spotify currently-playing: status %d", resp.StatusCode)
	}
	if len(strings.TrimSpace(string(body))) == 0 {
		return &Playback{}, nil
	}

	var cp apiCurrentlyPlaying
	if err := json.Unmarshal(body, &cp); err != nil {
		return nil, fmt.Errorf("spotify currently-playing: decode: %w", err)
	}
	pb := &Playback{IsPlaying: cp.IsPlaying, Type: cp.CurrentlyPlayingType}
	if cp.ProgressMs != nil {
		pb.ProgressMs = *cp.ProgressMs
	}
	if pb.Type != "track" {
		if pb.Type == "" {
			pb.Type = "unknown"
		}
		return pb, nil
	}
	if len(cp.Item) == 0 || string(cp.Item) == "null" {
		// Spotify occasionally omits the item; treat like an unknown item.
		pb.Type = "unknown"
		return pb, nil
	}
	var t apiTrack
	if err := json.Unmarshal(cp.Item, &t); err != nil {
		return nil, fmt.Errorf("spotify currently-playing: decode item: %w", err)
	}
	pb.Track = toTrack(&t)
	return pb, nil
}

func toTrack(t *apiTrack) *Track {
	tr := &Track{Name: t.Name, Album: t.Album.Name, DurationMs: t.DurationMs, IsLocal: t.IsLocal, Artists: []string{}}
	for _, a := range t.Artists {
		if a.Name != "" {
			tr.Artists = append(tr.Artists, a.Name)
		}
	}
	tr.Artist = strings.Join(tr.Artists, ", ")
	tr.AlbumArt = pickImage(t.Album.Images)
	if t.ID != nil && *t.ID != "" && !t.IsLocal {
		tr.ID = *t.ID
		tr.Key = *t.ID
	} else {
		first := ""
		if len(tr.Artists) > 0 {
			first = tr.Artists[0]
		}
		tr.Key = LocalKey(first, t.Name, t.DurationMs)
	}
	return tr
}

// pickImage returns the largest image (Spotify lists them largest first).
func pickImage(imgs []apiImage) string {
	best := ""
	bestW := -1
	for _, im := range imgs {
		if im.Width > bestW {
			best, bestW = im.URL, im.Width
		}
	}
	return best
}

// CurrentUser returns the user's ID, display name and profile picture URL
// (empty if the user has none).
func (c *Client) CurrentUser(ctx context.Context) (id, displayName, avatarURL string, err error) {
	u, err := c.api.CurrentUser(ctx)
	if err != nil {
		return "", "", "", classify(err)
	}
	imgs := make([]apiImage, 0, len(u.Images))
	for _, im := range u.Images {
		imgs = append(imgs, apiImage{URL: im.URL, Width: int(im.Width)})
	}
	name := u.DisplayName
	if name == "" {
		name = u.ID
	}
	return u.ID, name, pickImage(imgs), nil
}

// GetTrack fetches metadata for a Spotify track ID.
func (c *Client) GetTrack(ctx context.Context, id string) (*Track, error) {
	ft, err := c.api.GetTrack(ctx, spotifyapi.ID(id))
	if err != nil {
		return nil, classify(err)
	}
	tr := &Track{Key: id, ID: id, Name: ft.Name, Album: ft.Album.Name, DurationMs: int64(ft.Duration), Artists: []string{}}
	for _, a := range ft.Artists {
		tr.Artists = append(tr.Artists, a.Name)
	}
	tr.Artist = strings.Join(tr.Artists, ", ")
	imgs := make([]apiImage, 0, len(ft.Album.Images))
	for _, im := range ft.Album.Images {
		imgs = append(imgs, apiImage{URL: im.URL, Width: int(im.Width)})
	}
	tr.AlbumArt = pickImage(imgs)
	return tr, nil
}
