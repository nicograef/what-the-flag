# PRD: Question roadmap

Which question types, option rules and data come next.
[game-rules.md](../game-rules.md) states the current rules; D21, D22 and D26 hold the level, tier and option model.

## Roadmap

| Item | Ships | Data it needs |
| --- | --- | --- |
| Capital traps | A curated famous city of the target as a distractor, from level 3, on every capital-answer type | K6 |
| Former names | `former_name_name`: "Welches Land hieß früher Ceylon?" as a value prompt | K6 |
| Evidence-driven tuning | New look-alike pairs, primary currencies, tier moves and the step size, from the stats queries | Beta data |
| Largest by area | "Which is largest?" | K7 |
| New formats | Landlocked; borders-both ("grenzt an Frankreich UND an Österreich"); EU membership and driving side; flag properties; a themed run | K8; curated flag features |

| Data | Ships |
| --- | --- |
| K6 Traps and former names | `capital-traps.json` (one or two cities per country, with `source` and `reason`) and `former-names.json` (former name, country, last year in use, `source`), with importer checks; validated secondary capitals keep seats of government out of traps |
| K7 Area | `area` on `Country`, from mledoze |
| K8 More attributes | Landlocked, memberships (Wikidata P463, flag-icons organisation flags), driving side; each with its question type |

- Data lands only with a consumer: a question rule, an option rule or a content kind. Content data lands in the generated content files, not in `Country`'s attributes.
- No attribute's truth may depend on recognition, such as UN membership.
- A relation with a status keeps a true list and a blocked list (D27); a generic relation model waits for a status beyond true, regional and blocked.
- Rejected fields: `tld`, `cioc`, official names, `latlng` and demonyms. They are niche, leak the answer or lack German.

Capital traps:

- A trap is a curated city of the target only, never a correct answer and never a pool country's primary capital. The importer checks both.
- A seat of government, such as La Paz for Bolivia, is defensible and never a trap.
- A question shows at most one trap, stored as a synthetic option code such as `city:AU`.
- K6 writes the capital rule into game-rules.md once the curator confirms it: "The primary capital is the city the country's constitution or law names. Where law names several, it is the seat of the executive. Where the state has never controlled the named city, it is the seat of government."

Evidence-driven tuning:

- Look-alike pairs grow by hand from lure shares, not from rasterised flag similarity.
- A multi-valued answer draws its correct value uniformly; a primary subset, such as a primary currency, lands on player reports.
- How a themed run ranks is decided when it ships.

## Rules for a new type

- A type gets a NOT variant only when its true set holds at least three members for some targets, is a sourced list a player can verify, and its NOT is not the positive question about the opposite fact. Landlocked fails the last: NOT landlocked means "has a coast".
- NOT negates the relation, never the referent. A question holds at most one NOT, and a flag never refers in a NOT type.
- A new type needs a migration that rewrites the `run_questions` type CHECK and, for a stored prompt, its prompt CHECK, plus its id in the frontend's `questionTypes`, its `typeKinds` row and its sentence in `messages.ts`.
- A tier move changes the subject ranks or the type table and game-rules.md. Stored rows hold type ids, so it needs no migration.

## Measuring question quality

`database/stats.sql` holds three question-quality queries: per type and level, per distractor (its lure share), and the pairs players miss most.
The thresholds are guesses to revise:

| Measure | Healthy | Review when |
| --- | --- | --- |
| Miss share, level 1 | ≤ 5 % | > 10 % |
| Lure share of one distractor | ≤ 40 % | > 50 % with n ≥ 10: check defensibility or add a look-alike |
| Dead distractors of a (type, target) | Some picks | 0 picks with n ≥ 30: the candidate pool is too easy |

- Later positions are reached only by strong players, so raw miss shares mix item and player. Response time on correct answers is less biased.
- Every type has 15 seconds. A per-type budget lands only when a type's timeout share is at least twice the median type's at the same level.

## Not planned

| Item | Why |
| --- | --- |
| Practice mode | The learning card gives most of its learning value |
| Either-or and estimate | A 50 % guess or a tolerance clashes with sudden death |
| Map tap | Needs Natural Earth shapes and a new UI; microstates are untappable |
| Speed run | Fights the 300 ms rule and network fairness |
| New entity kinds: World Heritage sites, peaks, rivers, cities | A new entity kind at large cost |
| Flag or capital → calling code | One memorised fact on another; calling-code referents give the same depth |
| Same calling code, currency or language as X | Only +1 has several holders; the Euro and English make the rest trivial |
| Neighbour count | Blocked pairs make the count disputable |
| Calling code → currency, language or continent | No value beyond the existing referents; the zone digit gives the continent away |
| Subregion odd-one-out | Players do not know the subregion names |
| Double negation, a negated referent, referents deeper than one | Not readable in 15 seconds |
| Maritime neighbours, religion, heads of state | Disputable or fast-changing |
| A difficulty model and weighted similarity sampling | D26 |
| Applying play statistics to data automatically | The curator copies an accepted finding into a curated file |
