"use client";

import { useEffect, useState } from "react";
import { useAuthStatus } from "@/lib/queries";
import { Player } from "./Player";
import { AuthErrorBanner, FullPageLoading, LoginCard } from "./StateViews";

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

export function App() {
  const auth = useAuthStatus();
  const [authError, clearAuthError] = useAuthError();

  if (auth.isPending) return <FullPageLoading />;

  if (!auth.data?.authenticated) {
    return (
      <main className="flex flex-1 items-center justify-center p-6">
        <div className="flex w-full max-w-md flex-col gap-4">
          {authError && <AuthErrorBanner code={authError} onDismiss={clearAuthError} />}
          <LoginCard unavailable={auth.isError} onRetry={() => void auth.refetch()} />
        </div>
      </main>
    );
  }

  return <Player userName={auth.data.user?.display_name ?? null} avatarUrl={auth.data.user?.avatar_url || null} />;
}
