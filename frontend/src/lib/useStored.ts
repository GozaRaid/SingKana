"use client";

import { useSyncExternalStore } from "react";
import {
  DEFAULT_DISPLAY_MODE,
  getDisplayMode,
  getMacrons,
  getOffset,
  hasTrackOffset,
  subscribeStorage,
} from "./storage";
import type { DisplayMode } from "./types";

/** Reads a localStorage-backed setting and re-renders when it changes. */
function useStored<T extends string | number | boolean>(read: () => T, serverValue: T): T {
  return useSyncExternalStore(subscribeStorage, read, () => serverValue);
}

export const useDisplayMode = (): DisplayMode => useStored(() => getDisplayMode(), DEFAULT_DISPLAY_MODE);

export const useMacrons = (): boolean => useStored(() => getMacrons(), true);

export const useOffset = (trackKey: string | null): number => useStored(() => getOffset(trackKey), 0);

export const useHasTrackOffset = (trackKey: string | null): boolean =>
  useStored(() => (trackKey ? hasTrackOffset(trackKey) : false), false);
