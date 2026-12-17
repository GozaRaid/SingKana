import { describe, expect, it } from "vitest";
import { ApiError } from "./api";
import { POLL_IDLE_MS, POLL_PLAYING_MS, backoffRemainingMs, pollInterval } from "./useNowPlaying";
import type { NowPlayingSample } from "./types";

const playing = { is_playing: true, type: "track" } as NowPlayingSample;
const paused = { is_playing: false, type: "track" } as NowPlayingSample;
const idle = { is_playing: false, item: null, rttMs: 0, receivedAt: 0 } as NowPlayingSample;

describe("pollInterval", () => {
  it("polls fast only while playing in a visible tab", () => {
    expect(pollInterval(playing, true, 0)).toBe(POLL_PLAYING_MS);
    expect(pollInterval(paused, true, 0)).toBe(POLL_IDLE_MS);
    expect(pollInterval(idle, true, 0)).toBe(POLL_IDLE_MS);
    expect(pollInterval(undefined, true, 0)).toBe(POLL_IDLE_MS);
    expect(pollInterval(playing, false, 0)).toBe(POLL_IDLE_MS);
  });

  it("waits out a backoff", () => {
    expect(pollInterval(playing, true, 7000)).toBe(7000);
  });
});

describe("backoffRemainingMs", () => {
  it("counts down Retry-After from a 503", () => {
    const err = new ApiError(503, "spotify_rate_limited", 5);
    expect(backoffRemainingMs(err, 1_000, 1_000)).toBe(5000);
    expect(backoffRemainingMs(err, 1_000, 4_000)).toBe(2000);
    expect(backoffRemainingMs(err, 1_000, 9_000)).toBe(0);
  });

  it("ignores other errors", () => {
    expect(backoffRemainingMs(new ApiError(502, null), 0, 0)).toBe(0);
    expect(backoffRemainingMs(new Error("x"), 0, 0)).toBe(0);
    expect(backoffRemainingMs(null, 0, 0)).toBe(0);
  });
});
