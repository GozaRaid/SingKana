package handlers

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"

	"github.com/singkana/backend/internal/session"
	"github.com/singkana/backend/internal/spotify"
)

const (
	sessionCookie = "sid"
	stateCookie   = "oauth_state"
	stateTTL      = 10 * time.Minute
	ctxSID        = "sid"
	ctxSession    = "session"
)

func (s *Server) setCookie(c *gin.Context, name, value, path string, maxAge time.Duration) {
	ck := &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		HttpOnly: true,
		Secure:   s.d.SecureCookies,
		SameSite: http.SameSiteLaxMode,
	}
	if maxAge < 0 {
		ck.MaxAge = -1
	} else {
		ck.MaxAge = int(maxAge.Seconds())
	}
	http.SetCookie(c.Writer, ck)
}

func (s *Server) clearSessionCookie(c *gin.Context) {
	s.setCookie(c, sessionCookie, "", "/", -1)
}

// redirectHome sends the browser back to the app: to the live Spotify
// lyrics after a login, or to the home page with an error.
func (s *Server) redirectHome(c *gin.Context, authError string) {
	target := s.d.PublicBaseURL + "/spotify"
	if authError != "" {
		target = s.d.PublicBaseURL + "/?auth_error=" + url.QueryEscape(authError)
	}
	c.Redirect(http.StatusFound, target)
}

// GET /api/auth/login
func (s *Server) login(c *gin.Context) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	state := base64.RawURLEncoding.EncodeToString(b)
	s.setCookie(c, stateCookie, state, "/api/auth", stateTTL)
	c.Redirect(http.StatusFound, s.d.Auth.AuthURL(state))
}

// GET /api/auth/callback
func (s *Server) callback(c *gin.Context) {
	cookieState, _ := c.Cookie(stateCookie)
	s.setCookie(c, stateCookie, "", "/api/auth", -1) // one-shot
	state := c.Query("state")
	if cookieState == "" || state == "" || subtle.ConstantTimeCompare([]byte(cookieState), []byte(state)) != 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_state"})
		return
	}
	if e := c.Query("error"); e != "" {
		s.redirectHome(c, e) // e.g. access_denied
		return
	}
	code := c.Query("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing_code"})
		return
	}

	ctx := c.Request.Context()
	tok, err := s.d.Auth.Exchange(ctx, code)
	if err != nil {
		s.d.Logger.Warn("oauth code exchange failed", "err", err)
		s.redirectHome(c, "exchange_failed")
		return
	}
	data := &session.Data{Token: tok}
	client := s.d.Auth.Client(ctx, tok, func(t *oauth2.Token) { data.Token = t })
	id, name, avatar, err := client.CurrentUser(ctx)
	switch {
	case errors.Is(err, spotify.ErrForbidden):
		// Development Mode: the user is not on the app's allowlist.
		s.redirectHome(c, "not_allowlisted")
		return
	case err != nil:
		s.d.Logger.Warn("fetching spotify profile failed", "err", err)
		s.redirectHome(c, "profile_failed")
		return
	}
	data.UserID, data.DisplayName, data.AvatarURL = id, name, avatar

	sid, err := s.d.Sessions.Create(ctx, data)
	if err != nil {
		s.d.Logger.Error("creating session failed", "err", err)
		s.redirectHome(c, "session_failed")
		return
	}
	s.setCookie(c, sessionCookie, sid, "/", session.TTL)
	s.d.Logger.Info("user logged in")
	s.redirectHome(c, "")
}

// GET /api/auth/status
func (s *Server) status(c *gin.Context) {
	sid, _ := c.Cookie(sessionCookie)
	if sid == "" {
		c.JSON(http.StatusOK, gin.H{"authenticated": false, "user": nil})
		return
	}
	d, err := s.d.Sessions.Get(c.Request.Context(), sid)
	if errors.Is(err, session.ErrNotFound) {
		s.clearSessionCookie(c)
		c.JSON(http.StatusOK, gin.H{"authenticated": false, "user": nil})
		return
	}
	if err != nil {
		s.d.Logger.Error("loading session failed", "err", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "session_store_unavailable"})
		return
	}
	s.refreshSessionCookie(c, sid)
	c.JSON(http.StatusOK, gin.H{"authenticated": true, "user": gin.H{"display_name": d.DisplayName, "avatar_url": d.AvatarURL}})
}

// POST /api/auth/logout
func (s *Server) logout(c *gin.Context) {
	if sid, _ := c.Cookie(sessionCookie); sid != "" {
		if err := s.d.Sessions.Delete(c.Request.Context(), sid); err != nil {
			s.d.Logger.Warn("deleting session failed", "err", err)
		}
	}
	s.clearSessionCookie(c)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// refreshSessionCookie extends the cookie lifetime along with the Redis TTL.
func (s *Server) refreshSessionCookie(c *gin.Context, sid string) {
	s.setCookie(c, sessionCookie, sid, "/", session.TTL)
}

// requireSession loads the session or answers 401.
func (s *Server) requireSession(c *gin.Context) {
	sid, _ := c.Cookie(sessionCookie)
	if sid == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthenticated"})
		return
	}
	d, err := s.d.Sessions.Get(c.Request.Context(), sid)
	if errors.Is(err, session.ErrNotFound) {
		s.clearSessionCookie(c)
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthenticated"})
		return
	}
	if err != nil {
		s.d.Logger.Error("loading session failed", "err", err)
		c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "session_store_unavailable"})
		return
	}
	c.Set(ctxSID, sid)
	c.Set(ctxSession, d)
	c.Next()
}

// spotifyClient builds the user's client; refreshed tokens are persisted.
func (s *Server) spotifyClient(c *gin.Context) SpotifyClient {
	sid := c.GetString(ctxSID)
	d := c.MustGet(ctxSession).(*session.Data)
	return s.d.Auth.Client(c.Request.Context(), d.Token, func(t *oauth2.Token) {
		d.Token = t
		ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), 3*time.Second)
		defer cancel()
		if err := s.d.Sessions.Save(ctx, sid, d); err != nil {
			s.d.Logger.Warn("persisting refreshed token failed", "err", err)
		}
	})
}

// handleSpotifyError writes the response for a Spotify error. It returns
// false if err is nil.
func (s *Server) handleSpotifyError(c *gin.Context, err error) bool {
	if err == nil {
		return false
	}
	var rl *spotify.RateLimitError
	switch {
	case errors.Is(err, spotify.ErrUnauthorized):
		// Revoked or invalid refresh token: drop the session.
		if sid := c.GetString(ctxSID); sid != "" {
			_ = s.d.Sessions.Delete(c.Request.Context(), sid)
		}
		s.clearSessionCookie(c)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthenticated"})
	case errors.As(err, &rl):
		secs := int(rl.RetryAfter.Round(time.Second).Seconds())
		if secs < 1 {
			secs = 1
		}
		c.Header("Retry-After", itoa(secs))
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "spotify_rate_limited", "retry_after_s": secs})
	case errors.Is(err, spotify.ErrForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": "spotify_forbidden"})
	case errors.Is(err, context.Canceled):
		c.Status(499)
	default:
		s.d.Logger.Warn("spotify request failed", "err", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "spotify_unavailable"})
	}
	return true
}
