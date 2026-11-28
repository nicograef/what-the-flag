# PRD: Overtaken card

> Follow-up of the redesign; see [prd-redesign.md](prd-redesign.md). Screen: home, returning player (02) in [docs/redesign/screens.md](../redesign/screens.md).
> It builds on the player key (decision D14).

## Problem Statement

A friend who beats the player's score sees a won result and can share it.
The player learns of it only if the friend sends a message.
So the challenge loop stops at the winner, and the player has no reason to come back and answer.
Home knows the player through the player key, yet it shows only the record, the world rank and the latest quiz.

## Solution

When another player overtakes the player on a quiz they both played, the returning home says so at the top.
The card reads "Jonas hat dich überholt" and "In Lenas Quiz: 26 gegen deine 24".
"Zurückholen" opens that quiz's challenge page, where the player plays the same questions again.
Home shows one card at most: the newest overtake on the player's three latest shared quizzes.
The card goes once the player plays that quiz again, or once three newer shared quizzes push it out.
The server works the overtake out from the stored runs; the browser stores nothing.

## User Stories

- As a player whose score a friend beat, I want home to tell me, so that I learn it without their message.
- As a player who shared my own quiz, I want to see who overtook me in it, so that I know the challenge landed.
- As an overtaken player, I want one press to that quiz, so that I can win my place back.
- As an overtaken player, I want the rival's score beside mine, so that I know how far I must get.
- As a player who replayed the quiz, I want the card gone, so that home does not repeat old news.
- As a player overtaken in several quizzes, I want one card with the newest, so that home stays calm.
- As a player who saw a better run on my result, I want no card for it, so that the card only brings news.
- As the owner, I want hidden runs kept off the card, so that a hide holds on home too.

## Implementation Decisions

### Approach

Where the overtake is computed:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| One query in the Postgres `Leaderboards` adapter, run inside `Leaderboards.Player` | Low | One more query on every `GET /api/me` | High | **Yes** |
| The core compares the quiz lists of the player's quizzes | Medium | A quiz list stops at 100 players, so a player below it is never found overtaken | High | No |
| The browser remembers its quizzes and reads each through `GET /api/quizzes/{id}`, as the original handoff planned | Medium | Safari deletes the store after 7 days; three rate-limited reads per home visit; the same 100 cap | High | No |

- The leaderboard rules (best run, ended, hidden) already live in the quiz sqlc queries. One more query keeps them in one place.
- `Leaderboards.Player` already reads `PlayerSummary` and `PlayerWorldRun`. Joining it there adds no port method and no fake method.

What counts as news:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| A rival best that ended after the player's latest run on the quiz ended | Low | A player who saw the better run on a list but did not replay still gets the card | High | **Yes** |
| A rival best that ended after the player's last home visit, the handoff's rule | High | Needs stored visits: a migration, a table and a write on every visit | Medium | No |

Which quizzes count:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| The player's latest 3 quizzes | Low | Every Play creates a fresh quiz, so three solo games after sharing hide the shared quiz, and every daily quiz does too | High | No |
| The player's latest 3 shared quizzes | Low | An overtake leaves unseen once three newer shared quizzes exist | High | **Yes** |
| Every quiz of the player | Medium | An old overtake stays until a replay; cost grows with every shared quiz | High | No |

How many cards:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| One card, the newest overtake | Low | An older overtake waits until the newest is answered | High | **Yes** |
| Up to three stacked cards | Low | Pushes the record and Play down, against screen 02's hierarchy | High | No |

How the card goes away:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| No close control: a replay or three newer shared quizzes remove it | Low | A player who never replays sees it on every home visit meanwhile | High | **Yes** |
| A close button, the dismissal kept in `localStorage` | Low | Screen 02 draws the card without one; Safari deletes the dismissal after 7 days | High | No |
| A close button stored on the server | High | A migration after `000007` and `000008`, a write route and a table | Medium | No |

Screen 02 draws the card without a close control, and the card asks for one action that ends it.

### Definitions

- A **shared quiz** of a player is a quiz with a visible creator run that the player has a run on.
  Another player also has an ended visible run on it.
  - So a daily quiz is never a shared quiz: it has no creator run.
  - A quiz whose creator run is hidden is no shared quiz either.
- Shared quizzes order by the start of the player's latest run on each, newest first, then by run id.
- An **overtake** of player P on quiz Q exists when all of these hold:
  - Q is a shared quiz of P.
  - P's latest run on Q has ended.
  - P has a visible ended run on Q. P's best on Q is the highest score among those runs.
  - Another player's best visible ended run on Q scores strictly above P's best on Q.
  - That run ended after P's latest run on Q ended.
- Best run and ended follow the leaderboards. Best is the highest score, then the earliest end, then the run id.
- A run without an end counts as ended once its open answer is older than the 15 s limit plus the 2 s grace.
  - A run with neither an end nor an open answer has not ended.
  - So a replay whose first question is never served hides the card until the next replay ends.
- An equal score never overtakes: the earlier end lists first on the quiz list, so the rival shares P's rank and lists below.
- A rival whose best run ended before P's latest run ended was already above at P's result. That is no news.
- A replay that ends clears the overtake: no rival best has ended after it yet.
- A hidden player has no visible run, so they never get a card and never appear on one.
- Among the overtakes on P's latest 3 shared quizzes, the card shows the one whose rival run ended last, then by run id.
- Per quiz, the named rival is the player whose overtaking best run ended last.

### Core interfaces

- The quiz core gains an `Overtake` value:
  - the quiz id;
  - the creator: the creator run's name, and whether P created the quiz;
  - the rival: the name from their best run on the quiz, and that run's score;
  - P's best score on the quiz.
- `PlayerSummary` gains `Overtaken`, nil for none.
- `Leaderboards.Player` fills it for every player with a run, including one without a world run.
- `Me` gains `Overtaken`. `Service.Me` copies it from the summary with the other summary fields.
- The core's in-memory store needs no change: its `Player` already returns an error, and no core test reads it.

### Query

- One sqlc query, `PlayerOvertaken`, joins the existing `quiz` block beside `PlayerSummary`.
- It reuses the leaderboards' ended rule and their late-after parameter.
- It reaches the player's runs through `runs_player_started` and a quiz's runs through `runs_quiz_score`.
- No migration is needed, so it does not depend on the question-kinds `000007` or the daily `000008`.
- Its cost grows with the player's own runs plus, on the three window quizzes, the runs scoring above the player's best.
- `GET /api/me` stays without a read limit, as today.

### API

`GET /api/me` gains `overtaken`, always present:

- `null` without a known player key, without a run, or without an overtake.
- Otherwise an object:
  - `quizId`: the quiz's public id;
  - `creator`: `{ name, own }`, the creator run's name and whether it is the requester's, as on `GET /api/quizzes/{id}`;
  - `rival`: `{ name, score }`, the rival's name and score from their best run on the quiz, as the quiz leaderboard shows them;
  - `ownScore`: the requester's best score on the quiz.
- `lastName`, `best`, `worldRank`, `worldBest` and `lastQuizId` stay as they are.
- The object holds only names and scores the quiz leaderboard already shows. No player id or key leaves the server.

### Frontend

- The play feature's `Me` schema gains `overtaken`. The fake server's unknown player answers `overtaken: null`.
- The returning home (screen 02) shows the card above the record while `overtaken` is set.
  - The first-visit home never shows it: a player with a run always has a `lastName`.
- The card is one link to `/q/<quizId>`, laid out as screen 02:
  - 18 px radius, 2 px `danger` border, a new `danger-surface` fill `#2B1F3F`;
  - a 40 px `danger` tile with an up-right arrow in `danger-ink`, `aria-hidden`;
  - the title at 17 px weight 800, the body at 15 px in `foreground-soft`, the action at 15 px weight 800 in `accent`;
  - contrast on `#2B1F3F`: `foreground` 14.2:1, `foreground-soft` 9.7:1, `accent` 10.0:1.
- The link's accessible name is its text in reading order: title, body, action.
- "Dein letztes Quiz" hides while it names the card's quiz, so one quiz gets one link.
- Home refetches `/api/me` on every visit, and a run's start and end invalidate it. So a replay clears the card on return.
- The card lives in the play feature beside home, which owns the `/api/me` query.
- The challenge page stays as it is. It shows "Dein Quiz" and Play on an own quiz, or the accept hold.

### Copy

| Key | de | en |
| --- | --- | --- |
| overtakenTitle | {name} hat dich überholt | {name} overtook you |
| overtakenBody | In {creator}s Quiz: {theirs} gegen deine {yours} | In {creator}'s quiz: {theirs} to your {yours} |
| overtakenBodyOwn | In deinem Quiz: {theirs} gegen deine {yours} | In your quiz: {theirs} to your {yours} |
| overtakenAction | Zurückholen | Win it back |

- `overtakenBodyOwn` applies while `creator.own` is true, following the challenge page's "Dein Quiz".
- The German `{creator}s` uses the existing genitive rule: "Jonas' Quiz", "Lenas Quiz".
- The strings join the play feature's `messages.ts`.

## Testing Decisions

Tests check what a player sees and what the API returns.

- Leaderboards integration test, beside `TestLeaderboard`, through `Leaderboards.Player` on the test board in a rolled-back transaction. One table of cases:
  - a rival's better best ended after P's latest run: an overtake with names, scores and `own`;
  - P with no creator run of their own, overtaken on a friend's quiz: an overtake;
  - a better best that ended before P's latest run ended: none;
  - an equal score ended later: none;
  - P's latest run still open, and an open rival run: none;
  - a hidden rival, a hidden P, and a hidden creator run: none;
  - an overtake on P's fourth-newest shared quiz: none; P's solo quizzes in between do not count;
  - a newer shared quiz whose creator run is hidden takes no slot: the older overtake still shows;
  - two overtakes: the later-ended rival run wins.
  - The board's run spec gains a start time, since "latest" orders by start.
- Contract test in the quiz domain's contract file, beside `TestMe`:
  - A creates a quiz and scores 1; B plays it and scores 2;
  - A's `/api/me` matches the new golden `me-overtaken`, with `creator.own` true;
  - B's `/api/me` has `overtaken` null;
  - A replays and scores 0: `overtaken` is null.
  - The existing `me` golden gains `"overtaken": null`.
- The frontend's golden parse test gains a `me-overtaken` row.
- Home feature tests over `FakeApi` and `renderRoute()`, as in the existing home tests:
  - the card's title, body and action, linking to `/q/<quizId>`;
  - the own-quiz body;
  - no card while `overtaken` is null;
  - "Dein letztes Quiz" hidden while it names the card's quiz.
- `Service.Me`: none, covered by the contract test; it copies the summary's value.
- `make e2e` and the smoke script: none. No route, header or cookie changes.

## Out of Scope

- A close button, and more than one card.
- Overtakes on the global leaderboard, such as a dropped world rank.
- Push, e-mail or any notice outside home.
- A gap pill counting to the rival's score. A challenge run still counts to the creator's score.

## Further Notes

- One person on two browsers is two players (D14). Their second browser can overtake the first and fill its card.
- Documents this PRD changes when it lands:

| Document | Change |
| --- | --- |
| `docs/UBIQUITOUS_LANGUAGE.md` | Shared quiz, Overtake and Overtaken card move from the follow-up table into the main table |
| `docs/prds/prd-redesign.md` | Out of Scope drops the overtaken card; the data table's `/api/me` row adds `overtaken` |
| `docs/redesign/screens.md` | Screen 02 item 1 describes the card instead of "absent until that PRD ships". Item 6 adds that the link hides while the card names its quiz |
| `docs/redesign/copy.md` | The four keys move from Follow-ups to Home |
| `docs/redesign/design-system.md` | The `danger-surface` token and an `OvertakenCard` component row |
