import { describe, expect, it } from "vitest";
import { findActiveLine } from "./findActiveLine";

const lines = [1000, 2000, 2000, 3500, 5000].map((timestamp_ms) => ({ timestamp_ms }));

describe("findActiveLine", () => {
  it("returns -1 before the first line", () => {
    expect(findActiveLine(lines, 0)).toBe(-1);
    expect(findActiveLine(lines, 999)).toBe(-1);
    expect(findActiveLine(lines, -500)).toBe(-1);
  });

  it("activates a line exactly at its timestamp", () => {
    expect(findActiveLine(lines, 1000)).toBe(0);
    expect(findActiveLine(lines, 3500)).toBe(3);
    expect(findActiveLine(lines, 5000)).toBe(4);
  });

  it("keeps the previous line just before a boundary", () => {
    expect(findActiveLine(lines, 1999)).toBe(0);
    expect(findActiveLine(lines, 3499)).toBe(2);
  });

  it("picks the last of several lines sharing a timestamp", () => {
    expect(findActiveLine(lines, 2000)).toBe(2);
    expect(findActiveLine(lines, 2500)).toBe(2);
  });

  it("stays on the last line after it", () => {
    expect(findActiveLine(lines, 5001)).toBe(4);
    expect(findActiveLine(lines, 10 ** 9)).toBe(4);
  });

  it("applies an offset added to the playback position", () => {
    const progress = 3000;
    expect(findActiveLine(lines, progress + 500)).toBe(3); // lyrics earlier
    expect(findActiveLine(lines, progress - 1500)).toBe(0); // lyrics later
    expect(findActiveLine(lines, progress + 0)).toBe(2);
  });

  it("handles empty and single-line input", () => {
    expect(findActiveLine([], 1000)).toBe(-1);
    expect(findActiveLine([{ timestamp_ms: 0 }], 0)).toBe(0);
    expect(findActiveLine([{ timestamp_ms: 0 }], -1)).toBe(-1);
  });

  it("never activates plain (untimed) lines", () => {
    expect(findActiveLine([{ timestamp_ms: null }, { timestamp_ms: null }], 5000)).toBe(-1);
  });
});
