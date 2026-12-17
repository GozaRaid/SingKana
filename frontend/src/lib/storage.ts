import type { DisplayMode } from "./types";

/** The subset of `Storage` the helpers need; tests pass an in-memory one. */
export interface StorageLike {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
  removeItem(key: string): void;
}

const PREFIX = "singkana:";
export const KEYS = {
  globalOffset: `${PREFIX}offset:default`,
  trackOffset: (trackKey: string) => `${PREFIX}offset:track:${trackKey}`,
  displayMode: `${PREFIX}display-mode`,
  macrons: `${PREFIX}macrons`,
} as const;

export const OFFSET_MIN_MS = -5000;
export const OFFSET_MAX_MS = 5000;
export const OFFSET_STEP_MS = 500;

export const DISPLAY_MODES: readonly DisplayMode[] = [
  "romaji-japanese",
  "romaji",
  "japanese",
  "furigana",
];
export const DEFAULT_DISPLAY_MODE: DisplayMode = "romaji-japanese";

/** Browser localStorage, or null on the server / when storage is blocked. */
export function browserStorage(): StorageLike | null {
  try {
    return typeof window === "undefined" ? null : window.localStorage;
  } catch {
    return null; // e.g. disabled cookies in Safari
  }
}

// ---- change notifications (same tab + other tabs) ----

const listeners = new Set<() => void>();

export function subscribeStorage(fn: () => void): () => void {
  listeners.add(fn);
  const onStorage = (e: StorageEvent) => {
    if (e.key === null || e.key.startsWith(PREFIX)) fn();
  };
  if (typeof window !== "undefined") window.addEventListener("storage", onStorage);
  return () => {
    listeners.delete(fn);
    if (typeof window !== "undefined") window.removeEventListener("storage", onStorage);
  };
}

function write(s: StorageLike | null, key: string, value: string | null) {
  if (!s) return;
  try {
    if (value === null) s.removeItem(key);
    else s.setItem(key, value);
  } catch {
    // Quota exceeded or storage blocked: settings just won't persist.
  }
  listeners.forEach((fn) => fn());
}

function read(s: StorageLike | null, key: string): string | null {
  if (!s) return null;
  try {
    return s.getItem(key);
  } catch {
    return null;
  }
}

// ---- offsets ----

/** Clamps to the allowed range and snaps to the 0.5 s grid. */
export function normalizeOffset(ms: number): number {
  if (!Number.isFinite(ms)) return 0;
  const snapped = Math.round(ms / OFFSET_STEP_MS) * OFFSET_STEP_MS;
  return Math.min(OFFSET_MAX_MS, Math.max(OFFSET_MIN_MS, snapped)) || 0; // no -0
}

function parseOffset(raw: string | null): number | null {
  if (raw === null || raw.trim() === "") return null;
  const n = Number(raw);
  return Number.isFinite(n) ? normalizeOffset(n) : null;
}

export function getDefaultOffset(s: StorageLike | null = browserStorage()): number {
  return parseOffset(read(s, KEYS.globalOffset)) ?? 0;
}

export function setDefaultOffset(ms: number, s: StorageLike | null = browserStorage()): void {
  const v = normalizeOffset(ms);
  write(s, KEYS.globalOffset, v === 0 ? null : String(v));
}

/** Whether the track has its own offset rather than using the default. */
export function hasTrackOffset(trackKey: string, s: StorageLike | null = browserStorage()): boolean {
  return parseOffset(read(s, KEYS.trackOffset(trackKey))) !== null;
}

/** The track's own offset, falling back to the global default. */
export function getOffset(trackKey: string | null, s: StorageLike | null = browserStorage()): number {
  if (trackKey) {
    const own = parseOffset(read(s, KEYS.trackOffset(trackKey)));
    if (own !== null) return own;
  }
  return getDefaultOffset(s);
}

/**
 * Saves a per-track offset. A value equal to the default is not stored, so
 * the track keeps following the default if that changes later.
 */
export function setOffset(trackKey: string, ms: number, s: StorageLike | null = browserStorage()): void {
  const v = normalizeOffset(ms);
  write(s, KEYS.trackOffset(trackKey), v === getDefaultOffset(s) ? null : String(v));
}

/** Resets the track to 0 s, whatever the default is. */
export function resetOffset(trackKey: string, s: StorageLike | null = browserStorage()): void {
  write(s, KEYS.trackOffset(trackKey), getDefaultOffset(s) === 0 ? null : "0");
}

// ---- display preferences ----

export function getDisplayMode(s: StorageLike | null = browserStorage()): DisplayMode {
  const v = read(s, KEYS.displayMode);
  return (DISPLAY_MODES as readonly string[]).includes(v ?? "") ? (v as DisplayMode) : DEFAULT_DISPLAY_MODE;
}

export function setDisplayMode(mode: DisplayMode, s: StorageLike | null = browserStorage()): void {
  write(s, KEYS.displayMode, mode);
}

/** Macrons are on unless explicitly turned off. */
export function getMacrons(s: StorageLike | null = browserStorage()): boolean {
  return read(s, KEYS.macrons) !== "false";
}

export function setMacrons(on: boolean, s: StorageLike | null = browserStorage()): void {
  write(s, KEYS.macrons, on ? null : "false");
}
