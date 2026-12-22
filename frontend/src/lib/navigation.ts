"use client";

import { useCallback } from "react";
import { useRouter } from "next/navigation";
import type { SearchHit } from "./types";

/**
 * Routes:
 *   /                  home: search, and the Spotify / YouTube cards
 *   /spotify           live lyrics for what Spotify plays
 *   /youtube           live lyrics for what YouTube plays (SingKana Sync extension)
 *   /song?key=lrclib:1 a song picked from search
 */
export const routes = {
  home: "/",
  spotify: "/spotify",
  youtube: "/youtube",
  song: (key: string) => `/song?key=${encodeURIComponent(key)}`,
} as const;

/** Search hits seen in this tab: their metadata shows before the lyrics load. */
const hits = new Map<string, SearchHit>();

export const knownHit = (key: string): SearchHit | undefined => hits.get(key);

/** Whether this tab navigated inside the app, so "back" stays in the app. */
let navigatedInApp = false;

/** Opens a song picked from search. */
export function useOpenSong(): (hit: SearchHit) => void {
  const router = useRouter();
  return useCallback(
    (hit: SearchHit) => {
      hits.set(hit.key, hit);
      navigatedInApp = true;
      router.push(routes.song(hit.key));
    },
    [router],
  );
}

/** Back to the previous page of the app, or home if the song was opened from a link. */
export function useGoBack(): () => void {
  const router = useRouter();
  return useCallback(() => {
    if (navigatedInApp) router.back();
    else router.push(routes.home);
  }, [router]);
}
