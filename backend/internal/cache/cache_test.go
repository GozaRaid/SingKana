package cache

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type item struct {
	Status string `json:"status"`
}

type memBackend struct {
	mu   sync.Mutex
	now  func() time.Time
	data map[string]memEntry
	sets map[string]time.Duration
}

type memEntry struct {
	val     []byte
	expires time.Time
}

func newMem(now func() time.Time) *memBackend {
	return &memBackend{now: now, data: map[string]memEntry{}, sets: map[string]time.Duration{}}
}

func (m *memBackend) Get(_ context.Context, key string) ([]byte, time.Duration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.data[key]
	if !ok || !m.now().Before(e.expires) {
		return nil, 0, ErrMiss
	}
	return e.val, e.expires.Sub(m.now()), nil
}

func (m *memBackend) Set(_ context.Context, key string, v []byte, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key] = memEntry{val: v, expires: m.now().Add(ttl)}
	m.sets[key] = ttl
	return nil
}

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) Now() time.Time      { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) Add(d time.Duration) { c.mu.Lock(); c.t = c.t.Add(d); c.mu.Unlock() }

func newTestCache(t *testing.T) (*Cache[*item], *memBackend, *clock) {
	clk := &clock{t: time.Unix(1_700_000_000, 0)}
	mem := newMem(clk.Now)
	c, err := New[*item](mem, Options[*item]{
		Prefix:      "lyrics:v1:",
		LRUSize:     10,
		TTL:         30 * 24 * time.Hour,
		NegativeTTL: time.Hour,
		IsNegative:  func(i *item) bool { return i.Status == "not_found" },
		Now:         clk.Now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return c, mem, clk
}

func TestNegativeCacheTTL(t *testing.T) {
	c, mem, clk := newTestCache(t)
	ctx := context.Background()
	var loads atomic.Int32
	load := func(status string) func(context.Context) (*item, error) {
		return func(context.Context) (*item, error) {
			loads.Add(1)
			return &item{Status: status}, nil
		}
	}

	if _, err := c.GetOrLoad(ctx, "missing", load("not_found")); err != nil {
		t.Fatal(err)
	}
	if _, err := c.GetOrLoad(ctx, "found", load("synced")); err != nil {
		t.Fatal(err)
	}
	if got := mem.sets["lyrics:v1:missing"]; got != time.Hour {
		t.Errorf("negative TTL = %v, want 1h", got)
	}
	if got := mem.sets["lyrics:v1:found"]; got != 30*24*time.Hour {
		t.Errorf("positive TTL = %v, want 30d", got)
	}

	clk.Add(59 * time.Minute)
	_, _ = c.GetOrLoad(ctx, "missing", load("not_found"))
	if loads.Load() != 2 {
		t.Fatalf("negative entry reloaded too early (loads=%d)", loads.Load())
	}

	clk.Add(2 * time.Minute) // 61 minutes: negative expired in both tiers
	v, _ := c.GetOrLoad(ctx, "missing", load("synced"))
	if loads.Load() != 3 || v.Status != "synced" {
		t.Fatalf("negative entry should have expired (loads=%d, v=%+v)", loads.Load(), v)
	}
	_, _ = c.GetOrLoad(ctx, "found", load("x"))
	if loads.Load() != 3 {
		t.Errorf("positive entry should still be cached")
	}
}

func TestRedisHitPopulatesLRU(t *testing.T) {
	c, mem, clk := newTestCache(t)
	_ = mem.Set(context.Background(), "lyrics:v1:k", []byte(`{"status":"not_found"}`), 10*time.Minute)
	v, ok := c.Get(context.Background(), "k")
	if !ok || v.Status != "not_found" {
		t.Fatalf("expected backend hit, got %v %v", v, ok)
	}
	delete(mem.data, "lyrics:v1:k") // only the LRU has it now
	if _, ok := c.Get(context.Background(), "k"); !ok {
		t.Fatal("LRU was not populated from backend")
	}
	clk.Add(11 * time.Minute) // LRU keeps the backend's remaining TTL, not a fresh hour
	if _, ok := c.Get(context.Background(), "k"); ok {
		t.Fatal("LRU entry outlived the backend TTL")
	}
}

func TestSingleFlight(t *testing.T) {
	c, _, _ := newTestCache(t)
	var loads atomic.Int32
	release := make(chan struct{})
	load := func(context.Context) (*item, error) {
		loads.Add(1)
		<-release
		return &item{Status: "synced"}, nil
	}

	const n = 50
	var wg sync.WaitGroup
	results := make(chan *item, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err := c.GetOrLoad(context.Background(), "same", load)
			if err != nil {
				t.Error(err)
			}
			results <- v
		}()
	}
	time.Sleep(50 * time.Millisecond) // let all goroutines join the flight
	close(release)
	wg.Wait()
	close(results)
	if loads.Load() != 1 {
		t.Errorf("load called %d times, want 1", loads.Load())
	}
	for v := range results {
		if v == nil || v.Status != "synced" {
			t.Errorf("bad result %+v", v)
		}
	}
}

func TestErrorsAreNotCached(t *testing.T) {
	c, _, _ := newTestCache(t)
	var loads atomic.Int32
	failing := func(context.Context) (*item, error) { loads.Add(1); return nil, errors.New("lrclib down") }
	if _, err := c.GetOrLoad(context.Background(), "k", failing); err == nil {
		t.Fatal("expected error")
	}
	if _, err := c.GetOrLoad(context.Background(), "k", failing); err == nil {
		t.Fatal("expected error")
	}
	if loads.Load() != 2 {
		t.Errorf("errors must not be cached (loads=%d)", loads.Load())
	}
}

func TestCallerCancelDoesNotAbortLoad(t *testing.T) {
	c, _, _ := newTestCache(t)
	started := make(chan struct{})
	done := make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		_, err := c.GetOrLoad(ctx, "k", func(lctx context.Context) (*item, error) {
			close(started)
			time.Sleep(30 * time.Millisecond)
			if lctx.Err() != nil {
				t.Error("load context was cancelled by the caller")
			}
			defer close(done)
			return &item{Status: "synced"}, nil
		})
		if !errors.Is(err, context.Canceled) {
			t.Errorf("caller should see its own cancellation, got %v", err)
		}
	}()
	<-started
	cancel()
	<-done
	time.Sleep(10 * time.Millisecond)
	if _, ok := c.Get(context.Background(), "k"); !ok {
		t.Error("value loaded after caller left should be cached")
	}
}
