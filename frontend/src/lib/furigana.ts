/** Katakana → Hiragana (other characters unchanged). */
export function toHiragana(s: string): string {
  return s.replace(/[ァ-ヶ]/g, (c) => String.fromCharCode(c.charCodeAt(0) - 0x60));
}

const isKana = (c: string) => /[ぁ-ゖァ-ヺー]/.test(c);

export interface FuriganaPart {
  text: string;
  /** Reading to show above `text`; undefined for kana that needs none. */
  ruby?: string;
}

/**
 * Splits a token so the reading sits only above its kanji: kana shared at
 * the start or end of the surface and reading (okurigana such as the す in
 * 荒らす/あらす) is left without ruby. Falls back to one ruby over the whole
 * surface when the two cannot be aligned.
 */
export function splitFurigana(surface: string, reading: string): FuriganaPart[] {
  const s = Array.from(surface);
  const r = Array.from(toHiragana(reading));
  const same = (a: string, b: string) => toHiragana(a) === b;

  let head = 0;
  while (head < s.length && head < r.length && isKana(s[head]) && same(s[head], r[head])) head++;
  let tail = 0;
  while (
    tail < s.length - head &&
    tail < r.length - head &&
    isKana(s[s.length - 1 - tail]) &&
    same(s[s.length - 1 - tail], r[r.length - 1 - tail])
  ) {
    tail++;
  }

  const core = s.slice(head, s.length - tail).join("");
  const coreReading = r.slice(head, r.length - tail).join("");
  if (!core || !coreReading) return [{ text: surface, ruby: toHiragana(reading) }];

  const parts: FuriganaPart[] = [];
  if (head) parts.push({ text: s.slice(0, head).join("") });
  parts.push({ text: core, ruby: coreReading });
  if (tail) parts.push({ text: s.slice(s.length - tail).join("") });
  return parts;
}
