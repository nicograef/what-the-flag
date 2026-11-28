# Plan: Simple sharing

> Source PRD: docs/prds/prd-simple-sharing.md. This plan lands before every other open plan; they are written against the code it leaves.

## Goal

Every run is its own game with freshly drawn questions, and every visible ended run counts on the one global leaderboard.
A share sends the player's name, score, a daring line and the link `/s/<shareId>`.
The link opens a share page that names the sharer and the score, or shows home's headline, and starts a fresh, independent run.
Quizzes, the challenge page, quiz leaderboards, head-to-head results, `lastQuizId` and the run strip are gone.

## Architectural decisions

- **Schema**: migration `database/migrations/000008_run_questions.up.sql`, one `BEGIN; … COMMIT;`, forward-only:
  1. `run_questions`: `run_id uuid REFERENCES runs`, `position smallint CHECK (position >= 0)`, `type text NOT NULL`, `target text NOT NULL`, `prompt text NULL`, `options text[] NOT NULL CHECK (cardinality(options) = 4)`, `correct_index smallint NOT NULL CHECK (correct_index BETWEEN 0 AND 3)`, `PRIMARY KEY (run_id, position)`.
     Named constraints `run_questions_type_check` (the 29 type ids of 000007) and `run_questions_prompt_check` (000007's prompt rule), so a later type migration drops and re-adds them by name.
  2. `INSERT INTO run_questions SELECT …` joins `run_answers` to `runs` and `quiz_questions` on the run's quiz and the answer's position: every served position of every run.
  3. `runs.share_id uuid NOT NULL UNIQUE DEFAULT gen_random_uuid()`; the volatile default backfills each row with its own id.
  4. `runs.from_share boolean NOT NULL DEFAULT false`, then `UPDATE runs SET from_share = true WHERE NOT creator`.
  5. Drop `runs_one_creator`, `runs_quiz_score` and `runs_global_player_score`; drop `runs.quiz_id` and `runs.creator`; drop `quiz_questions` and `quizzes`.
  6. `CREATE INDEX runs_global_player_score ON runs (score DESC, player_id) WHERE NOT hidden`.
- **Queries** in `backend/sqlc/queries/quiz.sql`:
  - `CreateRun` inserts `id, share_id, player_id, name, from_share, started_at`; `LockRun` selects `share_id` and `from_share` and no quiz or creator, so a loaded `Run` matches its row.
  - `GetQuestion`, `InsertQuestion`, `ListQuestions` key on `run_id`. `InsertQuestion` loses `ON CONFLICT`: the locked run serialises its positions, so a conflict is a bug.
  - `GlobalTop` and `PlayerWorldRun` lose `r.creator AND`. `PlayerSummary` loses `last_quiz_id`.
  - `RunRanks` becomes `RunGlobalRank`: one more than the other players whose visible ended run beats the run's player's best, which is the greater of the run's score and that player's best visible ended run; no quiz rank, no creator condition.
  - `QuizTop`, `CreatorRun`, `CreateQuiz` go. Phase 2 adds `ShareRun`: `name, score` of the run with `share_id = @share_id AND finished_at IS NOT NULL AND NOT hidden`.
- **Core** (`backend/internal/quiz`):
  - `QuizID`, `CreatorView`, `Challenge`, `Ranks`, `ErrQuizNotFound`, `ErrQuizInProgress` go. New: `type ShareID uuid.UUID`.
  - `Run` loses `QuizID` and `Creator`, gains `ShareID ShareID` and `FromShare bool`.
  - `Service.Start(ctx, player PlayerFunc, name string, fromShare bool) (RunID, error)` draws run id and share id with `uuid.NewRandom()` and calls `Repository.CreateRun`.
  - `Repository` is `CreateRun` and `InRun`. `UnitOfWork` keeps its five methods; `AddQuestion` stores unconditionally.
  - `Leaderboards` is `Global`, `GlobalRank(ctx, id RunID, now) (int, error)`, `Best`, `Player`; phase 2 adds `Share(ctx, id ShareID) (SharedRun, error)`, returning `ErrShareNotFound` for no row.
  - `RunState` loses `QuizID`. `Result` loses `QuizRank`; `GlobalRank` is an `int`; it gains `ShareID ShareID`.
  - `Me` and `PlayerSummary` lose `LastQuiz`. The world run is the player's best visible ended run of any kind.
  - `serveNext()` reads `uow.Questions()` once and no longer calls `uow.Question(position)`: a stored count other than the position is an error; an equal count draws and stores the next question. The race path goes.
- **HTTP** (`backend/internal/quiz/httpapi`):
  - `POST /api/runs`: body `{ name, fromShare? }`; 201 `{ runId }`. A `quizId` field fails strict decoding: 400 `invalid_json`.
  - `GET /api/runs/{id}`: no `quizId`; `result` drops `quizRank`, gains `shareId`; `globalRank` is never null.
  - `GET /api/me`: `{ lastName, best, worldRank, worldBest }`. `GET /api/quizzes/{id}` goes; the `/api/` catch-all answers 404.
  - Phase 2: `GET /api/shares/{id}` → 200 `{ name, score }`, else 404 `share_not_found` for an unparsable, unknown, hidden or unfinished share.
    It takes a read token, never reads or sets the player cookie, and carries no player key, run id or `own`.
  - The read refusal text becomes `too many reads; retry later`.
- **Contract goldens**: `pinned` drops `quizId` and `lastQuizId` and adds `"shareId": "00000000-0000-4000-8000-000000000002"`.
  `challenge.json` and `challenge-hidden.json` go; phase 2 adds `share.json`. Regenerate with `make POSTGRES_DB="$POSTGRES_DB" be-integration TEST_ARGS='-count=1 ./internal/contract -args -update'`.
- **Frontend wire** (`frontend/src/features/play/api.ts`): `resultSchema` drops `quizRank`, gains `shareId: z.uuid()`, and `globalRank` is `z.int().check(z.minimum(1))`.
  `runStateSchema` drops `quizId`; `startedSchema` is `{ runId }`; `startRun(api, body: { name: string; fromShare?: boolean })`; `meSchema` drops `lastQuizId`.
- **Share link**: `frontend/src/features/play/share-text.ts — shareUrl(shareId)` returns `${window.location.origin}/s/${shareId}`, the one place that forms it.
  `buildShareText(locale, { name, score, shareId })` returns `messages[locale].shareText(name, score, shareUrl(shareId))`.
- **Share page** (phase 2): feature `frontend/src/features/share/` with `api.ts — getShare(), shareQuery()`, `messages.ts — messages` (`challengedBy`, `inARow`, `target`), `share-page.tsx — SharePage(), Medallion(), dareTarget()` and `share-page.test.tsx`; route `s/:shareId`.
  `dareTarget(score)` is `Math.min(score + 1, 197)`, the one place that caps a dare at the 197 pool countries.
- **Owner tools**: `database/stats.sql` reads `run_questions` by run and position and reports `share_start_share = avg(from_share::int)` (phase 1).
  `Makefile — hide-run` matches `RUN` against `id` or `share_id` (phase 2).
- **Docs follow the code per phase**: phase 1 removes every statement about quizzes, creators, the challenge page, quiz boards, tabs, `lastQuizId`, the run strip and the daily quiz, and adds runs, share ids and the share link.
  Phase 2 adds the share page, the share route and hide by share id. D09 gets `replaced by D17` in phase 1; D18 joins in phase 2.
- **Cuts beyond the PRD**:
  - `GapTarget` collapses to the record score: `gapCount(record, score)`, `passedTarget(record, score)`, `GapPill({ record, score })`.
  - `NameForm` loses the challenge-only props `quizId`, `label`, `blockedLabel` and `errorText`; phase 2 adds `fromShare`.
  - `Leaderboards.Ranks` and `quiz.Ranks` become `GlobalRank`, as only one rank is left.
  - No link-preview screen: screens.md 09 and `F-LinkPreview` go, as the PRD's Out of Scope rules out personal previews and keeps the static `og.png`.
  - Phase 1 deletes `F-Challenge` with its references; phase 2 restores its last content as `F-SharePage`, since the glossary avoids "challenge page" for the share page.

## Inventory

- `database/migrations/000002_quiz.up.sql`, `000006_players.up.sql`, `000007_question_kinds.up.sql` — the tables, indexes and CHECKs 000008 copies or drops.
- `backend/sqlc/queries/quiz.sql` — every query listed above; `backend/sqlc.yaml` reads `../database/migrations`, so `go tool sqlc generate` sees 000008.
- `backend/internal/quiz/ports.go — Repository, UnitOfWork, Leaderboards, PlayerSummary, Ranks, CreatorView` — the ports that shrink.
- `backend/internal/quiz/service.go — Service.Start(), State(), Me(), Challenge(), serveNext(), state()`; `run.go — Run`; `errors.go`; `generate.go — Generate()` (its doc says "quiz").
- `backend/internal/quiz/service_test.go — TestService`, `racedUnit`; `memory_test.go — memory`, `memoryUnit` — the core's double keys questions by quiz.
- `backend/internal/quiz/postgres/repository.go — CreateQuizWithRun(), CreateRun(), loadRun(), unit.Question(), unit.AddQuestion(), unit.Questions()`.
- `backend/internal/quiz/postgres/leaderboards.go — Global(), Quiz(), Creator(), Ranks(), Player()`.
- `backend/internal/quiz/postgres/repository_integration_test.go — newRun(), TestCreateQuizWithRunIsAtomic, TestAddQuestionRace, TestEveryTypeFitsTheSchema, TestQuestionsByPosition, TestInRunConcurrent`.
- `backend/internal/quiz/postgres/leaderboards_integration_test.go — board.quiz(), board.run(), board.creator(), spec, TestLeaderboard, TestLeaderboardOnePerPlayer`.
- `backend/internal/quiz/httpapi/handler.go — Register(), start(), challenge(), me(), allowRead(), NewLimits()`; `present.go — runState, result, presenter.state()`; `errors.go — errorTable`.
- `backend/internal/contract/quiz_integration_test.go — started, result, me, runState, correctOption(), pinQuestion(), TestRun, TestRunErrors, TestChallenge, TestOwnRowByPlayer, TestMe, TestReadRateLimit`.
- `backend/internal/contract/golden_test.go — pinned`; `testdata/*.json`.
- `backend/internal/httpx/httpx_test.go` — its "unknown field" case already pins the strict decoding that refuses an old `quizId` body.
- `database/stats.sql` — `challenge_share` reads `creator`; three statistics join `quiz_questions` through `runs.quiz_id`.
- `Makefile — hide-run, hide, prod-hide`; `scripts/smoke.sh` — reads `.quizId`, `/api/quizzes/`, `lastQuizId` and `/q/`.
- `frontend/src/features/play/api.ts` — the run, start and me schemas.
- `frontend/src/features/challenge/` — `api.ts`, `challenge-page.tsx`, `challenge-page.test.tsx`, `messages.ts`; the whole feature goes in phase 1.
- `frontend/src/app/router.tsx — routes`; `frontend/src/features/play/home-page.tsx — Returning()` (the "Letztes Quiz" link).
- `frontend/src/app/layout.tsx — Layout()` — already renders `Navbar` and `Footer` on every route except `/play/:runId`, so the share route needs no layout change.
- `frontend/src/features/play/play-page.tsx` — reads `challengeQuery` for the creator, the gap target and the result's wait.
- `frontend/src/features/play/gap.ts — GapTarget, gapCount(), passedTarget()`; `gap-pill.tsx — GapPill()`.
- `frontend/src/features/play/result-head.ts — selectHead(), firstMatch(), ResultCreator`; `result-head.test.ts`.
- `frontend/src/features/play/run-result.tsx — RunResult(), HeadToHead(), GoldName(), Creator`; `share-sheet.tsx — ShareSheet()`.
- `frontend/src/features/play/share-text.ts — buildShareText(), shareStrip()`; `share-text.test.ts`; `strip.ts — runCells(), stripBlocks()`.
- `frontend/src/features/play/name-form.tsx — NameForm(), StartAction`; `messages.ts — messages, playError()`.
- `frontend/src/features/leaderboard/leaderboard-page.tsx — LeaderboardPage()`; `rank-row.tsx — RankRow()` (`boxed`); `messages.ts`; `leaderboard-page.test.tsx`.
- `frontend/src/components/ui/tabs.tsx — Tabs()`; `frontend/src/lib/i18n/locale.ts — genitive()`; `locale.test.ts`.
- `frontend/src/features/play/fake-run.ts — fakeRun(), unknownPlayer`; `frontend/src/test/api-contract.test.ts — calls`.
- `frontend/src/features/play/play.test.tsx`, `home-page.test.tsx` — the challenge, share and credit-line cases.
- `docs/game-rules.md`, `docs/UBIQUITOUS_LANGUAGE.md`, `docs/decisions.md`, `docs/README.md`, `docs/prds/prd-rebuild.md`, `docs/prds/prd-redesign.md`, `docs/prds/prd-did-you-know.md` (its "Result rows 2–10").
- `docs/redesign/screens.md`, `copy.md`, `design-system.md`, `README.md`, `analysis.md`; `prototypes/F-*.dc.html`; `screens/`; `tools/annotations.json`, `tools/capture-app.cjs`, `tools/render.cjs`.

## Open questions / Risks

- **Run base.** `prd-simple-sharing.md`, this plan, the deleted daily-quiz, challenge-preview and overtaken-card PRDs and the edits to `copy.md` and the other PRDs exist only in the working tree.
  implement-plan builds its worktree from a commit, so the run's required base is the commit that holds this work; the run does not start before it exists.
- **Shared dev database.** Each lane migrates its own database and passes it to every make call. Applying 000008 to the shared `make db` database breaks every checkout without this plan.
  Phase 1's rehearsal only reads it: `pg_dump` of the container's own `$POSTGRES_DB` (the shared database at 000007) into the scratch database `wtf_rehearsal`, which it migrates.
- **Rehearsal data.** The rehearsal proves 000008 on whatever v0.6 runs the shared database holds; `make e2e` proves it on an empty one.
- **Rendering.** `docs/redesign/tools/render.cjs` needs Playwright with Chromium (Playwright is not in the repo; point `NODE_PATH` at a scratch install) and network access to Google Fonts.
- **Old links.** `/q/<quizId>` links of v0.6.x answer the SPA's not-found page; no redirect (PRD out of scope).
- **Gate load.** `make e2e` builds the production stack; it runs once per phase, and at most two gates run at once on the VPS.
- **Other plans.** They reference only symbols this plan leaves, e.g. `features/share/share-page.tsx — Medallion(), dareTarget()`, `features/share/messages.ts — inARow`, `features/play/share-text.ts — shareUrl()`.

## Phase 1: Every run is its own game

**Depends on**: none

### Context

- `database/migrations/` — new `000008_run_questions.up.sql`; `backend/sqlc/queries/quiz.sql`; `database/stats.sql`.
- `backend/internal/quiz/ports.go`, `service.go`, `run.go`, `errors.go`, `generate.go — Generate()` (doc only), `service_test.go`, `memory_test.go`.
- `backend/internal/quiz/postgres/repository.go`, `leaderboards.go`, `repository_integration_test.go`, `leaderboards_integration_test.go`.
- `backend/internal/quiz/httpapi/handler.go`, `present.go`, `errors.go`.
- `backend/internal/contract/quiz_integration_test.go`, `golden_test.go — pinned`, `testdata/*.json`.
- `scripts/smoke.sh`.
- `frontend/src/features/play/` — `api.ts`, `play-page.tsx`, `gap.ts`, `gap-pill.tsx`, `result-head.ts`, `result-head.test.ts`, `run-result.tsx`, `share-sheet.tsx`, `share-text.ts`, `share-text.test.ts`, `strip.ts`, `name-form.tsx`, `home-page.tsx`, `messages.ts`, `fake-run.ts`, `play.test.tsx`, `home-page.test.tsx`.
- `frontend/src/features/challenge/` (deleted); `frontend/src/app/router.tsx — routes`.
- `frontend/src/features/leaderboard/` — `leaderboard-page.tsx`, `rank-row.tsx`, `messages.ts`, `leaderboard-page.test.tsx`; `frontend/src/components/ui/tabs.tsx` (deleted).
- `frontend/src/lib/i18n/locale.ts — genitive()`, `locale.test.ts`; `frontend/src/test/api-contract.test.ts — calls`.
- `docs/game-rules.md`, `docs/UBIQUITOUS_LANGUAGE.md`, `docs/decisions.md`, `docs/README.md`, `docs/prds/prd-rebuild.md`, `docs/prds/prd-redesign.md`, `docs/prds/prd-did-you-know.md`.
- `docs/redesign/screens.md`, `copy.md`, `design-system.md`, `README.md`, `analysis.md`, `prototypes/`, `screens/`, `tools/annotations.json`, `tools/capture-app.cjs`.

### What to build

A visitor starts a run from home, finishes it, and sees the own-run result with a world rank. A friend's run counts on the same global list. A share sends the name, score, dare and `/s/<shareId>`.

- **Migration and queries**: 000008 and the query changes of the header; regenerate with `cd backend && go tool sqlc generate`.
- **Core**:
  - The core changes of the header. Comments that name quizzes describe runs.
  - `State()` reads `GlobalRank()` and `Best()` after the commit; `state()` copies `r.ShareID` into the result; `Me()` ranks the world run with `GlobalRank()`.
  - `memory` keys questions by `RunID`, drops `quizzes`, `Quiz()` and `Creator()`, and gets `GlobalRank()`.
  - `TestService`:
    - the quiz cases and `racedUnit` go: "a position another run stored", "Start on a quiz …", "Start on an unknown quiz", "a second run on the quiz …";
    - "Start creates a run" compares the stored run with `Player`, the normalised name, `FromShare` and `StartedAt`, and a non-zero `ShareID`;
    - "State serves, keeps and advances" and "a run that used every country completes" read questions by run.
- **Postgres adapter**:
  - `CreateQuizWithRun()` and `createRun()` fold into `CreateRun()`; `unit` passes `u.run.ID` as `run_id`; `Leaderboards` drops `Quiz()` and `Creator()`.
  - `Leaderboards.GlobalRank()` reads `RunGlobalRank`; `Player()` drops `LastQuiz`.
- **Adapter tests**:
  - `TestCreateQuizWithRunIsAtomic` and `TestAddQuestionRace` go.
  - `newRun(t, repo)` takes no quiz. `TestEveryTypeFitsTheSchema` stays and now pins `run_questions`.
  - `spec` drops `creator`; `board.run(spec)` takes no quiz and leaves `share_id` and `from_share` to their column defaults; `board.quiz()` and `board.creator()` go.
  - Each `TestLeaderboard` case keeps its global half; quiz lists and creator views go.
  - "a non-creator is absent from the global list" becomes the PRD's "a player's second run counts on the global list": a player ends a run, then a better one; the global list shows the second, and its `GlobalRank()` is 1.
  - `TestLeaderboardOnePerPlayer` checks its equal-score case on the global list.
- **HTTP**: the HTTP decisions of the header for start, state and me; the challenge route, `challengeResponse`, `creator` and `errUnparsableQuiz` go; the `errorTable` drops both quiz codes.
- **Contract tests**:
  - `started` is `{ RunID }`; `result` drops `QuizRank`, has `GlobalRank int` and `ShareID string`; `me` drops `LastQuizID`; `challenge` and `creatorView` go.
  - `correctOption()` and `pinQuestion()` read and write `run_questions` by `run_id`.
  - `TestRunErrors`: both quizId cases go; `httpx_test.go`'s "unknown field" pins the strict decoding.
  - `TestChallenge` goes.
  - New `TestStartFromShare`: a start with `"fromShare": true` stores `from_share` true, and a plain start stores false, both read from the database.
  - `TestOwnRowByPlayer`: the own client plays twice and the other once; the global list holds one own row.
    A fresh client's `GET /api/leaderboard` writes the `leaderboard` golden, its first row pinned to `{"name": "me", "rank": 1, "score": 0}`.
  - `TestMe`: after a run of 1 the `me` golden; after a run of 2 under the name "again", `lastName` "again", `best` 2 and `worldBest` 2.
  - `TestReadRateLimit` reads only `/api/leaderboard`, indexing `paths[i%len(paths)]`; phase 2 adds `/api/shares/`.
- **Goldens**: regenerate; `start.json` holds only `runId`; `run-*.json` lose `quizId`; `run-finished.json` gains `result.shareId`; `me.json` loses `lastQuizId`; delete `challenge.json` and `challenge-hidden.json`.
- **Owner statistics**: `database/stats.sql` joins `run_questions q ON q.run_id = a.run_id AND q.position = a.position` in its three question statistics.
  Its second block reads "Runs from share links, players with more than one run, median score of ended runs" and reports `share_start_share`.
- **Smoke**: `scripts/smoke.sh`:
  - the `run` check expects `.runId` only;
  - a `timeout` check posts `{"position":0,"option":null}` to the run's answers with Origin and Content-Type, and expects `.finished`;
  - a `result` check reads `result.shareId` into `SHARE_ID`;
  - `me` expects `.lastName == "smoke"` and no `lastQuizId`; the `challenge` check goes; `spa` reads `/s/$SHARE_ID`;
  - the header comment lists the checks.
- **Frontend wire**: the schema changes of the header; the `api-contract.test.ts` `calls` drop both challenge entries.
- **Challenge feature**: delete `frontend/src/features/challenge/`; `router.tsx` drops `q/:quizId`.
- **Home**: `Returning()` drops the "Letztes Quiz" link; `home-page.test.tsx` drops `lastQuizId` from `returning`, the link assertion and the `/q/` path of the credit-line case.
- **Play screen**:
  - `play-page.tsx` drops the quiz read, `creator` and `rival`; the gap target is `best`; the creator toast goes; the result renders on the run state alone.
  - `gap.ts` and `gap-pill.tsx` follow the `GapTarget` cut.
- **Result**:
  - `result-head.ts`: `selectHead(result)` takes one argument; the seven rows of the PRD's result table.
    `HeadKey`, `SublineKey`, `Section` and `ResultAction` lose `wonTitle`, `tiedTitle`, `headBehind`, `quizRankLine`, `headToHead`, `challengeNote`, `tellCreator`, `ownGameWorld`.
  - `result-head.test.ts`: the table holds rows 1 to 7 without `creator`; `row 7 selects headOver`.
  - `run-result.tsx`: `RunResult({ run, result })`; `HeadToHead`, `GoldName`, `Creator`, the record badge and the `won` share message go.
    The world rank always follows `scoreLine` and `recordLine`. The sheet gets `buildShareText(locale, { name: run.name, score, shareId: result.shareId })`.
- **Share text**:
  - `share-text.ts`: `shareStrip()` goes; `shareUrl()` and `buildShareText()` as in the header. Delete `strip.ts`.
  - `share-text.test.ts`: the strip cases go; one case `dares with name, score and share link` pins the German text for Nico, 27 and the share id's link.
- **Copy** in `play/messages.ts`:
  - `shareText(name, n, url)` and `sheetBody` take the PRD's Copy table text.
  - The PRD's removed keys go: `lastQuiz`, `creatorIn`, `creatorTied`, `creatorBeaten`, `toastCreator`, `headBehind`, `wonTitle`, `tiedTitle`, `headToHead`, `quizRankLine`, `recordBadge`, `recordBadgeFirst`, `challengeNote`, `tellCreator`, `ownGameWorld`, `shareTextWon`.
  - `genitive()` and its test go.
- **Name form**: `NameForm({ lastName, action })` after the cut.
- **Leaderboard**:
  - `LeaderboardPage()` shows the title, `subWorld`, the board and the pinned row, without `Tabs`; delete `components/ui/tabs.tsx`; `RankRow` loses `boxed`.
  - `leaderboard/messages.ts`: `tabWorld`, `tabLastQuiz`, `subLastQuiz` and `subOwnQuiz` go; `subWorld` takes the PRD's text.
  - `leaderboard-page.test.tsx`: "shows the latest quiz in its own tab" and "moves between tabs with the arrow keys" go; the others drop `lastQuizId`.
- **Fakes**: `fake-run.ts` drops `quizId`, `quizRank`, the `creator` option and the quizzes route; its result carries a fixed `shareId`; `globalRank` is a number, default 1; `fakeRun()` returns `{ runId, shareId }`; `unknownPlayer` drops `lastQuizId`.
- **Play tests**: `play.test.tsx` drops "counts the gap pill to the creator in a challenge run" and "shows head-to-head after a won challenge"; the share cases expect the new text, link and `sheetBody`.
- **Docs, rules and terms**:
  - `game-rules.md`:
    - Runs reads "a run is one player's pass through freshly drawn questions" and gains the draw-on-first-serve rule;
    - "No country is the target twice in one run";
    - Quizzes goes;
    - Leaderboards is one global board over every visible ended run, and a finished run shows its player's global rank.
  - `docs/README.md`: the game-rules row drops "quizzes".
  - `UBIQUITOUS_LANGUAGE.md`:
    - Quiz, Creator, Challenge link, Quiz leaderboard and Run strip go;
    - Run and Global leaderboard take the PRD's definitions;
    - Share id and Share link join with the PRD's rows;
    - Story image reads "showing who dares, the score, the target and the share link, but no question";
    - the follow-up rows Daily quiz, Daily try, Daily leaderboard, Challenge preview, Static preview, Shared quiz, Overtake and Overtaken card go, as each links a deleted PRD.
  - `decisions.md`: D09 ends with `replaced by D17`; D17 as in the PRD.
  - `prd-rebuild.md`:
    - Solution, user stories, the question-storage approach and domain modules describe runs with their own questions;
    - the game-rule notes give runs a private id and a public share id;
    - Sharing's text bullet names name, score, dare and `/s/<shareId>`, and the challenge-page bullet goes;
    - the HTTP contract drops `GET /quizzes/{id}`, and start and me change as in the header;
    - Frontend drops `/q/:quizId` and the quiz tab;
    - stats name the share-start share.
  - `prd-did-you-know.md`: "Result rows 2–7".
- **Docs, redesign spec** (`prd-redesign.md`):
  - Problem and Solution drop head-to-head and the run strip;
  - the challenged-visitor stories go;
  - data sources drop `lastQuizId` and `creator.own`;
  - `Tabs` leaves the component set;
  - the header table and routes drop `/q/:quizId`; Hold drops the challenge accept; the gap pill drops the challenge row;
  - Result screens hold the seven rows and an always-shown world rank;
  - Sharing names name, score, dare and `/s/<shareId>`;
  - Challenge page goes; Leaderboard has no tabs;
  - the tests drop challenge cases and tabs; the credit line names home and leaderboard.
- **Docs, redesign files** (`docs/redesign/`):
  - `screens.md`:
    - the intro drops the overtaken card, daily card, "Heute" tab and per-quiz preview, and real ids are share ids;
    - the challenged-visitor flow, 02's notes 1, 3 and 6, and 03's creator count go;
    - 06's note 2 says the image shows a run strip the app does not build;
    - 07 always shows the world rank;
    - 08's note 2 drops "The per-quiz image replaces it once its PRD ships"; its note 3 shows the new share text;
    - sections 09, 10, 11 and 12 go; 13 has no tabs.
  - `copy.md`:
    - the challenge row of "Keys that stay", the removed keys and the Challenge section go;
    - both "Share preview" rows and the note on the share preview's backend strings go;
    - `shareText`, `sheetBody` and `subWorld` take the PRD's text;
    - the world rank always appends; the genitive format note goes.
  - `design-system.md`: `GapPill` without creator variants, `Toast` without "creator passed", no `Tabs` row, no selected-tab forced-colour line.
  - `README.md`:
    - 13 final screens;
    - the follow-up list drops the deleted PRDs;
    - the component table drops `Tabs`, challenge states and leaderboard tabs.
  - `analysis.md`:
    - section 1 stays, as it reviews the UI before the redesign;
    - the virality loop is play, share name and score, a friend starts a fresh run from the link, beats you, shares back;
    - its fixes, the social-comparison and reciprocity rows and the shareability bullets follow;
    - the static-preview fix reads that the share text carries name, score and dare, and drops the per-quiz preview and its PRD link;
    - the daily-quiz return row goes.
- **Docs, prototypes and screenshots**:
  - Delete `prototypes/F-Waiting.dc.html`, `F-Won.dc.html`, `F-LinkPreview.dc.html` and `F-Challenge.dc.html` with their clean and annotated PNGs.
  - `F-Home` drops the overtaken card, whose link is the last one to `F-Challenge`, and the daily card; `F-Leaderboard` drops its tablist; `F-Share` shows the new `sheetBody` and share text with `what-the-flag.de/s/…`.
  - `tools/annotations.json`:
    - drops `F-Waiting`, `F-Won`, `F-LinkPreview` and `F-Challenge`;
    - the home, game-over, record, share and leaderboard notes drop overtaken, daily, creator, challenge, tab, per-quiz-preview and share-text-strip text; the share note's preview is the static `og.png`.
  - `tools/capture-app.cjs` drops `quizId`, `lastQuizId`, `quizRank`, `ownQuiz`, `rivalQuiz` and the `F-Challenge`, `F-Waiting` and `F-Won` states; its run fixtures carry `shareId`.
  - Re-render with `node docs/redesign/tools/render.cjs`.

Demo: `make db`, `make be`, `make fe`; play a run from home, miss, see the own-run result with "Platz N weltweit"; the share sheet shows "Nico schafft N in Folge bei What The Flag. Und du?" and `/s/<shareId>`; `/leaderboard` has no tabs.

### Acceptance criteria

- [ ] `make POSTGRES_DB="$POSTGRES_DB" db-migrate && docker compose -f docker-compose.yml exec -T -e DB="$POSTGRES_DB" postgres sh -c 'psql -U "$POSTGRES_USER" -d "${DB:-$POSTGRES_DB}" -Atc "select to_regclass('\''quizzes'\'') is null and to_regclass('\''run_questions'\'') is not null and (select count(*) from pg_attribute where attrelid = '\''runs'\''::regclass and attname in ('\''share_id'\'', '\''from_share'\'') and not attisdropped) = 2"' | grep -qx t`
- [ ] `docker compose -f docker-compose.yml exec -T postgres sh -c 'dropdb -U "$POSTGRES_USER" --if-exists wtf_rehearsal && createdb -U "$POSTGRES_USER" wtf_rehearsal && pg_dump -U "$POSTGRES_USER" "$POSTGRES_DB" | psql -q -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d wtf_rehearsal' && make POSTGRES_DB=wtf_rehearsal db-migrate && make POSTGRES_DB=wtf_rehearsal stats | grep -q share_start_share && docker compose -f docker-compose.yml exec -T postgres sh -c 'psql -U "$POSTGRES_USER" -d wtf_rehearsal -Atc "select (select count(*) from run_questions) = (select count(*) from run_answers)"' | grep -qx t`
- [ ] `make POSTGRES_DB="$POSTGRES_DB" be-integration TEST_ARGS='-count=1 -v -run=TestStartFromShare' | grep -q -- '--- PASS: TestStartFromShare'`
- [ ] `make POSTGRES_DB="$POSTGRES_DB" be-integration TEST_ARGS='-count=1 -v -run=TestLeaderboard' | grep -q -- "--- PASS: TestLeaderboard/a_player's_second_run_counts_on_the_global_list"`
- [ ] `jq -e 'keys == ["runId"]' backend/internal/contract/testdata/start.json && jq -e '(has("quizId") | not) and (.result | (has("quizRank") | not) and (.shareId | type == "string") and (.globalRank | type == "number"))' backend/internal/contract/testdata/run-finished.json && jq -e 'has("lastQuizId") | not' backend/internal/contract/testdata/me.json && test ! -e backend/internal/contract/testdata/challenge.json && test ! -e backend/internal/contract/testdata/challenge-hidden.json`
- [ ] `! grep -rqw -e QuizID -e CreatorView -e ErrQuizNotFound -e ErrQuizInProgress -e CreateQuizWithRun -e QuizRank backend/internal && ! grep -qw -e quizzes -e quiz_questions -e creator backend/sqlc/queries/quiz.sql database/stats.sql`
- [ ] `cd frontend && pnpm exec vitest run src/features/play/result-head.test.ts -t 'row 7 selects headOver' --reporter=verbose | grep -q '✓.*row 7 selects headOver'`
- [ ] `cd frontend && pnpm exec vitest run src/features/play/share-text.test.ts -t 'dares with name, score and share link' --reporter=verbose | grep -q '✓.*dares with name, score and share link'`
- [ ] `test ! -e frontend/src/features/challenge && test ! -e frontend/src/components/ui/tabs.tsx && test ! -e frontend/src/features/play/strip.ts && ! grep -rqw -e quizId -e lastQuizId -e quizRank -e genitive -e creator -e GapTarget frontend/src`
- [ ] `! grep -qi -e 'quiz leaderboard' -e 'challenge link' -e 'challenge page' -e '/q/' -e lastQuizId -e quizRank -e 'strip as emoji' -e 'into the share text' -e creator -e 'features/challenge' -e Tagesquiz -e prd-daily-quiz -e prd-overtaken-card -e prd-challenge-preview docs/game-rules.md docs/README.md docs/prds/prd-rebuild.md docs/prds/prd-redesign.md docs/redesign/screens.md docs/redesign/copy.md docs/redesign/design-system.md docs/redesign/README.md docs/redesign/tools/annotations.json docs/redesign/tools/capture-app.cjs && ! grep -q -e prd-daily-quiz -e prd-challenge-preview -e 'Bescheid geben' docs/redesign/analysis.md && grep -q '^- D09: .*replaced by D17' docs/decisions.md && grep -q '^- D17: ' docs/decisions.md && grep -q 'Result rows 2–7' docs/prds/prd-did-you-know.md && ! grep -q quizzes docs/README.md`
- [ ] `! grep -q -e '^| Quiz |' -e '^| Creator |' -e '^| Challenge link |' -e '^| Quiz leaderboard |' -e '^| Run strip |' -e 'prd-daily-quiz' -e 'prd-challenge-preview' -e 'prd-overtaken-card' docs/UBIQUITOUS_LANGUAGE.md && grep -q '^| Share id |' docs/UBIQUITOUS_LANGUAGE.md && grep -q '^| Share link |' docs/UBIQUITOUS_LANGUAGE.md`
- [ ] `test -z "$(ls docs/redesign/prototypes/F-{Waiting,Won,LinkPreview,Challenge}.dc.html docs/redesign/screens/F-{Waiting,Won,LinkPreview,Challenge}.png docs/redesign/screens/annotated/F-{Waiting,Won,LinkPreview,Challenge}.png 2>/dev/null)" && ! grep -rq -e F-Waiting -e F-Won -e F-LinkPreview -e F-Challenge -e prd-share-preview -e per-quiz docs/redesign && grep -q '13 final screens' docs/redesign/README.md && ! grep -q 'role="tablist"' docs/redesign/prototypes/F-Leaderboard.dc.html && ! grep -q -e überholt -e Tagesquiz docs/redesign/prototypes/F-Home.dc.html && ! grep -q 'Gleiche Fragen' docs/redesign/prototypes/F-Share.dc.html && test docs/redesign/screens/F-Home.png -nt docs/redesign/prototypes/F-Home.dc.html && test docs/redesign/screens/F-Leaderboard.png -nt docs/redesign/prototypes/F-Leaderboard.dc.html && test docs/redesign/screens/F-Share.png -nt docs/redesign/prototypes/F-Share.dc.html`
- [ ] `make e2e | grep -cx -e 'ok result' -e 'ok xff' | grep -qx 2`
- [ ] Final gate: `make check && make POSTGRES_DB="$POSTGRES_DB" be-integration TEST_ARGS=-count=1`

## Phase 2: Share page

**Depends on**: 1

### Context

- `backend/sqlc/queries/quiz.sql` — new `ShareRun`.
- `backend/internal/quiz/ports.go — Leaderboards`, `errors.go`, `service.go`, `memory_test.go — memory`.
- `backend/internal/quiz/postgres/leaderboards.go`; `backend/internal/quiz/httpapi/handler.go — Register(), allowRead(), NewLimits()`, `errors.go — errorTable`.
- `backend/internal/contract/quiz_integration_test.go — TestReadRateLimit`, new `TestShare`; `testdata/share.json`.
- `Makefile — hide-run, hide, prod-hide`; `scripts/smoke.sh`.
- New `frontend/src/features/share/` — `api.ts`, `messages.ts`, `share-page.tsx`, `share-page.test.tsx`.
- `frontend/src/app/router.tsx — routes`; `frontend/src/features/play/name-form.tsx — NameForm(), StartAction`; `frontend/src/test/api-contract.test.ts — calls`.
- `docs/game-rules.md`, `docs/UBIQUITOUS_LANGUAGE.md`, `docs/decisions.md`, `docs/prds/prd-rebuild.md`, `docs/prds/prd-redesign.md`.
- `docs/redesign/screens.md`, `copy.md`, `README.md`, new `prototypes/F-SharePage.dc.html`, `screens/F-SharePage.png`, `screens/annotated/F-SharePage.png`, `tools/annotations.json`, `tools/capture-app.cjs`.

### What to build

A friend opens `/s/<shareId>`, sees "Nico fordert dich heraus", 27 and "Schaffst du 28?", holds Annehmen and plays a fresh run that counts globally. The owner hides a player from a reported share link.

- **Lookup**:
  - `ShareRun` as in the header; `quiz.SharedRun{Name string; Score int}`, `ErrShareNotFound`.
  - `Leaderboards.Share()` returns `ErrShareNotFound` on no row.
  - `Service.Share(ctx, id ShareID)` passes `ErrShareNotFound` through and wraps other errors; `memory.Share()` returns `errNoLists`.
- **Route**:
  - `Register()` adds `GET /api/shares/{id}` → `share()`: `allowRead()`, then `uuid.Parse`.
  - An unparsable id maps through `errUnparsableShare`; the answer is 200 `{ name, score }`.
  - `errorTable` maps both share errors to 404 `share_not_found`.
  - The read refusal text is `too many reads; retry later`; the `Limits` and `NewLimits()` docs say "reads".
- **Contract**:
  - New `TestShare`:
    - an ended run's `result.shareId` answers 200, pinned by the `share` golden;
    - with the sharer's client cookie, the share response sets no cookie;
    - an unparsable id, an unknown id and a playing run's `share_id`, read from the database, answer 404 `share_not_found`;
    - after `make hide`'s statement run with the share id, the ended run's share answers 404.
  - `TestReadRateLimit` ends a run, then alternates `/api/leaderboard` with `/api/shares/<shareId>` of that run, so both answer 200 from one bucket of 120.
- **Owner hide**:
  - `hide-run` runs `UPDATE runs SET hidden = true WHERE player_id IN (SELECT player_id FROM runs WHERE :'run' IN (id, share_id)) RETURNING id;`.
  - Its unknown-id error reads `Error: no run or share id <RUN>`.
  - `hide` and `prod-hide` read "Hide every run of a run's or share's player from every leaderboard and share link (RUN=<run or share id>)".
- **Smoke**: `scripts/smoke.sh` adds a `share` check after `result`: `GET /api/shares/$SHARE_ID` is `{"name":"smoke","score":0}`; the header comment names it.
- **Frontend API**: `features/share/api.ts — getShare(api, shareId)` over `{ name: z.string(), score: z.int().check(z.minimum(0)) }` and `shareQuery(api, shareId)` under `["share", shareId]`; `api-contract.test.ts` adds `["share", (api) => getShare(api, "id")]`.
- **Copy**: `features/share/messages.ts` holds `challengedBy`, `inARow` and `target(n)` with the PRD's Copy table text, both locales.
- **Page**:
  - `SharePage()` on route `s/:shareId`; `Layout()` already supplies the 56 px header and the credit line.
  - A found share shows `challengedBy` with the name in `text-accent`, `Medallion({ score })` with `inARow`, and `target(dareTarget(score))`.
  - A failed lookup of any kind shows play's `headline` as the `h1`. While the lookup loads, a fixed-height empty head holds the space.
  - Below, `NameForm({ lastName: me.data?.lastName ?? null, action: found ? "accept" : "start", fromShare: true })`.
- **Name form**: `NameForm` gains `fromShare?: boolean`; with it the start posts `{ name, fromShare: true }`. `StartAction`'s doc names the share page's accept.
- **Page tests**: `share-page.test.tsx` uses `FakeApi`, `fakeRun()` and `renderRoute()`:
  - `share page names the sharer and dares one more`: Nico, 27 and "Schaffst du 28?";
  - `share page dares 197 after a completed run`: score 197 dares 197;
  - `share page without a found share offers a start`: a 404 shows "Wie weit kommst du?" and the start hold;
  - `share page starts a fresh run from the share`: posts `{ name: "Kim", fromShare: true }` and opens the play route.
- **Docs, rules and terms**:
  - `game-rules.md` gains Sharing: a share link shows an ended, visible run's name and score and starts a fresh run; a hidden run's link names nobody.
  - `UBIQUITOUS_LANGUAGE.md` gains Share page with the PRD's row.
  - `decisions.md` gains D18 as in the PRD.
  - `prd-rebuild.md`:
    - Sharing gains the share-page bullet;
    - the HTTP table gains `GET /shares/{id}`; Frontend gains `/s/:shareId`;
    - abuse protection rate-limits share reads; the owner hides by run or share id.
- **Docs, redesign spec**: `prd-redesign.md`:
  - friend-with-a-link stories;
  - `/s/:shareId` in the header table and routes; Hold names the share page's accept;
  - a Share page section with the PRD's content; the tests name the share-page cases; the credit line names the share page.
- **Docs, redesign files** (`docs/redesign/`):
  - `screens.md`: the flow "Friend with a share link: link → 10 → 03 → result"; section `10 · Share link opened` on `F-SharePage`.
  - `copy.md`: a Share page section with `challengedBy`, `inARow`, `target` and the reused keys.
  - `README.md`: 14 final screens; the component table gains the share page in `frontend/src/features/share/`.
  - `prototypes/F-SharePage.dc.html` starts from the last `F-Challenge.dc.html`: `git show "$(git rev-list -n1 HEAD -- docs/redesign/prototypes/F-Challenge.dc.html)^:docs/redesign/prototypes/F-Challenge.dc.html"`.
    The board goes, the target reads "Eigenes Spiel, gleiche Regeln. Schaffst du 28?", and the title names the share page.
  - `tools/annotations.json`: an `F-SharePage` entry for route `/s/:shareId`.
  - `tools/capture-app.cjs`: an `F-SharePage` state on `/s/<shareId>` with a share reply.
  - Re-render with `node docs/redesign/tools/render.cjs`.
  - Phase 1's term criteria still hold: outside the glossary's Avoid column, no new text says "creator", "challenge page" or "challenge link".

Demo: finish a run, copy the share link, open it in a private window, see the dare, hold Annehmen, play; `make POSTGRES_DB="$POSTGRES_DB" hide RUN=<shareId>`, reopen the link, see the headline.

### Acceptance criteria

- [ ] `make POSTGRES_DB="$POSTGRES_DB" be-integration TEST_ARGS='-count=1 -v -run=TestShare' | grep -q -- '--- PASS: TestShare'`
- [ ] `jq -e 'keys == ["name", "score"]' backend/internal/contract/testdata/share.json && sed -n '/^func TestReadRateLimit/,/^}/p' backend/internal/contract/quiz_integration_test.go | grep -q '/api/shares/'`
- [ ] `out="$(make POSTGRES_DB="$POSTGRES_DB" hide RUN=00000000-0000-4000-8000-000000000000 2>&1)"; grep -q 'no run or share id 00000000-0000-4000-8000-000000000000' <<<"$out" && ! grep -q ERROR <<<"$out"`
- [ ] `cd frontend && pnpm exec vitest run src/features/share/share-page.test.tsx --reporter=verbose | grep -c '✓.*share page' | grep -qx 4`
- [ ] `grep -q '^- D18: ' docs/decisions.md && grep -q '^## Sharing' docs/game-rules.md && grep -q '^| Share page |' docs/UBIQUITOUS_LANGUAGE.md && grep -q 'GET /shares/{id}' docs/prds/prd-rebuild.md && grep -q '^### Share page' docs/prds/prd-redesign.md && grep -q '^## Share page' docs/redesign/copy.md && grep -q '^## 10 · Share link opened' docs/redesign/screens.md`
- [ ] `grep -q 'Eigenes Spiel, gleiche Regeln. Schaffst du 28?' docs/redesign/prototypes/F-SharePage.dc.html && ! grep -q 'Bisher in diesem Quiz' docs/redesign/prototypes/F-SharePage.dc.html && grep -q '"F-SharePage"' docs/redesign/tools/annotations.json && grep -q '"F-SharePage"' docs/redesign/tools/capture-app.cjs && grep -q '14 final screens' docs/redesign/README.md && test docs/redesign/screens/F-SharePage.png -nt docs/redesign/prototypes/F-SharePage.dc.html && test docs/redesign/screens/annotated/F-SharePage.png -nt docs/redesign/prototypes/F-SharePage.dc.html`
- [ ] `make e2e | grep -cx -e 'ok share' -e 'ok xff' | grep -qx 2`
- [ ] Final gate: `make check && make POSTGRES_DB="$POSTGRES_DB" be-integration TEST_ARGS=-count=1`
