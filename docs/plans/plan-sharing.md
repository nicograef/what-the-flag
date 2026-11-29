# Plan: Sharing redesign

> Source PRD: docs/prds/prd-sharing.md

## Goal

- One share sends the story image, the share text and the share link together wherever the browser shares files.
- Every share link gets a link preview in the story design: name, score, target.
- The share sheet centres the story image, with one primary action and copy and save as secondary actions.
- The story PNG keeps the share link legible, so a target that drops the text keeps the link.

## Architectural decisions

- The edge sends known crawler user agents on `/s/<uuid>` to a backend preview page; everyone else gets the SPA shell.
- A new pure backend module, `internal/preview`, renders the 1200×630 preview PNG and the page with `golang.org/x/image` and two embedded static Archivo TTFs.
- The browser keeps painting the 1080×1920 story image; the preview is a second layout of the same design.
- Two reads join the quiz HTTP adapter: `GET /api/shares/{id}/preview` and `GET /api/shares/{id}/preview.png`. Both resolve through `Share` first and take a separate preview bucket.
- The primary share sends `{ files, text }` when `canShare` accepts both, else `{ text }`; the link sits inside `text`, never in `url`.
- The preview's six German and English strings live in `internal/preview`; the sheet's strings stay in `features/play/messages.ts`.

## Inventory

- `frontend/src/features/play/share-sheet.tsx — ShareSheet()` — the sheet to redesign; today it shares `{ text }` and swallows every error.
- `frontend/src/features/play/story-row.tsx — StoryRow()` — the thumbnail row; deleted, its paint effect moves into a hook.
- `frontend/src/features/play/story-image.ts — storyLayout(), paintStory()` — the painter; gains the link floor and a two-line link.
- `frontend/src/features/play/share-text.ts — shareUrl(), buildShareText()` — the only place the link forms; gains `buildShareData()`.
- `frontend/src/features/play/messages.ts — messages` — sheet strings; choke file.
- `frontend/src/features/play/run-result.tsx — RunResult()` — opens the sheet with the message, link and story run.
- `frontend/src/components/ui/sheet.tsx — Sheet()` — the dialog; unchanged.
- `frontend/scripts/shoot-screens.cjs — steps` — the visual harness; has `share-sheet`.
- `backend/internal/quiz/httpapi/handler.go — Register(), share(), allowRead(), NewLimits()` — where the routes and the preview bucket go.
- `backend/internal/quiz/httpapi/errors.go` — `share_not_found` mapping the image route reuses.
- `backend/internal/quiz/service.go — Service.Share()` — the lookup with the finished-and-visible filter.
- `backend/internal/contract/quiz_integration_test.go — TestShare(), TestReadRateLimit()` — contract tests to extend.
- `backend/.golangci.yml — depguard domain-core` — lists pure packages.
- `backend/go.mod` — gains `golang.org/x/image`; choke file.
- `reverse-proxy/Caddyfile` — the crawler matcher; choke file.
- `scripts/smoke.sh — share, spa steps` — the crawler check joins here.
- `docs/prds/prd-story-share-image.md`, `docs/prds/prd-ui-refinement.md#Sharing`, `docs/prds/prd-rebuild.md`, `docs/UBIQUITOUS_LANGUAGE.md`, `docs/decisions.md`, `docs/README.md`, `docs/game-rules.md`, `AGENTS.md`, `NOTICE` — docs the last phase rewrites.

## Open questions / Risks

- iOS may drop the file when `text` is set (WebKit bug 251500, open). The link preview then carries the design. Device check before release.
- Android targets may ignore the caption beside a file. The painted link remains. Device check.
- A crawler missing from the list gets the generic preview. The list lives in one Caddy matcher.
- Caddy sorts `handle` blocks; the crawler block must win over the SPA fallback. The smoke step proves the order.
- `x/image` reads no GPOS kerning, so preview spacing may differ slightly from the story image (inference). The visual check decides.
- Archivo lacks Cyrillic and other scripts (inference); such names paint the nameless dare in the preview only.
- Chat and crawler caches keep a hidden run's preview up to an hour, Telegram longer.
- The Go strings repeat three frontend share strings; no test checks they agree, so a rewording touches both.

## Phase 1: Preview image route

**Depends on**: none

Runs in parallel with Phase 2: it touches only `backend/` files, Phase 2 only `frontend/` files.

### Context

- `backend/internal/quiz/httpapi/handler.go — Register(), share(), NewLimits(), clientSteps()` — route registration and buckets.
- `backend/internal/quiz/ports.go — SharedRun` — name and score the renderer receives.
- `backend/internal/quiz/service.go — Service.Share()` — the filter every preview request passes first.
- `backend/internal/contract/quiz_integration_test.go — TestShare(), TestReadRateLimit()` — patterns for hide, 404 and 429.
- `backend/internal/contract/harness_integration_test.go — newServer(), expectError()` — harness.
- `frontend/src/features/play/story-image.ts — palette, paintStory()` — the design to mirror: colours, mark, medallion, dare colouring.
- `frontend/src/lib/brand-mark.ts — brandMark` — the flag mark paths to redraw in Go.
- Before the first integration run, create and migrate the lane database:
  `docker compose -f docker-compose.yml up -d --wait --no-recreate postgres && docker compose -f docker-compose.yml exec -T postgres sh -c 'createdb -U "$POSTGRES_USER" wtf_sharing || true' && make POSTGRES_DB=wtf_sharing db-migrate`

### What to build

- `backend/internal/preview` (pure, no `net/http`):
  - `Layout(lines) Layout` — boxes of the 1200×630 layout for one or two dare and target lines, as in the PRD.
  - `Covers(name string) bool` — whether both embedded faces hold a glyph for every rune.
  - `Strings(locale) Texts` — the PRD's German and English table.
  - `Render(card Card, locale Locale) ([]byte, error)` — `Card{Name, Score, Host}` to PNG bytes.
  - `Version` — the renderer version the image URL carries, starting at 1.
  - `fonts/Archivo-Bold.ttf`, `fonts/Archivo-ExtraBold.ttf` and `fonts/OFL.txt`, from the Omnibus-Type/Archivo release, embedded with `go:embed`.
  - A renderer cache: 256 PNGs keyed by card and locale, least recently used out; a semaphore of two renders.
    The route resolves the share before it reads the cache, so a hide still answers 404.
- `backend/internal/quiz/httpapi/preview.go — previewImage()`: `GET /api/shares/{id}/preview.png`.
  - Takes the preview bucket, parses the id, calls `Service.Share`, then renders or serves the cache.
  - `l=en` picks English; anything else German. The route ignores `v`.
  - 200 `image/png`, `Cache-Control: public, max-age=3600`; 404 `share_not_found`; never touches the cookie.
- `backend/internal/quiz/httpapi/handler.go — Limits`: `Preview` (240, 250 ms) and `PreviewNetwork` (960, 62.5 ms); `allowPreview()`.
- `backend/.golangci.yml — domain-core files`: add `**/internal/preview/*.go`.
- `backend/go.mod`, `backend/go.sum`: add `golang.org/x/image`.
- `backend/internal/preview/preview_test.go`: layout, coverage and strings tests.
- `backend/internal/contract/quiz_integration_test.go`:
  - `TestSharePreviewImage` with subtests `renders`, `not_found`, `hidden_after_cache`.
  - `TestPreviewRateLimit`.
  - When `PREVIEW_DIR` is set, `renders` writes `latin-de.png`, `long-en.png` (a 20-rune name, score 123) and `cyrillic-de.png` there.
    The Cyrillic sample shows whether the embedded faces draw the name or the nameless dare.

### Acceptance criteria

- [ ] The layout fits every box inside 1200×630 for (1,1), (1,2), (2,1) and (2,2) lines: `cd backend && go test -count=1 -v -run 'TestLayout' ./internal/preview/ | grep -q -- '--- PASS: TestLayout'`
- [ ] Coverage rejects "سارا" and "李明" and accepts "Zoë" and "Złoty": `cd backend && go test -count=1 -v -run 'TestCovers' ./internal/preview/ | grep -q -- '--- PASS: TestCovers'`
- [ ] The strings match the PRD table literally: `cd backend && go test -count=1 -v -run 'TestStrings' ./internal/preview/ | grep -q -- '--- PASS: TestStrings'`
- [ ] The preview core imports no HTTP code: `grep -q 'internal/preview/\*.go' backend/.golangci.yml`
- [ ] The image route answers 200 `image/png`, 1200×630, under 300000 bytes, with `public, max-age=3600` and no `Set-Cookie`: `flock /tmp/wtf-gate.lock make POSTGRES_DB=wtf_sharing be-integration TEST_ARGS='-count=1 -v -run=TestSharePreviewImage/renders' | grep -q -- '--- PASS: TestSharePreviewImage/renders'`
- [ ] It answers 404 `share_not_found` for "nope", an unknown uuid, a playing run and a hidden run: `flock /tmp/wtf-gate.lock make POSTGRES_DB=wtf_sharing be-integration TEST_ARGS='-count=1 -v -run=TestSharePreviewImage/not_found' | grep -q -- '--- PASS: TestSharePreviewImage/not_found'`
- [ ] A hide after a cached render turns the next fetch into 404: `flock /tmp/wtf-gate.lock make POSTGRES_DB=wtf_sharing be-integration TEST_ARGS='-count=1 -v -run=TestSharePreviewImage/hidden_after_cache' | grep -q -- '--- PASS: TestSharePreviewImage/hidden_after_cache'`
- [ ] The preview bucket refuses with 429 and `Retry-After` while `/api/shares/{id}` still answers 200: `flock /tmp/wtf-gate.lock make POSTGRES_DB=wtf_sharing be-integration TEST_ARGS='-count=1 -v -run=TestPreviewRateLimit' | grep -q -- '--- PASS: TestPreviewRateLimit'`
- [ ] The lead reads three preview PNGs: `rm -rf /tmp/wtf-preview && PREVIEW_DIR=/tmp/wtf-preview flock /tmp/wtf-gate.lock make POSTGRES_DB=wtf_sharing be-integration TEST_ARGS='-count=1 -run=TestSharePreviewImage/renders' && test -s /tmp/wtf-preview/latin-de.png -a -s /tmp/wtf-preview/long-en.png -a -s /tmp/wtf-preview/cyrillic-de.png`
- [ ] The gate passes: `flock /tmp/wtf-gate.lock make POSTGRES_DB=wtf_sharing check`

## Phase 2: Share sheet around the story image

**Depends on**: none

Runs in parallel with Phase 1: it touches only `frontend/` files, Phase 1 only `backend/` files.

### Context

- `frontend/src/features/play/share-sheet.tsx — ShareSheet()` — the sheet to rebuild.
- `frontend/src/features/play/story-row.tsx — StoryRow()` — its paint effect and object URL handling move into the hook.
- `frontend/src/features/play/story-image.ts — storyLayout(), paintStory()` — the link line.
- `frontend/src/features/play/share-text.ts — buildShareText()` — beside it goes `buildShareData()`.
- `frontend/src/features/play/messages.ts — messages` — keys per the PRD table.
- `frontend/src/features/play/play.test.tsx — shareAfterOne(), sharedText()` — the share tests to extend.
- `frontend/scripts/shoot-screens.cjs — steps["share-sheet"]` — the screen to keep and extend.

### What to build

- `frontend/src/features/play/share-text.ts — buildShareData(text, file, canShare)`: `{ files: [file], text }` when a file exists and `canShare({ files, text })` holds, else `{ text }`.
- `frontend/src/features/play/story-image.ts`:
  - `paintStory()`: the link shrinks from 32 px to a floor of 24 px, then breaks after `/s/` into two 24 px lines.
  - `storyLayout()` takes `link: 1 | 2`.
- `frontend/src/features/play/use-story-image.ts — useStoryImage(run)`: paints on mount in the UI locale.
  It returns `{ state: "painting" | "ready" | "failed", image, url }` and revokes the object URL on unmount.
- `frontend/src/features/play/share-sheet.tsx — ShareSheet()`: the layout, actions, states and accessibility of the PRD's share sheet section.
  - `share()` builds the share data synchronously in the tap and calls `navigator.share` with no await before it.
  - `AbortError` is silent; other rejections set `shareFailed`. A rejected copy sets `copyFailed`.
  - The status line has a fixed height; the `empty:absolute` hack goes.
- Delete `frontend/src/features/play/story-row.tsx`.
- `frontend/src/features/play/messages.ts`: `copy`, `storySave` reworded; `copyFailed`, `shareFailed`, `storyPainting` added; `storyShare` removed.
- Tests:
  - `share-text.test.ts`: one `it.each` named "share data: …" over the builder's three rows: image and `canShare` true, image and `canShare` false, no image.
  - `story-image.test.ts`: the existing cases gain `link: 1`, a new case is `{ dare: 2, target: 2, link: 2 }`.
    The name becomes "story layout fits $dare dare, $target target and $link link lines"; it asserts `layout.link` has `link` boxes.
  - `play.test.tsx`: "shares the run through the system share sheet" keeps `{ text }`.
  - `play.test.tsx`: "copies text and link without a system share sheet" presses "Text kopieren".
  - `play.test.tsx` adds "share feedback: a failed share shows the error", "share feedback: a cancelled share shows nothing" and "share feedback: a failed copy shows the error".
- `frontend/scripts/shoot-screens.cjs — steps`: add `share-sheet-native`, which defines `navigator.share` and `navigator.canShare` before tapping "Rekord teilen".

### Acceptance criteria

- [ ] The share data builder returns each table row: `cd frontend && pnpm vitest run src/features/play/share-text.test.ts -t "share data" | grep -E "Tests +[0-9]+ passed"`
- [ ] The story layout fits a two-line link: `cd frontend && pnpm vitest run src/features/play/story-image.test.ts -t "2 link lines" | grep -E "Tests +[0-9]+ passed"`
- [ ] Share failures, cancels and copy failures behave as the PRD says: `cd frontend && pnpm vitest run src/features/play/play.test.tsx -t "share feedback" | grep -E "Tests +[0-9]+ passed"`
- [ ] Without an image, share sends `{ text }` and copy writes the same text: `cd frontend && pnpm vitest run src/features/play/play.test.tsx -t "(shares the run|copies text and link)" | grep -E "Tests +2 passed"`
- [ ] The story row is gone: `test ! -e frontend/src/features/play/story-row.tsx`
- [ ] The file-alone story share and the status hack are gone: `! grep -rnE "storyShare|empty:absolute" frontend/src`
- [ ] The sheet shows the image as the canvas, never through an `img`: `! grep -n "<img" frontend/src/features/play/share-sheet.tsx`
- [ ] The lead reads both sheets in both themes at 375×667 and 390×844: `rm -rf /tmp/wtf-ui/sharing && cd frontend && flock /tmp/wtf-gate.lock env LD_LIBRARY_PATH=/tmp/wtf-ux/libs/usr/lib/x86_64-linux-gnu FONTCONFIG_FILE=/tmp/wtf-ux/fc/fonts.conf NODE_PATH=/tmp/wtf-ui-pw/node_modules node scripts/shoot-screens.cjs sharing share-sheet share-sheet-native && test -s /tmp/wtf-ui/sharing/share-sheet-native-light-375x667.png`
- [ ] The gate passes: `flock /tmp/wtf-gate.lock make POSTGRES_DB=wtf_sharing check`

## Phase 3: Link preview for crawlers

**Depends on**: 1

Runs beside Phase 2 if Phase 2 is still open: it touches `backend/`, `reverse-proxy/` and `scripts/` only.

### Context

- `backend/internal/preview — Strings(), Version` — titles, alt and the image URL's version.
- `backend/internal/quiz/httpapi/preview.go — previewImage(), allowPreview()` — the bucket and lookup to reuse.
- `reverse-proxy/Caddyfile — handle /api/*, handle` — where the crawler block goes.
- `scripts/smoke.sh — share, spa steps` — `SHARE_ID` and the request helper.
- `frontend/index.html` — the generic metas the 404 page repeats.

### What to build

- `backend/internal/preview/page.go — Page(card, locale, shareURL, imageURL) ([]byte, error)` and `GenericPage() []byte`, with `html/template`.
  The fields are the PRD's preview page list.
- `backend/internal/quiz/httpapi/preview.go — previewPage()`: `GET /api/shares/{id}/preview`.
  - Takes the preview bucket and picks the locale from `Accept-Language` with `golang.org/x/text/language`: English when its first supported tag is English, else German.
  - Builds absolute URLs from `https://` and `r.Host`.
  - 200 `text/html; charset=utf-8` with `no-cache`; the generic page with 404 when `Share` fails.
- `backend/internal/quiz/httpapi/handler.go — Register()`: the page route.
- `reverse-proxy/Caddyfile`:
  - a named matcher `@preview`: `path_regexp share ^/s/([0-9a-f-]{36})$` plus `header_regexp User-Agent` over the PRD's crawler list, case-insensitive;
  - `handle @preview { rewrite * /api/shares/{re.share.1}/preview; reverse_proxy backend:8080 }`, placed before `handle /api/*`;
  - `header /s/* Vary User-Agent`.
- `backend/internal/contract/quiz_integration_test.go`:
  - `TestSharePreviewPage` with subtests `de`, `en`, `not_found`; `not_found` covers "nope", a playing run and a hidden run.
  - `TestPreviewRateLimit` alternates the image and the page route, as `TestReadRateLimit` alternates its routes.
- `scripts/smoke.sh`: a `preview` step after `spa`; the header comment's check list names it.
  It fetches `/s/$SHARE_ID` as `WhatsApp/2.24.1 A` and expects `og:title` with `smoke` and `og:image` with `/api/shares/$SHARE_ID/preview.png`.
  It fetches that image and expects `image/png` under 300000 bytes.

### Acceptance criteria

- [ ] The page names sharer, score and target in German with absolute `og:url` and `og:image`: `flock /tmp/wtf-gate.lock make POSTGRES_DB=wtf_sharing be-integration TEST_ARGS='-count=1 -v -run=TestSharePreviewPage/de' | grep -q -- '--- PASS: TestSharePreviewPage/de'`
- [ ] `Accept-Language: en-GB` gets the English title and `l=en`: `flock /tmp/wtf-gate.lock make POSTGRES_DB=wtf_sharing be-integration TEST_ARGS='-count=1 -v -run=TestSharePreviewPage/en' | grep -q -- '--- PASS: TestSharePreviewPage/en'`
- [ ] An unparsable, playing or hidden share gets 404 and the generic page with `og.png`: `flock /tmp/wtf-gate.lock make POSTGRES_DB=wtf_sharing be-integration TEST_ARGS='-count=1 -v -run=TestSharePreviewPage/not_found' | grep -q -- '--- PASS: TestSharePreviewPage/not_found'`
- [ ] The page route draws from the preview bucket: `flock /tmp/wtf-gate.lock make POSTGRES_DB=wtf_sharing be-integration TEST_ARGS='-count=1 -v -run=TestPreviewRateLimit' | grep -q -- '--- PASS: TestPreviewRateLimit'`
- [ ] The smoke script checks the crawler path: `grep -q 'ok preview' scripts/smoke.sh`
- [ ] Through the edge, a crawler gets the personal preview and its image, and curl gets the SPA root: `flock /tmp/wtf-gate.lock make e2e`
- [ ] The gate passes: `flock /tmp/wtf-gate.lock make POSTGRES_DB=wtf_sharing check`

## Phase 4: Docs

**Depends on**: 1, 2, 3

### Context

- `docs/prds/prd-story-share-image.md` — replaced by the sharing PRD.
- `docs/prds/prd-ui-refinement.md — Sharing` — the sheet description.
- `docs/prds/prd-rebuild.md — Sharing, API table` — "no personal link preview" and the routes.
- `docs/UBIQUITOUS_LANGUAGE.md — Story image` — the glossary.
- `docs/decisions.md` — D18 and the next number, D25.
- `docs/README.md` — the PRD index.
- `docs/game-rules.md — Sharing` — what a share link shows.
- `AGENTS.md — Language, Backend` — where strings and pure modules live.
- `NOTICE — Fonts` — Archivo's entry.

### What to build

- Delete `docs/prds/prd-story-share-image.md` and every link to it.
- `docs/prds/prd-ui-refinement.md — Sharing`: one line pointing to `prd-sharing.md`.
- `docs/prds/prd-rebuild.md`:
  - the sharing bullets state the personal link preview and point to `prd-sharing.md`;
  - the API table gains both preview routes;
  - the rate-limit line names the preview bucket.
- `docs/UBIQUITOUS_LANGUAGE.md`:
  - "Story image": the link with its floor, sent with the share text where the browser allows;
  - new "Link preview": the 1200×630 image and metas a chat shows for a share link, never a question; avoid "OG card", "thumbnail".
- `docs/decisions.md`: D25 — crawlers on a share link get a backend preview page and a Go-rendered image; everyone else gets the SPA shell.
  Why: the backend holds no shell, and edge templating fails hard for humans.
- `docs/README.md`: the sharing PRD row replaces the story PRD row.
- `docs/game-rules.md — Sharing`: a shared link previews the sharer's name, score and target in chats.
- `AGENTS.md`:
  - Language: the link preview's strings live in `internal/preview`;
  - Backend: `internal/preview` is pure and imported only by the quiz HTTP adapter.
- `NOTICE — Archivo`: the backend embeds the static Bold and ExtraBold TTFs, full text in `backend/internal/preview/fonts/OFL.txt`.

### Acceptance criteria

- [ ] The story PRD is gone: `test ! -e docs/prds/prd-story-share-image.md`
- [ ] Nothing links to it: `! grep -rn "prd-story-share-image" docs AGENTS.md frontend/src backend scripts`
- [ ] The index lists the sharing PRD: `grep -q "prds/prd-sharing.md" docs/README.md`
- [ ] The UI PRD's sharing section points here: `grep -q "prd-sharing.md" docs/prds/prd-ui-refinement.md`
- [ ] The rebuild PRD no longer denies a personal preview: `! grep -q "no personal link preview" docs/prds/prd-rebuild.md`
- [ ] The rebuild PRD lists the image route: `grep -q "preview.png" docs/prds/prd-rebuild.md`
- [ ] The decision is recorded: `grep -q "^- D25:" docs/decisions.md`
- [ ] The glossary defines Link preview: `grep -q "^| Link preview |" docs/UBIQUITOUS_LANGUAGE.md`
- [ ] AGENTS.md names the preview module: `grep -q "internal/preview" AGENTS.md`
- [ ] NOTICE credits the embedded font: `grep -q "internal/preview/fonts/OFL.txt" NOTICE`
- [ ] The gate passes: `flock /tmp/wtf-gate.lock make POSTGRES_DB=wtf_sharing check`
