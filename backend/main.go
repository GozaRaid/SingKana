// Command backend serves the Spotify Japanese lyrics → romaji API.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"github.com/singkana/backend/internal/cache"
	"github.com/singkana/backend/internal/config"
	"github.com/singkana/backend/internal/handlers"
	"github.com/singkana/backend/internal/lyrics"
	"github.com/singkana/backend/internal/ratelimit"
	"github.com/singkana/backend/internal/session"
	"github.com/singkana/backend/internal/spotify"
	"github.com/singkana/backend/internal/transliterate"
)

func main() {
	// "backend healthcheck" is used by the Docker healthcheck: the distroless
	// image has no curl/wget.
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck())
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
}

func healthcheck() int {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://127.0.0.1:" + port + "/api/health")
	if err != nil {
		fmt.Fprintln(os.Stderr, "healthcheck:", err)
		return 1
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintln(os.Stderr, "healthcheck: status", resp.StatusCode)
		return 1
	}
	return 0
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logLevel := slog.LevelInfo
	if os.Getenv("LOG_LEVEL") == "debug" {
		logLevel = slog.LevelDebug
	}
	var logger *slog.Logger
	if cfg.IsProd() {
		gin.SetMode(gin.ReleaseMode)
		logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel}))
	} else {
		logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel}))
	}
	slog.SetDefault(logger)

	start := time.Now()
	if err := transliterate.Init(); err != nil {
		return fmt.Errorf("loading tokenizer dictionary: %w", err)
	}
	logger.Info("tokenizer ready", "took_ms", time.Since(start).Milliseconds())

	ropts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		return fmt.Errorf("REDIS_URL: %w", err)
	}
	rdb := redis.NewClient(ropts)
	defer rdb.Close()
	{
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := rdb.Ping(ctx).Err(); err != nil {
			// Keep running: /api/health reports the outage and the client reconnects.
			logger.Warn("redis not reachable at startup", "err", err)
		}
		cancel()
	}

	sessions, err := session.NewStore(rdb, cfg.TokenEncKey, cfg.SessionSecret)
	if err != nil {
		return err
	}

	lyricsCache, err := cache.New[*lyrics.Result](cache.NewRedisBackend(rdb), cache.Options[*lyrics.Result]{
		Prefix:      "lyrics:v2:",
		LRUSize:     1000,
		TTL:         30 * 24 * time.Hour,
		NegativeTTL: time.Hour,
		IsNegative:  (*lyrics.Result).IsNegative,
		LoadTimeout: 30 * time.Second,
		Logger:      logger,
	})
	if err != nil {
		return err
	}

	// Search results change only when songs are added to LRCLIB.
	searchCache, err := cache.New[[]lyrics.SearchHit](cache.NewRedisBackend(rdb), cache.Options[[]lyrics.SearchHit]{
		Prefix:      "search:v1:",
		LRUSize:     2000,
		TTL:         6 * time.Hour,
		NegativeTTL: 10 * time.Minute,
		IsNegative:  func(h []lyrics.SearchHit) bool { return len(h) == 0 },
		LoadTimeout: 15 * time.Second,
		Logger:      logger,
	})
	if err != nil {
		return err
	}

	lrclib := lyrics.NewClient(cfg.LRCLIBBaseURL, cfg.LRCLIBUserAgent, ratelimit.NewSemaphore(4))
	limiter := ratelimit.NewIPLimiter(10, 20)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go limiter.Cleanup(ctx, time.Minute)

	router := handlers.NewRouter(handlers.Deps{
		PublicBaseURL: cfg.PublicBaseURL,
		SecureCookies: cfg.IsProd(),
		TrustProxy:    cfg.TrustProxy,
		Sessions:      sessions,
		Auth:          handlers.WrapAuth(spotify.NewAuth(cfg.SpotifyClientID, cfg.SpotifyClientSecret, cfg.SpotifyRedirectURI)),
		Lyrics:        lyrics.NewFetcher(lrclib),
		LyricsCache:   lyricsCache,
		SearchCache:   searchCache,
		Limiter:       limiter,
		PingRedis:     func(ctx context.Context) error { return rdb.Ping(ctx).Err() },
		Logger:        logger,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("listening", "addr", srv.Addr, "env", cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}
	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	logger.Info("stopped")
	return nil
}
