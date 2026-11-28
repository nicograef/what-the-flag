# Plan: Installable app

> Source PRD: docs/prds/prd-installable-app.md. Written against the code as it stands after `plan-simple-sharing.md` lands: no quiz board, no challenge page, no `lastQuizId`, and the share page at `/s/:shareId`.
> It also lands after `plan-story-share-image.md`, whose `frontend/src/lib/brand-mark.ts — brandMark` holds the flag mark's two paths.

## Goal

What The Flag installs from the browser and starts from its own icon in a dark standalone window.
The returning home offers a hideable install row: the browser's install dialog on Android and desktop Chrome, three steps in a sheet on iOS.
Opened offline, the app starts from a cached shell and home says the server is unreachable.
A deploy reaches an installed app on its next launch, and an app left open on its next route change outside a run.

## Architectural decisions

- **No backend, route, schema, migration or wire change.** No golden, zod schema or `api-contract.test.ts` change. No new dependency.
- **Edge**: `reverse-proxy/Caddyfile` keeps every directive, the CSP of D12 included; phase 1 only adds "the app icons" to `@public`'s comment.
  `/manifest.webmanifest` and `/sw.js` fall to the catch-all with `Cache-Control: no-cache`; the PNG icons fall under `@public`'s one-hour cache.
  The manifest's type comes from the edge image's MIME table: `caddy:2.11.9-alpine`'s `/etc/mime.types` maps `webmanifest` to `application/manifest+json` (checked), and Go's `mime` reads it. The smoke `pwa` check pins it.
- **Manifest** `frontend/public/manifest.webmanifest`, Prettier-clean JSON (`format:check` covers it), the PRD's Manifest table:
  `id` `/`, `name` and `short_name` "What The Flag", `description` equal to `index.html`'s description meta, `start_url` and `scope` `/`, `display` `standalone`, `theme_color` and `background_color` `#12142B`.
  `icons`: `/icons/icon-192.png` (192x192, `any`), `/icons/icon-512.png` (512x512, `any`), `/icons/icon-maskable-512.png` (512x512, `maskable`), all `image/png`.
- **Icons**:
  - Sources `frontend/icons/icon.svg` (mark in the middle 75 %) and `frontend/icons/icon-maskable.svg` (middle 60 %).
    Each is `viewBox="0 0 512 512"` without width or height: a full-bleed `#12142B` rect, then `brandMark`'s two paths, pole `#A9ADD6` (`foreground-muted`), pennant `#FFC93C` (`accent`).
    The mark's 32-unit box spans x 5–27, y 3–30; `any` uses `transform="translate(28.44 21.33) scale(14.222)"`, maskable `translate(73.96 68.27) scale(11.378)`.
  - PNGs rendered once with headless Chromium in a container, since the host has no runnable Chromium or rasteriser:
    `docker run --rm -v "$PWD/frontend:/w" -w /w alpine:3 sh -c 'apk add --no-cache chromium && chromium-browser --headless=new --no-sandbox --hide-scrollbars --force-device-scale-factor=1 --window-size=<n>,<n> --screenshot=<out> file:///w/icons/<svg>'`.
    The manifest test's IHDR check catches a wrong output size. If headless Chromium's minimum window size bends 180 or 192 px, render at 512 and screenshot an HTML page that scales the SVG to the target size.
    Outputs: `frontend/public/icons/icon-192.png` and `icon-512.png` from `icon.svg`; `icon-maskable-512.png` from `icon-maskable.svg`; `frontend/public/apple-touch-icon.png` (180) from `icon.svg`.
    The commit message records the command; no generator is committed.
- **Shell** `frontend/index.html` gains `<link rel="manifest" href="/manifest.webmanifest" />`, `<link rel="apple-touch-icon" href="/apple-touch-icon.png" />` and `<meta name="apple-mobile-web-app-status-bar-style" content="black-translucent" />`.
- **Install feature** `frontend/src/features/install/`:
  - `install-offer.ts`:
    - `listenForInstallPrompt(): void` adds window listeners: `beforeinstallprompt` calls `preventDefault()` and holds the event; `appinstalled` drops it.
    - `useInstallOffer(): { offer: "prompt" | "steps" | null; install(): Promise<void>; hide(): void }` reads a module store through `useSyncExternalStore`, as `lib/i18n/locale.ts` does.
    - `offer` is null when standalone (`matchMedia("(display-mode: standalone)")` or `navigator.standalone === true`) or hidden.
      Otherwise it is `"prompt"` with a held event, `"steps"` when `navigator.standalone === false`, else null.
    - `install()` calls the held event's `prompt()` and drops it; the outcome is never read.
    - `hide()` writes `wtf.installHidden` = `"1"` through `lib/storage.ts — writeItem()` and keeps an in-memory flag, so blocked storage hides it for this page.
    - `resetInstallStore(): void` drops the held event and the in-memory flag; tests only.
    - `BeforeInstallPromptEvent` and `navigator.standalone` are typed locally; lib DOM has neither.
  - `install-row.tsx — InstallRow()`: null without an offer.
    Otherwise a 44 px row: a full-width `<button>` with a lucide `Smartphone` icon (`aria-hidden`) and `installRow` in `foreground-soft` 15 px, then a 44 px icon button with lucide `X` and `aria-label` `installHide`.
    `"prompt"` calls `install()`; `"steps"` opens `components/ui/sheet.tsx — Sheet()` titled `installSheetTitle`, with `installSheetBody` and an `<ol>` of `installStep1`–`installStep3`; its close label is play's `close`.
  - `messages.ts — messages`: the PRD's seven keys, both locales, built with `defineMessages`.
- **Service worker**:
  - `frontend/src/sw/rule.ts — requestRule(request: { method: string; url: string; mode: string }, origin: string): "bypass" | "network-first" | "cache-first"`, pure:
    not `GET`, another origin or a path under `/api/` bypasses; a `navigate` mode is network first; a path under `/assets/` is cache first; anything else bypasses.
  - `frontend/src/sw/worker.ts` starts with `/// <reference lib="webworker" />` and `declare const self: ServiceWorkerGlobalScope`; it imports `./rule`. A probe showed `tsc -b` passes under `tsconfig.app.json` with it, so no worker tsconfig.
    Placeholders `declare const __BUILD_ID__: string` and `declare const __PRECACHE__: string[]`.
  - `frontend/vite.config.ts — serviceWorker(): Plugin`, `apply: "build"`, in `generateBundle`:
    the bundle keys under `assets/`, sorted, become `__PRECACHE__` as `/`-prefixed paths; their SHA-256 (`node:crypto`), first 16 hex digits, becomes `__BUILD_ID__`; both replace the placeholders in the `sw.js` chunk via `JSON.stringify`.
    `build.rolldownOptions.input` is `{ index: index.html, sw: src/sw/worker.ts }`; `output.entryFileNames` maps the `sw` chunk to `sw.js`, the rest to `assets/[name]-[hash].js`.
    A probe built it: the app chunk's hash stays the same, and `sw.js` has no `import` or `export`, so it registers as a classic script.
  - Worker behaviour: install opens cache `__BUILD_ID__` and `addAll`s `new Request("/", { cache: "no-cache" })` plus `__PRECACHE__`.
    Activate deletes every other cache and enables navigation preload.
    Fetch: bypass never calls `respondWith`; network first answers `(await event.preloadResponse) ?? (await fetch(request))`, and on a throw `caches.match("/")`; cache first answers `(await caches.match(request)) ?? fetch(request)`. Nothing writes to the cache after install.
  - Phase 3 adds `skipWaiting()` after install and `clients.claim()` in activate.
- **Registration** `frontend/src/app/service-worker.ts`:
  - `registerServiceWorker(router: Pick<DataRouter, "subscribe" | "state">): void`; phase 2 lands it without the parameter.
    `main.tsx` calls it only under `import.meta.env.PROD`; without `navigator.serviceWorker` it returns.
    It registers `/sw.js` with scope `/` on window `load`.
  - Phase 3: `Staleness = { controlled: boolean; stale: boolean }`;
    `afterControllerChange(s: Staleness): Staleness` returns `{ controlled: true, stale: s.controlled || s.stale }`;
    `reloadsOn(stale: boolean, path: string): boolean` is `stale && !path.startsWith("/play/")`.
    The start state reads `controlled: navigator.serviceWorker.controller !== null`.
    `router.subscribe` compares each state's `location.key` with the last, which starts as `router.state.location.key` when `registerServiceWorker(router)` runs, so a navigation or fetcher update on the same route never reloads; on a change where `reloadsOn()` holds it calls `window.location.reload()`, so the page reloads at its new URL.
    `visibilitychange` to `visible` calls the registration's `update()`.
  - The PRD's "router hook" is this subscription: no component, and jsdom's memory router never runs it.
- **Home** (`frontend/src/features/play/home-page.tsx`):
  - `Returning()` renders `<InstallRow />` after `NameForm`, as its last element. `FirstVisit()` never does.
  - `HomePage()`: on `me.isError` it renders only a danger `Banner` with lucide `WifiOff`, `errorMessage(me.error, locale)` and the action play's `retry`, calling `me.refetch()`.
    Its doc comment names the first-visit layout while the server knows no name and the danger banner while `/api/me` fails.
- **Test fakes**: `frontend/src/test/media.ts` gains `standalone: boolean`, matched by `display-mode: standalone`.
  `home-page.test.tsx` calls `listenForInstallPrompt()` in `beforeAll` and `resetInstallStore()` in `afterEach`.
  A fake event is `Object.assign(new Event("beforeinstallprompt", { cancelable: true }), { prompt: vi.fn(() => Promise.resolve()) })`, dispatched on `window` inside `act`.
  `navigator.standalone` is set with `Object.defineProperty(navigator, "standalone", { value, configurable: true })` and deleted after the test.
- **Cuts**:
  - The PRD's "accepted" and "dismissed" cases are one case: the code never reads `userChoice`, so both run the same path.
  - No worker tsconfig and no rasteriser script. The probe showed the lib reference typechecks; the icons render once.
  - Two SVG sources, not one: the `any` and `maskable` artwork place the mark differently, which one file cannot render.

## Inventory

- `frontend/index.html` — the description and `theme-color` metas the manifest copies; the shell gains three tags.
- `frontend/public/` — `favicon.svg`, `og.png` and `flags/` stay out of the precache; the icons and manifest join.
- `frontend/vite.config.ts` — the build config the plugin and second input join.
- `frontend/tsconfig.app.json` — includes `src`, so `src/sw/` typechecks with the app.
- `frontend/src/main.tsx` — the entry: install listener before render, registration in production.
- `frontend/src/app/router.tsx — router` — the browser router whose `subscribe` drives the stale reload.
- `frontend/src/lib/brand-mark.ts — brandMark` — the flag mark's two paths the icons copy.
- `frontend/src/features/play/home-page.tsx — HomePage(), Returning(), FirstVisit()` — the install row's home and the banner's place.
- `frontend/src/features/play/home-page.test.tsx` — "shows the first-visit layout when /api/me fails" becomes the banner case; the install cases join.
- `frontend/src/features/play/name-form.tsx — NameForm()` — renders the playing-as line the row sits below.
- `frontend/src/features/play/messages.ts — messages` (`retry`, `close`) — reused labels.
- `frontend/src/components/ui/sheet.tsx — Sheet()`; `banner.tsx — Banner()` — the iOS sheet and the offline banner.
- `frontend/src/lib/storage.ts — readItem(), writeItem()` — the hide flag.
- `frontend/src/lib/i18n/locale.ts — useLocale(), resetLocaleStore()` — the store pattern the install store copies.
- `frontend/src/lib/i18n/error-messages.ts — errorMessage()`; `frontend/src/lib/api.ts — createApiClient()` — a lost connection and a bodiless 502–504 map to `network`.
- `frontend/src/lib/query-client.ts — shouldRetry()` — two retries before the banner shows.
- `frontend/src/test/media.ts — installMatchMedia(), setMedia()`; `frontend/src/test/fake-api.ts — FakeApi.reject()`; `frontend/src/test/setup.ts`.
- `frontend/src/test/api-contract.test.ts` — imports goldens through `import.meta.glob`; the manifest test reads its files the same way (`node:fs` does not typecheck under `tsconfig.app.json`).
- `reverse-proxy/Caddyfile` — CSP, `@public` and catch-all caching; only `@public`'s comment changes. `reverse-proxy/Dockerfile` — `caddy:2.11.9-alpine`.
- `scripts/smoke.sh` — gains the `pwa` check after `csp` and the `sw` check after `pwa`; the header comment lists both.
- `docs/UBIQUITOUS_LANGUAGE.md`, `docs/decisions.md`, `docs/redesign/screens.md` (01, 02), `docs/redesign/copy.md` (Home, Follow-ups), `docs/redesign/design-system.md` (Components), `docs/redesign/README.md`, `docs/prds/prd-redesign.md`, `docs/prds/prd-rebuild.md`.

## Open questions / Risks

- **Chrome installability without a worker.** Phase 1 ships a manifest before any worker. Current Chrome no longer requires a fetch handler to fire `beforeinstallprompt`; this is an inference.
- **Worker lib in the app program.** The webworker lib reference adds worker globals to the whole app program. The probe passed `tsc -b` and `oxlint --type-aware`; a future TypeScript may report conflicts, and a `tsconfig.sw.json` then splits it out.
- **Device matrix (owner, before release, not a criterion).** As the PRD's Testing Decisions: Android Chrome and iOS Safari install, launch, colours, label, offline launch, deploy pickup, whether the iOS app keeps the player cookie; macOS Safari and the WhatsApp and Instagram in-app browsers.
- **Shared files with other plans.** `scripts/smoke.sh`, `frontend/index.html`, `docs/UBIQUITOUS_LANGUAGE.md`, `docs/decisions.md` and `docs/redesign/*` are edited by other plans too; this plan runs sequentially with them.
- **Gate load.** Phases 1 and 2 run `make e2e`, which builds the production stack.

## Phase 1: Install from home

**Depends on**: none

### Context

- `frontend/index.html`, `frontend/public/`, `frontend/icons/` (new).
- `frontend/src/main.tsx`; `frontend/src/lib/brand-mark.ts — brandMark`.
- `frontend/src/features/install/` (new): `install-offer.ts`, `install-row.tsx`, `messages.ts`, `manifest.test.ts`.
- `frontend/src/features/play/home-page.tsx — Returning()`; `home-page.test.tsx`; `name-form.tsx — NameForm()`; `messages.ts — close`.
- `frontend/src/components/ui/sheet.tsx — Sheet()`; `frontend/src/lib/storage.ts — writeItem(), readItem()`; `frontend/src/lib/i18n/locale.ts` (store pattern).
- `frontend/src/test/media.ts`.
- `scripts/smoke.sh`; `reverse-proxy/Caddyfile` (`@public`'s comment only).
- `docs/UBIQUITOUS_LANGUAGE.md`, `docs/redesign/screens.md` (02), `docs/redesign/copy.md`, `docs/redesign/design-system.md`, `docs/redesign/README.md`, `docs/prds/prd-rebuild.md`.

### What to build

- **Icons and manifest**: the two SVG sources, the four PNGs and `public/manifest.webmanifest` as in the header.
  `reverse-proxy/Caddyfile`'s `@public` comment adds "the app icons"; no directive changes.
- **Shell**: the three `index.html` tags of the header.
- **Install feature**: `install-offer.ts`, `install-row.tsx` and `messages.ts` as in the header. `main.tsx` calls `listenForInstallPrompt()` before `createRoot`.
- **Home**: `Returning()` renders `<InstallRow />` as its last element.
- **Manifest test** `frontend/src/features/install/manifest.test.ts`, a repo rule. It reads `public/manifest.webmanifest?raw` and `index.html?raw`, and the PNGs through `import.meta.glob(..., { eager: true, query: "?inline", import: "default" })`, decoding IHDR width and height from bytes 16–23.
  - `manifest icons match their sizes`: every manifest icon's file exists and its IHDR equals its `sizes`; `/apple-touch-icon.png`, named by `index.html`, is 180x180.
  - `manifest colours and description match index.html`: `theme_color` and `background_color` equal the `theme-color` meta; `description` equals the description meta.
- **Home tests** in `home-page.test.tsx`, with the listener and fakes of the header and `setMedia({ standalone })` from `test/media.ts`:
  - `offers the install row to a returning player and prompts on press`: after a fake event, "Als App installieren" shows; pressing it calls `prompt()` once and the row goes.
  - `opens the install steps on iOS`: `navigator.standalone` false, no event; pressing the row opens the "Zum Home-Bildschirm" sheet with three list items, the step texts in order.
  - `hides the install row for good`: pressing "Ausblenden" removes the row; after `cleanup()` and `resetInstallStore()`, so only the stored flag remains, a second `renderRoute("/")` with a new event shows no row.
  - One `it.each` table named `install row $case`, the expected visibility a literal per row; every row but the last dispatches a fake event:
    - returning player in a browser tab, event held: shown;
    - first visit, event held: absent;
    - returning player, `setMedia({ standalone: true })`, event held: absent;
    - returning player, no event, `navigator.standalone` undefined: absent.
- **Smoke**: a `pwa` check after `csp`: `/manifest.webmanifest` answers 200 with `Content-Type: application/manifest+json`. The header comment names it.
- **Docs**, each the current state:
  - `UBIQUITOUS_LANGUAGE.md`: "Installed app" and "Install row" move into the main table without the PRD column.
  - `docs/redesign/README.md`: "The browser stores only the locale." becomes "The browser stores only the locale and whether the install row is hidden."
  - `screens.md` 02: a numbered note "Install row" after the playing-as note: below the playing-as line, 44 px, phone icon, hide button, absent in the installed app and on first visit, not in the image. The PRD sentence keeps only the error banner.
  - `copy.md`: the seven install keys move from Follow-ups to Home.
  - `design-system.md`: an `InstallRow` row in Components: 44 px row, `Smartphone` icon, `foreground-soft` 15 px label, 44 px hide icon button; states shown, hidden; the row is a `<button>`, the icon `aria-hidden`, the hide button labelled "Ausblenden".
  - `prd-rebuild.md`: "The browser keeps only the locale" becomes "The browser keeps only the locale and whether the install row is hidden."

Demo: `make fe` with `make be`; play once, return home in desktop Chrome; "Als App installieren" opens Chrome's install dialog, and the installed app opens dark without a browser bar.

### Acceptance criteria

- [ ] `cd frontend && pnpm exec vitest run src/features/install/manifest.test.ts --reporter=verbose | grep -c '✓.*> manifest ' | grep -qx 2`
- [ ] `cd frontend && pnpm exec vitest run src/features/play/home-page.test.tsx -t 'install' --reporter=verbose | grep -c '✓.*install' | grep -qx 7`
- [ ] `grep -q 'href="/manifest.webmanifest"' frontend/index.html && grep -q 'href="/apple-touch-icon.png"' frontend/index.html && grep -q 'content="black-translucent"' frontend/index.html && grep -q 'listenForInstallPrompt()' frontend/src/main.tsx && test -f frontend/icons/icon.svg && test -f frontend/icons/icon-maskable.svg && grep -q 'the app icons' reverse-proxy/Caddyfile`
- [ ] `awk '/^## Terms of follow-up/{exit} /^\| (Installed app|Install row) \|/{n++} END{exit n!=2}' docs/UBIQUITOUS_LANGUAGE.md && ! grep -qE '^\| (Installed app|Install row) \|.*prd-installable-app' docs/UBIQUITOUS_LANGUAGE.md && grep -qE '^[0-9]+\. Install row' docs/redesign/screens.md && grep -q '^| .InstallRow. |' docs/redesign/design-system.md && grep -q 'install row' docs/prds/prd-rebuild.md && grep -q 'install row is hidden' docs/redesign/README.md`
- [ ] `awk '/^## Home$/{f=1;next} /^## /{f=0} f && /^\| install(Row|Hide|SheetTitle|SheetBody|Step1|Step2|Step3) \|/{n++} END{exit n!=7}' docs/redesign/copy.md && ! grep -qE '^\| \[?Installable app' docs/redesign/copy.md`
- [ ] `make fe-check && log=$(mktemp) && make e2e >"$log" 2>&1 && grep -qx 'ok pwa' "$log"`

## Phase 2: Offline shell

**Depends on**: 1

### Context

- `frontend/vite.config.ts`; `frontend/tsconfig.app.json` (read only).
- `frontend/src/sw/` (new): `rule.ts`, `rule.test.ts`, `worker.ts`.
- `frontend/src/app/service-worker.ts` (new); `frontend/src/main.tsx`.
- `frontend/src/features/play/home-page.tsx — HomePage()` and its doc comment; `home-page.test.tsx`; `messages.ts — retry`.
- `frontend/src/components/ui/banner.tsx — Banner()`; `frontend/src/lib/i18n/error-messages.ts — errorMessage()`; `frontend/src/lib/query-client.ts — shouldRetry()`; `frontend/src/test/fake-api.ts — FakeApi.reject()`.
- `scripts/smoke.sh`; `reverse-proxy/Caddyfile` (read only).
- `docs/UBIQUITOUS_LANGUAGE.md`, `docs/decisions.md`, `docs/redesign/screens.md` (01, 02), `docs/redesign/copy.md`, `docs/redesign/design-system.md`, `docs/prds/prd-redesign.md`.

### What to build

- **Worker**: `rule.ts`, `worker.ts` without `skipWaiting()` and `clients.claim()`, and the `serviceWorker()` plugin with the second input, as in the header.
- **Rule test** `frontend/src/sw/rule.test.ts`, one `it.each` table named `request rule $name`, origin `https://what-the-flag.de`:
  - bypass: `GET /api/me`, `POST /api/runs`, a navigation to `/api/health`, `GET /flags/de.svg`, `GET /og.png`, `GET https://example.com/assets/x.js`, `POST /leaderboard`;
  - network first: navigations to `/`, `/s/<id>`, `/play/<id>`;
  - cache first: `GET /assets/index-abc.js`.
- **Registration**: `service-worker.ts — registerServiceWorker()` as in the header; `main.tsx` calls it under `import.meta.env.PROD`.
- **Offline home**: `HomePage()` renders the banner of the header while `/api/me` fails; its doc comment says so.
  `home-page.test.tsx`: "shows the first-visit layout when /api/me fails" becomes `shows the error banner while /api/me fails`.
  `GET /api/me` rejects three times as the network does, then answers a returning player.
  The alert reads "Der Server ist nicht erreichbar. Prüfe deine Verbindung." and no "Dein Name" field shows; "Erneut versuchen" refetches and the record shows.
- **Smoke**: a `sw` check after `pwa` fetches `/sw.js`: 200, a `Content-Type` containing `javascript`, `Cache-Control: no-cache`; every distinct `/assets/` path in its body answers 200, and at least one is named. The header comment names it.
- **Docs**, each the current state:
  - `decisions.md`: the next free D-number: "The service worker answers navigations network first and caches only the build's `/assets/` files, never `/api` or `public/`. A deploy reaches every client at once, and the player cookie and every answer stay live."
  - `UBIQUITOUS_LANGUAGE.md`: "Offline shell" moves into the main table without the PRD column.
  - `screens.md` 01: "Shown while `/api/me` has no `lastName`, and when `/api/me` fails." becomes "Shown while `/api/me` has no `lastName`."
  - `screens.md` 02: a numbered note "Error banner": while `/api/me` fails, only the danger banner with the generic error text and "Erneut versuchen" shows, in place of either layout; not in the image. The PRD sentence goes.
  - `copy.md`: the Follow-ups note on the offline banner moves to Home: a failing `/api/me` shows the generic error text with play's `retry`; a Follow-ups section left empty goes with its heading.
  - `design-system.md`: `Banner`'s danger state names the play screen's lost connection and home's failing `/api/me`.
  - `prd-redesign.md`: Data sources and Testing Decisions say a failing `/api/me` shows the banner, not the first-visit layout; Out of Scope drops the installable-app bullet.

Demo: `make e2e`'s stack in Chrome; load home, stop the edge container, relaunch the installed app: the dark shell opens from the cache with the banner; start the edge and press "Erneut versuchen".

### Acceptance criteria

- [ ] `cd frontend && pnpm exec vitest run src/sw/rule.test.ts --reporter=verbose | grep -c '✓.*request rule' | grep -qx 11`
- [ ] `cd frontend && pnpm build >/dev/null && node -e "new Function(require('fs').readFileSync('dist/sw.js','utf8'))" && grep -q '"/assets/index-' dist/sw.js && ! grep -qE '__PRECACHE__|__BUILD_ID__|/flags/' dist/sw.js`
- [ ] `cd frontend && pnpm exec vitest run src/features/play/home-page.test.tsx -t 'shows the error banner while /api/me fails' --reporter=verbose | grep -q '✓.*shows the error banner while /api/me fails'`
- [ ] `grep -q 'import.meta.env.PROD' frontend/src/main.tsx && grep -q 'registerServiceWorker(' frontend/src/main.tsx && grep -q '"/sw.js"' frontend/src/app/service-worker.ts`
- [ ] `grep -qE '^- D[0-9]+: The service worker answers navigations network first' docs/decisions.md && awk '/^## Terms of follow-up/{exit} /^\| Offline shell \|/{n++} END{exit n!=1}' docs/UBIQUITOUS_LANGUAGE.md && grep -qE '^[0-9]+\. Error banner' docs/redesign/screens.md && ! grep -q 'prd-installable-app' docs/redesign/screens.md && ! grep -q 'and when ./api/me. fails' docs/redesign/screens.md`
- [ ] `grep -q '^| .Banner. |.*/api/me' docs/redesign/design-system.md && ! grep -qi 'installable app' docs/redesign/copy.md && ! grep -q 'A failing ./api/me. also shows it' docs/prds/prd-redesign.md && ! grep -q 'and for a failing' docs/prds/prd-redesign.md && ! grep -q 'prd-installable-app' docs/prds/prd-redesign.md`
- [ ] `make fe-check && log=$(mktemp) && make e2e >"$log" 2>&1 && grep -qx 'ok sw' "$log"`

## Phase 3: An open app follows a deploy

**Depends on**: 2

### Context

- `frontend/src/sw/worker.ts`.
- `frontend/src/app/service-worker.ts — registerServiceWorker()`; `frontend/src/main.tsx`; `frontend/src/app/router.tsx — router`.
- `docs/UBIQUITOUS_LANGUAGE.md`, `docs/redesign/README.md`.

### What to build

- **Worker**: install ends with `self.skipWaiting()`; activate also calls `self.clients.claim()`.
- **Page**: `Staleness`, `afterControllerChange()`, `reloadsOn()`, the `router.subscribe` reload and the `visibilitychange` `update()`, as in the header. `main.tsx` passes `router`.
- **Staleness test** `frontend/src/app/service-worker.test.ts`, one `it.each` table named `staleness $name`:
  - loaded without a controller, first change: not stale;
  - loaded without a controller, second change: stale;
  - loaded with a controller, first change: stale;
  - stale, target `/play/<id>`: no reload; stale, target `/leaderboard`: reload; stale, target `/`: reload.
- **Docs**:
  - `UBIQUITOUS_LANGUAGE.md`: "Stale page" moves into the main table without the PRD column; a follow-up table left empty takes its section with it.
  - `docs/redesign/README.md`: the Follow-up PRDs cell drops `prd-installable-app.md`; a cell left empty takes row 6 with it.

Demo: open the `make e2e` stack in Chrome on the leaderboard; rebuild and restart the edge with a changed bundle; within a run nothing reloads; going home reloads into the new build.

### Acceptance criteria

- [ ] `cd frontend && pnpm exec vitest run src/app/service-worker.test.ts --reporter=verbose | grep -c '✓.*staleness' | grep -qx 6`
- [ ] `grep -q 'skipWaiting()' frontend/src/sw/worker.ts && grep -q 'clients.claim()' frontend/src/sw/worker.ts && grep -q 'controllerchange' frontend/src/app/service-worker.ts && grep -q 'visibilitychange' frontend/src/app/service-worker.ts && grep -q 'router.subscribe' frontend/src/app/service-worker.ts && grep -q 'registerServiceWorker(router)' frontend/src/main.tsx`
- [ ] `awk '/^## Terms of follow-up/{exit} /^\| Stale page \|/{n++} END{exit n!=1}' docs/UBIQUITOUS_LANGUAGE.md && ! grep -q 'prd-installable-app' docs/UBIQUITOUS_LANGUAGE.md docs/redesign/README.md`
- [ ] `make fe-check`
