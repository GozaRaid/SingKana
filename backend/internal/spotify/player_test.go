package spotify

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func testAuth(t *testing.T, h http.HandlerFunc) *Auth {
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	a := NewAuth("id", "secret", "http://127.0.0.1:3000/api/auth/callback")
	a.apiBaseURL = srv.URL + "/v1/"
	a.config.Endpoint.TokenURL = srv.URL + "/api/token"
	return a
}

func validToken() *oauth2.Token {
	return &oauth2.Token{AccessToken: "access", RefreshToken: "refresh", Expiry: time.Now().Add(time.Hour)}
}

func TestCurrentlyPlayingTrack(t *testing.T) {
	a := testAuth(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer access" {
			t.Errorf("missing bearer token")
		}
		if r.URL.Query().Get("additional_types") != "track,episode" {
			t.Errorf("additional_types missing: %s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`{"is_playing":true,"progress_ms":45200,"currently_playing_type":"track",
			"item":{"id":"abc123","name":"アイドル","duration_ms":213000,"is_local":false,
			"artists":[{"name":"YOASOBI"},{"name":"Other"}],
			"album":{"name":"アイドル","images":[{"url":"small","width":64},{"url":"big","width":640}]}}}`))
	})
	pb, err := a.NewClient(context.Background(), validToken(), nil).CurrentlyPlaying(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	tr := pb.Track
	if !pb.IsPlaying || pb.Type != "track" || pb.ProgressMs != 45200 || tr == nil {
		t.Fatalf("got %+v", pb)
	}
	if tr.Key != "abc123" || tr.Artist != "YOASOBI, Other" || tr.AlbumArt != "big" || tr.DurationMs != 213000 {
		t.Errorf("track = %+v", tr)
	}
}

func TestCurrentlyPlayingLocalEpisodeNothing(t *testing.T) {
	var body string
	var status int
	a := testAuth(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	})
	c := a.NewClient(context.Background(), validToken(), nil)

	status, body = 200, `{"is_playing":true,"progress_ms":1,"currently_playing_type":"track",
		"item":{"id":null,"name":"Song","duration_ms":1000,"is_local":true,"artists":[{"name":"Me"}],"album":{"name":"","images":[]}}}`
	pb, err := c.CurrentlyPlaying(context.Background())
	if err != nil || pb.Track.Key != "local:Me|Song|1000" || pb.Track.ID != "" {
		t.Errorf("local: %+v %v", pb, err)
	}

	status, body = 200, `{"is_playing":true,"progress_ms":1,"currently_playing_type":"episode","item":null}`
	pb, err = c.CurrentlyPlaying(context.Background())
	if err != nil || pb.Type != "episode" || pb.Track != nil {
		t.Errorf("episode: %+v %v", pb, err)
	}

	status, body = 204, ``
	pb, err = c.CurrentlyPlaying(context.Background())
	if err != nil || pb.Type != "" || pb.IsPlaying {
		t.Errorf("nothing: %+v %v", pb, err)
	}
}

func TestCurrentlyPlayingRateLimitAndUnauthorized(t *testing.T) {
	status := 429
	a := testAuth(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "7")
		w.WriteHeader(status)
	})
	c := a.NewClient(context.Background(), validToken(), nil)
	_, err := c.CurrentlyPlaying(context.Background())
	var rl *RateLimitError
	if !errors.As(err, &rl) || rl.RetryAfter != 7*time.Second {
		t.Errorf("expected 7s rate limit, got %v", err)
	}
	status = 401
	if _, err := c.CurrentlyPlaying(context.Background()); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("expected ErrUnauthorized, got %v", err)
	}
}

func TestTokenRefreshWriteBack(t *testing.T) {
	a := testAuth(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/token":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"new-access","token_type":"Bearer","expires_in":3600}`))
		default:
			if r.Header.Get("Authorization") != "Bearer new-access" {
				t.Errorf("refreshed token not used: %q", r.Header.Get("Authorization"))
			}
			w.WriteHeader(204)
		}
	})
	expired := &oauth2.Token{AccessToken: "old", RefreshToken: "refresh", Expiry: time.Now().Add(-time.Minute)}
	var saved *oauth2.Token
	c := a.NewClient(context.Background(), expired, func(t *oauth2.Token) { saved = t })
	if _, err := c.CurrentlyPlaying(context.Background()); err != nil {
		t.Fatal(err)
	}
	if saved == nil || saved.AccessToken != "new-access" || saved.RefreshToken != "refresh" {
		t.Errorf("refreshed token not written back correctly: %+v", saved)
	}
}

func TestRevokedRefreshTokenIsUnauthorized(t *testing.T) {
	a := testAuth(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(400)
		_, _ = w.Write([]byte(`{"error":"invalid_grant","error_description":"Refresh token revoked"}`))
	})
	expired := &oauth2.Token{AccessToken: "old", RefreshToken: "revoked", Expiry: time.Now().Add(-time.Minute)}
	_, err := a.NewClient(context.Background(), expired, nil).CurrentlyPlaying(context.Background())
	if !errors.Is(err, ErrUnauthorized) {
		t.Errorf("expected ErrUnauthorized, got %v", err)
	}
}
