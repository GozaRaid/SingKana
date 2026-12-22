"use client";

import { useEffect, useState } from "react";
import type { YouTubeTrack } from "./youtube";

export interface YouTubeSync {
  /** The song playing (or last played, paused), or null. */
  track: YouTubeTrack | null;
  /** True once the SingKana Sync extension has answered on this page. */
  connected: boolean;
}

const requestTrack = () =>
  window.postMessage({ source: "SINGKANA_PAGE", type: "REQUEST_TRACK" }, window.location.origin);

/**
 * The song playing on YouTube / YouTube Music, as reported by the SingKana
 * Sync Chrome extension through window.postMessage. The extension answers
 * every request, with a null track if nothing has played, so `connected`
 * tells whether it is installed.
 */
export function useYouTubeSync(): YouTubeSync {
  const [state, setState] = useState<YouTubeSync>({ track: null, connected: false });

  useEffect(() => {
    const onMessage = (e: MessageEvent) => {
      if (e.source !== window || e.origin !== window.location.origin) return;
      const d = e.data;
      if (d?.source !== "SINGKANA_EXTENSION" || d.type !== "TRACK_SYNC") return;
      const p = d.payload;
      setState({
        track: p && typeof p.title === "string" && p.title ? (p as YouTubeTrack) : null,
        connected: true,
      });
    };
    window.addEventListener("message", onMessage);
    // The bridge also pushes once on load; ask anyway in case we mounted later.
    requestTrack();

    // Refresh the timestamp when the tab comes back, in case updates were missed.
    const onVisible = () => {
      if (document.visibilityState === "visible") requestTrack();
    };
    document.addEventListener("visibilitychange", onVisible);
    return () => {
      window.removeEventListener("message", onMessage);
      document.removeEventListener("visibilitychange", onVisible);
    };
  }, []);

  return state;
}

/** Just the track: see useYouTubeSync. */
export const useYouTubeTrack = (): YouTubeTrack | null => useYouTubeSync().track;
