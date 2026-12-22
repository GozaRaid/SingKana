"use client";

import { useEffect, useMemo, useState } from "react";
import { Languages, Pause, SlidersHorizontal, SquarePlay } from "lucide-react";
import { Button } from "@/components/ui/button";
import { useLyrics, useSearch } from "@/lib/queries";
import { PlaybackClock } from "@/lib/usePlaybackClock";
import { useDisplayMode, useMacrons, useOffset } from "@/lib/useStored";
import type { Lyrics, SearchHit, Track } from "@/lib/types";
import { cn } from "@/lib/utils";
import { type YouTubeTrack, guessSong, livePositionMs, rankHits, searchQuery } from "@/lib/youtube";
import { DisplayModeTabs } from "./DisplayModeTabs";
import { LyricsViewer } from "./LyricsViewer";
import { OffsetControl } from "./OffsetControl";
import { Backdrop } from "./Player";
import { PlayerCard } from "./PlayerCard";
import { SiteHeader, SwitchSourceLink } from "./SiteHeader";
import {
  InstrumentalView,
  LyricsErrorView,
  LyricsSkeleton,
  SongNotFoundView,
  StatusBadge,
} from "./StateViews";

/** How many alternative matches the "Lyrics match" picker offers. */
const MAX_CHOICES = 8;

/**
 * Live lyrics for the song playing on YouTube / YouTube Music, reported by
 * the SingKana Sync extension. The song is looked up on LRCLIB by its
 * cleaned-up title, and the lyrics follow the video's playback position.
 * Remount (key) per video.
 */
export function YouTubeView({ track }: { track: YouTubeTrack }) {
  const guess = useMemo(() => guessSong(track), [track.title, track.artist]); // eslint-disable-line react-hooks/exhaustive-deps

  // Search "artist title"; if that finds nothing, the title alone.
  const primary = useSearch(searchQuery(guess));
  const primaryEmpty = primary.isSuccess && primary.data.length === 0 && !primary.isPlaceholderData;
  const fallback = useSearch(primaryEmpty && guess.artist ? guess.title : "");
  const searchQ = primaryEmpty && guess.artist ? fallback : primary;
  // A disabled query (text too short) stays "pending" without fetching: not searching.
  const searching = (searchQ.isPending && searchQ.fetchStatus !== "idle") || searchQ.isPlaceholderData;

  const durationS = track.duration;
  const ranked = useMemo(
    () => (searchQ.data && !searchQ.isPlaceholderData ? rankHits(searchQ.data, guess, durationS) : []),
    [searchQ.data, searchQ.isPlaceholderData, guess, durationS],
  );
  const [picked, setPicked] = useState<string | null>(null);
  const hit = ranked.find((h) => h.key === picked) ?? ranked[0] ?? null;
  const key = hit?.key ?? null;

  const lyricsQ = useLyrics(key);
  const lyrics = lyricsQ.data;

  const mode = useDisplayMode();
  const macrons = useMacrons();
  const offset = useOffset(key);
  const [showControls, setShowControls] = useState(false);

  // Follow the video: each update from the extension re-anchors the clock.
  const [clock] = useState(() => new PlaybackClock());
  const durationMs = durationS > 0 ? durationS * 1000 : 0;
  useEffect(() => {
    clock.setManual(key ?? "youtube", livePositionMs(track), track.isPlaying, durationMs);
  }, [clock, key, track, durationMs]);

  useEffect(() => {
    document.title = `${guess.title}${guess.artist ? ` · ${guess.artist}` : ""} — SingKana`;
  }, [guess]);

  const card: Track = {
    key: key ?? "youtube",
    id: "",
    name: guess.title,
    artist: guess.artist,
    album: track.album,
    album_art: track.artwork,
    duration_ms: durationMs,
    is_local: false,
  };

  let body;
  if (searching) {
    body = <LyricsSkeleton />;
  } else if (searchQ.isError) {
    body = <LyricsErrorView onRetry={() => void searchQ.refetch()} retrying={searchQ.isFetching} />;
  } else if (!hit) {
    body = <SongNotFoundView title={guess.title} artist={guess.artist} />;
  } else if (lyricsQ.isPending) {
    body = <LyricsSkeleton />;
  } else if (lyricsQ.isError || !lyrics) {
    body = <LyricsErrorView onRetry={() => void lyricsQ.refetch()} retrying={lyricsQ.isFetching} />;
  } else if (lyrics.status === "instrumental") {
    body = <InstrumentalView />;
  } else if (lyrics.status === "not_found" || lyrics.lines.length === 0) {
    body = <SongNotFoundView title={hit.title} artist={hit.artist} />;
  } else {
    body = <LyricsViewer lyrics={lyrics} clock={clock} offsetMs={offset} mode={mode} macrons={macrons} />;
  }

  return (
    <div className="relative isolate flex h-dvh flex-col overflow-hidden">
      <Backdrop src={track.artwork || undefined} />

      <SiteHeader
        actions={
          <>
          <SwitchSourceLink to="spotify" />
          <Button
            variant="ghost"
            size="icon-sm"
            className="lg:hidden"
            onClick={() => setShowControls((v) => !v)}
            aria-expanded={showControls}
            aria-label="Display settings"
          >
            <SlidersHorizontal />
          </Button>
          </>
        }
      />

      <main className="grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)] grid-rows-[auto_minmax(0,1fr)] gap-4 px-4 pb-4 lg:grid-cols-[minmax(260px,340px)_minmax(0,1fr)] lg:grid-rows-1 lg:gap-10 lg:px-10 lg:pb-8">
        <aside className="flex min-h-0 flex-col gap-5 lg:overflow-y-auto lg:py-4">
          <PlayerCard
            track={card}
            clock={clock}
            badges={<Badges track={track} lyrics={lyrics} />}
          />

          {ranked.length > 0 && (
            <MatchPicker hits={ranked.slice(0, MAX_CHOICES)} value={hit?.key ?? ""} onChange={setPicked} />
          )}

          <div className={cn("glass flex flex-col gap-5 rounded-2xl p-4", !showControls && "max-lg:hidden")}>
            <DisplayModeTabs />
            {key && lyrics?.status === "synced" && <OffsetControl key={key} trackKey={key} />}
          </div>

          <p className="text-xs text-muted-foreground/70 max-lg:hidden">
            Synced from YouTube by the SingKana Sync extension. Lyrics from{" "}
            <a href="https://lrclib.net" target="_blank" rel="noreferrer" className="underline underline-offset-2">
              LRCLIB
            </a>
            . Music videos with an intro may need the timing offset.
          </p>
        </aside>

        <section className="relative min-h-0" aria-label="Lyrics">
          {body}
        </section>
      </main>
    </div>
  );
}

function Badges({ track, lyrics }: { track: YouTubeTrack; lyrics?: Lyrics }) {
  return (
    <>
      <StatusBadge>
        <SquarePlay /> {track.source === "music.youtube.com" ? "YouTube Music" : "YouTube"}
      </StatusBadge>
      {!track.isPlaying && (
        <StatusBadge>
          <Pause /> Paused
        </StatusBadge>
      )}
      {lyrics?.status === "plain" && <StatusBadge>Not synced</StatusBadge>}
      {lyrics && !lyrics.is_japanese && lyrics.lines.length > 0 && (
        <StatusBadge>
          <Languages /> Not Japanese
        </StatusBadge>
      )}
    </>
  );
}

/** Which LRCLIB song the lyrics come from, with the next best guesses to switch to. */
function MatchPicker({
  hits,
  value,
  onChange,
}: {
  hits: SearchHit[];
  value: string;
  onChange: (key: string) => void;
}) {
  return (
    <label className="glass flex flex-col gap-1.5 rounded-2xl p-4 text-sm">
      <span className="text-xs text-muted-foreground">Lyrics match (wrong song? pick another)</span>
      <select
        value={value}
        onChange={(e) => onChange(e.target.value)}
        className="w-full truncate rounded-lg border border-white/10 bg-black/40 px-2 py-1.5 font-jp text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring"
      >
        {hits.map((h) => (
          <option key={h.key} value={h.key} className="bg-neutral-900">
            {h.title} — {h.artist}
            {h.duration_ms > 0 ? ` (${formatDuration(h.duration_ms)})` : ""}
            {h.synced ? "" : " · not synced"}
          </option>
        ))}
      </select>
    </label>
  );
}

function formatDuration(ms: number): string {
  const s = Math.round(ms / 1000);
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;
}
