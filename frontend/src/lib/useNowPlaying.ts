"use client";

import { useEffect, useSyncExternalStore } from "react";
import { type Query, useQuery } from "@tanstack/react-query";
import { ApiError, fetchNowPlaying } from "./api";
import { queryKeys } from "./queries";
import type { NowPlayingSample } from "./types";

export const POLL_PLAYING_MS = 3_000;
export const POLL_IDLE_MS = 10_000;
/** Extra delay after the predicted end of a track before polling. */
const TRACK_END_SLACK_MS = 400;

// ---- tab visibility ----

function subscribeVisibility(fn: () => void) {
  document.addEventListener("visibilitychange", fn);
  return () => document.removeEventListener("visibilitychange", fn);
}

export function usePageVisible(): boolean {
  return useSyncExternalStore(
    subscribeVisibility,
    () => document.visibilityState === "visible",
    () => true,
  );
}

// ---- backoff ----

/** Milliseconds left of a Spotify rate-limit backoff, or 0. */
export function backoffRemainingMs(
  error: unknown,
  errorUpdatedAt: number,
  now: number = Date.now(),
): number {
  if (!(error instanceof ApiError) || error.status !== 503 || !error.retryAfterS) return 0;
  return Math.max(0, errorUpdatedAt + error.retryAfterS * 1000 - now);
}

/** Polling interval for the current state (see spec §F.2). */
export function pollInterval(
  data: NowPlayingSample | undefined,
  visible: boolean,
  backoffMs: number,
): number {
  if (backoffMs > 0) return backoffMs;
  if (!visible || !data?.is_playing) return POLL_IDLE_MS;
  return POLL_PLAYING_MS;
}

type NPQuery = Query<NowPlayingSample, Error, NowPlayingSample, typeof queryKeys.nowPlaying>;

/**
 * Polls /api/now-playing: every 3 s while playing, every 10 s while paused,
 * idle or hidden, once more right when the track is predicted to end, and
 * not at all during a Spotify rate-limit backoff. `alwaysVisible` keeps
 * the fast rate while the tab is hidden (lyrics shown in Picture-in-Picture). A 401 is handled globally
 * (see Providers) by switching to the login screen.
 */
export function useNowPlaying(enabled = true, { alwaysVisible = false } = {}) {
  // An open Picture-in-Picture window counts as visible even when the tab is hidden.
  const pageVisible = usePageVisible();
  const visible = pageVisible || alwaysVisible;

  const query = useQuery({
    queryKey: queryKeys.nowPlaying,
    queryFn: ({ signal }) => fetchNowPlaying(signal),
    enabled,
    refetchInterval: (q: NPQuery) =>
      pollInterval(q.state.data, visible, backoffRemainingMs(q.state.error, q.state.errorUpdatedAt)),
    // Keep polling (slowly) in hidden tabs so the view is current on return.
    refetchIntervalInBackground: true,
    // Focus/visibility refetches are handled below so they respect backoff.
    refetchOnWindowFocus: false,
    retry: (count, err) => count < 1 && !(err instanceof ApiError && [401, 403, 503].includes(err.status)),
    retryDelay: 1000,
  });

  const { data, error, errorUpdatedAt, refetch } = query;
  /** Epoch ms until which polling is paused by a rate limit (0 = none). */
  const backoffUntil =
    error instanceof ApiError && error.status === 503 && error.retryAfterS
      ? errorUpdatedAt + error.retryAfterS * 1000
      : 0;

  // Poll immediately when the tab becomes visible again.
  useEffect(() => {
    if (!enabled || !visible) return;
    if (Date.now() < backoffUntil) return;
    void refetch();
    // Only on visibility changes, not on every error update.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [visible, enabled]);

  // Extra poll at the predicted end of the current track.
  useEffect(() => {
    if (!enabled || !data || data.type !== "track" || !data.is_playing) return;
    const remaining = data.track.duration_ms - data.progress_ms - data.rttMs / 2;
    // Already at the end: regular polling takes over (avoids a refetch loop).
    if (remaining <= 0) return;
    // Each new sample replaces this timer, so only the last one fires.
    const t = setTimeout(() => {
      if (Date.now() >= backoffUntil) void refetch();
    }, remaining + TRACK_END_SLACK_MS);
    return () => clearTimeout(t);
  }, [enabled, data, refetch, backoffUntil]);

  return { ...query, backoffUntil };
}
