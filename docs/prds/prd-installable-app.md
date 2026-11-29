# PRD: Installable app

How the game installs to the home screen, opens offline and updates.
Builds on the player key (D14), the edge's Content-Security-Policy (D12) and the service-worker rule (D20).

## Summary

- What The Flag installs from the browser and starts from its own icon in a dark window without the browser bar.
- A returning player sees a quiet install row as the last element of home. It opens the browser's install dialog, or on iPhone and iPad a sheet with three steps.
- A player can hide the row; it never shows inside the installed app.
- Opened offline, the app starts and says that it cannot reach the server.
- A deploy reaches the installed app on its next launch. An app left open across a deploy reloads on its next route change outside a run.

## Decisions

| Decision | Alternatives weighed | Why |
| --- | --- | --- |
| A small own service worker; a build plugin writes the build's file list into it | `vite-plugin-pwa` with Workbox; manifest and icons only | Three rules fit one module; Workbox defaults to a cache-first shell; without a worker an offline launch shows the browser's error page |
| Navigations network first; the cached shell only when the network fails (D20) | Cache first with an update prompt; stale-while-revalidate | A deploy reaches clients at once, and offline no API answers anyway |
| The new worker activates at once; a stale page reloads on its next route change outside a run | A "Neue Version" toast; the browser default | A resident app must not run an old client for days: a renamed API field fails it with `invalid_response` |
| A page is stale when `controllerchange` fires while it already had a controller | A build id compared with a meta tag | Every deploy changes the worker's bytes, so the page needs no version of its own |
| Hold back `beforeinstallprompt`; an own row on the returning home offers it | Chrome's install bar; a navbar button | Chrome's bar can cover the hold buttons mid-run, and iOS gets no offer at all |
| Checked-in PNG icons rendered once from checked-in SVGs | Rasterising in the edge image build | The icons change as rarely as `og.png` |

## Manifest and icons

`frontend/public/manifest.webmanifest`:

| Member | Value |
| --- | --- |
| `id`, `start_url`, `scope` | `/` |
| `name`, `short_name` | What The Flag |
| `description` | The description meta tag of `index.html` |
| `display` | `standalone` |
| `theme_color`, `background_color` | `#0E1020`, the dark `theme-color` meta tag and the dark `background` token |
| `icons` | 192 and 512 px with purpose `any`; 512 px with purpose `maskable` |

- A manifest holds one language; the description copies the English meta description.
- No `orientation`: the layout works in landscape.
- The SVG sources in `frontend/icons/` draw the navbar's flag mark on a full-bleed `background` square: the pole `foreground-muted`, the pennant `accent`.
- `any` icons place the mark within the middle 75 %; the `maskable` icon within the middle 60 %, the maskable safe zone.
- `apple-touch-icon.png` at 180 px uses the `any` artwork. The icons are opaque, as iOS fills transparency with black.
- `index.html` links the manifest and the touch icon and sets `apple-mobile-web-app-status-bar-style` to `black-translucent`.
  The installed iOS app draws under the status bar; the layout pads by `safe-area-inset-top`.

## Service worker

- The build emits `/sw.js`, unhashed, with scope `/`. Its cache name is the build id, a hash of the build's file names.
- It precaches `/`, revalidated, and every file the bundle emits under `/assets/`. Files from `public/` stay out.
  A missing file fails the install, so the previous worker keeps serving.
- Install calls `skipWaiting`. Activate deletes every other cache, claims open pages and enables navigation preload.
- Fetch handling, only for `GET` on the site's own origin:

| Request | Answer |
| --- | --- |
| Path under `/api/` | Not handled |
| A navigation | The preloaded or fetched network response; the cached `/` only when the fetch throws |
| Path under `/assets/` | The cached file, else the network |
| Anything else | Not handled |

- The worker never writes a network response into the cache. A server error on a navigation reaches the page as it is.
- The request rule (`frontend/src/sw/rule.ts`) is a pure function of method, origin, mode and path: bypass, network first or cache first.

## Registration and updates

- The SPA registers the worker in production builds only, and calls `update()` whenever the page becomes visible again.
- A page is stale once `controllerchange` fires while it already has a controller. The first takeover of a page loaded without one does not count.
- On the first route change after it turns stale, the page reloads at its new URL.
  A route change to `/play/:runId` never reloads, so "Play again" from run to run never reloads.
- The staleness tracker and the reload rule are pure functions; the router hook wraps them.

## Install feature

`frontend/src/features/install/` owns the install event, the install row and the iOS sheet.

- The app entry installs its listener before the first render, as `beforeinstallprompt` can fire before React mounts.
- The returning home shows the install row when the page is not standalone, the player has not hidden it, and a held install event exists or `navigator.standalone` is `false` (iOS and iPadOS WebKit).
- Standalone means `display-mode: standalone` or `navigator.standalone`.
- Pressing the row with a held event calls its `prompt()`. The row goes on either outcome and on `appinstalled`, until a new `beforeinstallprompt`.
- Pressing the row on iOS opens the `Sheet` with three numbered steps.
- Hiding stores `wtf.installHidden` through the storage helper. Blocked storage hides it for this page only.

## Offline home

- While `/api/me` fails, home shows only the danger `Banner` with the generic error text and a retry.
- The client maps a failed connection and a 502, 503 or 504 to one code, so the text names the server, not the player's connection.
- The leaderboard keeps its error state with retry. The share page renders a failed lookup as an unknown share, so a start still works.

## Edge

- The `caddy` image's MIME table serves `/manifest.webmanifest` as `application/manifest+json`.
- The manifest and `/sw.js` keep the catch-all's `Cache-Control: no-cache`, so a deploy reaches both at once.
- The CSP needs no change: `manifest-src 'self'` admits the manifest, workers fall back to `script-src 'self'`, and the worker's fetches to `connect-src 'self'`.
- A missing `/assets/` file stays a 404, so an install never caches `index.html` as a script.

## Testing

- Table tests of the request rule and of the staleness tracker with its reload rule.
- Home feature tests dispatch a fake `beforeinstallprompt` through the listener: the row, `prompt()`, the iOS sheet, every case without a row, and the failing `/api/me` banner.
- A manifest test checks every icon file and its PNG size, and that `theme_color` and `description` equal `index.html`'s dark `theme-color` and description meta tags.
- `scripts/smoke.sh`'s `pwa` and `sw` checks fetch the manifest type, `/sw.js` with `no-cache`, and every `/assets/` path the worker lists.
- Registration, `update()` and install flows are device checks: jsdom has no service worker.

## Out of Scope

- Push notifications, background and periodic sync.
- Playing offline. Every question, answer and clock lives on the server.
- Caching flags, `og.png` or any `/api` response.
- Store listings, a richer install dialog with screenshots, iOS splash images and manifest shortcuts.
- A localised manifest.
- Moving a player key from the browser into an installed app.

## Open questions

- Whether iOS copies Safari's cookies into a home-screen app at install is unverified. If not, the installed app starts as a new player (D14); a key transfer would be its own PRD.
- A worker bug is fixed by the next deploy, as the browser checks the never-cached `/sw.js` on every navigation. A self-unregistering worker is the last resort.
