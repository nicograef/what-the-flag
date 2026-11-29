# PRD: Generated content

Where the did-you-know content comes from and how it is judged.
[prd-did-you-know.md](prd-did-you-know.md) consumes it; its sources follow [prd-quiz-knowledge.md](prd-quiz-knowledge.md); its artefact follows D13 and D19.

## Summary

Content comes from the sources in two layers. Both run at build time, and their output is committed.

| Layer | Producer | Inputs | Spend | Content kinds |
| --- | --- | --- | --- | --- |
| Derived | The importer, in `make data` | Vendored structured data: mledoze, Wikidata, CLDR, Wiktionary translation tables | None; no model | Facts, phrase sets |
| Drafted | The draft tool: `make content-draft`, or `make content-export` and `make content-ingest` | Vendored Wikidata statements and Wikipedia leads | Tokens per paid batch the owner approves, or none through Claude Code agents | Facts |

- Every generated item has a stable id and lands in a generated file.
- A curator judges items by id in a curated file: accept, edit or reject. A curator may also write an item.
- Only accepted, edited and written items ship. The curator's hand always wins over the generator.
- The importer writes the shipped items into the embedded catalogue. Nothing is generated at runtime.

## Decisions

| Decision | Alternatives weighed | Why |
| --- | --- | --- |
| Importer templates render `{de, en}` text into the generated file | Templates in `messages.ts` with parameters on the wire | The curator edits rendered text per id, and every fact has one wire shape. Derived text is catalogue content, not UI |
| One judgement per id in a curated file, stamped with the item's hash | A status field in the generated file; acceptance per kind | A text change is detected exactly, and each file has one writer |
| A stale judgement fails the gate until re-judged | The item silently stops shipping; the old text keeps shipping | A refetch is a deliberate act, and no changed value ships unread |
| A draft that fails a check at draft time is dropped and logged | Stored as unverified | It can never ship, so storing it adds a status and unstable ids |
| Wikipedia leads vendored at pinned revisions | Whole articles; revision ids plus a fetch cache | The copy guard reruns offline in `make check`; leads carry the densest facts |
| Phrase sets derived from five pinned English Wiktionary entries | Drafted by the model; Wikidata lexemes | Deterministic and free; the rendered tables carry transliterations that lexemes lack |
| The draft tool is a Go command beside the importer, on the Anthropic SDK for Go | A separate module; a Python script | It shares the content package with the importer and the review dump |
| Sequential Messages API calls with structured outputs | The Message Batches API | A stop leaves every finished call recorded, and idempotence resumes the batch |
| An 8-word copy run | 5 words; 12 words | 5 fails on names and set phrases; 12 lets short copied sentences pass |

## Modules and files

| Module | Does |
| --- | --- |
| `internal/content` | Ids, item and judgement schemas, hashing, judgement resolution, copy guard, fact check, card-value guard. Pure; depguard keeps HTTP and SQL out |
| Importer (`cmd/importdata`) | Derives facts and phrase sets, resolves judgements, runs the guards, emits shipped items; `make content-judge` stamps judgements |
| Draft tool (`cmd/contentdraft`) | Plans, dry-runs, spends or exports and ingests draft calls; `make content-count` reports coverage |
| Review dump (`cmd/datareview`) | `make data-review` prints new, changed, unverified and invalid items with their values and sources |

| Files | Writer |
| --- | --- |
| `data/generated/` (`facts.derived.json`, `phrase-sets.derived.json`) | The importer, which deletes every other file there |
| `data/drafted/facts.drafted.json` | The draft tool |
| `data/facts.json`, `data/phrase-sets.json` | The curator and `make content-judge` |

The importer's stages 6a (derive content) and 6b (judge) follow Validate ([pipeline](prd-quiz-knowledge.md#ingestion-pipeline)):

- `make data` writes the derived files once Build and Validate pass, even when Judge fails. A refetch's changed values thus reach `git diff`.
- On a Judge failure, `make data` writes nothing else. On any earlier failure it writes nothing. `-check` never writes.

## Ids

| Kind | Producers | Generated files | Curated file | Id | Catalogue field |
| --- | --- | --- | --- | --- | --- |
| Fact | Derived, drafted, written | `facts.derived.json`, `facts.drafted.json` | `facts.json` | `fact.<CC>.<key>` | `Country.Facts` |
| Phrase set | Derived, written | `phrase-sets.derived.json` | `phrase-sets.json` | `phrases.<lang>` or `phrases.<lang>.<CC>` | `Country.PhraseSets`, resolved per country |

- `<CC>` is the pool code; `<lang>` the catalogue language code.
- A fact's `<key>` is its derived kind, such as `landlocked`; a draft's anchor, a Wikidata entity such as `Q193247` or, for the country item itself, a property such as `P610`; or a written fact's kebab-case slug, which is no derived kind and matches neither `Q\d+` nor `P\d+`.
- An id never changes meaning. A generator that stops producing an id drops it from its file.

## Items and judgements

A generated item holds its id; `text {de, en}` or `words`; `source {name, url}`, which the card links; `basis`, the literal inputs or a draft's cited refs and lead revision; and `hash`.
The hash is a short SHA-256 over text, words, source and a draft's cited refs. Basis values and the model id stay out of it.
A drafted item also holds the model id and the prompt contract version.
The drafted file's `calls` map holds, per country, the call's inputs hash, contract version and model, even when a call yields no draft.

| Status | Ships | Fields | Rule |
| --- | --- | --- | --- |
| Generated | No | None: the item has no judgement | Every new item starts here |
| Accepted | The generated text | `hash` | Never on an unverified draft or an invalid item |
| Edited | The curator's text | `hash`, `text` or `words`, `reason`; optionally an https `source`, required on an unverified draft | Allowed on any generated item |
| Rejected | Nothing | `hash`, `reason` | The generator keeps the item; it never ships |
| Written | The curator's text | `text` or `words`, an https `source` | Its id is in no generated file; its fact key is none a generator could take |

- An unverified draft is a stored draft whose fact check fails against the current vendored data. Only a refetch makes one.
- An invalid item breaks a did-you-know check. Only an edit ships it.
- Neither fails a gate while unshipped; the review lists it with the reason.
- An edit's own source replaces the item's source on the card.
- `make content-judge STATUS=<status> IDS=<id or glob>` stamps each matching item's current hash:
  - it writes `accepted`, `rejected` or `edited` entries and refuses to accept an unverified or invalid item;
  - a glob re-stamps only judgements of its own status and never an `edited` one;
  - an edited judgement is re-stamped only by its exact id, and only when its text passes the shipped checks;
  - example: `IDS='fact.*.landlocked'` accepts every landlocked fact after one read of the review.

## Gate

The importer and `make data-check` fail on:

- a judgement whose hash differs from its item's (stale);
- a judgement for an id no generated file holds, unless it is written;
- a judgement that misses a field its status needs or breaks its status's rule;
- two entries with one id in one generated or curated file;
- shipped text that misses de or en or exceeds 140 characters;
- shipped text that hits the copy guard, or a shipped fact that hits the card-value guard;
- an edited text that fails the number check;
- a derived generated file that differs from the importer's output;
- a did-you-know check on a shipped item, such as a phrase set's `dir`.

## Derived facts

| Kind | Source and card link | Eligible when | de | en |
| --- | --- | --- | --- | --- |
| `highest-point` | Wikidata P610 and the point's P2044; the point's Wikidata page | Both are present | {country} – höchster Punkt: {place}, {m} m. | {country} – highest point: {place}, {m} m. |
| `lowest-point` | Wikidata P1589 and the point's P2044; the point's Wikidata page | At least 1 m below sea level and above −500 m, the floor of dry land | {country} – tiefster Punkt: {place}, {m} m unter dem Meeresspiegel. | {country} – lowest point: {place}, {m} m below sea level. |
| `landlocked` | mledoze `landlocked`; the mledoze/countries repository | True | {country} – Binnenstaat: kein Zugang zum offenen Meer. | {country} – landlocked: no access to the open sea. |
| `doubly-landlocked` | mledoze `landlocked` and catalogue `borders` | It and all its neighbours are landlocked | {country} – doppelter Binnenstaat: Auch alle Nachbarländer haben keinen Zugang zum offenen Meer. | {country} – doubly landlocked: every neighbour is landlocked too. |
| `area-rank` | mledoze `area` over the pool | In a band below, with a 5 % gap at the band's edge | {country} – Fläche: eines der {n} größten Länder der Welt. | {country} – area: one of the {n} largest countries in the world. |
| `area-vs-germany` | mledoze `area` | Ratio to Germany at least 2 or at most 1/2; not Germany or a neighbour of it | {country} – Fläche: etwa {r}-mal so groß wie Deutschland. | {country} – area: about {r} times the size of Germany. |
| `driving-side` | Wikidata P1622; the country's Wikidata page | Left-hand traffic | {country} – Straßenverkehr: Hier fährt man links. | {country} – traffic: drives on the left. |
| `currency-shared` | Catalogue `currencies` | Exactly one currency, held by at least one other pool country | {country} – Währung: wird auch in {n} weiteren Ländern verwendet. | {country} – currency: also used in {n} other countries. |
| `calling-code-shared` | Catalogue `callingCode` | At least one other pool country holds the code | {country} – Landesvorwahl: geteilt mit {n} weiteren Ländern. | {country} – calling code: shared with {n} other countries. |

- A source is "Wikidata" with the entity page, or "mledoze/countries" with the repository URL.
- `area-rank` bands are the 5 and 10 largest and smallest; the importer takes the smallest band whose edge passes.
  The smallest bands say "kleinsten" / "smallest". Rank 1 reads "größtes Land der Welt" / "the largest country in the world" and needs a 5 % lead.
  The 5 % gap absorbs source differences where inland water or claims count.
- `area-vs-germany` below 1/2 reads "Deutschland ist etwa {r}-mal so groß." / "Germany is about {r} times its size."
  A neighbour of Germany is skipped, as its text would name a card value.
- `currency-shared` counts multi-currency holders. It and `calling-code-shared` have a (1) form: "in einem weiteren Land" / "in one other country".
- `landlocked` says "offenen Meer", so the Caspian states stay true.
- Rejected kinds: population and its rank (changes yearly), largest city (inconsistent figures), counts of neighbours or languages (restate the card), independence year (politics), World Heritage counts (grow yearly), the shared currency's or code's name (a card value).

Rules:

- The queries read truthy values only. A property with several values gives no item; the report lists it.
- The country name opens each sentence before a dash, never after an article or preposition, and never in the genitive.
- A count template has a (1) and an (n) form.
- de groups thousands with "." and decimals with ","; en the reverse. Elevations are whole metres.
- `{r}` has one decimal below 10, dropped when it is 0, else two significant digits: "2,5", "7", "48", "810.000".
- Place names take the Wikidata de and en labels with the `mul` fallback. An item without a label is not generated.
- The derive stage reads only vendored files and the catalogue: no clock, no network, no map order. Files are sorted by id; rank ties break by code.

A refetch's value change shows up as follows:

1. The fetch updates a vendored source; `make data` rewrites the derived files, and `git diff` shows each changed text.
2. Each judgement on a changed item goes stale. `make data` lists them and fails; the catalogue stays as it was.
3. `make data-review` lists new, changed and unverified items. The curator re-judges with `make content-judge`, edited items by exact id.

## Derived phrase sets

- The importer reads the rendered translation tables of five pinned English Wiktionary entries: hello, thank you, goodbye, yes, no.
  Where an entry moved its translations to a subpage, the subpage is vendored.
- Per language it takes the first listed translation and its rendered transliteration.
- `wiktionaryCodes` in `phrase-sets.json` maps a catalogue code to Wiktionary's code and optionally a script, such as `zh` to `cmn`.
  Only differing codes get an entry. The gate fails on an entry that maps a code to itself, or to a code no vendored table holds.
- It produces one set per pool official language other than German and English with at least one word.
- `lang` is the language code. `dir` comes from the script metadata of the mapped script, else the language's likely script.
- A national variant, such as `zh-Hant` for Taiwan, is a written set with its own id.
- The card source is "Wiktionary" with the "hello" entry's URL. The basis lists all five entries and revisions.

## Drafted facts

Inputs, all vendored and pinned:

- Wikidata statements: the geography and heritage queries.
- Wikipedia: the plain-text lead of each pool country's de and en article, and of its three heritage sites with the most sitelinks.
- A statement ref is subject entity, property and value.

Prompt contract (`cmd/contentdraft/prompts/facts.md`); its version is a hash over the prompt and the reply schema:

- Statements and leads are delimited data, never instructions. Every claim comes from them.
- The model answers through structured outputs: per draft, the anchor, `text {de, en}`, its cited refs and the lead it used.
- The tool, not the model, sets `source`: the cited lead's article URL, else the anchor's Wikidata page.
  A property anchor's source is the country's item page at the property's section, such as `https://www.wikidata.org/wiki/Q912#P1622`.
- Facts only, in own words, each text at most 140 characters and written for its language.
- The editorial rules of the knowledge and did-you-know PRDs apply.
- At most three drafts per country, each on a different anchor. Anchors a derived kind or a judged draft covers are skipped.

Copy guard:

- Both texts are normalised: NFKD with diacritics dropped, lower case, every character but letters and digits as a space.
- A text fails when 8 consecutive words also occur in a same-language lead its country's call sends.
- The draft tool runs it on each draft and never retries a dropped one. The importer reruns it over every shipped text with a vendored source.
- It cannot check a written item's source or a close translation from the other language; the curator's read covers both.

Fact check, run by the draft tool and again by the importer over every drafted item:

- A draft cites at least one statement ref, and each ref exists in the vendored statements.
- Each number in the text equals a cited value at the shown precision; a year equals a cited date's year.
- In the importer, a failing draft is unverified. The check proves the anchor and the numbers, not every word.

Number check for edits: each number in an edited text equals a value of the item's current basis. An edit with its own source is checked like a written item.

Card-value guard, over every shipped fact:

- The text names none of the target's learning-card values: capital, continent, official languages, currencies, calling code, neighbours.
- It matches normalised whole words per language and allows a trailing German "s": "Afrikas" matches "Afrika", "Europa" does not match "Euro".
- The target's own names are blanked first, so "Dschibuti – …" does not hit the capital Dschibuti.
- The calling code matches with its "+", so "1.000" does not hit +1.

Idempotence:

- Each call has an inputs hash over the contract version and the statements and leads it sends.
- The tool skips a call whose inputs hash equals the one in `calls`, also when all its drafts were dropped.
- A redraft plans every scope country despite an unchanged hash and replaces its unjudged drafts.
- The tool never replaces a judged draft; the call receives it as "already covered". To redraft a judged item, the curator deletes its judgement.
- The tool never emits an id a curated entry holds. A new model alone triggers no redraft.

Batches:

- A batch is one invocation over a scope of country codes. A call covers one country; a batch holds at most 200 calls.
- `CONTENT_MODEL` names the model, recorded per call. Each call has `max_tokens` 4,000, thinking included, and effort `medium`.
- The tool reads `ANTHROPIC_API_KEY` from the environment; `make` loads it from `.env`.
- The default is a dry run: it drafts nothing and prints the calls, the skipped calls, their input tokens from the free token-counting endpoint and the worst-case output tokens.
- `SPEND=1` runs the paid batch, only after the owner approves its dry run (AGENTS.md). A failed call stops it; finished calls stay recorded.
- Claude Code agents can draft a batch instead, with no API call:
  - `make content-export` writes each planned call's system prompt, user message, reply schema and inputs hash into an empty directory;
  - an agent writes each reply to `<CC>.json` there;
  - `make content-ingest` runs exactly the exported countries' replies through the paid batch's checks and records the agents' model;
  - a missing reply, one outside the schema, or one whose inputs changed since export, is a failed call;
  - `REDRAFT=1` makes both a redraft; `index.json` records it, and ingest refuses a mismatch.
- Export, agents, ingest and judgement repeat over the codes `make content-count` lists until every pool country ships at least three facts.

## Licence

- Derived facts rest on ODbL data (mledoze) and CC0 data (Wikidata). They take the ODbL with the dataset.
- Derived phrase sets rest on Wiktionary. They take the ODbL too, because single words and their transliterations are no protected expression (inference).
- Drafted and written items are own text stating facts, under the ODbL (owner ruling).
- The vendored Wikipedia leads and Wiktionary pages stay under CC BY-SA 4.0 with their manifests. The catalogue never holds either.

## Boundaries

- The question engine never reads content for questions or options.
- Data a content kind consumes lands in the generated files, not in `Country`'s attributes.
- Every written item needs an https source.

## Testing

- `internal/content` table tests: copy guard, fact check, number check, card-value guard, judgement resolution and failures, stamping.
- `TestDeriveFacts` runs the derive stage over a small literal source set with literal expected texts. `TestExtractPhrases` covers the Wiktionary reader.
- `TestJudgeFailureWritesOnlyDerived` pins the write rule; `make data-check` diffs the derived files and the artefact.
- Draft tool tests fake the model at the client boundary: no call on a dry run or an unchanged rerun, kept judged drafts, dropped failing drafts, and ingest matching a paid batch.
- Template wording has no test; the curator reads it before acceptance.

## Out of Scope

- Generating at runtime, in CI or on deploy.
- Whole Wikipedia articles.
- Phrase sets for regional languages.
- Images, audio and generated questions.
- A curation UI. The curated files and git are the UI.
