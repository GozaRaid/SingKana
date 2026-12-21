// Shapes returned by the Go backend (see README "API").

export interface AuthStatus {
  authenticated: boolean;
  user: { display_name: string; avatar_url?: string } | null;
}

export interface Track {
  /** Spotify track ID, or `local:{artist}|{title}|{duration_ms}` for local files. */
  key: string;
  id: string;
  name: string;
  /** First artist. */
  artist: string;
  artists?: string[];
  album: string;
  album_art: string;
  duration_ms: number;
  is_local: boolean;
}

export type NowPlaying =
  | { is_playing: false; type?: undefined; item: null }
  | { is_playing: boolean; type: "episode" | "ad" | "unknown"; item: null }
  | {
      is_playing: boolean;
      type: "track";
      progress_ms: number;
      server_time_ms: number;
      track: Track;
    };

export type TrackPlayback = Extract<NowPlaying, { type: "track" }>;

/** A now-playing response plus client-side timing, used by the playback clock. */
export type NowPlayingSample = NowPlaying & {
  /** Round trip of the request that produced this sample. */
  rttMs: number;
  /** `performance.now()` when the response arrived. */
  receivedAt: number;
};

export interface Token {
  surface: string;
  /** Hiragana reading. */
  reading: string;
  romaji: string;
  romaji_plain: string;
  has_kanji: boolean;
}

export interface LyricLine {
  /** `null` for plain (unsynced) lyrics. */
  timestamp_ms: number | null;
  original: string;
  romaji: string;
  romaji_plain: string;
  tokens: Token[];
}

export type LyricsStatus = "synced" | "plain" | "instrumental" | "not_found";

export interface Lyrics {
  key: string;
  status: LyricsStatus;
  source: string;
  is_japanese: boolean;
  lines: LyricLine[];
  /** Song metadata; only for `lrclib:{id}` keys (songs picked from search). */
  meta?: SongMeta;
}

export interface SongMeta {
  title: string;
  artist: string;
  album: string;
  /** 0 when LRCLIB doesn't know it. */
  duration_ms: number;
}

export type DisplayMode = "romaji-japanese" | "romaji" | "japanese" | "furigana";

/** One song from `GET /api/search`. */
export interface SearchHit extends SongMeta {
  /** `lrclib:{id}`: pass to `GET /api/lyrics/:key`. */
  key: string;
  synced: boolean;
  instrumental: boolean;
  is_japanese: boolean;
}
