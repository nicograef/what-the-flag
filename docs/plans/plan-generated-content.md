# Plan: Generated content

> Source PRD: docs/prds/prd-generated-content.md. Written against the code as it stands after plan-simple-sharing lands. It touches no quiz, HTTP or database code and references only importer, country, review-dump and docs symbols that plan leaves.

## Goal

Facts, phrase sets and memory hooks come from two committed build-time layers, and only judged items reach the catalogue.
The importer derives facts and phrase sets from vendored data without a model.
The draft tool drafts facts and hooks with Claude, as a free dry run by default and as a paid batch only after the owner approves it.
A curator judges every item by id and hash. The importer emits the shipped items into `Country.Facts`, `Country.PhraseSets` and `Country.Hooks`.

## Architectural decisions

- **No migration, no route, no wire change.** Shipped items live in the embedded artefact (D13). The consumer plans (did you know, memory hooks) add selection, API and UI.
- **Boundary with the consumer plans.** This plan owns every importer, `country` schema, content-package and `data/` change, including the did-you-know item checks, phrase-set resolution and the hook id checks.
  The consumer plans own the quiz-core selection, the presenter, the frontend, the copy and `stats.sql`. Both state this boundary under their own Architectural decisions.
- **Files**, one writer each:

  | Path | Holds | Writer |
  | --- | --- | --- |
  | `data/generated/facts.derived.json`, `data/generated/phrase-sets.derived.json` | Derived items | The importer; `data/generated/` joins `ownedDirs` |
  | `data/drafted/facts.drafted.json`, `data/drafted/memory-hooks.drafted.json` | Drafted items and the `calls` map | The draft tool; an absent file reads as empty |
  | `data/facts.json`, `data/phrase-sets.json`, `data/memory-hooks.json` | `{"judgements": [...]}` sorted by id; `phrase-sets.json` also `wiktionaryCodes` | The curator and `make content-judge` |

- **Item JSON**: `{id, text {de, en}, source {name, url}, basis, hash}`; a phrase set has `language, lang, dir, words [{key, word, transliteration?}]` instead of `text`.
  A draft adds `refs`, `lead`, `model` and `contract`. Files are sorted by id and written with two-space `json.MarshalIndent` and a final newline.
- **Hash**: the first 12 hex characters of SHA-256 over the canonical JSON of `text`, `words`, `source` and `refs`. `basis`, `lang`, `dir`, `lead`, `model` and `contract` stay out.
- **Judgement JSON**: `{id, status, hash?, text?, words?, source?, reason?}`; status is `accepted`, `edited`, `rejected` or `written`.
- **Content package** `backend/internal/content/` (new): pure, reads only through an `fs.FS` rooted at the repository, writes nothing, imports `country` and joins depguard's `domain-core` file list.
  - `files.go — Files, Load()`: the generated, drafted and curated files, and later the vendored geography, statements and leads.
  - `item.go — Item, Judgement, Status, Item.Hash(), ParseID()`.
  - `resolve.go — Resolve(files, cat *country.Catalogue) Resolution`: per item a status (`generated`, `accepted`, `edited`, `rejected`, `written`, `stale`, `unverified`, `invalid`) with reasons, the shipped items per country, and the gate problems in `Resolution.Problems`.
  - An item is invalid when shipping its generated form would fail a per-item check: languages, length, a guard, a consumer check. Only an edit ships it.
  - `stamp.go — MarshalCurated() []byte` renders a curated file; the importer writes it through its `os.Root`.
- **Importer stages** in `backend/cmd/importdata`:
  - `main.go — pipeline(src sources) (stages, error)` (new) runs build and validate, then `content.go — contentStage(ds, src) (derived map[string][]byte, warnings []string, res content.Resolution, err error)` (new) runs 6a derive and 6b judge.
  - `stages` holds `all` and `derived` (path to bytes) and the `Resolution`. The error is set only by a build or derive failure; 6b gate problems sit in `Resolution.Problems`.
  - A build or derive failure writes nothing. Gate problems write only `data/generated/`, then fail. `-check` never writes.
- **`make content-judge` is an importer mode**, not a draft-tool mode: `importdata -judge=<status> -ids=<glob>`. Only the importer holds every item's fresh status.
  `-ids` matches with `path.Match`, so `fact.*.landlocked` works. The recipe reads `STATUS` and `IDS` as quoted shell variables, as `hide-run` reads `RUN`.
- **`country` schema**: `Country` gains `Facts []Fact`, `PhraseSets []PhraseSet`, `Hooks []Hook`, always written as arrays.
  - `Fact{ID, Text Names, Source Source}`, `PhraseSet{ID, Language, Lang, Dir, Words []Word, Source}`, `Hook{Attribute, Text Names}`, `Source{Name, URL}`.
  - `Word{Key, Word, Transliteration}`; `Key` is one of `hello`, `thanks`, `bye`, `yes`, `no`.
  - `country.NewCatalogue(ds Dataset) *Catalogue` (new) lets the importer resolve against the dataset it just built; `Load()` uses it.
- **Card-value labels** (card-value guard and hook guard): after normalising, every whole-word occurrence of the target's own de and en name is blanked before labels match.
  Names such as Dschibuti, São Tomé, Sierra Leone, South Africa, Guinea-Bissau and the two Kongos hold a capital, language, continent or neighbour label.
- **Draft tool** `backend/cmd/contentdraft` (new), on `github.com/anthropics/anthropic-sdk-go/v2`:
  - `make content-draft SCOPE='<codes and hook ids>'` is a dry run: it calls only the token-counting endpoint. `SPEND=1` runs the paid batch.
  - `CONTENT_MODEL ?= claude-opus-5-5` in the Makefile; the owner confirms the model with each batch.
  - Each call sends adaptive thinking (Opus 5.5 always thinks), effort `medium`, `max_tokens` 4,000 for a fact call and 2,000 for a hook call, and a JSON-schema `output_config.format`.
  - No server-side fallback: a refusal or a `max_tokens` stop is a failed call and stops the batch.
  - The model sits behind `model.go — model` (`countTokens`, `draft`). Tests fake it with recorded replies from `testdata/`.
  - `contract.go — contractVersion(kind)`: the first 12 hex characters of SHA-256 over the kind's embedded prompt and its reply schema. A prompt edit redrafts only its own kind; there is no version constant to bump.
  - A draft's `basis` holds the values of its cited refs, plus its lead id and that lead's revision.
- **Spend**: no criterion, lane or implementer runs `SPEND=1`. Each paid batch waits for the owner's approval of its dry run (AGENTS.md rule, phase 6).
- **Vendored inputs**:
  - `data/sources/wikidata/geography.rq` + `.csv` (phase 3): header `iso2,property,item,labelEn,labelDe,elevation`. Rows for P610, P1589 and P1622 on best-rank statements.
    Elevations are normalised to metres (`psn:P2044`). Labels fall back to `mul` as in `capitals.rq`.
  - `heritage.rq` + `.csv` (phase 6): header `iso2,site,labelEn,labelDe,articleDe,articleEn,sitelinks`.
  - `sitelinks.rq` + `.csv` (phase 6): header `iso2,item,articleDe,articleEn,flag,flagArticleDe,flagArticleEn`.
  - `data/sources/wiktionary/` (phase 5): `manifest.csv` (`entry,title,revision,url`), one `<entry>.html` per entry holding the rendered translations section, `LICENSE` (CC BY-SA 4.0).
  - `data/sources/wikipedia/` (phase 6): `manifest.csv` (`id,lang,title,revision,url`), `<lang>/<Qid>.txt` plain-text leads, `LICENSE` (CC BY-SA 4.0).
    A lead's id is `<lang>:<Qid>`. The fetch takes each lead and its revision id from one TextExtracts request at the current revision.
  - CLDR (phase 5): `supplemental/likelySubtags.json` and `scriptMetadata.json` (cldr-core package root, inference from the cldr-json layout).
- **Docs follow the phases**: `decisions.md` gains the next free D number. Glossary rows move to the main table as their thing ships, without the PRD column.
  Credits gain Wiktionary in phase 5 and Wikipedia in phase 6, reaching copy.md's follow-up text.
- **Cuts beyond the PRD**:
  - The Wikidata-lexeme coverage probe goes. The did-you-know checks need a Latin transliteration for every non-Latin word, and lexemes carry no systematic transliteration (inference). Wiktionary is the input.
  - The leads' as-of re-pin goes. TextExtracts serves only the current revision (inference); the manifest records each revision id and the fetch date, as Wikidata records its fetch date.
  - Gate rules are pinned once, in `TestResolve`, not in `TestImporterRejects`. The `wiktionaryCodes` checks run in the derive stage and are rows of `TestExtractPhrases`.
  - No depguard rule keeps the server from importing `content` or the SDK. Go links only imported packages, and nothing in the server imports them; an AGENTS.md line states the rule.
  - Tool settings are constants in `contentdraft` (`max_tokens`, effort, the 200-call cap); only the model id is a flag.
  - The contract version is derived from the prompt files, so no `TestContractVersion` guards a manual bump.

## Inventory

- `backend/cmd/importdata/main.go — main(), run()` — flags and exit paths; gains `pipeline()`, the write-only-derived path and the `-judge` mode.
- `backend/cmd/importdata/output.go — ownedDirs, render(), write(), compare(), strayEntries()` — `data/generated/` joins the owned folders.
- `backend/cmd/importdata/sources.go — sources, mledozeCountry, readSources(), readStrict()` — `area` and `landlocked`; the content files join `sources`.
- `backend/cmd/importdata/build.go — build(), validate(), problems, cldrGaps()` — the stage order and the `warn:` report lines.
- `backend/cmd/importdata/build_test.go — TestImporterRejects` — prior art for table tests; unchanged.
- `backend/internal/country/schema.go — Country, Names, Dataset`; `catalogue.go — Load(), Catalogue, Label()` — shipped fields and `NewCatalogue()`.
- `backend/cmd/datareview/main.go — main(), dump()` — no flags today; gains `-root` and the content section.
- `backend/.golangci.yml — depguard domain-core` — the content package joins.
- `backend/go.mod` — the Anthropic SDK and `golang.org/x/net` (HTML reader) become direct requirements.
- `scripts/fetch-data-sources.sh` — `ALL_SOURCES`, the `wikidata` and `cldr` blocks, the Replace section.
- `data/sources/wikidata/capitals.rq` — the label-fallback pattern the new queries copy.
- `data/SOURCES.md` (the "curates three files" line), `NOTICE`, `AGENTS.md`, `Makefile — CLASS_developer, data, data-check, data-review`.
- `frontend/src/app/messages.ts — credits`; `docs/redesign/copy.md` — the `credits` follow-up row and its note under Follow-ups.
- `docs/decisions.md`, `docs/UBIQUITOUS_LANGUAGE.md` — "Terms of follow-up PRDs".
- `docs/prds/prd-generated-content.md` — the card-value guard bullet, the Modules table, the leads re-pin line, the lexeme bullets, the Licence credit line, Testing Decisions, Further Notes.
- `docs/prds/prd-did-you-know.md` — the Boundaries row on phrase-set checks, Testing Decisions' Importer bullets.
- `docs/prds/prd-quiz-knowledge.md` — "Sources and licences" status cells.

## Open questions / Risks

- **No shipped content until the owner judges.** Every phase ships an empty `facts`, `phraseSets` and `hooks` per country.
  The did-you-know golden needs one accepted DE fact; the memory-hooks golden needs the written `hook.DE.flag`. Each is the owner's judgement after phase 2 and phase 4.
- **First paid batch.** Run a scope of about five countries first. 4,000 tokens may not hold thinking plus three drafts at effort `medium`. A truncated reply stops the batch and its finished calls stay recorded.
- **Wiktionary layout.** The extractor picks each entry's table by its gloss, pinned per entry in code. A layout change upstream fails the derive stage loudly, never silently.
- **Fetch load.** Wikidata rate-limits during outages (the script's 65 s retry). The leads come to about 1,700 pages in batches of 20 titles; the fetch runs once per phase that adds a source.
- **Copy guard limits.** It cannot catch a close translation of the other language's lead. The prompt contract and the curator's read cover that.

## Phase 1: Derived facts from the catalogue

**Depends on**: none

### Context

- `backend/cmd/importdata/main.go — run()`, `output.go — ownedDirs, render(), write(), compare()`, `sources.go — mledozeCountry, sources, readSources()`, `build.go — build()`; new `derive.go`, `derive_test.go`, `content.go`, `main_test.go`.
- `backend/internal/country/schema.go — Country`, `catalogue.go — Load()`.
- `backend/internal/country/dataset/countries.json` (regenerated); `backend/.golangci.yml`.
- `data/SOURCES.md`, `NOTICE`, `AGENTS.md` (Layout `data/` row, Backend rules), `docs/decisions.md`, `docs/UBIQUITOUS_LANGUAGE.md`, `docs/prds/prd-generated-content.md` (card-value guard bullet, Testing Decisions, Further Notes D row).

### What to build

`make data` writes `data/generated/facts.derived.json` with the six catalogue-derived kinds. A judgement in `data/facts.json` ships a fact into `Country.Facts`.

- **Content package** (new): `item.go`, `files.go`, `resolve.go`, `guard.go`, `numbers.go` with their tests.
  - `ParseID()` reads `fact.<CC>.<key>`. A written fact's key is kebab-case, no derived kind name and no `Q\d+` or `P\d+`.
  - `Resolve()` applies the status table of the PRD and the Gate rules: a stale hash; an id no generated file holds, unless written; a missing field or broken status rule; a duplicate id in one file; shipped text missing de or en or over 140 characters; the card-value guard; the number check on edits; a written id a generator holds; a fact whose pool code is unknown.
  - `guard.go — CardValueGuard(), normalise()`: NFKC, lower case, punctuation as spaces, whitespace collapsed.
    It then blanks every whole-word occurrence of the target's own de and en name, and whole-word matches the target's capital, continent, official-language, currency, calling-code and neighbour labels in de and en. A trailing German "s" is allowed.
  - `numbers.go — FormatNumber(), NumbersIn(), NumberCheck()`: de groups with "." and decimals with ","; en the reverse. An edit's numbers must equal a basis value at the shown precision.
- **Importer**:
  - `mledozeCountry` gains `Area` and `Landlocked`. `sources` gains `content content.Files`, read in `readSources()` through `content.Load(root.FS())`.
  - `derive.go — deriveFacts()` (new): `landlocked`, `doubly-landlocked`, `area-rank`, `area-vs-germany`, `currency-shared`, `calling-code-shared` with the PRD's templates, (1) and (n) forms, bands, 5 % edge gap, `{r}` rule and sources.
    `basis` holds the literal inputs. A text over 140 characters is a problem.
  - `content.go — contentStage()` (new), with the header's signature: 6a renders the derived file; 6b calls `content.Resolve()` against `country.NewCatalogue(ds)` and fills `Country.Facts` sorted by id.
  - `main.go — pipeline()` (new) with the header's signature; `run()` applies the write rules of the header.
    One `warn:` line lists the pool countries without a shipped fact.
  - `output.go`: `ownedDirs` gains `data/generated`; `write()` takes the folders it may touch.
- **Country**: `Fact`, `Source` and `Country.Facts`; `NewCatalogue()`.
- **Curated file**: `data/facts.json` is `{"judgements": []}`.
- **Lint**: `"**/internal/content/*.go"` joins `domain-core`.
- **Docs**:
  - `decisions.md` gains the next free D number with the PRD's decision text. The PRD's Further Notes row names that number.
  - The PRD's card-value guard section gains: "Whole-word occurrences of the target's own de and en names are blanked first, so "Dschibuti – …" does not hit the capital Dschibuti."
  - The PRD's Importer testing bullets read: "each Gate rule is a row of `TestResolve`"; "`TestJudgeFailureWritesOnlyDerived`: a Judge failure still writes the derived files; `-check` writes nothing".
  - The glossary main table gains Content item, Derived item, Written item, Judgement, Stale judgement, Shipped item and Card-value guard.
  - `SOURCES.md`: the mledoze row names `landlocked` and `area`; "The project curates three files" becomes count-free; the curated table gains `facts.json`; a line names `data/generated/` as importer output.
  - `NOTICE` lists `data/facts.json` and `data/generated/` under ODbL-1.0.
  - AGENTS.md: the `data/` row names generated content. Backend gains "- `internal/content` is pure; only the importer, the review dump and the draft tool import it."
- **Tests**:
  - `content`:
    - `TestResolve`: one row per status (`status generated`, `status accepted`, `status edited`, `status rejected`, `status written`, `status stale`, `status invalid`) and per gate failure (`stale hash`, `unknown id`, `duplicate id`, `written id a generator holds`, `written key Q42`, `over 140 characters`, `unknown pool code`).
    - `TestCardValueGuard`: a capital fails; "Afrikas" matches "Afrika"; "Europa" does not match "Euro"; `own name holds capital` (a DJ fact passes); `own name holds continent` (a ZA en fact passes).
    - `TestNumberCheck`: an edit carrying an old value fails.
  - `importdata`:
    - `TestDeriveFacts` in `derive_test.go` over a literal source set: the (1) and (n) forms, de and en numbers, an edge gap under 5 %, a smallest band, doubly landlocked beside a coastal neighbour, a multi-currency holder counted.
    - `TestJudgeFailureWritesOnlyDerived` in `main_test.go` over `run()` on a temp root: row `judge failure` writes only `data/generated/`; row `check` writes nothing.

### Acceptance criteria

- [x] `cd backend && go test ./internal/content -count=1 -run '^TestResolve$' -v | grep -cE -- '--- PASS: TestResolve/(stale_hash|unknown_id|duplicate_id|written_id_a_generator_holds|written_key_Q42|over_140_characters|unknown_pool_code) ' | grep -qx 7`
- [x] `cd backend && go test ./internal/content -count=1 -run '^TestResolve$' -v | grep -cE -- '--- PASS: TestResolve/status_(generated|accepted|edited|rejected|written|stale|invalid) ' | grep -qx 7`
- [x] `cd backend && go test ./internal/content -count=1 -run '^TestCardValueGuard$' -v | grep -cE -- '--- PASS: TestCardValueGuard/own_name_holds_(capital|continent) ' | grep -qx 2`
- [x] `cd backend && go test ./internal/content -count=1 -run '^TestNumberCheck$' -v | grep -q -- '--- PASS: TestNumberCheck '`
- [x] `cd backend && go test ./cmd/importdata -count=1 -run '^TestDeriveFacts$' -v | grep -q -- '--- PASS: TestDeriveFacts '`
- [x] `cd backend && go test ./cmd/importdata -count=1 -run '^TestJudgeFailureWritesOnlyDerived$' -v | grep -cE -- '--- PASS: TestJudgeFailureWritesOnlyDerived/(judge_failure|check) ' | grep -qx 2`
- [x] `make data-check && jq -e '[.items[].id] | (index("fact.LI.doubly-landlocked") != null) and (index("fact.UZ.doubly-landlocked") != null) and (index("fact.ML.landlocked") != null)' data/generated/facts.derived.json`
- [x] `jq -e '.countries | length == 197 and all(.[]; (.facts | type) == "array")' backend/internal/country/dataset/countries.json && jq -e '(.judgements | type) == "array"' data/facts.json`
- [x] `grep -q '"\*\*/internal/content/\*.go"' backend/.golangci.yml && grep -q '^- .internal/content. is pure' AGENTS.md`
- [x] `grep -Eq '^- D[0-9]+: Content comes from two committed build-time layers' docs/decisions.md && grep -Eq '^\| Stale judgement \| [^|]+ \| [^|]+ \|$' docs/UBIQUITOUS_LANGUAGE.md && grep -q 'data/facts.json' NOTICE && grep -q '^| .facts.json. |' data/SOURCES.md && ! grep -q 'curates three files' data/SOURCES.md`
- [x] `grep -q 'own de and en names are blanked first' docs/prds/prd-generated-content.md && ! grep -q 'Gate rule joins the table of' docs/prds/prd-generated-content.md && grep -Eq '^\| .docs/decisions.md. \| D[0-9]+: content comes' docs/prds/prd-generated-content.md`
- [x] `make check && make POSTGRES_DB="$POSTGRES_DB" be-integration TEST_ARGS=-count=1`

## Phase 2: Judge and review

**Depends on**: 1

### Context

- `backend/cmd/importdata/main.go — run(), pipeline()`; `backend/internal/content/resolve.go — Resolution`; new `backend/internal/content/stamp.go`, `stamp_test.go`.
- `backend/cmd/datareview/main.go — main(), dump()`.
- `Makefile — CLASS_developer, data-review`; `AGENTS.md` (Make targets); `docs/prds/prd-generated-content.md` (Modules table).

### What to build

The curator reads `make data-review`, then accepts a whole kind with `make content-judge STATUS=accepted IDS='fact.*.landlocked'` and reruns `make data`.

- `content/stamp.go — Stamp(judgements, resolution, status, glob)` (new) and `MarshalCurated()`:
  - writes `accepted` or `rejected` entries with each matching item's current hash and keeps the file sorted;
  - a glob re-stamps a stale `accepted` or `rejected` judgement with the current hash;
  - refuses an invalid item;
  - a glob never stamps an `edited` judgement; an exact id re-stamps one only when its number check passes.
- `importdata -judge=<status> -ids=<glob>` in `run()`:
  - takes `pipeline()`'s `Resolution` and stamps from it even when `Resolution.Problems` is non-empty; only a build or derive failure stops it;
  - writes only the curated file of the matched ids' kind through its `os.Root`, prints the stamped ids, exits 0;
  - a glob that matches nothing fails.
- `Makefile`:
  - `content-judge` (`## Stamp judgements in a curated file (STATUS=accepted|rejected|edited IDS=<glob>)`) passes `-judge="$$STATUS" -ids="$$IDS"`, and joins `CLASS_developer`;
  - `data-review` runs `datareview -root ..`; its help reads `## Print one fixed-seed question per case and every unjudged content item as Markdown`.
- `datareview` gains the `-root` flag (new) and a `## Content` section after the question dump, read with `content.Load()` and `content.Resolve()` against `country.Load()`:
  - one `### <status>` block each for generated, stale, unverified and invalid items;
  - one line per item: id, de, en, source URL, basis, and the reasons.
- AGENTS.md lists `make content-judge`. The PRD's Modules table moves `make content-judge` from the draft tool row to the importer row.
- `TestStamp` rows: `glob stamps generated`, `glob skips edited`, `exact id restamps passing edit`, `refuses invalid`, `restamps stale accepted`.

### Acceptance criteria

- [x] `cd backend && go test ./internal/content -count=1 -run '^TestStamp$' -v | grep -cE -- '--- PASS: TestStamp/(glob_stamps_generated|glob_skips_edited|exact_id_restamps_passing_edit|refuses_invalid|restamps_stale_accepted) ' | grep -qx 5`
- [x] `make data-review | sed -n '/^## Content$/,$p' | grep -q 'fact\.LI\.doubly-landlocked'`
- [x] `make help | grep -q 'content-judge' && grep -q '^data-review:.*content item' Makefile && grep -q '^| .make content-judge. |' AGENTS.md && grep -Eq '^\| Importer \|.*make content-judge' docs/prds/prd-generated-content.md`
- [x] `make check && make POSTGRES_DB="$POSTGRES_DB" be-integration TEST_ARGS=-count=1`

## Phase 3: Geography facts from Wikidata

**Depends on**: 1

### Context

- `scripts/fetch-data-sources.sh` — the `wikidata` block and the Replace section; `data/sources/wikidata/capitals.rq`.
- `backend/internal/content/files.go — Files, Load()`; new `backend/internal/content/geography.go`.
- `backend/cmd/importdata/derive.go — deriveFacts()`, `derive_test.go — TestDeriveFacts`.
- `data/SOURCES.md` (Wikidata row), `NOTICE` (Wikidata pin).

### What to build

`make data` adds `highest-point`, `lowest-point` and `driving-side` facts from a vendored Wikidata geography query.

- `data/sources/wikidata/geography.rq` (new) and its CSV of the header decision, CRLF as served. The `wikidata` source fetches it beside `capitals.csv`; run `scripts/fetch-data-sources.sh wikidata` once.
- `content/geography.go — ReadGeography()` (new) reads the CSV strictly and checks its header. `content.Load()` calls it into `Files.Geography`, which phase 6's statements read too.
- `deriveFacts()` reads `src.content.Geography` and gains the three kinds:
  - highest point when the point and its elevation are present;
  - lowest point only below 0;
  - driving side only for left-hand traffic.
  Place names take the de and en labels; the card links the point's or the country's Wikidata page.
- A property or elevation with several rows for one country gives no item, and so does a point without a label. One `warn:` line each lists them.
- `TestDeriveFacts` gains the rows `lowest point above sea level` and `two truthy values`.
- `SOURCES.md` and `NOTICE` name `geography.rq` and its fetch date.

### Acceptance criteria

- [x] `head -n1 data/sources/wikidata/geography.csv | grep -q '^iso2,property,item,labelEn,labelDe,elevation'`
- [x] `cd backend && go test ./cmd/importdata -count=1 -run '^TestDeriveFacts$' -v | grep -cE -- '--- PASS: TestDeriveFacts/(lowest_point_above_sea_level|two_truthy_values) ' | grep -qx 2`
- [x] `make data-check && jq -e 'any(.items[]; .id == "fact.DE.highest-point") and any(.items[]; .id == "fact.GB.driving-side")' data/generated/facts.derived.json`
- [x] `grep -q 'geography.rq' data/SOURCES.md && grep -q 'geography.rq' NOTICE`
- [x] `make check && make POSTGRES_DB="$POSTGRES_DB" be-integration TEST_ARGS=-count=1`

## Phase 4: Written memory hooks

**Depends on**: 2, 3

### Context

- `backend/internal/content/files.go — Load()`, `item.go — ParseID()`, `resolve.go — Resolve()`, `guard.go — normalise(), CardValueGuard()`.
- `backend/cmd/importdata/content.go — contentStage()`; `backend/internal/country/schema.go — Country`; `countries.json`.
- `data/SOURCES.md`, `NOTICE`, `docs/UBIQUITOUS_LANGUAGE.md`.

### What to build

A curator writes `hook.DE.flag` into `data/memory-hooks.json`, and `make data` ships it into `Country.Hooks`.

- `data/memory-hooks.json` (new) is `{"judgements": []}`; `Load()` reads it, and `data/drafted/memory-hooks.drafted.json` when present.
- `ParseID()` reads `hook.<CC>.<attribute>`. The attribute list is `flag`, `capital`, `region`, `currency`, `language`, `calling_code`, `neighbour`.
  `Resolve()` fails on a target outside the pool and on an attribute outside the list.
- `guard.go — HookGuard()`: a hook names no pool country but its target, and its neighbours for `neighbour`. It names no capital, continent, currency or language label but the target's own values of its attribute.
  Labels match as in the card-value guard, the own-name blanking step included.
- `Country.Hooks` holds `{attribute, text}` of each shipped hook, sorted by attribute; the source stays out.
- `TestHookGuard` rows: `names another country` fails; `neighbour hook names neighbour` passes; `region hook names another continent` fails; `own name holds a country name` (a GW hook naming Guinea-Bissau) passes.
  `TestResolve` gains `hook target not in pool` and `hook attribute unknown`.
- The glossary main table gains Hook guard. `SOURCES.md` and `NOTICE` list `memory-hooks.json`.

### Acceptance criteria

- [ ] `cd backend && go test ./internal/content -count=1 -run '^TestHookGuard$' -v | grep -cE -- '--- PASS: TestHookGuard/(names_another_country|neighbour_hook_names_neighbour|region_hook_names_another_continent|own_name_holds_a_country_name) ' | grep -qx 4`
- [ ] `cd backend && go test ./internal/content -count=1 -run '^TestResolve$' -v | grep -cE -- '--- PASS: TestResolve/hook_(target_not_in_pool|attribute_unknown) ' | grep -qx 2`
- [ ] `make data-check && jq -e '.countries | all(.[]; (.hooks | type) == "array")' backend/internal/country/dataset/countries.json && jq -e '(.judgements | type) == "array"' data/memory-hooks.json`
- [ ] `grep -Eq '^\| Hook guard \| [^|]+ \| [^|]+ \|$' docs/UBIQUITOUS_LANGUAGE.md && grep -q 'data/memory-hooks.json' NOTICE && grep -q '^| .memory-hooks.json. |' data/SOURCES.md`
- [ ] `make check && make POSTGRES_DB="$POSTGRES_DB" be-integration TEST_ARGS=-count=1`

## Phase 5: Derived phrase sets from Wiktionary

**Depends on**: 3, 4

### Context

- `scripts/fetch-data-sources.sh` — `ALL_SOURCES`, the `cldr` block, the Replace section.
- `backend/cmd/importdata/sources.go — readSources()`, `content.go — contentStage()`; new `wiktionary.go`, `wiktionary_test.go`.
- `backend/internal/content/files.go — Load()`, `item.go — ParseID()`, `resolve.go — Resolve()`; new `phrases.go`, `phrases_test.go`.
- `backend/internal/country/schema.go — Country`; `countries.json`; `backend/go.mod`.
- `frontend/src/app/messages.ts — credits`; `data/SOURCES.md`, `NOTICE`, `docs/prds/prd-quiz-knowledge.md` (CLDR and Wiktionary cells), `docs/prds/prd-generated-content.md` (the lexeme bullets, Further Notes order of work), `docs/prds/prd-did-you-know.md` (Boundaries, Testing Decisions).

### What to build

`make data` writes `data/generated/phrase-sets.derived.json` from five vendored Wiktionary translation tables. A judged set ships into `Country.PhraseSets` of every country where its language is official.

- **Fetch**:
  - A `wiktionary` source: the rendered translations section of hello, thank you, goodbye, yes and no, or of the subpage an entry moved them to.
    `action=parse` returns the HTML and its revision id. The manifest and `LICENSE` follow the header decision.
  - The `cldr` source adds `likelySubtags.json` and `scriptMetadata.json`. Run `scripts/fetch-data-sources.sh wiktionary cldr` once.
- **Extraction**: `importdata/wiktionary.go — extractPhrases()` (new) on `golang.org/x/net/html`.
  - Per entry, the table whose gloss matches the one pinned in code. Per language, its first listed term and the rendered `tr` transliteration.
  - The entries map to the word keys `hello`, `thanks`, `bye`, `yes`, `no`.
  - `wiktionaryCodes` in `data/phrase-sets.json` maps catalogue codes that differ (`bs`, `hr`, `sr` to `sh`, `sr` with `Cyrl`; `zh` to `cmn`).
  - `importdata/wiktionary.go — checkWiktionaryCodes()` (new), called from `contentStage()`: a mapping to itself, or to a code no table holds, is a derive problem. One `warn:` line lists the official languages without a row.
- **Derive**: one set `phrases.<lang>` per pool official language other than de and en with at least one word.
  - `lang` is the language code; `dir` comes from the script metadata of the mapped script, else the likely script.
  - The source is Wiktionary with the hello entry's URL; `basis` lists all five entries and revisions.
- **Checks** in `content/phrases.go — CheckPhraseSet(), PhraseSetsFor()` (new), joined into `Resolve()`:
  - `ParseID()` reads `phrases.<lang>` and `phrases.<lang>.<CC>`, the latter limited to pool country `<CC>`;
  - the did-you-know checks: language unknown; limited to a country where it is not official; de or en; under four words; a word key outside the five; `dir` not `ltr` or `rtl`; `lang` not the code or the code plus subtags; a non-Latin word without a transliteration, or a Latin word with one;
  - per official language, the set limited to the country, else the unlimited set, into `Country.PhraseSets` sorted by id;
  - one `warn:` line lists the official languages without a shipped set.
- **Country**: `PhraseSet`, `Word` and `Country.PhraseSets` of the header.
- `data/phrase-sets.json` (new): `wiktionaryCodes` and `{"judgements": []}`.
- **Docs**:
  - Credits read "…, Wikimedia Pageviews, Wiktionary; Flaggen: …" and "…, Wikimedia pageviews, Wiktionary; Flags: …".
  - `SOURCES.md` gains the Wiktionary row and `phrase-sets.json`, and its CLDR row names likely subtags and script metadata. `NOTICE` gains Wiktionary under CC BY-SA 4.0 and `data/phrase-sets.json` under ODbL-1.0.
  - The generated-content PRD's lexeme bullets state the decision and its reason; its Further Notes order item 2 reads "The derived phrase sets from Wiktionary". The knowledge PRD's CLDR and Wiktionary cells say vendored.
  - `prd-did-you-know.md` Boundaries: the row reads "Phrase-set checks and resolution per country | This PRD specifies them; [prd-generated-content.md](prd-generated-content.md) implements them".
  - `prd-did-you-know.md` Testing Decisions, Importer: "this PRD's checks are rows of `TestCheckPhraseSet` and `TestResolve` in the content package, each on a written item"; "`TestPhraseSetsFor` pins the resolution: a limited phrase set replaces the unlimited one only for its country".
- **Tests**:
  - `TestExtractPhrases` over literal HTML rows: the first translation, a rendered transliteration, a missing transliteration, a mapped code, `wiktionary code maps to itself`, `wiktionary code without a table`.
  - `TestCheckPhraseSet`, one row per did-you-know check.
  - `TestPhraseSetsFor`: a limited set replaces the unlimited one only for its country.

- **Judging phrase sets**: `make content-judge` routes each id to the curated file of its kind (`phrase.*` → `data/phrase-sets.json`) and keeps that file's other keys, such as `wiktionaryCodes`. `TestStamp` gains `phrase set judged into its own file`.

### Acceptance criteria

- [ ] `cd backend && go test ./cmd/importdata -count=1 -run '^TestExtractPhrases$' -v | grep -cE -- '--- PASS: TestExtractPhrases/wiktionary_code_(maps_to_itself|without_a_table) ' | grep -qx 2`
- [ ] `cd backend && go test ./internal/content -count=1 -run '^TestCheckPhraseSet$' -v | grep -q -- '--- PASS: TestCheckPhraseSet '`
- [ ] `cd backend && go test ./internal/content -count=1 -run '^TestPhraseSetsFor$' -v | grep -q -- '--- PASS: TestPhraseSetsFor '`
- [ ] `test -s data/sources/wiktionary/manifest.csv && test -s data/sources/wiktionary/LICENSE && jq -e '.supplemental.likelySubtags' data/sources/cldr/supplemental/likelySubtags.json >/dev/null && jq -e '.scriptMetadata' data/sources/cldr/scriptMetadata.json >/dev/null`
- [ ] `make data-check && jq -e 'any(.items[]; .id == "phrases.hu")' data/generated/phrase-sets.derived.json && jq -e '.countries | all(.[]; (.phraseSets | type) == "array")' backend/internal/country/dataset/countries.json`
- [ ] `grep -q 'Wikimedia Pageviews, Wiktionary; Flaggen' frontend/src/app/messages.ts && grep -q 'Wiktionary' NOTICE && grep -q '^| .phrase-sets.json. |' data/SOURCES.md && ! grep -qiE 'lexeme coverage query|coverage query over lexemes' docs/prds/prd-generated-content.md`
- [ ] `! grep -q 'TestImporterRejects' docs/prds/prd-did-you-know.md && grep -q 'TestPhraseSetsFor' docs/prds/prd-did-you-know.md && grep -q 'This PRD specifies them' docs/prds/prd-did-you-know.md`
- [ ] `make check && make POSTGRES_DB="$POSTGRES_DB" be-integration TEST_ARGS=-count=1`

## Phase 6: Draft tool dry run for facts

**Depends on**: 5

### Context

- `scripts/fetch-data-sources.sh` — `ALL_SOURCES`, the `wikidata` block, the Replace section.
- `backend/internal/content/files.go — Load()`, `geography.go — ReadGeography()`; new `statements.go`, `leads.go`; `backend/go.mod`.
- New `backend/cmd/contentdraft/` (`main.go`, `calls.go`, `contract.go`, `model.go`, `prompts/facts.md`, tests).
- `Makefile — CLASS_developer`; `AGENTS.md`; `frontend/src/app/messages.ts — credits`; `docs/redesign/copy.md` (Follow-ups `credits` row and its note).
- `data/SOURCES.md`, `NOTICE`, `docs/prds/prd-quiz-knowledge.md` (Wikidata and Wikipedia cells), `docs/prds/prd-generated-content.md` (the re-pin line, the Licence credit line, the Further Notes `messages.ts` row).

### What to build

`make content-draft SCOPE='ML DE'` prints each fact call, the skipped calls, their input tokens and the worst-case output tokens, and drafts nothing.

- **Fetch**:
  - `heritage.rq` and `sitelinks.rq` (new) join the `wikidata` source.
  - A `wikipedia` source reads both CSVs and fetches the de and en leads of each country article, of its three heritage sites with the most sitelinks (ties by id), and of its flag article.
    The leads go to `data/sources/wikipedia/<lang>/<Qid>.txt` with the manifest and `LICENSE`. Run `scripts/fetch-data-sources.sh wikidata wikipedia` once.
- **Content**: `statements.go — ReadHeritage(), ReadSitelinks(), Statements()` and `leads.go — ReadLeads()` (new); `Load()` reads them.
  A statement ref is subject, property, value. A catalogue ref is target, attribute, value.
- **Draft tool** `backend/cmd/contentdraft/` (new):
  - `main.go — main(), run()`: flags `-scope`, `-model`, `-spend`, and `-root ..`. The API key comes only from the environment.
  - `calls.go — planCalls()`: one call per country code in scope, at most 200 calls.
    - A call sends the country's statements, its de and en leads with their ids, and the anchors already covered: derived kinds (P610 and its point, P1589 and its point, P1622) and judged drafts.
    - The inputs hash is SHA-256 over `contractVersion("fact")` and everything sent. A call whose hash equals its `calls` entry is skipped.
  - `contract.go — contractVersion(), factPrompt()` with `prompts/facts.md` (embedded): the PRD's prompt contract, quoting the knowledge and did-you-know editorial rules.
    The reply schema is `{drafts: [{anchor, text {de, en}, refs, lead}]}`; `lead` is an enum of the call's lead ids. `contractVersion()` follows the header decision.
  - `model.go — model, anthropicModel`: `countTokens()` over `client.Messages.CountTokens`; `draft()` is wired in phase 7.
  - The dry run prints one line per call and per skip, the input-token total, and calls × 4,000 as worst-case output, thinking included. It never calls `draft()`.
- `Makefile`: `content-draft` (`## Dry-run a draft batch, or spend with SPEND=1 after the owner's approval (SCOPE=<codes and hook ids>)`) runs `-scope="$$SCOPE" -model="$$CONTENT_MODEL" -spend="$${SPEND:-0}"`, and joins `CLASS_developer`.
- **Docs**:
  - AGENTS.md lists `make content-draft` and quotes the PRD's spend rule.
  - Credits gain Wikipedia before Wiktionary, matching copy.md's follow-up row. That row and the note "`credits` is a kept key. Its new text replaces …" leave copy.md; a Follow-ups section left empty goes with its heading.
  - The PRD's Licence line "The new text is in copy.md#follow-ups" and its Further Notes `messages.ts` row both name `credits` gaining Wikipedia and Wiktionary, without the copy.md pointer.
  - `SOURCES.md` and `NOTICE` gain the Wikipedia row (CC BY-SA 4.0), the two queries and `data/drafted/` under ODbL-1.0.
  - The generated-content PRD's re-pin line reads as the header decision, with no as-of date. The knowledge PRD's Wikidata and Wikipedia cells say vendored.
- **Tests**:
  - `TestPlanCalls`: a scope over 200 calls fails; covered anchors reach the call; an unchanged inputs hash skips; a changed lead changes only its country's hash.
  - `TestDryRun` with the fake model: tokens are counted per call, `draft()` is never called, and the worst case is calls × 4,000.

### Acceptance criteria

- [ ] `head -n1 data/sources/wikidata/heritage.csv | grep -q '^iso2,site,labelEn,labelDe,articleDe,articleEn,sitelinks' && head -n1 data/sources/wikidata/sitelinks.csv | grep -q '^iso2,item,articleDe,articleEn,flag,flagArticleDe,flagArticleEn'`
- [ ] `test -s data/sources/wikipedia/manifest.csv && test -s data/sources/wikipedia/LICENSE && test -s data/sources/wikipedia/de/Q912.txt && test -s data/sources/wikipedia/en/Q183.txt`
- [ ] `cd backend && go test ./cmd/contentdraft -count=1 -run '^TestPlanCalls$' -v | grep -q -- '--- PASS: TestPlanCalls '`
- [ ] `cd backend && go test ./cmd/contentdraft -count=1 -run '^TestDryRun$' -v | grep -q -- '--- PASS: TestDryRun '`
- [ ] `make help | grep -q 'content-draft' && grep -q 'make content-draft SPEND=1. runs only after the owner approves that batch' AGENTS.md && grep -q 'anthropic-sdk-go/v2' backend/go.mod`
- [ ] `grep -q 'Wikimedia Pageviews, Wikipedia, Wiktionary; Flaggen' frontend/src/app/messages.ts && ! grep -q '^| \[Generated content\]' docs/redesign/copy.md && ! grep -q 'when the generated-content PRD ships' docs/redesign/copy.md && grep -q 'data/drafted/' NOTICE && grep -q 'Wikipedia' data/SOURCES.md`
- [ ] `! grep -q 'as-of date' docs/prds/prd-generated-content.md && ! grep -q 'copy.md#follow-ups' docs/prds/prd-generated-content.md && ! grep -q "copy.md's Follow-ups" docs/prds/prd-generated-content.md`
- [ ] `make check && make POSTGRES_DB="$POSTGRES_DB" be-integration TEST_ARGS=-count=1`

## Phase 7: Paid fact drafts

**Depends on**: 6

### Context

- `backend/cmd/contentdraft/main.go — run()`, `calls.go — planCalls()`, `model.go — anthropicModel`; new `batch.go`, `batch_test.go`, `testdata/`.
- `backend/internal/content/files.go — Load()`, `resolve.go — Resolve()`, `stamp.go — Stamp()`, `statements.go — Statements()`, `leads.go — ReadLeads()`, `guard.go`; new `factcheck.go`.
- `docs/UBIQUITOUS_LANGUAGE.md`.

### What to build

With the owner's approval, `make content-draft SCOPE='ML' SPEND=1` drafts up to three facts for Mali. It drops each draft that copies its lead or fails the fact check, and records the call. `make data` then lists the drafts for judgement.

- **Content**:
  - `guard.go — CopyGuard()`: a text fails when 8 consecutive normalised words also occur in the same-language lead it cites.
  - `factcheck.go — FactCheck()`: at least one statement ref, each in the vendored statements; each number in the text equals a cited value at the shown precision; a year equals a cited date's year.
  - `Resolve()` reads `data/drafted/facts.drafted.json`. A draft failing the fact check against current data is unverified; an accept on it fails the gate; an edit on it needs an https source.
    The copy guard reruns over every shipped text with a vendored lead, edits included. An edit with its own source skips the number check.
  - `Stamp()` refuses an unverified draft.
- **Draft tool**:
  - `model.go — draft()` over `client.Messages.New` with the header's call settings. The reply is checked against the schema; any other stop reason is a failed call.
  - `batch.go — runBatch()` (new). Per reply:
    - it drops a draft whose anchor fails `^[QP]\d+$`, whose `Q` anchor is not the subject of one of its cited statement refs, or whose `P` anchor is not the property of a cited ref on the country's item;
    - it drops a draft whose `lead` is not among the call's lead ids;
    - it drops a draft that is a fourth one, repeats an anchor, covers a covered anchor, holds an id a curated entry holds, fails the copy guard or fails the fact check, and logs why;
    - for each kept draft it sets `id` = `fact.<CC>.<anchor>`, `source` = the cited lead's manifest URL, else the anchor's Wikidata page, `basis` = its cited refs' values plus the lead id and revision, `model` and `contract`.
  - After each call it rewrites the drafted file: the country's unjudged drafts are replaced, judged drafts are kept, and the `calls` entry is written even when every draft was dropped. A failed call stops the batch.
- The glossary main table gains Draft, Anchor, Copy guard, Fact check, Unverified draft and Paid batch; a follow-up table left empty takes its section with it.
- **Tests**:
  - `TestCopyGuard`: an 8-word shared run fails, a 7-word one passes, and case and punctuation do not hide a run.
  - `TestFactCheck`: an unknown ref fails, a mismatched number fails, a value rounded to the shown precision passes.
  - `TestDraftBatch` over recorded replies in `backend/cmd/contentdraft/testdata/`, rows:
    - `unchanged inputs make no call`: a second run makes no call, also after every draft was dropped;
    - `judged draft kept`: a judged draft is kept, and an id a curated entry holds is never emitted;
    - `guard failure not written`: a draft failing the copy guard or the fact check is not written;
    - `failed call stops batch`: the finished calls stay recorded;
    - `bad anchor dropped`: an anchor `capital`, and a `Q` anchor no cited ref has as subject, are not written.
  - `TestResolve` gains `accepted unverified draft`; `TestStamp` gains `refuses unverified`.

### Acceptance criteria

- [ ] `cd backend && go test ./internal/content -count=1 -run '^TestCopyGuard$' -v | grep -q -- '--- PASS: TestCopyGuard '`
- [ ] `cd backend && go test ./internal/content -count=1 -run '^TestFactCheck$' -v | grep -q -- '--- PASS: TestFactCheck '`
- [ ] `cd backend && go test ./cmd/contentdraft -count=1 -run '^TestDraftBatch$' -v | grep -cE -- '--- PASS: TestDraftBatch/(unchanged_inputs_make_no_call|judged_draft_kept|guard_failure_not_written|failed_call_stops_batch|bad_anchor_dropped) ' | grep -qx 5`
- [ ] `cd backend && go test ./internal/content -count=1 -run '^(TestResolve|TestStamp)$' -v | grep -cE -- '--- PASS: (TestResolve/accepted_unverified_draft|TestStamp/refuses_unverified) ' | grep -qx 2`
- [ ] `grep -Eq '^\| Paid batch \| [^|]+ \| [^|]+ \|$' docs/UBIQUITOUS_LANGUAGE.md && grep -Eq '^\| Copy guard \| [^|]+ \| [^|]+ \|$' docs/UBIQUITOUS_LANGUAGE.md`
- [ ] `make check && make POSTGRES_DB="$POSTGRES_DB" be-integration TEST_ARGS=-count=1`

## Phase 8: Drafted memory hooks

**Depends on**: 7

### Context

- `backend/cmd/contentdraft/calls.go — planCalls()`, `batch.go — runBatch()`, `contract.go — contractVersion()`; new `prompts/hooks.md`, `testdata/` hook reply.
- `backend/internal/content/factcheck.go — FactCheck()`, `files.go — Load()`, `resolve.go — Resolve()`, `guard.go — HookGuard(), CopyGuard()`.

### What to build

`make content-draft SCOPE='hook.ML.flag'` dry-runs one hook call at 2,000 worst-case tokens. With approval, `SPEND=1` drafts the hook into `data/drafted/memory-hooks.drafted.json` for judgement.

- `planCalls()` accepts hook ids from the worklist beside country codes. A hook id with any judgement is not requested.
  A hook call sends the target's catalogue values for the attribute and, for `flag`, the de and en leads of the flag article. Its inputs hash uses `contractVersion("hook")`, so adding the hook prompt redrafts no fact call.
- `prompts/hooks.md` and `hookPrompt()` hold the hook contract and the memory-hooks PRD's rules.
  The reply schema is `{text {de, en}, refs, lead}`; `lead` is an enum of the call's lead ids and absent when none was sent.
- `FactCheck()` on hooks: refs are catalogue refs of the target and attribute matching the current catalogue; each number equals a catalogue value. A `flag` hook's one ref is (target, flag, target).
- `runBatch()` sets the source to the flag lead's URL, else the target's Wikidata page from `sitelinks.csv`, and `basis` to its cited refs' catalogue values plus the lead id and revision.
  It drops a reply whose `lead` is not among the call's lead ids, runs the copy guard and the fact check, and records the call under the hook id.
- `Resolve()` reads the drafted hooks; the hook guard and the copy guard run over every shipped hook.
- **Tests**:
  - `TestFactCheck` gains `hook number not a catalogue value`.
  - `TestPlanCalls` gains `judged hook not requested`.
  - `TestDraftBatch` gains `hook draft recorded` over a recorded hook reply.

- **Judging drafted hooks**: `make content-judge` routes `hook.*` ids to `data/memory-hooks.json`, keeping its written items. `TestStamp` gains `hook judged into its own file`.

### Acceptance criteria

- [ ] `cd backend && go test ./internal/content -count=1 -run '^TestFactCheck$' -v | grep -q -- '--- PASS: TestFactCheck/hook_number_not_a_catalogue_value '`
- [ ] `cd backend && go test ./cmd/contentdraft -count=1 -run '^TestPlanCalls$' -v | grep -q -- '--- PASS: TestPlanCalls/judged_hook_not_requested '`
- [ ] `cd backend && go test ./cmd/contentdraft -count=1 -run '^TestDraftBatch$' -v | grep -q -- '--- PASS: TestDraftBatch/hook_draft_recorded '`
- [ ] `make check && make POSTGRES_DB="$POSTGRES_DB" be-integration TEST_ARGS=-count=1`
