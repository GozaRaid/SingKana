"use client";

import { useSyncExternalStore } from "react";
import type { SearchHit } from "./types";

/**
 * The song opened from search lives in the URL (`?song=lrclib:123`), so it
 * can be bookmarked, shared and left with the browser's back button.
 */
const PARAM = "song";
const NAVIGATE_EVENT = "singkana:navigate";

function subscribe(fn: () => void): () => void {
  window.addEventListener("popstate", fn);
  window.addEventListener(NAVIGATE_EVENT, fn);
  return () => {
    window.removeEventListener("popstate", fn);
    window.removeEventListener(NAVIGATE_EVENT, fn);
  };
}

const readSong = (): string | null => new URLSearchParams(window.location.search).get(PARAM);

/** Key of the song opened from search, or null (home / live view). */
export function useSongKey(): string | null {
  return useSyncExternalStore(subscribe, readSong, () => null);
}

function navigate(song: string | null): void {
  const url = new URL(window.location.href);
  if (url.searchParams.get(PARAM) === song) return;
  if (song === null) url.searchParams.delete(PARAM);
  else url.searchParams.set(PARAM, song);
  window.history.pushState(null, "", url.pathname + url.search + url.hash);
  window.dispatchEvent(new Event(NAVIGATE_EVENT));
}

/** Search hits seen in this tab: their metadata shows before the lyrics load. */
const hits = new Map<string, SearchHit>();

export function openSong(hit: SearchHit): void {
  hits.set(hit.key, hit);
  navigate(hit.key);
}

export const closeSong = (): void => navigate(null);

export const knownHit = (key: string): SearchHit | undefined => hits.get(key);
