"use client";

import { useCallback, useEffect, useMemo, useState } from "react";
import { ArrowLeft, Languages, Pause, Play, Radio, RotateCcw, SlidersHorizontal } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Slider } from "@/components/ui/slider";
import { formatTime } from "@/lib/format";
import { closeSong, knownHit } from "@/lib/navigation";
import { useAuthStatus, useLyrics } from "@/lib/queries";
import { PlaybackClock, useClockValue } from "@/lib/usePlaybackClock";
import { useDisplayMode, useMacrons, useOffset } from "@/lib/useStored";
import type { Lyrics, SongMeta } from "@/lib/types";
import { cn } from "@/lib/utils";
import { DisplayModeTabs } from "./DisplayModeTabs";
import { LyricsViewer } from "./LyricsViewer";
import { OffsetControl } from "./OffsetControl";
import { SiteHeader } from "./SiteHeader";
import { SongCover } from "./SongCover";
import {
  InstrumentalView,
  LyricsErrorView,
  LyricsSkeleton,
  SongNotFoundView,
  StatusBadge,
} from "./StateViews";

/** Lead-out after the last line when LRCLIB doesn't know the song's length. */
const UNKNOWN_DURATION_TAIL_MS = 5000;

/**
 * A song opened from search: its lyrics, readable straight away. Synced
 * lyrics can also be followed with a hand-started "play along" timer.
 * Remount (key) per song.
 */
export function SongView({ songKey }: { songKey: string }) {
  const auth = useAuthStatus();
  const lyricsQ = useLyrics(songKey);
  const lyrics = lyricsQ.data;
  const hit = knownHit(songKey);
  const meta: SongMeta | undefined = lyrics?.meta ?? hit;

  const mode = useDisplayMode();
  const macrons = useMacrons();
  const offset = useOffset(songKey);
  const [showControls, setShowControls] = useState(false);
  const [clock] = useState(() => new PlaybackClock());
  /** Whether the user started play-along: until then, lyrics read as a static page. */
  const [following, setFollowing] = useState(false);

  const synced = lyrics?.status === "synced" && lyrics.lines.length > 0;
  const durationMs = useMemo(() => songDuration(lyrics, meta), [lyrics, meta]);

  const seek = useCallback(
    (ms: number, play?: boolean) => {
      clock.setManual(songKey, ms, play ?? clock.isPlaying(), durationMs);
      setFollowing(true);
    },
    [clock, songKey, durationMs],
  );
  const toggle = useCallback(() => {
    const atEnd = clock.positionMs() >= durationMs;
    seek(atEnd ? 0 : clock.positionMs(), !clock.isPlaying());
  }, [clock, durationMs, seek]);

  // Stop at the end of the song.
  const ended = useClockValue(clock, (pos) => pos >= durationMs, false);
  useEffect(() => {
    if (ended && clock.isPlaying()) clock.setManual(songKey, durationMs, false, durationMs);
  }, [ended, clock, songKey, durationMs]);

  // Space bar plays/pauses, unless typing or on a control.
  useEffect(() => {
    if (!synced) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== " " || e.repeat) return;
      const t = e.target as HTMLElement | null;
      if (t?.closest("input, textarea, select, button, [role=slider], [role=tab], [contenteditable=true]")) return;
      e.preventDefault();
      toggle();
    };
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, [synced, toggle]);

  useEffect(() => {
    document.title = meta ? `${meta.title} · ${meta.artist} — SingKana` : "SingKana";
  }, [meta]);

  let body;
  if (lyricsQ.isPending) {
    body = <LyricsSkeleton />;
  } else if (lyricsQ.isError || !lyrics) {
    body = <LyricsErrorView onRetry={() => void lyricsQ.refetch()} retrying={lyricsQ.isFetching} />;
  } else if (lyrics.status === "instrumental") {
    body = <InstrumentalView />;
  } else if (lyrics.status === "not_found" || lyrics.lines.length === 0) {
    body = <SongNotFoundView title={meta?.title} artist={meta?.artist} />;
  } else {
    body = (
      <LyricsViewer
        lyrics={lyrics}
        clock={clock}
        offsetMs={offset}
        mode={mode}
        macrons={macrons}
        follow={following}
        onLineClick={
          synced
            ? (i) => {
                const ts = lyrics.lines[i]?.timestamp_ms;
                if (ts != null) seek(Math.max(0, ts - offset), true);
              }
            : undefined
        }
      />
    );
  }

  const live = !!auth.data?.authenticated;

  return (
    <div className="flex h-dvh flex-col overflow-hidden">
      <SiteHeader
        actions={
          <>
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
            {live && (
              <Button variant="ghost" size="sm" onClick={closeSong} title="Back to the song playing on Spotify">
                <Radio className="text-[#1ed760]" /> <span className="max-sm:hidden">Live</span>
              </Button>
            )}
          </>
        }
      />

      <main className="grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)] grid-rows-[auto_minmax(0,1fr)] gap-4 px-4 pb-4 lg:grid-cols-[minmax(260px,340px)_minmax(0,1fr)] lg:grid-rows-1 lg:gap-10 lg:px-10 lg:pb-8">
        <aside className="rise-in flex min-h-0 flex-col gap-4 lg:gap-5 lg:overflow-y-auto lg:py-4">
          {!live && (
            <button
              onClick={closeSong}
              className="flex w-fit items-center gap-1.5 text-sm text-muted-foreground transition-colors hover:text-foreground max-lg:hidden"
            >
              <ArrowLeft className="size-4" /> Home
            </button>
          )}

          <SongCard meta={meta} lyrics={lyrics} />

          {synced && (
            <PlayAlong clock={clock} durationMs={durationMs} following={following} onToggle={toggle} onSeek={seek} />
          )}

          <div
            className={cn(
              "glass flex flex-col gap-5 rounded-2xl p-4",
              !showControls && "max-lg:hidden",
            )}
          >
            <DisplayModeTabs />
            {synced && following && <OffsetControl trackKey={songKey} />}
          </div>

          {lyrics?.source === "lrclib" && (
            <p className="text-xs text-muted-foreground/70 max-lg:hidden">
              Lyrics from{" "}
              <a href="https://lrclib.net" target="_blank" rel="noreferrer" className="underline underline-offset-2">
                LRCLIB
              </a>
            </p>
          )}
        </aside>

        <section className="relative min-h-0" aria-label="Lyrics">
          {body}
        </section>
      </main>
    </div>
  );
}

function songDuration(lyrics: Lyrics | undefined, meta: SongMeta | undefined): number {
  if (meta && meta.duration_ms > 0) return meta.duration_ms;
  let last = 0;
  for (const l of lyrics?.lines ?? []) if (l.timestamp_ms !== null) last = Math.max(last, l.timestamp_ms);
  return last + UNKNOWN_DURATION_TAIL_MS;
}

function SongCard({ meta, lyrics }: { meta?: SongMeta; lyrics?: Lyrics }) {
  if (!meta) {
    return (
      <div className="flex items-center gap-3 lg:flex-col lg:items-start" aria-busy>
        <div className="size-16 animate-pulse rounded-lg bg-white/[0.06] lg:aspect-square lg:size-auto lg:w-full lg:max-w-80 lg:rounded-2xl" />
        <div className="flex flex-1 flex-col gap-2 lg:w-full">
          <div className="h-6 w-3/4 animate-pulse rounded bg-white/[0.08]" />
          <div className="h-4 w-1/2 animate-pulse rounded bg-white/[0.05]" />
        </div>
      </div>
    );
  }
  return (
    <div className="flex flex-col gap-4">
      <SongCover title={meta.title} artist={meta.artist} large className="w-full max-w-80 rounded-2xl max-lg:hidden" />
      <div className="flex min-w-0 items-center gap-3 lg:block">
        <SongCover title={meta.title} artist={meta.artist} className="size-16 lg:hidden" />
        <div className="min-w-0 flex-1">
          <h1 className="truncate font-jp text-lg font-bold lg:text-2xl" title={meta.title}>
            {meta.title}
          </h1>
          <p className="truncate font-jp text-sm text-muted-foreground lg:text-base" title={meta.artist}>
            {meta.artist || "Unknown artist"}
          </p>
          {meta.album && (
            <p className="truncate font-jp text-xs text-muted-foreground/70 max-lg:hidden" title={meta.album}>
              {meta.album}
            </p>
          )}
          {lyrics && (
            <div className="mt-2 flex flex-wrap gap-1.5">
              {lyrics.status === "synced" && <StatusBadge>Synced</StatusBadge>}
              {lyrics.status === "plain" && <StatusBadge>Not synced</StatusBadge>}
              {!lyrics.is_japanese && lyrics.lines.length > 0 && (
                <StatusBadge>
                  <Languages /> Not Japanese
                </StatusBadge>
              )}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

/** Hand-started timer that walks through synced lyrics without Spotify. */
function PlayAlong({
  clock,
  durationMs,
  following,
  onToggle,
  onSeek,
}: {
  clock: PlaybackClock;
  durationMs: number;
  following: boolean;
  onToggle: () => void;
  onSeek: (ms: number, play?: boolean) => void;
}) {
  const quarterSeconds = useClockValue(clock, (pos) => Math.floor(pos / 250), 0);
  const playing = useClockValue(clock, () => clock.isPlaying(), false);
  const pos = Math.min(quarterSeconds * 250, durationMs);

  return (
    <div className="glass flex flex-col gap-3 rounded-2xl p-4">
      <div className="flex items-center gap-3">
        <Button
          size="icon-lg"
          onClick={onToggle}
          className="size-11 rounded-full shadow-[0_0_24px_-6px_var(--brand-1)] transition-transform active:scale-95"
          aria-label={playing ? "Pause play-along" : "Start play-along"}
        >
          {playing ? <Pause className="size-5" /> : <Play className="size-5 translate-x-px" />}
        </Button>
        <div className="min-w-0 flex-1">
          <p className="text-sm font-medium">{playing ? "Playing along" : following ? "Paused" : "Play along"}</p>
          <p className="text-xs text-muted-foreground">
            {following ? "Tap any line to jump to it." : "Start with your music, or tap a line."}
          </p>
        </div>
        {following && (
          <Button variant="ghost" size="icon-sm" onClick={() => onSeek(0, false)} aria-label="Back to the start">
            <RotateCcw />
          </Button>
        )}
      </div>
      <div className="flex flex-col gap-1.5">
        <Slider
          min={0}
          max={durationMs}
          step={250}
          value={[pos]}
          onValueChange={([v]) => onSeek(v)}
          aria-label="Play-along position"
        />
        <div className="flex justify-between font-mono text-xs text-muted-foreground tabular-nums">
          <span>{formatTime(pos)}</span>
          <span>{formatTime(durationMs)}</span>
        </div>
      </div>
    </div>
  );
}
