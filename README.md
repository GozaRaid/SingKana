# SingKana

Synced, karaoke-style lyrics for Japanese songs, with romaji, hiragana readings and furigana. Anyone can search for a song and read its lyrics without an account. Connecting Spotify is optional and adds live sync with the song you're playing.

Public endpoints (no login): `GET /api/search?q=` (song search on LRCLIB, 2–100 characters) and `GET /api/lyrics/lrclib:{id}` (lyrics of a search result). Spotify and local-file keys on `/api/lyrics/:key` still need a session.

- **Backend:** Go + Gin (`backend/`). Handles Spotify OAuth, now-playing, LRCLIB lookup, transliteration, and Redis sessions and cache.
- **Frontend:** Next.js 16 + Tailwind v4 + shadcn/ui + TanStack Query (`frontend/`). Proxies `/api/*` to the backend, so the browser only talks to one origin.
- **Infra:** Docker Compose with `dev` and `prod` profiles, and Redis 7.

## 1. Spotify dashboard setup

1. Create an app at <https://developer.spotify.com/dashboard>.
2. Under **Redirect URIs**, add both:
   - `http://127.0.0.1:3000/api/auth/callback` (local; Spotify does not accept `localhost`)
   - `https://<your-domain>/api/auth/callback` (production)
3. Copy the Client ID and Client Secret into `.env`.

## 2. Configure

```bash
cp .env.example .env
openssl rand -hex 32   # paste into SESSION_SECRET & TOKEN_ENC_KEY
```

| Variable               | Purpose                                                                         |
| ---------------------- | ------------------------------------------------------------------------------- |
| `APP_ENV`              | `dev` or `prod`. `prod` sets `Secure` cookies, JSON logs and Gin release mode   |
| `PUBLIC_BASE_URL`      | Where the browser is sent after login                                           |
| `SPOTIFY_REDIRECT_URI` | Must exactly match a URI registered in the dashboard                            |
| `REDIS_URL`            | `redis://redis:6379/0` inside Compose                                           |
| `SESSION_SECRET`       | HMAC key that maps session IDs to Redis keys (a Redis dump holds no usable IDs) |
| `TOKEN_ENC_KEY`        | AES-256-GCM key for the Spotify tokens stored in Redis                          |
| `TRUST_PROXY`          | `true` behind a reverse proxy: the client IP is read from `X-Forwarded-For`     |
| `LRCLIB_USER_AGENT`    | Sent with every LRCLIB request; put your repo URL in it                         |
| `LOG_LEVEL`            | Optional, `debug` to log every poll                                             |

The backend refuses to start, and lists every problem, if a required variable is missing or invalid.

## 3. Run

```bash
docker compose --profile dev up
```

Open <http://127.0.0.1:3000>

Run the frontend without Docker (backend on port 8080):

```bash
cd frontend && npm install && BACKEND_INTERNAL_URL=http://127.0.0.1:8080 npm run dev
```

Run without Docker (needs a local Redis):

```bash
cd backend && set -a && . ../.env && set +a && REDIS_URL=redis://127.0.0.1:6379/0 go run .
```
