/** 83_500 → "1:23". */
export function formatTime(ms: number): string {
  const total = Math.max(0, Math.floor(ms / 1000));
  const m = Math.floor(total / 60);
  const s = total % 60;
  return `${m}:${s.toString().padStart(2, "0")}`;
}

/** 1500 → "+1.5 s", -500 → "−0.5 s", 0 → "0 s". */
export function formatOffset(ms: number): string {
  if (ms === 0) return "0 s";
  const s = (Math.abs(ms) / 1000).toFixed(1);
  return `${ms > 0 ? "+" : "−"}${s} s`;
}
