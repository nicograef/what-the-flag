# PRD: Quiz knowledge

Which facts the quiz knows, how they are built and protected, and which data comes next.
Curated country facts and the rules that turn them into fair options are the game's edge; the database, API and UI are their environment.

## Summary

- The knowledge is one embedded, validated artefact, `backend/internal/country/dataset/countries.json` (D13).
- The importer builds it from vendored sources plus curated files; [data/SOURCES.md](../../data/SOURCES.md) lists both.
- Three gates protect it: the importer as the only way in, the committed artefact diff, and a check over every question the artefact can produce.
- Each (country, language) pair has exactly one status, held as three disjoint lists.
- Every curated fact carries an https source. CLDR flags likely gaps, and the curator decides on each.
- Data is added only when a consumer exists: a question rule, an option rule or a content kind of [generated content](prd-generated-content.md).

## Contexts

Each rule lives in exactly one context.

| Context | Code | Owns | Never holds |
| --- | --- | --- | --- |
| Knowledge | `data/`, `cmd/importdata`, `internal/country`, `internal/content` | Facts, labels, curated judgements, source interpretation | Question rules |
| Question engine | `internal/quiz` `question.go`, `options.go`, `generate.go` | Types, tiers, levels, true and contested sets, option rules | Timing, storage |
| Game | `internal/quiz` run, service, leaderboards | Runs, clock, scores | Facts, option rules |

Adapters (Postgres, HTTP presenter, frontend) only map. Known duplications stay:

| Duplication | Why it stays |
| --- | --- |
| Type ids in the SQL CHECK and the zod enum | The repo rule asks for a CHECK, and both ship in one release (D05) |
| One question sentence per type in `messages.ts` | UI strings live there; the review dump prints the type id beside each question |
| `quiz.Catalogue` returns `[]country.Country` | It has one implementation, so a view layer would be ceremony |

Refactor triggers:

- No generic relation model. A relation with a status keeps a true list and a blocked list: `languages`/`blockedLanguages` (with `regionalLanguages`), `callingCode`/`blockedCallingCodes`, `borders`/`blockedBorders`.
  The engine's true and contested sets are the one reader of statuses. Revisit when a relation needs a status beyond true, regional and blocked.
- A separate `internal/question` package, once `quiz` grows several times beyond its size.

## Protections

| Gate | Catches | Where |
| --- | --- | --- |
| Vendored sources, pinned where the source has revisions | Upstream drift and vandalism between fetches | `scripts/fetch-data-sources.sh` |
| Strict decoding and CSV header checks; a reason on every override; no-op overrides rejected | Typos, changed upstream shapes, stale overrides | Importer |
| https source on every curated fact entry | Unauditable facts | Importer |
| Invariants: unique names and capitals, symmetric look-alikes, disjoint language lists, de and en labels, no label naming a country, symmetric borders disjoint from blocked ones, +1 the only shared calling code, no blocked calling code a country's own | Corrupt or ambiguous artefact | Importer `validate` |
| Artefact equals importer output | Hand edits, bad merges | `make data-check` in `make check` |
| Committed artefact diff | Unintended fact changes | `git diff` of `countries.json` |
| Question-space check over every (type, target, prompt) | Unfair, unplayable or unlabelled questions | `make check` |
| Review dump | Odd questions no rule describes | `make data-review`, on demand |
| Copy guard, fact check, card-value guard, stale judgements | Copied prose, unsupported numbers, card values in content, changed items shipping unread | Importer ([generated content](prd-generated-content.md)) |
| depguard on the domain cores | HTTP or SQL inside rules | `backend/.golangci.yml` |

## Schema

The artefact is typed structs plus label maps; there is no graph and no EAV.

| Field | Cardinality | Meaning |
| --- | --- | --- |
| code | 1 | ISO alpha-2 |
| name, capital | 1 | `{de, en}` |
| region | 1 | Main continent |
| otherRegions | 0..n | Continents it also counts in; never a wrong option |
| subregion | 1 | mledoze subregion, an opaque grouping key |
| languages | 1..n | Official at national level |
| officialUseOnly | 1 | The listed languages are only in official use, so no language NOT asks about the country |
| regionalLanguages | 0..n | Regional, minority, indigenous or creole languages established here and not official here |
| blockedLanguages | 0..n | Languages with a lesser status or a community here; never asked, never a wrong option |
| currencies | 1..n | ISO 4217 |
| callingCode | 0..1 | ITU country code such as "+49"; empty for an excluded country |
| blockedCallingCodes | 0..n | Codes an excluded country uses in practice; never a referent |
| borders | 0..n | Pool countries sharing an undisputed land border; sorted, symmetric |
| blockedBorders | 0..n | Pool countries whose land border with this one a player could argue; symmetric, disjoint from `borders` |
| flagKey, lookalikes | 1, 0..n | Opaque flag file name; flags a player cannot tell apart |
| facts, phraseSets | 0..n | Shipped did-you-know content ([prd-did-you-know.md](prd-did-you-know.md)) |

A language's list is its status:

| Status | List | Correct answer of | Never a distractor in |
| --- | --- | --- | --- |
| Official | `languages` | Official-language questions about the country | Language questions about the country; regional questions about the language |
| Regional | `regionalLanguages` | Regional-language questions, where the country is the answer | Both |
| Blocked | `blockedLanguages` | Nothing | Both |

Each curated entry needs:

| File | Each entry needs |
| --- | --- |
| `overrides.json` | A `reason`, citing a statute or source where it states a fact |
| `currency-units.json` | Non-empty de, en and family |
| `regional-languages.json` | An https `source` and at least one `spokenIn` country |
| `facts.json`, `phrase-sets.json` | A hash per judgement; a `reason` on edits and rejections; an https `source` on written items |

Regional languages:

- `spokenIn` lists countries where the language is established and not official. Listing an official country is an error.
- `blockedIn` lists countries with a diaspora or a small community. Neither list has a cap.
- Every pool country with an established community appears in `spokenIn` or `blockedIn`, or has the language as official.
- `overrides.blockedLanguages` adds other countries' official languages with a lesser status, such as Arabic in Israel.
- A country holds a prompted language when it is in any of its three lists. Prompts come from `regionalLanguages` alone.

Calling codes:

- The importer reads mledoze `idd`: root "+1" and "+7" stand alone; exactly one suffix gives root plus suffix; anything else fails unless an override covers it.
- `overrides.callingCodes` excludes VA, XK, PS and KZ and names the codes they use, each with a reason and source.

Borders:

- The importer maps mledoze `borders` to alpha-2, drops non-pool partners and fails on any asymmetry no `remove` entry fixes.
- `overrides.borders.remove` holds mledoze errors; `overrides.borders.blocked` holds pairs a player could argue, which leave `borders`.
- Every mledoze border of XK or PS becomes blocked by an importer rule, with no pair-by-pair entries.

## Ingestion pipeline

The pipeline ends at the embedded artefact. Postgres stores only what play produces (D13).

| # | Stage | Does | Fails when |
| --- | --- | --- | --- |
| 1 | Fetch | Pins revisions where the source has them, copies files unchanged | A download or checkout fails |
| 2 | Read | Decodes each source strictly, checks CSV headers, applies CLDR aliases | A field, header or file is unknown or missing |
| 3 | Pool | Joins on alpha-2; applies `unMember` and `poolAdditions` | Not 193 members or not 197 countries |
| 4 | Overlay | Applies the curated files | A reason or source is missing, an override changes nothing, a code is unknown |
| 5 | Derive | Subregion, disjoint language lists, labels | A label is missing |
| 6 | Validate | Checks every invariant and reports all violations at once | Any violation |
| 6a | Derive content | Renders derived facts and phrase sets ([generated content](prd-generated-content.md)) | A rule of that PRD |
| 6b | Judge | Resolves judgements, runs the content guards | A gate rule of that PRD |
| 7 | Emit | Writes `countries.json`, flags and LICENSE; wipes stray files | `-check` finds a difference |
| 8 | Report | Prints the CLDR diff | Never; reports only |

A data change flows: edit `data/` → `make data` → read the CLDR diff and `make data-review` → commit → deploy.
Until K5, a data edit that removes a code also resets the staging database.

## Editorial rules

- A fact needs a source URL; a judgement, such as a look-alike, needs a reason.
- German country and capital names follow the Auswärtiges Amt list where it has an entry, else CLDR; `nameExceptions` keeps a familiar form ([data/SOURCES.md](../../data/SOURCES.md)).
- Where the Auswärtiges Amt list names a different capital, it wins: GQ Malabo, KI Bairiki, LK Colombo. Israel keeps Jerusalem, which the list leaves out.
- Labels follow CLDR unless they name a country, or are pejorative or archaic.
- A spoken-in list is complete for established communities. CLDR is evidence, not truth.
- A look-alike pair is two flags a player cannot tell apart at card size, including under red–green colour blindness.
- No attribute's truth may depend on recognition, such as UN membership.
- A land border counts when both states agree it exists. Disputed alignments of an agreed border, such as CN-IN, stay true.
- A country whose calling code a player could argue is excluded from calling-code questions.
- No religion, ethnicity, heads of state or fast-changing figures.

## Decisions

| Decision | Alternatives weighed | Why |
| --- | --- | --- |
| Embedded artefact (D13) | Catalogue tables seeded each deploy | Tables add a seed path, a migration per data edit and a second source of truth |
| Typed structs; each relation a true list plus a blocked list; language status as three disjoint lists | A fact graph; a status enum per pair | The graph is a rewrite, and each relation's contested rule differs |
| The importer is the anti-corruption layer; no validation at `Load` | Validation at import and at `Load` | `data-check` rejects any artefact the importer did not build |
| CLDR `territoryInfo` as a warn-only oracle | Statuses derived from CLDR; a failing lint | CLDR shares include diaspora and immigrant languages |
| No fame signal (D21) | Fame tiers from pageviews | Players met the same famous countries at the start of every run |
| Subregion as mledoze's string key | An M49 code with CLDR labels | No label is shown |
| No cap on spoken-in lists; `blockedIn` holds diaspora | A build cap; a prompt filter | A cap truncated lists; the pool fallback already guarantees three wrong countries |
| An https URL on curated facts, no dates | A checked date and a staleness report | In-scope facts rarely change |
| Calling codes from mledoze `idd`, four countries excluded | `idd` rejected; research per country | Owner request; excluding is always fair |
| Borders from mledoze with a blocked-pair overlay | Dropping disputed pairs; Wikidata P47 | A dropped pair would become false, and NOT-neighbour would make it correct. P47 mixes maritime and historical borders |

## Roadmap

| Phase | When | Ships |
| --- | --- | --- |
| K5 Stable stored questions | Before the public launch | One final reset, then each stored question also stores its displayed texts |
| K6 Traps and former names | With the engine's capital traps and former names | `capital-traps.json` (one or two cities per country, with `source` and `reason`) and `former-names.json` (former name, country, last year in use, `source`), with importer checks; validated secondary capitals keep seats out of traps |
| K7 Area | With the engine's largest-by-area type | `area` on Country, from mledoze |
| K8 More attributes | When the beta shows a need for variety | Landlocked, memberships (Wikidata P463, flag-icons organisation flags), driving side; each with its question type |

- More look-alike pairs land on lure-share evidence. A primary currency for multi-currency countries lands on player reports.
- Data a content kind consumes lands in the generated content files, not in `Country`'s attributes.
- K6 also writes the capital rule into game-rules.md once the curator confirms it: "The primary capital is the city the country's constitution or law names. Where law names several, it is the seat of the executive. Where the state has never controlled the named city, it is the seat of government."
- Rejected fields: `tld`, `cioc`, official names, `latlng` and demonyms. They are niche, leak the answer or lack German.

## Testing

The question-space check (`TestQuestionSpace`) runs over the real catalogue in `make check`.
It enumerates every type × target × prompt and checks each case against the raw catalogue lists:

- every true code holds the relation;
- at least three candidates remain, or a named rule makes the case ineligible;
- no wrong language or currency is in the target's three language lists or `currencies`, nor shares a family with one;
- no wrong country holds the prompt language in any of its three lists;
- no wrong continent is the target's `region` or in its `otherRegions`;
- under a flag prompt, no wrong option is a value of a look-alike, and no two options are look-alikes;
- no two options share a family or a de or en text, and every option has de and en labels;
- no false country is in the target's `borders` or `blockedBorders`, or holds or blocks the prompt calling code.

Thin pools of fewer than six candidates go to `t.Log` as a report.
`TestImporterRejects` loads the real sources once and mutates one fact per row. The CLDR diff and the review dump are reports, not tests.

## Out of Scope

- Catalogue tables in Postgres, a knowledge graph, EAV and validation at `Load`.
- A calibrated difficulty model.
- A flag rasteriser and flag feature tags.
- New entity kinds: World Heritage sites, peaks, rivers, cities as entities.
- Religion, heads of state and maritime borders.
- Checked dates and a freshness report.
- Applying play statistics to data automatically. The curator copies an accepted finding into a curated file.
