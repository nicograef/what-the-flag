# Plan: Story share image

> Source PRD: docs/prds/prd-story-share-image.md
>
> Lands after `docs/plans/plan-simple-sharing.md` and is written against the code as it is then: no quiz leaderboard, no challenge page, no run strip, no `lastQuizId`.
> A finished run's result carries `shareId`, the share text is name, score, daring line and `/s/<shareId>`, and the share page feature `frontend/src/features/share/` owns `challengedBy`, `inARow`, `target` and `dareTarget()`.

## Goal

The share sheet shows a 1080×1920 story image of the run, drawn by the browser on a canvas.
The image shows the wordmark, the dare with the player's name, the score medallion, the target and the share link, and nothing else.
A save link works in every browser; a story share button joins it where the browser can share files.

## Architectural decisions

- **No backend, route, schema, migration, wire or dependency change.** No golden, zod schema or `api-contract.test.ts` change. No `make e2e` change: the edge and `scripts/smoke.sh` stay.
- **CSP**: D12 stays. The thumbnail is the painter's own `<canvas>`, so no `blob:` or `data:` URL reaches an `img`. The save link's `href` is an object URL, which no directive governs.
- **Module** `frontend/src/features/play/story-image.ts`:
  - `StoryRun = { name: string; score: number; link: string }`; `link` is the share link without its scheme, `<host>/s/<shareId>`.
  - `storyLayout(score: number, lines: { dare: 1 | 2; target: 1 | 2 }): StoryLayout` is pure: boxes in px on the 1080×1920 canvas, plus the target's n.
  - `paintStory(run: StoryRun, strings: StoryStrings): Promise<StoryImage | null>` loads the font, measures and breaks the text, calls `storyLayout()`, paints and encodes.
  - `StoryStrings = { brand: string; dare: (name: string) => string; inARow: string; target: (n: number) => string }`, already localised.
  - `StoryImage = { canvas: HTMLCanvasElement; file: File }`; `file` is `image/png` named `what-the-flag-<score>.png`.
  - Any missing browser capability returns null without a log, so jsdom and old browsers show no story row.
- **Story link**: `RunResult()` passes `link: shareUrl(result.shareId).replace(/^https?:\/\//, "")`. `frontend/src/features/play/share-text.ts — shareUrl()` stays the one place that forms the share URL.
- **Brand mark**: `frontend/src/lib/brand-mark.ts — brandMark` holds the navbar's two SVG paths; `Navbar()` and `paintStory()` both read it.
- **Share sheet**: `ShareSheet()` gains `story: StoryRun` and renders `StoryRow` below the copy status line. `RunResult()` passes it for every share action.
- **Copy**: `storyShare`, `storySave` and `storyAlt(name, n)` in `frontend/src/features/play/messages.ts`, with the PRD's de and en texts.
  The image text reuses `brand` from `frontend/src/app/messages.ts` and `challengedBy`, `inARow`, `target` from `frontend/src/features/share/messages.ts`, the path plan-simple-sharing's header fixes.
- **Cut from the PRD**: the link never breaks into two lines. It shrinks until it fits 960 px; the PRD's Layout and Testing Decisions change with it.

## Inventory

- `frontend/src/features/play/share-sheet.tsx — ShareSheet()` — the sheet the story row joins below its text actions.
- `frontend/src/components/ui/sheet.tsx — Sheet()` — mounts its children only while open, so the row's mount and unmount are the sheet's open and close.
- `frontend/src/features/play/run-result.tsx — RunResult()` — holds `run.name`, `result.score` and `result.shareId`, and passes `shareId` to `buildShareText()`.
- `frontend/src/features/play/share-text.ts — shareUrl()` — forms the share URL; the story link strips its scheme.
- `frontend/src/features/play/api.ts — RunResultData` — `score` and `shareId`.
- `frontend/src/features/play/messages.ts — messages` — gains the three story keys.
- `frontend/src/features/share/messages.ts — messages` — `challengedBy`, `inARow`, `target`, shared by the share page and the image.
- `frontend/src/features/share/share-page.tsx — dareTarget()` — the capped target n, shared by the share page and the image.
- `frontend/src/app/navbar.tsx — Navbar()`; `frontend/src/app/messages.ts — messages` (`brand`) — the wordmark.
- `frontend/src/components/ui/button.tsx — Button()`, `buttonClass()` — the share button and the save link's look.
- `frontend/src/index.css — :root` and the `Baloo 2 Variable` faces — the colour tokens of D15 and the font of D16.
- `frontend/src/features/play/play.test.tsx` — the sheet tests; jsdom has no `document.fonts`, so they pass unchanged and silent.
- `reverse-proxy/Caddyfile` — the CSP of D12, read only.

## Open questions / Risks

- Safari's user activation: the sheet paints on open, so `navigator.share()` runs synchronously in the tap. That Safari needs this is an inference.
- The file goes without text or URL, as some targets drop the image when text comes along. This is an inference.
- The 55-character production link fits at about 31 px. This is an estimate; below 24 px it would read poorly, and the device check catches that.
- The device check runs before release, by the owner, not as a criterion:
  - iOS Safari and Android Chrome reach an Instagram story and a WhatsApp status;
  - desktop Firefox, Chrome and Safari download the PNG;
  - at 390×844 the story actions show without scrolling;
  - Baloo 2 renders; a 20-rune name, a Cyrillic name, the link and a score of 197 fit;
  - the owner approves the look.

## Phase 1: Story image in the share sheet

**Depends on**: none

### Context

- `frontend/src/features/play/share-sheet.tsx — ShareSheet()`; `frontend/src/components/ui/sheet.tsx — Sheet()`.
- `frontend/src/features/play/run-result.tsx — RunResult()`; `frontend/src/features/play/share-text.ts — shareUrl()`; `frontend/src/features/play/api.ts — RunResultData`.
- `frontend/src/features/play/messages.ts — messages`; `frontend/src/features/share/messages.ts — messages`; `frontend/src/features/share/share-page.tsx — dareTarget()`; `frontend/src/app/messages.ts — messages`.
- `frontend/src/app/navbar.tsx — Navbar()`; `frontend/src/components/ui/button.tsx — Button()`, `buttonClass()`; `frontend/src/index.css — :root`.
- `frontend/src/features/play/play.test.tsx` — must stay unchanged and green.
- `frontend/src/main.tsx` — renders under `StrictMode`, so effects mount twice in development.
- `docs/prds/prd-story-share-image.md` (Layout, Testing Decisions), `docs/redesign/README.md`, `docs/redesign/screens.md` (08), `docs/redesign/copy.md` (Share, Follow-ups), `docs/UBIQUITOUS_LANGUAGE.md`, `docs/prds/prd-redesign.md` (Sharing, Out of Scope), `docs/prds/prd-rebuild.md` (Sharing).

### What to build

- `frontend/src/lib/brand-mark.ts — brandMark`: `{ pole: "M5 3h2v27H5z", pennant: "M8 4h19l-4 6 4 6H8z" }` in a 32-unit box. `Navbar()` draws its two `<path>`s from it.
- `frontend/src/features/play/story-image.ts — storyLayout()`:
  - `Box = { x: number; y: number; w: number; h: number }`.
  - `StoryLayout = { wordmark: Box; dare: Box[]; medallion: Box; score: Box; inARow: Box; target: { n: number; lines: Box[] }; link: Box }`.
  - `target.n` is `dareTarget(score)`, as on the share page.
  - A text line's box is its start size × 1.2 high, rounded: wordmark 77, dare line 77, target line 67, link 38. A shrunk line keeps its box.
  - Text boxes span x 60 to 1020. The medallion box is 556 px square at x 262.
  - Inside the medallion, the score box (198 px, 233 × 0.85) and the `inARow` box (58 px) stack centred on the disc's centre.
  - The stack is wordmark, dare lines, medallion, target lines, link, 40 px apart. Its top is 250 + floor((1420 − height) / 2), so it centres in the band y 250 to 1670.
- `frontend/src/features/play/story-image.ts — paintStory()`:
  - Guards in order, each returning null: `document.fonts` missing; `document.fonts.load()` at weight 700 or 800 rejects or yields no face; `getContext("2d")` null; `toBlob()` yields null.
    Both loads pass every string of the image as sample text, so the latin-ext subset loads when a name needs it.
  - The font is `getComputedStyle(document.body).fontFamily`, so a rune outside Baloo's subsets falls back as on the page.
    Colours are `getComputedStyle(document.documentElement).getPropertyValue("--<token>")`.
  - Text fitting, measured with `measureText()`:
    - the dare at 64 px, weight 800: one line if it fits 960 px, else split at the space that makes the wider line narrowest; then both lines shrink in 1 px steps to fit 960 px, down to 40 px;
    - the target at 56 px, weight 700: one line, else the same two-line split, without shrinking;
    - the link at 32 px, weight 700, one line, shrinking in 1 px steps until it fits 960 px.
  - The name inside the localised dare:
    - `const [before, after] = strings.dare("\u0000").split("\u0000")`; the dare is `before + name + after`.
    - The name spans characters `before.length` to `before.length + name.length` of the dare.
    - Each line keeps its start offset in the dare, so a line's colour runs are its characters inside and outside that range, even when the split falls inside the name.
  - Painting, top to bottom, on `background`:
    - the wordmark: `brandMark` at 64 px (scale 2), pole `foreground-muted`, pennant `accent`, 20 px gap, then `brand` at 64 px, weight 800, `foreground-muted`; the pair centred on its measured width;
    - the dare in `foreground`, the name's characters in `accent`; a line draws as runs of one colour, centred on its total width;
    - the medallion: discs of radius 278 `border`, 272 `surface` and 240 `accent`;
    - the score at 233 px, weight 800, and `inARow` at 48 px, weight 700, both `accent-ink`; canvas has no tabular digits, and one centred number needs none;
    - the target lines in `foreground-soft`, the link in `accent`.
  - Text draws with `textBaseline` `middle` at each box's centre.
- `frontend/src/features/play/story-image.test.ts`, one `it.each` table named `story layout …`. Each case checks:
  - `dare` and `target.lines` hold one box per requested line, and `target.n` is the expected literal;
  - the stacked sequence (wordmark, dare lines, medallion, target lines, link) has each box below the previous one and within y 250 to 1670 and x 0 to 1080;
  - `score` and `inARow` lie inside `medallion`, with `inARow` below `score`.
  - The cases:
    - `story layout of a 7 with one-line dare and two-line target`: score 7, n 8;
    - `story layout fits two dare and two target lines`: score 22, n 23;
    - `story layout of a completed 197 dares 197`: score 197, two dare lines, n 197.
- `frontend/src/features/play/messages.ts`: `storyShare`, `storySave` and `storyAlt(name, n)` in both locales, texts from the PRD's Copy table.
- `frontend/src/features/play/story-row.tsx — StoryRow({ run }: { run: StoryRun })`:
  - A paint effect calls `paintStory()` with the UI locale's strings and ignores a result that arrives after its cleanup.
  - A null image sets no state, so jsdom renders nothing and logs no act warning.
  - A non-null image: the effect creates `URL.createObjectURL(image.file)` and stores `{ image, url }` in state. The same effect's cleanup revokes that URL.
  - Until the state holds an image it renders nothing.
  - Then it renders a 72×128 thumbnail beside a column of story actions:
    - the thumbnail is a container with `role="img"` and `aria-label` from `storyAlt(run.name, run.score)`; a callback ref appends `image.canvas`, sized by `[&>canvas]:size-full`;
    - `storyShare` is a secondary `Button` with the `Share2` icon. It shows where `typeof navigator.canShare === "function" && navigator.canShare({ files: [file] })`, as `ShareSheet()` tests `typeof navigator.share`. It calls `navigator.share({ files: [file] })` without an await before it and swallows a rejection;
    - `storySave` is an `<a download={file.name}>` with `buttonClass("secondary")` on the stored `url`.
- `frontend/src/features/play/share-sheet.tsx — ShareSheet()`: takes `story: StoryRun` and renders `<StoryRow run={story} />` after the copy status line.
- `frontend/src/features/play/run-result.tsx — RunResult()`: passes `story` with `name` from `run.name`, `score`, and `link: shareUrl(result.shareId).replace(/^https?:\/\//, "")`.
- Docs, each describing the current state:
  - `docs/prds/prd-story-share-image.md`:
    - Layout says the link shrinks until it fits 960 px, with no line break and no floor; "down to 24 px" goes.
    - The score drops "tabular digits".
    - The vertical budget reads 77 + 154 + 556 + 134 + 38 + 4 × 40 = 1119 px ≤ 1420 px.
    - Testing Decisions drops "two link lines", and its first case reads "a score of 7 with a one-line dare and a two-line target".
  - `docs/redesign/README.md`: the Follow-up PRDs cell drops this PRD; a cell left empty takes row 6 with it.
  - `docs/redesign/screens.md` 08: a new last numbered note describes the story row. It names the 72×128 thumbnail, the save link and the story share where the browser shares files, and says the image does not show the row. The closing PRD sentence goes.
  - `docs/redesign/copy.md`: the three keys move from Follow-ups to Share. The note that the image reads `challengedBy`, `inARow` and `target` from the share page's keys moves with them; a Follow-ups section left empty goes with its heading.
  - `docs/UBIQUITOUS_LANGUAGE.md`: "Story image" moves into the main table without the PRD column; a follow-up table left empty takes its section with it. It reads "A 1080×1920 PNG of a finished run that the browser draws for stories: the player's name, the score, the dare and the share link, never a question."
  - `docs/prds/prd-redesign.md`: Sharing names the story row below the two actions; Out of Scope drops the story image bullet.
  - `docs/prds/prd-rebuild.md`: Sharing names the story image for Instagram and WhatsApp stories.

Demo: `make db`, `make be`, `make fe`; end a run with a miss and open the share sheet. The thumbnail shows, and the save link downloads `what-the-flag-<score>.png`. On a phone, "Als Story teilen" opens the system share sheet with the PNG.

### Acceptance criteria

- [ ] `cd frontend && pnpm exec vitest run src/features/play/story-image.test.ts --reporter=verbose | grep -c '✓.*story layout' | grep -qx 3`
- [ ] `grep -q 'brandMark' frontend/src/app/navbar.tsx && grep -q 'brandMark' frontend/src/features/play/story-image.ts && ! grep -q 'M5 3h2v27H5z' frontend/src/app/navbar.tsx`
- [ ] `grep -q 'storyShare: "Als Story teilen"' frontend/src/features/play/messages.ts && grep -q 'storySave: "Story-Bild speichern"' frontend/src/features/play/messages.ts && grep -qF 'Story-Bild: ${name} mit ${n} in Folge' frontend/src/features/play/messages.ts && grep -q 'storyAlt' frontend/src/features/play/story-row.tsx && grep -q 'dareTarget(' frontend/src/features/play/story-image.ts`
- [ ] `grep -q '<StoryRow' frontend/src/features/play/share-sheet.tsx && grep -q 'story={' frontend/src/features/play/run-result.tsx && grep -q 'shareUrl(' frontend/src/features/play/run-result.tsx && ! grep -q 'location.host' frontend/src/features/play/run-result.tsx && grep -q 'download=' frontend/src/features/play/story-row.tsx && grep -q 'URL.revokeObjectURL' frontend/src/features/play/story-row.tsx && grep -q 'navigator.canShare' frontend/src/features/play/story-row.tsx && grep -q 'files: \[' frontend/src/features/play/story-row.tsx`
- [ ] `! grep -q -e 'breaks after' -e 'tabular digits' -e 'two link lines' -e 'down to 24 px' docs/prds/prd-story-share-image.md && grep -q '1119 px' docs/prds/prd-story-share-image.md && grep -q 'two-line target' docs/prds/prd-story-share-image.md`
- [ ] `! grep -q 'prd-story-share-image' docs/redesign/README.md && ! grep -q 'Story share image' docs/redesign/copy.md && awk '/^## Share$/{f=1;next} /^## /{f=0} f && /^\| (storyShare|storySave|storyAlt) \|/{n++} END{exit n!=3}' docs/redesign/copy.md && ! grep -q 'adds a story image row' docs/redesign/screens.md && awk '/^## 08/{f=1;next} /^## /{f=0} f && /^[0-9]+\. .*[Ss]tory/{n++} END{exit n!=1}' docs/redesign/screens.md`
- [ ] `awk '/^## Terms of follow-up/{f=1} /^\| Story image \|/{if (f) bad=1; else n++} END{exit bad || n!=1}' docs/UBIQUITOUS_LANGUAGE.md && grep -q "^| Story image |.*player's name" docs/UBIQUITOUS_LANGUAGE.md`
- [ ] `! grep -q 'a story image in the share sheet' docs/prds/prd-redesign.md && awk '/^### Sharing/{f=1;next} /^#/{f=0} f && /story row/{n++} END{exit !n}' docs/prds/prd-redesign.md && awk '/^### Sharing/{f=1;next} /^#/{f=0} f && /story image/{n++} END{exit !n}' docs/prds/prd-rebuild.md`
- [ ] `make fe-check && ! (cd frontend && pnpm exec vitest run src/features/play/play.test.tsx 2>&1 | grep -q -e 'Not implemented' -e 'not wrapped in act')`
