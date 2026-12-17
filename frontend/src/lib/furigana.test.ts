import { describe, expect, it } from "vitest";
import { splitFurigana, toHiragana } from "./furigana";

describe("toHiragana", () => {
  it("converts katakana and keeps the rest", () => {
    expect(toHiragana("メディア")).toBe("めでぃあ");
    expect(toHiragana("ABC ー")).toBe("ABC ー");
  });
});

describe("splitFurigana", () => {
  it("puts the whole reading over a pure-kanji word", () => {
    expect(splitFurigana("無敵", "むてき")).toEqual([{ text: "無敵", ruby: "むてき" }]);
  });

  it("leaves trailing okurigana bare", () => {
    expect(splitFurigana("荒らす", "あらす")).toEqual([
      { text: "荒", ruby: "あ" },
      { text: "らす" },
    ]);
  });

  it("leaves leading kana bare", () => {
    expect(splitFurigana("お茶", "おちゃ")).toEqual([{ text: "お" }, { text: "茶", ruby: "ちゃ" }]);
  });

  it("accepts katakana readings", () => {
    expect(splitFurigana("食べる", "タベル")).toEqual([
      { text: "食", ruby: "た" },
      { text: "べる" },
    ]);
  });

  it("falls back to one ruby when alignment fails", () => {
    expect(splitFurigana("今日", "きょう")).toEqual([{ text: "今日", ruby: "きょう" }]);
    expect(splitFurigana("すき", "すき")).toEqual([{ text: "すき", ruby: "すき" }]);
  });
});
