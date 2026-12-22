"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { ArrowRight, ChevronDown, Music2, RefreshCw, Radio, SquarePlay } from "lucide-react";
import { Button } from "@/components/ui/button";
import { LOGIN_URL } from "@/lib/api";
import { routes } from "@/lib/navigation";
import { useAuthStatus } from "@/lib/queries";
import { useYouTubeSync } from "@/lib/useYouTubeTrack";
import { cn } from "@/lib/utils";
import { guessSong } from "@/lib/youtube";
import { SearchBar } from "./SearchBar";
import { SiteHeader } from "./SiteHeader";
import { AuthErrorBanner } from "./StateViews";
import { ExtensionSteps, YOUTUBE_RED } from "./YouTubeSetup";

/**
 * Reads (once) and strips the `?auth_error=` the backend adds after a failed
 * login, and forwards old `/?song=` links to `/song?key=`.
 */
function useHomeParams(): [string | null, () => void] {
  const router = useRouter();
  const [error, setError] = useState<string | null>(null);
  useEffect(() => {
    const url = new URL(window.location.href);
    const song = url.searchParams.get("song");
    if (song) {
      router.replace(routes.song(song));
      return;
    }
    const e = url.searchParams.get("auth_error");
    if (e === null) return;
    // eslint-disable-next-line react-hooks/set-state-in-effect -- one-time read of the URL
    setError(e);
    url.searchParams.delete("auth_error");
    window.history.replaceState(null, "", url.pathname + url.search + url.hash);
  }, [router]);
  return [error, () => setError(null)];
}

/** Landing page: search, and the choice of live sync with Spotify or YouTube. */
export function Home() {
  const [authError, clearAuthError] = useHomeParams();

  useEffect(() => {
    document.title = "SingKana";
  }, []);

  return (
    <div className="flex min-h-dvh flex-col">
      <SiteHeader search={false} />

      <main className="flex flex-1 flex-col items-center px-4 pt-[10vh] pb-12 sm:pt-[14vh]">
        <div className="flex w-full max-w-2xl flex-col items-center gap-8 text-center">
          {authError && (
            <div className="w-full text-left">
              <AuthErrorBanner code={authError} onDismiss={clearAuthError} />
            </div>
          )}

          <div className="rise-in flex flex-col items-center gap-4">
            <span className="glass rounded-full px-3 py-1 text-xs text-muted-foreground">
              Romaji · かな · 振り仮名
            </span>
            <h1 className="text-4xl font-semibold tracking-tight text-balance sm:text-6xl">
              Sing along to <span className="brand-text font-jp">日本語</span> songs
            </h1>
            <p className="max-w-lg text-base text-balance text-muted-foreground sm:text-lg">
              Search any song and read its lyrics in romaji, kana or with furigana. No account needed.
            </p>
          </div>

          {/* z-30: the results dropdown must cover the cards below. */}
          <div className="rise-in relative z-30 w-full" style={{ animationDelay: "80ms" }}>
            <SearchBar size="lg" placeholder="Song title, artist or keywords…" />
            <p className="mt-3 text-xs text-muted-foreground/80">
              Try <span className="font-jp">アイドル</span>, YOASOBI or <span className="font-jp">夜に駆ける</span>
            </p>
          </div>

          <ExampleLine />

          <div className="flex w-full flex-col gap-3">
            <SpotifyCard />
            <YouTubeCard />
          </div>
        </div>
      </main>

      <footer className="px-4 pb-6 text-center text-xs text-muted-foreground/60">
        Lyrics from{" "}
        <a href="https://lrclib.net" target="_blank" rel="noreferrer" className="underline underline-offset-2">
          LRCLIB
        </a>
      </footer>
    </div>
  );
}

/** One lyric line shown the way SingKana renders it. */
function ExampleLine() {
  return (
    <figure
      className="rise-in w-full max-w-lg rounded-2xl px-6 py-5"
      style={{ animationDelay: "160ms" }}
      aria-label="Example: a lyric line with furigana and romaji"
    >
      <p lang="ja" className="font-jp text-xl leading-[2.2] text-foreground/90 sm:text-2xl">
        <ruby>
          無敵<rt>むてき</rt>
        </ruby>
        の
        <ruby>
          笑顔<rt>えがお</rt>
        </ruby>
        で
        <ruby>
          荒<rt>あ</rt>
        </ruby>
        らすメディア
      </p>
      <p lang="ja-Latn" className="mt-1 text-lg font-semibold tracking-tight sm:text-xl">
        muteki no egao de arasu media
      </p>
    </figure>
  );
}

/** Live sync with Spotify: connect, or open the live lyrics once connected. */
function SpotifyCard() {
  const auth = useAuthStatus();
  const connected = !!auth.data?.authenticated;
  return (
    <section
      className="glass rise-in flex w-full flex-col items-center gap-4 rounded-2xl p-5 text-left sm:flex-row"
      style={{ animationDelay: "240ms" }}
    >
      <div className="flex size-11 shrink-0 items-center justify-center rounded-xl bg-[#1ed760]/12 text-[#1ed760]">
        <Radio className="size-5" aria-hidden />
      </div>
      <div className="flex-1 max-sm:text-center">
        <h2 className="font-medium">Live sync with Spotify</h2>
        <p className="text-sm text-muted-foreground">
          {connected
            ? "Connected. Follow the song you're playing on Spotify, line by line."
            : "Optional. Connect to follow the song you're playing, line by line, in real time."}
        </p>
      </div>
      {connected ? (
        <Button asChild size="sm" className="rounded-full bg-[#1ed760] text-black hover:bg-[#1ed760]/90">
          <Link href={routes.spotify}>
            Open live lyrics <ArrowRight />
          </Link>
        </Button>
      ) : auth.isError ? (
        <Button variant="outline" size="sm" onClick={() => void auth.refetch()} className="rounded-full">
          <RefreshCw /> Login unavailable, retry
        </Button>
      ) : (
        <Button asChild size="sm" className="rounded-full bg-[#1ed760] text-black hover:bg-[#1ed760]/90">
          <a href={LOGIN_URL}>
            <Music2 /> Connect Spotify
          </a>
        </Button>
      )}
    </section>
  );
}

/**
 * Live sync from YouTube / YouTube Music through the SingKana Sync Chrome
 * extension: setup steps until it is installed, then a link to the live lyrics.
 */
function YouTubeCard() {
  const { connected, track } = useYouTubeSync();
  const [showSteps, setShowSteps] = useState(false);
  const playing = track?.isPlaying ? guessSong(track) : null;

  return (
    <section className="glass rise-in w-full rounded-2xl p-5 text-left" style={{ animationDelay: "320ms" }}>
      <div className="flex flex-col items-center gap-4 sm:flex-row">
        <div
          className="flex size-11 shrink-0 items-center justify-center rounded-xl"
          style={{ color: YOUTUBE_RED, backgroundColor: `${YOUTUBE_RED}1f` }}
        >
          <SquarePlay className="size-5" aria-hidden />
        </div>
        <div className="min-w-0 flex-1 max-sm:text-center">
          <h2 className="font-medium">Live sync with YouTube</h2>
          <p className="text-sm text-muted-foreground">
            {!connected ? (
              "Optional. Add the SingKana Sync extension to follow songs on YouTube, line by line."
            ) : playing ? (
              <>
                Now playing:{" "}
                <span className="font-jp text-foreground">
                  {playing.title}
                  {playing.artist && ` · ${playing.artist}`}
                </span>
              </>
            ) : (
              "Extension connected. Play a song on YouTube or YouTube Music to follow its lyrics."
            )}
          </p>
        </div>
        {connected ? (
          <Button asChild size="sm" className="rounded-full text-white hover:opacity-90" style={{ backgroundColor: YOUTUBE_RED }}>
            <Link href={routes.youtube}>
              Open live lyrics <ArrowRight />
            </Link>
          </Button>
        ) : (
          <Button
            size="sm"
            onClick={() => setShowSteps((v) => !v)}
            aria-expanded={showSteps}
            className="rounded-full text-white hover:opacity-90"
            style={{ backgroundColor: YOUTUBE_RED }}
          >
            <SquarePlay /> Connect YouTube
            <ChevronDown className={cn("transition-transform", showSteps && "rotate-180")} />
          </Button>
        )}
      </div>

      {!connected && showSteps && (
        <ExtensionSteps className="mt-4 border-t border-white/10 pt-4 animate-in fade-in" />
      )}
    </section>
  );
}
