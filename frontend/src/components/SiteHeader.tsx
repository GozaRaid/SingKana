"use client";

import { useState, type ReactNode } from "react";
import Link from "next/link";
import { LogOut, Music2, Radio, SquarePlay } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { LOGIN_URL } from "@/lib/api";
import { routes } from "@/lib/navigation";
import { useAuthStatus, useLogout } from "@/lib/queries";
import { cn } from "@/lib/utils";
import { SearchBar } from "./SearchBar";
import { YOUTUBE_RED } from "./YouTubeSetup";

/** The SingKana mark: links back to the home page. */
export function Logo({ className }: { className?: string }) {
  return (
    <Link
      href={routes.home}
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
    </Link>
  );
}

/** Header link to the other live-sync page. */
export function SwitchSourceLink({ to }: { to: "spotify" | "youtube" }) {
  const spotify = to === "spotify";
  return (
    <Button asChild variant="ghost" size="sm" title={spotify ? "Live lyrics from Spotify" : "Live lyrics from YouTube"}>
      <Link href={spotify ? routes.spotify : routes.youtube}>
        {spotify ? (
          <Radio className="text-[#1ed760]" />
        ) : (
          <SquarePlay style={{ color: YOUTUBE_RED }} />
        )}
        <span className="max-sm:hidden">{spotify ? "Spotify" : "YouTube"}</span>
      </Link>
    </Button>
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
