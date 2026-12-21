package handlers

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"github.com/singkana/backend/internal/lyrics"
)

// Search query bounds, in characters (runes).
const (
	minSearchLen = 2
	maxSearchLen = 100
)

// normalizeQuery trims, collapses whitespace and lower-cases a search
// query, so equivalent queries share one cache entry.
func normalizeQuery(q string) string {
	return strings.ToLower(strings.Join(strings.Fields(q), " "))
}

// GET /api/search?q=
//
// Free-text song search on LRCLIB (title, artist or keywords). Needs no
// login. Results are cached for everyone: the cache key is the normalized
// query and the values come from LRCLIB, not from the request.
func (s *Server) search(c *gin.Context) {
	q := normalizeQuery(c.Query("q"))
	n := utf8.RuneCountInString(q)
	if n < minSearchLen || n > maxSearchLen || !utf8.ValidString(q) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_query"})
		return
	}
	hits, err := s.d.SearchCache.GetOrLoad(c.Request.Context(), q, func(lctx context.Context) ([]lyrics.SearchHit, error) {
		return s.d.Lyrics.Search(lctx, q)
	})
	if err != nil {
		if errors.Is(err, context.Canceled) {
			c.Status(499)
			return
		}
		s.d.Logger.Warn("search failed", "err", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "search_unavailable"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"results": hits})
}
