package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func itoa(n int) string { return strconv.Itoa(n) }

// GET /api/now-playing
func (s *Server) nowPlaying(c *gin.Context) {
	pb, err := s.spotifyClient(c).CurrentlyPlaying(c.Request.Context())
	if s.handleSpotifyError(c, err) {
		return
	}
	if pb.Type == "" {
		c.JSON(http.StatusOK, gin.H{"is_playing": false, "item": nil})
		return
	}
	if pb.Type != "track" || pb.Track == nil {
		c.JSON(http.StatusOK, gin.H{"is_playing": pb.IsPlaying, "type": pb.Type, "item": nil})
		return
	}
	s.tracks.Add(pb.Track.Key, *pb.Track)
	c.JSON(http.StatusOK, gin.H{
		"is_playing":     pb.IsPlaying,
		"type":           "track",
		"progress_ms":    pb.ProgressMs,
		"server_time_ms": time.Now().UnixMilli(),
		"track":          pb.Track,
	})
}
