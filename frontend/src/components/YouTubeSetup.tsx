"use client";

import { cn } from "@/lib/utils";

/** YouTube's red, used for its icon and buttons. */
export const YOUTUBE_RED = "#ff0033";

/** How to install the SingKana Sync extension. */
export function ExtensionSteps({ className }: { className?: string }) {
  return (
    <ol
      className={cn(
        "list-decimal space-y-1.5 pl-5 text-left text-sm text-muted-foreground",
        className,
      )}
    >
      <li>
        Download the{" "}
        <a
          href="https://github.com/singkana/sync-extension"
          target="_blank"
          rel="noopener noreferrer"
        >
          SingKana Sync extension
        </a>
        .
      </li>
      <li>
        Open{" "}
        <code className="rounded bg-white/10 px-1 text-foreground">
          chrome://extensions
        </code>{" "}
        and turn on <span className="text-foreground">Developer mode</span>.
      </li>
      <li>
        Click <span className="text-foreground">Load unpacked</span> and pick
        the{" "}
        <code className="rounded bg-white/10 px-1 text-foreground">
          sync-extension
        </code>{" "}
        folder.
      </li>
      <li>Refresh this page and any open YouTube tabs.</li>
      <li>
        Play a song on YouTube or YouTube Music: its lyrics follow along here.
      </li>
    </ol>
  );
}
