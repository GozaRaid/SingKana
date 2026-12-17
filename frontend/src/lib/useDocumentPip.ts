"use client";

import { useCallback, useEffect, useState, useSyncExternalStore } from "react";

// The Document Picture-in-Picture API (Chromium 116+) is not in TypeScript's DOM lib yet.
interface DocumentPictureInPicture extends EventTarget {
  readonly window: Window | null;
  requestWindow(options?: {
    width?: number;
    height?: number;
    disallowReturnToOpener?: boolean;
    preferInitialWindowPlacement?: boolean;
  }): Promise<Window>;
}

declare global {
  interface Window {
    documentPictureInPicture?: DocumentPictureInPicture;
  }
}

const noopSubscribe = () => () => {};

function isStylesheetNode(n: Node): n is HTMLStyleElement | HTMLLinkElement {
  return (
    n instanceof HTMLStyleElement ||
    (n instanceof HTMLLinkElement && n.rel.split(/\s+/).includes("stylesheet"))
  );
}

function cloneStylesheet(n: HTMLStyleElement | HTMLLinkElement, into: Document): Node {
  if (n instanceof HTMLLinkElement) {
    const link = into.createElement("link");
    link.rel = "stylesheet";
    link.href = n.href; // resolved, absolute URL
    if (n.media) link.media = n.media;
    if (n.crossOrigin !== null) link.crossOrigin = n.crossOrigin;
    return link;
  }
  const style = into.createElement("style");
  style.textContent = n.textContent;
  if (n.media) style.media = n.media;
  return style;
}

/**
 * Copies the page's styles into the PiP document, and keeps copying
 * stylesheets added later (lazy CSS chunks, dev hot reload).
 */
function mirrorStyles(pip: Window): () => void {
  const doc = pip.document;
  const base = doc.createElement("base");
  base.href = document.baseURI;
  doc.head.append(base);

  const meta = doc.createElement("meta");
  meta.name = "color-scheme";
  meta.content = "dark";
  doc.head.append(meta);

  document.head.querySelectorAll("style, link").forEach((n) => {
    if (isStylesheetNode(n)) doc.head.append(cloneStylesheet(n, doc));
  });
  // Theme class and next/font CSS variables live on <html>.
  doc.documentElement.className = document.documentElement.className;
  doc.documentElement.lang = document.documentElement.lang;

  const observer = new MutationObserver((records) => {
    for (const r of records) {
      r.addedNodes.forEach((n) => {
        if (isStylesheetNode(n)) doc.head.append(cloneStylesheet(n, doc));
      });
    }
  });
  observer.observe(document.head, { childList: true });
  return () => observer.disconnect();
}

/**
 * Opens and tracks a Document Picture-in-Picture window. Render into
 * `container` with a React portal; it is null while no window is open.
 */
export function useDocumentPip() {
  const supported = useSyncExternalStore(
    noopSubscribe,
    () => typeof window.documentPictureInPicture?.requestWindow === "function",
    () => false,
  );
  const [pipWindow, setPipWindow] = useState<Window | null>(null);
  const [container, setContainer] = useState<HTMLElement | null>(null);

  /** Must be called from a user gesture (a click). */
  const open = useCallback(async (size: { width: number; height: number }) => {
    const api = window.documentPictureInPicture;
    if (!api) throw new Error("Picture-in-Picture is not supported in this browser");
    // Only one PiP window per page: reuse the open one.
    if (api.window) {
      api.window.focus();
      return;
    }
    const pip = await api.requestWindow(size);
    const stopMirroring = mirrorStyles(pip);

    const root = pip.document.createElement("div");
    root.id = "pip-root";
    root.className = "flex h-dvh flex-col";
    pip.document.body.className = "h-dvh overflow-hidden";
    pip.document.body.append(root);

    pip.addEventListener(
      "pagehide",
      () => {
        stopMirroring();
        setContainer(null);
        setPipWindow(null);
      },
      { once: true },
    );
    setPipWindow(pip);
    setContainer(root);
  }, []);

  const close = useCallback(() => {
    window.documentPictureInPicture?.window?.close();
  }, []);

  // Close the window when the owner unmounts (e.g. logout).
  useEffect(() => () => pipWindow?.close(), [pipWindow]);

  return { supported, window: pipWindow, container, open, close };
}
