# PRD: UI/UX redesign ("A+")

> Design handoff: [docs/redesign/](../redesign/README.md). Screens and numbered specs: [screens.md](../redesign/screens.md).
> Data and rules come from the server's API, pinned by the contract goldens in `backend/internal/contract/testdata/`. This PRD owns presentation: screens, hold, tokens, copy and motion.

## Problem Statement

The rebuilt game works, but it plays like a form.
A visitor types a name under a navbar, rule chips and a card. Then they answer inside a layout of pills, cards and badges.

Taps go wrong:

- the next question accepts a tap the moment it appears;
- so a tap meant for the last question lands on the new one;
- the server counts that tap as wrong when it comes within 300 ms;
- after a miss, Play again and Share sit where the answers were, so a late tap starts a new run.

Players have nothing to chase while they play. The score is a pill, and the difficulty steps are invisible.
The end of a run is flat: a number, stat tiles and a small "new best" pill. A miss teaches little.
Sharing sends a plain sentence.

## Solution

The game gets a game look and a game loop, built from few, large components.
It uses dark navy and gold, a rounded typeface and chunky buttons that look pressable.
While playing, the screen holds the level, the streak, the time, the question and four large answers.

On a touch screen, the player holds an option for 0.4 seconds to answer. A fill shows the progress, and sliding off cancels.
A mouse click or a key answers at once.
For the first 0.4 seconds of each question nothing can be pressed. The result screen's buttons wait one second.

Every five questions form a level, 1 to 10, each with a rank name. The player sees how far the personal best is.
Passing the personal best during a run is celebrated on the spot.
The result screen leads with what matters at that moment: the gap after a near miss, the celebration after a record.
It then shows one learning card about the missed question, and a did-you-know card when the target has shipped content.

Sharing opens a sheet that shows exactly what friends will receive: the name, the score, a dare and the link.
The link opens a share page that names the sharer, shows the score and dares one more; one hold starts a fresh run.

## User Stories

First-time visitor:

- As a first-time visitor, I want one short screen with three rules, a name field and one button, so that I'm playing within seconds.
- As a first-time visitor on a phone, I want the start button to teach me the hold, so that the first question doesn't surprise me.
- As a first-time visitor, I want to know that my name appears publicly, so that I choose it consciously.

Player:

- As a returning player, I want the game to know my last name, so that a new run is one press away.
- As a player on a phone, I want answers that only count when I hold them, so that a slip of the thumb doesn't end my run.
- As a player with a mouse, keyboard or assistive tech, I want a click or a key to answer at once, so that the hold never slows me down.
- As a player, I want the next question to ignore presses for a moment, so that a press meant for the last question doesn't count.
- As a player, I want to see my level and how many questions are left in it, so that I always have a next goal.
- As a player, I want to see how far my record is while I play, so that I know when it gets tense.
- As a player, I want a moment of celebration when I beat my record or reach a new level, so that the peak feels like one.
- As a player, I want to see the correct answer marked when I miss, so that I'm not left guessing.
- As a player, I want the result to tell me how close I came to my record, so that I want another go.
- As a player, I want one clear thing to remember from the question I missed, so that I get better each time.
- As a player, I want the result buttons to ignore my late taps, so that I don't restart or share by accident.
- As a player, I want Play again to lead after a near miss and Share after a record, so that the obvious next step is the big one.
- As a player, I want to see what my friends will receive before I share, so that sharing feels safe.
- As a player, I want my share message to show my score without spoiling questions, so that friends can't cheat.
- As a player who reloads mid-run, I want to be told that the clock kept running, so that a short timer doesn't feel like a bug.
- As a player whose connection drops while answering, I want my answer kept and retried, so that a hiccup doesn't count as a miss.
- As a player who answers all 197 countries, I want a celebration worth a screenshot, so that the rarest result feels like it.

Friend with a share link:

- As a friend who gets a share link, I want to see who dares me and with what score, so that I know my target.
- As a friend who gets a share link, I want to start at once with one hold, so that I never wait for the sharer.
- As a friend whose link names nobody, I want the page to still start a run, so that a broken link never blocks me.

Everyone:

- As a visitor with low vision or a screen reader, I want large targets, strong contrast and announcements, so that I can play as well as anyone.
- As a visitor who prefers reduced motion, I want the game without shaking, popping or confetti, so that it stays comfortable.
- As a visitor, I want every screen in German and English, so that I play in my language.

## Implementation Decisions

### Approach

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| Restyle the existing components in place and add the hold | Low | The old layout's structure stays; the result screen keeps its order | High | No |
| Rebuild the UI layer on the same routes, on the player API and the domain's result payload | Medium | Many components change at once; covered by the feature tests | High: routes and API stay | **Yes** |
| A separate new frontend | High | Two apps during the switch; duplicated API and i18n code | Low | No |

### Data sources

| Data | Source |
| --- | --- |
| Last name, personal best, world rank and score | `GET /api/me` → `{ lastName, best, worldRank, worldBest }`; all null without a known player |
| New record and the best before the run | finished-run `best: { score, isNew, previous }` |
| Own leaderboard row | the `own` flag the server sets from the player key |
| Level, 1 to 10 | `level` on every question, on the result, and on a correct answer's outcome as the next question's level |
| Learning card | finished-run `fact`, as Learning card below |
| Did-you-know card | finished-run `didYouKnow` |
| Sharer's name and score | `GET /api/shares/{shareId}` → `{ name, score }`; 404 `share_not_found` for a link that names nobody |

- The first-visit layout shows while `lastName` is null. A failing `/api/me` shows only a danger banner with a retry.
- The client never computes the level.

### Run hook

The run hook holds the answer flow below the UI:

- The reveal delay depends on the outcome, as Guard times lists.
- Answers:
  - a commit latch keyed by position lets one answer per question through;
  - the latch covers a hold, a click, a key and the expiry;
  - an answer that fails with a network error retries with backoff until the deadline plus the 2 s grace;
  - the answer mutation uses `networkMode: 'always'`, so an offline answer fails and retries instead of pausing;
  - an `isRetrying` flag and an immediate-retry action feed the offline banner;
  - a retry of an answer whose response was lost gets the stored outcome back, so it reveals as usual;
  - a 409 `not_current_question` means the server never served that position: the hook refetches the state and shows it;
  - a resume flag holds when the first data fetched after mount has `deadline − serverNow < limitMs`.
- `renderRoute()` takes a retry-delay override for mutations, as it does for queries.

### Look and design system

- The UI has one dark theme (D15).
- The token set, type scale, radii, component specs and timings are fixed in [design-system.md](../redesign/design-system.md).
- No alias layer maps the old shadcn token names. A gate grep keeps them out.
- Text and control colours meet WCAG AA; controls use the 3:1 `border-strong` outline.
- The typeface is Baloo 2 (SIL OFL), self-hosted from `@fontsource-variable/baloo-2` (D16).
  - It loads the latin and latin-ext subsets, so names such as Chișinău and Złoty render in one font.
  - The edge's CSP allows only same-origin fonts (D12), so Google Fonts are never linked.
- Icons stay Lucide. Flags stay the flag-icons SVGs.
- A small shared component set: `Button`, `HoldButton`, `Sheet`, `Banner`. Game components belong to their features.
- `Sheet` is a native `<dialog>` opened with `showModal()`. Radix Dialog injects a `<style>`, which the CSP's `style-src 'self'` blocks.

### Layout and navigation

- One column, max 448 px, 16 px gutters. Primary actions sit in the bottom third.
- The header depends on the route:

  | Route | Header |
  | --- | --- |
  | `/`, `/s/:shareId`, not found | 56 px: wordmark (links home) left; leaderboard icon and language switch right |
  | `/leaderboard` | The same, without the leaderboard icon |
  | `/play/:runId` | None; the play header (level, streak, gap) respects the top safe-area inset |

- The data credit line closes every route except `/play/:runId`, as the data licence requires. It is a 13 px caption link to NOTICE with a 44 px target.
- Routes: `/`, `/s/:shareId`, `/play/:runId`, `/leaderboard`, not found.
- Where a screen in `docs/redesign/screens/` differs from this PRD, this PRD wins.

### Hold to answer

Who holds:

- Touch and pen pointers must hold. An option commits 300 ms after `pointerdown`, while the pointer is still down on it.
- A mouse click commits at once. So do Enter and Space on a focused option.
- A click that no touch or pen `pointerdown` on the same option preceded commits at once. Screen readers and switch access send such clicks.

Cancelling a touch hold before 300 ms:

- releasing the pointer;
- leaving the option: a hit test on `pointermove` with 12 px slop, because touch pointers are implicitly captured;
- `pointercancel`.

The mechanics:

- Each question runs a ref-based phase machine: arming, ready, holding, committed. The commit latch in `use-run.ts` backs it.
- A hold that is running when the clock reaches 0 completes and commits. The server's 2 s grace accepts it.
  The expiry sends no answer while a hold runs.
- The long-press context menu, image callouts and text selection are suppressed on options.
- Where the device supports it, a 12 ms vibration confirms the commit.
- The first-visit start and the share page's accept use `HoldButton`. On the returning home, Play is a plain button.
- `HoldButton` labels name the hold where the primary pointer is coarse. Elsewhere they read "Starten".
- On touch, the hold hint shows during the first three questions of a first run.
  A first run is one whose player had no ended run: `best` was null when the play screen loaded.
- The device matrix checks `HoldButton` before release; its findings change the hold, not the screens.

### Guard times

- Arming: for 400 ms after a question renders, options are `aria-disabled` at 30 % opacity. Activation does nothing.
  They stay in the tab order and keep their labels.
- Result guard: for 1000 ms after a result renders, its buttons are `aria-disabled` and fade in. Their labels never change.
- Reveal: 650 ms after a correct answer, 1100 ms when a toast shows, 1300 ms after a wrong answer.
  These are client delays; the server clock is unchanged.
- On touch, arming plus the hold use 0.8 s of the 15 s clock.

### Levels and progress

- The level label reads "Level {n} · {rank name}". Each of the ten levels has a neutral rank name ([copy.md](../redesign/copy.md#rank-names)).
- Five pips show the position inside the current block of five: done, current, open. At level 10 they keep counting blocks of five.
- The streak pill shows the score and pops "+1" on a correct answer.
- The gap pill counts to the own record. Its count is always the questions to beat it: record + 1 − score.

  | Run | Target | Before the tie | At the tie | Above |
  | --- | --- | --- | --- | --- |
  | Own run, `best` set | `best` from `/api/me`, read at the start | "Rekord in N" | "Rekord eingestellt" | "Neuer Rekord" |
  | Own run, first run | none | no pill | no pill | no pill |

- Toasts appear for two events only:
  - the score passes the record;
  - the question's level is above the previous question's level. Level 10 is the last level toast.

### Result screens

The result shows the first row whose condition holds.
`gap` is `best.previous + 1 − score`. "Near" means `gap ≤ 3` or `gap ≤ 0.15 × best.previous`.

| # | Condition | Head | Subline | Sections, in order | Primary | Secondary |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | End reason `completed` | `headCompleted` | `scoreLine` | 197 gold squares | `shareCompleted` | `playAgain` |
| 2 | `best.isNew` and `best.previous` null | `headFirst` | `scoreLine` | learning card, did-you-know card | `shareRecord` | `playAgain` |
| 3 | `best.isNew` | `headRecord` | `recordLine` | learning card, did-you-know card | `shareRecord` | `playAgain` |
| 4 | Score equals `best.previous` | `headTied` | `scoreLine` | gap bar, learning card, did-you-know card | `playAgain` | `shareRun` |
| 5 | Near | `headNearMiss` | `scoreLine` | gap bar, learning card, did-you-know card | `playAgain` | `shareRun` |
| 6 | End reason `timeout` | `headTimeout` | `scoreLine` | learning card, did-you-know card | `playAgain` | `shareRun` |
| 7 | Otherwise | `headOver` | `scoreLine` | learning card, did-you-know card | `playAgain` | `shareRun` |

- The rows cover every run, a run started from a share link included.
- `scoreLine` and `recordLine` always append the world rank, as every finished run has one.
- The world rank names "Platz {rank} weltweit" when `best.isNew`. Otherwise it names "dein bester Platz", the rank the server reports.
- Rows 4 and 5 need `best.previous`. A first run (`best.previous` null) shows no "vorher" line and had no gap pill.
- A score of 0 shows no share action.
- The two actions sit in a sticky bottom bar with the safe-area inset. The sections scroll above it.
- The result renders on the run state alone.

### Learning card

- Exactly one per run, after a `wrong` or `timeout` end, on every head that lists it. A completed run has none.
- It renders `result.fact`:
  - the correct option beside the pick: flags side by side with country captions, otherwise two chips;
  - one sentence per question type, from the table in [copy.md](../redesign/copy.md#learning-sentences);
  - a fact row: the target's name and flag, capital, continent, official languages and currencies.
- [prd-question-engine.md](prd-question-engine.md#learning-card) defines the `fact` fields, `chosenCountry` included.
- A too-fast pick shows the correct option only.
- The reveal during play only marks the options. The sentence appears once, on the result.
- Templates never put an article before a country name, because the catalogue has none.

### Sharing

- Share buttons open a sheet with a preview of the message and two actions.
  - The system share sheet where the browser has one.
  - Else copying text and link to the clipboard, confirmed by "Kopiert!".
- The preview shows the static `og.png`, the image friends receive.
- The share text holds the player's name, the score, a dare and the share link `/s/<shareId>`. It never names a question, option or country.
- One text serves every share action.
- Below the two actions, a story row shows a 72×128 thumbnail of the story image ([prd-story-share-image.md](prd-story-share-image.md)) beside a save link, and a story share where the browser shares files.

### Share page

- Route `/s/:shareId`, with the 56 px header and the data credit line, like home.
- With a found share it shows, from top:
  - `challengedBy` with the name in `accent`;
  - the score medallion with `inARow`;
  - `target` with min(score + 1, 197);
  - the name form, then one `HoldButton` labelled `holdToAccept` or `accept`.
- A known `lastName` replaces the field with `playingAs` and `changeName`, as on home.
- Without a found share it shows home's `headline` and the button labelled `holdToStart` or `start`.
  A 404 and any other failed lookup render alike, so the page never blocks a start.
- While the lookup loads, the head holds its space empty. The button works at once: a start never needs the share.
- The start sends `fromShare: true`, then opens `/play/<runId>`. The run is an ordinary run in every other respect.
- The page has no leaderboard, no waiting state, no polling and no own-run state.

### Leaderboard

- One board, the global top 100, without tabs.
- Podium for ranks 1–3, then 50 px rows.
- The own row is highlighted in place inside the top 100.
- An own row outside the top 100 is pinned to the bottom from `/api/me`: `worldRank`, "Du" and `worldBest`, with a Play button.

### Edge cases

- Reload during a run: the resume flag of `use-run.ts` shows a banner under the timer, which shows the seconds left.
- A run whose open question has expired loads as a timeout result, without the banner.
- An answer that fails with a network error:
  - the pick stays marked with a spinner, and options stay `aria-disabled`;
  - retries run until the deadline plus the 2 s grace, and a banner offers an immediate retry;
  - the UI shows a miss only when the server says so.
- Too fast: arming makes an answer within 300 ms practically unreachable. The existing "too fast" wording stays as a fallback.

### Accessibility

- Every control is at least 44 px. Answers are at least 64 px (text) or 124 px (flags) tall, with 12 px between them.
- Options grow with their text. Prompt words shrink from 46 px to 28 px, then wrap to two lines.
- Layouts hold at 320 px width, 200 % zoom and 667×375 landscape.
- Correct and wrong carry an icon and screen-reader text besides colour. The miss square and miss pip carry a cross glyph.
- Options point `aria-describedby` at a static text that names every way to answer.
- Outcomes go to one persistent `role=status` region, apart from the hint.
- The streak is sr-only text. The timer keeps `aria-valuetext`, as today. The level label includes "Frage {k} von 5" for screen readers.
- A new question moves focus to its heading, as today. A result moves focus to its head.
- The sheet returns focus to its trigger on close.
- Forced-colors mode keeps options, pips, strip squares and the hold fill visible ([design-system.md](../redesign/design-system.md#forced-colors)).
- Reduced motion removes the pop, shake, toast, sheet and confetti animations. The hold fill stays because it is feedback.
- Foreign words carry their `lang` once the catalogue names a word's language. It names none today, so labels inherit the page language.

### Copy and i18n

- All strings are in [copy.md](../redesign/copy.md) in German and English and go into the features' `messages.ts`.
- Dates use `Intl.DateTimeFormat` with the UI locale.

## Testing Decisions

Tests check external behaviour only: what a player sees and can do, and what the API returns.

Frontend feature tests with `FakeApi` and `renderRoute()`:

- Flow tests answer with a mouse click or Enter once arming ends, through one shared helper.
- Hold tests use fake timers and touch pointer events:
  - a 300 ms touch hold answers; a release at 200 ms or a slide off the option does not;
  - a touch hold that started at 14.8 s answers when the clock reaches 0;
  - a hold and the expiry together send one answer.
- A click with no preceding pointer down answers at once.
- During arming, options ignore activation and stay reachable by Tab.
- Result buttons ignore activation for 1000 ms and keep their labels.
- The level label and pips follow the server's `level` and the position. No level toast fires after level 10.
- The gap pill and the record toast follow `/api/me` `best`.
- Each row of the result table shows its head and its two actions. That covers completed, first run, record, tie, near, timeout and far.
- The learning card shows the correct option, the pick and the sentence. It shows the correct option only for a too-fast pick. A completed run shows none.
- The share text holds name, score, dare and share link and no option text. The clipboard path shows "Kopiert!".
- The first-visit layout shows for a null `lastName`; a failing `/api/me` shows the danger banner.
- The share page names the sharer and dares one more; a share of 197 dares 197; a 404 shows the headline and a start; the start posts `fromShare: true` and opens the play route.
- The leaderboard pins the own row from `/api/me` when it is outside the list.
- The resume banner shows on a reload mid-question. An expired open run shows the timeout result.
- A network error while answering keeps the pick and retries; a later success continues the run. A retry after a lost response shows the stored outcome; a 409 shows the next state without an alert.
- The sheet closes on Escape and returns focus.
- The credit line shows on home, the share page and leaderboard, and never on `/play`.
- Every string exists in both languages; the existing message typing covers this.

Unit tests for the share text builder and the result-head selection, which have many cases.

Gate greps:

- no `fonts.googleapis` or `fonts.gstatic` in `frontend/dist`;
- no old token class such as `bg-muted` or `text-muted-foreground` in `frontend/src`;
- no `@radix-ui/react-dialog` in `frontend/package.json`.

A device matrix runs before release: iOS Safari, Android Chrome, iOS VoiceOver and Android TalkBack.
It checks the touch hold, slide-off, and that assistive tech can answer.

`make e2e` and `scripts/smoke.sh` stay as they are: routes, headers and the SPA route do not change.
Visual changes have no snapshot tests. The screens in `docs/redesign/screens/` are the reference for review.

## Out of Scope

- Rule changes. A+ renders [game-rules.md](../game-rules.md).
- Did-you-know phrases, absent until their own PRD ships: [prd-did-you-know.md](prd-did-you-know.md).
- A light theme, sound effects, music and custom haptic patterns.
- Accounts, friends lists, push or e-mail notifications.

## Further Notes

- If the device matrix shows that assistive tech cannot answer on touch, a "one tap" setting follows. It answers on tap after arming.
- What to watch in `make prod-stats` after release:
  - the replay share and the share of runs started from a share link, which should rise;
  - the median score, which should not drop;
  - the share of runs ending within the first five questions;
  - misses by question type.
- The prototypes in `docs/redesign/prototypes/` are a reference, not code. Their German sample texts and facts are examples.
