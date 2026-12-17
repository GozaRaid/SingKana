// Package session stores logged-in users' Spotify tokens in Redis. The
// browser cookie holds only a random opaque ID; the token is encrypted with
// AES-GCM before it reaches Redis.
package session

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/oauth2"
)

// ErrNotFound is returned when the session does not exist or is unreadable.
var ErrNotFound = errors.New("session not found")

// TTL is the session lifetime, renewed on activity.
const TTL = 30 * 24 * time.Hour

// Data is what a session holds.
type Data struct {
	Token       *oauth2.Token `json:"token"`
	UserID      string        `json:"user_id"`
	DisplayName string        `json:"display_name"`
	AvatarURL   string        `json:"avatar_url,omitempty"`
}

// Store is a Redis-backed session store.
type Store struct {
	rdb    redis.Cmdable
	cipher *Cipher
	secret []byte
	ttl    time.Duration
}

// NewStore creates a store. encKey (32 bytes) encrypts the session data;
// secret keys the HMAC that turns session IDs into Redis keys, so a leaked
// Redis dump contains no usable session IDs.
func NewStore(rdb redis.Cmdable, encKey, secret []byte) (*Store, error) {
	c, err := NewCipher(encKey)
	if err != nil {
		return nil, err
	}
	if len(secret) == 0 {
		return nil, errors.New("session: secret is required")
	}
	return &Store{rdb: rdb, cipher: c, secret: secret, ttl: TTL}, nil
}

// NewID returns a random 256-bit session ID, base64url-encoded.
func NewID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// ValidID reports whether s looks like an ID produced by NewID.
func ValidID(s string) bool {
	b, err := base64.RawURLEncoding.DecodeString(s)
	return err == nil && len(b) == 32
}

func (s *Store) key(sid string) string {
	m := hmac.New(sha256.New, s.secret)
	m.Write([]byte(sid))
	return "session:" + hex.EncodeToString(m.Sum(nil))
}

// Create stores a new session and returns its ID.
func (s *Store) Create(ctx context.Context, d *Data) (string, error) {
	sid, err := NewID()
	if err != nil {
		return "", err
	}
	if err := s.Save(ctx, sid, d); err != nil {
		return "", err
	}
	return sid, nil
}

// Save writes the session and resets its TTL.
func (s *Store) Save(ctx context.Context, sid string, d *Data) error {
	plain, err := json.Marshal(d)
	if err != nil {
		return err
	}
	key := s.key(sid)
	enc, err := s.cipher.Seal(plain, []byte(key))
	if err != nil {
		return err
	}
	return s.rdb.Set(ctx, key, enc, s.ttl).Err()
}

// Get loads the session and renews its TTL.
func (s *Store) Get(ctx context.Context, sid string) (*Data, error) {
	if !ValidID(sid) {
		return nil, ErrNotFound
	}
	key := s.key(sid)
	enc, err := s.rdb.GetEx(ctx, key, s.ttl).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	plain, err := s.cipher.Open(enc, []byte(key))
	if err != nil {
		// Wrong key (e.g. TOKEN_ENC_KEY rotated) or tampering: drop it.
		_ = s.rdb.Del(ctx, key).Err()
		return nil, ErrNotFound
	}
	var d Data
	if err := json.Unmarshal(plain, &d); err != nil || d.Token == nil {
		_ = s.rdb.Del(ctx, key).Err()
		return nil, ErrNotFound
	}
	return &d, nil
}

// Delete removes the session.
func (s *Store) Delete(ctx context.Context, sid string) error {
	if !ValidID(sid) {
		return nil
	}
	return s.rdb.Del(ctx, s.key(sid)).Err()
}
