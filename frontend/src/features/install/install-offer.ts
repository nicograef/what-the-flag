import { useSyncExternalStore } from "react";
import { readItem, writeItem } from "@/lib/storage";

/** Chrome's install event; lib DOM does not type it. */
interface BeforeInstallPromptEvent extends Event {
  prompt(): Promise<unknown>;
}

function isInstallPrompt(event: Event): event is BeforeInstallPromptEvent {
  return "prompt" in event && typeof event.prompt === "function";
}

/** iOS and iPadOS WebKit set `standalone`: true in a home-screen app, false in Safari. */
type IosNavigator = Navigator & { standalone?: boolean };

/** How the install row installs: the browser's dialog, or the iOS steps. */
type InstallOffer = "prompt" | "steps" | null;

const storageKey = "wtf.installHidden";

let held: BeforeInstallPromptEvent | null = null;
/** Set on hide, so blocked storage hides the row for this page. */
let hidden = false;
const listeners = new Set<() => void>();

function notify(): void {
  for (const listener of listeners) listener();
}

/** Holds back the browser's install prompt for the install row; runs before the first render. */
export function listenForInstallPrompt(): void {
  window.addEventListener("beforeinstallprompt", (event) => {
    event.preventDefault();
    if (!isInstallPrompt(event)) return;
    held = event;
    notify();
  });
  window.addEventListener("appinstalled", () => {
    held = null;
    notify();
  });
}

function getOffer(): InstallOffer {
  const { standalone } = navigator as IosNavigator;
  if (
    window.matchMedia("(display-mode: standalone)").matches ||
    standalone === true
  ) {
    return null;
  }
  if (hidden || readItem(storageKey) === "1") return null;
  if (held) return "prompt";
  return standalone === false ? "steps" : null;
}

/** Shows the browser's install dialog once; the outcome is never read. */
async function install(): Promise<void> {
  const event = held;
  if (!event) return;
  held = null;
  const shown = event.prompt();
  notify();
  await shown;
}

/** Hides the row in this browser; blocked storage hides it for this page only. */
function hide(): void {
  writeItem(storageKey, "1");
  hidden = true;
  notify();
}

/** Drops the held event and the in-memory hide flag. Test setup only. */
export function resetInstallStore(): void {
  held = null;
  hidden = false;
  notify();
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function useInstallOffer(): {
  offer: InstallOffer;
  install: () => Promise<void>;
  hide: () => void;
} {
  const offer = useSyncExternalStore(subscribe, getOffer);
  return { offer, install, hide };
}
