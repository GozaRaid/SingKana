// Turning what the SingKana Sync extension reports from YouTube into a
// lyrics search, and picking the right LRCLIB song from the results.

import type { SearchHit } from "./types";

/** What the extension sends (see Metadata-Audio-Sync README, "Payload"). */
export interface YouTubeTrack {
  title: string;
  /** Media Session artist; on youtube.com, the channel name. */
  artist: string;
  album: string;
  artwork: string;
  isPlaying: boolean;
  /** Seconds into the media at `updatedAt`. */
  position: number;
  /** Seconds; 0 if unknown. */
  duration: number;
  playbackRate: number;
  /** `Date.now()` when `position` was measured. */
  updatedAt: number;
  url: string;
  /** Hostname, e.g. `music.youtube.com`. */
  source: string;
  tabId: number;
}

export interface SongGuess {
  title: string;
  artist: string;
}

// Words that mark a bracket group or a trailing phrase as video decoration.
const NOISE =
  "official|music\\s*video|lyric|lyrics|video|audio|mv|pv|m/v|4k|hd|hq|full|ver\\.?|version|visualizer|live|歌詞|公式|字幕|和訳|中字";
const noiseGroupRe = new RegExp(
  `\\s*[(\\[（［【〔](?:[^)\\]）］】〕]*?(?:${NOISE})[^)\\]）］】〕]*)[)\\]）］】〕]`,
  "gi",
);
const trailingNoiseRe = new RegExp(`(?:\\s+|^)(?:official\\s+)?(?:music\\s+video|lyric\\s+video|video|audio|mv|pv)\\s*$`, "i");
const quotedRe = /[「『]([^」』]+)[」』]/;
const featRe = /\s*[(（]?\s*(?:feat\.?|ft\.?|featuring)\s[^)）]*[)）]?/gi;
const channelNoiseRe = /\s*(?:-\s*topic|vevo|official(?:\s+(?:youtube\s+)?channel)?|公式(?:チャンネル)?|channel|チャンネル)\s*$/i;

const norm = (s: string) => s.toLowerCase().normalize("NFKC").replace(/[\s・·.,!?'"]/g, "");

/** True if a and b name the same artist, loosely ("YOASOBI" vs "yoasobi official"). */
function sameArtist(a: string, b: string): boolean {
  const x = norm(a);
  const y = norm(b);
  return !!x && !!y && (x.includes(y) || y.includes(x));
}

/** A channel name without "- Topic", "VEVO", "Official", "公式チャンネル"... */
export function cleanChannel(channel: string): string {
  let c = channel.trim();
  for (let i = 0; i < 3 && channelNoiseRe.test(c); i++) c = c.replace(channelNoiseRe, "").trim();
  return c || channel.trim();
}

/**
 * Best guess of the song title and artist behind a YouTube video. YouTube
 * Music already reports clean metadata; youtube.com titles look like
 * `YOASOBI「アイドル」Official Music Video`, `【MV】夜に駆ける / YOASOBI` or
 * `Ado - うっせぇわ (Official Video)`.
 */
export function guessSong(track: Pick<YouTubeTrack, "title" | "artist">): SongGuess {
  const artist = cleanChannel(track.artist);
  let title = track.title.trim();

  title = title.replace(noiseGroupRe, " ").replace(featRe, " ").trim();
  // Any 【...】 left is usually a tag ("【歌ってみた】", "【Ado】"): drop it unless it is everything.
  const untagged = title.replace(/【[^】]*】/g, " ").trim();
  if (untagged) title = untagged;

  // YOASOBI「アイドル」: the quoted part is the title, what precedes it the artist.
  const q = quotedRe.exec(title);
  if (q) {
    const before = title.slice(0, q.index).replace(/[\s\-–—/|:]+$/, "").trim();
    return finish(q[1], before || artist);
  }

  title = title.replace(trailingNoiseRe, "").trim();

  // "Song / Artist" (common on Japanese channels) or "Artist - Song".
  for (const sep of [" / ", " ／ ", "／", " - ", " – ", " — ", " | "]) {
    const i = title.indexOf(sep);
    if (i <= 0) continue;
    const left = title.slice(0, i).trim();
    const right = title.slice(i + sep.length).trim();
    if (!right) continue;
    const slash = sep.includes("/") || sep.includes("／");
    if (sameArtist(left, artist)) return finish(right, left);
    if (sameArtist(right, artist)) return finish(left, right);
    return slash ? finish(left, right) : finish(right, left);
  }

  return finish(title, artist);
}

function finish(title: string, artist: string): SongGuess {
  const t = title.replace(trailingNoiseRe, "").replace(/\s+/g, " ").trim();
  return { title: t || title.trim(), artist: artist.replace(/\s+/g, " ").trim() };
}

/** Text for `GET /api/search`. */
export function searchQuery(g: SongGuess): string {
  return [g.artist, g.title].filter(Boolean).join(" ");
}

/**
 * Scores a search hit against the guess and the video's length: matching
 * title and artist count most, then synced lyrics, then a duration close to
 * the video's (music videos often run longer than the song, so a long video
 * is only mildly penalised).
 */
export function scoreHit(hit: SearchHit, g: SongGuess, durationS: number): number {
  let s = 0;
  const ht = norm(hit.title);
  const gt = norm(g.title);
  if (ht && gt) {
    if (ht === gt) s += 6;
    else if (ht.includes(gt) || gt.includes(ht)) s += 3;
  }
  if (g.artist && sameArtist(hit.artist, g.artist)) s += 4;
  if (hit.synced) s += 3;
  if (hit.instrumental) s -= 6;
  if (durationS > 0 && hit.duration_ms > 0) {
    const diff = Math.abs(hit.duration_ms / 1000 - durationS);
    if (diff <= 3) s += 4;
    else if (diff <= 10) s += 2;
    else if (hit.duration_ms / 1000 > durationS + 10) s -= 3; // song longer than the video: wrong one
  }
  return s;
}

/** Hits best first. */
export function rankHits(hits: SearchHit[], g: SongGuess, durationS: number): SearchHit[] {
  return hits
    .map((h, i) => ({ h, i, s: scoreHit(h, g, durationS) }))
    .sort((a, b) => b.s - a.s || a.i - b.i)
    .map((x) => x.h);
}

/** Playback position in ms right now, from a sample taken at `updatedAt`. */
export function livePositionMs(t: YouTubeTrack, now: number = Date.now()): number {
  const base = t.position * 1000;
  if (!t.isPlaying) return base;
  return base + Math.max(0, now - t.updatedAt) * (t.playbackRate || 1);
}

/** Identifies one video in one tab: a new value means a new song. */
export const trackIdentity = (t: YouTubeTrack): string => `${t.tabId}|${t.title}|${t.artist}`;
