// Package spotify wraps the Spotify Web API: the OAuth flow, per-user
// clients whose refreshed tokens are written back to the session store,
// and the currently-playing endpoint.
package spotify

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"sync"
	"time"

	spotifyapi "github.com/zmb3/spotify/v2"
	spotifyauth "github.com/zmb3/spotify/v2/auth"
	"golang.org/x/oauth2"
)

// Scopes requested at login (read-only).
var Scopes = []string{spotifyauth.ScopeUserReadCurrentlyPlaying, spotifyauth.ScopeUserReadPlaybackState}

// ErrUnauthorized means the user's token is revoked/invalid and cannot be
// refreshed: the session must be dropped and the user must log in again.
var ErrUnauthorized = errors.New("spotify: unauthorized")

// ErrForbidden is returned for 403s, typically a user who is not on the
// app's allowlist while the app is in Spotify Development Mode.
var ErrForbidden = errors.New("spotify: forbidden")

// ErrNotFound is returned when a requested Spotify object does not exist.
var ErrNotFound = errors.New("spotify: not found")

// RateLimitError means Spotify answered 429.
type RateLimitError struct{ RetryAfter time.Duration }

func (e *RateLimitError) Error() string {
	return "spotify: rate limited, retry after " + e.RetryAfter.String()
}

// Auth holds the OAuth configuration.
type Auth struct {
	authenticator *spotifyauth.Authenticator
	config        *oauth2.Config
	apiBaseURL    string // overridable in tests
}

// NewAuth creates the OAuth configuration.
func NewAuth(clientID, clientSecret, redirectURL string) *Auth {
	return &Auth{
		authenticator: spotifyauth.New(
			spotifyauth.WithClientID(clientID),
			spotifyauth.WithClientSecret(clientSecret),
			spotifyauth.WithRedirectURL(redirectURL),
			spotifyauth.WithScopes(Scopes...),
		),
		config: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Scopes:       Scopes,
			Endpoint: oauth2.Endpoint{
				AuthURL:   spotifyauth.AuthURL,
				TokenURL:  spotifyauth.TokenURL,
				AuthStyle: oauth2.AuthStyleInHeader,
			},
		},
		apiBaseURL: "https://api.spotify.com/v1/",
	}
}

// AuthURL returns the Spotify consent URL for the given state.
func (a *Auth) AuthURL(state string) string { return a.authenticator.AuthURL(state) }

// Exchange trades an authorization code for a token.
func (a *Auth) Exchange(ctx context.Context, code string) (*oauth2.Token, error) {
	return a.authenticator.Exchange(ctx, code)
}

// NewClient returns a Spotify client for one user. onRefresh is called with
// the new token whenever it is refreshed, so the caller can persist it.
func (a *Auth) NewClient(ctx context.Context, tok *oauth2.Token, onRefresh func(*oauth2.Token)) *Client {
	ts := &notifyingSource{
		src:       oauth2.ReuseTokenSource(tok, a.config.TokenSource(ctx, tok)),
		last:      tok.AccessToken,
		onRefresh: onRefresh,
	}
	httpClient := &http.Client{
		Timeout:   10 * time.Second,
		Transport: &oauth2.Transport{Source: ts, Base: http.DefaultTransport},
	}
	return &Client{
		http:    httpClient,
		api:     spotifyapi.New(httpClient, spotifyapi.WithBaseURL(a.apiBaseURL)),
		baseURL: a.apiBaseURL,
	}
}

// notifyingSource reports token changes (refreshes) to a callback.
type notifyingSource struct {
	mu        sync.Mutex
	src       oauth2.TokenSource
	last      string
	onRefresh func(*oauth2.Token)
}

func (s *notifyingSource) Token() (*oauth2.Token, error) {
	t, err := s.src.Token()
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	changed := t.AccessToken != s.last
	s.last = t.AccessToken
	s.mu.Unlock()
	if changed && s.onRefresh != nil {
		s.onRefresh(t)
	}
	return t, nil
}

// classify maps transport/API errors to ErrUnauthorized / RateLimitError.
func classify(err error) error {
	if err == nil {
		return nil
	}
	var re *oauth2.RetrieveError
	if errors.As(err, &re) {
		// invalid_grant & co: the refresh token is revoked or invalid.
		if re.Response != nil && re.Response.StatusCode >= 400 && re.Response.StatusCode < 500 {
			return ErrUnauthorized
		}
		return err
	}
	var se spotifyapi.Error
	if errors.As(err, &se) {
		switch se.Status {
		case http.StatusUnauthorized:
			return ErrUnauthorized
		case http.StatusForbidden:
			return ErrForbidden
		case http.StatusNotFound, http.StatusBadRequest:
			return ErrNotFound
		case http.StatusTooManyRequests:
			return &RateLimitError{RetryAfter: 5 * time.Second}
		}
	}
	return err
}

func parseRetryAfter(v string) time.Duration {
	if n, err := strconv.Atoi(v); err == nil && n >= 0 {
		return time.Duration(n) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 5 * time.Second
}
