"use client";

import { useEffect, useState } from "react";
import { HardDrive, Languages, Pause, SlidersHorizontal } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { ApiError } from "@/lib/api";
import { useLyrics } from "@/lib/queries";
import { useDocumentPip } from "@/lib/useDocumentPip";
import { useNowPlaying } from "@/lib/useNowPlaying";
import { usePlaybackClock } from "@/lib/usePlaybackClock";
import { useDisplayMode, useMacrons, useOffset } from "@/lib/useStored";
import type { Lyrics, Track } from "@/lib/types";
import { cn } from "@/lib/utils";
import { DisplayModeTabs } from "./DisplayModeTabs";
import { PIP_SIZE, PipActiveView, PipButton, PipLyricsPortal } from "./LyricsPip";
import { LyricsViewer } from "./LyricsViewer";
import { OffsetControl } from "./OffsetControl";
import { PlayerCard } from "./PlayerCard";
import { SiteHeader, SwitchSourceLink } from "./SiteHeader";
import {
  Banner,
  IdleView,
  InstrumentalView,
  LyricsErrorView,
  LyricsNotFoundView,
  LyricsSkeleton,
  PlayerCardSkeleton,
  StatusBadge,
  UnsupportedContentView,
  WaitingView,
} from "./StateViews";

/** Live lyrics for what the connected Spotify account is playing. */
export function Player() {
  const pip = useDocumentPip();
  const np = useNowPlaying(true, { alwaysVisible: !!pip.window });
  const sample = np.data;
  const clock = usePlaybackClock(sample);

  // The PiP window stays visible when this tab is hidden: animate from it.
  useEffect(() => {
    clock.setFrameWindow(pip.window);
  }, [clock, pip.window]);

  const togglePip = () => {
    if (pip.window) {
      pip.close();
      return;
    }
    pip.open(PIP_SIZE).catch(() =>
      toast.error("Couldn't open the Picture-in-Picture window."),
    );
  };
  const track = sample?.type === "track" ? sample.track : null;
  const paused = sample?.type === "track" && !sample.is_playing;

  const lyricsQ = useLyrics(track?.key ?? null);
  const lyrics = lyricsQ.data;

  const mode = useDisplayMode();
  const macrons = useMacrons();
  const offset = useOffset(track?.key ?? null);
  const [showControls, setShowControls] = useState(false);

  useDocumentTitle(track);

  let body;
  if (!sample) {
    body = np.isError ? <WaitingView /> : <LyricsSkeleton />;
  } else if (sample.type === undefined) {
    body = <IdleView />;
  } else if (sample.type !== "track") {
    body = <UnsupportedContentView type={sample.type} />;
  } else if (lyricsQ.isPending) {
    body = <LyricsSkeleton />;
  } else if (lyricsQ.isError || !lyrics) {
    body = (
      <LyricsErrorView
        onRetry={() => void lyricsQ.refetch()}
        retrying={lyricsQ.isFetching}
      />
    );
  } else if (lyrics.status === "instrumental") {
    body = <InstrumentalView />;
  } else if (lyrics.status === "not_found" || lyrics.lines.length === 0) {
    body = <LyricsNotFoundView track={sample.track} />;
  } else {
    body = (
      <LyricsViewer
        lyrics={lyrics}
        clock={clock}
        offsetMs={offset}
        mode={mode}
        macrons={macrons}
      />
    );
  }

  return (
    <div className="relative isolate flex h-dvh flex-col overflow-hidden">
      <Backdrop src={track?.album_art} />

      <SiteHeader
        actions={
          <>
            <SwitchSourceLink to="youtube" />
            {pip.supported && (
              <PipButton open={!!pip.window} onToggle={togglePip} />
            )}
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

      <NowPlayingBanner
        error={np.error}
        backoffUntil={np.backoffUntil}
        hasData={!!sample}
      />

      <main className="grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)] grid-rows-[auto_minmax(0,1fr)] gap-4 px-4 pb-4 lg:grid-cols-[minmax(260px,340px)_minmax(0,1fr)] lg:grid-rows-1 lg:gap-10 lg:px-10 lg:pb-8">
        <aside className="flex min-h-0 flex-col gap-5 lg:overflow-y-auto lg:py-4">
          {track ? (
            <PlayerCard
              track={track}
              clock={clock}
              badges={
                <TrackBadges track={track} paused={paused} lyrics={lyrics} />
              }
            />
          ) : !sample && !np.isError ? (
            <PlayerCardSkeleton />
          ) : null}

          <div
            className={cn(
              "glass flex flex-col gap-5 rounded-2xl p-4",
              !showControls && "max-lg:hidden",
            )}
          >
            <DisplayModeTabs />
            {track && lyrics?.status === "synced" && (
              <OffsetControl key={track.key} trackKey={track.key} />
            )}
          </div>

          {lyrics?.source === "lrclib" && (
            <p className="text-xs text-muted-foreground/70 max-lg:hidden">
              Lyrics from{" "}
              <a
                href="https://lrclib.net"
                target="_blank"
                rel="noreferrer"
                className="underline underline-offset-2"
              >
                LRCLIB
              </a>
            </p>
          )}
        </aside>

        <section className="relative min-h-0" aria-label="Lyrics">
          {pip.container ? <PipActiveView onReturn={pip.close} /> : body}
        </section>
      </main>

      {pip.container && (
        <PipLyricsPortal container={pip.container} track={track} clock={clock}>
          {body}
        </PipLyricsPortal>
      )}
    </div>
  );
}

function TrackBadges({
  track,
  paused,
  lyrics,
}: {
  track: Track;
  paused: boolean;
  lyrics?: Lyrics;
}) {
  return (
    <>
      {paused && (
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
      {track.is_local && (
        <StatusBadge>
          <HardDrive /> Local file
        </StatusBadge>
      )}
    </>
  );
}

/** Blurred album art tinting the animated background. */
export function Backdrop({ src }: { src?: string }) {
  return (
    <div
      className="pointer-events-none absolute inset-0 -z-10 overflow-hidden"
      aria-hidden
    >
      {src && (
        // eslint-disable-next-line @next/next/no-img-element
        <img
          key={src}
          src={src}
          alt=""
          className="absolute inset-0 size-full scale-125 object-cover opacity-30 blur-3xl saturate-150 animate-in fade-in duration-1000"
        />
      )}
      {/* Lets the site's animated background show through, but keeps text readable. */}
      <div className="absolute inset-0 bg-gradient-to-b from-black/30 via-black/60 to-black/85" />
    </div>
  );
}

/** Non-blocking notice while now-playing polling is failing or backing off. */
function NowPlayingBanner({
  error,
  backoffUntil,
  hasData,
}: {
  error: Error | null;
  backoffUntil: number;
  hasData: boolean;
}) {
  const seconds = useCountdown(backoffUntil);
  if (!error || (error instanceof ApiError && error.status === 401))
    return null;

  let msg: string;
  if (seconds > 0) {
    msg = `Spotify is limiting requests. Checking again in ${seconds} s.`;
  } else if (error instanceof ApiError && error.status === 403) {
    msg =
      "Spotify refused to share your playback. Try logging out and in again.";
  } else if (error instanceof ApiError && error.status === 503) {
    msg = "Spotify is limiting requests. Retrying shortly.";
  } else {
    msg = "Can't reach Spotify right now. Retrying automatically.";
  }
  return (
    <div className="px-4 pb-2 lg:px-10">
      <Banner>
        {msg}
        {hasData && (
          <span className="opacity-70"> Showing the last known state.</span>
        )}
      </Banner>
    </div>
  );
}

/** Whole seconds until `deadline` (epoch ms), ticking down once a second. */
function useCountdown(deadline: number): number {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    if (!deadline) return;
    setNow(Date.now()); // eslint-disable-line react-hooks/set-state-in-effect
    const id = setInterval(() => {
      const t = Date.now();
      setNow(t);
      if (t >= deadline) clearInterval(id);
    }, 1000);
    return () => clearInterval(id);
  }, [deadline]);
  return deadline ? Math.max(0, Math.ceil((deadline - now) / 1000)) : 0;
}

function useDocumentTitle(track: Track | null) {
  useEffect(() => {
    document.title = track
      ? `${track.name} · ${track.artist} — SingKana`
      : "SingKana";
  }, [track]);
}
