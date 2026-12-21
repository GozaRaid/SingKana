"use client";

import { useEffect, useState, useSyncExternalStore } from "react";
import type { NowPlayingSample } from "./types";

/** Corrections smaller than this are ignored so the active line doesn't jitter. */
const RESYNC_THRESHOLD_MS = 200;

/**
 * Local estimate of the Spotify playback position.
 *
 * Each poll anchors it at `progress_ms + roundTrip / 2`; between polls it
 * advances with `performance.now()`, and a `requestAnimationFrame` loop
 * notifies subscribers every frame while playing.
 */
export class PlaybackClock {
  private baseMs = 0;
  private baseAt = 0;
  private playing = false;
  private durationMs = Infinity;
  private trackKey: string | null = null;
  private listeners = new Set<() => void>();
  private raf = 0;
  /** Window whose animation frames drive the loop (null = this one). */
  private frameWin: Window | null = null;
  private rafWin: Window | null = null;

  sync(sample: NowPlayingSample | undefined): void {
    if (!sample || sample.type !== "track") {
      this.set(null, 0, false, Infinity, 0);
      return;
    }
    const target = sample.progress_ms + sample.rttMs / 2;
    const sameRun = this.trackKey === sample.track.key && this.playing && sample.is_playing;
    if (sameRun) {
      const drift = target - this.positionAt(sample.receivedAt);
      if (Math.abs(drift) < RESYNC_THRESHOLD_MS) return;
    }
    this.set(sample.track.key, target, sample.is_playing, sample.track.duration_ms, sample.receivedAt);
  }

  /**
   * Drive the clock by hand ("play along" without Spotify): start, pause or
   * seek to `positionMs`.
   */
  setManual(key: string, positionMs: number, playing: boolean, durationMs: number): void {
    const duration = durationMs > 0 ? durationMs : Infinity;
    this.set(key, Math.max(0, Math.min(positionMs, duration)), playing, durationMs, performance.now());
  }

  /** Track duration in ms (Infinity if unknown). */
  duration = (): number => this.durationMs;

  private set(key: string | null, ms: number, playing: boolean, duration: number, at: number) {
    this.trackKey = key;
    this.baseMs = ms;
    this.baseAt = at;
    this.playing = playing;
    this.durationMs = duration > 0 ? duration : Infinity;
    this.emit();
    this.loop();
  }

  private positionAt(t: number): number {
    const elapsed = this.playing ? Math.max(0, t - this.baseAt) : 0;
    return Math.min(this.baseMs + elapsed, this.durationMs);
  }

  /** Current local progress in ms (without the user offset). */
  positionMs = (): number => this.positionAt(performance.now());

  isPlaying = (): boolean => this.playing;

  subscribe = (fn: () => void): (() => void) => {
    this.listeners.add(fn);
    this.loop();
    return () => {
      this.listeners.delete(fn);
      if (this.listeners.size === 0) this.stop();
    };
  };

  /**
   * Drive the frame loop from another window, e.g. a Picture-in-Picture
   * window: it stays visible, while this tab's animation frames stop as
   * soon as the tab is hidden.
   */
  setFrameWindow(win: Window | null): void {
    if (win === this.frameWin) return;
    this.frameWin = win;
    this.stop();
    this.loop();
  }

  private emit() {
    this.listeners.forEach((fn) => fn());
  }

  private loop() {
    if (this.raf || !this.playing || this.listeners.size === 0) {
      if (!this.playing) this.stop();
      return;
    }
    const win = this.frameWin && !this.frameWin.closed ? this.frameWin : window;
    const tick = () => {
      this.raf = 0;
      if (!this.playing || this.listeners.size === 0) return;
      this.emit();
      this.raf = win.requestAnimationFrame(tick);
    };
    this.rafWin = win;
    this.raf = win.requestAnimationFrame(tick);
  }

  private stop() {
    if (this.raf && this.rafWin && !this.rafWin.closed) this.rafWin.cancelAnimationFrame(this.raf);
    this.raf = 0;
    this.rafWin = null;
  }
}

/** A clock kept in sync with the latest now-playing sample. */
export function usePlaybackClock(sample: NowPlayingSample | undefined): PlaybackClock {
  const [clock] = useState(() => new PlaybackClock());
  useEffect(() => {
    clock.sync(sample);
  }, [clock, sample]);
  return clock;
}

/**
 * Subscribes to a value derived from the playback position. The component
 * re-renders only when `select` returns something different, so selecting a
 * line index or a coarse time keeps renders cheap at 60 fps.
 */
export function useClockValue<T extends number | string | boolean>(
  clock: PlaybackClock,
  select: (positionMs: number) => T,
  serverValue: T,
): T {
  return useSyncExternalStore(
    clock.subscribe,
    () => select(clock.positionMs()),
    () => serverValue,
  );
}
