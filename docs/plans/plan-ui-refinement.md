# Plan: UI refinement

> Source PRD: [prd-ui-refinement.md](../prds/prd-ui-refinement.md), handoff in `docs/ui-refinement/` (committed in `94cbe63`)

## Goal

The app gets the refined look of the PRD on every screen, in a dark and a light theme by device setting.
A player reads the answer kind from one glyph and one word above the options.
A result shows score, record and rank, a learning card with the pick's flag, and two actions.
The data credits move to `/credits`.
At the end the old look, its strings and every design handoff are gone; the PRD stands alone as the current-state UI spec.

Owner rulings:
- Runs are endless. No `completed` end reason exists.
- After implementation `docs/ui-refinement/`, `docs/redesign/` and `docs/prds/prd-redesign.md` are deleted with every reference.
  `prd-ui-refinement.md` stays as the one UI PRD and absorbs the still-true rules of `prd-redesign.md`. Tokens and type live in `index.css`.
- The Noto "WTF Scripts" faces stay behind Archivo.
- A currency in an ask is always the bare unit name: "KEIN Dollar-Land?", never "Ostkaribischer Dollar".
- No level and no rank names anywhere in the UI.
- The installed iOS app keeps legible status text in the light theme.

## Architectural decisions

### Run shape

- Base: `main` with the fonts lane (plan-all-languages phase 1) landed. It brings:
  - `frontend/src/fonts.css` with "WTF Scripts", every face at weight 700, Devanagari from `@fontsource/noto-sans-devanagari`;
  - `frontend/src/noto-cjk.css`, imported dynamically by `did-you-know-card.tsx` for ja, zh and ko sets only;
  - `:root` and `:lang(ja|zh|ko)` set `--font-cjk`; `--font-sans` reads `var(--font-cjk)` right after "WTF Scripts";
  - `fonts.test.ts`, which reads the CSS with `node:fs` and asserts all script faces share one weight;
  - the `noto-` precache exclusion in `vite.config.ts`.
- One branch `plan/ui-refinement`, landed once after phase 7. No release is pinned mid-run.
- Dependencies: 1 → {2, 5}; 3 after 2; 4 after 3 and 5; 6 after 4; 7 last.
  Phase 5 can run beside phase 2 or phase 3. At most two phases run at once.
- Every phase leaves `make check` green. Gates run as `flock /tmp/wtf-gate.lock make check`.
- Expand, migrate, contract:
  - Phase 1 adds the new tokens and keeps removed token names alive as aliases.
  - Phases 2 to 6 migrate their screens.
  - Phase 7 removes aliases, dead keyframes, leftover strings and docs.
- A phase deletes the components it replaces and the message keys its change leaves unused. Phase 7 sweeps what is left.

### File ownership

| File | Owner phases | How a parallel pair stays disjoint |
| --- | --- | --- |
| `frontend/src/index.css` | 1, 7 | Phase 1 adds every token, keyframe and CSS hook later phases need |
| `frontend/package.json`, `frontend/pnpm-lock.yaml` | 1 | Only phase 1 changes dependencies |
| `frontend/src/components/ui/*` | 1 | Later phases only import |
| `frontend/src/dev/screens.tsx`, `frontend/scripts/*` | 1, 3 | Phase 3 adapts the fake countries; phase 5 never edits the harness |
| `frontend/src/features/play/messages.ts` | 2, 3, 4, 6, 7 | Phase 5 reads it only (`play`, `playError`) |
| `frontend/src/features/play/fake-run.ts` | 3 | Phase 5 imports it read-only |
| `frontend/src/features/play/play.test.tsx` | 2, 3, 6 | Sequential |
| `frontend/src/app/router.tsx`, `app/messages.ts`, `app/layout.tsx`, `app/credits-page.tsx` | 5, 7 | Phases 2 and 3 never touch `app/` |
| `frontend/src/app/footer.tsx`, `app/navbar.tsx`, `app/not-found-page.tsx` | 5 (footer link), 4 (look) | Sequential: 4 depends on 5 |
| `frontend/src/features/play/home-page.test.tsx` | 5 (credits test), 4 | Phases 2 and 3 never edit it |
| `frontend/src/features/share/share-page.test.tsx` | 1 (class name), 4 | Sequential |
| `frontend/src/features/leaderboard/*` | 5 | Only phase 5 |
| `backend/internal/quiz/httpapi/present.go`, `backend/internal/contract/*` | 3 | Only phase 3 |
| `docs/**` | 7 | Plan-all-languages phase 3 edits D16 and D24 in parallel; phase 7 rebases first |

### Theme and tokens

- `index.css` declares the dark tokens on `:root` and the light ones under `@media (prefers-color-scheme: light)`, per `assets/tokens.css`.
  That includes `flag-hairline`, the NOT tokens and the record tokens.
- `.theme-dark` re-declares the dark values. The record result's cards use it, so they stay dark on gold in both themes.
- `--color-accent` means gold in both themes from phase 1 on.
  Phase 1 rewrites every `text-accent` to `text-emphasis` and every `bg-accent text-accent-ink` pair to `bg-action text-action-ink`.
  Otherwise unmigrated screens would show gold text on the light ground.
  The navbar pennant keeps `fill-accent`: the handoff draws it gold in light too.
- Aliases until phase 7, as custom properties so the story painter keeps working:

  | Removed | Alias |
  | --- | --- |
  | `surface-2`, `info-surface-2` | `option` |
  | `border` | `rule` |
  | `border-strong` | `outline` |
  | `foreground-soft` | `foreground` |
  | `accent-edge`, `success-edge`, `danger-edge` | `action`, `success`, `danger` |
  | `warning`, `info` | `emphasis` |
  | `negation`, `negation-ink` | `not-background`, `not-foreground` |
  | `info-surface` | `surface` |
  | `medal-1..3`, `medal-1..3-ink` | `action`, `action-ink` |
  | `--radius-chip`, `-option`, `-card`, `-sheet` | `4px` |

- NOT and record grounds are a fixed, full-viewport layer under the screen. Neither phase needs `app/layout.tsx`.
- `index.html`: `color-scheme` `dark light`; two `theme-color` metas with `media`, `#0E1020` dark and `#F3F4F2` light.
- The manifest's `theme_color` and `background_color` are `#0E1020`.
  `manifest.test.ts` compares them with the meta whose `media` names `dark`, not the first `theme-color` meta.

### Status band

- `index.html` keeps `apple-mobile-web-app-status-bar-style` `black-translucent`, its value today.
  The installed iOS app then draws white status text over the page.
- `index.css` declares `--status-band: #0e1020` once, on `:root`. No theme block and no `.theme-dark` overrides it.
- `body::before` is the band: `position: fixed`, `inset: 0 0 auto`, `height: env(safe-area-inset-top)`, `background: var(--status-band)`, `z-index` above all content.
  It paints the top safe area dark in both themes on every screen, the NOT and record screens included.
- A browser tab and a device without an inset get a zero-height band, so nothing changes there.
- Content already starts below the inset: the navbar has `pt-[env(safe-area-inset-top)]`, the play `main` `pt-[max(1rem,env(safe-area-inset-top))]`.
  The play timer bar sits at the top of the play `main`'s padding box, so it starts below the band.
  The record and NOT ground layers start at `top: 0` under the band; the band covers their top inset.

### Type

- `@fontsource-variable/archivo` 5.3.0 ships `wdth` files for `latin`, `latin-ext` and `vietnamese`, `font-stretch: 62% 125%`, OFL-1.1. Verified on jsDelivr.
- `index.css` declares the three Archivo faces inline, as Baloo 2 is today.
- `--font-sans`: `"Archivo Variable", "WTF Scripts", var(--font-cjk), "Archivo Fallback", system-ui, sans-serif`.
  Script faces sit before the fallback, because the fallback face has no `unicode-range` and would win every script.
- "Archivo Fallback" is a `local()` face with `size-adjust` and the overrides computed from Archivo's metrics at width 100, like today's Baloo fallback.
- Baloo 2 leaves in phase 1: package, faces, fallback face. NOTICE's Fonts entry names Archivo and Noto.
- Width is set with Tailwind `font-stretch-[70%]` style utilities per the type table.
- The phrase word asks for weight 900, per the type table. Archivo serves 900 for Latin words.
  Every "WTF Scripts" face is declared at 700, and CSS font matching serves the nearest weight, so non-Latin words keep Noto.
  The `result-phrases` screenshot uses a Cyrillic set and proves this. If its word renders in a system face, phase 3 declares the script faces `font-weight: 400 900` and adapts `fonts.test.ts`.
- The did-you-know card keeps the dynamic `noto-cjk.css` import and `lang` and `dir` on each word.

### Glyphs and icons

- `frontend/src/components/ui/glyphs.tsx` holds the eight kind glyphs, the podium and the too-fast mark as inline SVG from `assets/glyphs/`.
  `Glyph({ kind, label? })`: with a label it is `role="img"` with that name, else `aria-hidden`.
- Trophy, share, check, cross, chevron, external and clock come from `lucide-react`, the icon library today.
  The PRD allows it; the handoff SVGs of those seven are not ported.
- `Kind` is `"flag" | "name" | "capital" | "region" | "currency" | "language" | "regional_language" | "calling_code" | "neighbour"`.
  `regional_language` draws the language glyph.

### Kinds table and the ask

- `frontend/src/features/play/kinds.ts — typeKinds`: `Record<QuestionType, { prompt: Kind; answer: Kind; not: boolean }>`. The compiler requires all 29 rows.
- Verified against `backend/internal/quiz/question.go — Types`: the 29 types use 8 answer kinds; every type has an ask.
  `regional_language` is a prompt kind only.
- The ask word comes from `messages.ask[answer]`. A NOT type takes `messages.notAsk[type]`: `{ pill, rest(prompt) }`.
- `currency_not_name` and `region_not_name` fill `{prompt}` with `question.prompt.text[locale]`, the label the prompt shows.
  The catalogue labels a currency by its unit only (`data/currency-units.json`, `country.CurrencyLabel`). The prompt text is already "Dollar".
- The ask is the play page's `h1`, with `aria-label` the type's `questions` sentence. It takes focus on each question.
  The `sr-only` run-name `h1` goes.
- Prompt glyph labels: `messages.kinds[kind]`. copy.md has no regional-language label; `kinds.regional_language` is "Sprache", "Language".
- Code says "kind" and "ask", never "mode": the glossary avoids "mode".

### Play

- Header: score 48 px; trophy and `me.best` when `best` is not null. The trophy's accessible name is `record`.
- The score renders `streak(n)` as `sr-only` text and the number `aria-hidden`. Tests keep finding "1 richtig".
- A beaten record: the score turns `accent` (on an `action` chip in light). The status region announces `toastRecord` once.
  `passedTarget` moves into `play-page.tsx`; `gap.ts` goes. The 1100 ms toast reveal and the in-play confetti go.
- The score pop runs under `motion-safe` only.
- Timer: a 10 px bar on the top edge of the play `main`, `timer-fill` on `timer-track` (NOT: `not-ink` track).
  It keeps `role=progressbar` and `aria-valuetext` with the seconds. The visible number and the colour tones go.
  While paused it holds its width and keeps its colour; on a timeout it is empty.
- Banners: offline and resume sit under the header, above the prompt, as shipped. `RunError`'s inline box becomes a danger `Banner`.
- The slow-network line renders under the options only when it has text. The hold hint goes.
- Short viewports (≤ 640 px): the flag prompt shrinks to the free space, as shipped. The options block keeps 280 px.
- Option states per the design system: arming 30 %; holding `accent` fill at 32 % with a 3 px inset `accent` line; sending; dimmed 35 %.
  Flag-tile marks sit top right on a `foreground` disc.

### Result

- `RunResult()` picks its layout inline: `record` when `best.isNew`, else `plain`. A score of 0 drops the share action.
  `result-head.ts` goes without a successor module; the play tests pin the selection.
- The `h1` is the score with accessible name `scoreSpoken(n)`. On a record it is prefixed by the visible `headRecord`.
- Plain stat pair: `record` = `best.score`, `rank` = `globalRank`, linked to `/leaderboard`.
  Record stat pair: `before` = `best.previous` (left out when null), `rank` = `globalRank`.
- Confetti plays once on the record layout, none under reduced motion, as shipped.

### Learning card

| Answer kind | Answer rows | Target line |
| --- | --- | --- |
| `flag` | Option flags, 64 × 48, captioned with `fact.name` and `chosenCountry` | No |
| `name` | `fact.flag` + option text; pick: `fact.chosenFlag` + option text | No |
| `neighbour` | Option text only | Yes |
| `capital`, `region`, `currency`, `language`, `calling_code` | Option text; pick adds `chosenCountry` small and muted when not null | Yes |

- Neighbour rows show no flag: the correct option is a neighbour, not the target, so no flag key exists for it.
  Adding a second field breaks the PRD's one-field API scope.
- `chosenFlag` = `ChosenCountry(...).FlagKey`, null where `chosenCountry` is null.
- A timeout and a too-fast answer show the correct row only.
- Facts: two columns, a glyph named by `messages.kinds` per fact. A fact without a value is left out.
- Emphasis: the answer kind; for a `name` or `flag` answer, the prompt kind. A kind with no fact row (`name`, `flag`) emphasises nothing.
  `regional_language_name` shows one emphasised row: language glyph and `spokenIn`.
- The emphasised value renders in `<strong>`, which tests query.
- `neighbourNames()` moves from `learning-sentence.ts` into `learning-card.tsx`. Neighbours span both columns.
- Flags are 4:3 with square corners and a 1 px `flag-hairline` outline: answer rows 64 × 48, target line 44 × 33.

### Did-you-know card

- `surface` like the learning card. Fact: `dykTitle`, sentence, source link with `ArrowUpRight` and a 44 px target, no underline.
- Phrases: heading with the language glyph and `card.language[locale]`, accessible name `phrasesLabel`.
  One row per word: word with the set's `lang` and `dir`, transliteration `aria-hidden`, meaning on the right.
- The `country` prop goes with `phrasesTitle` and `phrasesLanguage`.

### Home, share page, layout

- Header per the PRD's route table. Not found (`*`) gets the `/credits` header and no footer; the PRD leaves it undefined.
  `Navbar()` already hides the leaderboard link only on `/leaderboard`, so the routes need no new header logic.
- Footer only on `/` and `/s/:shareId`: "Nico Gräf" → `https://nicograef.de`, then `creditsLink` → `/credits`.
- Home: unknown visitor (`lastName` null) sees headline, `rules`, field, hold button.
  Known player sees headline, stat pair (when `best` is not null, else `rules`), field with `lastName`, plain button.
- The flag grid draws eleven CSS-striped flags and a `?` tile, `aria-hidden`.
  This costs no requests and does not couple to content-hashed `/flags/` file names.
- The install row stays for a known player only, as shipped, between the button and the footer.
- Share page: home layout; `challengedBy` heading with the name in `emphasis`; stat pair `sharedScore` and `yourTarget`; `rules`; hold `accept`.

### Leaderboard and credits

- Stat pair `yourRecord` = `worldBest`, `yourRank` = `worldRank`, no link. None while `worldRank` is null.
- Rows 46 px; ranks 1 to 3 on an `action` square marked `data-top-three` for the forced-colours rule.
- The own row keeps `aria-current` and `youSuffix` and gains a 2 px `emphasis` outline.
- The sticky action starts a run with `me.lastName` (label `play`), or links home without one.
- `/credits` is `frontend/src/app/credits-page.tsx` with strings in `app/messages.ts`, like the not-found page.
  It lists the six data sources of NOTICE; the Fonts entry stays in NOTICE only.
- The legal section is the `legalTitle` heading only. The PRD reserves it; the owner supplies its text before launch.

### Share sheet and story image

- Sheet: title, close, the message as plain text on `background`, native share, copy, story row. Preview image and `sheetBody` go.
- Without native share, copy is the primary action.
- The painter uses a fixed dark palette in `story-image.ts`, not the root's computed tokens.
  In the light theme the root tokens would be light.
  Ring `border` → `rule`, target text `foreground-soft` → `foreground-muted`.
- The painter loads "Archivo Variable" at 700 and 800 and paints at width 100. Canvas `fontStretch` takes keywords only, and width 100 keeps the measured layout.
- The PRD says the story tests' colours and font change. They pin layout only, so they stay unchanged.

### Strings

copy.md is followed, with these fixes:
- Added: `kinds.regional_language`; `record` lands in phase 2, since the play header's trophy needs it.
- Cut: `recordBeaten`. The status region announces the beaten record, and the gold score shows it.
  Score and record keep their accessible names, so a renamed trophy adds nothing.
- Removed besides copy.md's list: `secondsShort`, leaderboard `rank`, app `credits`, `phrasesLanguage`.
- `headCompleted` in copy.md's removed list does not exist in the code.
- copy.md's leaderboard `title`, `loading` and `retry` are the app's `leaderboard`, `loading` and `retry`.

### Screenshot harness (phase 1)

- `frontend/scripts/screens.html` loads `frontend/src/dev/screens.tsx`. Vite's dev server serves it at `/scripts/screens.html`; the build ignores it.
- `screens.tsx` reads `?screen=<id>` and renders the real `routes` in `Providers` with `index.css`, in German.
  Each screen builds a `FakeApi` with `fakeRun()` and its own questions, typed `Parameters<typeof fakeRun>[1]`.
  The harness's questions cover what `sampleQuestions` lacks: `capital_currency`, `capital_flag`, `currency_not_name` with "Dollar", a Cyrillic phrase set, a fact card.
  `play-timeout` sets `remainingMs: 1500`; `play-toofast` sets `tooFast: true`; `result-record` sets `best.isNew`.
- `frontend/scripts/shoot-screens.cjs <out-dir> [ids…]`:
  - starts Vite through its Node API;
  - requires Playwright through `NODE_PATH`, which only CommonJS honours;
  - per screen: 375×667 and 390×844, `emulateMedia({ colorScheme })` dark and light;
  - runs the screen's steps (click an option by label, wait for `playAgain`, click a share button);
  - writes `/tmp/wtf-ui/<out-dir>/<id>-<theme>-<w>x<h>.png` and prints the count.
- Steps key on strings every phase keeps: option labels, `playAgain`, `timedOut`, `shareRecord`.
- Screen ids: `legend` (glyphs, stat pair, buttons, field, banner), `home-first`, `home-returning`, `share`, `not-found`,
  `play-flag`, `play-capital`, `play-flags`, `play-not`, `play-reveal`, `play-timeout`, `play-toofast`,
  `result-miss`, `result-phrases`, `result-record`, `share-sheet`, `leaderboard`, `credits`.
- The script exits non-zero when a screen fails to render or a PNG is missing.
- Prettier and oxlint cover `scripts/`, so both files pass `make check`.
- Every screenshot command carries its environment inline:
  `env LD_LIBRARY_PATH=/tmp/wtf-ux/libs/usr/lib/x86_64-linux-gnu FONTCONFIG_FILE=/tmp/wtf-ux/fc/fonts.conf NODE_PATH=/tmp/wtf-ui-pw/node_modules`.

### Test commands

- `vitest -t` exits 0 when no test matches. Every filtered criterion pipes into `grep -E "Tests +[0-9]+ passed"`.
  That line exists only when at least one test passed and none failed.

### Names used in one phase only

- `animate-score-pop` (defined 1, used 2), `.theme-dark` (defined 1, used 3), `data-top-three` (defined 1, used 5), the too-fast glyph (2).

- **Focus and hold (phase 1 review).** The focus ring is `emphasis`, not `accent`: gold has 1.4:1 on the light ground. It is `not-foreground` on a NOT question and `record-ink` on the record result.
  The HoldButton's fill and line use `action-ink` at 32 %, since gold on the gold button shows nothing. Options hold and send in `emphasis`.

## Inventory

- `frontend/src/index.css` — tokens, Baloo faces, fallback face, keyframes, base layer, contrast and forced-colours rules.
- `frontend/src/fonts.css`, `frontend/src/noto-cjk.css` — "WTF Scripts" and the CJK families, from the fonts lane.
- `frontend/src/fonts.test.ts` — `unicode-range` coverage of every phrase word and one weight for all script faces.
- `frontend/index.html`, `frontend/public/manifest.webmanifest`, `frontend/src/features/install/manifest.test.ts`.
- `frontend/vite.config.ts — serviceWorker()` — precaches `assets/`, minus `noto-`.
- `frontend/src/components/ui/` — `Button`, `buttonClass()`, `HoldButton`, `HoldFill`, `Sheet`, `Banner`, `EmptyState`.
- `frontend/src/app/` — `Layout`, `Navbar`, `Footer`, `NotFoundPage`, `routes`, `messages`.
- `frontend/src/features/play/play-page.tsx — Run(), RunLoading(), RunError()`.
- `frontend/src/features/play/question-card.tsx — QuestionCard(), Prompt(), promptSize()`.
- `frontend/src/features/play/answer-option.tsx — AnswerOption(), MarkIcon()`.
- `frontend/src/features/play/timer-bar.tsx — TimerBar()`.
- `frontend/src/features/play/{streak-pill,gap-pill,toast,not-pill}.tsx`, `gap.ts — passedTarget(), gapCount()`.
- `frontend/src/features/play/run-result.tsx — RunResult(), GapBar()`; `result-head.ts — selectHead()` and its test.
- `frontend/src/features/play/learning-card.tsx — LearningCard(), Choice()`; `learning-sentence.ts` and its test.
- `frontend/src/features/play/did-you-know-card.tsx — DidYouKnowCard()`; `confetti.tsx — Confetti()`.
- `frontend/src/features/play/home-page.tsx — FlagCollage(), FirstVisit(), Returning()`; `name-form.tsx — NameForm(), PlayingAs()`.
- `frontend/src/features/play/share-sheet.tsx`, `story-row.tsx`, `story-image.ts — paintStory(), storyLayout()`.
- `frontend/src/features/play/api.ts — factSchema, questionTypes`; `fake-run.ts — fakeRun(), sampleQuestions`.
- `frontend/src/features/play/messages.ts` — every play, home, result and sheet string.
- `frontend/src/features/share/share-page.tsx — Medallion(), ChallengedBy()`; `share/messages.ts`.
- `frontend/src/features/leaderboard/leaderboard-page.tsx — Podium(), RankRow(), Board(), PinnedRow()`; `messages.ts`.
- `frontend/src/test/` — `FakeApi`, `renderRoute()`, `answer()`, `press()`, `api-contract.test.ts`.
- `backend/internal/quiz/chosen.go — ChosenCountry()`: returns the pool country, which carries `FlagKey`.
- `backend/internal/quiz/httpapi/present.go — fact, presenter.fact()`.
- `backend/internal/contract/golden_test.go — pinned`: pins `flag` and `flagKey`; `chosenFlag` must join it.
- `backend/internal/contract/testdata/run-{finished,timeout,phrases}.json`: wrong pick, timeout, phrases card.
- Docs touched in phase 7: `docs/prds/prd-ui-refinement.md`, `prd-redesign.md`, `prd-rebuild.md`, `prd-question-engine.md`,
  `prd-did-you-know.md`, `prd-story-share-image.md`, `docs/decisions.md` (D15, D16), `docs/UBIQUITOUS_LANGUAGE.md`, `docs/README.md`.
- `NOTICE` — data sources for `/credits`; Fonts entry.

## Open questions / Risks

- **Golden conflicts.** Plan-all-languages phase 2 edits `quiz_integration_test.go` and may regenerate goldens.
  Phase 3 rebases and regenerates with `-update` against its lane database.
- **Doc conflicts.** Plan-all-languages phase 3 rewrites D16 and the did-you-know PRD. Phase 7 rebases first and keeps its Noto sentence.
- **Fallback metrics.** No local face matches width 70. Condensed headings shift once on a cold first visit; the precache serves Archivo after.
- **Script weight.** The phrase word asks 900 and the script faces declare 700. The `result-phrases` screenshot decides; Type names the fallback.
- **Volatile tooling.** `/tmp/wtf-ux` and `/tmp/wtf-ui-pw` live in `/tmp`. A reboot needs them rebuilt before a visual check.
- **Before release (owner):**
  - device check on iOS Safari and Android Chrome in both themes with VoiceOver and TalkBack;
  - installed app on iOS in light mode: status text legible on home, play, NOT and the record result;
  - ODbL attribution on `/credits`; imprint and privacy text; the redrawn `og.png`.
- **KISS cuts taken:** Baloo 2 leaves in phase 1, not 7; CSS-striped flag grid; replaced components die in their own phase.
  No result-layout module and no unit test of it: the play tests pin the selection. `recordBeaten` is cut.

## Phase 1: Tokens, Archivo, status band and shared parts

**Depends on**: none

### Context

- `frontend/src/index.css` — tokens, faces, `@theme inline`, keyframes, base, contrast and forced-colours rules.
- `frontend/src/fonts.css`, `frontend/src/noto-cjk.css`, `frontend/src/fonts.test.ts` — "WTF Scripts", CJK and their test.
- `frontend/package.json`, `frontend/pnpm-lock.yaml`, `NOTICE` — fonts.
- `frontend/index.html`, `frontend/public/manifest.webmanifest`, `frontend/src/features/install/manifest.test.ts`.
- `frontend/src/app/layout.tsx — Layout()`, `app/navbar.tsx` — the safe-area padding the band relies on (read only).
- `frontend/src/components/ui/button.tsx — buttonClass()`, `hold-button.tsx — HoldButton()`, `sheet.tsx — Sheet()`, `banner.tsx — Banner()`, `empty-state.tsx — EmptyState()`.
- Every file with a `text-accent` or `bg-accent` utility: `features/leaderboard/leaderboard-page.tsx`,
  `features/play/{answer-option,gap-pill,learning-card,name-form,question-card,run-result,streak-pill,timer-bar,toast}.tsx`, `features/share/share-page.tsx`.
- `frontend/src/features/share/share-page.test.tsx` — asserts the sharer's name has class `text-accent`.
- `frontend/src/features/play/fake-run.ts — fakeRun(), sampleQuestions`, `frontend/src/test/fake-api.ts — FakeApi` — the harness's fake server.
- `docs/ui-refinement/assets/tokens.css`, `assets/glyphs/*.svg`, `design-system.md`.

### What to build

- Tokens: both themes, the shared NOT and record tokens, `flag-hairline`, `.theme-dark`, the alias table, radii at 4 px.
- Status band: `--status-band` and the `body::before` rule, as decided.
- Base: `* { border-rule outline-accent }`; focus ring 3 px `accent`, offset 2 px. `prefers-contrast: more` maps `foreground-muted` to `foreground` and option borders to `outline`.
- Forced colours: visible borders on `[data-option]`, `[data-hold-fill]` and `[data-top-three]`.
- Keyframes: add `score-pop`. Keep the old ones until phase 7.
- Fonts: `pnpm add @fontsource-variable/archivo`, `pnpm remove @fontsource-variable/baloo-2`.
  Archivo faces and "Archivo Fallback" in `index.css`; `--font-sans` as decided, keeping `var(--font-cjk)`.
- `NOTICE` Fonts entry names Archivo and Noto under OFL-1.1.
- `index.html` metas and the manifest colours; `manifest.test.ts` reads the `theme-color` meta whose `media` names `dark`.
- Accent sweep: `text-accent` → `text-emphasis`; `bg-accent`/`text-accent-ink` pairs → `bg-action`/`text-action-ink`.
  `share-page.test.tsx` expects `text-emphasis`.
- Shared parts restyled flat: primary button 72 px, secondary 56 px with 2 px `outline`, pressed at 90 % opacity, no shadow.
  `HoldButton` fill `accent` at 32 %. `Sheet` 4 px top radius. `Banner` on `surface`: danger icon `danger`, warning icon `emphasis`. `EmptyState` on `option`.
- New shared parts: `components/ui/glyphs.tsx — Glyph()`; `components/ui/stat-pair.tsx — StatPair({ cells, tone? })`:
  a 2 px rule, one or two cells of label, glyph and value, an optional rank link with chevron and 44 px target; `tone="record"` uses `record-ink`.
- The screenshot harness: `frontend/scripts/screens.html`, `frontend/src/dev/screens.tsx`, `frontend/scripts/shoot-screens.cjs`, all screen ids.

### Acceptance criteria

- [x] Every phrase word still falls in a declared `unicode-range` and the script faces share one weight: `cd frontend && pnpm vitest run src/fonts.test.ts`.
- [x] The build emits the three Archivo width faces: `cd frontend && pnpm build && test "$(ls dist/assets | grep -c '^archivo-.*-wdth-normal')" -eq 3`.
- [x] Baloo 2 is gone: `! grep -rli baloo frontend/src frontend/package.json frontend/pnpm-lock.yaml NOTICE`.
- [x] The manifest colours equal the dark `theme-color`: `cd frontend && pnpm vitest run src/features/install/manifest.test.ts`.
- [x] The status band exists once and no theme overrides its colour: `test "$(grep -c -- '--status-band:' frontend/src/index.css)" -eq 1 && grep -qE 'height: *env\(safe-area-inset-top\)' frontend/src/index.css && grep -q 'black-translucent' frontend/index.html`.
- [x] The harness renders every screen id in both themes and sizes, 72 PNGs: `cd frontend && flock /tmp/wtf-gate.lock env LD_LIBRARY_PATH=/tmp/wtf-ux/libs/usr/lib/x86_64-linux-gnu FONTCONFIG_FILE=/tmp/wtf-ux/fc/fonts.conf NODE_PATH=/tmp/wtf-ui-pw/node_modules node scripts/shoot-screens.cjs phase-1`.
  The lead compares `legend-*` with `docs/ui-refinement/screens/Legend.png` and `Palette.png`, and checks the light screens for gold text on the light ground.
- [x] The full gate passes: `flock /tmp/wtf-gate.lock make check`.

## Phase 2: Play: kinds, ask, header, timer and reveal

**Depends on**: 1

### Context

- `frontend/src/features/play/play-page.tsx — Run(), RunError()`: header, toast, confetti, outcome, banners, reveal delays.
- `frontend/src/features/play/question-card.tsx — QuestionCard(), Prompt(), promptSize()`.
- `frontend/src/features/play/answer-option.tsx — AnswerOption(), MarkIcon()`.
- `frontend/src/features/play/timer-bar.tsx — TimerBar()`.
- `frontend/src/features/play/{streak-pill,gap-pill,toast,not-pill}.tsx`, `gap.ts — passedTarget()`.
- `frontend/src/features/play/messages.ts — questions, notPill, timedOut, tooFast, toastRecord, streak, factCapital…`.
- `frontend/src/features/play/api.ts — questionTypes, isTooFast()`.
- `frontend/src/features/play/play.test.tsx` — flow, NOT, gap pill, toast, slow-hint, resume, hold and reveal timing tests.
- `frontend/src/components/ui/glyphs.tsx — Glyph()`, `banner.tsx — Banner()`.
- Handoff screens 04 to 10, design-system "Components", copy.md "The ask", "Kind labels", "Play".

### What to build

- `kinds.ts — typeKinds` with all 29 rows.
- Messages: `ask`, `notAsk`, `kinds` (all nine, plural-aware where copy.md has two forms), `tooFastShort`, `record`.
  Remove `notPill`, `holdHint`, `holding`, `recordIn`, `recordTied`, `recordNew`, `secondsShort`.
- `play-header.tsx — PlayHeader()`: score with `sr-only` `streak(n)`, trophy, record, gold on a beaten record, score pop under `motion-safe`.
- `ask.tsx — Ask()`: the `h1` with the sentence as name; tile with glyph and word; NOT pill and rest; danger tile with clock and `timedOut`, or too-fast glyph and `tooFastShort`.
- `Prompt()`: flag 264 × 198 with `flag-hairline`; or the prompt glyph 34 px over the word, 64 px minus 2 px per letter beyond 8, at least 40 px.
- Layout: prompt centred in the free space; ask and the 280 px options block at the bottom; NOT ground layer and NOT tokens.
- Options: text 64 px; flags 2 × 2 at 136 px; marks per the reveal table; option states per the decisions; no shake, no strike-through.
- `TimerBar()` per the decisions. Status region keeps `correct`, `wrong`, `timedOut`, `tooFast`, `toastRecord`.
- Delete `streak-pill.tsx`, `gap-pill.tsx`, `toast.tsx`, `not-pill.tsx`, `gap.ts`; `passedTarget()` moves into `play-page.tsx`.
  The in-play `Confetti` and the 1100 ms reveal go; reveals are 650 ms and 1300 ms.
- Tests in `play.test.tsx`:
  - `it.each` named "ask and prompt kind of $type" over 29 literal rows `[type, ask word, prompt kind label or null]`;
  - "NOT ask": `currency_not_name` with prompt "Dollar" shows "KEIN" and "Dollar-Land?"; `region_not_name` shows "NICHT" and "in Afrika?". It replaces the NICHT-pill test;
  - "ask slot": a timeout shows `timedOut` and a too-fast answer `tooFastShort` in the ask, and neither marks a pick;
  - "play header": record from `/api/me`, none on a first run, the beaten record announced once. It replaces the gap-pill and toast tests;
  - the slow-hint test advances 650 ms of reveal plus 500 ms of loading instead of the toast's 1100 ms;
  - the resume test drops the visible "5 s" and "3 s" and asserts `aria-valuetext` "3 Sekunden" after the clock moves.

### Acceptance criteria

- [x] All 29 types show their ask and prompt kind: `cd frontend && pnpm vitest run src/features/play/play.test.tsx -t "ask and prompt kind" | grep -E "Tests +[0-9]+ passed"`.
- [x] NOT asks show pill and filled rest: `cd frontend && pnpm vitest run src/features/play/play.test.tsx -t "NOT ask" | grep -E "Tests +[0-9]+ passed"`.
- [x] Timeout and too-fast fill the ask slot: `cd frontend && pnpm vitest run src/features/play/play.test.tsx -t "ask slot" | grep -E "Tests +[0-9]+ passed"`.
- [x] Header record and its single announcement: `cd frontend && pnpm vitest run src/features/play/play.test.tsx -t "play header" | grep -E "Tests +[0-9]+ passed"`.
- [x] Reveal, hold, arming, retry, resume and guard tests pass: `cd frontend && pnpm vitest run src/features/play/play.test.tsx -t "reveal|hold|arming|retr|resume|slowly|ignores result buttons" | grep -E "Tests +[0-9]+ passed"`.
- [x] The replaced components are gone: `cd frontend/src/features/play && test ! -e streak-pill.tsx -a ! -e gap-pill.tsx -a ! -e toast.tsx -a ! -e not-pill.tsx -a ! -e gap.ts`.
- [x] Play screens render: `cd frontend && flock /tmp/wtf-gate.lock env LD_LIBRARY_PATH=/tmp/wtf-ux/libs/usr/lib/x86_64-linux-gnu FONTCONFIG_FILE=/tmp/wtf-ux/fc/fonts.conf NODE_PATH=/tmp/wtf-ui-pw/node_modules node scripts/shoot-screens.cjs phase-2 play-flag play-capital play-flags play-not play-reveal play-timeout play-toofast`.
  The lead compares with `Main`, `Play-capital`, `Play-flags`, `Play-not`, `Play-reveal`, `Play-timeout`, `Play-toofast` and the `Light-*` play screens.
- [x] The full gate passes: `flock /tmp/wtf-gate.lock make check`.

## Phase 3: Result, learning card with `chosenFlag`, did-you-know card

**Depends on**: 2

### Context

- `backend/internal/quiz/httpapi/present.go — fact, presenter.fact()`.
- `backend/internal/quiz/chosen.go — ChosenCountry()`.
- `backend/internal/contract/golden_test.go — pinned`; `testdata/run-finished.json`, `run-timeout.json`, `run-phrases.json`.
- `frontend/src/features/play/api.ts — factSchema`; `frontend/src/test/api-contract.test.ts`.
- `frontend/src/features/play/fake-run.ts — FakeQuestion.countries`: the fake derives `chosenCountry`.
- `frontend/src/dev/screens.tsx` — the harness's question literals carry `countries`.
- `frontend/src/features/play/run-result.tsx — RunResult(), GapBar()`, `result-head.ts`, `result-head.test.ts`.
- `frontend/src/features/play/learning-card.tsx`, `learning-sentence.ts`, `learning-sentence.test.ts`.
- `frontend/src/features/play/did-you-know-card.tsx` (with its dynamic `noto-cjk.css` import), `confetti.tsx`.
- `frontend/src/fonts.css`, `frontend/src/fonts.test.ts` — only if the phrase screenshot needs the weight range.
- `frontend/src/features/play/kinds.ts — typeKinds`, `components/ui/stat-pair.tsx`, `glyphs.tsx`.
- `frontend/src/features/play/play.test.tsx` — result-head, gap-bar, learning-card, too-fast, timeout, DYK tests.
- Handoff screens 11 to 13, `Dyk.png`, design-system "Learning card", "Did-you-know card".

### What to build

- Backend: `fact.ChosenFlag *string` (`json:"chosenFlag"`), set from `ChosenCountry`'s `FlagKey`. Add `chosenFlag` to `pinned`.
  Regenerate goldens: `cd backend && go test -tags=integration ./internal/contract -update` against the lane database.
- Frontend: `factSchema.chosenFlag: z.nullable(z.string())`.
  `FakeQuestion.countries` becomes `[{ name: Label; flag: string } | null, …]`; the fake sends `chosenFlag`. `screens.tsx` follows.
- `RunResult()`: the inline layout choice; score 168 px, 200 px on a record; `StatPair`; record ground layer, `.theme-dark` cards, confetti once; sticky actions from 600 px.
  Delete `result-head.ts`, its test and `GapBar()`.
- `LearningCard()` per the decisions table. Delete `learning-sentence.ts` and its test.
- `DidYouKnowCard()` per the decisions; the phrase word at weight 900.
- Messages: `before`, `rank`, `scoreSpoken`, `phrasesLabel`; `headRecord` loses "!".
  Remove `learnTitle`, `sentences`, `learnTimeout`, `learnTooFast`, the six `head*` keys besides `headRecord`, `scoreLine`, `scoreWorldRank`, `scoreBestRank`, `recordLine`, `gapToRecord`, `phrasesTitle`, `phrasesLanguage`, the five `fact*` labels.
- Tests in `play.test.tsx`, replacing the result-head, record-head, gap-bar, learning-card, too-fast and DYK tests:
  - "result layout": record for `best.isNew` with `shareRecord` then `playAgain`; plain with `playAgain` then `shareRun`; score 0 without share;
  - "learning card target line": shown for `flag_currency`, absent for `flag_name`;
  - "learning card emphasis", parametrised: `flag_currency` → "Euro", `capital_name` → "Berlin", `name_flag` → none, `regional_language_name` → the `spokenIn` names;
  - "learning card after a timeout": no pick row;
  - "learning card pick flag": the pick's flag from `chosenFlag` on a `flag_name` miss;
  - "did-you-know fact" with source link; "did-you-know phrases" with `lang`, `dir` and meanings per word;
  - "answers nothing when the time runs out" awaits the result's score heading instead of `headTimeout`.

### Acceptance criteria

- [ ] The goldens carry `chosenFlag`, pinned on the miss and null on the timeout: `test "$(grep -h '"chosenFlag"' backend/internal/contract/testdata/run-finished.json backend/internal/contract/testdata/run-timeout.json | tr -d ' ')" = "$(printf '"chosenFlag":"0123456789",\n"chosenFlag":null,')"`.
- [ ] Schemas parse the goldens unchanged: `cd frontend && pnpm vitest run src/test/api-contract.test.ts`.
- [ ] Result layouts, learning card and DYK card: `cd frontend && pnpm vitest run src/features/play/play.test.tsx -t "result layout|learning card|did-you-know|time runs out" | grep -E "Tests +[0-9]+ passed"`.
- [ ] Replaced modules are gone: `cd frontend/src/features/play && test ! -e result-head.ts -a ! -e result-head.test.ts -a ! -e learning-sentence.ts -a ! -e learning-sentence.test.ts`.
- [ ] Result screens render: `cd frontend && flock /tmp/wtf-gate.lock env LD_LIBRARY_PATH=/tmp/wtf-ux/libs/usr/lib/x86_64-linux-gnu FONTCONFIG_FILE=/tmp/wtf-ux/fc/fonts.conf NODE_PATH=/tmp/wtf-ui-pw/node_modules node scripts/shoot-screens.cjs phase-3 result-miss result-phrases result-record`.
  The lead compares with `Result-miss`, `Result-phrases`, `Result-record`, `Dyk`, `Light-result` and `Light-phrases`.
  The lead checks that the Cyrillic phrase words render in Noto, not a system face.
- [ ] The full gate passes: `flock /tmp/wtf-gate.lock make check && flock /tmp/wtf-gate.lock make be-integration`.

## Phase 4: Home, share page, header and footer

**Depends on**: 3, 5

### Context

- `frontend/src/features/play/home-page.tsx — FlagCollage(), FirstVisit(), Returning(), HomePage()`.
- `frontend/src/features/play/name-form.tsx — NameForm(), PlayingAs()`.
- `frontend/src/features/share/share-page.tsx — Medallion(), ChallengedBy(), SharePage()`; `share/messages.ts`.
- `frontend/src/app/navbar.tsx — Navbar()`, `app/footer.tsx — Footer()`, `app/not-found-page.tsx`.
- `frontend/src/features/install/install-row.tsx — InstallRow()`.
- `frontend/src/features/play/home-page.test.tsx`, `frontend/src/features/share/share-page.test.tsx`, `frontend/src/features/play/play.test.tsx` (one "Dein Name" lookup).
- Handoff screens 01 to 03, copy.md "Home and share page".

### What to build

- Home per the decisions: one screen, two states, flag grid hidden at ≤ 640 px, headline 60 px.
- `NameForm()`: field always visible with `lastName`; label row with `nameLabel` and `namePublic`; invalid state with `danger` border and the error under it.
  No change-name control, no hold hint; `PlayingAs()` goes.
- Share page per the decisions; `Medallion()` goes; `dareTarget()` feeds `yourTarget`. Share `target` stays for the story image.
- Messages: `rules`, `nameLabel`, `namePublic`; share `sharedScore`, `yourTarget`.
  Remove `rule1`, `rule2`, `rule3`, `yourRecord`, `worldRankMeta`, `changeName`, `playingAs`, `holdHintStart`.
- Navbar, footer and not-found page in the new look; footer gains the owner link before `creditsLink`.
- Tests:
  - `home-page.test.tsx`: "rule sentence" for an unknown visitor; "stat pair" for a known player; "name field holds the last name". The change-name test goes.
  - Every "Dein Name" lookup in `home-page.test.tsx` and `play.test.tsx` becomes "Name". The `/api/me` banner test awaits the stat pair, not "Dein Rekord".
  - `share-page.test.tsx`: names the sharer in `text-emphasis`; stat pair shows 27 and 28; a 404 shows home.

### Acceptance criteria

- [ ] Home states and the error banner: `cd frontend && pnpm vitest run src/features/play/home-page.test.tsx`.
- [ ] The rule sentence and the stat pair are pinned: `cd frontend && pnpm vitest run src/features/play/home-page.test.tsx -t "rule sentence|stat pair|last name" | grep -E "Tests +[0-9]+ passed"`.
- [ ] Share page: `cd frontend && pnpm vitest run src/features/share/share-page.test.tsx`.
- [ ] Screens render: `cd frontend && flock /tmp/wtf-gate.lock env LD_LIBRARY_PATH=/tmp/wtf-ux/libs/usr/lib/x86_64-linux-gnu FONTCONFIG_FILE=/tmp/wtf-ux/fc/fonts.conf NODE_PATH=/tmp/wtf-ui-pw/node_modules node scripts/shoot-screens.cjs phase-4 home-first home-returning share not-found`.
  The lead compares with `Home-first`, `Home-returning`, `Share`, `Light-home` and `Light-returning`.
- [ ] The full gate passes: `flock /tmp/wtf-gate.lock make check`.

## Phase 5: Leaderboard and the credits page

**Depends on**: 1

### Context

- `frontend/src/features/leaderboard/leaderboard-page.tsx — Podium(), RankRow(), Board(), PinnedRow(), LeaderboardPage()`; `messages.ts`.
- `frontend/src/features/leaderboard/leaderboard-page.test.tsx`.
- `frontend/src/app/router.tsx — routes`, `app/layout.tsx — Layout()`, `app/footer.tsx — Footer()`, `app/messages.ts`.
- `frontend/src/features/play/home-page.test.tsx` — the credit-line test only.
- `frontend/src/features/play/api.ts — startRun(), meQuery()`, `messages.ts — play, playError()`: read only.
- `NOTICE`; handoff screens 15, 16; copy.md "Leaderboard", "Footer and credits page".

### What to build

- Leaderboard per the decisions: stat pair, equal rows, top-three squares, own row outline with `aria-current` and `youSuffix`, sticky action.
  `Podium()` and `PinnedRow()` go. Messages: add `yourRecord`, `yourRank`; remove `subWorld`, `pinnedYou`, `rank`.
- `app/credits-page.tsx — CreditsPage()` at `/credits`: title, intro, six sources with link, provides and licence, licence text, NOTICE link, legal heading.
- `app/messages.ts`: `creditsLink`, `creditsIntro`, `sourcesTitle`, `licenceTitle`, `licenceText`, `noticeLink`, `legalTitle`, `sources`; `credits` goes.
- `Layout()`: footer only on `/` and `/s/:shareId`. `Footer()`: `creditsLink` replaces the credit line.
- Tests:
  - `leaderboard-page.test.tsx`: own stat pair from `/api/me`; own row marked inside the list; the sticky action starts a run, or links home without a name.
    The podium and pinned-row tests are rewritten for equal rows.
  - `home-page.test.tsx`: the credit-line test becomes "credits": `/credits` lists six sources; its link shows on `/` and `/s/x`, never on `/leaderboard`, the not-found page or play.

### Acceptance criteria

- [x] Leaderboard behaviour: `cd frontend && pnpm vitest run src/features/leaderboard/leaderboard-page.test.tsx`.
- [x] Credits page and its link: `cd frontend && pnpm vitest run src/features/play/home-page.test.tsx -t "credits" | grep -E "Tests +[0-9]+ passed"`.
- [x] Screens render: `cd frontend && flock /tmp/wtf-gate.lock env LD_LIBRARY_PATH=/tmp/wtf-ux/libs/usr/lib/x86_64-linux-gnu FONTCONFIG_FILE=/tmp/wtf-ux/fc/fonts.conf NODE_PATH=/tmp/wtf-ui-pw/node_modules node scripts/shoot-screens.cjs phase-5 leaderboard credits`.
  The lead compares with `Leaderboard`, `Light-leaderboard` and `Credits`.
- [x] The full gate passes: `flock /tmp/wtf-gate.lock make check`.

## Phase 6: Share sheet and story image

**Depends on**: 4

### Context

- `frontend/src/features/play/share-sheet.tsx — ShareSheet()`, `story-row.tsx — StoryRow()`.
- `frontend/src/features/play/story-image.ts — paintStory()`, `story-image.test.ts`.
- `frontend/src/features/play/messages.ts — shareNative, sheetBody`.
- `frontend/src/features/play/play.test.tsx` — share, copy, Escape and backdrop tests.
- Handoff screen 14, `docs/prds/prd-story-share-image.md`.

### What to build

- Sheet per the decisions. `shareNative` becomes "Teilen", "Share". Copy confirms with `copied` in `success`.
  Without native share, copy takes the primary style. Remove `sheetBody`.
- Story row: thumbnail, share button, save as a text link.
- `paintStory()`: the fixed dark palette, "Archivo Variable", unchanged layout.
- The share test takes the new `shareNative` label. The copy test drops its `sheetBody` assertion and asserts no "Teilen" button.

### Acceptance criteria

- [ ] Sheet behaviour: `cd frontend && pnpm vitest run src/features/play/play.test.tsx -t "share|copies" | grep -E "Tests +[0-9]+ passed"`.
- [ ] Story layout unchanged: `cd frontend && pnpm vitest run src/features/play/story-image.test.ts`.
- [ ] The painter reads no live tokens: `! grep -n getPropertyValue frontend/src/features/play/story-image.ts`.
- [ ] Screens render: `cd frontend && flock /tmp/wtf-gate.lock env LD_LIBRARY_PATH=/tmp/wtf-ux/libs/usr/lib/x86_64-linux-gnu FONTCONFIG_FILE=/tmp/wtf-ux/fc/fonts.conf NODE_PATH=/tmp/wtf-ui-pw/node_modules node scripts/shoot-screens.cjs phase-6 share-sheet`.
  The lead compares with `Share-sheet`.
- [ ] The full gate passes: `flock /tmp/wtf-gate.lock make check`.

## Phase 7: Contract: remove the old look and its docs

**Depends on**: 1, 2, 3, 4, 5, 6

### Context

- `frontend/src/index.css` — aliases, radius tokens, `toast`, `shake` and `pop` keyframes. `rise` stays: the sheet opens with it.
- Every `messages.ts` — copy.md's removed keys and this plan's extra removals still present.
- `frontend/src/**/*.tsx` — leftover alias classes, `rounded-{chip,option,card,sheet}` and `rounded-t-sheet`, shadows, gradients, blur.
- `docs/prds/prd-ui-refinement.md`, `docs/prds/prd-redesign.md`, `docs/redesign/`, `docs/ui-refinement/`.
- `docs/prds/prd-rebuild.md` (Look row, owner line), `prd-question-engine.md` (learning-card line), `prd-did-you-know.md` (screens line, Frontend section, copy table),
  `prd-story-share-image.md` (screen line, colours and font), `docs/decisions.md` (D15, D16), `docs/UBIQUITOUS_LANGUAGE.md` (Learning card), `docs/README.md`.

### What to build

- Rebase onto `main`; keep plan-all-languages' doc edits.
- Code: remove the aliases, the four radius tokens (use `rounded`, 4 px), dead keyframes, dead strings and any unused component.
- `prd-ui-refinement.md` rewritten to stand alone in present tense:
  - no links into the deleted folders;
  - absorbs the still-true rules of `prd-redesign.md`: data sources, run hook, hold to answer, arming, guard times, sharing, share page, edge cases, accessibility;
  - holds the kinds table, the ask and NOT copy rules with the bare currency unit, the learning-card table, timings and motion; tokens and type stay in `index.css`;
  - holds the status band and the device check, the installed iOS app in light mode included;
  - names only tests that exist; runs are endless and the UI shows no level.
- Delete `docs/prds/prd-redesign.md`, `docs/redesign/` and `docs/ui-refinement/`; fix every reference.
- `prd-did-you-know.md` Frontend section and copy table and `prd-story-share-image.md` describe the shipped cards and painter.
- D15: two themes by `prefers-color-scheme`, no switch, semantic tokens in `index.css`. D16: Archivo variable with its width axis, then "WTF Scripts".
- Glossary: Learning card rewritten; Kind and Ask added.
- `docs/README.md` drops the three deleted rows. `AGENTS.md` changes only if the grep finds a link.

### Acceptance criteria

- [ ] No Baloo anywhere outside plans: `! grep -rli baloo frontend/src frontend/package.json frontend/pnpm-lock.yaml NOTICE docs --exclude-dir=plans`.
- [ ] No removed token or radius class: `! grep -rnE "\b(bg|text|border|fill|ring|outline|decoration|shadow)-(surface-2|border|border-strong|foreground-soft|accent-edge|success-edge|danger-edge|warning|negation(-ink)?|info(-surface(-2)?)?|medal-[123](-ink)?)\b|--(surface-2|border|border-strong|foreground-soft|[a-z]+-edge|warning|negation|info|medal|radius-(chip|option|card|sheet))\b|rounded-([trblse]{1,2}-)?(chip|option|card|sheet)\b" frontend/src`.
- [ ] No shadow, gradient or glow: `! grep -rnE "shadow-\[|gradient\(|backdrop-blur" frontend/src`.
- [ ] No Google Fonts in the build: `cd frontend && pnpm build && ! grep -rlE "fonts\.(googleapis|gstatic)" dist`.
- [ ] No reference to a deleted doc: `! grep -rn "ui-refinement/\|redesign/\|prd-redesign" --include='*.md' --include='*.ts' --include='*.tsx' --include='*.css' . --exclude-dir=node_modules --exclude-dir=plans --exclude-dir=.git`.
- [ ] The handoff folders are gone: `test ! -e docs/ui-refinement -a ! -e docs/redesign -a ! -e docs/prds/prd-redesign.md`.
- [ ] D15 and D16 state the current look: `test "$(grep -cE '^- D15: .*prefers-color-scheme|^- D16: .*Archivo' docs/decisions.md)" -eq 2`.
- [ ] The glossary defines Kind and Ask: `test "$(grep -cE '^\| (Kind|Ask) \|' docs/UBIQUITOUS_LANGUAGE.md)" -eq 2`.
- [ ] Every screen renders: `cd frontend && flock /tmp/wtf-gate.lock env LD_LIBRARY_PATH=/tmp/wtf-ux/libs/usr/lib/x86_64-linux-gnu FONTCONFIG_FILE=/tmp/wtf-ux/fc/fonts.conf NODE_PATH=/tmp/wtf-ui-pw/node_modules node scripts/shoot-screens.cjs phase-7`.
  The lead compares with the handoff screens at `94cbe63`, such as `git show 94cbe63:docs/ui-refinement/screens/Main.png`.
- [ ] The full gate passes: `flock /tmp/wtf-gate.lock make check && flock /tmp/wtf-gate.lock make be-integration`.
