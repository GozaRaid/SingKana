package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"

	"github.com/singkana/backend/internal/cache"
	"github.com/singkana/backend/internal/lyrics"
	"github.com/singkana/backend/internal/session"
	"github.com/singkana/backend/internal/spotify"
)

// ---- fakes ----

type memSessions struct {
	mu   sync.Mutex
	data map[string]*session.Data
	n    int
}

func (m *memSessions) Create(_ context.Context, d *session.Data) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.n++
	sid, _ := session.NewID()
	m.data[sid] = d
	return sid, nil
}
func (m *memSessions) Get(_ context.Context, sid string) (*session.Data, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.data[sid]
	if !ok {
		return nil, session.ErrNotFound
	}
	cp := *d
	return &cp, nil
}
func (m *memSessions) Save(_ context.Context, sid string, d *session.Data) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[sid] = d
	return nil
}
func (m *memSessions) Delete(_ context.Context, sid string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, sid)
	return nil
}

type fakeClient struct {
	playback *spotify.Playback
	err      error
	userErr  error
	track    *spotify.Track
	refresh  func(*oauth2.Token)
}

func (f *fakeClient) CurrentlyPlaying(context.Context) (*spotify.Playback, error) {
	if f.refresh != nil {
		f.refresh(&oauth2.Token{AccessToken: "refreshed"})
	}
	return f.playback, f.err
}
func (f *fakeClient) CurrentUser(context.Context) (string, string, string, error) {
	return "user1", "Test User", "https://i.scdn.co/image/avatar", f.userErr
}
func (f *fakeClient) GetTrack(_ context.Context, id string) (*spotify.Track, error) {
	if f.track == nil {
		return nil, spotify.ErrNotFound
	}
	return f.track, nil
}

type fakeAuth struct {
	client      *fakeClient
	exchangeErr error
	doRefresh   bool
}

func (f *fakeAuth) AuthURL(state string) string {
	return "https://accounts.spotify.com/authorize?state=" + state
}
func (f *fakeAuth) Exchange(context.Context, string) (*oauth2.Token, error) {
	return &oauth2.Token{AccessToken: "a", RefreshToken: "r"}, f.exchangeErr
}
func (f *fakeAuth) Client(_ context.Context, _ *oauth2.Token, onRefresh func(*oauth2.Token)) SpotifyClient {
	c := *f.client
	if f.doRefresh {
		c.refresh = onRefresh
	}
	return &c
}

type fakeFetcher struct {
	calls       atomic.Int32
	searchCalls atomic.Int32
	last        atomic.Value
	lastID      atomic.Int64
	lastSearch  atomic.Value
	res         func(key string) *lyrics.Result
	hits        []lyrics.SearchHit
	searchErr   error
}

func (f *fakeFetcher) FetchByID(_ context.Context, key string, id int64) (*lyrics.Result, error) {
	f.calls.Add(1)
	f.lastID.Store(id)
	return f.res(key), nil
}

func (f *fakeFetcher) Search(_ context.Context, q string) ([]lyrics.SearchHit, error) {
	f.searchCalls.Add(1)
	f.lastSearch.Store(q)
	return f.hits, f.searchErr
}

func (f *fakeFetcher) Fetch(_ context.Context, key string, q lyrics.Query) (*lyrics.Result, error) {
	f.calls.Add(1)
	f.last.Store(q)
	time.Sleep(20 * time.Millisecond)
	return f.res(key), nil
}

// ---- harness ----

type harness struct {
	r        *gin.Engine
	sessions *memSessions
	auth     *fakeAuth
	fetcher  *fakeFetcher
	pingErr  error
}

func newHarness(t *testing.T) *harness {
	gin.SetMode(gin.TestMode)
	h := &harness{
		sessions: &memSessions{data: map[string]*session.Data{}},
		auth:     &fakeAuth{client: &fakeClient{}},
		fetcher: &fakeFetcher{res: func(key string) *lyrics.Result {
			return &lyrics.Result{Key: key, Status: lyrics.StatusSynced, Source: "lrclib", Lines: []lyrics.Line{}}
		}},
	}
	lc, err := cache.New[*lyrics.Result](nil, cache.Options[*lyrics.Result]{
		TTL: time.Hour, NegativeTTL: time.Minute, IsNegative: (*lyrics.Result).IsNegative,
	})
	if err != nil {
		t.Fatal(err)
	}
	sc, err := cache.New[[]lyrics.SearchHit](nil, cache.Options[[]lyrics.SearchHit]{TTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	h.r = NewRouter(Deps{
		SearchCache:   sc,
		PublicBaseURL: "http://127.0.0.1:3000",
		Sessions:      h.sessions,
		Auth:          h.auth,
		Lyrics:        h.fetcher,
		LyricsCache:   lc,
		PingRedis:     func(context.Context) error { return h.pingErr },
		Logger:        slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	return h
}

func (h *harness) login(t *testing.T) string {
	sid, _ := h.sessions.Create(context.Background(), &session.Data{Token: &oauth2.Token{AccessToken: "a"}, DisplayName: "Test User"})
	return sid
}

func (h *harness) do(method, target, sid string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	req.RemoteAddr = "10.0.0.1:1234"
	if sid != "" {
		req.AddCookie(&http.Cookie{Name: "sid", Value: sid})
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	w := httptest.NewRecorder()
	h.r.ServeHTTP(w, req)
	return w
}

func decode(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatalf("bad json %q: %v", w.Body.String(), err)
	}
	return m
}

func findCookie(w *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range w.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// ---- tests ----

func TestHealth(t *testing.T) {
	h := newHarness(t)
	if w := h.do("GET", "/api/health", ""); w.Code != 200 || decode(t, w)["redis"] != "ok" {
		t.Errorf("health = %d %s", w.Code, w.Body)
	}
	h.pingErr = errors.New("down")
	if w := h.do("GET", "/api/health", ""); w.Code != 503 {
		t.Errorf("health with redis down = %d", w.Code)
	}
}

func TestLoginAndCallback(t *testing.T) {
	h := newHarness(t)
	w := h.do("GET", "/api/auth/login", "")
	if w.Code != http.StatusFound {
		t.Fatalf("login = %d", w.Code)
	}
	st := findCookie(w, "oauth_state")
	if st == nil || !st.HttpOnly || st.MaxAge != 600 || st.Value == "" {
		t.Fatalf("bad state cookie %+v", st)
	}
	loc, _ := url.Parse(w.Header().Get("Location"))
	if loc.Query().Get("state") != st.Value {
		t.Fatal("state in redirect does not match cookie")
	}

	// Mismatched state → 400
	if w := h.do("GET", "/api/auth/callback?code=c&state=wrong", "", st); w.Code != 400 {
		t.Errorf("state mismatch = %d", w.Code)
	}
	// Missing cookie → 400
	if w := h.do("GET", "/api/auth/callback?code=c&state="+st.Value, ""); w.Code != 400 {
		t.Errorf("missing state cookie = %d", w.Code)
	}

	w = h.do("GET", "/api/auth/callback?code=c&state="+st.Value, "", st)
	if w.Code != http.StatusFound || w.Header().Get("Location") != "http://127.0.0.1:3000/spotify" {
		t.Fatalf("callback = %d -> %s", w.Code, w.Header().Get("Location"))
	}
	sid := findCookie(w, "sid")
	if sid == nil || !sid.HttpOnly || sid.SameSite != http.SameSiteLaxMode || sid.MaxAge != int(session.TTL.Seconds()) || sid.Secure {
		t.Fatalf("bad sid cookie %+v", sid)
	}
	if !session.ValidID(sid.Value) {
		t.Error("sid is not a 256-bit opaque id")
	}

	w = h.do("GET", "/api/auth/status", sid.Value)
	m := decode(t, w)
	if m["authenticated"] != true || m["user"].(map[string]any)["display_name"] != "Test User" ||
		m["user"].(map[string]any)["avatar_url"] != "https://i.scdn.co/image/avatar" {
		t.Errorf("status = %v", m)
	}

	w = h.do("POST", "/api/auth/logout", sid.Value)
	if w.Code != 200 || findCookie(w, "sid").MaxAge >= 0 {
		t.Errorf("logout = %d", w.Code)
	}
	if m := decode(t, h.do("GET", "/api/auth/status", sid.Value)); m["authenticated"] != false || m["user"] != nil {
		t.Errorf("status after logout = %v", m)
	}
}

func TestCallbackNotAllowlisted(t *testing.T) {
	h := newHarness(t)
	h.auth.client.userErr = spotify.ErrForbidden
	st := &http.Cookie{Name: "oauth_state", Value: "s1"}
	w := h.do("GET", "/api/auth/callback?code=c&state=s1", "", st)
	if !strings.Contains(w.Header().Get("Location"), "auth_error=not_allowlisted") {
		t.Errorf("redirect = %s", w.Header().Get("Location"))
	}
}

func TestNowPlaying(t *testing.T) {
	h := newHarness(t)
	sid := h.login(t)

	if w := h.do("GET", "/api/now-playing", ""); w.Code != 401 {
		t.Errorf("unauthenticated = %d", w.Code)
	}

	h.auth.client.playback = &spotify.Playback{}
	if m := decode(t, h.do("GET", "/api/now-playing", sid)); m["is_playing"] != false || m["item"] != nil {
		t.Errorf("nothing playing = %v", m)
	}

	h.auth.client.playback = &spotify.Playback{IsPlaying: true, Type: "episode"}
	if m := decode(t, h.do("GET", "/api/now-playing", sid)); m["type"] != "episode" || m["item"] != nil {
		t.Errorf("episode = %v", m)
	}

	h.auth.client.playback = &spotify.Playback{IsPlaying: true, Type: "track", ProgressMs: 45200,
		Track: &spotify.Track{Key: "0123456789abcdefghijkl", ID: "0123456789abcdefghijkl", Name: "アイドル", Artist: "YOASOBI", DurationMs: 213000}}
	m := decode(t, h.do("GET", "/api/now-playing", sid))
	tr := m["track"].(map[string]any)
	if m["type"] != "track" || m["progress_ms"].(float64) != 45200 || tr["key"] != "0123456789abcdefghijkl" || m["server_time_ms"].(float64) <= 0 {
		t.Errorf("track = %v", m)
	}
}

func TestNowPlayingRateLimited(t *testing.T) {
	h := newHarness(t)
	sid := h.login(t)
	h.auth.client.err = &spotify.RateLimitError{RetryAfter: 12 * time.Second}
	w := h.do("GET", "/api/now-playing", sid)
	if w.Code != 503 || decode(t, w)["retry_after_s"].(float64) != 12 {
		t.Errorf("rate limited = %d %s", w.Code, w.Body)
	}
}

func TestNowPlayingRevokedTokenDropsSession(t *testing.T) {
	h := newHarness(t)
	sid := h.login(t)
	h.auth.client.err = spotify.ErrUnauthorized
	if w := h.do("GET", "/api/now-playing", sid); w.Code != 401 {
		t.Errorf("revoked = %d", w.Code)
	}
	if _, err := h.sessions.Get(context.Background(), sid); !errors.Is(err, session.ErrNotFound) {
		t.Error("session should be deleted after refresh failure")
	}
}

func TestRefreshedTokenIsPersisted(t *testing.T) {
	h := newHarness(t)
	sid := h.login(t)
	h.auth.doRefresh = true
	h.auth.client.playback = &spotify.Playback{}
	h.do("GET", "/api/now-playing", sid)
	d, _ := h.sessions.Get(context.Background(), sid)
	if d.Token.AccessToken != "refreshed" {
		t.Errorf("token not persisted: %+v", d.Token)
	}
}

func TestLyricsSharedCacheAndTrustedMetadata(t *testing.T) {
	h := newHarness(t)
	alice, bob := h.login(t), h.login(t)
	key := "0123456789abcdefghijkl"
	h.auth.client.playback = &spotify.Playback{IsPlaying: true, Type: "track",
		Track: &spotify.Track{Key: key, ID: key, Name: "アイドル", Artist: "YOASOBI", Album: "アイドル", DurationMs: 213000}}
	h.do("GET", "/api/now-playing", alice)

	var wg sync.WaitGroup
	for _, sid := range []string{alice, bob, alice, bob} {
		wg.Add(1)
		go func(sid string) {
			defer wg.Done()
			// Query parameters must not override trusted metadata.
			w := h.do("GET", "/api/lyrics/"+key+"?name=evil&artist=evil", sid)
			if w.Code != 200 || decode(t, w)["status"] != "synced" {
				t.Errorf("lyrics = %d %s", w.Code, w.Body)
			}
		}(sid)
	}
	wg.Wait()
	if n := h.fetcher.calls.Load(); n != 1 {
		t.Errorf("LRCLIB fetched %d times, want 1", n)
	}
	if q := h.fetcher.last.Load().(lyrics.Query); q.Name != "アイドル" || q.Artist != "YOASOBI" || q.DurationMs != 213000 {
		t.Errorf("fetch used untrusted metadata: %+v", q)
	}
}

func TestLyricsMetadataFromSpotifyAndLocalKey(t *testing.T) {
	h := newHarness(t)
	sid := h.login(t)

	h.auth.client.track = &spotify.Track{Key: "abcdefghijklmnopqrstuv", Name: "Song", Artist: "A", DurationMs: 1000}
	if w := h.do("GET", "/api/lyrics/abcdefghijklmnopqrstuv", sid); w.Code != 200 {
		t.Errorf("spotify lookup = %d %s", w.Code, w.Body)
	}
	if q := h.fetcher.last.Load().(lyrics.Query); q.Name != "Song" {
		t.Errorf("q = %+v", q)
	}

	local := url.PathEscape("local:My Artist|AC/DC Song|180000")
	if w := h.do("GET", "/api/lyrics/"+local, sid); w.Code != 200 {
		t.Errorf("local key = %d %s", w.Code, w.Body)
	}
	if q := h.fetcher.last.Load().(lyrics.Query); q.Artist != "My Artist" || q.Name != "AC/DC Song" || q.DurationMs != 180000 {
		t.Errorf("local q = %+v", q)
	}

	h.auth.client.track = nil
	if w := h.do("GET", "/api/lyrics/zzzzzzzzzzzzzzzzzzzzzz", sid); w.Code != 404 {
		t.Errorf("unknown track = %d", w.Code)
	}
	if w := h.do("GET", "/api/lyrics/not-a-valid-key", sid); w.Code != 400 {
		t.Errorf("invalid key = %d", w.Code)
	}
}

func TestParseLocalKey(t *testing.T) {
	q, ok := parseLocalKey("local:|Title|5")
	if !ok || q.Artist != "" || q.Name != "Title" || q.DurationMs != 5 {
		t.Errorf("got %+v %v", q, ok)
	}
	if _, ok := parseLocalKey("local:nobar"); ok {
		t.Error("expected failure")
	}
}

func TestSearchIsPublicAndCached(t *testing.T) {
	h := newHarness(t)
	h.fetcher.hits = []lyrics.SearchHit{{Key: "lrclib:1", Title: "アイドル", Artist: "YOASOBI"}}

	w := h.do("GET", "/api/search?q="+url.QueryEscape("  YOASOBI   Idol "), "")
	if w.Code != 200 {
		t.Fatalf("search = %d %s", w.Code, w.Body)
	}
	res := decode(t, w)["results"].([]any)
	if len(res) != 1 || res[0].(map[string]any)["key"] != "lrclib:1" {
		t.Errorf("results = %v", res)
	}
	if q := h.fetcher.lastSearch.Load(); q != "yoasobi idol" {
		t.Errorf("query not normalized: %q", q)
	}
	h.do("GET", "/api/search?q=yoasobi+idol", "")
	if n := h.fetcher.searchCalls.Load(); n != 1 {
		t.Errorf("searched %d times, want 1 (cached)", n)
	}

	for _, q := range []string{"", "a", "   b  ", strings.Repeat("x", 101)} {
		if w := h.do("GET", "/api/search?q="+url.QueryEscape(q), ""); w.Code != 400 {
			t.Errorf("q=%q: %d", q, w.Code)
		}
	}

	h.fetcher.searchErr = errors.New("lrclib down")
	if w := h.do("GET", "/api/search?q=other", ""); w.Code != 502 {
		t.Errorf("upstream error = %d", w.Code)
	}
}

func TestLyricsLRCLIBKeyNeedsNoSession(t *testing.T) {
	h := newHarness(t)
	w := h.do("GET", "/api/lyrics/lrclib:123", "")
	if w.Code != 200 || decode(t, w)["key"] != "lrclib:123" {
		t.Fatalf("lrclib key = %d %s", w.Code, w.Body)
	}
	if id := h.fetcher.lastID.Load(); id != 123 {
		t.Errorf("fetched id %d", id)
	}
	// Spotify and local keys still need a login.
	if w := h.do("GET", "/api/lyrics/abcdefghijklmnopqrstuv", ""); w.Code != 401 {
		t.Errorf("spotify key without session = %d", w.Code)
	}
	for _, k := range []string{"lrclib:0", "lrclib:abc", "lrclib:0123", "lrclib:1234567890123456789"} {
		if w := h.do("GET", "/api/lyrics/"+k, ""); w.Code != 401 {
			t.Errorf("%s = %d, want 401 (not a public key)", k, w.Code)
		}
	}
}
