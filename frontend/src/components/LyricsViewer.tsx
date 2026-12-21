"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { LocateFixed } from "lucide-react";
import { Button } from "@/components/ui/button";
import { ScrollArea } from "@/components/ui/scroll-area";
import { findActiveLine } from "@/lib/findActiveLine";
import { type PlaybackClock, useClockValue } from "@/lib/usePlaybackClock";
import type { DisplayMode, Lyrics } from "@/lib/types";
import { cn } from "@/lib/utils";
import { type LineState, LyricLine } from "./LyricLine";

/** Scroll events this soon after user input count as the user's own scrolling. */
const USER_SCROLL_GRACE_MS = 250;
/** Share of the viewport at the top and bottom faded out by the mask: lines there don't count as visible. */
const FADED_EDGE = 0.12;

interface Props {
  lyrics: Lyrics;
  clock: PlaybackClock;
  offsetMs: number;
  mode: DisplayMode;
  macrons: boolean;
  /** Highlight and follow the active line (default). Off: synced lyrics read like plain ones. */
  follow?: boolean;
  /** Called with a line's index when it is clicked (play-along seeking). */
  onLineClick?: (index: number) => void;
}

export function LyricsViewer({ lyrics, clock, offsetMs, mode, macrons, follow = true, onLineClick }: Props) {
  const synced = lyrics.status === "synced" && follow;
  const { lines } = lyrics;

  const active = useClockValue(
    clock,
    (pos) => (synced ? findActiveLine(lines, pos + offsetMs) : -1),
    -1,
  );

  const rootRef = useRef<HTMLDivElement>(null);
  const { detached, resume } = useAutoScroll(rootRef, synced ? active : null, `${lyrics.key}|${mode}|${synced}`);

  // One delegated handler, so the memoised lines don't re-render.
  const onClick = onLineClick
    ? (e: React.MouseEvent) => {
        if (e.currentTarget.ownerDocument.getSelection()?.toString()) return; // selecting text
        const el = (e.target as HTMLElement).closest<HTMLElement>("[data-index]");
        if (el) onLineClick(Number(el.dataset.index));
      }
    : undefined;

  return (
    <div className="relative h-full min-h-0">
      <ScrollArea
        ref={rootRef}
        className={cn(
          "h-full [mask-image:linear-gradient(to_bottom,transparent,black_12%,black_88%,transparent)]",
          // Radix wraps content in a display:table div, which stops long lines from wrapping.
          "[&_[data-slot=scroll-area-viewport]>div]:!block",
        )}
      >
        <div
          onClick={onClick}
          className={cn(
            "mx-auto flex max-w-3xl flex-col gap-3 px-4 sm:px-8",
            synced ? "py-[38vh]" : "py-16",
            onLineClick && "[&_[data-index]]:cursor-pointer",
          )}
        >
          {lines.map((line, i) => {
            const state: LineState = !synced
              ? "static"
              : i === active
                ? "active"
                : i < active
                  ? "past"
                  : "future";
            return (
              <LyricLine
                key={i}
                index={i}
                line={line}
                mode={mode}
                macrons={macrons}
                isJapanese={lyrics.is_japanese}
                state={state}
              />
            );
          })}
        </div>
      </ScrollArea>

      {synced && detached && (
        <Button
          size="sm"
          variant="secondary"
          onClick={resume}
          className="absolute right-4 bottom-4 shadow-lg"
        >
          <LocateFixed /> Back to current line
        </Button>
      )}
    </div>
  );
}

/**
 * Keeps the active line centred while the user follows along.
 *
 * Scrolling by hand never snaps back on its own. Once the user stops
 * scrolling, auto-scroll stays on if the active line is still in view and
 * switches off ("detached") if it isn't. While detached, it switches back
 * on when the active line comes into view again (the user scrolls to it, or
 * the song reaches the part being read) or when `resume` is called (the
 * "Back to current line" button).
 *
 * `activeIndex` null disables auto-scroll (plain lyrics). `resetKey` jumps
 * back to the top/active line immediately when the track or layout changes.
 */
function useAutoScroll(
  rootRef: React.RefObject<HTMLDivElement | null>,
  activeIndex: number | null,
  resetKey: string,
) {
  const [detached, setDetachedState] = useState(false);
  const detachedRef = useRef(false);
  const setDetached = useCallback((v: boolean) => {
    detachedRef.current = v;
    setDetachedState(v);
  }, []);
  /** performance.now() until which scroll events are the user's. */
  const userUntil = useRef(0);
  const dragging = useRef(false);
  const userScrolling = () => dragging.current || performance.now() < userUntil.current;

  const viewport = useCallback(
    () => rootRef.current?.querySelector<HTMLElement>("[data-slot=scroll-area-viewport]") ?? null,
    [rootRef],
  );

  const center = useCallback(
    (behavior: ScrollBehavior) => {
      const vp = viewport();
      if (!vp) return;
      const el = vp.querySelector<HTMLElement>("[data-state=active]");
      if (!el) {
        vp.scrollTo({ top: 0, behavior });
        return;
      }
      const vpRect = vp.getBoundingClientRect();
      const elRect = el.getBoundingClientRect();
      const top = vp.scrollTop + (elRect.top - vpRect.top) - vp.clientHeight / 2 + elRect.height / 2;
      vp.scrollTo({ top, behavior });
    },
    [viewport],
  );

  /** Whether the active line's middle is inside the unfaded part of the viewport. */
  const activeVisible = useCallback(() => {
    const vp = viewport();
    const el = vp?.querySelector<HTMLElement>("[data-state=active]");
    if (!vp || !el) return false;
    const v = vp.getBoundingClientRect();
    const e = el.getBoundingClientRect();
    const mid = e.top + e.height / 2;
    const edge = v.height * FADED_EDGE;
    return mid > v.top + edge && mid < v.bottom - edge;
  }, [viewport]);

  // Watch the user's own scrolling. Only scroll events that follow user
  // input count: those of our own smooth scrolling must not detach anything.
  useEffect(() => {
    const vp = viewport();
    const root = rootRef.current;
    if (!vp || !root || activeIndex === null) return;
    const doc = root.ownerDocument; // the PiP window's document when popped out
    const markUser = () => {
      userUntil.current = performance.now() + USER_SCROLL_GRACE_MS;
    };
    const onScroll = () => {
      if (!userScrolling()) return;
      markUser(); // inertia/momentum scrolling keeps counting as the user's
      const visible = activeVisible();
      if (visible === detachedRef.current) setDetached(!visible);
    };
    const onKey = (e: KeyboardEvent) => {
      if (["ArrowUp", "ArrowDown", "PageUp", "PageDown", "Home", "End", " "].includes(e.key)) markUser();
    };
    const onPointerDown = (e: PointerEvent) => {
      // Scrollbar drag (the viewport itself is just text).
      if ((e.target as HTMLElement).closest("[data-slot=scroll-area-scrollbar]")) {
        dragging.current = true;
        markUser();
      }
    };
    const onPointerUp = () => {
      if (!dragging.current) return;
      dragging.current = false;
      markUser();
    };
    vp.addEventListener("wheel", markUser, { passive: true });
    vp.addEventListener("touchmove", markUser, { passive: true });
    vp.addEventListener("keydown", onKey);
    vp.addEventListener("scroll", onScroll, { passive: true });
    root.addEventListener("pointerdown", onPointerDown);
    doc.addEventListener("pointerup", onPointerUp);
    doc.addEventListener("pointercancel", onPointerUp);
    return () => {
      vp.removeEventListener("wheel", markUser);
      vp.removeEventListener("touchmove", markUser);
      vp.removeEventListener("keydown", onKey);
      vp.removeEventListener("scroll", onScroll);
      root.removeEventListener("pointerdown", onPointerDown);
      doc.removeEventListener("pointerup", onPointerUp);
      doc.removeEventListener("pointercancel", onPointerUp);
      dragging.current = false;
    };
  }, [viewport, rootRef, activeIndex === null, activeVisible, setDetached]); // eslint-disable-line react-hooks/exhaustive-deps

  // Follow the active line as the song moves on.
  useEffect(() => {
    if (activeIndex === null) return;
    if (detachedRef.current) {
      // Re-attach when the song catches up with the part in view.
      if (!activeVisible()) return;
      setDetached(false); // eslint-disable-line react-hooks/set-state-in-effect -- depends on DOM layout
    }
    // Don't pull the page away while the user is scrolling it.
    if (userScrolling()) return;
    center("smooth");
  }, [activeIndex]); // eslint-disable-line react-hooks/exhaustive-deps

  // New track or display mode: re-attach and jump without animation.
  useEffect(() => {
    setDetached(false); // eslint-disable-line react-hooks/set-state-in-effect
    userUntil.current = 0;
    // Wait a frame so the new lines are laid out.
    const raf = requestAnimationFrame(() => {
      if (activeIndex === null) viewport()?.scrollTo({ top: 0 });
      else center("instant");
    });
    return () => cancelAnimationFrame(raf);
  }, [resetKey]); // eslint-disable-line react-hooks/exhaustive-deps

  /** "Back to current line": scroll to it and follow again. */
  const resume = useCallback(() => {
    userUntil.current = 0;
    setDetached(false);
    center("smooth");
  }, [center, setDetached]);

  return { detached, resume };
}
