# PRD: UI refinement

> Replaces the look and the screen layouts of [prd-redesign.md](prd-redesign.md). Game rules, routes of play and the run model stay.
> Handoff: [docs/ui-refinement/](../ui-refinement/README.md) holds the screens, the design system, the copy and the analysis.

## Problem Statement

A player has 15 seconds per question and loses the run on one miss.
The play screen asks them to read a sentence of up to eleven words first.
Its last words carry the mode: capital or currency, neighbour or not a neighbour.

The screen holds eight elements, four of them text to read.
The record is split over a pill, a gap line and a progress card on the result.
A miss is explained by a card with a title, two chips, a sentence and six labelled rows.

The look does not come from the subject. Flags are flat colour fields with hard edges.
The app wraps them in rounded cards, shadows, pills, a flame, a crown and confetti.
It has one dark theme, whatever the device prefers.

## Solution

A player sees the mode before they read. Above the options sits one word with one glyph: "Währung?".
Eight glyphs cover all 29 question types. A word prompt carries a small glyph that names what it is.
A NOT question turns the whole screen violet.

Play holds five things: the timer, the score with the record, the prompt, the ask and four options.
The record is one number beside a trophy, everywhere.

A result shows the score, the record and the rank, then what to learn, then two actions.
The learning card shows the correct option and the pick, then the country's facts behind the same glyphs.
A new record turns the result gold.

The app is flat and follows the device: a dark theme and a light theme, no switch.
One condensed typeface keeps long words large. Gold only sits where it has contrast.

Home is one screen with two states. The data credits move to their own page.

## User Stories

- As a player under the clock, I want to see what to find without reading a sentence, so that I answer in time.
- As a player, I want a NOT question to look different at once, so that I do not answer its opposite.
- As a player, I want to tell a capital prompt from a country prompt, so that a two-step question is clear.
- As a player, I want my score and my record side by side, so that I know how far the record is.
- As a player who missed, I want to see my pick beside the correct option, so that I learn the difference.
- As a player who missed, I want the country's facts at a glance, so that I remember it next time.
- As a player who timed out or answered too fast, I want the screen to say so, so that I know why the run ended.
- As a player who beat the record, I want the screen to celebrate it, so that the peak feels like one.
- As a learner, I want five words of the country's language with their meaning, so that I take something away.
- As a first-time visitor, I want one sentence of rules and one field, so that I can start within seconds.
- As a returning player, I want my record, my rank and one button, so that I can play again at once.
- As a friend with a share link, I want to see who dares me and what to beat, so that I accept.
- As a player on the leaderboard, I want my own record and rank first, so that I need not search the list.
- As a player in daylight, I want a light screen, and at night a dark one, so that the app fits my device.
- As a low-vision or colour-blind player, I want outcomes marked by shape as well as colour, so that I can tell them apart.
- As a screen reader user, I want the full question read out, so that the short ask loses me nothing.
- As a visitor, I want to see where the data comes from and under which licence, so that I can trust and reuse it.
- As the owner, I want my name and site in the footer, so that visitors can find who made the game.

## Implementation Decisions

### Approach

How the change lands:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| In place, in phases: tokens and type first, then play, result, home and share, leaderboard, credits | Medium | Main shows a mixed look between phases | High per phase | **Yes**: releases are pinned by hand, so no mixed look ships |
| One branch that restyles everything, merged once | Medium | A long-lived branch against a moving main; one large review | Low: all or nothing | No |
| New components beside the old ones behind a runtime flag | High | Two UIs to keep alive; the flag outlives its purpose | High | No: nothing needs a gradual rollout to users |

How a theme is applied:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| Semantic tokens as custom properties, switched by `prefers-color-scheme` | Low | None beyond the token rename | High | **Yes**: the app already styles through semantic tokens |
| A theme variant on every utility class | High | Two values at every use; easy to miss one | Medium | No |
| A stored theme choice with a switch | Medium | State, a control and a flash before hydration | High | No (owner ruling): the device setting decides |

Where the mode of a question type comes from:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| A typed table in the play feature: each type id maps to prompt kind, answer kind and polarity | Low | A new type must add a row; the compiler enforces it | High | **Yes** |
| Parsing the type id | Low | Ids such as `calling_code_not_neighbour` need a kind list anyway; errors show at run time | High | No |
| New fields on the question from the API | Medium | A contract change for facts the id already carries | Medium | No |

### Scope of change

| Layer | Change |
| --- | --- |
| Game rules, question engine, run model | None |
| API | One field: `result.fact.chosenFlag` |
| Database | None |
| Frontend | Tokens, typeface, every screen's layout, one new route |
| Service worker, install offer, sharing logic, story image logic | None; the story image takes the new colours and typeface |

### Look and design system

- The tokens, type scale, components and states are those of [design-system.md](../ui-refinement/design-system.md).
- The app follows `prefers-color-scheme`. The page's `color-scheme` and `theme-color` follow it too.
- The web manifest's theme and background colour become the dark `background`.
- The UI font becomes Archivo variable with its width axis, self-hosted like Baloo 2 today.
  It ships the `latin`, `latin-ext` and `vietnamese` subsets. Baloo 2 and its fallback face leave the app.
  "WTF Scripts", the Noto faces for other scripts, stays behind it in the font stack.
  Decisions D15 (one dark theme) and D16 (the font) in [decisions.md](../decisions.md) change with it.
- A metric-matched local fallback keeps the swap from shifting layout.
- The token set shrinks. These tokens go:
  - the three edge colours, `surface-2`, `foreground-soft` and both border tokens;
  - `warning`, the negation pair, the three info tokens and the six medal tokens.
- No shadow, gradient or glow remains. Radii are 0 or 4 px.
- The eight kind glyphs, the podium and the too-fast mark are own SVGs from the handoff. Other icons stay with the icon library.

### Kinds and the ask

- A kind is one of flag, country, capital, continent, currency, language, calling code and neighbour.
- The type table gives each of the 29 types its prompt kind, its answer kind and its polarity.
- The ask shows the answer kind's glyph and one word, per [copy.md](../ui-refinement/copy.md#the-ask).
- A NOT ask shows a pill and a rest. Two of its four phrases fill in the prompt's label.
- A word prompt shows its kind's glyph above it. A flag prompt shows none.
- The ask is the play page's heading. Its accessible name is the type's full question sentence.

### Layout and navigation

| Route | Header | Footer |
| --- | --- | --- |
| `/` | Wordmark, leaderboard link, language switch | Owner link, credits link |
| `/s/:shareId` | As `/` | As `/` |
| `/leaderboard` | Wordmark, language switch | None |
| `/credits` | Wordmark, leaderboard link, language switch | None |
| `/play/:runId` | None | None |

- `/credits` is new. The edge already serves the SPA for any path.
- The data credit line leaves every footer. The credits page carries the sources.

### Play

- The header holds the score and, for a player with a record, a trophy and the record.
- The timer is a bar on the top edge. It has no visible number and one colour.
- The prompt is centred in the free space. The ask and the options sit at the bottom.
- Text options and flag options take the same height, so the ask does not move between questions.
- A NOT question uses the NOT tokens for ground, options, text and timer track.
- Hold to answer, arming, the run hook, retries, the offline banner and the resume banner behave as shipped.
- The hold hint goes. The slow-network line stays and shows under the options only when it has text.
- No toast shows during play. A beaten record turns the score gold; the status region announces it.

Reveal:

| Outcome | Correct option | Pick | Others | Ask slot |
| --- | --- | --- | --- | --- |
| Correct | Success fill, check | The same option | Dimmed | Unchanged |
| Wrong | Success fill, check | Danger outline and text, cross | Dimmed | Unchanged |
| Timeout | Success fill, check | None | Dimmed | Danger tile with a clock, "Zeit abgelaufen" |
| Too fast | Success fill, check | Not marked | Dimmed | Danger tile, "Zu schnell" |

Reveal times stay 650 ms after a correct answer and 1300 ms otherwise.

### Result

The result has two layouts:

| Layout | When | Headline | Stat pair | Primary | Secondary |
| --- | --- | --- | --- | --- | --- |
| Record | `best.isNew` | "Neuer Rekord" | Previous record, new rank | Share the record | Play again |
| Plain | Otherwise | None | Record, rank | Play again | Share the run |

- The record layout uses the record tokens in both themes and plays confetti once.
- A first record has no previous record and shows the rank alone.
- A score of 0 has nothing to share, so its share action drops, as shipped.
- The result scrolls. The actions stick to the bottom from 600 px of height. The result guard stays.
- The gap bar, the tie, near-miss, timeout and game-over headlines go.

### Learning card

- It follows [design-system.md](../ui-refinement/design-system.md#learning-card): answer rows, target line, facts.
- The API adds `chosenFlag` to `result.fact`: the flag key of `chosenCountry`, null where that is null.
  A flag key of a finished run reveals nothing a player can use.
- The emphasised fact is the answer's kind. For a country or flag answer it is the prompt's kind.
- After a regional-language question the facts are one emphasised row: the language glyph and `spokenIn`.
- The card has no title and no sentence. The learning sentences and their module leave the app.
- The fact labels stay as accessible names of the glyphs.

### Did-you-know card

- It keeps its data, its pick and its rules from [prd-did-you-know.md](prd-did-you-know.md).
- It takes the learning card's colours. The info tokens go.
- A fact shows heading, sentence and source. Phrases show the language as heading, then one row per word.
- The title sentence and the language line go. That PRD's frontend section and copy table change with this one.

### Home and share page

- Home is one screen. A visitor without a known name sees the rule sentence; a known player sees the stat pair.
- The name field is always visible and holds the last name. The change-name control goes.
- The start is a hold button for an unknown visitor and on the share page, as shipped. A known player gets a plain button.
- The install row keeps its behaviour and sits between the button and the footer.
- The share page is the home layout. Its heading names the sharer; its stat pair shows their score and the dare target.
- A share that is not found shows home unchanged, as shipped.

### Leaderboard

- A stat pair shows the player's `worldBest` and `worldRank` above the list. It replaces the pinned row.
- Rows have one height. Ranks 1 to 3 sit on a square in the action colour. The podium and the subtitle go.
- The own row inside the list keeps `aria-current` and its suffix and gains an outline.
- One sticky button starts a run with the last name. Without one it links to home.

### Share sheet and story image

- The sheet shows the message as plain text, then native share, copy and the story row.
- The preview image and the explaining sentence go.
- The story image keeps its layout and content. It takes the dark tokens and Archivo.
- The link preview image keeps its file and is redrawn in the new look by the owner.

### Credits page

- It lists the six sources of NOTICE with what each provides and its licence, per [copy.md](../ui-refinement/copy.md#footer-and-credits-page).
- It states the licence of the game data and the code, and links to NOTICE.
- It reserves a section for the imprint and privacy text, which the owner supplies before the public launch.

### Accessibility

- Text contrast is at least 4.5:1, and 3:1 from 24 px. The table in the design system lists every pair.
- An outcome never rests on colour alone.
- Every control has a 44 px target. The focus ring is a 3 px outline in the accent colour.
- Reduced motion removes the question fade, the score pop and the confetti. The hold fill stays.
- Forced colours keep options, the hold fill and the top-three squares visible.

### Copy and i18n

- [copy.md](../ui-refinement/copy.md) lists every new, changed and removed string in German and English.
- The 29 question sentences stay as accessible names.

### Order of work

1. Tokens for both themes, Archivo, the shared button, field, sheet and banner.
2. Play: the type table, the ask, the header, the timer and the reveal.
3. Result: the two layouts, the stat pair, the learning card with `chosenFlag`, the did-you-know card.
4. Home and share page, with the header and footer.
5. Leaderboard and the credits page.
6. Share sheet and story image.
7. Contract: unused tokens, strings, components and Baloo 2 go.
   [prd-redesign.md](prd-redesign.md) and [docs/redesign/](../redesign/README.md) are deleted with every reference to them.
   The handoff's specs take their place, and the glossary, the did-you-know PRD and D16 follow.

Each phase leaves `make check` green. No release is pinned before the last phase.

## Testing Decisions

Tests check external behaviour only: what a player sees and can do, and what the API returns.

Frontend feature tests with `FakeApi` and `renderRoute()`, extending the existing files:

- Flow tests find the question by its accessible name, as today, and the ask by its visible word.
- A parametrised test walks all 29 types: each shows its ask word, and each word prompt names its kind.
- A NOT type shows its pill, and the two filled phrases carry the prompt's label.
- The reveal marks the correct option and the pick. A timeout and a too-fast answer show their status word and mark no pick.
- The play header shows the record from `/api/me` and none on a first run. A beaten record is announced once.
- The hold, arming, retry, resume and result-guard tests stay as they are.
- The result shows the record layout for `best.isNew` and the plain one otherwise, each with its two actions.
  A score of 0 shows no share action.
- The learning card shows the target line only when the correct option is not the target.
  It emphasises the fact the table names for the type, and shows no pick after a timeout.
- The did-you-know tests keep pinning `lang`, `dir`, meanings and the source link, on the new markup.
- Home shows the rule sentence for an unknown visitor and the stat pair for a known player. The name field holds the last name.
- The share page names the sharer and shows the dare target; a 404 shows home.
- The leaderboard shows the own stat pair from `/api/me` and marks the own row inside the list.
- The credits page lists six sources. Its link shows on home and the share page, and never on play.
- Every string exists in both languages; the message typing covers this.

Unit tests:

- The result-layout selection, replacing the result-head table test.
- The story image tests stay; their expected colours and font change.

Backend:

- None in the quiz core: its chosen-country function already returns the country, and its tests cover the pick.
- The `run-finished` contract golden carries `chosenFlag`; the timeout golden carries it as null.

Gate greps, in the last phase:

- no `baloo` in the frontend's sources or lockfile;
- no removed token class, such as `bg-surface-2`, `text-info` or `bg-negation`, in the frontend's sources;
- no `fonts.googleapis` or `fonts.gstatic` in the built app.

None, covered by existing tests: the run hook, hold to answer, the service worker, the install offer, the share text.

`make e2e` and the smoke script stay as they are. Visual changes have no snapshot tests.
The screens in the handoff are the reference for review, in both themes.

A device check runs before release: iOS Safari and Android Chrome, each in light and dark, with VoiceOver and TalkBack.

## Out of Scope

- Rule changes. The refinement renders [game-rules.md](../game-rules.md).
- A theme switch, an account, settings of any kind.
- New question types, new facts or phrase sets.
- The imprint and privacy text. The owner writes it.
- Redrawing the link preview image and the app icons.
- Neighbours of the own row on the leaderboard. The API sends the top 100 and the own rank.

## Further Notes

- The handoff's prototypes are a reference, not code. Their inline values are exact.
- [analysis.md](../ui-refinement/analysis.md) records why each decision fell, and which ones the designer took alone.
- Risks and their mitigations are in [analysis.md](../ui-refinement/analysis.md#7-risks).
- After release, watch two shares: first runs that end with score 0, and runs that end by timeout.
  Both show whether the missing hold hint and the short ask cost anything.
- The credits page must satisfy the ODbL attribution. The owner confirms it before release.
