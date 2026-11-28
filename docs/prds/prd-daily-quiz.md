# PRD: Daily quiz

> Follow-up of the redesign; see [prd-redesign.md](prd-redesign.md). Screens: home (02) and leaderboard (13) in [docs/redesign/screens.md](../redesign/screens.md).
> It builds on the player key (decision D14).

## Problem Statement

The game gives no reason to come back tomorrow.
Every Play starts a fresh quiz, so two friends never play the same questions unless one sends a link.
There is no shared daily moment to compare or talk about.

## Solution

Every day there is one quiz for everyone: the daily quiz.
The returning home shows it as a card with the date.
Each player key gets one try per day, and the server enforces it.
The day's quiz has its own board, the "Heute" tab of the leaderboard page.
Sharing a daily run sends the date and the link, so friends play the same quiz that day.

## User Stories

- As a player, I want one quiz per day that everyone plays, so that I can compare myself with everyone today.
- As a player, I want to see on home whether I already played today, so that I know if my try is used.
- As a player on a phone, I want the daily start to need a hold, so that a slip does not spend my only try.
- As a player, I want today's leaderboard, so that I see where I stand among today's players.
- As a player, I want to share my daily run with the date, so that friends play the same quiz today.
- As a player who already played today, I want my daily rank instead of the start, so that I'm not invited to a try I don't have.
- As a player, I want everyone limited to one try, so that the daily board compares first attempts.
- As a friend opening a shared daily link, I want to see which day's quiz it is and the board, so that I know what I'm joining.

## Implementation Decisions

### Approach

How the day's quiz comes into being:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| A quiz without a creator run, created by the day's first daily start and linked to the date | Medium | The quiz lookup can no longer find a quiz through its creator run | High | **Yes** |
| A scheduled step creates the quiz at midnight | Medium | A timer in the backend; a missed tick leaves a day without a quiz | High | No |
| A system run as the creator | Low | A fake player and run on the boards, in `best` and in stats | Medium | No |
| Questions from a seed per date | Low | Breaks D09 (stored questions); a data update would change past days | Low | No |

How one try per player key holds under concurrent starts:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| A unique partial index on runs marked as a day's try; the second insert fails | Low | None: the database refuses the race, as `runs_one_creator` does for creators | High | **Yes** |
| Check the player's runs, then insert, under a lock on the day's row | Medium | Serializes every daily start of the day | High | No |
| Check, then insert, without a lock | Low | A double tap or two tabs start two tries | High | No |

Where the code lives:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| Inside the `quiz` domain: its ports, its sqlc block and its handler grow | Low | The quiz core grows by one use case | High | **Yes** |
| A new `daily` domain | High | It must create runs and read quiz boards, whose queries D06 keeps inside `quiz` | Medium | No |

How the home card starts the try:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| The `HoldButton` mechanics: a 400 ms hold on touch and pen, at once with a mouse or key | Low | One more hold surface for the device matrix | High | **Yes** |
| A plain press, like Play | Low | A slip of the thumb spends the day's only try | High | No |
| A link to the daily quiz's challenge page, which accepts with a hold | Medium | No quiz id exists before the first start, so `GET /api/daily` would have to create quizzes | Medium | No |

### Domain

- A daily quiz is an ordinary quiz plus a date. Its questions follow every rule of [game-rules.md](../game-rules.md) and are stored as for any quiz (D09).
- Its runs get the server-sent level and the learning card like any run.
- It has no creator run. So it is playable at once: no start waits with `quiz_in_progress`.
- Its runs are not creator runs, so they never count on the global leaderboard. Their result has no `globalRank`.
- A daily run counts towards the personal best (`best`), as every ended run does.
- The day is the calendar day in Europe/Berlin, read from the core's `Clock` port.
  - The core embeds the Go time zone database. The runtime image is Alpine without `tzdata`.
- One try per player key per day:
  - A run that starts on a daily quiz on its day is that player's try.
  - Both routes count: the daily start and the quiz id.
  - A second try is refused with a new core error, `ErrDailyPlayed`.
  - A run started before midnight stays the try of its day, however long it plays.
  - A visitor without a player key gets one when the start succeeds, as with any start.
- During its day, every run on the quiz is a first try. So the daily board compares first attempts.
- After its day, the quiz plays like a challenge link without a creator. Later runs join its quiz leaderboard.

### Core interfaces

- `Leaderboards.Creator` becomes `Leaderboards.QuizHead`, because it now returns more than the creator.
  - It finds a quiz through `quizzes`, not through its creator run.
  - It returns the creator view (nil when hidden or absent) and the quiz's date (nil for an ordinary quiz).
  - Only a missing quiz row is `ErrQuizNotFound`; a quiz without a creator run is found.
- `Service` gains a daily start and a daily read. `Start` on a quiz id marks the run as the try on the quiz's day.
- `Repository` gains the daily start in one transaction:
  - it reads the day's quiz, or creates the quiz and its date row;
  - a concurrent first start that loses the date's unique key rolls back and joins the winner's quiz;
  - it inserts the run marked as the try; the try index's unique violation maps to `ErrDailyPlayed`.
- `Repository`'s plain run insert stores the try mark. Its unique violation on the try index also maps to `ErrDailyPlayed`.
- `Leaderboards` gains the day's read: the quiz id, its top 100 through the quiz-list query, and the requester's try.
  - The try comes from a lookup by quiz and player over the try index, which gives its id and score.
  - Its rank comes from the existing run-ranks query, so an open try ranks by its current score.
- `Challenge` gains the date and `played`: whether the date is today and the requester's player has a run on the quiz.

### Schema

- Migration 000008, after the question-kinds lane's 000007. It is forward-only and wrapped in a transaction.
- Table `daily_quizzes`: `day date PRIMARY KEY`, `quiz_id uuid NOT NULL UNIQUE REFERENCES quizzes`.
- Column `runs.daily_try boolean NOT NULL DEFAULT false`: true for a run started on a daily quiz on its day.
- `CHECK (NOT (creator AND daily_try))` on `runs`.
- A unique partial index on runs over quiz and player, limited to tries.
- The queries join the quiz domain's existing sqlc block.

### API

- `POST /api/runs` with `{ name, daily: true }` starts today's try and answers 201 `{ runId, quizId }`.
  - It creates the day's quiz when none exists. Concurrent first starts produce one quiz.
  - A second try by the same player key that day answers 409 `daily_played`.
  - `daily: true` together with `quizId` answers 400 `invalid_json`.
  - The start rate limit applies.
- `POST /api/runs` with a daily quiz's `quizId`:
  - on its day, the run is the player's try, and a used try answers 409 `daily_played`;
  - after its day, it starts an ordinary run.
- `GET /api/daily` is read-only. It never creates a quiz or a player.
  - Body: `{ date, quizId, top, try }`.
  - `date` is today in Europe/Berlin as `YYYY-MM-DD`.
  - `quizId` is null before the day's first start; `top` is then empty.
  - `top` holds today's quiz leaderboard entries, with the `own` flag from the player key as on every board.
  - `try` is `{ rank, score }` of the requester's try, null without one. Home reads its rank and score here, even outside the top 100.
  - The name `try` keeps it apart from the entries' boolean `own`.
  - The leaderboard read limit applies.
- `GET /api/quizzes/{id}` gains `daily`:
  - `null` for an ordinary quiz, so `creator: null` alone still means a hidden creator run;
  - `{ date, played }` for a daily quiz, whose `creator` is always null.
- `GET /api/me` gains no field. `lastQuizId` can name a daily quiz; `best` counts daily runs; `worldRank` and `worldBest` never do.
- `GET /api/runs/{id}` stays as it is. A daily run's `quizRank` is its daily rank, and its `globalRank` is null.

### Frontend

Home, returning player (screen 02):

- The daily card sits between the record and "Dein letztes Quiz" (`lastQuiz`). The first-visit home (01) has none: its one job is a name and a start.
- `lastQuiz` is hidden while `lastQuizId` names today's daily quiz, because the card links there.
- The card: a `surface` card at least 56 px tall with a 52 px `surface-2` date tile, the month in `warning` above the day.
- Before the try (`try` null): `dailyTitle`, `dailyBody` and a chevron.
  - It starts with `{ name, daily: true }` under the name Play would use, through the `HoldButton` mechanics.
  - On a coarse pointer its accessible name ends with `holdToStart`.
- After the try: `dailyPlayed` with `try.rank` and `try.score`. It links to `/q/<quizId>`.
- A 409 `daily_played` shows `errors.daily_played` and refetches the day.
- Any other start error shows under the card through `playError`.
- A failing `GET /api/daily` hides the card.
- Starting or finishing a daily run invalidates the day's query, as both already invalidate `me`.

Leaderboard (screen 13):

- Tabs in order: Weltweit, Heute, Letztes Quiz. Heute is always present; the world tab stays the default.
- Letztes Quiz is absent while `lastQuizId` names today's daily quiz, because Heute shows the same board.
- Heute shows `dailyHead` with the date and the board of `GET /api/daily`. An empty board shows the existing `empty` text.
- The own row is highlighted in place.
- When `top` has no own row and `try` is set, a row is pinned from `try`, without the Play button. An open try is such a case, as `top` lists only ended runs.
- Letztes Quiz on a daily quiz shows `dailyHead` with its date as the sub line.

Challenge page, the states the daily quiz adds:

| State | When | Shows |
| --- | --- | --- |
| Daily, open | `daily` set, `played` false | `dailyHead` with the date, the quiz leaderboard with the empty "Du" slot, name and hold to accept |
| Daily, played | `daily.played` | `dailyHead` with the date and the quiz leaderboard, without the accept |

- The waiting and own-quiz states never apply: a daily quiz has no creator.
- The creator-hidden state applies only when `daily` is null.

Play and result:

- A daily run's gap pill counts to the own `best`: with `creator` null, it is no challenge run.
- Its result uses the own-run rows 5 to 10 of the redesign's result table, or row 1 when completed.
- A run on a daily quiz shares `shareDaily` with its date in place of `shareText`.

Copy:

- The strings come from the Follow-ups section of [copy.md](../redesign/copy.md#follow-ups), in German and English.
- `dailyTitle`, `dailyBody`, `dailyPlayed`, `shareDaily` and `errors.daily_played` go into the play feature's `messages.ts`.
- `tabToday` and `dailyHead` go into the leaderboard's. The challenge page reads `dailyHead` there, as it already reads the leaderboard's messages.
- Dates and the tile's month follow the date format of copy.md: `Intl.DateTimeFormat` with `timeZone: "UTC"` over the plain date.

## Testing Decisions

Tests check external behaviour: what the API returns and what a player sees.

Backend:

- A table test of the Berlin day, a pure function:
  - one second before and at midnight in winter (23:00Z) and in summer (22:00Z);
  - the midnights around both 2027 switches, 28 March and 31 October.
- `service_test.go`, on the memory fake and `fixedClock`:
  - the day's first daily start creates the quiz; another player's start that day joins it;
  - the next Berlin day gets a new quiz;
  - a start by quiz id on the quiz's day stores its run as the try; after its day, the run is no try;
  - a daily quiz is playable at once.
  - Refused tries are left to the repository and contract tests: on the fake they would test the fake's copy of the index.
- `repository_integration_test.go`, prior art `TestAddQuestionRace`:
  - two players' concurrent first starts produce one quiz;
  - one player's two concurrent tries produce one run and one `ErrDailyPlayed`;
  - each test uses a random far-future day, because integration tests never truncate.
- `internal/contract/quiz_integration_test.go`, the quiz domain's contract file:
  - `GET /api/daily` for a fresh client, then after its try ends: `try` null, then set;
  - the 409 `daily_played` through both start routes;
  - a daily run's `GET /api/runs/{id}` result has `globalRank` null and `quizRank` its daily rank;
  - `daily` and `creator: null` on the challenge endpoint, `played` true for the player and false for another client;
  - goldens `daily.json` and `challenge-daily.json`; `challenge.json` and `challenge-hidden.json` gain `"daily": null`;
  - `date` joins the golden pins.
  - The contract harness runs on the real clock and a database it never truncates, so every run that day shares one daily quiz.
  - So the `daily.json` edit keeps only the own entry and sets its `rank` and `try.rank` to 1.
  - The leaderboard golden fixes its first row the same way.
- `TestReadRateLimit` adds `/api/daily` to the paths that share one read bucket.

Frontend:

- `api-contract.test.ts` parses the new goldens with the schemas.
- `home-page.test.tsx` with `FakeApi`:
  - the card before the try sits above `lastQuiz`, and its start sends `{ name, daily: true }`;
  - a touch released before 400 ms starts nothing;
  - the card after the try shows the rank and links to the quiz, and `lastQuiz` is hidden while it names that quiz;
  - a 409 shows the `daily_played` text, and a `rate_limited` start shows its `playError` text;
  - a failing `GET /api/daily` and the first-visit home show no card.
- `leaderboard-page.test.tsx`:
  - the Heute tab with its sub line and board;
  - an own try missing from `top` is pinned;
  - Letztes Quiz is absent while it names today's quiz and shows `dailyHead` for a past day's quiz.
- `challenge-page.test.tsx`: the daily open and played states; the creator-hidden state stays as it is.
- `share-text.test.ts`: `shareDaily` in both languages.
- `scripts/smoke.sh` gains one check: `GET /api/daily` answers a `YYYY-MM-DD` date and `try` null for the smoke player.

## Out of Scope

- Enforcing one try per person beyond the player key. Clearing cookies gives a new key and a new try.
- A daily head or subline on the result screen; a daily run uses the own-run rows.
- Streaks of days played, calendars and archives of past days.
- Days in any time zone but Europe/Berlin.
- Notifications when a new day starts.

## Further Notes

Documents this PRD changes when it lands:

| Document | Change |
| --- | --- |
| `docs/game-rules.md` | A "Daily quiz" section. "Starting from the home page creates a fresh quiz" gains: the daily start does not, and a daily quiz has no creator. "The challenge link shows the creator's name and score" gains: a daily quiz shows its date instead. The Global row becomes "Creator runs; challenge and daily runs do not count here" |
| `docs/UBIQUITOUS_LANGUAGE.md` | Daily quiz, Daily try and Daily leaderboard move from the follow-up table into the main table. Creator: a daily quiz has none, though a run created it |
| `docs/prds/prd-rebuild.md` | The API table gains `GET /daily` and the daily start; `GET /quizzes/{id}` gains `daily`. The `/q/:quizId` texts cover a quiz without a creator. The leaderboard route shows three tabs |
| `docs/prds/prd-redesign.md` | The leaderboard tabs and Out of Scope drop the daily quiz |
| `docs/redesign/screens.md`, `copy.md`, `design-system.md` | Notes 02.3 and 13 describe the card and tab; the daily strings leave Follow-ups; a `DailyCard` row |
| `database/stats.sql` | Daily players per day; the challenge share counts only runs that are neither creator nor daily try |
