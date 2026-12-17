"use client";

import { type QueryClient, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ApiError, fetchAuthStatus, fetchLyrics, logout } from "./api";
import type { AuthStatus } from "./types";

export const queryKeys = {
  auth: ["auth"] as const,
  nowPlaying: ["now-playing"] as const,
  lyrics: (key: string) => ["lyrics", key] as const,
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
