"use client";

import { type QueryClient, keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ApiError, MIN_SEARCH_LENGTH, fetchAuthStatus, fetchLyrics, logout, searchSongs } from "./api";
import type { AuthStatus } from "./types";

export const queryKeys = {
  auth: ["auth"] as const,
  nowPlaying: ["now-playing"] as const,
  lyrics: (key: string) => ["lyrics", key] as const,
  search: (q: string) => ["search", q] as const,
};

const LOGGED_OUT: AuthStatus = { authenticated: false, user: null };

/** Switches the UI to the login screen and drops per-user data. */
export function markLoggedOut(qc: QueryClient): void {
  qc.setQueryData(queryKeys.auth, LOGGED_OUT);
  qc.removeQueries({ queryKey: queryKeys.nowPlaying });
}

export function useAuthStatus() {
  return useQuery({
    queryKey: queryKeys.auth,
    queryFn: ({ signal }) => fetchAuthStatus(signal),
    staleTime: 5 * 60_000,
    // Spotify is optional: don't hold the page through long retries.
    retry: 1,
  });
}

export function useLogout() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: logout,
    onSettled: () => markLoggedOut(qc),
  });
}

/**
 * Lyrics for one track. Fetched once per key and kept for the session:
 * they never change, and the backend caches them for everyone.
 */
export function useLyrics(key: string | null) {
  return useQuery({
    queryKey: queryKeys.lyrics(key ?? ""),
    queryFn: ({ signal }) => fetchLyrics(key!, signal),
    enabled: key !== null,
    staleTime: Infinity,
    gcTime: 60 * 60_000,
    retry: (count, err) =>
      count < 2 && !(err instanceof ApiError && err.status >= 400 && err.status < 500),
    retryDelay: (n) => 1000 * 2 ** n,
  });
}

/**
 * Search results for an already-debounced query. Previous results stay on
 * screen while the next query loads, so the list doesn't flicker.
 */
export function useSearch(query: string) {
  const q = query.trim().replace(/\s+/g, " ");
  return useQuery({
    queryKey: queryKeys.search(q.toLowerCase()),
    queryFn: ({ signal }) => searchSongs(q, signal),
    enabled: Array.from(q).length >= MIN_SEARCH_LENGTH,
    staleTime: 10 * 60_000,
    gcTime: 30 * 60_000,
    placeholderData: keepPreviousData,
    retry: (count, err) =>
      count < 1 && !(err instanceof ApiError && err.status >= 400 && err.status < 500),
  });
}
