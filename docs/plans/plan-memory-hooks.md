# Plan: Memory hooks

> Source PRD: docs/prds/prd-memory-hooks.md. Written against the code as it stands after [plan-simple-sharing.md](plan-simple-sharing.md) lands: no quiz board, no challenge, no `lastQuizId`, questions in `run_questions`.
> Phase 2 needs [plan-generated-content.md](plan-generated-content.md) phase 4: `country.Hook`, `Country.Hooks`, `data/memory-hooks.json`, `content.ParseID()` for hook ids and the hook guard.

## Goal

After a miss, the learning card shows one memory hook as its own paragraph under the template sentence, where one ships for the target and the question's attribute.
A wrong pick, a timeout and a too-fast pick get the same hook; a miss without one shows the card as it is now.
The owner reads the most-missed (type, target) pairs from `make prod-stats` to scope each paid hook batch.

## Architectural decisions

- **Boundary.** plan-generated-content owns every importer, `country` schema, content-package and `data/` file change: hook ids, the seven attribute ids in `content.ParseID()`, the target and attribute checks, the hook guard, the drafting.
  This plan owns selection, presenter, wire, frontend, `stats.sql` and docs. It touches no importer, `country`, `content` or `data/` file.
  - It reads `Country.Hooks []country.Hook{Attribute string, Text Names}`, sorted by attribute, shipped hooks only.
- **No migration, no new route, no new port.** The hook is recomputed on every read of a finished run.
- **Selection** (`backend/internal/quiz/hook.go`, new):
  - `hookAttrs(t QuestionType) []Attr`: `[t.Answer, t.Prompt]`, unfiltered. `content.ParseID()` admits only the seven hook attributes, so `name` and `regional_language` never carry a hook. Polarity changes nothing.
  - `MemoryHook(pool []country.Country, q Question) *country.Names`: the target's hook text for the first attribute of `hookAttrs(q.Type)` that has one, else nil. The target comes from `countryOf()`.
  - No pick parameter: the signature pins that the pick plays no part.
- **Wire** (`GET /api/runs/{id}`): `result.fact.hook: {de, en}`, absent when `MemoryHook()` returns nil. The attribute stays off the wire.
  The presenter's `fact` gains `Hook *country.Names` with the tag `json:"hook,omitempty"`, set in `presenter.fact()`.
- **Golden**: `pinned` gains `"hook": {"de": "Merksatz", "en": "Memory hook"}`, so a text edit does not churn `run-timeout.json`.
  `run-timeout` (a timed-out `flag_name` on DE) carries it from `hook.DE.flag`; `run-finished` (a `regional_language_name` miss) has none.
- **Frontend**: `factSchema` gains `hook: z.optional(labelSchema)`. `LearningCard()` renders `fact.hook[locale]` as a `<p>` with the sentence's classes, right after the sentence's `<p>`. No new message key, no markup.
- **Worklist query**: `database/stats.sql` gains "Misses by type and target" after "Missed questions by type", with that query's filters, over `run_questions`.
  It groups by `q.type, q.target`, keeps `count(*) >= 10`, lists `answers`, `missed`, `miss_share`, ordered by `miss_share DESC, answers DESC, q.type, q.target`.
- **Content is the owner's.** The implementer writes no hook. `hook.DE.flag` is the owner's written judgement before phase 2 (see Risks).
- **Cuts beyond the PRD**:
  - No `## hook <target> <attribute>` sections in `make data-review`. plan-generated-content phase 2's `## Content` section already lists every unjudged hook with both texts, status, source and basis; a hook draft's basis holds the target's catalogue value.
    The types a hook can show on follow from its attribute; the case headings of the same dump list the target's cases. The PRD's Content workflow bullet changes to match.
  - No importer work and no `TestImporterRejects` rows: plan-generated-content phase 4 pins the unknown target and attribute in `TestResolve`. The PRD's Data and Testing lines change to match.
  - No test for an absent hook in the UI and none for pick independence, as the PRD rules.

## Inventory

- `backend/internal/quiz/chosen.go — ChosenCountry()`, `chosen_test.go — TestChosenCountry` — prior art for a pure learning-card rule and its table test.
- `backend/internal/quiz/options.go — Cases(), countryOf()` — the reachability walk and the target lookup.
- `backend/internal/quiz/question.go — Attr, QuestionType, Types, Question` — the attributes `hookAttrs()` reads.
- `backend/internal/quiz/generate_test.go — fivePool()`; `questionspace_test.go — realCatalogue(), typeOf(), TestQuestionSpace` — fixtures and the real-catalogue test the new test sits beside.
- `backend/internal/country/schema.go — Country.Hooks, Hook` — read only; plan-generated-content adds them.
- `backend/internal/quiz/httpapi/present.go — fact, presenter.fact()` — maps the hook.
- `backend/internal/contract/golden_test.go — pinned`; `quiz_integration_test.go — TestTimeout, TestRun`; `testdata/run-timeout.json`, `run-finished.json`.
- `frontend/src/features/play/api.ts — factSchema, labelSchema`; `learning-card.tsx — LearningCard()`; `fake-run.ts — FakeFact, sampleQuestions`; `play.test.tsx — learningCard()`.
- `frontend/src/test/api-contract.test.ts — calls` — parses `run-timeout.json` with `toEqual`, so the schema must carry `hook` in the golden's phase.
- `database/stats.sql` — "Missed questions by type" and "Distractor lure shares", the worklist's prior art.
- `docs/UBIQUITOUS_LANGUAGE.md`, `docs/game-rules.md`, `docs/prds/prd-redesign.md`, `docs/prds/prd-question-engine.md`, `docs/prds/prd-quiz-knowledge.md`, `docs/prds/prd-memory-hooks.md`.
- `docs/redesign/screens.md`, `design-system.md`, `copy.md`, `README.md`.

## Open questions / Risks

- **Owner prerequisite before phase 2 (curator acts, not a criterion).** After plan-generated-content phase 4, the owner writes `hook.DE.flag` and runs `make data`.
  Phase 4 creates `data/memory-hooks.json` as `{"judgements": []}`; the entry is an element of `.judgements`, kept sorted by id. A `written` judgement needs no hash. Suggested entry, the PRD's own example:
  `{"id": "hook.DE.flag", "status": "written", "text": {"de": "Schwarz, Rot, Gold: von oben nach unten wird die Flagge heller.", "en": "Black, red, gold: from top to bottom, the flag gets lighter."}, "source": {"name": "Wikipedia", "url": "https://de.wikipedia.org/wiki/Flagge_Deutschlands"}}`.
  Probe: `jq -e '[.countries[] | select(.code == "DE") | .hooks[] | select(.attribute == "flag")] | length == 1' backend/internal/country/dataset/countries.json`.
- **Shared files with plan-did-you-know.** Both edit `present.go`, `run-timeout.json`, `api.ts`, `fake-run.ts`, `play.test.tsx`, `game-rules.md`, `UBIQUITOUS_LANGUAGE.md`, `prd-redesign.md` and `docs/redesign/{screens,design-system,copy,README}.md`; this plan reads `api-contract.test.ts` as a criterion. Phase 2 here and either did-you-know phase must not run as parallel lanes.
- **Dev database.** Phase 1's last criterion runs `make stats` against the lane's own database, migrated through simple-sharing's 000008. `make stats` runs psql with `ON_ERROR_STOP=1`, so that criterion is also the phase's gate.
- **Unreachable hooks fail late.** `make data` accepts a hook no case reaches; `TestHooksReachable` in `make check` fails on it. The curator runs `make check` after writing hooks.
- **Hooks follow the catalogue.** A hook edit changes the card of an old run on reload, as the learning card's facts already do (PRD).
- **Seeds and spend.** `hook.ML.flag` and the first paid hook batch wait for plan-generated-content phase 8 and the owner's approval of the dry run. No criterion here spends.

## Phase 1: Miss worklist

**Depends on**: none

### Context

- `database/stats.sql` — the `ended` view, "Missed questions by type" and "Distractor lure shares", which read `run_questions` after simple-sharing.
- `docs/prds/prd-question-engine.md` — "Measuring question quality".

### What to build

`make stats` prints the (type, target) pairs players miss most, the second source of the hook worklist beside the lure shares.

- `database/stats.sql`: a comment line naming the worklist, then `\echo 'Misses by type and target (n ≥ 10), visible runs only'` and the query of the header.
  It counts a miss as "Missed questions by type" does: a wrong or null answer, or the late open answer of an ended run.
- `prd-question-engine.md`, "Measuring question quality": "`database/stats.sql` gains two queries (E4):" becomes "`database/stats.sql` holds three question-quality queries:", followed by the two existing bullets and a third.
  The third bullet reads "Per (type, target) with n ≥ 10: answers, misses and miss share; the memory-hook worklist reads it ([prd-memory-hooks.md](prd-memory-hooks.md#worklist))."

### Acceptance criteria

- [ ] `sed -n '/^### Measuring question quality$/,/^### /p' docs/prds/prd-question-engine.md | grep -q 'Per (type, target) with n ≥ 10'`
- [ ] `make POSTGRES_DB="$POSTGRES_DB" db-migrate && out=$(make POSTGRES_DB="$POSTGRES_DB" stats) && grep -q '^Misses by type and target' <<<"$out" && grep -Eq '^ *type *\| *target *\| *answers *\| *missed *\| *miss_share *$' <<<"$out"`

## Phase 2: Hook on the learning card

**Depends on**: 1

### Context

- `backend/internal/quiz/hook.go` (new), `hook_test.go` (new); `chosen.go — ChosenCountry()`; `options.go — Cases(), countryOf()`; `question.go — Attr, QuestionType`.
- `backend/internal/quiz/questionspace_test.go — realCatalogue(), TestQuestionSpace`; `generate_test.go — fivePool()`.
- `backend/internal/country/schema.go — Country.Hooks, Hook` (read only).
- `backend/internal/quiz/httpapi/present.go — fact, presenter.fact()`.
- `backend/internal/contract/golden_test.go — pinned`; `quiz_integration_test.go — TestTimeout`; `testdata/run-timeout.json`.
- `frontend/src/features/play/api.ts — factSchema`; `learning-card.tsx — LearningCard()`; `fake-run.ts — FakeFact`; `play.test.tsx`.
- `frontend/src/test/api-contract.test.ts` (unchanged; it gates the schema).
- `docs/UBIQUITOUS_LANGUAGE.md`, `docs/game-rules.md`, `docs/prds/prd-redesign.md`, `docs/prds/prd-question-engine.md`, `docs/prds/prd-quiz-knowledge.md`, `docs/prds/prd-memory-hooks.md`.
- `docs/redesign/screens.md`, `design-system.md`, `copy.md`, `README.md`.

### What to build

Precondition: plan-generated-content phase 4 has landed and the Risks probe passes. If not, stop before any edit and report the owner step. The implementer never writes or judges a hook.

A player who lets the clock run out on Germany's flag sees "Schwarz, Rot, Gold: von oben nach unten wird die Flagge heller." under "Zeit abgelaufen. Diese Flagge gehört zu: Deutschland." A miss without a hook shows the card unchanged.

- **Core** (`hook.go`): `hookAttrs()` and `MemoryHook()` of the header, with a doc comment that a completed run has no missed question and so no hook.
- **Core tests**:
  - `TestMemoryHook` in `hook_test.go`, a table over `fivePool()`. Fixture, set once: AA.Hooks = `capital`, `flag`, `neighbour`, `region`; BB.Hooks = `capital`; each text names its attribute.
    - `answer hook beats prompt hook`: `flag_capital` on AA gives the capital hook;
    - `prompt hook when the answer has none`: `capital_region` on BB gives the capital hook;
    - `region_not_name on AA gives the region hook`;
    - `name_not_neighbour on AA gives the neighbour hook`;
    - `no hooks`: `flag_name` on CC gives none.
  - `TestHooksReachable` in `questionspace_test.go`, beside `TestQuestionSpace`: over `realCatalogue()`, collect `target + attribute` for every case of `Cases()` and every attribute of `hookAttrs(c.Type)`.
    Each shipped `Country.Hooks` entry must be in that set; the error names the hook id. This catches a target beyond a type's fame cap, a target without a value for the attribute and an attribute `quiz.Attr` lacks.
- **Presenter**: `fact.Hook` from `quiz.MemoryHook(p.pool, q)` in `presenter.fact()`; the `fact` doc comment names it.
- **Contract**: `pinned` gains `hook` as in the header. Regenerate with `make POSTGRES_DB="$POSTGRES_DB" be-integration TEST_ARGS='-count=1 ./internal/contract -args -update'`; only `run-timeout.json` changes.
- **Frontend**:
  - `api.ts`: `factSchema` gains `hook: z.optional(labelSchema)`; its doc comment says the hook is absent where none ships.
  - `learning-card.tsx`: the hook paragraph of the header; the component's doc comment names it.
  - `fake-run.ts`: `FakeFact` gains `hook?: Label`; `sampleQuestions[0].fact` gains the DE flag hook of the Risks entry. The fake already spreads the fact, so the hook passes through.
  - `play.test.tsx`: `shows the learning card with the correct option, the pick and the sentence` expects the sentence directly followed by the hook's German text, and asserts that the element holding the hook is a `<p>`.
- **Docs**:
  - `UBIQUITOUS_LANGUAGE.md`: the Memory hook row moves from the follow-up table to the main table without the PRD column, and a follow-up table left empty takes its section with it; the Learning card row reads "…, one sentence, a memory hook where one ships, and a row of the target's key facts."
  - `game-rules.md`, result paragraph: "the correct option beside the pick, one sentence, a memory hook where one ships, and the target's facts."
  - `prd-redesign.md`, Out of Scope: the "curated memory hooks on the learning card" bullet goes.
  - `prd-question-engine.md`, "Learning card": a bullet "`hook` is the target's memory hook for the question's attribute, absent where none ships ([prd-memory-hooks.md](prd-memory-hooks.md))."
  - `prd-quiz-knowledge.md`, duplication table: "| Hook attribute ids in `content.ParseID()` and `quiz.Attr` | Keep. The content package imports only the country package; the real-catalogue test fails on a hook no case reaches |".
  - `prd-memory-hooks.md`: Selection's hook-attribute bullet ends "its answer attribute, then its prompt attribute; `name` and `regional_language` carry no hooks (Data)."; the Testing Decisions bullet reads "a target without hooks gets none."
    The Data bullets name `content.ParseID()`'s list and the content package's resolution instead of the importer; Testing Decisions name `TestResolve` instead of `TestImporterRejects`.
    The Content workflow's `make data-review` bullet describes the content section's hook lines; Testing Decisions drop "The review dump's hook sections"; the Further Notes duplication row matches `prd-quiz-knowledge.md`.
  - `screens.md`: 06 item 4 reads "the correct answer beside the pick, one template sentence, the memory hook where one ships, and a fact row. The image shows a bold hook in place of the sentence; the app shows it under the sentence, unbolded." The intro's follow-up list drops "a memory hook", and a list left empty takes its line with it.
  - `design-system.md`, `LearningCard` row: "one sentence; the memory hook where one ships, a paragraph in the sentence's style;".
  - `copy.md`, "Learning sentences": "A memory hook, when `fact.hook` is present, follows the sentence as its own paragraph. It has no key; its text comes from the data in both languages." The Follow-ups bullet on memory hooks goes; a Follow-ups section left empty goes with its heading.
  - `redesign/README.md`: the Follow-up PRDs cell drops `prd-memory-hooks.md`; a cell left empty takes row 6 with it.

### Acceptance criteria

- [ ] `cd backend && go test ./internal/quiz -count=1 -run '^TestMemoryHook$' -v | grep -q -- '--- PASS: TestMemoryHook '`
- [ ] `cd backend && go test ./internal/quiz -count=1 -run '^TestHooksReachable$' -v | grep -q -- '--- PASS: TestHooksReachable '`
- [ ] `make POSTGRES_DB="$POSTGRES_DB" be-integration TEST_ARGS='-count=1 -v -run=TestTimeout' | grep -q -- '--- PASS: TestTimeout ' && jq -e '.result.fact.hook == {"de": "Merksatz", "en": "Memory hook"}' backend/internal/contract/testdata/run-timeout.json && jq -e '.result.fact | has("hook") | not' backend/internal/contract/testdata/run-finished.json`
- [ ] `cd frontend && pnpm exec vitest run src/test/api-contract.test.ts -t 'run-timeout parses unchanged' --reporter=verbose | grep -q '✓.*run-timeout parses unchanged'`
- [ ] `cd frontend && grep -q 'von oben nach unten wird die Flagge heller' src/features/play/play.test.tsx && pnpm exec vitest run src/features/play/play.test.tsx -t 'shows the learning card with the correct option, the pick and the sentence' --reporter=verbose | grep -q '✓.*shows the learning card with the correct option, the pick and the sentence'`
- [ ] `grep -Eq '^\| Memory hook \| [^|]+ \| [^|]+ \|$' docs/UBIQUITOUS_LANGUAGE.md && grep -q 'a memory hook where one ships' docs/game-rules.md && ! grep -q 'curated memory hooks' docs/prds/prd-redesign.md && sed -n '/^### Learning card$/,/^### /p' docs/prds/prd-question-engine.md | grep -q '.hook.' && grep -q 'content.ParseID(). and .quiz.Attr' docs/prds/prd-quiz-knowledge.md && ! grep -Eq 'TestImporterRejects|## hook <target> <attribute>|.regional_language_name. gets none' docs/prds/prd-memory-hooks.md`
- [ ] `! grep -q 'absent until it ships' docs/redesign/screens.md && grep -E '^\| .LearningCard. \|' docs/redesign/design-system.md | grep -q 'memory hook' && sed -n '/^### Learning sentences$/,/^## /p' docs/redesign/copy.md | grep -q 'fact.hook' && ! grep -q 'add no key: hook text' docs/redesign/copy.md && ! grep -q prd-memory-hooks docs/redesign/README.md`
- [ ] `make check && make POSTGRES_DB="$POSTGRES_DB" be-integration TEST_ARGS=-count=1`
