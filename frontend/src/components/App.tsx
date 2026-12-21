"use client";

import { useEffect, useState } from "react";
import { useSongKey } from "@/lib/navigation";
import { useAuthStatus } from "@/lib/queries";
import { Home } from "./Home";
import { Player } from "./Player";
import { SongView } from "./SongView";
import { FullPageLoading } from "./StateViews";

/** Reads (once) and strips the `?auth_error=` the backend adds after a failed login. */
function useAuthError(): [string | null, () => void] {
  const [error, setError] = useState<string | null>(null);
  useEffect(() => {
    const url = new URL(window.location.href);
    const e = url.searchParams.get("auth_error");
    if (e === null) return;
    // eslint-disable-next-line react-hooks/set-state-in-effect -- one-time read of the URL
    setError(e);
    url.searchParams.delete("auth_error");
    window.history.replaceState(null, "", url.pathname + url.search + url.hash);
  }, []);
  return [error, () => setError(null)];
}

/** Briefly wait for the login check, so connected users don't see home flash by. */
const AUTH_WAIT_MS = 600;

function useElapsed(ms: number): boolean {
  const [done, setDone] = useState(false);
  useEffect(() => {
    const id = setTimeout(() => setDone(true), ms);
    return () => clearTimeout(id);
  }, [ms]);
  return done;
}

/**
 * Spotify is optional. A song opened from search (`?song=`) is shown to
 * everyone; otherwise connected users get live lyrics and everyone else the
 * search-first home page.
 */
export function App() {
  const auth = useAuthStatus();
  const [authError, clearAuthError] = useAuthError();
  const song = useSongKey();
  const waitedForAuth = useElapsed(AUTH_WAIT_MS);

  if (song) return <SongView key={song} songKey={song} />;
  if (auth.isPending && !waitedForAuth) return <FullPageLoading />;
  if (auth.data?.authenticated) return <Player />;
  return (
    <Home
      authError={authError}
      onDismissAuthError={clearAuthError}
      serverDown={auth.isError}
      onRetry={() => void auth.refetch()}
    />
  );
}
