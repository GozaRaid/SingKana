package ratelimit

import (
	"context"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestMiddlewareLimitsPerIP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	l := NewIPLimiter(10, 20)
	r := gin.New()
	r.Use(l.Middleware(false))
	r.GET("/api/x", func(c *gin.Context) { c.Status(200) })

	do := func(addr string) int {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/api/x", nil)
		req.RemoteAddr = addr
		r.ServeHTTP(w, req)
		return w.Code
	}
	ok, limited := 0, 0
	for i := 0; i < 30; i++ {
		if do("1.2.3.4:1000") == 200 {
			ok++
		} else {
			limited++
		}
	}
	if ok < 20 || ok > 22 || limited == 0 {
		t.Errorf("ok=%d limited=%d, expected burst of ~20", ok, limited)
	}
	if do("5.6.7.8:1000") != 200 {
		t.Error("another IP must not be limited")
	}
}

func TestClientIP(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "172.18.0.5:5555" // the Next.js container
	req.Header.Set("X-Forwarded-For", "6.6.6.6, 203.0.113.9, 10.0.0.2")

	if got := ClientIP(req, false); got != "172.18.0.5" {
		t.Errorf("untrusted: got %s", got)
	}
	if got := ClientIP(req, true); got != "203.0.113.9" {
		t.Errorf("trusted: got %s, want right-most public hop", got)
	}
	req.Header.Set("X-Forwarded-For", "127.0.0.1")
	if got := ClientIP(req, true); got != "127.0.0.1" {
		t.Errorf("all-private: got %s", got)
	}
}

func TestSemaphore(t *testing.T) {
	s := NewSemaphore(4)
	var cur, peak atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := s.Acquire(context.Background()); err != nil {
				t.Error(err)
				return
			}
			n := cur.Add(1)
			for {
				p := peak.Load()
				if n <= p || peak.CompareAndSwap(p, n) {
					break
				}
			}
			time.Sleep(5 * time.Millisecond)
			cur.Add(-1)
			s.Release()
		}()
	}
	wg.Wait()
	if peak.Load() > 4 {
		t.Errorf("peak concurrency %d > 4", peak.Load())
	}
	ctx, cancel := context.WithCancel(context.Background())
	full := NewSemaphore(1)
	_ = full.Acquire(ctx)
	cancel()
	if err := full.Acquire(ctx); err == nil {
		t.Error("Acquire must fail when ctx is done")
	}
}
