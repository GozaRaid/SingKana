"use client";

import { Switch } from "@/components/ui/switch";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { DISPLAY_MODES, setDisplayMode, setMacrons } from "@/lib/storage";
import type { DisplayMode } from "@/lib/types";
import { useDisplayMode, useMacrons } from "@/lib/useStored";

const LABELS: Record<DisplayMode, { short: string; long: string }> = {
  "romaji-japanese": { short: "Both", long: "Romaji with Japanese above" },
  romaji: { short: "Romaji", long: "Romaji only" },
  japanese: { short: "日本語", long: "Japanese only" },
  furigana: { short: "ふりがな", long: "Japanese with readings above kanji" },
};

export function DisplayModeTabs() {
  const mode = useDisplayMode();
  const macrons = useMacrons();
  const romajiShown = mode === "romaji" || mode === "romaji-japanese";

  return (
    <div className="flex flex-col gap-3">
      <Tabs value={mode} onValueChange={(v) => setDisplayMode(v as DisplayMode)}>
        <TabsList className="w-full" aria-label="Display mode">
          {/* No Tooltip wrapper: its data-state would replace the tab's "active" state. */}
          {DISPLAY_MODES.map((m) => (
            <TabsTrigger key={m} value={m} className="font-jp" title={LABELS[m].long} aria-label={LABELS[m].long}>
              {LABELS[m].short}
            </TabsTrigger>
          ))}
        </TabsList>
      </Tabs>

      <label className="flex items-center justify-between gap-3 text-sm">
        <span className={romajiShown ? undefined : "text-muted-foreground"}>
          Macrons <span className="text-muted-foreground">({macrons ? "tōkyō" : "toukyou"})</span>
        </span>
        <Switch checked={macrons} onCheckedChange={setMacrons} disabled={!romajiShown} />
      </label>
    </div>
  );
}
