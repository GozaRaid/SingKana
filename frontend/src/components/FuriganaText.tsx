import { Fragment, memo } from "react";
import { splitFurigana } from "@/lib/furigana";
import type { Token } from "@/lib/types";

/**
 * Japanese text with hiragana readings above kanji (`<ruby>`), only for
 * tokens with `has_kanji`. Kana before or after the kanji stays bare.
 */
export const FuriganaText = memo(function FuriganaText({
  tokens,
  fallback,
}: {
  tokens: Token[];
  fallback: string;
}) {
  if (tokens.length === 0) return <>{fallback}</>;
  return (
    <>
      {tokens.map((t, i) => {
        if (!t.has_kanji || !t.reading || t.reading === t.surface) {
          return <Fragment key={i}>{t.surface}</Fragment>;
        }
        return (
          <Fragment key={i}>
            {splitFurigana(t.surface, t.reading).map((p, j) =>
              p.ruby ? (
                <ruby key={j}>
                  {p.text}
                  <rp>(</rp>
                  <rt>{p.ruby}</rt>
                  <rp>)</rp>
                </ruby>
              ) : (
                <Fragment key={j}>{p.text}</Fragment>
              ),
            )}
          </Fragment>
        );
      })}
    </>
  );
});
