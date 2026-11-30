/// <reference lib="webworker" />
import { requestRule } from "./rule";

declare const self: ServiceWorkerGlobalScope;
// The build replaces both: the precache's content hash and the build's /assets/ paths.
// oxlint-disable-next-line no-underscore-dangle -- the dunder marks a placeholder the build replaces.
declare const __BUILD_ID__: string;
// oxlint-disable-next-line no-underscore-dangle -- the dunder marks a placeholder the build replaces.
declare const __PRECACHE__: string[];

const cacheName = __BUILD_ID__;

self.addEventListener("install", (event) => {
  event.waitUntil(
    caches
      .open(cacheName)
      .then((cache) =>
        cache.addAll([
          new Request("/", { cache: "no-cache" }),
          ...__PRECACHE__,
        ]),
      )
      .then(() => self.skipWaiting()),
  );
});

self.addEventListener("activate", (event) => {
  event.waitUntil(
    (async () => {
      const names = await caches.keys();
      await Promise.all(
        names.filter((n) => n !== cacheName).map((n) => caches.delete(n)),
      );
      await self.registration.navigationPreload?.enable();
      await self.clients.claim();
    })(),
  );
});

async function networkFirst(event: FetchEvent): Promise<Response> {
  try {
    const preloaded: unknown = await event.preloadResponse;
    if (preloaded instanceof Response) return preloaded;
    return await fetch(event.request);
  } catch (err) {
    const shell = await caches.match("/");
    if (shell) return shell;
    throw err;
  }
}

async function cacheFirst(request: Request): Promise<Response> {
  return (await caches.match(request)) ?? fetch(request);
}

self.addEventListener("fetch", (event) => {
  const rule = requestRule(event.request, self.location.origin);
  if (rule === "network-first") event.respondWith(networkFirst(event));
  else if (rule === "cache-first") event.respondWith(cacheFirst(event.request));
});
