import type { LyricLine } from "./types";

/**
 * Returns the index of the last line whose `timestamp_ms <= effectiveMs`,
 * or -1 if playback is before the first line (or there are no timed lines).
 * `lines` must be sorted by timestamp, as the backend returns them. Lines
 * with a `null` timestamp (plain lyrics) never become active.
 */
export function findActiveLine(
  lines: readonly Pick<LyricLine, "timestamp_ms">[],
  effectiveMs: number,
): number {
  let lo = 0;
  let hi = lines.length - 1;
  let found = -1;
  while (lo <= hi) {
    const mid = (lo + hi) >>> 1;
    const ts = lines[mid].timestamp_ms;
    if (ts === null) return -1;
    if (ts <= effectiveMs) {
      found = mid;
      lo = mid + 1;
    } else {
      hi = mid - 1;
    }
  }
  return found;
}
