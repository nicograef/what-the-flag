# Plan: Did you know? (facts and phrases)

> Source PRD: docs/prds/prd-did-you-know.md. Written against the code as it stands after [plan-simple-sharing.md](plan-simple-sharing.md) lands: no quiz board, no challenge, no `lastQuizId`, result rows 1–7, questions in `run_questions`.
> Content comes from [plan-generated-content.md](plan-generated-content.md): phase 1 here needs its phase 2 (`Country.Facts`, `make content-judge`) plus one accepted DE fact; phase 2 here needs its phase 5 (`Country.PhraseSets`) plus an accepted `phrases.hu`.

## Goal

A missed run's result shows one "Wusstest du?" card under the learning card, about the missed question's target.
The card holds either one shipped fact with its source, or one phrase set: up to five basic words in an official language of the target.
The run id picks the card, so a reload shows the same one. A completed run, or a target with no shipped content, gets no card.

## Architectural decisions

- **Boundary.** plan-generated-content owns every importer, `country` schema and content-file change, the did-you-know item checks, phrase-set resolution and the coverage `warn:` lines.
  This plan owns selection, presenter, wire, frontend, copy and docs. It touches no importer, `country` or `data/` file.
  - It reads `Country.Facts []country.Fact{ID, Text Names, Source}` and `Country.PhraseSets []country.PhraseSet{ID, Language, Lang, Dir, Words []Word, Source}`, both sorted by id, shipped items only.
  - `country.Word{Key, Word, Transliteration}`; `country.Source{Name, URL}`. Word keys: `hello`, `thanks`, `bye`, `yes`, `no`.
- **Selection** (`backend/internal/quiz/didyouknow.go`):
  - `type DidYouKnow struct { Fact *country.Fact; Phrases *country.PhraseSet }`, exactly one non-nil.
  - `PickDidYouKnow(target *country.Country, reason EndReason, id RunID) *DidYouKnow`: nil unless `reason` is `EndWrong` or `EndTimeout` and the target has a candidate.
  - The seed is `sha256.Sum256(id[:])`. Bit 0 of byte 0 picks the kind (0 fact, 1 phrases) only when both kinds have candidates.
    `binary.BigEndian.Uint64(sum[8:16]) % n` picks the candidate in id order. No rand source, so the pick is stable across Go versions.
  - The presenter calls it as it calls `quiz.ChosenCountry`; nothing is stored, no migration.
- **Wire** (`GET /api/runs/{id}`, no new route): `result.didYouKnow`, absent when there is no card:
  - `{kind: "fact", text: {de, en}, source: {name, url}}`;
  - `{kind: "phrases", language: {de, en}, lang, dir, words: [{key, word, transliteration?}], source: {name, url}}`.
  - One presenter struct `didYouKnow` with `omitempty` on the kind-specific fields. Item ids stay off the wire.
  - The frontend accepts only an `https` source URL, so no other scheme reaches the link's `href`.
- **Frontend**: `frontend/src/features/play/did-you-know-card.tsx — DidYouKnowCard({ card, country })`, an `<aside>` named by its heading.
  `result-head.ts` lists the section `didYouKnow` right after `learningCard` in every row that lists the learning card, so the gap bar follows it.
  The source link opens in the same tab, so Back returns to the same result.
- **Goldens**: `run-finished` and `run-timeout` target DE, which has no phrase set (German is a UI language), so their card is a fact.
  Their edit hook `pinFactCard(t)` checks the card's shape, then replaces it with a fixed fact, as DE's pick varies with the run id.
  `run-phrases` targets HU, whose one phrase set is `phrases.hu`; the test starts runs until `PickDidYouKnow` gives this run phrases, so the golden is stable.
- **Cuts beyond the PRD**:
  - The draw hashes the run id directly instead of seeding a `math/rand` source.
  - `run-phrases` uses one fixed target and retries the run, instead of choosing a target per run, which would change the golden.
  - The PRD's importer tests are plan-generated-content's `TestCheckPhraseSet` and `TestPhraseSetsFor`; this plan adds none.
  - Phase 2 rewrites the PRD's `run-phrases` Contract bullet to match; plan-generated-content phase 5 rewrites its Boundaries row and Importer tests.

## Inventory

- `backend/internal/country/schema.go — Country, Fact, PhraseSet, Word, Source` — read only; plan-generated-content adds them.
- `backend/internal/quiz/chosen.go — ChosenCountry()`, `chosen_test.go — TestChosenCountry` — prior art for a pure result rule and its table test.
- `backend/internal/quiz/run.go — EndReason, EndWrong, EndTimeout`; `ports.go — RunID`; `service.go — RunState, Result, Missed, state()`.
- `backend/internal/quiz/httpapi/present.go — presenter, result, presenter.state(), presenter.fact()` — maps the card.
- `backend/internal/contract/quiz_integration_test.go — result, pinQuestion(), startRun(), TestRun, TestTimeout` — goldens and strict decoding.
- `backend/internal/contract/golden_test.go — golden(), pinned`; `testdata/run-finished.json`, `run-timeout.json`.
- `frontend/src/features/play/api.ts — resultSchema, factSchema, labelSchema`.
- `frontend/src/features/play/result-head.ts — Section, firstMatch()`; `run-result.tsx — RunResult()`; `learning-card.tsx — LearningCard()` (styling prior art).
- `frontend/src/features/play/messages.ts — messages`; `fake-run.ts — FakeQuestion, fakeRun()`; `play.test.tsx`.
- `frontend/src/test/api-contract.test.ts — calls`; `frontend/src/index.css` — `--info`, `--info-surface` tokens.
- `docs/game-rules.md`, `docs/UBIQUITOUS_LANGUAGE.md`, `docs/prds/prd-redesign.md`, `docs/prds/prd-did-you-know.md`.
- `docs/redesign/screens.md`, `design-system.md`, `copy.md`, `README.md`, `analysis.md`, `prototypes/F-Record.dc.html`, `tools/annotations.json`, `tools/capture-app.cjs`, `tools/render.cjs`.

## Open questions / Risks

- **Owner prerequisites (curator acts, not criteria).** Only judged items ship, so the implementer never judges or writes content.
  - Before phase 1, after plan-generated-content phase 2: one shipped DE fact, such as `make content-judge STATUS=accepted IDS='fact.DE.currency-shared'` after reading `make data-review`.
  - Before phase 2, after plan-generated-content phase 5: an accepted `phrases.hu`.
  - Each phase's first step probes its prerequisite and stops the run before any code when it fails.
- **Shared files with plan-memory-hooks.** Both edit `present.go`, `quiz_integration_test.go`, `run-timeout.json`, `api.ts`, `fake-run.ts`, `play.test.tsx`, and `game-rules.md`, `UBIQUITOUS_LANGUAGE.md`, `prd-redesign.md`, `screens.md`, `design-system.md`, `copy.md`.
  Run the two plans one after the other, never as parallel lanes.
- **Rendering.** `node docs/redesign/tools/render.cjs` needs Playwright with Chromium (`NODE_PATH` at a scratch install) and network access to Google Fonts.
  It re-renders every screen; only the PNGs phase 1 names are kept.

## Phase 1: Fact card

**Depends on**: none

### Context

- New `backend/internal/quiz/didyouknow.go — DidYouKnow, PickDidYouKnow()` and `didyouknow_test.go — TestPickDidYouKnow`; `chosen_test.go` as prior art.
- `backend/internal/quiz/httpapi/present.go — result, presenter.state()`.
- `backend/internal/contract/quiz_integration_test.go — result, TestRun, TestTimeout`, new `pinFactCard()`; `testdata/run-finished.json`, `run-timeout.json`.
- `frontend/src/features/play/api.ts — resultSchema`; new `did-you-know-card.tsx — DidYouKnowCard()`; `result-head.ts — Section, firstMatch()`; `run-result.tsx — RunResult()`.
- `frontend/src/features/play/messages.ts — messages`; `fake-run.ts — FakeQuestion, fakeRun()`; `play.test.tsx`.
- `docs/game-rules.md`, `docs/UBIQUITOUS_LANGUAGE.md`, `docs/prds/prd-redesign.md`.
- `docs/redesign/screens.md`, `copy.md`, `README.md`, `analysis.md`, `prototypes/F-Record.dc.html`, `screens/F-Record.png`, `screens/annotated/F-GameOver.png`, `screens/annotated/F-Record.png`, `tools/annotations.json`, `tools/capture-app.cjs`.

### What to build

A player misses a question about Germany and sees, under the learning card, "Wusstest du?" with one fact about Germany and a "Quelle: …" link; a reload shows the same fact.

- **Probe first**: `jq -e '.countries[] | select(.code == "DE") | .facts | length > 0' backend/internal/country/dataset/countries.json`.
  If it fails, stop the run before writing code: the owner has not accepted a DE fact yet.
- **Core**: `DidYouKnow` with `Fact` only, and `PickDidYouKnow()` over the target's `Facts` in id order, as in the header.
- **Core test** `TestPickDidYouKnow`, a table over literal countries and fixed run ids `RunID{15: byte(i)}`:
  - `a target with one fact gets that fact`;
  - `every fact of a two-fact target is picked`, over run ids 0–31;
  - `the same run id gives the same pick twice`, non-nil;
  - `a completed run gets no card`, though its target has a fact.
- **Presenter**: `result.DidYouKnow *didYouKnow `json:"didYouKnow,omitempty"``.
  `state()` sets it from `PickDidYouKnow(target, st.Result.EndReason, st.ID)` beside `fact`; `didYouKnow{Kind: "fact", Text, Source}`.
- **Contract**:
  - `result` gains `DidYouKnow json.RawMessage `json:"didYouKnow"``.
  - `pinFactCard(t)` returns an edit hook that fails unless `result.didYouKnow` has `kind` "fact", non-empty `text.de` and `text.en`, a `source.name` and an `https://` `source.url`.
    It then sets `{"kind": "fact", "text": {"de": "Ein Fakt über Deutschland.", "en": "A fact about Germany."}, "source": {"name": "Wikidata", "url": "https://www.wikidata.org/wiki/Q183"}}`.
  - `TestRun` passes it for `run-finished`, `TestTimeout` for `run-timeout`.
  - Regenerate the goldens with `make POSTGRES_DB="$POSTGRES_DB" be-integration TEST_ARGS='-count=1 ./internal/contract -args -update'`.
- **Frontend wire**: `sourceSchema = z.object({ name: z.string(), url: z.url({ protocol: /^https$/ }) })`; `factCardSchema = z.object({ kind: z.literal("fact"), text: labelSchema, source: sourceSchema })`; `resultSchema` gains `didYouKnow: z.optional(factCardSchema)`.
- **Card**: `DidYouKnowCard({ card })`:
  - `<aside aria-labelledby>` on `bg-info-surface`, a lucide `Globe` icon and the `h2` `dykTitle` in `text-info`;
  - the fact's text in the reader's locale;
  - a link `source(card.source.name)` to `card.source.url`, `min-h-11`, same tab.
- **Result**: `Section` gains `didYouKnow`; `firstMatch()` uses `["learningCard", "didYouKnow"]` wherever it lists the learning card. `RunResult()` renders the card when `result.didYouKnow` is present.
- **Copy**: `messages.ts` gains `dykTitle` and `source(source)` with copy.md's text.
- **Fake**: `FakeQuestion` gains `didYouKnow?: Json`; `fakeRun()` sends it on a miss of that question.
- **Play test** `shows a did-you-know fact with its source link`: a miss shows the `complementary` region "Wusstest du?" after the "Merk dir das" region, with the fact and a "Quelle: Wikidata" link to its URL.
- **Docs**:
  - `game-rules.md`, result paragraph: under the learning card, a did-you-know card shows one shipped fact about the target with its source.
    The run id picks it, so the result does not change on reload; a completed run or a target without shipped content gets none.
  - `UBIQUITOUS_LANGUAGE.md`: Did-you-know card ("… holding one did-you-know fact") and Did-you-know fact move into the main table.
  - `prd-redesign.md`: every result row with the learning card reads "learning card, did-you-know card".
    The data table gains `| Did-you-know card | finished-run didYouKnow |`; Out of Scope reads "did-you-know phrases".
  - `screens.md`:
    - 06's order line reads "head, score line, learning card, did-you-know card, gap bar, then the sticky action bar";
    - 06 note 5 and 07 note 3 describe the card under the learning card, before the gap bar;
    - the intro's follow-up list names "the phrase card" instead of "the did-you-know card".
  - `copy.md`: `dykTitle` and `source` move from Follow-ups into Result.
  - `redesign/README.md`:
    - `DidYouKnowCard` joins the `features/play/` row; the follow-up sentence drops it as its example;
    - Status: the screen facts (Djenné, Thimphu, the Hungarian words) are examples and ship only as judged items.
  - `analysis.md`: the Misses row reads "One learning card and a did-you-know card".
  - `prototypes/F-Record.dc.html`: the fact reads "In Bhutans Hauptstadt gibt es keine Ampel. Den Verkehr an der Hauptkreuzung regelt ein Polizist von Hand."
  - `tools/annotations.json`: the `F-GameOver` and `F-Record` "Wusstest du?" notes say the fact is about the missed question's country and names none of the learning card's values.
  - `tools/capture-app.cjs`: the Mali and Bhutan results carry a fact card.
  - Re-render with `node docs/redesign/tools/render.cjs`. Keep `screens/F-Record.png`, `screens/annotated/F-Record.png` and `screens/annotated/F-GameOver.png`; restore every other re-rendered PNG.

Demo: `make db`, `make be`, `make fe`; miss a question about Germany; the card shows a DE fact and its source; reload shows it again; a completed run shows none.

### Acceptance criteria

- [ ] `cd backend && go test -count=1 -run TestPickDidYouKnow -v ./internal/quiz | grep -q -- '--- PASS: TestPickDidYouKnow ('`
- [ ] `make POSTGRES_DB="$POSTGRES_DB" be-integration TEST_ARGS='-count=1 -v -run=TestRun' | grep -q -- '--- PASS: TestRun ('`
- [ ] `make POSTGRES_DB="$POSTGRES_DB" be-integration TEST_ARGS='-count=1 -v -run=TestTimeout' | grep -q -- '--- PASS: TestTimeout ('`
- [ ] `jq -s -e 'length == 2 and all(.[]; .result.didYouKnow.kind == "fact" and (.result.didYouKnow.source.url | startswith("https://")))' backend/internal/contract/testdata/run-finished.json backend/internal/contract/testdata/run-timeout.json`
- [ ] `jq -e '.result.didYouKnow.kind == "fact"' backend/internal/contract/testdata/run-finished.json >/dev/null && cd frontend && pnpm exec vitest run src/test/api-contract.test.ts -t 'run-finished parses unchanged' --reporter=verbose | grep -q '✓.*run-finished parses unchanged'`
- [ ] `cd frontend && pnpm exec vitest run src/features/play/play.test.tsx -t 'shows a did-you-know fact with its source link' --reporter=verbose | grep -q '✓.*shows a did-you-know fact with its source link'`
- [ ] `sed '/^## Terms of follow-up PRDs/q' docs/UBIQUITOUS_LANGUAGE.md | grep -q '^| Did-you-know card |' && ! grep -q '^| Did-you-know fact .*prd-did-you-know' docs/UBIQUITOUS_LANGUAGE.md && grep -qi 'did-you-know card' docs/game-rules.md && grep -q 'learning card, did-you-know card' docs/prds/prd-redesign.md`
- [ ] `test "$(grep -c 'prd-did-you-know.md)\. It is absent until that PRD ships' docs/redesign/screens.md)" -eq 1 && grep -q 'learning card, did-you-know card, gap bar' docs/redesign/screens.md && grep -q '^| dykTitle | Wusstest du? | Did you know? |' docs/redesign/copy.md && ! sed -n '/^## Follow-ups/,$p' docs/redesign/copy.md | grep -q dykTitle && grep -q 'ship only as judged items' docs/redesign/README.md`
- [ ] `grep -q 'In Bhutans Hauptstadt gibt es keine Ampel' docs/redesign/prototypes/F-Record.dc.html && ! grep -q 'In Thimphu' docs/redesign/prototypes/F-Record.dc.html && ! grep -q 'here Thimphu' docs/redesign/tools/annotations.json && grep -q didYouKnow docs/redesign/tools/capture-app.cjs && test docs/redesign/screens/annotated/F-Record.png -nt docs/redesign/tools/annotations.json && test docs/redesign/screens/F-Record.png -nt docs/redesign/prototypes/F-Record.dc.html`
- [ ] Final gate: `make check && make POSTGRES_DB="$POSTGRES_DB" be-integration TEST_ARGS=-count=1`

## Phase 2: Phrase card

**Depends on**: 1

### Context

- `backend/internal/quiz/didyouknow.go — DidYouKnow, PickDidYouKnow()`, `didyouknow_test.go — TestPickDidYouKnow`.
- `backend/internal/quiz/httpapi/present.go — didYouKnow, presenter.state()`.
- `backend/internal/contract/quiz_integration_test.go — pinQuestion(), TestRun, TestTimeout`, new `TestDidYouKnowPhrases`; new `testdata/run-phrases.json`.
- `frontend/src/features/play/api.ts — resultSchema`; `did-you-know-card.tsx — DidYouKnowCard()`; `run-result.tsx — RunResult()`; `messages.ts — messages`; `play.test.tsx`.
- `frontend/src/index.css` — new `info-surface-2`; `frontend/src/test/api-contract.test.ts — calls`.
- `docs/game-rules.md`, `docs/UBIQUITOUS_LANGUAGE.md`, `docs/prds/prd-redesign.md`, `docs/prds/prd-did-you-know.md`.
- `docs/redesign/screens.md`, `design-system.md`, `copy.md`, `README.md`, `tools/capture-app.cjs`.

### What to build

A player misses a question about Hungary and, on about half of such runs, sees "Wusstest du? So spricht man in: Ungarn" with five Hungarian words, each tagged `lang="hu"`, the language line and the source.

- **Probe first**: `jq -e '.countries[] | select(.code == "HU") | .phraseSets | map(.id) == ["phrases.hu"]' backend/internal/country/dataset/countries.json`.
  If it fails, stop the run before writing code: the owner has not accepted `phrases.hu` yet.
- **Core**: `DidYouKnow` gains `Phrases *country.PhraseSet`; `PickDidYouKnow()` draws the kind as in the header, then a candidate of it.
- **Core test** `TestPickDidYouKnow` gains:
  - `a target with one phrase set gets that set`;
  - `every candidate of a one-fact one-set target is picked`, over run ids 0–31;
  - `one fact and ten phrase sets show the fact 35 to 65 times`, over run ids 0–99.
- **Presenter**: `didYouKnow` gains `Language *country.Names`, `Lang`, `Dir`, `Words []word`; `language` is `cat.Label(country.LabelLanguage, set.Language)`, an error when missing.
- **Contract**:
  - `pinQuestion(t, runID, position, typ, prompt, target)` stores `target` with options `target` first, then the first three of DE, FR, IT, ES that differ from it; existing callers pass `"DE"`.
  - `TestDidYouKnowPhrases`: load the catalogue, find HU, start runs until `PickDidYouKnow(hu, quiz.EndWrong, id)` gives phrases (fail after 32).
    Then serve position 0, pin `flag_name` on HU, answer option 1, and write the `run-phrases` golden. It asserts `kind` "phrases", `lang` "hu" and five words.
- **Frontend wire**: `phrasesCardSchema` with `kind: z.literal("phrases")`, `language: labelSchema`, `lang: z.string()`, `dir: z.enum(["ltr", "rtl"])`, `words: z.array(z.object({ key: z.enum(["hello", "thanks", "bye", "yes", "no"]), word: z.string(), transliteration: z.optional(z.string()) }))`, `source`.
  `didYouKnow` becomes `z.optional(z.discriminatedUnion("kind", [factCardSchema, phrasesCardSchema]))`. `api-contract.test.ts` adds `["run-phrases", (api) => getRun(api, "id")]`.
- **Card**: `DidYouKnowCard({ card, country })`, `country` from `result.fact.name` in the reader's locale. The phrases variant:
  - a lucide `MessageCircle` icon and the heading `phrasesTitle(country)`;
  - a `<dl>` of wrapping tiles on `bg-info-surface-2`; each tile a `<div>` (`flex-col-reverse`) of `<dt>` meaning, `foreground-muted`, and `<dd lang dir>` word, `foreground`, never clipped;
  - the transliteration under the word in an `aria-hidden` span;
  - under the grid, `phrasesLanguage(language)` and the source link.
- **Token**: `index.css` gains `--info-surface-2: #1e3550` and `--color-info-surface-2`.
- **Copy**: `messages.ts` gains `phrasesTitle(country)`, `phraseHello`, `phraseThanks`, `phraseBye`, `phraseYes`, `phraseNo`, `phrasesLanguage(language)`; the meaning of word key `k` is the `phrase*` key that names it.
- **Play test** `shows a phrase grid with lang and dir on each word`: a fake Hungarian set of five words; each `dd` has `lang="hu"` and `dir="ltr"`; the `dt`s read Hallo, Danke, Tschüss, Ja, Nein.
- **Docs**:
  - `game-rules.md`: the card holds a fact or a phrase set, each kind half the time when the target has both; a phrase set is up to five words in an official language other than German and English.
  - `UBIQUITOUS_LANGUAGE.md`: Phrase set moves into the main table; Did-you-know card reads "holding one did-you-know fact or one phrase set"; a follow-up table left empty takes its section with it.
  - `prd-redesign.md`: Out of Scope drops the did-you-know bullet.
  - `screens.md`: 06b notes 2 and 3 describe the phrase card and its source line; the intro drops "the phrase card", and a follow-up list left empty takes its line with it.
  - `prd-did-you-know.md`, Testing Decisions, Contract: the `run-phrases` golden pins a miss on HU, whose one phrase set is `phrases.hu`; the test retries the run until the selection function gives that run phrases.
  - `redesign/README.md`: the Follow-up PRDs cell drops `prd-did-you-know.md`; a cell left empty takes row 6 with it.
  - `design-system.md`:
    - the `info-surface-2` token row (`#1E3550`; words `foreground` 11.6:1, meanings `foreground-muted` 5.7:1);
    - the `DidYouKnowCard` row describes the built card instead of "Ships with": globe and fact with a 44 px source link, the speech-bubble phrases variant, the `<dl>` tiles, `lang` and `dir` on each word, the `aria-hidden` transliteration and the `<aside>`.
  - `copy.md`: the remaining Did you know rows move from Follow-ups into Result; a Follow-ups section left empty goes with its heading.
  - `tools/capture-app.cjs`: the Hungary result carries a `phrases.hu` card.

Demo: replay misses on Hungary until a run shows the phrase grid; a screen reader reads each word in Hungarian and skips the transliteration.

### Acceptance criteria

- [ ] `out=$(cd backend && go test -count=1 -run TestPickDidYouKnow -v ./internal/quiz) && grep -q -- '--- PASS: TestPickDidYouKnow (' <<<"$out" && grep -q -- '--- PASS: TestPickDidYouKnow/one_fact_and_ten_phrase_sets_show_the_fact_35_to_65_times' <<<"$out"`
- [ ] `make POSTGRES_DB="$POSTGRES_DB" be-integration TEST_ARGS='-count=1 -v -run=TestDidYouKnowPhrases' | grep -q -- '--- PASS: TestDidYouKnowPhrases'`
- [ ] `jq -e '.result.didYouKnow | .kind == "phrases" and .lang == "hu" and (.words | length) == 5' backend/internal/contract/testdata/run-phrases.json`
- [ ] `cd frontend && pnpm exec vitest run src/test/api-contract.test.ts -t 'run-phrases parses unchanged' --reporter=verbose | grep -q '✓.*run-phrases parses unchanged'`
- [ ] `cd frontend && pnpm exec vitest run src/features/play/play.test.tsx -t 'shows a phrase grid with lang and dir on each word' --reporter=verbose | grep -q '✓.*shows a phrase grid with lang and dir on each word'`
- [ ] `sed '/^## Terms of follow-up PRDs/q' docs/UBIQUITOUS_LANGUAGE.md | grep -q '^| Phrase set |' && ! sed -n '/^## Terms of follow-up PRDs/,$p' docs/UBIQUITOUS_LANGUAGE.md | grep -q prd-did-you-know && grep -qi 'phrase set' docs/game-rules.md && ! grep -q 'prd-did-you-know.md)\. It is absent until' docs/redesign/screens.md && grep -q 'info-surface-2' docs/redesign/design-system.md && ! grep -q '^| .DidYouKnowCard. | Ships with' docs/redesign/design-system.md && grep -q -- '--info-surface-2: #1e3550' frontend/src/index.css && ! sed -n '/^## Follow-ups/,$p' docs/redesign/copy.md | grep -q -e phrasesTitle -e phraseHello && ! sed -n '/^## Out of Scope/,$p' docs/prds/prd-redesign.md | grep -q prd-did-you-know && ! grep -q 'chooses with the selection function' docs/prds/prd-did-you-know.md && ! grep -q prd-did-you-know docs/redesign/README.md`
- [ ] Final gate: `make check && make POSTGRES_DB="$POSTGRES_DB" be-integration TEST_ARGS=-count=1`
