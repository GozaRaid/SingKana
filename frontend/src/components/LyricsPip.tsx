"use client";

import type { ReactNode } from "react";
import { createPortal } from "react-dom";
import { Music, PictureInPicture2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { type PlaybackClock, useClockValue } from "@/lib/usePlaybackClock";
import type { Track } from "@/lib/types";

/** Initial size of the PiP window (the user can resize it). */
export const PIP_SIZE = { width: 420, height: 560 };

/** Header button that opens/closes the lyrics PiP window. */
export function PipButton({
  open,
  onToggle,
}: {
  open: boolean;
  onToggle: () => void;
}) {
  return (
    <Button
      variant="ghost"
      size="sm"
      onClick={onToggle}
      aria-pressed={open}
      title={
        open
          ? "Close the Picture-in-Picture lyrics window"
          : "Show lyrics in a floating window"
      }
    >
      <PictureInPicture2 />
      <span className="max-sm:hidden">{open ? "Close PiP" : "Pop out"}</span>
    </Button>
  );
}

/** Shown in the main page while the lyrics are in the PiP window. */
export function PipActiveView({ onReturn }: { onReturn: () => void }) {
  return (
    <div className="flex h-full min-h-72 flex-col items-center justify-center gap-3 px-6 py-16 text-center">
      <div className="flex size-14 items-center justify-center rounded-full bg-muted text-muted-foreground [&_svg]:size-7">
        <PictureInPicture2 />
      </div>
      <h2 className="text-lg font-semibold">
        Lyrics are in Picture-in-Picture
      </h2>
      <p className="max-w-sm text-sm text-balance text-muted-foreground">
        The floating window stays on top of your other apps and follows whatever
        Spotify plays.
      </p>
      <Button variant="outline" onClick={onReturn}>
        Show lyrics here
      </Button>
    </div>
  );
}

/** Renders the lyrics into the PiP window's document. */
export function PipLyricsPortal({
  container,
  track,
  clock,
  children,
}: {
  container: HTMLElement;
  track: Track | null;
  clock: PlaybackClock;
  children: ReactNode;
}) {
  return createPortal(
    <div className="relative isolate flex min-h-0 flex-1 flex-col overflow-hidden">
      {track?.album_art && (
        <div
          className="pointer-events-none absolute inset-0 -z-10 overflow-hidden"
          aria-hidden
        >
          {/* eslint-disable-next-line @next/next/no-img-element */}
          <img
            key={track.album_art}
            src={track.album_art}
            alt=""
            className="absolute inset-0 size-full scale-125 object-cover opacity-35 blur-3xl saturate-150"
          />
          <div className="absolute inset-0 bg-gradient-to-b from-background/40 via-background/70 to-background" />
        </div>
      )}

      <header className="flex shrink-0 items-center gap-3 px-4 pt-3 pb-2">
        {track?.album_art ? (
          // eslint-disable-next-line @next/next/no-img-element
          <img
            src={track.album_art}
            alt=""
            className="size-10 shrink-0 rounded-md object-cover"
          />
        ) : (
          <div className="flex size-10 shrink-0 items-center justify-center rounded-md bg-muted text-muted-foreground">
            <Music className="size-5" />
          </div>
        )}
        <div className="min-w-0 flex-1">
          <p
            className="truncate font-jp text-base font-semibold"
            title={track?.name}
          >
            {track?.name ?? "SingKana"}
          </p>
          {track && (
            <p className="truncate font-jp text-sm text-muted-foreground">
              {track.artists?.length ? track.artists.join(", ") : track.artist}
            </p>
          )}
        </div>
      </header>
      {track && <MiniProgress clock={clock} durationMs={track.duration_ms} />}

      <section className="relative min-h-0 flex-1" aria-label="Lyrics">
        {children}
      </section>
    </div>,
    container,
  );
}

function MiniProgress({
  clock,
  durationMs,
}: {
  clock: PlaybackClock;
  durationMs: number;
}) {
  // Whole-percent steps: a few re-renders per second at most.
  const pct = useClockValue(
    clock,
    (pos) =>
      durationMs > 0 ? Math.min(100, Math.floor((pos / durationMs) * 100)) : 0,
    0,
  );
  return (
    <div
      className="mx-4 h-0.5 shrink-0 overflow-hidden rounded-full bg-foreground/10"
      aria-hidden
    >
      <div
        className="h-full bg-foreground/60 transition-[width] duration-300"
        style={{ width: `${pct}%` }}
      />
    </div>
  );
}
