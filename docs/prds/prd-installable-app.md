# PRD: Installable app

> Builds on the redesign ([prd-redesign.md](prd-redesign.md)), the player key (D14) and the edge's Content-Security-Policy (D12).

## Problem Statement

A player who comes back every day reaches the game through a browser tab, a bookmark or a shared link.
The site offers no home-screen icon, so it competes with every other open tab.
Opened without a connection, the browser shows its own error page, not the game.
On iPhone, nothing tells the player that the game can live on the home screen at all.

## Solution

What The Flag becomes installable from the browser.
Installed, it starts from its own icon in its own dark window without the browser bar.
A returning player sees a quiet "Als App installieren" row as the last element of home.
On Android and desktop Chrome, the row opens the browser's install dialog.
On iPhone and iPad, it opens a sheet with three steps to "Zum Home-Bildschirm".
A player can hide the row; it never shows inside the installed app.
Opened offline, the app still starts and says that it cannot reach the server.
A deploy reaches the installed app on its next launch, as it reaches a tab today.
An app left open across a deploy switches to the new version on the next page change outside a run.

## User Stories

- As a returning player, I want an icon on my home screen, so that the game is one tap away.
- As a player on Android, I want to install from a button on home, so that I need not search the browser menu.
- As a player on iPhone, I want the steps shown, so that I find "Zum Home-Bildschirm" in the share menu.
- As a player in a run, I want no install bar over the answers, so that it never costs me a question.
- As a player who does not want the app, I want to hide the row, so that home stays calm.
- As a player in the installed app, I want no install row, so that home shows only what I can use.
- As a player offline, I want the app to say it cannot reach the server, so that I know why nothing loads.
- As a player, I want every answer, score and leaderboard live from the server, so that nothing shown is stale.
- As a player who keeps the app open for days, I want each new version, so that it never fails against the server.
- As a player in a run, I want no reload mid-question, so that an update never costs time on the clock.
- As the owner, I want a fix to reach installed apps as fast as tabs, so that one deploy repairs both.

## Implementation Decisions

### Approach

How the offline shell is built:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| A small own service worker; a build plugin writes the build's file list into it | Medium | Own cache code; a bug could serve an old shell | High: a worker that removes itself undoes it | **Yes** |
| `vite-plugin-pwa` with a generated Workbox worker | Low | Pulls Workbox's build toolchain into the frontend; defaults to a cache-first shell that needs an update prompt | High | No |
| Manifest and icons only, no service worker | Low | An offline launch shows the browser's offline page, not the game; no worker checks a resident app for a new version | High | No |

The worker needs three rules: bypass, network-first navigation, cache-first build files.
That fits in one small module, as the repo writes its own i18n (D03) and dialogs.

How a navigation is answered:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| Network first; the cached shell only when the network fails | Low | A slow network waits as it does today | High | **Yes** |
| Cache first, with a prompt once a new version is installed | Medium | Every launch after a deploy runs the old client until the player accepts | High | No |
| Stale-while-revalidate | Low | The first launch after a deploy always runs the old client | High | No |

Network first keeps today's deploy path: `index.html` revalidates, so a deploy reaches clients at once.
The cache matters only when the network fails, and then no API answers anyway.

How a page left open across a deploy updates:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| The new worker activates at once; a stale page reloads on its next route change outside a run | Low | One extra page load after a deploy | High | **Yes** |
| A toast "Neue Version" with a reload button | Low | A press for something the player does not care about; a toast mid-run distracts | High | No |
| The browser default: the new worker waits until every window closes | Lowest | An installed app kept in memory runs an old client for days | High | No |

The frontend's schemas strip unknown fields, so an added API field never breaks an old client.
A renamed or removed field does: the old client reports `invalid_response`.
So a resident app must not outlive a deploy by days.

How a page learns that it is stale:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| The page watches `controllerchange`: a new worker taking over a page that already had one marks it stale | Low | A page loaded during a deploy reloads once more | High | **Yes** |
| The worker posts its build id; the page compares it with a build id meta tag in the shell | Medium | A meta tag, a message and a comparison; the challenge-preview template must keep the tag | High | No |

Every deploy changes the worker's bytes, so every deploy installs a new worker that takes over open pages.
The page needs no version of its own.

How the install offer appears:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| Hold back the browser's prompt; an own row on the returning home offers it | Low | One more element on screen 02 | High | **Yes** |
| Leave Chrome's install bar as it is | None | The bar can cover the hold buttons mid-run; iOS gets no offer | High | No |
| An install button in the navbar | Low | Competes with the leaderboard and language controls on every page | High | No |

- Once the manifest ships, Chrome may show its own install bar at any time, a run included. Holding the event back prevents it.
- Home for a returning player is calm, and a player who played once knows the game is worth an icon.
- The row is the first close control on screen 02. It is an offer a player may never want, not news that ends itself.

How the icons are made:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| Checked-in PNGs, rendered once from a checked-in SVG source | Low | A redraw needs a manual render | High | **Yes** |
| Rasterised in the edge image build | Medium | A rasteriser dependency in every release build | High | No |

The icons change as rarely as `og.png`, which is checked in too.

### Manifest

The edge serves `/manifest.webmanifest`:

| Member | Value |
| --- | --- |
| `id` | `/` |
| `name` | What The Flag |
| `short_name` | What The Flag |
| `description` | The description meta tag of `index.html` |
| `start_url` | `/` |
| `scope` | `/` |
| `display` | `standalone` |
| `theme_color` | `#12142B` |
| `background_color` | `#12142B` |
| `icons` | 192 and 512 px with purpose `any`; 512 px with purpose `maskable` |

- `theme_color` and `background_color` equal the `theme-color` meta tag and the `background` token.
- Android's splash screen draws the 512 px icon on `background_color`, so the launch stays dark.
- A manifest holds one language. The description copies the existing English meta description; a test keeps both equal.
- No `orientation`: the layout is a centred column that works in landscape, as the tab already does.

### Icons

- One SVG source: the navbar's flag mark on a full-bleed `background` square.
  The pole is `foreground-muted`, the pennant `accent`.
- `any` icons at 192 and 512 px place the mark within the middle 75 %.
- The `maskable` icon at 512 px places the mark within the middle 60 %, inside the maskable safe zone.
- An `apple-touch-icon` at 180 px uses the `any` artwork. iOS rounds the corners itself.
- The icons are opaque. iOS fills a transparent touch icon with black.
- `favicon.svg` stays as it is.

### Shell

`index.html` gains:

- a manifest link;
- an `apple-touch-icon` link;
- `apple-mobile-web-app-status-bar-style` set to `black-translucent`.
  The installed iOS app then draws under the status bar. The layout already pads by `safe-area-inset-top`.

The three new tags sit outside the marked Open Graph block, so the challenge-preview template `q.html` keeps them.

### Service worker

- The build emits the worker at `/sw.js`, unhashed, with scope `/`.
- The **build id** is a hash of the build's file names. The build writes it into the worker as its cache name.
- The worker's precache list is every file the bundle emits under `/assets/`: scripts, styles and fonts.
  Files from `public/` stay out: flags, `og.png`, the favicon and the icons.
- Install opens the cache named by the build id. It adds `/`, revalidated, and every listed file.
  A missing file fails the install, so the previous worker keeps serving.
- Install calls `skipWaiting`. Activate deletes every other cache, claims open pages and enables navigation preload.
- Fetch handling, only for `GET` on the site's own origin:

| Request | Answer |
| --- | --- |
| Path under `/api/` | Not handled: the browser fetches it as if no worker existed |
| A navigation | The preloaded or fetched network response; the cached `/` only when the fetch throws |
| Path under `/assets/` | The cached file, else the network |
| Anything else | Not handled |

- The worker never writes a network response into the cache. The cache holds exactly one build.
- A server error on a navigation reaches the page as it is. Only a failed connection falls back.
- `/api` never touches the cache, so the player key cookie (D14) and every answer stay live.
- Navigation preload starts the network fetch while the worker boots. Every launch of the installed app is such a navigation.
- The request rule is a pure function of method, origin, mode and path.
  It answers bypass, network first or cache first.
  The worker module wraps it.

### Registration and updates

- The SPA registers the worker in production builds only. The Vite dev server never runs one.
- A browser without service workers runs the site as today.
- The SPA calls the registration's `update()` whenever the page becomes visible again.
  A resident app routes on the client and makes no navigation that would check for a new worker.
- A page is **stale** once `controllerchange` fires while it already has a controlling worker.
  The first takeover of a page loaded without a worker does not count.
- On the first route change after it turns stale, the page reloads at its new URL.
  A route change to `/play/:runId` never reloads, so a run starts and plays without a reload.
  Leaving the run, to home or the leaderboard, reloads.
- "Play again" goes from one run to the next, so a player who only replays never reloads.
  This is accepted: a reload at a new run would cost time on its clock.
- A page loaded while a deploy rolls out may already run the new client and still reload once. This is accepted.
- The staleness tracker and the reload rule are pure functions. The router hook wraps them.

### Install feature

A new `install` feature owns the browser's install event, the install row and the iOS sheet.

- The feature exposes one listener that the app entry installs before the first render.
  `beforeinstallprompt` can fire before React mounts.
- The listener catches `beforeinstallprompt` and holds it back. Chrome then never shows its own bar.
- The feature reads the display mode: standalone through `display-mode: standalone` or iOS's `navigator.standalone`.
- The returning home (screen 02) shows the **install row** when all hold:
  - the page is not standalone;
  - the player has not hidden the row in this browser;
  - a held install event exists, or `navigator.standalone` is `false` (iOS and iPadOS WebKit).
- The row sits below the playing-as line, as the last element of the returning home.
- The first-visit home never shows it.
- The row is one press target plus a hide button:
  - a 44 px row in `foreground-soft` at 15 px with a phone icon, `aria-hidden`;
  - the hide button is a 44 px icon button with the label "Ausblenden".
- Pressing the row with a held event calls its `prompt()`.
  After `prompt()` the held event is spent.
  The row goes on either outcome and returns only when the browser fires a new `beforeinstallprompt`.
- `appinstalled` removes the row too.
- Pressing the row on iOS opens the existing `Sheet` with three numbered steps.
- Hiding stores a flag through the existing storage helper. Blocked storage hides it for this page only.
  Safari may delete the flag after 7 days without a visit; the row then returns once.

### Offline home

- While `/api/me` fails, home shows only the danger `Banner`, in place of either layout.
  Today a failing `/api/me` shows the first-visit layout, so a returning player sees a name field.
- The banner's text is the error's generic message, as the leaderboard's error state shows it.
  For an unreachable server: "Der Server ist nicht erreichbar. Prüfe deine Verbindung."
- The client maps a failed connection and a 502, 503 or 504 to one code. The text therefore names the server, not the player's connection.
- Its action refetches `/api/me`. The query's own retries run first, as today.
- The banner matters because the app can now open offline. Without the worker, the browser shows its error page.
- The leaderboard and challenge pages keep their existing error states with retry.

### Edge

- `/manifest.webmanifest` takes its type from the edge image's MIME table.
  The `caddy:2.11.9-alpine` image maps `.webmanifest` to `application/manifest+json`; the smoke check pins it.
- The manifest and `/sw.js` keep the catch-all's `Cache-Control: no-cache`, so a deploy reaches both at once.
- The PNG icons fall under the existing one-hour cache for `*.png`.
- The CSP stays as it is:
  - `manifest-src 'self'` already admits the manifest;
  - without `worker-src`, workers fall back to `script-src 'self'`;
  - the worker's own fetches fall under `connect-src 'self'`.
- A missing `/assets/` file stays a 404, so a worker install never caches `index.html` as a script.

### Copy

| Key | de | en |
| --- | --- | --- |
| installRow | Als App installieren | Install as an app |
| installHide | Ausblenden | Hide |
| installSheetTitle | Zum Home-Bildschirm | Add to Home Screen |
| installSheetBody | Dann startet What The Flag wie eine App, ohne Browserleiste. | What The Flag then opens like an app, without the browser bar. |
| installStep1 | Öffne das Teilen-Menü des Browsers. | Open the browser's share menu. |
| installStep2 | Wähle „Zum Home-Bildschirm“. | Choose "Add to Home Screen". |
| installStep3 | Tippe auf „Hinzufügen“. | Tap "Add". |

- The keys join the install feature's `messages.ts`.
- The banner's text comes from the generic error messages. Its action reuses the play feature's `retry`.
- The sheet's close label reuses `close`.
- The step texts name the share menu generically. Safari places it differently on iPhone, iPad and across iOS versions.

## Testing Decisions

Tests check what a player sees and what the edge serves.

- The worker's request rule, as a pure function, in one table:
  - `GET /api/me`, `POST /api/runs` and a navigation to `/api/health`: bypass;
  - navigations to `/`, `/q/<id>` and `/play/<id>`: network first;
  - `GET /assets/<file>`: cache first;
  - `GET /flags/<key>.svg`, `GET /og.png`, a cross-origin request and a `POST` outside `/api`: bypass.
- The staleness tracker and reload rule, as pure functions in one table:
  - loaded without a controller, first `controllerchange`: not stale;
  - loaded without a controller, second `controllerchange`: stale;
  - loaded with a controller, first `controllerchange`: stale;
  - stale with target `/play/<id>`: no reload; stale with target `/leaderboard` or `/`: reload.
- Home feature tests over `FakeApi` and `renderRoute()`, beside the existing home tests.
  They install the install feature's listener and dispatch a fake `beforeinstallprompt` through it.
  - a returning player with a held install event sees the row; pressing it calls `prompt()`;
  - accepted: the row goes; dismissed: the row goes;
  - `navigator.standalone` false: the row opens the sheet with the three steps;
  - no row on the first-visit home, in standalone mode, without an event on a non-iOS browser, and after hiding;
  - `/api/me` failing shows the banner with the generic error text and no name field; its action refetches and the banner goes.
  - The fake `matchMedia` gains a `standalone` feature.
- A manifest test in the frontend, as a repo rule:
  - every listed icon file exists, and its PNG header matches its `sizes`;
  - `theme_color` equals the `theme-color` meta tag of `index.html`;
  - `description` equals the description meta tag of `index.html`.
- The smoke script gains a `pwa` check through the real edge:
  - `/manifest.webmanifest` answers `application/manifest+json`;
  - `/sw.js` answers a JavaScript type with `Cache-Control: no-cache`;
  - every `/assets/` path named in `/sw.js` answers 200, so a worker install cannot fail on a 404.
- The device matrix of [prd-redesign.md](prd-redesign.md) adds before release:
  - Android Chrome: install from the row, launch, splash and status bar colours, the icon label;
  - iOS Safari: add from the sheet's steps, launch, status bar and safe area, the label;
  - both: an offline launch shows the shell and banner; a deploy reaches an open app on its next page change;
  - both: whether the installed app knows the player from the browser, through `/api/me`'s `lastName`;
  - macOS Safari and the in-app browsers of WhatsApp and Instagram on iOS: whether the row shows, and whether its steps apply.
- Service worker registration and the `update()` on visibility: none, covered by the device matrix. jsdom has no service worker.
- The worker's cache handling: none beyond the request rule and the smoke check. It wraps the Cache API in a few calls.

## Out of Scope

- Push notifications, background sync and periodic sync.
- Playing offline. Every question, answer and clock lives on the server.
- Caching flags, `og.png` or any `/api` response.
- Store listings: a Trusted Web Activity on Google Play, an App Store wrapper.
- Chrome's richer install dialog with screenshots, and iOS splash images per device size.
- App shortcuts in the manifest, such as a leaderboard shortcut.
- A localised manifest; a manifest holds one language.
- Moving a player key from the browser into an installed app.
- Redrawing `favicon.svg` in the A+ colours.
- Install counts in `stats.sql`. The server sees no difference between a tab and the app.

## Further Notes

- Android installs share Chrome's cookies, so the installed app keeps the player key (D14).
- iOS gives a home-screen app its own storage. Whether it copies Safari's cookies at install is unverified.
  If not, the installed app starts as a new player without name, record or world rank (D14).
  The device matrix settles it; a key transfer would be its own PRD.
- Home-screen apps on iOS are not part of Safari's 7-day deletion of script-writable storage. The player key is a server cookie either way.
- The next deploy fixes a worker bug: the browser checks the never-cached `/sw.js` on every navigation.
  A worker that unregisters itself and deletes its caches is the last resort.
- Documents this PRD changes when it lands:

| Document | Change |
| --- | --- |
| `docs/UBIQUITOUS_LANGUAGE.md` | Installed app, Offline shell, Install row and Stale page move from the follow-up table into the main table |
| `docs/decisions.md` | The next free D-number: the service worker answers navigations network first and caches only the build's files, never `/api` |
| `docs/redesign/screens.md` | Screen 02 gains the install row with its hide button below the playing-as line, and the error banner in place of the layout |
| `docs/redesign/copy.md` | The seven keys move from Follow-ups to Home |
| `docs/redesign/design-system.md` | An `InstallRow` component row; `Banner`'s danger variant names the home's `/api/me` failure |
| `docs/prds/prd-redesign.md` | A failing `/api/me` shows the banner, not the first-visit layout, in Data sources and Testing Decisions; Out of Scope drops the installable app |
| `docs/prds/prd-rebuild.md` | "The browser keeps only the locale" adds the install row's hide flag |
