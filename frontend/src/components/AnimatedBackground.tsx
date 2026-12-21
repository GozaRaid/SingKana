/**
 * Site-wide background: pure black with slow, dim aurora glows and drifting
 * dust. Pure CSS (transforms only, styles in globals.css), so it costs
 * almost nothing and stops entirely for users who prefer reduced motion.
 * The vignette keeps the middle of the screen, where lyrics sit, dark.
 */
export function AnimatedBackground() {
  return (
    <div className="pointer-events-none fixed inset-0 -z-10 overflow-hidden bg-black" aria-hidden>
      <div className="bg-aurora bg-aurora-1" />
      <div className="bg-aurora bg-aurora-2" />
      <div className="bg-aurora bg-aurora-3" />
      <div className="bg-dust" />
      <div className="bg-dust bg-dust-2" />
      <div className="bg-vignette" />
    </div>
  );
}
