import { beforeEach, describe, expect, it } from "vitest";
import {
  KEYS,
  type StorageLike,
  getDefaultOffset,
  getDisplayMode,
  getMacrons,
  getOffset,
  hasTrackOffset,
  normalizeOffset,
  resetOffset,
  setDefaultOffset,
  setDisplayMode,
  setMacrons,
  setOffset,
} from "./storage";

class MemoryStorage implements StorageLike {
  map = new Map<string, string>();
  getItem(k: string) {
    return this.map.get(k) ?? null;
  }
  setItem(k: string, v: string) {
    this.map.set(k, v);
  }
  removeItem(k: string) {
    this.map.delete(k);
  }
}

let s: MemoryStorage;
beforeEach(() => {
  s = new MemoryStorage();
});

describe("normalizeOffset", () => {
  it("snaps to 0.5 s steps", () => {
    expect(normalizeOffset(740)).toBe(500);
    expect(normalizeOffset(760)).toBe(1000);
    expect(normalizeOffset(-1260)).toBe(-1500);
  });
  it("clamps to ±5 s", () => {
    expect(normalizeOffset(9000)).toBe(5000);
    expect(normalizeOffset(-9000)).toBe(-5000);
  });
  it("maps junk to 0 and avoids -0", () => {
    expect(normalizeOffset(NaN)).toBe(0);
    expect(Object.is(normalizeOffset(-100), 0)).toBe(true);
  });
});

describe("offsets", () => {
  it("defaults to 0 with nothing stored", () => {
    expect(getOffset("abc", s)).toBe(0);
    expect(getOffset(null, s)).toBe(0);
  });

  it("stores per-track offsets independently", () => {
    setOffset("a", 1500, s);
    setOffset("b", -500, s);
    expect(getOffset("a", s)).toBe(1500);
    expect(getOffset("b", s)).toBe(-500);
    expect(getOffset("c", s)).toBe(0);
  });

  it("falls back to the global default", () => {
    setDefaultOffset(1000, s);
    expect(getDefaultOffset(s)).toBe(1000);
    expect(getOffset("x", s)).toBe(1000);
    setOffset("x", 2000, s);
    expect(getOffset("x", s)).toBe(2000);
    expect(getOffset("y", s)).toBe(1000);
  });

  it("does not store a per-track value equal to the default", () => {
    setDefaultOffset(500, s);
    setOffset("x", 500, s);
    expect(hasTrackOffset("x", s)).toBe(false);
    setDefaultOffset(1000, s);
    expect(getOffset("x", s)).toBe(1000);
  });

  it("resets a track to zero even when the default is not zero", () => {
    setOffset("x", 2500, s);
    resetOffset("x", s);
    expect(getOffset("x", s)).toBe(0);
    expect(hasTrackOffset("x", s)).toBe(false);

    setDefaultOffset(1500, s);
    setOffset("x", 2500, s);
    resetOffset("x", s);
    expect(getOffset("x", s)).toBe(0);
    expect(getOffset("other", s)).toBe(1500);
  });

  it("clamps stored values and ignores corrupt ones", () => {
    s.setItem(KEYS.trackOffset("x"), "99999");
    expect(getOffset("x", s)).toBe(5000);
    s.setItem(KEYS.trackOffset("x"), "banana");
    s.setItem(KEYS.globalOffset, "-1000");
    expect(getOffset("x", s)).toBe(-1000);
  });

  it("keys local-file tracks safely", () => {
    const key = "local:Artist|Song|200000";
    setOffset(key, -2000, s);
    expect(getOffset(key, s)).toBe(-2000);
  });

  it("works without storage", () => {
    expect(getOffset("x", null)).toBe(0);
    expect(() => setOffset("x", 500, null)).not.toThrow();
  });

  it("survives a storage that throws", () => {
    const broken: StorageLike = {
      getItem: () => {
        throw new Error("blocked");
      },
      setItem: () => {
        throw new Error("quota");
      },
      removeItem: () => {
        throw new Error("blocked");
      },
    };
    expect(getOffset("x", broken)).toBe(0);
    expect(() => setOffset("x", 500, broken)).not.toThrow();
  });
});

describe("display preferences", () => {
  it("persists the display mode and rejects unknown values", () => {
    expect(getDisplayMode(s)).toBe("romaji-japanese");
    setDisplayMode("furigana", s);
    expect(getDisplayMode(s)).toBe("furigana");
    s.setItem(KEYS.displayMode, "karaoke");
    expect(getDisplayMode(s)).toBe("romaji-japanese");
  });

  it("defaults macrons to on", () => {
    expect(getMacrons(s)).toBe(true);
    setMacrons(false, s);
    expect(getMacrons(s)).toBe(false);
    setMacrons(true, s);
    expect(getMacrons(s)).toBe(true);
  });
});
