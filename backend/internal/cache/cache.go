// Package cache implements a two-tier cache shared by all users: a
// size-bounded in-process LRU in front of a shared backend (Redis), with
// negative caching and single-flight loading.
package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	lru "github.com/hashicorp/golang-lru/v2"
	"golang.org/x/sync/singleflight"
)

// ErrMiss is returned by a Backend when the key does not exist.
var ErrMiss = errors.New("cache miss")

// Backend is the shared second tier (Redis in production).
type Backend interface {
	// Get returns the value and its remaining TTL (0 if unknown/none).
	Get(ctx context.Context, key string) ([]byte, time.Duration, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
}

// Options configure a Cache.
type Options[T any] struct {
	Prefix      string        // backend key prefix, e.g. "lyrics:v1:"
	LRUSize     int           // in-process entries
	TTL         time.Duration // positive results
	NegativeTTL time.Duration // results for which IsNegative is true
	IsNegative  func(T) bool
	LoadTimeout time.Duration // max duration of a single load (detached from callers)
	Logger      *slog.Logger
	Now         func() time.Time // for tests
}

type entry[T any] struct {
	val     T
	expires time.Time
}

// Cache is a typed two-tier cache.
type Cache[T any] struct {
	opts    Options[T]
	lru     *lru.Cache[string, entry[T]]
	backend Backend
	group   singleflight.Group
}

// New creates a cache. backend may be nil (LRU only).
func New[T any](backend Backend, opts Options[T]) (*Cache[T], error) {
	if opts.LRUSize <= 0 {
		opts.LRUSize = 1000
	}
	if opts.TTL <= 0 {
		return nil, errors.New("cache: TTL must be positive")
	}
	if opts.NegativeTTL <= 0 {
		opts.NegativeTTL = opts.TTL
	}
	if opts.IsNegative == nil {
		opts.IsNegative = func(T) bool { return false }
	}
	if opts.LoadTimeout <= 0 {
		opts.LoadTimeout = 30 * time.Second
	}
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	l, err := lru.New[string, entry[T]](opts.LRUSize)
	if err != nil {
		return nil, err
	}
	return &Cache[T]{opts: opts, lru: l, backend: backend}, nil
}

func (c *Cache[T]) ttlFor(v T) time.Duration {
	if c.opts.IsNegative(v) {
		return c.opts.NegativeTTL
	}
	return c.opts.TTL
}

// Get looks the key up in the LRU, then the backend. Backend errors are
// logged and treated as misses.
func (c *Cache[T]) Get(ctx context.Context, key string) (T, bool) {
	var zero T
	now := c.opts.Now()
	if e, ok := c.lru.Get(key); ok {
		if now.Before(e.expires) {
			return e.val, true
		}
		c.lru.Remove(key)
	}
	if c.backend == nil {
		return zero, false
	}
	data, ttl, err := c.backend.Get(ctx, c.opts.Prefix+key)
	if err != nil {
		if !errors.Is(err, ErrMiss) {
			c.opts.Logger.Warn("cache backend get failed", "err", err)
		}
		return zero, false
	}
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		c.opts.Logger.Warn("cache backend value undecodable", "err", err)
		return zero, false
	}
	if ttl <= 0 || ttl > c.ttlFor(v) {
		ttl = c.ttlFor(v)
	}
	c.lru.Add(key, entry[T]{val: v, expires: now.Add(ttl)})
	return v, true
}

// Set stores the value in both tiers with the TTL matching its kind.
func (c *Cache[T]) Set(ctx context.Context, key string, v T) {
	ttl := c.ttlFor(v)
	c.lru.Add(key, entry[T]{val: v, expires: c.opts.Now().Add(ttl)})
	if c.backend == nil {
		return
	}
	data, err := json.Marshal(v)
	if err != nil {
		c.opts.Logger.Warn("cache value unencodable", "err", err)
		return
	}
	if err := c.backend.Set(ctx, c.opts.Prefix+key, data, ttl); err != nil {
		c.opts.Logger.Warn("cache backend set failed", "err", err)
	}
}

// GetOrLoad returns the cached value or calls load exactly once per key
// across concurrent callers. The load runs on a context detached from the
// caller (bounded by LoadTimeout) so one client disconnecting does not fail
// the others; errors are not cached.
func (c *Cache[T]) GetOrLoad(ctx context.Context, key string, load func(context.Context) (T, error)) (T, error) {
	if v, ok := c.Get(ctx, key); ok {
		return v, nil
	}
	ch := c.group.DoChan(key, func() (any, error) {
		lctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), c.opts.LoadTimeout)
		defer cancel()
		// Another flight may have filled the cache just before this one began.
		if v, ok := c.Get(lctx, key); ok {
			return v, nil
		}
		v, err := load(lctx)
		if err != nil {
			return v, err
		}
		c.Set(lctx, key, v)
		return v, nil
	})
	select {
	case <-ctx.Done():
		var zero T
		return zero, ctx.Err()
	case r := <-ch:
		if r.Err != nil {
			var zero T
			return zero, fmt.Errorf("load %q: %w", key, r.Err)
		}
		return r.Val.(T), nil
	}
}
