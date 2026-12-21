import type { AuthStatus, Lyrics, NowPlaying, NowPlayingSample, SearchHit } from "./types";

/** An HTTP error from the backend. */
export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string | null,
    /** Seconds to wait before polling again (503 from a Spotify rate limit). */
    readonly retryAfterS: number | null = null,
  ) {
    super(`API ${status}${code ? ` ${code}` : ""}`);
    this.name = "ApiError";
  }
}

export const isUnauthorized = (e: unknown): boolean =>
  e instanceof ApiError && e.status === 401;

async function toApiError(res: Response): Promise<ApiError> {
  let body: { error?: string; retry_after_s?: number } = {};
  try {
    body = await res.json();
  } catch {
    // Non-JSON error body (e.g. proxy error page).
  }
  let retry = typeof body.retry_after_s === "number" ? body.retry_after_s : null;
  if (retry === null && res.status === 503) {
    const h = Number(res.headers.get("Retry-After"));
    if (Number.isFinite(h) && h > 0) retry = h;
  }
  return new ApiError(res.status, body.error ?? null, retry);
}

async function getJSON<T>(path: string, signal?: AbortSignal): Promise<T> {
  const res = await fetch(path, {
    signal,
    credentials: "same-origin",
    cache: "no-store",
    headers: { Accept: "application/json" },
  });
  if (!res.ok) throw await toApiError(res);
  return (await res.json()) as T;
}

export function fetchAuthStatus(signal?: AbortSignal): Promise<AuthStatus> {
  return getJSON<AuthStatus>("/api/auth/status", signal);
}

export async function logout(): Promise<void> {
  const res = await fetch("/api/auth/logout", { method: "POST", credentials: "same-origin" });
  if (!res.ok && res.status !== 401) throw await toApiError(res);
}

/** Fetches now-playing and records the request's round trip for clock sync. */
export async function fetchNowPlaying(signal?: AbortSignal): Promise<NowPlayingSample> {
  const start = performance.now();
  const data = await getJSON<NowPlaying>("/api/now-playing", signal);
  const receivedAt = performance.now();
  return { ...data, rttMs: receivedAt - start, receivedAt };
}

export function fetchLyrics(key: string, signal?: AbortSignal): Promise<Lyrics> {
  return getJSON<Lyrics>(`/api/lyrics/${encodeURIComponent(key)}`, signal);
}

export const LOGIN_URL = "/api/auth/login";

/** Free-text song search (title, artist or keywords). Needs no login. */
export async function searchSongs(query: string, signal?: AbortSignal): Promise<SearchHit[]> {
  const res = await getJSON<{ results: SearchHit[] }>(`/api/search?q=${encodeURIComponent(query)}`, signal);
  return res.results;
}

/** Shortest query the backend accepts, in characters. */
export const MIN_SEARCH_LENGTH = 2;
