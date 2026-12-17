// Package ratelimit provides the per-IP request limiter middleware and a
// semaphore that bounds concurrent outgoing LRCLIB requests app-wide.
package ratelimit

import (
	"context"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// IPLimiter is a token-bucket limiter per client IP.
type IPLimiter struct {
	mu       sync.Mutex
	visitors map[string]*visitor
	limit    rate.Limit
	burst    int
	idle     time.Duration
	now      func() time.Time
}

type visitor struct {
	lim  *rate.Limiter
	seen time.Time
}

// NewIPLimiter creates a limiter allowing rps requests/second with the given
// burst per IP.
func NewIPLimiter(rps float64, burst int) *IPLimiter {
	return &IPLimiter{
		visitors: map[string]*visitor{},
		limit:    rate.Limit(rps),
		burst:    burst,
		idle:     5 * time.Minute,
		now:      time.Now,
	}
}

// Allow reports whether a request from ip may proceed.
func (l *IPLimiter) Allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	v, ok := l.visitors[ip]
	if !ok {
		v = &visitor{lim: rate.NewLimiter(l.limit, l.burst)}
		l.visitors[ip] = v
	}
	v.seen = l.now()
	return v.lim.AllowN(v.seen, 1)
}

// Cleanup removes idle visitors every interval until ctx is done.
func (l *IPLimiter) Cleanup(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			l.sweep()
		}
	}
}

func (l *IPLimiter) sweep() {
	l.mu.Lock()
	defer l.mu.Unlock()
	cutoff := l.now().Add(-l.idle)
	for ip, v := range l.visitors {
		if v.seen.Before(cutoff) {
			delete(l.visitors, ip)
		}
	}
}

// Middleware rejects requests over the limit with 429.
func (l *IPLimiter) Middleware(trustProxy bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !l.Allow(ClientIP(c.Request, trustProxy)) {
			c.Header("Retry-After", "1")
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "rate_limited", "retry_after_s": 1})
			return
		}
		c.Next()
	}
}

// ClientIP returns the client address. Without trustProxy it is the TCP
// peer. With trustProxy it walks X-Forwarded-For from the right and returns
// the first public address, skipping private/loopback hops (the Next.js
// server, Docker networks, internal load balancers). Entries left of that
// were supplied by the client and are ignored, so they cannot be spoofed.
func ClientIP(r *http.Request, trustProxy bool) string {
	peer := r.RemoteAddr
	if host, _, err := net.SplitHostPort(peer); err == nil {
		peer = host
	}
	if !trustProxy {
		return peer
	}
	var hops []string
	for _, h := range r.Header.Values("X-Forwarded-For") {
		for _, p := range strings.Split(h, ",") {
			if p = strings.TrimSpace(p); p != "" {
				hops = append(hops, p)
			}
		}
	}
	hops = append(hops, peer)
	for i := len(hops) - 1; i >= 0; i-- {
		ip := net.ParseIP(hops[i])
		if ip == nil {
			break // garbage: stop trusting the chain here
		}
		if !ip.IsPrivate() && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() && !ip.IsUnspecified() {
			return ip.String()
		}
	}
	// Every hop is internal (local development): use the left-most valid one.
	for _, h := range hops {
		if ip := net.ParseIP(h); ip != nil {
			return ip.String()
		}
	}
	return peer
}

// Semaphore bounds concurrency (e.g. outgoing LRCLIB requests).
type Semaphore struct{ ch chan struct{} }

// NewSemaphore creates a semaphore with n slots.
func NewSemaphore(n int) *Semaphore { return &Semaphore{ch: make(chan struct{}, n)} }

// Acquire waits for a slot or until ctx is done.
func (s *Semaphore) Acquire(ctx context.Context) error {
	select {
	case s.ch <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Release frees a slot.
func (s *Semaphore) Release() { <-s.ch }
