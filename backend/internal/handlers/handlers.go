// Package handlers implements the HTTP API: auth, now-playing, lyrics and
// health.
package handlers

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	lru "github.com/hashicorp/golang-lru/v2"
	"golang.org/x/oauth2"

	"github.com/singkana/backend/internal/cache"
	"github.com/singkana/backend/internal/lyrics"
	"github.com/singkana/backend/internal/ratelimit"
	"github.com/singkana/backend/internal/session"
	"github.com/singkana/backend/internal/spotify"
)

// SessionStore persists sessions (session.Store in production).
type SessionStore interface {
	Create(ctx context.Context, d *session.Data) (string, error)
	Get(ctx context.Context, sid string) (*session.Data, error)
	Save(ctx context.Context, sid string, d *session.Data) error
	Delete(ctx context.Context, sid string) error
}

// SpotifyClient is the per-user Spotify API surface the handlers use.
type SpotifyClient interface {
	CurrentlyPlaying(ctx context.Context) (*spotify.Playback, error)
	CurrentUser(ctx context.Context) (id, displayName, avatarURL string, err error)
	GetTrack(ctx context.Context, id string) (*spotify.Track, error)
}

// SpotifyAuth is the OAuth surface the handlers use.
type SpotifyAuth interface {
	AuthURL(state string) string
	Exchange(ctx context.Context, code string) (*oauth2.Token, error)
	Client(ctx context.Context, tok *oauth2.Token, onRefresh func(*oauth2.Token)) SpotifyClient
}

// LyricsFetcher finds and transliterates lyrics (lyrics.Fetcher).
type LyricsFetcher interface {
	Fetch(ctx context.Context, key string, q lyrics.Query) (*lyrics.Result, error)
	FetchByID(ctx context.Context, key string, id int64) (*lyrics.Result, error)
	Search(ctx context.Context, query string) ([]lyrics.SearchHit, error)
}

// Deps are the handler dependencies.
type Deps struct {
	PublicBaseURL string
	SecureCookies bool // APP_ENV=prod
	TrustProxy    bool
	Sessions      SessionStore
	Auth          SpotifyAuth
	Lyrics        LyricsFetcher
	LyricsCache   *cache.Cache[*lyrics.Result]
	SearchCache   *cache.Cache[[]lyrics.SearchHit]
	Limiter       *ratelimit.IPLimiter // nil disables rate limiting
	PingRedis     func(ctx context.Context) error
	Logger        *slog.Logger
}

// Server holds the handler state.
type Server struct {
	d Deps
	// tracks remembers metadata of tracks this server has seen in
	// now-playing responses, so lyrics lookups use trusted metadata.
	tracks *lru.Cache[string, spotify.Track]
}

// NewRouter builds the Gin engine with all routes.
func NewRouter(d Deps) *gin.Engine {
	if d.Logger == nil {
		d.Logger = slog.Default()
	}
	tracks, _ := lru.New[string, spotify.Track](5000)
	s := &Server{d: d, tracks: tracks}

	r := gin.New()
	_ = r.SetTrustedProxies(nil) // client IPs are resolved by ratelimit.ClientIP
	r.UseRawPath = true          // local-file keys may contain encoded "/"
	r.UnescapePathValues = true
	r.Use(s.recovery(), s.requestLogger())

	api := r.Group("/api", noStore())
	if d.Limiter != nil {
		api.Use(d.Limiter.Middleware(d.TrustProxy))
	}
	api.GET("/health", s.health)

	auth := api.Group("/auth")
	auth.GET("/login", s.login)
	auth.GET("/callback", s.callback)
	auth.GET("/status", s.status)
	auth.POST("/logout", s.logout)

	api.GET("/now-playing", s.requireSession, s.nowPlaying)
	// Searching and songs picked from search results need no Spotify login.
	api.GET("/search", s.search)
	api.GET("/lyrics/:key", s.sessionUnlessPublicKey, s.lyrics)

	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "not_found"})
	})
	return r
}

func noStore() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Next()
	}
}

// requestLogger logs one line per request. It never logs query strings
// (OAuth codes/state) or cookies.
func (s *Server) requestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		route := c.FullPath()
		if route == "" {
			route = "unmatched"
		}
		level := slog.LevelInfo
		if c.Writer.Status() >= 500 {
			level = slog.LevelError
		} else if route == "/api/health" || route == "/api/now-playing" {
			level = slog.LevelDebug // polled constantly
		}
		s.d.Logger.Log(c.Request.Context(), level, "request",
			"method", c.Request.Method,
			"route", route,
			"status", c.Writer.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
		)
	}
}

func (s *Server) recovery() gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, err any) {
		s.d.Logger.Error("panic in handler", "route", c.FullPath(), "err", err)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
	})
}

func (s *Server) health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	if s.d.PingRedis != nil {
		if err := s.d.PingRedis(ctx); err != nil {
			s.d.Logger.Warn("health: redis unreachable", "err", err)
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "degraded", "redis": "unreachable"})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "redis": "ok"})
}

// WrapAuth adapts *spotify.Auth to the SpotifyAuth interface.
func WrapAuth(a *spotify.Auth) SpotifyAuth { return authAdapter{a} }

type authAdapter struct{ *spotify.Auth }

func (a authAdapter) Client(ctx context.Context, tok *oauth2.Token, onRefresh func(*oauth2.Token)) SpotifyClient {
	return a.NewClient(ctx, tok, onRefresh)
}
