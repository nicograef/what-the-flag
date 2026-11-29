# PRD: UI

How the UI presents the game: look, screens, hold to answer, guard times, result, sharing and accessibility.
Rules come from [game-rules.md](../game-rules.md); data from the API, pinned by the contract goldens in `backend/internal/contract/testdata/`.

## Summary

A player reads what to find from one glyph and one word above the options, such as "Währung?".
Play holds the timer, the score with the record, the prompt, the ask and four options. A NOT question turns the screen violet.
On a touch screen the player holds an option for 0.2 seconds to answer; a click or a key answers at once.
A result shows the score, the record and the rank, then what to learn, then two actions. A new record turns it gold.
The app is flat and follows the device: a dark and a light theme, no switch. It shows no level and no rank name.

## Data sources

| Data | Source |
| --- | --- |
| Last name, record, world rank and score | `GET /api/me` → `{ lastName, best, worldRank, worldBest }`; all null without a known player |
| New record and the record before the run | finished-run `best: { score, isNew, previous }` |
| Rank of the run | finished-run `globalRank` |
| Own leaderboard row | the `own` flag the server sets from the player key |
| Learning card | finished-run `fact` ([prd-question-engine.md](prd-question-engine.md#learning-card-payload)) |
| Did-you-know card | finished-run `didYouKnow` ([prd-did-you-know.md](prd-did-you-know.md)) |
| Sharer's name and score | `GET /api/shares/{shareId}` → `{ name, score }`; 404 `share_not_found` for a link that names nobody |

## Look

- Two themes by `prefers-color-scheme` (D15). Semantic tokens and the type scale live in `frontend/src/index.css`.
- `.theme-dark` re-declares the dark tokens for parts that stay dark in both themes: the record result's cards.
- NOT questions and the record result paint a fixed full-viewport ground: violet NOT tokens, gold record tokens, in both themes.
- No shadow, gradient or glow. Radii are 0 or 4 px; only a few discs are round.
- Gold sits only where it has contrast: on dark grounds, or as the light theme's action ink on navy.
- The focus ring is a 3 px outline in `emphasis`, offset 2 px; `not-foreground` on a NOT question, `record-ink` on the record result.
- The typeface is Archivo variable with its width axis, then "WTF Scripts" for other scripts (D16). Google Fonts are never linked (D12).
- Kind glyphs, the podium and the too-fast mark are own SVGs in `components/ui/glyphs.tsx`. Other icons are Lucide.
- Flags are the flag-icons SVGs, 4:3, square corners, with a 1 px `flag-hairline` outline.
- Shared components: `Button`, `HoldButton`, `Sheet`, `Banner`, `EmptyState`, `StatPair`, `Glyph`.
- `Sheet` is a native `<dialog>` opened with `showModal()`. Radix Dialog injects a `<style>`, which the CSP's `style-src 'self'` blocks.

### Status band

- `index.html` sets `apple-mobile-web-app-status-bar-style` to `black-translucent`, so the installed iOS app draws white status text.
- `body::before` paints the top safe area in `--status-band`, dark in both themes, above every screen. Without an inset it has no height.
- `color-scheme` is `dark light`; two `theme-color` metas name the dark and the light `background`. The manifest uses the dark one.

## Layout and navigation

| Route | Header | Footer |
| --- | --- | --- |
| `/`, `/s/:shareId` | Wordmark, leaderboard link, language switch | Owner link, credits link |
| `/leaderboard` | Wordmark, language switch | None |
| `/credits`, not found | Wordmark, leaderboard link, language switch | None |
| `/play/:runId` | None; the play header respects the top inset | None |

- One column, max 448 px, 20 px gutters. Primary actions sit in the bottom third.

## Home and share page

- Home is one screen. An unknown visitor sees the headline, the rule sentence, the name field and a hold button.
- A known player sees the headline, the stat pair (record, rank linked to `/leaderboard`), the field with the last name and a plain button.
  A known player without a record sees the rule sentence instead of the stat pair.
- The name field is always visible. Its label row names it and says the name shows in the leaderboard.
- The install row shows for a known player only, under the button ([prd-installable-app.md](prd-installable-app.md)).
- A flag grid of eleven CSS-striped flags and a `?` tile tops the screen, `aria-hidden`. Up to 700 px of height it keeps two rows, the first seven flags and the `?` tile, and up to 640 px it hides, so home and the share page fit 375×667.
- A failing `/api/me` shows only a danger banner with a retry.
- The share page has home's layout: `challengedBy` with the name in `emphasis`, a stat pair of the shared score and the dare target, the rules, a hold button labelled accept.
- While the share loads, the head keeps its space empty and the button already works. The start sends `fromShare: true`.
- A share that is not found, or any failed lookup, shows home unchanged, the start still sending `fromShare`.

## Play

- Header: the score, and for a player with a record a trophy and the record. A beaten record turns the score gold; the status region announces it once.
- The timer is a 10 px bar on the top edge, one colour, no number. It pauses while a lost answer retries and is empty on a timeout.
- The prompt is centred in the free space: a 264 × 198 flag, or a word under its kind's glyph. A word shrinks with its length.
- The ask and the options sit at the bottom. Text and flag options take the same 280 px block, so the ask never moves.
- Below 640 px of height the flag prompt shrinks to the free space.
- Offline and resume banners sit under the header. A failed run load shows a danger banner.
- The slow-network line shows under the options only when it has text.

### Kinds and the ask

- A kind is flag, country, capital, continent, currency, official language, calling code or neighbour; a regional language is a prompt kind only.
- `features/play/kinds.ts — typeKinds` maps each of the 29 question types to its prompt kind, answer kind and polarity. The compiler requires every row.
- The ask is the answer kind's glyph and one word, such as "Hauptstadt?". It is the page's `h1`, named by the type's full question sentence, and takes focus on each question.
- A word prompt shows its kind's glyph, named by the kind; a regional-language prompt draws the language glyph named "Sprache". A flag prompt shows none.
- A NOT ask shows a pill and a rest: "KEIN Nachbar?", "NOT a neighbour?".
  `currency_not_name` and `region_not_name` fill in the prompt's label: "KEIN Dollar-Land?", "NOT using the Dollar?", "NICHT in Afrika?".
- A currency is always its bare unit name, as the catalogue labels it: "Dollar", never "Ostkaribischer Dollar".

### Reveal

| Outcome | Correct option | Pick | Others | Ask slot |
| --- | --- | --- | --- | --- |
| Correct | Success fill, check | The same option | Dimmed | Unchanged |
| Wrong | Success fill, check | Danger outline and text, cross | Dimmed | Unchanged |
| Timeout | Success fill, check | None | Dimmed | Danger tile, clock, "Zeit abgelaufen" |
| Too fast | Success fill, check | Not marked | Dimmed | Danger tile, too-fast mark, "Zu schnell" |

- The reveal lasts 650 ms after a correct answer and 1300 ms otherwise. These are client delays.
- Flag options carry their mark top right on a disc.

## Hold to answer

- Touch and pen pointers hold: an option commits 200 ms after `pointerdown`, while the pointer is still down on it.
- A mouse click, Enter and Space commit at once. So does a click no touch or pen `pointerdown` preceded, as screen readers and switch access send.
- A hold cancels on release before 200 ms, on `pointercancel`, or on a `pointermove` more than 12 px outside the option.
- A phase machine per question runs arming, ready, holding, committed; the run hook's commit latch backs it.
- A hold running when the clock reaches 0 completes and commits; the server's 2 s grace accepts it.
- Options suppress the long-press menu, image callouts and text selection. A 12 ms vibration confirms the commit where supported.
- Holding fills the option in `emphasis` at 32 % with a 3 px inset line. `HoldButton` fills in `action-ink` at 32 %, as gold on the gold button would not show.
- The first-visit start and the share page's accept are `HoldButton`s. Their label names the hold where the primary pointer is coarse.

## Guard times

- Arming: for 400 ms after a question renders, options are `aria-disabled` at 30 % opacity and stay in the tab order.
- Result guard: for 1000 ms after a result renders, its buttons are `aria-disabled` and fade in. Their labels never change.
- On touch, arming plus the hold use 0.6 s of the 15 s clock, so no touch answer arrives within the server's 300 ms.

## Run hook

`use-run.ts` holds the answer flow below the UI:

- a commit latch keyed by position lets one answer per question through: a hold, a click, a key or the expiry;
- an answer that fails with a network error retries with backoff until the deadline plus the 2 s grace, with `networkMode: 'always'`;
- an `isRetrying` flag and an immediate-retry action feed the offline banner;
- a retry whose earlier response was lost gets the stored outcome back and reveals as usual;
- a 409 `not_current_question` refetches the state and shows it;
- a resume flag holds when the first data after mount has `deadline − serverNow < limitMs`.

## Result

| Layout | When | Head | Stat pair | Primary | Secondary |
| --- | --- | --- | --- | --- | --- |
| Record | `best.isNew` | "Neuer Rekord", then the score | Record before (absent on a first record), rank | Share the record | Play again |
| Plain | Otherwise | The score | Record, rank | Play again | Share the run |

- The head is the `h1`, named by the spoken score, and takes focus. The rank links to `/leaderboard` in `emphasis`.
- The record layout keeps its gold ground and dark cards in both themes and plays confetti once.
- A score of 0 drops the share action.
- Under the head: the learning card, then the did-you-know card where content exists. The actions stick to the bottom from 600 px of height.

### Learning card

A `section` named "Die verpasste Frage". It has no title and no sentence.

| Answer kind | Answer rows | Target line |
| --- | --- | --- |
| `flag` | Option flags, captioned with the target's name and `chosenCountry` | No |
| `name` | Flag and option text; the pick's flag is `chosenFlag` | No |
| `neighbour` | Flag and option text; the correct option's flag is `correctFlag`, the pick's `chosenFlag` | Yes |
| Others | Option text; the pick adds `chosenCountry`, small and muted, when not null | Yes |

- The correct row comes first; the pick follows unless it is correct. A timeout or a too-fast answer shows the correct row only.
- Facts sit in two columns, each behind its kind's glyph named by the kind; a fact without a value is left out. Neighbours span both columns.
- The answer's kind is emphasised in `<strong>`; for a country or flag answer the prompt's kind. A regional-language question shows one emphasised row: the language glyph and `spokenIn`.

### Did-you-know card

- An `aside` on `surface`. A fact: "Wusstest du?", the sentence, the source link with a 44 px target.
- Phrases: the language as heading behind the language glyph, then one row per word with its meaning.
  Each word carries the set's `lang` and `dir`; the transliteration is `aria-hidden`.

## Sharing

- A share button opens a sheet: the message as plain text, the link on one truncated line, then native share where the browser has one, copy and the story row.
- Without native share, copy is the primary action. Copy confirms with "Kopiert!" in `success`.
- One share text serves every share ([prd-rebuild.md](prd-rebuild.md#sharing)). The story image is [prd-story-share-image.md](prd-story-share-image.md).

## Leaderboard

- A stat pair shows the player's `worldBest` and `worldRank` above the list; none while `worldRank` is null.
- The global top 100 in rows of one height. Ranks 1 to 3 sit on an `action` square.
- The own row keeps `aria-current` and the "(du)" suffix and gains a 2 px `emphasis` outline.
- A sticky button starts a run with the last name, or links home without one.

## Credits page

- `/credits` lists the six data sources of NOTICE with what each provides and its licence, then the licences of data and code and a NOTICE link.
- It reserves a legal heading for the imprint and privacy text the owner supplies.

## Edge cases

- Reload during a run: the resume banner shows. A run whose open question expired loads as a timeout result, without the banner.
- An answer that fails with a network error keeps the pick marked with a spinner and the options `aria-disabled`.
  A banner offers an immediate retry. The UI shows a miss only when the server says so.

## Accessibility

- Text contrast is at least 4.5:1, and 3:1 from 24 px. Every control has a 44 px target.
- Layouts hold at 320 px width, 200 % zoom and 667×375 landscape.
- An outcome never rests on colour alone: a check, a cross or a status word, and screen-reader text.
- Options point `aria-describedby` at a static text naming every way to answer.
- Outcomes go to one persistent `role=status` region. The score is `sr-only` text; the timer has `aria-valuetext` in seconds.
- A new question focuses the ask, a result its head. The sheet returns focus to its trigger.
- `prefers-contrast: more` raises muted text and option borders. Forced colours keep options, the hold fill, the timer and the top-three squares visible.
- Reduced motion removes the question fade, the score pop, the sheet rise and the confetti. The hold fill stays as feedback.
- Catalogue labels inherit the page language; phrase words carry their own `lang` and `dir`.

## Testing

Feature tests with `FakeApi` and `renderRoute()` check what a player sees and can do:

- `play.test.tsx`: the ask and prompt kind of all 29 types, NOT asks, the ask slot, the play header, hold, arming, retries, resume, the result guard, result layouts, the learning card, the did-you-know card and the share sheet;
- `home-page.test.tsx`: both home states, the name field, the error banner, the install row and the credits link;
- `share-page.test.tsx`: the dare, the start from a share and home on a 404 for an unknown and a known player;
- `leaderboard-page.test.tsx`: the own stat pair, the own row and the sticky action.

Unit tests cover the share text and the story layout; `fonts.test.ts` the script faces' `unicode-range` and weight.
Visual changes have no snapshot tests. The screenshot harness renders every screen in both themes at 375×667 and 390×844:
`node frontend/scripts/shoot-screens.cjs <out-dir> [ids…]` needs a Playwright Chromium on `NODE_PATH` and its system libraries and fonts.
`frontend/scripts/script-sample.html`, served with a build, shows one word per script, so a missing glyph shows as a box.

A device check runs before a release that changes interaction: iOS Safari and Android Chrome in both themes, with VoiceOver and TalkBack.
It includes the installed iOS app in the light theme: status text legible on home, play, a NOT question and the record result.

## Out of Scope

- Rule changes, a theme switch, sound, music and custom haptic patterns.
- Accounts, friends lists, push or e-mail notifications.
- A "one tap" setting, unless the device check shows that assistive tech cannot answer on touch.
- Neighbours of the own row on the leaderboard: the API sends the top 100 and the own rank.
