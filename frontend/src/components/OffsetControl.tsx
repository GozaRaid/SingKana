"use client";

import { Minus, Pin, Plus, RotateCcw } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Slider } from "@/components/ui/slider";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { formatOffset } from "@/lib/format";
import {
  OFFSET_MAX_MS,
  OFFSET_MIN_MS,
  OFFSET_STEP_MS,
  getDefaultOffset,
  resetOffset,
  setDefaultOffset,
  setOffset,
} from "@/lib/storage";
import { useHasTrackOffset, useOffset } from "@/lib/useStored";

/**
 * Lyrics timing offset, −5 s…+5 s in 0.5 s steps, saved per track with a
 * global default. Positive values show lyrics earlier.
 */
export function OffsetControl({ trackKey }: { trackKey: string }) {
  const offset = useOffset(trackKey);
  const own = useHasTrackOffset(trackKey);
  const change = (ms: number) => setOffset(trackKey, ms);
  const isDefault = offset === getDefaultOffset();

  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-baseline justify-between text-sm">
        <Tooltip>
          <TooltipTrigger asChild>
            <span className="cursor-help underline decoration-dotted underline-offset-4">Lyrics timing</span>
          </TooltipTrigger>
          <TooltipContent className="max-w-60">
            If lyrics lag behind the vocals, move right (earlier). If they run ahead, move left. Saved
            for this track.
          </TooltipContent>
        </Tooltip>
        <span className="font-mono text-xs tabular-nums" aria-live="polite">
          {formatOffset(offset)}
          {!own && offset !== 0 && <span className="text-muted-foreground"> (default)</span>}
        </span>
      </div>

      <div className="flex items-center gap-2">
        <Button
          variant="ghost"
          size="icon-sm"
          onClick={() => change(offset - OFFSET_STEP_MS)}
          disabled={offset <= OFFSET_MIN_MS}
          aria-label="Show lyrics 0.5 s later"
        >
          <Minus />
        </Button>
        <Slider
          min={OFFSET_MIN_MS}
          max={OFFSET_MAX_MS}
          step={OFFSET_STEP_MS}
          value={[offset]}
          onValueChange={([v]) => change(v)}
          aria-label="Lyrics offset"
          className="flex-1"
        />
        <Button
          variant="ghost"
          size="icon-sm"
          onClick={() => change(offset + OFFSET_STEP_MS)}
          disabled={offset >= OFFSET_MAX_MS}
          aria-label="Show lyrics 0.5 s earlier"
        >
          <Plus />
        </Button>
      </div>

      <div className="flex justify-end gap-1">
        <Tooltip>
          <TooltipTrigger asChild>
            <Button
              variant="ghost"
              size="xs"
              onClick={() => setDefaultOffset(offset)}
              disabled={isDefault}
            >
              <Pin /> Use as default
            </Button>
          </TooltipTrigger>
          <TooltipContent>Apply this offset to tracks without their own setting</TooltipContent>
        </Tooltip>
        <Button variant="ghost" size="xs" onClick={() => resetOffset(trackKey)} disabled={offset === 0}>
          <RotateCcw /> Reset
        </Button>
      </div>
    </div>
  );
}
