import { useSyncExternalStore } from "react";

type Subscribe = (listener: () => void) => () => void;

/** One subscribe function per query, so `useSyncExternalStore` keeps its subscription across renders. */
const mediaSubscribers = new Map<string, Subscribe>();

function subscribeMedia(query: string): Subscribe {
  let subscribe = mediaSubscribers.get(query);
  if (!subscribe) {
    subscribe = (listener) => {
      const list = window.matchMedia(query);
      list.addEventListener("change", listener);
      return () => list.removeEventListener("change", listener);
    };
    mediaSubscribers.set(query, subscribe);
  }
  return subscribe;
}

/** Whether a media query matches, kept current. */
export function useMedia(query: string): boolean {
  return useSyncExternalStore(
    subscribeMedia(query),
    () => window.matchMedia(query).matches,
  );
}
