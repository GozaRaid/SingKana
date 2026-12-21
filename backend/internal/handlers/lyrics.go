package handlers

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/singkana/backend/internal/lyrics"
	"github.com/singkana/backend/internal/spotify"
)

var (
	spotifyIDRe = regexp.MustCompile(`^[0-9A-Za-z]{22}$`)
	localKeyRe  = regexp.MustCompile(`^local:.*\|.+\|\d+$`)
	lrclibKeyRe = regexp.MustCompile(`^lrclib:[1-9][0-9]{0,17}$`)
)

// lrclibID returns the LRCLIB record ID of an "lrclib:{id}" key.
func lrclibID(k string) (int64, bool) {
	if !lrclibKeyRe.MatchString(k) {
		return 0, false
	}
	id, err := strconv.ParseInt(strings.TrimPrefix(k, "lrclib:"), 10, 64)
	return id, err == nil
}

// sessionUnlessPublicKey lets lrclib:{id} keys through without a session:
// their metadata comes from LRCLIB itself, so no Spotify access is needed
// and the request cannot poison the shared cache. Other keys need a login.
func (s *Server) sessionUnlessPublicKey(c *gin.Context) {
	if _, ok := lrclibID(c.Param("key")); ok {
		c.Next()
		return
	}
	s.requireSession(c)
}

const maxKeyLen = 512

// validKey accepts Spotify track IDs, local-file keys and LRCLIB record keys.
func validKey(k string) bool {
	if len(k) == 0 || len(k) > maxKeyLen {
		return false
	}
	return spotifyIDRe.MatchString(k) || localKeyRe.MatchString(k) || lrclibKeyRe.MatchString(k)
}

// parseLocalKey extracts metadata from "local:{artist}|{title}|{duration_ms}".
func parseLocalKey(k string) (lyrics.Query, bool) {
	rest, ok := strings.CutPrefix(k, "local:")
	if !ok {
		return lyrics.Query{}, false
	}
	last := strings.LastIndex(rest, "|")
	if last < 0 {
		return lyrics.Query{}, false
	}
	dur, err := strconv.ParseInt(rest[last+1:], 10, 64)
	if err != nil {
		return lyrics.Query{}, false
	}
	head := rest[:last]
	first := strings.Index(head, "|")
	if first < 0 {
		return lyrics.Query{}, false
	}
	return lyrics.Query{Artist: head[:first], Name: head[first+1:], DurationMs: dur}, true
}

// GET /api/lyrics/:key
//
// The lyrics cache is shared by every user, so the metadata used to fill it
// must not come from the request: otherwise one client could store wrong
// lyrics (or a not_found) for a track everyone else plays. Metadata comes
// from this server's own now-playing results, the local-file key itself, or
// Spotify's track endpoint. The name/artist/album/duration_ms query
// parameters are accepted for compatibility but not trusted.
func (s *Server) lyrics(c *gin.Context) {
	key := c.Param("key")
	if !validKey(key) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_key"})
		return
	}
	ctx := c.Request.Context()
	if res, ok := s.d.LyricsCache.Get(ctx, key); ok {
		c.JSON(http.StatusOK, res)
		return
	}

	if id, ok := lrclibID(key); ok {
		res, err := s.d.LyricsCache.GetOrLoad(ctx, key, func(lctx context.Context) (*lyrics.Result, error) {
			return s.d.Lyrics.FetchByID(lctx, key, id)
		})
		s.writeLyrics(c, res, err)
		return
	}

	q, err := s.resolveTrack(c, key)
	if s.handleSpotifyError(c, err) {
		return
	}
	if q == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "track_not_found"})
		return
	}

	res, err := s.d.LyricsCache.GetOrLoad(ctx, key, func(lctx context.Context) (*lyrics.Result, error) {
		return s.d.Lyrics.Fetch(lctx, key, *q)
	})
	s.writeLyrics(c, res, err)
}

func (s *Server) writeLyrics(c *gin.Context, res *lyrics.Result, err error) {
	if err != nil {
		if errors.Is(err, context.Canceled) {
			c.Status(499)
			return
		}
		s.d.Logger.Warn("lyrics lookup failed", "err", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "lyrics_unavailable"})
		return
	}
	c.JSON(http.StatusOK, res)
}

// resolveTrack finds trusted metadata for key. It returns (nil, nil) when
// the track does not exist.
func (s *Server) resolveTrack(c *gin.Context, key string) (*lyrics.Query, error) {
	if t, ok := s.tracks.Get(key); ok {
		return &lyrics.Query{Name: t.Name, Artist: t.Artist, Album: t.Album, DurationMs: t.DurationMs}, nil
	}
	if q, ok := parseLocalKey(key); ok {
		return &q, nil
	}
	t, err := s.spotifyClient(c).GetTrack(c.Request.Context(), key)
	if errors.Is(err, spotify.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	s.tracks.Add(key, *t)
	return &lyrics.Query{Name: t.Name, Artist: t.Artist, Album: t.Album, DurationMs: t.DurationMs}, nil
}
