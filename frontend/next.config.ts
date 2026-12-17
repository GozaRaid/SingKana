import type { NextConfig } from "next";

// Where the Go backend is reachable from the Next.js server (never from the
// browser, which only ever calls relative /api/* paths on this origin).
// Rewrites are resolved when the config loads: at `next dev` start, and at
// `next build` for the standalone server, so the prod image receives it as
// a build argument.
const backend = (
  process.env.BACKEND_INTERNAL_URL ?? "http://127.0.0.1:8080"
).replace(/\/+$/, "");

const nextConfig: NextConfig = {
  output: "standalone",
  cacheComponents: true,
  partialPrefetching: true,
  poweredByHeader: false,
  // Hostnames only: Next.js ignores scheme and port when matching. Needed
  // because the dev server binds 0.0.0.0 (Docker) but is browsed via these.
  allowedDevOrigins: ["127.0.0.1", "localhost"],
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
  async rewrites() {
    return [{ source: "/api/:path*", destination: `${backend}/api/:path*` }];
  },
};

export default nextConfig;
