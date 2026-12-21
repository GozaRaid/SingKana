"use client";

import { Music2, RefreshCw, Radio } from "lucide-react";
import { Button } from "@/components/ui/button";
import { LOGIN_URL } from "@/lib/api";
import { SearchBar } from "./SearchBar";
import { SiteHeader } from "./SiteHeader";
import { AuthErrorBanner } from "./StateViews";

/** Landing page for visitors not connected to Spotify: search first. */
export function Home({
  authError,
  onDismissAuthError,
  serverDown,
  onRetry,
}: {
  authError: string | null;
  onDismissAuthError: () => void;
  serverDown: boolean;
  onRetry: () => void;
}) {
  return (
    <div className="flex min-h-dvh flex-col">
      <SiteHeader search={false} />

      <main className="flex flex-1 flex-col items-center px-4 pt-[10vh] pb-12 sm:pt-[14vh]">
        <div className="flex w-full max-w-2xl flex-col items-center gap-8 text-center">
          {authError && (
            <div className="w-full text-left">
              <AuthErrorBanner code={authError} onDismiss={onDismissAuthError} />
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

          <SpotifyCard serverDown={serverDown} onRetry={onRetry} />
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

function SpotifyCard({ serverDown, onRetry }: { serverDown: boolean; onRetry: () => void }) {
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
          Optional. Connect to follow the song you&apos;re playing, line by line, in real time.
        </p>
      </div>
      {serverDown ? (
        <Button variant="outline" size="sm" onClick={onRetry} className="rounded-full">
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
