"use client";

import type { ReactNode } from "react";
import {
  AlertTriangle,
  Disc3,
  Mic2,
  Music2,
  Podcast,
  RefreshCw,
  SearchX,
  WifiOff,
  X,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { LOGIN_URL } from "@/lib/api";
import type { Track } from "@/lib/types";
import { cn } from "@/lib/utils";

// ---------- not logged in ----------

export function LoginCard({ unavailable, onRetry }: { unavailable?: boolean; onRetry?: () => void }) {
  return (
    <Card>
      <CardHeader className="items-center text-center">
        <div className="mx-auto mb-2 flex size-14 items-center justify-center rounded-2xl bg-primary/10">
          <Mic2 className="size-7 text-primary" aria-hidden />
        </div>
        <CardTitle className="text-2xl">SingKana</CardTitle>
        <CardDescription className="text-balance">
          Live lyrics for the song playing on your Spotify, with Japanese shown as romaji, kana and
          furigana.
        </CardDescription>
      </CardHeader>
      <CardContent className="text-center font-jp text-sm text-muted-foreground">
        <p lang="ja">無敵の笑顔で荒らすメディア</p>
        <p className="mt-1 text-base text-foreground">muteki no egao de arasu media</p>
      </CardContent>
      <CardFooter className="flex-col gap-3">
        {unavailable ? (
          <>
            <p className="text-sm text-destructive">The server can&apos;t be reached right now.</p>
            <Button variant="outline" onClick={onRetry} className="w-full">
              <RefreshCw /> Try again
            </Button>
          </>
        ) : (
          <Button asChild size="lg" className="w-full">
            <a href={LOGIN_URL}>
              <Music2 /> Connect Spotify
            </a>
          </Button>
        )}
        <p className="text-center text-xs text-muted-foreground">
          Read-only access to what you&apos;re playing. Nothing is posted or controlled.
        </p>
      </CardFooter>
    </Card>
  );
}

const AUTH_ERRORS: Record<string, string> = {
  access_denied: "Spotify login was cancelled.",
  not_allowlisted:
    "This Spotify account isn't allowed to use this app yet. While the app is in Spotify's development mode, the owner has to add each user by hand.",
  exchange_failed: "Spotify didn't accept the login. Please try again.",
  profile_failed: "Couldn't read your Spotify profile. Please try again.",
  session_failed: "Couldn't start a session. Please try again.",
};

export function AuthErrorBanner({ code, onDismiss }: { code: string; onDismiss: () => void }) {
  return (
    <Banner tone="error" onDismiss={onDismiss}>
      {AUTH_ERRORS[code] ?? `Login failed (${code}). Please try again.`}
    </Banner>
  );
}

// ---------- loading ----------

export function FullPageLoading() {
  return (
    <main className="flex flex-1 items-center justify-center p-6" aria-busy>
      <div className="flex w-full max-w-md flex-col items-center gap-4">
        <Skeleton className="size-14 rounded-2xl" />
        <Skeleton className="h-7 w-48" />
        <Skeleton className="h-4 w-72" />
      </div>
    </main>
  );
}

export function PlayerCardSkeleton() {
  return (
    <div className="flex flex-col gap-4" aria-busy>
      <Skeleton className="aspect-square w-full max-w-80 rounded-xl max-lg:hidden" />
      <div className="flex items-center gap-3 lg:block">
        <Skeleton className="size-16 shrink-0 rounded-lg lg:hidden" />
        <div className="flex flex-1 flex-col gap-2">
          <Skeleton className="h-6 w-3/4" />
          <Skeleton className="h-4 w-1/2" />
        </div>
      </div>
      <Skeleton className="h-1.5 w-full" />
    </div>
  );
}

export function LyricsSkeleton() {
  const widths = ["w-2/3", "w-1/2", "w-3/4", "w-2/5", "w-3/5", "w-1/2", "w-2/3"];
  return (
    <div className="flex flex-col items-center gap-7 py-16" aria-busy aria-label="Loading lyrics">
      {widths.map((w, i) => (
        <div key={i} className={cn("flex flex-col items-center gap-2", w)}>
          <Skeleton className="h-3 w-3/5" />
          <Skeleton className="h-6 w-full" />
        </div>
      ))}
    </div>
  );
}

// ---------- empty / unavailable states ----------

function StateMessage({
  icon,
  title,
  children,
  action,
}: {
  icon: ReactNode;
  title: string;
  children?: ReactNode;
  action?: ReactNode;
}) {
  return (
    <div className="flex h-full min-h-72 flex-col items-center justify-center gap-3 px-6 py-16 text-center">
      <div className="flex size-14 items-center justify-center rounded-full bg-muted text-muted-foreground [&_svg]:size-7">
        {icon}
      </div>
      <h2 className="text-lg font-semibold">{title}</h2>
      {children && <div className="max-w-sm text-sm text-balance text-muted-foreground">{children}</div>}
      {action}
    </div>
  );
}

export function IdleView() {
  return (
    <StateMessage icon={<Disc3 />} title="Nothing playing">
      Start a song on any Spotify device. Lyrics show up here within a few seconds.
    </StateMessage>
  );
}

export function WaitingView() {
  return (
    <StateMessage icon={<WifiOff />} title="Waiting for Spotify">
      Your playback will show up as soon as Spotify answers.
    </StateMessage>
  );
}

export function UnsupportedContentView({ type }: { type: string }) {
  const what = type === "ad" ? "an ad" : type === "episode" ? "a podcast episode" : "something other than a song";
  return (
    <StateMessage icon={<Podcast />} title="Lyrics unavailable for this content">
      Spotify is playing {what}. Lyrics are only available for songs.
    </StateMessage>
  );
}

export function LyricsNotFoundView({ track }: { track: Track }) {
  return (
    <StateMessage icon={<SearchX />} title="No lyrics found">
      <p>
        LRCLIB has no lyrics for <span className="font-jp text-foreground">{track.name}</span> by{" "}
        <span className="font-jp text-foreground">{track.artist || "unknown artist"}</span>
        {track.is_local && " (local file)"}.
      </p>
      <p className="mt-2">
        You can add them at{" "}
        <a href="https://lrclib.net" target="_blank" rel="noreferrer" className="underline underline-offset-4">
          lrclib.net
        </a>
        .
      </p>
    </StateMessage>
  );
}

export function InstrumentalView() {
  return (
    <StateMessage icon={<Music2 />} title="Instrumental ♪">
      This track has no vocals.
    </StateMessage>
  );
}

export function LyricsErrorView({ onRetry, retrying }: { onRetry: () => void; retrying: boolean }) {
  return (
    <StateMessage
      icon={<WifiOff />}
      title="Couldn't load lyrics"
      action={
        <Button variant="outline" size="sm" onClick={onRetry} disabled={retrying}>
          <RefreshCw className={cn(retrying && "animate-spin")} /> Retry
        </Button>
      }
    >
      The lyrics service didn&apos;t respond. This is usually temporary.
    </StateMessage>
  );
}

// ---------- non-blocking banner ----------

export function Banner({
  tone = "warning",
  children,
  onDismiss,
}: {
  tone?: "warning" | "error";
  children: ReactNode;
  onDismiss?: () => void;
}) {
  return (
    <div
      role="status"
      className={cn(
        "flex items-start gap-2 rounded-lg border px-3 py-2 text-sm backdrop-blur",
        tone === "error"
          ? "border-destructive/40 bg-destructive/10 text-destructive"
          : "border-amber-500/30 bg-amber-500/10 text-amber-200",
      )}
    >
      <AlertTriangle className="mt-0.5 size-4 shrink-0" aria-hidden />
      <div className="flex-1">{children}</div>
      {onDismiss && (
        <button onClick={onDismiss} className="opacity-70 hover:opacity-100" aria-label="Dismiss">
          <X className="size-4" />
        </button>
      )}
    </div>
  );
}

export function StatusBadge({ children, className }: { children: ReactNode; className?: string }) {
  return (
    <Badge variant="secondary" className={cn("gap-1", className)}>
      {children}
    </Badge>
  );
}
