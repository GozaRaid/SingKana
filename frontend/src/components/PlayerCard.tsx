"use client";

import type { ReactNode } from "react";
import { Music } from "lucide-react";
import { Progress } from "@/components/ui/progress";
import { formatTime } from "@/lib/format";
import { type PlaybackClock, useClockValue } from "@/lib/usePlaybackClock";
import type { Track } from "@/lib/types";
import { cn } from "@/lib/utils";

/** Album art, title, artist and a live progress bar. */
export function PlayerCard({
  track,
  clock,
  badges,
}: {
  track: Track;
  clock: PlaybackClock;
  badges?: ReactNode;
}) {
  const artists = track.artists?.length ? track.artists.join(", ") : track.artist;
  return (
    <div className="flex flex-col gap-4">
      <AlbumArt src={track.album_art} alt={track.album} className="w-full max-w-80 max-lg:hidden" />
      <div className="flex min-w-0 items-center gap-3 lg:block">
        <AlbumArt src={track.album_art} alt={track.album} className="size-16 shrink-0 rounded-lg lg:hidden" />
        <div className="min-w-0 flex-1">
          <h1 className="truncate font-jp text-lg font-bold lg:text-2xl" title={track.name}>
            {track.name}
          </h1>
          <p className="truncate font-jp text-sm text-muted-foreground lg:text-base" title={artists}>
            {artists || "Unknown artist"}
          </p>
          {track.album && (
            <p className="truncate font-jp text-xs text-muted-foreground/70 max-lg:hidden" title={track.album}>
              {track.album}
            </p>
          )}
          {badges && <div className="mt-2 flex flex-wrap gap-1.5">{badges}</div>}
        </div>
      </div>
      <TrackProgress clock={clock} durationMs={track.duration_ms} />
    </div>
  );
}

function AlbumArt({ src, alt, className }: { src: string; alt: string; className?: string }) {
  if (!src) {
    return (
      <div
        className={cn("flex aspect-square items-center justify-center rounded-xl bg-muted text-muted-foreground", className)}
        aria-hidden
      >
        <Music className="size-1/3" />
      </div>
    );
  }
  return (
    // Spotify's CDN serves already-sized images; no Next image optimisation needed.
    // eslint-disable-next-line @next/next/no-img-element
    <img
      src={src}
      alt={alt ? `Album art: ${alt}` : "Album art"}
      className={cn("aspect-square rounded-xl object-cover shadow-2xl shadow-black/50", className)}
    />
  );
}

/** Re-renders four times a second, not every frame. */
function TrackProgress({ clock, durationMs }: { clock: PlaybackClock; durationMs: number }) {
  const quarterSeconds = useClockValue(clock, (pos) => Math.floor(pos / 250), 0);
  const pos = Math.min(quarterSeconds * 250, durationMs);
  return (
    <div className="flex flex-col gap-1.5">
      <Progress
        value={durationMs > 0 ? (pos / durationMs) * 100 : 0}
        className="h-1"
        aria-label="Track position"
      />
      <div className="flex justify-between font-mono text-xs text-muted-foreground tabular-nums">
        <span>{formatTime(pos)}</span>
        <span>{formatTime(durationMs)}</span>
      </div>
    </div>
  );
}
