import { describe, expect, it } from "vitest";
import type { SearchHit } from "./types";
import { type YouTubeTrack, cleanChannel, guessSong, livePositionMs, rankHits } from "./youtube";

describe("cleanChannel", () => {
  it.each([
    ["Ado - Topic", "Ado"],
    ["YOASOBI Official", "YOASOBI"],
    ["ヨルシカ公式チャンネル", "ヨルシカ"],
    ["KenshiYonezuVEVO", "KenshiYonezu"],
    ["Aimer Official YouTube Channel", "Aimer"],
    ["Eve", "Eve"],
  ])("%s → %s", (input, want) => {
    expect(cleanChannel(input)).toBe(want);
  });
});

describe("guessSong", () => {
  it.each([
    // [video title, channel, title, artist]
    ["YOASOBI「アイドル」Official Music Video", "Ayase / YOASOBI", "アイドル", "YOASOBI"],
    ["【MV】夜に駆ける / YOASOBI", "Ayase / YOASOBI", "夜に駆ける", "YOASOBI"],
    ["Ado - うっせぇわ (Official Video)", "Ado", "うっせぇわ", "Ado"],
    ["Official髭男dism - Pretender［Official Video］", "Official髭男dism", "Pretender", "Official髭男dism"],
    ["米津玄師 - Lemon", "KenshiYonezuVEVO", "Lemon", "米津玄師"],
    ["ヨルシカ - ただ君に晴れ (MUSIC VIDEO)", "ヨルシカ / n-buna Official", "ただ君に晴れ", "ヨルシカ"],
    ["Lemon", "米津玄師 - Topic", "Lemon", "米津玄師"],
    ["残響散歌 / Aimer", "Aimer Official YouTube Channel", "残響散歌", "Aimer"],
    ["King Gnu - 白日", "King Gnu", "白日", "King Gnu"],
    ["Eve - 廻廻奇譚 (feat. someone) [Official Lyric Video]", "Eve", "廻廻奇譚", "Eve"],
  ])("%s (%s)", (title, channel, wantTitle, wantArtist) => {
    expect(guessSong({ title, artist: channel })).toEqual({ title: wantTitle, artist: wantArtist });
  });

  it("keeps YouTube Music metadata as it is", () => {
    expect(guessSong({ title: "アイドル", artist: "YOASOBI" })).toEqual({ title: "アイドル", artist: "YOASOBI" });
  });
});

function hit(over: Partial<SearchHit>): SearchHit {
  return {
    key: "lrclib:1",
    title: "アイドル",
    artist: "YOASOBI",
    album: "",
    duration_ms: 213_000,
    synced: true,
    instrumental: false,
    is_japanese: true,
    ...over,
  };
}

describe("rankHits", () => {
  const g = { title: "アイドル", artist: "YOASOBI" };

  it("prefers synced lyrics with a matching length", () => {
    const hits = [
      hit({ key: "lrclib:1", synced: false }),
      hit({ key: "lrclib:2", duration_ms: 330_000 }),
      hit({ key: "lrclib:3" }),
    ];
    expect(rankHits(hits, g, 214).map((h) => h.key)).toEqual(["lrclib:3", "lrclib:1", "lrclib:2"]);
  });

  it("prefers the right title over a cover with the same length", () => {
    const hits = [hit({ key: "lrclib:1", title: "アイドル (English ver.)", artist: "someone" }), hit({ key: "lrclib:2" })];
    expect(rankHits(hits, g, 213)[0].key).toBe("lrclib:2");
  });
});

describe("livePositionMs", () => {
  const t = { position: 10, isPlaying: true, playbackRate: 1, updatedAt: 1_000 } as YouTubeTrack;

  it("advances while playing, at the playback rate", () => {
    expect(livePositionMs(t, 3_000)).toBe(12_000);
    expect(livePositionMs({ ...t, playbackRate: 1.5 }, 3_000)).toBe(13_000);
  });

  it("stays put while paused", () => {
    expect(livePositionMs({ ...t, isPlaying: false }, 3_000)).toBe(10_000);
  });
});
