# PRD: Question engine

How questions and options are chosen, and which question types come next.
[game-rules.md](../game-rules.md) states the player-facing rules: the tier and level tables, the window, the candidate groups, the variety rules and every option rule.
This file adds the model behind them, the reasons and the roadmap.

## Option sets

Every case splits its option codes into three disjoint sets:

- **True set:** codes that hold the asked relation beyond dispute.
- **Contested set:** codes a player could argue either way. They are never an option.
- **False set:** every other code. Options from it are drawn through the candidate groups.

One function, `candidates()`, computes the split. `Draw`, the question-space check and the review dump all call it.

| Answer | True set | Contested set |
| --- | --- | --- |
| Country itself (name, flag, capital) | The target | Under a flag prompt or flag answer: the target's look-alikes |
| Continent | `region` | `otherRegions` |
| Official language | `languages` | `regionalLanguages`, `blockedLanguages`, and every language sharing a family with a true or contested one |
| Currency | `currencies` | Every currency sharing a family with a true one |
| Calling code | `callingCode` | — |
| Neighbour | `borders` | `blockedBorders`; the target; countries sharing a name word with the target |
| Country, regional-language prompt | Countries with the language in `regionalLanguages` | Countries with it in `languages` or `blockedLanguages` |
| Country, calling-code prompt | Countries holding the code | Countries whose `blockedCallingCodes` hold it; every country without a code |
| Country, continent prompt | Countries whose `region` is the prompt | Countries whose `otherRegions` hold it |
| Country, currency prompt | Countries whose every currency carries the prompt's unit label in de and en | Other holders of a currency in the prompt's family |

A flag prompt also makes every true value of the target's look-alikes contested.

## Question model

- A **question type** has a prompt attribute, an answer attribute, a polarity (positive or NOT) and a tier.
  Its id is `<prompt>_<answer>`, or `<prompt>_not_<answer>` for NOT.
- **Prompt kinds:**
  - a subject prompt shows the target by name, flag or capital;
  - a value prompt shows a value whose answer is a country: a regional language, calling code, continent or currency;
  - a referring prompt names the target by flag, capital or calling code and asks a further fact. It has one referent and one relation.
- A **case** is `Case{Type, Target, Prompt}`. A pool country is the target at most once per cycle. The prompt is the shown code for a value prompt or a calling-code referent, else empty.
- `Draw` builds the question:
  - **positive:** the correct option is the target when the true set holds it, else a uniform draw from the true set. The three distractors are the first fitting false codes over the shuffled groups;
  - **NOT:** the three wrong options come from the true set through the level's groups. The correct option is the target for a value prompt, else the first fitting false code.
- A positive case needs one true code and three fitting false codes; a NOT case three fitting true codes and one false code.
  Named rules come on top: the giveaway rule, referent uniqueness and the currency-NOT rule.
- A stored question is `{Type, Target, Prompt, Options[4], Correct}`. `Prompt` stores the shown code even when it can be derived, so a data edit never changes a stored question.
- A new type needs a migration that rewrites the run question table's type CHECK and, for a stored prompt, its prompt CHECK.

## Polarity

Polarity is a row of the type table, not a coin flip per question. A NOT type has its own tier and sentence.
A type gets a NOT variant only when all three hold:

1. **Many-valued:** for some targets, the true set holds at least three members.
2. **Checkable:** the true set is a sourced, closed list a player can verify.
3. **No complement:** the NOT question is not just the positive question about the opposite fact.

| Types | NOT variant | Reason |
| --- | --- | --- |
| Name, flag and capital to one another | No | The true set is the target alone |
| Name, flag or capital → continent | No | One continent is true |
| Name, flag or capital → currency | No | Nearly every country has one currency |
| `name_language` | `name_not_language` | Some countries have three official languages of distinct families |
| `flag_language`, `capital_language` | No | A referent plus NOT over so few subjects is too little volume |
| `regional_language_name` | No | Fails rule 2: players cannot verify three "spoken in" facts |
| Calling code types | No | One code per country |
| Neighbour types | `name_not_neighbour`, `capital_not_neighbour`, `calling_code_not_neighbour` | Many countries have three unblocked neighbours |
| Continent prompt → country | `region_not_name` only | The positive form repeats `name_region` |
| `currency_name` | `currency_not_name` | Several currency families have three pure holders |
| Landlocked | No | Fails rule 3: NOT landlocked means "has a coast" |

- NOT negates the relation, never the referent. A question holds at most one NOT, and a flag never refers in a NOT type.
- German says NICHT, never KEIN or KEINE; English says NOT. Both are uppercase in the `messages.ts` sentence.
- The NICHT/NOT pill sits on the prompt card in the `negation` token. The frontend marks a type as NOT when its id contains `_not_`.

## Selection

`Generate` receives the run's stored questions and draws type first:

1. Build the level's window and drop the types a variety rule skips.
2. Order the window by a weighted draw without replacement (weights in game-rules.md).
3. Take the first type with a target unused in the current cycle that it can ask about.
   A cycle ends once every pool country was a target; the next cycle's first target is never the previous question's.
4. Pick the target uniformly among those, then its case uniformly.
5. If no type fits, retry over every type under the same weights. `flag_name` fits every target, so every cycle reaches each pool country.

- Type-first keeps the type shares stable: NOT and neighbour types fit only some targets.
- A country that one of a level's types cannot ask about is drawn less often at that level and reaches its turn later in the cycle; France, which the continent question cannot ask about, is the one case at level 1; from level 3 the neighbour types skip island countries alike.
- Moving a type to another tier changes the subject ranks or the type table and game-rules.md. Stored rows hold type ids, so no migration is needed.
- For a multi-valued answer, the correct value is a uniform draw.

## Measuring question quality

`database/stats.sql` holds three question-quality queries:

- per (type, level): answers, miss share, timeout share and the median response time of correct answers;
- per (type, target, option): the lure share of each distractor, with n;
- per (type, target) with n ≥ 10: the pairs players miss most.

Thresholds, as guesses to revise:

| Measure | Healthy | Review when |
| --- | --- | --- |
| Miss share, level 1 | ≤ 5 % | > 10 % |
| Lure share of one distractor | ≤ 40 % | > 50 % with n ≥ 10: check defensibility or add a look-alike |
| Dead distractors of a (type, target) | Some picks | 0 picks with n ≥ 30: the candidate pool is too easy |

- Later positions are reached only by strong players, so raw miss shares mix item and player. Response time on correct answers is less biased.
- Every type has 15 seconds. A per-type budget lands only when a type's timeout share is at least twice the median type's at the same level.

## Learning card payload

- After a `wrong` or `timeout` end, the result carries `fact: { name, flag, capital, region, languages, currencies, callingCode, neighbours, chosenCountry, chosenFlag, correctFlag, spokenIn }`.
- `chosenCountry` names the country of the pick when exactly one pool country holds it. It is null for a shared value, a timeout and a too-fast correct pick.
- `chosenFlag` is the flag key of `chosenCountry`, null where that is null. A finished run's flag key reveals nothing a player can use.
- `correctFlag` is the flag key of the correct option where that option is a country other than the target, as in every neighbour type, the NOT ones included; else null.
- `spokenIn` exists only for `regional_language_name`: every country where the language is official or regional.
- All text comes from the catalogue. [prd-ui-refinement.md](prd-ui-refinement.md#learning-card) owns the card's UI.

## Roadmap

| Item | Ships | Needs |
| --- | --- | --- |
| Capital traps | A curated famous city of the target offered as a distractor, from level 3, on every capital-answer type | Knowledge K6 |
| Former names | `former_name_name`: "Welches Land hieß früher Ceylon?" as a value prompt | Knowledge K6 |
| Evidence-driven tuning | New look-alike pairs, primary currencies, tier moves, the step size, from the stats queries | Beta data |
| Largest by area | "Which is largest?" | Knowledge K7 |
| New formats | Landlocked; borders-both ("grenzt an Frankreich UND an Österreich"); EU membership and driving side; flag properties; a themed run | Knowledge K8; flag features |

Capital trap rules:

- A trap is a curated city of the target only, never a correct answer and never a pool country's primary capital. The importer checks both.
- A seat of government, such as La Paz for Bolivia, is defensible and never a trap.
- A question shows at most one trap. It is stored as a synthetic option code such as `city:AU`.

How a themed run ranks is decided when it ships.

Not planned:

| Item | Why |
| --- | --- |
| Practice mode | The learning card gives most of its learning value |
| Either-or and estimate | A 50 % guess or a tolerance clashes with sudden death |
| Map tap | Needs Natural Earth shapes and a new UI; microstates are untappable |
| Speed run | Fights the 300 ms rule and network fairness |
| World Heritage sites, peaks, rivers as questions | A new entity kind at large cost |
| Flag or capital → calling code | One memorised fact on another; calling-code referents give the same depth |
| Same calling code, currency or language as X | Only +1 has several holders; the Euro and English make the rest trivial |
| Neighbour count | Blocked pairs make the count disputable |
| Calling code → currency or language, or → continent | No value beyond the existing referents; the zone digit gives the continent away |
| Subregion odd-one-out | Players do not know the subregion names |

## Decisions

| Decision | Alternatives weighed | Why |
| --- | --- | --- |
| Ordered candidate groups | Weighted similarity sampling; three closeness levels | Explainable and testable; the alternatives rest on guessed weights |
| Levels, windows and tiers (D21, D22) | An uncapped window up to the level; hand-set tiers; a case rating by type and target fame | Owner rulings; a case rating needs guessed coefficients |
| Uniform targets at every level (D21) | Fame tiers per level | Players met the same famous countries at the start of every run |
| An explicit NOT cap per level; never two NOT in a row | A share derived from the window | Under sudden death a NOT miss is usually a misread |
| Two-hop neighbours first for neighbour answers | Subregion only | The natural closeness of a border; it yields Liechtenstein for Germany |
| Referring prompts of depth one; NOT only on the relation | Deeper chains; a negated referent | Readable in 15 seconds |
| NICHT pill in a non-error accent | Uppercase only; a red frame | Players look at the prompt card; red already means "wrong" |
| A shared-word giveaway check, in de or en | A stem detector over all types; word containment | A stem filter drops fair items such as France → French; containment misses El Salvador and San Salvador |
| Look-alikes grown by hand from lure shares | Rasterised flag similarity | The beta shows real confusions at no build cost |
| A uniform correct value for multi-valued answers | Weights from CLDR speaker shares | Shares are noisy; a primary subset waits for player reports |

## Testing

- The question-space check (`TestQuestionSpace`) enumerates every case over the real catalogue. It tests each against the raw catalogue lists, never through `candidates()`.
  [prd-quiz-knowledge.md](prd-quiz-knowledge.md#testing) lists its rules.
- `checkRun` keeps the sampling properties over seeded runs: windows, no repeated target within a cycle, a new cycle never opening on the previous target, the variety rules and the NOT cap.
- `TestFirstQuestion` pins uniform first targets: each pool country within 0.6 to 1.4 times its fair share.
- `stats.sql` gets no test: it is a report.

## Out of Scope

- A difficulty model, calibration from answers and generate-and-rank selection.
- Weighted similarity sampling and a language-family proximity map.
- Breather questions and type weights beyond the window.
- A question report button; it is revisited before the public launch.
- Double negation, a negated referent, and referring prompts deeper than one referent.
- Maritime neighbours.
