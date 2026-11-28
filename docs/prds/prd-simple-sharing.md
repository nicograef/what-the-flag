# PRD: Simple sharing

## Problem Statement

Sharing today sends a quiz: a stored question sequence that every friend replays.
Around it grew a second game: quiz leaderboards, a waiting page, head-to-head results, won and tied heads.
A friend who follows a link waits while the sharer still plays. Their run then misses the world leaderboard.
The result screen explains that with a note and an extra button.
"Letztes Quiz" on home and on the leaderboard leads back into that second game.

The owner ruled that this is feature creep. A player wants one thing from a share: show off a score and dare friends.
A friend wants to see who dares them and start at once.

## Solution

Every run is its own game with freshly drawn questions. Only the global leaderboard remains, one entry per player.

A finished run's share sends the player's name, the score, one daring line and a link.
The link opens a share page: "Nico fordert dich heraus", the score 27 and "Schaffst du 28?".
One button starts a fresh, independent run. Every run counts on the global leaderboard.

The link carries a public share id, never the run's private id.
It shows the name and score only of an ended run the owner has not hidden.
A hidden, unknown or unfinished run's link still opens the page, without a name, and the button still starts a run.

## User Stories

- As a player, I want to share my name and score with a daring line, so that friends feel challenged.
- As a player, I want the share sheet to say what the link shows, so that sharing feels safe.
- As a player, I want every run to count on the world leaderboard, so that no run is wasted.
- As a player, I want the result to compare me with my own record only, so that it never needs another player's run.
- As a friend who gets a link, I want to see who dares me and with what score, so that I know my target.
- As a friend who gets a link, I want to start at once, so that I never wait for the sharer.
- As a friend whose run beat the sharer, I want to share my own score, so that the dare goes back.
- As the owner, I want a hide to stop the player's existing share links from naming them, so that the site stops repeating a reported name.
- As the owner, I want to hide a player from a reported share link, so that I need no run id.
- As the owner, I want `make stats` to count runs started from share links, so that I see whether sharing works.
- As the owner, I want a forged link never to show a made-up name or score, so that the site never vouches for it.

## Implementation Decisions

### What goes

| Piece | Where it lives today |
| --- | --- |
| Quizzes and their public quiz id | Schema, domain, start response, run state |
| Starting a run on someone else's quiz | Run start with a quiz id; the in-progress refusal; the name form's quiz id, which becomes the share flag |
| The challenge page with waiting, playable, creator-hidden and own-quiz states | Route `/q/:quizId`, challenge endpoint, the rank row's boxed variant |
| Quiz leaderboards and the quiz rank | The quiz tab, `quizRank` in the result |
| The creator flag and `creator.own` | Schema, domain, challenge response, the creator condition of the global index |
| Head-to-head, won, tied and behind heads; challenge note; "tell the creator"; "own game for the world" | Result screen |
| The gap pill's creator target and its toast | Play screen, the gap target's creator kind |
| "Letztes Quiz" and `lastQuizId` | Home, leaderboard tab, `/api/me` |
| The German genitive helper | Only `subLastQuiz`, `quizRankLine` and `shareTextWon` use it |
| The challenge share of `make stats` | Owner statistics |
| The run strip: its cells, its blocks and the level line | Share text, the only place that shows it |

Queries that change or go:

| Query | After |
| --- | --- |
| `GlobalTop`, `PlayerWorldRun` | Lose the creator condition |
| `RunRanks` | Loses `quiz_rank`; its global rank counts every visible ended run |
| `PlayerSummary` | Loses `last_quiz_id` |
| `QuizTop`, `CreatorRun`, `CreateQuiz` | Go |
| `GetQuestion`, `InsertQuestion`, `ListQuestions` | Keyed by run instead of quiz |

### Data model

How a run holds its questions:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| Keep quizzes, one per run | Low: start always creates a quiz | A table, an id and a creator flag that mean nothing | High | No |
| Questions keyed by run and position, quizzes dropped | Medium: repository, queries, stats | One migration rewrites the play tables | Medium | **Yes** |
| Question columns on the answer row | Medium: the unit of work buffers an added question until it writes the answer row | Low: question and answer rows are 1:1 per run | Low | No: the run question table keeps today's repository shape, only its key changes |

- A run question has the run, a position, the type, the target, the prompt, four options and the correct index.
  It keeps the type and prompt checks of today's quiz questions.
- Questions are still drawn when the run first reaches a position, then stored.
  A reload shows the same question, and `make stats` still reads misses per question.
- The locked run row serialises its questions. The insert race between two runs of one quiz is gone, and so is its handling.
- "No country is the target twice" now holds per run.
- A run gains a share id: a random UUID, unique, drawn at start like the run id.
- A run gains `from_share`: true for a run started from a share page. Only `make stats` reads it.
- A run loses its quiz id and its creator flag. The global index covers every visible run, not only creator runs.

How the schema gets there:

| Approach | Effort | Risk | Pick |
| --- | --- | --- | --- |
| Expand and contract across two releases | High | Two deploys for staging data nobody relies on | No |
| Migration 000008 truncates every play table, as 000006 did | Low | Loses the beta's miss and lure statistics | No |
| Migration 000008 copies each run's served questions from its quiz, then drops quizzes | Low: one insert-select | A run keeps only its served positions, which is all it needs | **Yes** |

- 000008 copies the question of every served position of every run. Every served position has a stored question today.
- It backfills a share id for every run and sets `from_share` for every run that was not its quiz's creator.
- It drops the creator index, the quiz score index, the quiz id, the creator flag, the quiz questions and the quizzes.
- It recreates the global index on score and player over every visible run, without the creator condition.
- Prod is staging with throwaway data, so the old backend needs no compatibility while the deploy runs.

### Domain

- A run start takes a name and whether it came from a share page. It returns the run id only.
- `ErrQuizNotFound` and `ErrQuizInProgress` go. `ErrShareNotFound` joins the core's errors.
- The repository creates a run in one insert. Its unit of work reads and adds questions of the locked run.
- The read-only store loses the quiz list and the creator lookup.
- Its rank lookup returns one global rank for any run: one more than the players with a better visible ended run.
- The player summary loses the latest quiz. Its world run is the player's best visible ended run of any kind.
- The read-only store gains a share lookup: share id in, the run's name and score out.
  It answers only for a run with an end and without the hidden flag.
- An end written to the run row suffices for the share lookup.
  A share id first reaches the player in a finished state, and that read writes the end before it answers.
- The service gains a share use case over that lookup. An absent run is `ErrShareNotFound`.

### HTTP contract

| Route | After |
| --- | --- |
| `POST /api/runs` | Body `{ name, fromShare? }`; 201 `{ runId }`. A `quizId` field fails strict decoding with 400 |
| `GET /api/runs/{id}` | No `quizId`. The result drops `quizRank`, gains `shareId`, and its `globalRank` is never null |
| `POST /api/runs/{id}/answers` | Unchanged |
| `GET /api/shares/{id}` | 200 `{ name, score }`; else 404 `share_not_found` |
| `GET /api/quizzes/{id}` | Gone; the backend's `/api/` catch-all answers 404 |
| `GET /api/leaderboard` | Same shape; ranks every visible ended run, best per player |
| `GET /api/me` | `{ lastName, best, worldRank, worldBest }`; `lastQuizId` goes |

- `share_not_found` answers an unparsable, unknown, hidden or unfinished share alike. A hidden run looks like none.
- The share route never reads or sets the player cookie. Its response holds no player key, run id or `own` flag.
- It takes a token from the per-address read buckets, as the leaderboard does. The refusal text names reads in general.
- `fromShare` is a client claim and forgeable. It feeds one statistic and changes no rule, so no check guards it.
- `shareId` sits in the result because only the result offers sharing. A playing run's state never carries it.
- The goldens change with the contract: start, me, run states and leaderboard. A share golden replaces both challenge goldens.

### Share link

How the sharer's name and score reach the visitor:

| Approach | Privacy | Forgery | Owner hide | Link preview | Simplicity | Pick |
| --- | --- | --- | --- | --- | --- | --- |
| Public share id per run, resolved by the server | Shows only name and score | Impossible: the server reads the run | Immediate: the lookup skips hidden runs | The server can render tags from the lookup later | One column, one route | **Yes** |
| Name and score in the URL query | Shows nothing private | Anyone writes any name and score on the site's page | Impossible: the link carries its text | A personal preview would print any text an attacker chooses | No backend | No |
| Signed name and score in the URL | Shows nothing private | Impossible | Needs a blocklist of signatures | Same as the share id | A secret to manage and rotate | No |
| The run id in the link | Hands out the run's only credential | Impossible | Immediate | As the share id | No new column | No: anyone could answer the run's open question |

Format of the share id:

| Approach | Effort | Risk | Pick |
| --- | --- | --- | --- |
| UUID, like run ids | Low: existing parsing and 404 mapping | A link of 36 id characters | **Yes** |
| A short random token | Medium: a generator, a format check, collision handling | A new id format for a shorter link | No |

- The link is `/s/<shareId>` on the page's origin. `/q/` links of earlier releases answer the SPA's not-found page.
- Unknown paths already fall back to the SPA shell at the edge, so the edge needs no change.
- The site keeps its static Open Graph tags for every page, the share page included.
  The share text already carries the name, the score and the dare, so a chat shows them without a personal preview.

### Share page

- Route `/s/:shareId`, with the 56 px header and the data credit line, like home.
- With a found share it shows, from top:
  - `challengedBy` with the name in `accent`;
  - the score medallion with `inARow`;
  - `target` with min(score + 1, 197);
  - the name form, then one button that starts a run.
- The button is a `HoldButton` labelled `holdToAccept` or `accept`, as screen 10's accept.
  A known `lastName` replaces the field with `playingAs` and `changeName`, as on home.
- Without a found share it shows home's `headline` and the button labelled `holdToStart` or `start`.
  A 404 and any other failed lookup render alike, so the page never blocks a start.
- While the lookup loads, the head holds its space empty. The button works at once: a start never needs the share.
- The start sends `fromShare: true`, then opens `/play/<runId>`. The run is an ordinary run in every other respect.
- The page has no leaderboard, no waiting state, no polling and no own-run state.
- A feature of its own holds the page, its API function and its messages. The challenge feature goes.

### Result screen

The result shows the first row whose condition holds. `gap` and "near" keep their definitions.

| # | Condition | Head | Subline | Sections, in order | Primary | Secondary |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | End reason `completed` | `headCompleted` | `scoreLine` | 197 gold squares | `shareCompleted` | `playAgain` |
| 2 | `best.isNew` and `best.previous` null | `headFirst` | `scoreLine` | learning card | `shareRecord` | `playAgain` |
| 3 | `best.isNew` | `headRecord` | `recordLine` | learning card | `shareRecord` | `playAgain` |
| 4 | Score equals `best.previous` | `headTied` | `scoreLine` | learning card, gap bar | `playAgain` | `shareRun` |
| 5 | Near | `headNearMiss` | `scoreLine` | learning card, gap bar | `playAgain` | `shareRun` |
| 6 | End reason `timeout` | `headTimeout` | `scoreLine` | learning card | `playAgain` | `shareRun` |
| 7 | Otherwise | `headOver` | `scoreLine` | learning card | `playAgain` | `shareRun` |

- These are today's own-run rows. They now cover every run, a run from a share page included.
- `scoreLine` and `recordLine` always append the world rank, as every finished run has one.
- The result no longer waits for a quiz read, so it renders on the run state alone.
- The play screen's gap pill counts only to the own record. A first run shows no pill, as today.
- A score of 0 shows no share action, as today. Its share id exists but never reaches a share text.

Alternatives for a run started from a share page:

| Approach | Effort | Risk | Pick |
| --- | --- | --- | --- |
| The own-run rows, nothing about the sharer | Low: rows only go | A friend who beat the sharer sees no "you won" | **Yes**: the ruling removes won and tied heads |
| Carry the sharer's score into the run in the browser and compare | Medium | Rebuilds head-to-head through a side door | No |

### Share sheet and share text

- The sheet keeps its layout, its static `og.png` preview and its two actions.
- `sheetBody` says what the link shows and that a friend plays a game of their own.
- The share text is the name, the score, the daring line and the link. It names no question, option, country, level or strip.
- One text serves every share action. A completed run's 197 says enough.
- The run strip goes entirely, as the share text is the only place that shows it.

### Copy

New or changed keys:

| Key | de | en |
| --- | --- | --- |
| shareText | {name} schafft {n} in Folge bei What The Flag. Und du?\n{url} | {name} got {n} in a row on What The Flag. Can you beat that?\n{url} |
| sheetBody | Der Link zeigt deinen Namen und dein Ergebnis. Wer ihn öffnet, startet ein eigenes Spiel. | The link shows your name and score. Whoever opens it starts a game of their own. |
| challengedBy | {name} fordert dich heraus | {name} challenges you |
| inARow | in Folge | in a row |
| target | Eigenes Spiel, gleiche Regeln. Schaffst du {n}? | Your own game, same rules. Can you get {n}? |
| subWorld | Bestes Spiel je Spieler, aller Zeiten | Each player's best game, all time |

- `challengedBy` and `inARow` keep their text. They move with the share page.
- `target`'s `{n}` is min(score + 1, 197). No run scores more than the 197 pool countries.
- The share page reuses `headline`, `namePublic`, `playingAs`, `changeName`, `holdToAccept`, `accept`, `holdToStart` and `start`.
- `sheetTitle` "Fordere jemanden heraus" and `shareRun` "Wer schafft mehr als {n}?" stay.

Keys that go:

| Area | Keys |
| --- | --- |
| Home | `lastQuiz` |
| Play | `creatorIn`, `creatorTied`, `creatorBeaten`, `toastCreator` |
| Result | `headBehind`, `wonTitle`, `tiedTitle`, `headToHead`, `quizRankLine`, `recordBadge`, `recordBadgeFirst`, `challengeNote`, `tellCreator`, `ownGameWorld` |
| Share | `shareTextWon` |
| Challenge | `you`, `waitingTitle`, `waitingBody`, `waitingName`, `waitingButton`, `waitingOwnGame`, `unlocked`, `ownQuizTitle`, `ownQuizBody` |
| Leaderboard | `tabWorld`, `tabLastQuiz`, `subLastQuiz`, `subOwnQuiz` |
| Errors | `quiz_not_found`, `quiz_in_progress` |

- `share_not_found` gets no user text: the share page renders it as a state, never as an error.

### Leaderboard

- One board: the global top 100, one row per player with their best visible ended run.
- No tabs. The shared `Tabs` component goes, as no other screen uses it.
- The podium, the own row in place and the pinned own row from `/api/me` stay.

### Owner tools

- `make hide` and `make prod-hide` take `RUN=<uuid>` as a run id or a share id.
  A reported share link then suffices to hide its player. The help text and the unknown-id error name both ids.
- The hide marks hidden every run the player has at that moment. Links of those runs stop naming them at the next lookup.
- A run the player starts after the hide is visible again, as on the leaderboard today. Its link names them.
- `make stats` reads questions by run and position. Its challenge share becomes the share-start share: runs with `from_share`.

What a hide covers:

| Approach | Effort | Risk | Pick |
| --- | --- | --- | --- |
| The player's existing runs, as today | None | The owner hides again after a new run | **Yes**: the ruling cuts scope, and the limit already holds for the leaderboard |
| A player hidden flag that the share lookup and the leaderboards read | Medium: a column, the hide, every ranking query | A second hide state beside the run's | No: player-level moderation is a separate decision |

### Decisions to record

- D09 gets `replaced by D17`.
- D17: questions are drawn when first served and stored per run; stored questions show where people fail.
- D18: a share link carries a public share id the server resolves, never the run id or the name and score.
  The server then owns forgery, hiding and any personal preview.

## Testing Decisions

- Contract cases in the quiz domain's contract test file replace `TestChallenge`:
  - an ended run's share id answers 200 with its name and score, pinned by the share golden;
  - after `make hide`'s update, the same id answers 404 `share_not_found`;
  - an unparsable id, an unknown id and a playing run's share id, read from the database, answer 404;
  - with a known player's cookie, the share response carries no `Set-Cookie`.
- The start case with `fromShare: true` reads the run's `from_share` from the database. Nothing else would notice a dropped flag.
- `TestRun`'s finished golden pins `shareId` and a non-null `globalRank`; the start and me goldens pin the shrunk shapes.
- Leaderboard integration tests: a player's second run counts on the global list, and a hidden run counts nowhere.
  This flips the old rule that only creator runs count.
- The quiz-creation atomicity test and the question insert race test go with the code they pin.
- The schema test that stores every question type keeps running against the run question table.
- Migration 000008: none in the gate. It runs once on staging data; `make e2e` applies every migration to an empty database.
  Before the deploy, it runs once on a dev database with runs from both start routes; `make stats` must still list their misses.
- Frontend feature tests with `FakeApi` and `renderRoute()`:
  - the share page with a found share shows name, score and the score plus one;
  - a found share of 197 dares 197;
  - a 404 shows the headline and a start;
  - the start posts `fromShare: true` and opens the play route.
- The result-head unit table shrinks to the seven rows. The share text unit test pins name, score and link, and no option text.
- The frontend's golden contract test parses the share golden with the share schema.
- Fixtures follow the contract, with no test of their own:
  - the fake run and `FakeApi` defaults lose `quizId`, `quizRank` and `lastQuizId`;
  - the golden test's `quizId` placeholder becomes a `shareId` placeholder;
  - the read rate limit test's second path becomes `/api/shares/`;
  - the core's in-memory repository keys questions by run.
- `scripts/smoke.sh` ends its run, because a playing run has no share:
  - after the first question, it answers `{"position":0,"option":null}`, which ends the run by timeout at once;
  - the run state's `result.shareId` answers `GET /api/shares/<id>` with `{"name":"smoke","score":0}`;
  - the `me` check drops `lastQuizId`; the challenge check goes;
  - the `spa` check reads `/s/<shareId>` instead of `/q/<quizId>`;
  - the header comment lists the new checks.

## Out of Scope

- Personal link previews for share links. The share text carries the name, score and dare; a preview would add an edge template and a meta route.
- A player-level hide that also covers the player's later runs.
- The story image: its PRD follows the same ruling.
- Telling a sharer that a friend played or beat them.
- Redirects for `/q/` links of earlier releases.
- Per-share statistics beyond the share-start share.
- A shorter share id.

## Further Notes

- The `from_share` flag is the only link from a run to sharing. It carries no share id, so runs stay unlinked.
- The share id reveals what the leaderboard can show anyway: a name and a score. A guessed id gains nothing.
- A share text already sent names the player in the chat. A hide stops only the page from repeating it; the page refetches the share on every open.

Documents this PRD changes when it lands:

| Document | Change |
| --- | --- |
| `docs/game-rules.md` | Runs: "a run is one player's pass through freshly drawn questions". "Quizzes" becomes "Sharing": a share link shows an ended, visible run's name and score and starts a fresh run. No country repeats in one run. Leaderboards: one global board over every visible ended run; a finished run shows its player's global rank |
| `docs/UBIQUITOUS_LANGUAGE.md` | The glossary changes below |
| `docs/decisions.md` | D09 gets `replaced by D17`; D17 and D18 join |
| `docs/prds/prd-rebuild.md` | Solution, user stories, the question-storage approach, domain modules, game-rule notes, Sharing, HTTP contract, Frontend routes, abuse protection and stats |
| `docs/prds/prd-redesign.md` | Solution, challenged-visitor stories, data sources, header table, routes, hold, gap pill, result table, Sharing, Challenge page, Leaderboard, tests and follow-ups |
| `docs/redesign/screens.md` | Flows and 08 change; 09, 11 and 12 go; 10 becomes the share page; 13 has no tabs |
| `docs/redesign/copy.md` | The copy section above; Challenge becomes Share page |
| `docs/redesign/design-system.md` | `GapPill` without creator variants; `Toast` without "creator passed"; `Tabs` goes |
| `docs/redesign/README.md` | Component table: `Tabs`, challenge states and leaderboard tabs go; the share page joins |
| `docs/redesign/analysis.md` | The challenge loop and its fixes describe the share loop |
| `docs/redesign/` prototypes | F-Waiting, F-Won, F-LinkPreview and F-Challenge go; F-SharePage shows the share page; F-Home drops the overtaken and daily cards; F-Leaderboard drops its tabs; F-Share shows the new share text |
| `docs/redesign/` screenshots | Every image and annotated copy follows its prototype; a deleted prototype takes its images with it |
| `docs/redesign/tools` | The annotations drop their notes on challenge, waiting, won, the link preview and tabs; the capture script drops its `lastQuizId`, `quizId`, `quizRank` and `ownQuiz` fixtures |
| `docs/README.md` | game-rules row drops "quizzes" |
| `AGENTS.md` | Nothing: no rule names quizzes |

Glossary changes:

- Quiz, Creator, Challenge link, Quiz leaderboard and Run strip go.
- Run becomes "One visitor's pass through freshly drawn questions, until the first wrong or late answer; its id is private".
- Global leaderboard becomes "The top 100 players of all time, each with their best visible ended run".
- New rows:

| Term | Definition | Avoid |
| --- | --- | --- |
| Share id | A run's public id, which a share link carries instead of the private run id. | public run id, quiz id |
| Share link | The public link `/s/<shareId>` that a share sends. | challenge link, invite |
| Share page | The page a share link opens: the sharer's name and score, then a start of a fresh run. | challenge page, lobby |
