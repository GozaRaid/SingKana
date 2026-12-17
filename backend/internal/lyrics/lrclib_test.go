package lyrics

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

type fakeLRCLIB struct {
	get    func(w http.ResponseWriter, r *http.Request)
	search func(w http.ResponseWriter, r *http.Request)
	calls  atomic.Int32
	ua     atomic.Value
}

func (f *fakeLRCLIB) server(t *testing.T) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.calls.Add(1)
		f.ua.Store(r.Header.Get("User-Agent"))
		switch r.URL.Path {
		case "/api/get":
			if f.get == nil {
				http.NotFound(w, r)
				return
			}
			f.get(w, r)
		case "/api/search":
			if f.search == nil {
				_, _ = w.Write([]byte("[]"))
				return
			}
			f.search(w, r)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func TestFindGetHit(t *testing.T) {
	f := &fakeLRCLIB{get: func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("track_name") != "アイドル" || q.Get("artist_name") != "YOASOBI" || q.Get("duration") != "213" || q.Get("album_name") != "アイドル" {
			t.Errorf("bad query: %v", q)
		}
		writeJSON(w, Record{ID: 1, TrackName: "アイドル", Duration: 213, SyncedLyrics: "[00:01.00]a"})
	}}
	srv := f.server(t)
	c := NewClient(srv.URL, "TestAgent/1.0", nil)
	rec, err := c.Find(context.Background(), Query{Name: "アイドル", Artist: "YOASOBI", Album: "アイドル", DurationMs: 213000})
	if err != nil || rec == nil || rec.ID != 1 {
		t.Fatalf("rec=%+v err=%v", rec, err)
	}
	if f.calls.Load() != 1 {
		t.Errorf("expected 1 call, got %d", f.calls.Load())
	}
	if f.ua.Load() != "TestAgent/1.0" {
		t.Errorf("User-Agent not sent: %v", f.ua.Load())
	}
}

func TestFindGet404FallsBackToSearch(t *testing.T) {
	f := &fakeLRCLIB{search: func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("track_name") != "紅蓮華" || q.Get("artist_name") != "LiSA" {
			t.Errorf("search used uncleaned values: %v", q)
		}
		writeJSON(w, []Record{
			{ID: 10, Duration: 240, SyncedLyrics: "[00:01.00]too long"},         // 5 s off
			{ID: 11, Duration: 236, PlainLyrics: "plain only"},                  // within, plain
			{ID: 12, Duration: 233.5, SyncedLyrics: "[00:01.00]synced, within"}, // within, synced
		})
	}}
	srv := f.server(t)
	c := NewClient(srv.URL, "ua", nil)
	rec, err := c.Find(context.Background(), Query{Name: "紅蓮華 - TV Size", Artist: "LiSA, Other", DurationMs: 235000})
	if err != nil || rec == nil || rec.ID != 12 {
		t.Fatalf("expected record 12, got %+v (err %v)", rec, err)
	}
}

func TestFindFreeTextSearchAndNotFound(t *testing.T) {
	var sawQ atomic.Bool
	f := &fakeLRCLIB{search: func(w http.ResponseWriter, r *http.Request) {
		if q := r.URL.Query().Get("q"); q != "" {
			sawQ.Store(true)
			if q != "Artist Song" {
				t.Errorf("q = %q", q)
			}
			writeJSON(w, []Record{{ID: 20, Duration: 100, SyncedLyrics: "[00:01.00]x"}}) // wrong duration
			return
		}
		_, _ = w.Write([]byte("[]"))
	}}
	srv := f.server(t)
	c := NewClient(srv.URL, "ua", nil)
	rec, err := c.Find(context.Background(), Query{Name: "Song", Artist: "Artist", DurationMs: 200000})
	if err != nil || rec != nil {
		t.Fatalf("expected not found, got %+v (err %v)", rec, err)
	}
	if !sawQ.Load() {
		t.Error("free-text search was not attempted")
	}
	if Build("k", rec).Status != StatusNotFound {
		t.Error("nil record should build not_found")
	}
}

func TestFindInstrumental(t *testing.T) {
	f := &fakeLRCLIB{get: func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, Record{ID: 30, Duration: 180, Instrumental: true})
	}}
	srv := f.server(t)
	c := NewClient(srv.URL, "ua", nil)
	rec, err := c.Find(context.Background(), Query{Name: "Inst", Artist: "A", DurationMs: 180000})
	if err != nil || rec == nil {
		t.Fatalf("rec=%v err=%v", rec, err)
	}
	if res := Build("k", rec); res.Status != StatusInstrumental || len(res.Lines) != 0 {
		t.Errorf("got %+v", res)
	}
}

func TestFindServerError(t *testing.T) {
	f := &fakeLRCLIB{get: func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}}
	srv := f.server(t)
	c := NewClient(srv.URL, "ua", nil)
	if _, err := c.Find(context.Background(), Query{Name: "x", Artist: "y"}); err == nil {
		t.Error("expected error on 500")
	}
}
