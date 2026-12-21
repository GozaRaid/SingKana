import { memo, type Ref } from "react";
import type { DisplayMode, LyricLine as Line } from "@/lib/types";
import { cn } from "@/lib/utils";
import { FuriganaText } from "./FuriganaText";

export type LineState = "active" | "past" | "future" | "static";

interface Props {
  line: Line;
  mode: DisplayMode;
  macrons: boolean;
  isJapanese: boolean;
  state: LineState;
  /** Position in the lyrics, for click handling by the viewer. */
  index?: number;
  ref?: Ref<HTMLDivElement>;
}

/** One lyric line, rendered for the chosen display mode. */
export const LyricLine = memo(function LyricLine({ line, mode, macrons, isJapanese, state, index, ref }: Props) {
  const romaji = macrons ? line.romaji : line.romaji_plain;
  const empty = line.original.trim() === "";
  // A line with no Japanese in it (English, "Yeah!") reads the same in every mode.
  const hasJapanese = isJapanese && line.tokens.length > 0 && line.romaji_plain !== line.original;

  let body;
  if (empty) {
    body = <span className="text-2xl">♪</span>;
  } else if (!hasJapanese) {
    body = <p className="font-jp">{line.original}</p>;
  } else {
    switch (mode) {
      case "romaji-japanese":
        body = (
          <>
            <p lang="ja" className="font-jp text-[0.55em] font-normal leading-snug text-current/70">
              {line.original}
            </p>
            <p lang="ja-Latn">{romaji}</p>
          </>
        );
        break;
      case "romaji":
        body = <p lang="ja-Latn">{romaji}</p>;
        break;
      case "japanese":
        body = (
          <p lang="ja" className="font-jp">
            {line.original}
          </p>
        );
        break;
      case "furigana":
        body = (
          <p lang="ja" className="font-jp leading-[2.1]">
            <FuriganaText tokens={line.tokens} fallback={line.original} />
          </p>
        );
        break;
    }
  }

  return (
    <div
      ref={ref}
      data-state={state}
      data-index={index}
      aria-current={state === "active" ? "true" : undefined}
      className={cn(
        "lyric-line origin-left px-1 py-2 text-xl font-semibold tracking-tight break-words transition-[opacity,transform,filter,color] duration-500 ease-out sm:text-2xl lg:text-3xl",
        state === "static" && "text-foreground/90",
        state === "active" && "scale-[1.04] text-foreground",
        state === "past" && "text-foreground/35 blur-[0.6px] hover:blur-none hover:text-foreground/60",
        state === "future" && "text-foreground/45 blur-[0.6px] hover:blur-none hover:text-foreground/70",
      )}
    >
      {body}
    </div>
  );
});
