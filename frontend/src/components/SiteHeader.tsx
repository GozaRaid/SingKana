"use client";

import { useState, type ReactNode } from "react";
import { LogOut, Music2 } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { LOGIN_URL } from "@/lib/api";
import { closeSong } from "@/lib/navigation";
import { useAuthStatus, useLogout } from "@/lib/queries";
import { cn } from "@/lib/utils";
import { SearchBar } from "./SearchBar";

/** The SingKana mark: links back to the start (home, or live lyrics when connected). */
export function Logo({ className }: { className?: string }) {
  return (
    <button
      type="button"
      onClick={closeSong}
      aria-label="SingKana home"
      className={cn("flex shrink-0 items-center gap-2 rounded-lg font-semibold tracking-tight", className)}
    >
      <span
        aria-hidden
        className="flex size-7 items-center justify-center rounded-lg bg-gradient-to-br from-brand-1 to-brand-2 font-jp text-sm font-bold text-black shadow-[0_0_20px_-4px_var(--brand-1)]"
      >
        歌
      </span>
      <span>SingKana</span>
    </button>
  );
}

/**
 * Top bar: logo, search (unless `search` is false) and the account area.
 * On small screens the search moves onto its own row.
 */
export function SiteHeader({ search = true, actions }: { search?: boolean; actions?: ReactNode }) {
  return (
    <header className="relative z-40 flex flex-wrap items-center gap-x-3 gap-y-2 px-4 py-3 lg:px-10">
      <Logo />
      {search && (
        <div className="order-last w-full sm:order-none sm:mx-auto sm:w-auto sm:max-w-md sm:flex-1">
          <SearchBar />
        </div>
      )}
      <div className={cn("ml-auto flex items-center gap-1", search && "sm:ml-0")}>
        {actions}
        <AccountControls />
      </div>
    </header>
  );
}

/** "Connect Spotify" when logged out; avatar and log-out button when connected. */
export function AccountControls() {
  const auth = useAuthStatus();
  const logout = useLogout();

  if (auth.isPending) return <Skeleton className="h-8 w-28 rounded-full" />;

  if (!auth.data?.authenticated) {
    if (auth.isError) return null;
    return (
      <Button asChild variant="ghost" size="sm" className="rounded-full border border-white/10 hover:bg-white/10">
        <a href={LOGIN_URL} title="Connect Spotify to follow the song you're playing, live">
          <Music2 className="text-[#1ed760]" />
          <span>
            <span className="max-sm:hidden">Connect </span>Spotify
          </span>
        </a>
      </Button>
    );
  }

  const user = auth.data.user;
  return (
    <>
      {user?.display_name && (
        <div className="mr-1 flex min-w-0 items-center gap-2">
          <Avatar src={user.avatar_url || null} name={user.display_name} />
          <span className="max-w-32 truncate text-sm text-muted-foreground max-md:hidden">{user.display_name}</span>
        </div>
      )}
      <Button
        variant="ghost"
        size="sm"
        disabled={logout.isPending}
        title="Disconnect Spotify"
        onClick={() =>
          logout.mutate(undefined, {
            onError: () => toast.error("Logout failed on the server; you are logged out here."),
          })
        }
      >
        <LogOut /> <span className="max-sm:hidden">Log out</span>
      </Button>
    </>
  );
}

/** Spotify profile picture, or the name's first letter if there is none. */
function Avatar({ src, name }: { src: string | null; name: string }) {
  const [failed, setFailed] = useState(false);
  if (src && !failed) {
    return (
      // Spotify's CDN serves already-sized images; no Next image optimisation needed.
      // eslint-disable-next-line @next/next/no-img-element
      <img
        src={src}
        alt=""
        aria-hidden
        referrerPolicy="no-referrer"
        onError={() => setFailed(true)}
        className="size-7 shrink-0 rounded-full object-cover ring-1 ring-border"
      />
    );
  }
  return (
    <span
      aria-hidden
      className="flex size-7 shrink-0 items-center justify-center rounded-full bg-muted text-xs font-semibold uppercase text-muted-foreground ring-1 ring-border"
    >
      {Array.from(name.trim())[0] ?? "?"}
    </span>
  );
}
