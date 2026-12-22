"use client";

import { useEffect, useId, useRef, useState } from "react";
import { AlertTriangle, Loader2, Search, SearchX, X } from "lucide-react";
import { MIN_SEARCH_LENGTH } from "@/lib/api";
import { formatTime } from "@/lib/format";
import { useOpenSong } from "@/lib/navigation";
import { useSearch } from "@/lib/queries";
import type { SearchHit } from "@/lib/types";
import { cn } from "@/lib/utils";
import { SongCover } from "./SongCover";

/**
 * How long typing must pause before a search runs. Searching only starts
 * once the user has stopped typing; Enter searches right away.
 */
export const SEARCH_DEBOUNCE_MS = 700;

const normalize = (s: string) => s.trim().replace(/\s+/g, " ");
const longEnough = (s: string) => Array.from(normalize(s)).length >= MIN_SEARCH_LENGTH;

/**
 * Song search with a results dropdown. Picking a result opens its lyrics.
 * While a Japanese IME is composing, nothing is searched.
 */
export function SearchBar({
  size = "md",
  className,
  placeholder = "Search songs, artists or lyrics…",
}: {
  size?: "md" | "lg";
  className?: string;
  placeholder?: string;
}) {
  const openSong = useOpenSong();
  const [text, setText] = useState("");
  /** The query actually searched: `text` once typing has paused. */
  const [query, setQuery] = useState("");
  const [open, setOpen] = useState(false);
  const [highlight, setHighlight] = useState(-1);
  const composing = useRef(false);
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const rootRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const listId = useId();

  const search = useSearch(query);
  const hits = search.data ?? [];

  /** Results on screen belong to an older query than the text in the box. */
  const stale = normalize(text) !== query || search.isPlaceholderData;
  const waiting = longEnough(text) && (normalize(text) !== query || search.isFetching);
  const showPanel = open && longEnough(text);
  const lg = size === "lg";

  const commit = (v: string) => {
    clearTimeout(timer.current);
    setQuery(normalize(v));
  };
  const schedule = (v: string) => {
    clearTimeout(timer.current);
    if (composing.current) return;
    timer.current = setTimeout(() => commit(v), SEARCH_DEBOUNCE_MS);
  };
  useEffect(() => () => clearTimeout(timer.current), []);

  // Close when clicking or tapping outside.
  useEffect(() => {
    if (!open) return;
    const onDown = (e: PointerEvent) => {
      if (!rootRef.current?.contains(e.target as Node)) setOpen(false);
    };
    document.addEventListener("pointerdown", onDown);
    return () => document.removeEventListener("pointerdown", onDown);
  }, [open]);

  // "/" focuses the search from anywhere on the page.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== "/" || e.ctrlKey || e.metaKey || e.altKey) return;
      const t = e.target as HTMLElement | null;
      if (t && (t.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(t.tagName))) return;
      e.preventDefault();
      inputRef.current?.focus();
    };
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, []);

  const pick = (hit: SearchHit) => {
    setOpen(false);
    setHighlight(-1);
    inputRef.current?.blur();
    openSong(hit);
  };

  const clear = () => {
    clearTimeout(timer.current);
    setText("");
    setQuery("");
    setHighlight(-1);
    inputRef.current?.focus();
  };

  const onKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.nativeEvent.isComposing || composing.current) return;
    switch (e.key) {
      case "Enter":
        e.preventDefault();
        if (highlight >= 0 && hits[highlight] && !stale) pick(hits[highlight]);
        else {
          commit(text);
          setOpen(true);
        }
        break;
      case "ArrowDown":
        e.preventDefault();
        setOpen(true);
        if (hits.length) setHighlight((i) => (i + 1) % hits.length);
        break;
      case "ArrowUp":
        e.preventDefault();
        if (hits.length) setHighlight((i) => (i <= 0 ? hits.length - 1 : i - 1));
        break;
      case "Escape":
        if (open) setOpen(false);
        else if (text) clear();
        else inputRef.current?.blur();
        break;
    }
  };

  return (
    <div ref={rootRef} className={cn("relative w-full", className)}>
      <div
        className={cn(
          "glass group flex items-center gap-2 rounded-full transition-[box-shadow,border-color,background-color] duration-300",
          "focus-within:border-white/20 focus-within:bg-white/[0.07] focus-within:shadow-[0_0_0_4px_oklch(0.8_0.13_350/12%),0_8px_40px_-8px_oklch(0.7_0.17_295/35%)]",
          lg ? "h-14 px-5" : "h-10 px-3.5",
        )}
      >
        {waiting ? (
          <Loader2 className={cn("shrink-0 animate-spin text-muted-foreground", lg ? "size-5" : "size-4")} aria-hidden />
        ) : (
          <Search
            className={cn(
              "shrink-0 text-muted-foreground transition-colors group-focus-within:text-foreground",
              lg ? "size-5" : "size-4",
            )}
            aria-hidden
          />
        )}
        <input
          ref={inputRef}
          type="search"
          role="combobox"
          aria-label="Search songs"
          aria-expanded={showPanel}
          aria-controls={listId}
          aria-autocomplete="list"
          aria-activedescendant={showPanel && highlight >= 0 ? `${listId}-${highlight}` : undefined}
          autoComplete="off"
          spellCheck={false}
          enterKeyHint="search"
          placeholder={placeholder}
          value={text}
          onChange={(e) => {
            setText(e.target.value);
            setOpen(true);
            setHighlight(-1);
            schedule(e.target.value);
          }}
          onCompositionStart={() => {
            composing.current = true;
            clearTimeout(timer.current);
          }}
          onCompositionEnd={(e) => {
            composing.current = false;
            schedule(e.currentTarget.value);
          }}
          onFocus={() => setOpen(true)}
          onKeyDown={onKeyDown}
          className={cn(
            "min-w-0 flex-1 bg-transparent font-jp outline-none placeholder:text-muted-foreground/70 [&::-webkit-search-cancel-button]:hidden",
            lg ? "text-lg" : "text-sm",
          )}
        />
        {text ? (
          <button
            type="button"
            onClick={clear}
            className="flex size-6 shrink-0 items-center justify-center rounded-full text-muted-foreground transition-colors hover:bg-white/10 hover:text-foreground"
            aria-label="Clear search"
          >
            <X className="size-4" />
          </button>
        ) : (
          <kbd
            className="hidden shrink-0 rounded-md border border-white/10 px-1.5 font-mono text-[0.7rem] text-muted-foreground sm:block"
            aria-hidden
          >
            /
          </kbd>
        )}
      </div>

      {showPanel && (
        <div
          className="glass absolute inset-x-0 top-full z-50 mt-2 overflow-hidden rounded-2xl bg-neutral-950/95 text-left shadow-2xl shadow-black/60 animate-in fade-in slide-in-from-top-1 duration-200"
          onPointerDown={(e) => e.preventDefault() /* keep focus in the input */}
        >
          <ResultsPanel
            listId={listId}
            hits={hits}
            highlight={highlight}
            onHighlight={setHighlight}
            onPick={pick}
            stale={stale}
            query={query}
            state={
              search.isError && !search.data
                ? "error"
                : !search.data
                  ? "loading"
                  : hits.length === 0 && !stale
                    ? "empty"
                    : "results"
            }
            onRetry={() => void search.refetch()}
          />
        </div>
      )}
    </div>
  );
}

function ResultsPanel({
  listId,
  hits,
  highlight,
  onHighlight,
  onPick,
  stale,
  query,
  state,
  onRetry,
}: {
  listId: string;
  hits: SearchHit[];
  highlight: number;
  onHighlight: (i: number) => void;
  onPick: (h: SearchHit) => void;
  stale: boolean;
  query: string;
  state: "loading" | "error" | "empty" | "results";
  onRetry: () => void;
}) {
  if (state === "loading") {
    return (
      <ul id={listId} role="listbox" aria-label="Search results" aria-busy className="flex flex-col gap-1 p-2">
        {[0, 1, 2, 3].map((i) => (
          <li key={i} className="flex items-center gap-3 rounded-xl px-2 py-2">
            <div className="size-11 animate-pulse rounded-lg bg-white/[0.06]" />
            <div className="flex flex-1 flex-col gap-2">
              <div className="h-3.5 w-1/2 animate-pulse rounded bg-white/[0.08]" />
              <div className="h-3 w-1/3 animate-pulse rounded bg-white/[0.05]" />
            </div>
          </li>
        ))}
      </ul>
    );
  }
  if (state === "error") {
    return (
      <div className="flex flex-col items-center gap-2 px-6 py-8 text-center text-sm text-muted-foreground">
        <AlertTriangle className="size-5" aria-hidden />
        <p>Search isn&apos;t available right now.</p>
        <button onClick={onRetry} className="text-foreground underline underline-offset-4">
          Try again
        </button>
      </div>
    );
  }
  if (state === "empty") {
    return (
      <div className="flex flex-col items-center gap-2 px-6 py-8 text-center text-sm text-muted-foreground">
        <SearchX className="size-5" aria-hidden />
        <p>
          No songs found for <span className="font-jp text-foreground">“{query}”</span>.
        </p>
        <p className="text-xs">Try the title in Japanese, or add the artist name.</p>
      </div>
    );
  }
  return (
    <ul
      id={listId}
      role="listbox"
      aria-label="Search results"
      className={cn(
        "max-h-[min(60vh,28rem)] overflow-y-auto overscroll-contain p-2 transition-opacity duration-200",
        stale && "opacity-60",
      )}
    >
      {hits.map((hit, i) => (
        <li
          key={hit.key}
          id={`${listId}-${i}`}
          role="option"
          aria-selected={i === highlight}
          onClick={() => onPick(hit)}
          onPointerMove={() => i !== highlight && onHighlight(i)}
          className={cn(
            "rise-in flex cursor-pointer items-center gap-3 rounded-xl px-2 py-2 transition-colors",
            i === highlight ? "bg-white/[0.09]" : "hover:bg-white/[0.06]",
          )}
          style={{ animationDelay: `${Math.min(i, 8) * 25}ms` }}
        >
          <SongCover title={hit.title} artist={hit.artist} className="size-11" />
          <div className="min-w-0 flex-1">
            <p className="truncate font-jp text-sm font-medium" title={hit.title}>
              {hit.title}
            </p>
            <p className="truncate font-jp text-xs text-muted-foreground">
              {hit.artist || "Unknown artist"}
              {hit.album && hit.album !== hit.title && <span className="opacity-70"> · {hit.album}</span>}
            </p>
          </div>
          <div className="flex shrink-0 flex-col items-end gap-1">
            {hit.instrumental ? (
              <Tag>Instrumental</Tag>
            ) : hit.synced ? (
              <Tag accent>Synced</Tag>
            ) : (
              <Tag>Lyrics</Tag>
            )}
            {hit.duration_ms > 0 && (
              <span className="font-mono text-[0.7rem] text-muted-foreground tabular-nums">
                {formatTime(hit.duration_ms)}
              </span>
            )}
          </div>
        </li>
      ))}
    </ul>
  );
}

function Tag({ children, accent }: { children: React.ReactNode; accent?: boolean }) {
  return (
    <span
      className={cn(
        "rounded-full px-2 py-px text-[0.65rem] font-medium tracking-wide uppercase",
        accent ? "bg-brand-1/15 text-brand-1" : "bg-white/[0.07] text-muted-foreground",
      )}
    >
      {children}
    </span>
  );
}
