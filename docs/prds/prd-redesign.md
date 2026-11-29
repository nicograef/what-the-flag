# PRD: UI and interaction ("A+")

How the UI presents the game: screens, hold to answer, guard times, result heads, sharing and accessibility.
Data and rules come from the server's API, pinned by the contract goldens in `backend/internal/contract/testdata/`.
The design handoff in [docs/redesign/](../redesign/README.md) holds the screens, tokens and copy.

## Summary

The game has a game look: dark navy and gold, a rounded typeface and chunky buttons that look pressable.
While playing, the screen holds the streak, the time, the question and four large answers.

On a touch screen, the player holds an option for 0.2 seconds to answer. A fill shows the progress, and sliding off cancels.
A mouse click or a key answers at once. For the first 0.4 seconds of each question nothing can be pressed.
The result screen's buttons wait one second.

Questions get harder every five questions; the screen shows no level. The player sees how far the personal best is.
The result leads with what matters at that moment, then shows one learning card and, where content exists, a did-you-know card.

## Data sources

| Data | Source |
| --- | --- |
| Last name, personal best, world rank and score | `GET /api/me` → `{ lastName, best, worldRank, worldBest }`; all null without a known player |
| New record and the best before the run | finished-run `best: { score, isNew, previous }` |
| Own leaderboard row | the `own` flag the server sets from the player key |
| Learning card | finished-run `fact` |
| Did-you-know card | finished-run `didYouKnow` ([prd-did-you-know.md](prd-did-you-know.md)) |
| Sharer's name and score | `GET /api/shares/{shareId}` → `{ name, score }`; 404 `share_not_found` for a link that names nobody |

- The first-visit layout shows while `lastName` is null. A failing `/api/me` shows only a danger banner with a retry.

## Run hook

`use-run.ts` holds the answer flow below the UI; the play page passes it the reveal durations:

- a commit latch keyed by position lets one answer per question through: a hold, a click, a key or the expiry;
- an answer that fails with a network error retries with backoff until the deadline plus the 2 s grace;
- the answer mutation uses `networkMode: 'always'`, so an offline answer fails and retries instead of pausing;
- an `isRetrying` flag and an immediate-retry action feed the offline banner;
- a retry whose earlier response was lost gets the stored outcome back and reveals as usual;
- a 409 `not_current_question` means the server never served that position: the hook refetches the state and shows it;
- a resume flag holds when the first data fetched after mount has `deadline − serverNow < limitMs`.

## Look

- One dark theme (D15). [design-system.md](../redesign/design-system.md) fixes tokens, type, radii, components and timings.
- Text and control colours meet WCAG AA; controls use the 3:1 `border-strong` outline.
- The typeface is Baloo 2, self-hosted with the latin, latin-ext and vietnamese subsets (D16). Google Fonts are never linked (D12).
- Icons are Lucide. Flags are the flag-icons SVGs.
- Shared components: `Button`, `HoldButton`, `Sheet`, `Banner`, `EmptyState`. Game components belong to their features.
- `Sheet` is a native `<dialog>` opened with `showModal()`. Radix Dialog injects a `<style>`, which the CSP's `style-src 'self'` blocks.

## Layout and navigation

- One column, max 448 px, 16 px gutters. Primary actions sit in the bottom third.
- The header depends on the route:

  | Route | Header |
  | --- | --- |
  | `/`, `/s/:shareId`, not found | 56 px: wordmark (links home) left; leaderboard icon and language switch right |
  | `/leaderboard` | The same, without the leaderboard icon |
  | `/play/:runId` | None; the play header (streak, gap) respects the top safe-area inset |

- The data credit line closes every route except `/play/:runId`, as the data licence requires. It is a 13 px caption link to NOTICE with a 44 px target.

## Hold to answer

- Touch and pen pointers hold: an option commits 200 ms after `pointerdown`, while the pointer is still down on it.
- A mouse click, Enter and Space commit at once.
- A click that no touch or pen `pointerdown` on the same option preceded commits at once. Screen readers and switch access send such clicks.
- A touch hold cancels on release before 200 ms, on `pointercancel`, or on a `pointermove` more than 12 px outside the option.
  Touch pointers are implicitly captured, so `pointerleave` never fires.
- Each question runs a ref-based phase machine: arming, ready, holding, committed. The run hook's commit latch backs it.
- A hold running when the clock reaches 0 completes and commits; the server's 2 s grace accepts it. The expiry sends no answer meanwhile.
- Options suppress the long-press context menu, image callouts and text selection.
- Where the device supports it, a 12 ms vibration confirms the commit.
- The first-visit start and the share page's accept use `HoldButton`. On the returning home, Play is a plain button.
- `HoldButton` labels name the hold where the primary pointer is coarse; elsewhere they read "Starten".
- On touch, the hold hint shows during the first three questions of a first run: a run whose player had no ended run.

## Guard times

- Arming: for 400 ms after a question renders, options are `aria-disabled` at 30 % opacity. They stay in the tab order.
- Result guard: for 1000 ms after a result renders, its buttons are `aria-disabled` and fade in. Their labels never change.
- Reveal: 650 ms after a correct answer, 1100 ms when a toast shows, 1300 ms after a wrong answer. These are client delays.
- On touch, arming plus the hold use 0.6 s of the 15 s clock. No touch answer can arrive within the server's 300 ms.

## Progress

- The play screen shows nothing about levels.
- The streak pill shows the score and pops "+1" on a correct answer.
- The gap pill counts to the own record: record + 1 − score. It reads "Rekord in N", then "Rekord eingestellt", then "Neuer Rekord". A first run shows none.
- A toast appears for one event only: the score passes the record.

## Result screens

The result shows the first row whose condition holds.
`gap` is `best.previous + 1 − score`. "Near" means `gap ≤ 3` or `gap ≤ 0.15 × best.previous`.

| # | Condition | Head | Subline | Sections, in order | Primary | Secondary |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | `best.isNew` and `best.previous` null | `headFirst` | `scoreLine` | learning card, did-you-know card | `shareRecord` | `playAgain` |
| 2 | `best.isNew` | `headRecord` | `recordLine` | learning card, did-you-know card | `shareRecord` | `playAgain` |
| 3 | Score equals `best.previous` | `headTied` | `scoreLine` | gap bar, learning card, did-you-know card | `playAgain` | `shareRun` |
| 4 | Near | `headNearMiss` | `scoreLine` | gap bar, learning card, did-you-know card | `playAgain` | `shareRun` |
| 5 | End reason `timeout` | `headTimeout` | `scoreLine` | learning card, did-you-know card | `playAgain` | `shareRun` |
| 6 | Otherwise | `headOver` | `scoreLine` | learning card, did-you-know card | `playAgain` | `shareRun` |

- The rows cover every run, a run started from a share link included. The result renders on the run state alone.
- `scoreLine` and `recordLine` append the world rank: "Platz {rank} weltweit" when `best.isNew`, else the player's best rank.
- A first run (`best.previous` null) shows no "vorher" line.
- A score of 0 shows no share action.
- The two actions sit in a sticky bottom bar with the safe-area inset. The sections scroll above it.

## Learning card

- Exactly one per run, on every head that lists it.
- It renders `result.fact` ([prd-question-engine.md](prd-question-engine.md#learning-card-payload)):
  - the correct option beside the pick: flags side by side with country captions, otherwise two chips;
  - one sentence per question type, from [copy.md](../redesign/copy.md#learning-sentences);
  - a fact row: name and flag, capital, continent, official languages, currencies, calling code and neighbours.
- A too-fast pick shows the correct option only.
- The reveal during play only marks the options. The sentence appears on the result.

## Sharing

- Share buttons open a sheet with a preview of the message and two actions:
  - the system share sheet where the browser has one;
  - else copying text and link to the clipboard, confirmed by "Kopiert!".
- The preview shows the static `og.png`, the image friends receive, and the share text.
- One share text serves every share action ([prd-rebuild.md](prd-rebuild.md#sharing)).
- Below the two actions, a story row shows the story image ([prd-story-share-image.md](prd-story-share-image.md)).

## Share page

- Route `/s/:shareId`, with the 56 px header and the data credit line, like home.
- With a found share it shows, from top:
  - `challengedBy` with the name in `accent`;
  - the score medallion with `inARow`;
  - `target` with score + 1;
  - the name form, then one `HoldButton` labelled `holdToAccept` or `accept`.
- A known `lastName` replaces the field with `playingAs` and `changeName`, as on home.
- Without a found share it shows home's `headline` and the button labelled `holdToStart` or `start`.
  A 404 and any other failed lookup render alike, so the page never blocks a start.
- While the lookup loads, the head holds its space empty. The button works at once.
- The start sends `fromShare: true`, then opens `/play/<runId>`.

## Leaderboard

- One board, the global top 100, without tabs.
- Podium for ranks 1–3, then 50 px rows.
- The own row is highlighted in place inside the top 100.
- An own row outside the top 100 is pinned to the bottom from `/api/me`: `worldRank`, "Du" and `worldBest`, with a Play button.

## Edge cases

- Reload during a run: the resume flag shows a banner under the timer, which shows the seconds left.
- A run whose open question has expired loads as a timeout result, without the banner.
- An answer that fails with a network error keeps the pick marked with a spinner and the options `aria-disabled`.
  Retries run until the deadline plus the grace, and a banner offers an immediate retry. The UI shows a miss only when the server says so.
- Arming makes an answer within 300 ms practically unreachable. The "too fast" wording stays as a fallback.

## Accessibility

- Every control is at least 44 px. Answers are at least 64 px (text) or 124 px (flags) tall, with 12 px between them.
- Options grow with their text. Prompt words shrink from 46 px to 28 px, then wrap to two lines.
- Layouts hold at 320 px width, 200 % zoom and 667×375 landscape.
- Correct and wrong carry an icon and screen-reader text besides colour.
- Options point `aria-describedby` at a static text that names every way to answer.
- Outcomes go to one persistent `role=status` region, apart from the hint.
- The streak is sr-only text. The timer has `aria-valuetext`.
- A new question moves focus to its heading. A result moves focus to its head. The sheet returns focus to its trigger.
- Forced-colors mode keeps options and the hold fill visible.
- Reduced motion removes the pop, shake, toast, sheet and confetti animations. The hold fill stays because it is feedback.
- Catalogue labels inherit the page language. Phrase words carry their own `lang` and `dir`.

## Testing

Feature tests with `FakeApi` and `renderRoute()` check what a player sees and can do:

- flow tests answer with a click or Enter once arming ends, through one shared helper;
- hold tests use fake timers and touch pointer events: a 200 ms hold answers, an early release or a slide-off does not, and a hold plus the expiry send one answer;
- arming, the result guard, the gap pill and toast, every result row, the learning card, the share page and the pinned leaderboard row;
- the resume banner, the network retry, a lost response and a 409.

Unit tests cover the share text and the result-head selection. Visual changes have no snapshot tests.
A device matrix runs before a release that changes interaction: iOS Safari, Android Chrome, VoiceOver and TalkBack.

## Out of Scope

- Rule changes; the UI renders [game-rules.md](../game-rules.md).
- A light theme, sound effects, music and custom haptic patterns.
- Accounts, friends lists, push or e-mail notifications.
- A "one tap" setting, unless the device matrix shows that assistive tech cannot answer on touch.
