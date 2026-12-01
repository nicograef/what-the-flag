import type { DataRouter } from "react-router";
import { hasTrait } from "@/app/route-traits";

/** Whether a worker controls the page, and whether a newer one replaced the worker the page loaded with. */
export type Staleness = { controlled: boolean; stale: boolean };

/** An uncontrolled page's first controller is the first install, not a new build. */
export function afterControllerChange(s: Staleness): Staleness {
  return { controlled: true, stale: s.controlled || s.stale };
}

/** A hard reload loads a page uncontrolled under an active worker, which still counts as its controller. */
export function withActiveWorker(s: Staleness, active: boolean): Staleness {
  return active ? { ...s, controlled: true } : s;
}

export function reloadsOn(stale: boolean, playing: boolean): boolean {
  return stale && !playing;
}

/**
 * Registers the offline shell's worker once the page has loaded, where the browser has service workers.
 * A page a newer worker took over reloads at its next route change outside a run.
 */
export function registerServiceWorker(
  router: Pick<DataRouter, "subscribe" | "state">,
): void {
  if (!("serviceWorker" in navigator)) return;
  const container = navigator.serviceWorker;

  let staleness: Staleness = {
    controlled: container.controller !== null,
    stale: false,
  };
  container.addEventListener("controllerchange", () => {
    staleness = afterControllerChange(staleness);
  });

  let lastKey = router.state.location.key;
  router.subscribe((state) => {
    if (state.location.key === lastKey) return;
    lastKey = state.location.key;
    const playing = hasTrait(
      state.matches.map((match): unknown => match.route.handle),
      "playing",
    );
    if (reloadsOn(staleness.stale, playing)) {
      window.location.reload();
    }
  });

  async function register(): Promise<void> {
    const existing = await container.getRegistration();
    staleness = withActiveWorker(
      staleness,
      (existing?.active ?? null) !== null,
    );
    const registration = await container.register("/sw.js", { scope: "/" });
    document.addEventListener("visibilitychange", () => {
      if (document.visibilityState === "visible") {
        registration.update().catch(() => {});
      }
    });
  }

  window.addEventListener("load", () => {
    // A refused registration, as in a private window, leaves the site running without the offline shell.
    register().catch(() => {});
  });
}
