"use client";

import { useEffect, useState } from "react";
import { useSearchParams } from "next/navigation";
import { ExternalLink, Music2, Radio, RefreshCw, SquarePlay } from "lucide-react";
import { Button } from "@/components/ui/button";
import { LOGIN_URL } from "@/lib/api";
import { useAuthStatus } from "@/lib/queries";
import { useYouTubeSync } from "@/lib/useYouTubeTrack";
import { trackIdentity } from "@/lib/youtube";
import { Player } from "./Player";
import { SiteHeader } from "./SiteHeader";
import { SongView } from "./SongView";
import { FullPageLoading, SongNotFoundView, StateMessage } from "./StateViews";
import { ExtensionSteps, YOUTUBE_RED } from "./YouTubeSetup";
import { YouTubeView } from "./YouTubeView";

/** How long to wait for the extension to answer before saying it's missing. */
const DETECT_WAIT_MS = 1200;
/** How long to wait for the Spotify login check before showing the connect prompt. */
const AUTH_WAIT_MS = 600;

function useElapsed(ms: number): boolean {
  const [done, setDone] = useState(false);
  useEffect(() => {
    const id = setTimeout(() => setDone(true), ms);
    return () => clearTimeout(id);
  }, [ms]);
  return done;
}

/** A page with the site header and one centred message. */
function MessagePage({ children }: { children: React.ReactNode }) {
  return (
    <div className="flex min-h-dvh flex-col">
      <SiteHeader />
      <main className="flex flex-1 items-center justify-center px-4 pb-12">{children}</main>
    </div>
  );
}

// ---------- /spotify ----------

/** Live Spotify lyrics, or a prompt to connect Spotify. */
export function SpotifyPage() {
  const auth = useAuthStatus();
  // Wait briefly for the login check (as long as it takes, if it is slow,
  // would hide this page behind a skeleton): connected users then never see
  // the prompt flash by, and it switches to the lyrics as soon as it answers.
  const waited = useElapsed(AUTH_WAIT_MS);

  if (auth.data?.authenticated) return <Player />;
  if (auth.isPending && !waited) return <FullPageLoading />;

  return (
    <MessagePage>
      <StateMessage
        icon={<Radio />}
        title="Connect Spotify for live lyrics"
        action={
          auth.isError ? (
            <Button variant="outline" size="sm" onClick={() => void auth.refetch()} className="rounded-full">
              <RefreshCw /> Login unavailable, retry
            </Button>
          ) : (
            <Button asChild size="sm" className="rounded-full bg-[#1ed760] text-black hover:bg-[#1ed760]/90">
              <a href={LOGIN_URL}>
                <Music2 /> Connect Spotify
              </a>
            </Button>
          )
        }
      >
        Once connected, the song you play on Spotify shows up here, line by line.
      </StateMessage>
    </MessagePage>
  );
}

// ---------- /youtube ----------

/** Live YouTube lyrics, or how to install / use the SingKana Sync extension. */
export function YouTubePage() {
  const { connected, track } = useYouTubeSync();
  const waited = useElapsed(DETECT_WAIT_MS);

  if (track) return <YouTubeView key={trackIdentity(track)} track={track} />;
  if (!connected && !waited) return <FullPageLoading />;

  if (!connected) {
    return (
      <MessagePage>
        <StateMessage icon={<SquarePlay />} title="Install SingKana Sync to follow YouTube">
          <p>The Chrome extension tells SingKana what you&apos;re playing on YouTube or YouTube Music.</p>
          <ExtensionSteps className="mx-auto mt-4 max-w-md" />
        </StateMessage>
      </MessagePage>
    );
  }

  return (
    <MessagePage>
      <StateMessage
        icon={<SquarePlay />}
        title="Play a song on YouTube"
        action={
          <Button asChild size="sm" className="rounded-full text-white hover:opacity-90" style={{ backgroundColor: YOUTUBE_RED }}>
            <a href="https://music.youtube.com" target="_blank" rel="noreferrer">
              Open YouTube Music <ExternalLink className="opacity-70" />
            </a>
          </Button>
        }
      >
        The extension is connected. Start a song on YouTube or YouTube Music and its lyrics follow along here.
      </StateMessage>
    </MessagePage>
  );
}

// ---------- /song?key= ----------

/** A song picked from search. Uses useSearchParams: render inside <Suspense>. */
export function SongPage() {
  const key = useSearchParams().get("key");
  if (!key) {
    return (
      <MessagePage>
        <SongNotFoundView />
      </MessagePage>
    );
  }
  return <SongView key={key} songKey={key} />;
}
