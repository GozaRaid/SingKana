package lyrics

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

type fakeLRCLIB struct {
	get    func(w http.ResponseWriter, r *http.Request)
	search func(w http.ResponseWriter, r *http.Request)
	byID   func(w http.ResponseWriter, r *http.Request, id string)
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
			if id, ok := strings.CutPrefix(r.URL.Path, "/api/get/"); ok && f.byID != nil {
				f.byID(w, r, id)
				return
			}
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

func TestGetByID(t *testing.T) {
	f := &fakeLRCLIB{byID: func(w http.ResponseWriter, r *http.Request, id string) {
		if id != "42" {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, Record{ID: 42, TrackName: "夜に駆ける", ArtistName: "YOASOBI", Duration: 261.5, SyncedLyrics: "[00:01.00]沈むように"})
	}}
	srv := f.server(t)
	fe := NewFetcher(NewClient(srv.URL, "T", nil))

	res, err := fe.FetchByID(context.Background(), "lrclib:42", 42)
	if err != nil || res.Status != StatusSynced || res.Meta == nil {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	if res.Meta.Title != "夜に駆ける" || res.Meta.Artist != "YOASOBI" || res.Meta.DurationMs != 261500 {
		t.Errorf("meta = %+v", res.Meta)
	}

	res, err = fe.FetchByID(context.Background(), "lrclib:7", 7)
	if err != nil || res.Status != StatusNotFound || res.Meta != nil {
		t.Fatalf("missing id: res=%+v err=%v", res, err)
	}
}

func TestSearchHits(t *testing.T) {
	f := &fakeLRCLIB{search: func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") != "yoasobi idol" {
			t.Errorf("q = %q", r.URL.Query().Get("q"))
		}
		writeJSON(w, []Record{
			{ID: 1, TrackName: "アイドル", ArtistName: "YOASOBI", Duration: 213, PlainLyrics: "無敵の笑顔"},
			{ID: 2, TrackName: "アイドル", ArtistName: "yoasobi", Duration: 213.4, SyncedLyrics: "[00:01.00]無敵の笑顔"},
			{ID: 3, TrackName: "Empty", ArtistName: "X", Duration: 100},
			{ID: 4, TrackName: "Idol (English)", ArtistName: "YOASOBI", Duration: 213, SyncedLyrics: "[00:01.00]Smile"},
			{ID: 5, TrackName: "Interlude", ArtistName: "Y", Duration: 60, Instrumental: true},
		})
	}}
	srv := f.server(t)
	hits, err := NewFetcher(NewClient(srv.URL, "T", nil)).Search(context.Background(), "yoasobi idol")
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 3 {
		t.Fatalf("hits = %+v", hits)
	}
	if hits[0].Key != "lrclib:2" || !hits[0].Synced || !hits[0].IsJapanese {
		t.Errorf("duplicate should collapse to the synced record: %+v", hits[0])
	}
	if hits[1].Key != "lrclib:4" || hits[1].IsJapanese {
		t.Errorf("hits[1] = %+v", hits[1])
	}
	// Japanese results move ahead of others.
	f.search = func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, []Record{
			{ID: 10, TrackName: "Idol", ArtistName: "YOASOBI", Duration: 213, SyncedLyrics: "[00:01.00]Smile"},
			{ID: 11, TrackName: "アイドル", ArtistName: "YOASOBI", Duration: 213, SyncedLyrics: "[00:01.00]無敵の笑顔"},
		})
	}
	jp, _ := NewFetcher(NewClient(srv.URL, "T", nil)).Search(context.Background(), "yoasobi idol")
	if len(jp) != 2 || jp[0].Key != "lrclib:11" {
		t.Errorf("japanese first: %+v", jp)
	}
	if hits[2].Key != "lrclib:5" || !hits[2].Instrumental {
		t.Errorf("hits[2] = %+v", hits[2])
	}
}
