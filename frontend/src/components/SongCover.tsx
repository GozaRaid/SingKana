import { cn } from "@/lib/utils";

/** Small stable hash, so a song always gets the same colours. */
function hash(s: string): number {
  let h = 2166136261;
  for (let i = 0; i < s.length; i++) {
    h ^= s.charCodeAt(i);
    h = Math.imul(h, 16777619);
  }
  return h >>> 0;
}

/**
 * Generated cover for songs without album art (LRCLIB has none): a dark
 * gradient tinted by the song, with its first character.
 */
export function SongCover({
  title,
  artist,
  className,
  large,
}: {
  title: string;
  artist: string;
  className?: string;
  large?: boolean;
}) {
  const h = hash(`${title}\u0000${artist}`);
  const hue1 = h % 360;
  const hue2 = (hue1 + 40 + ((h >>> 9) % 80)) % 360;
  const glyph = Array.from(title.trim())[0] ?? "♪";
  return (
    <div
      aria-hidden
      className={cn(
        "relative flex aspect-square shrink-0 items-center justify-center overflow-hidden rounded-lg ring-1 ring-white/10",
        className,
      )}
      style={{
        background: `radial-gradient(120% 120% at 20% 10%, oklch(0.45 0.14 ${hue1}) 0%, oklch(0.22 0.09 ${hue2}) 55%, oklch(0.08 0.02 ${hue2}) 100%)`,
      }}
    >
      <span
        className={cn(
          "font-jp font-bold text-white/85 drop-shadow-[0_2px_12px_rgba(0,0,0,0.4)]",
          large ? "text-7xl" : "text-base",
        )}
      >
        {glyph}
      </span>
    </div>
  );
}
