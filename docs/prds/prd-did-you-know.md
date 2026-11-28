# PRD: Did you know? (facts and phrases)

> Follow-up of the redesign; see [prd-redesign.md](prd-redesign.md). Screens: game over (06, 06b) and new record (07) in [docs/redesign/screens.md](../redesign/screens.md).
> Its data follows the source rules of [prd-quiz-knowledge.md](prd-quiz-knowledge.md#sources-and-licences).

## Problem Statement

A miss ends the run, and the learning card explains it.
That card shows only what the quiz asks: name, flag, capital, continent, languages and currencies.
The game covers 197 countries but says nothing about them beyond these attributes.
No curiosity is sparked, and nothing makes a country memorable.

## Solution

Under the learning card, the result shows one "Wusstest du?" card about the missed question's country.
It tells something the learning card above does not.
It is one of two kinds, each half the time when the country has both:

- a short fact with its source, such as "In Mali steht die Große Moschee von Djenné, das größte Lehmgebäude der Welt.";
- five basic words in an official language of the country: hello, thank you, goodbye, yes, no.

The facts and words come from curated, sourced data files, checked in like the country data.

## User Stories

- As a player, I want a surprising fact about the country I just missed, so that I remember it next time.
- As a player, I want to learn hello, thank you, goodbye, yes and no in that country's language, so that I take something useful away.
- As a player, I want to see where a fact comes from, so that I can trust it and read more.
- As a player, I want the card to tell me something the learning card does not, so that it adds something new.
- As a player who reloads or comes back from the source, I want the same card, so that the result does not shift.
- As a screen reader user, I want foreign words read in their language, so that I hear the right pronunciation.
- As the owner, I want every fact sourced and reviewed in the repository, so that the game never teaches something wrong.

## Implementation Decisions

### Approach

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| Curated files of facts in own words and of phrase sets, drafted from Wikipedia, Wikidata and Wiktionary, reviewed, built by the importer like the catalogue | Medium (content work) | Content takes time; coverage grows over releases | High | **Yes** |
| Generate facts from Wikidata statements only (highest point, area, founding year) | Medium | Correct but dull; no phrases | High | No, but usable as a seed for the curated file |
| Fetch Wikipedia summaries at runtime | Low | Network at runtime, unchecked text, copied CC BY-SA prose | Low | No: [prd-rebuild.md](prd-rebuild.md) keeps all data checked in |

Where the pick happens:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| A pure function in the quiz core, mapped by the HTTP presenter | Low | None beyond the function | High | **Yes**: the rule reads the run's end reason and target, which the core owns, like `quiz.ChosenCountry` |
| Inside the presenter, beside the learning-card `fact` | Low | A game rule in an adapter, which only maps | High | No |
| In the frontend, over every candidate sent | Medium | A larger payload; the rule tested twice | High | No |

How a card avoids repeating the learning card:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| An editorial rule: a fact names none of the values the learning card lists for its country | Low | A reviewer must catch a slip | High | **Yes**: the learning card shows these values on every miss, so a restated one adds nothing |
| A list of revealed attributes per fact, excluded by the question's attributes | Medium | Every fact is tagged; the selection depends on each new question type's attribute ids | High | No: it only hides values the learning card shows anyway |
| No rule | None | A fact may restate the capital shown just above it | High | No |

Where the files land:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| Into the catalogue artefact: each country carries its facts and its phrase sets, as it carries `Lookalikes` | Low | None beyond the importer's checks | High | **Yes, if the files take the ODbL**: no new port, `Catalogue.Pool()` carries them |
| A separate embedded artefact keyed by country, read through one new `quiz.Catalogue` lookup | Medium | Every catalogue fake grows a method | High | **Yes, if the files take another licence**: the artefact keeps its own licence note |

- The choice follows the licence decision below.
- The selection function takes the target's facts and phrase sets as arguments, so the core is the same either way.

### Licence

- Open: the owner decides it before the first content lands.
- Recommendation: the ODbL with the other curated files, as no source text is copied.
- Until then the default holds: facts are written in own words and cited by URL. No Wikipedia or Wiktionary prose is copied.
- Single phrase words are cited by URL as well.
- Wikipedia, Wikidata and Wiktionary are cited per card, not in the footer credit, because nothing is copied.
- `NOTICE` and the data sources list name the two files and their licence.

### Data

- One curated file of facts and one of phrase sets, beside the existing curated files.
- A fact has:
  - an id;
  - its subject: one pool country;
  - German and English text of at most 140 characters each;
  - a source name and an https URL.
- A phrase set has:
  - the catalogue code of an official language;
  - optionally the pool countries it is limited to, for a national variant;
  - its BCP 47 tag `lang`: the language code, or that code plus subtags, such as `zh-Hant` for Taiwan;
  - its writing direction `dir`, `ltr` or `rtl`;
  - the five words, keyed `hello`, `thanks`, `bye`, `yes`, `no`;
  - a Latin transliteration for each word not written in Latin script, and none for a Latin word;
  - a source name and an https URL.
- A word with no plain equivalent, such as yes and no in some languages, may be left out. The card then shows four words.
- German and English get no phrase set. They are the two UI languages, so their words teach nothing.
- The importer resolves each country's phrase sets: per official language, the set limited to that country, else the unlimited set.
- The importer validates both files and fails the gate on:
  - a missing de or en text, or a missing source name or URL;
  - a source URL that is not https;
  - an over-long text;
  - an unknown country or language;
  - a phrase set limited to a country where its language is not official;
  - a duplicate fact id, or two phrase sets for one language and country;
  - a phrase set for German or English, or with fewer than four words;
  - a `dir` other than `ltr` or `rtl`;
  - a `lang` that is not the set's language code or that code plus subtags;
  - a non-Latin word without a transliteration, or a Latin word with one.
- Its report stage lists the pool countries without a fact.
- It also lists the official languages other than German and English without a phrase set.
- No migration: nothing is stored per run, and the pick is recomputed on every read.

### Coverage

- Goal for the first release: one fact for each of the 197 countries.
- Also phrases for each country's most spoken official language other than German and English, where it has one.
- CLDR `territoryInfo.json`, vendored for the importer, picks the most spoken official language.
- Coverage is a goal, not a release gate. The card is absent for a country without content.

### Selection

- Only for a finished run with a missed question (end reason `wrong` or `timeout`). A completed run gets none.
- Candidates: the target's facts and the target's phrase sets.
- The seed first draws the kind, fact or phrases, each half when both have candidates.
- It then draws one candidate of that kind uniformly.
- A hash of the run id seeds the draw, so a reload shows the same card.
- A content edit may change an old run's card on reload, as the learning card already reads the current catalogue.
- One card per run, never more.

### API

- `GET /api/runs/{id}` gains `result.didYouKnow` beside `result.fact`. Like `fact`, it is absent when there is no card. Otherwise it is one of:
  - `{kind: "fact", text: {de, en}, source: {name, url}}`;
  - `{kind: "phrases", language: {de, en}, lang, dir, words: [{key, word, transliteration?}], source: {name, url}}`.
- `language` is the catalogue's language label.
- `lang` is the one language tag on the wire. It may hold the target's region subtag, as in `fa-AF`.
- The presenter's no-code rule guards open questions. A finished run's card names nothing the learning card does not.
- No new route.

### Frontend

- `DidYouKnowCard` as in [design-system.md](../redesign/design-system.md): an `<aside>` on `info-surface`, heading and icon in `info`.
- A globe icon marks a fact, a speech bubble a phrase set, as in prototypes 06 and 06b.
- The result's sections list it right after the learning card, in every row that lists the learning card. Gap bar and challenge note follow it.
- The source is a link with a 44 px target, like the footer's. Back returns to the same result, because the pick is stable.
- Phrases form a `<dl>`:
  - each tile is a `<div>` holding a `<dt>` meaning, then a `<dd>` word;
  - CSS shows the word above the meaning;
  - each word carries the set's `lang` and `dir`;
  - the transliteration sits under the word, `aria-hidden`, so no screen reader reads it in the foreign voice;
  - the meanings come from the app's messages.
- Tiles wrap; a word never clips.
- Tiles use a new token `info-surface-2` `#1E3550`. Words are `foreground` (11.6:1), meanings `foreground-muted` (5.7:1).
- Non-Latin words render in the system fallback of `--font-sans`. No web font is added (D12, D16).
- A device without a font for a script is accepted; the transliteration still reads.
- Limiting coverage to scripts Baloo 2 covers was rejected: it drops the phrases of Arabic, Amharic, Georgian, Khmer and every other non-Latin script.
- A line under the grid names the language with its label, then the source.
- Copy, from the "Did you know" rows of [copy.md](../redesign/copy.md#follow-ups):

  | Key | de | en |
  | --- | --- | --- |
  | `dykTitle` | Wusstest du? | Did you know? |
  | `phrasesTitle` | Wusstest du? So spricht man in: {country} | Did you know? This is how they talk in: {country} |
  | `phraseHello` | Hallo | Hello |
  | `phraseThanks` | Danke | Thank you |
  | `phraseBye` | Tschüss | Goodbye |
  | `phraseYes` | Ja | Yes |
  | `phraseNo` | Nein | No |
  | `phrasesLanguage` | Sprache: {language} | Language: {language} |
  | `source` | Quelle: {source} | Source: {source} |

- `{country}` is the learning card's `fact.name`. Each `phrase*` key is the meaning of the word key it names.

### Content workflow

- Drafts may come from tooling: a script over Wikidata, or an LLM summarising a cited Wikipedia section in own words.
- A person checks every entry against its source before it is merged.
- A fact names none of the values the learning card lists for its country: the flag's look, capital, continent, languages, currencies.
  The question-kinds plan adds the calling code and the neighbours to that list.
  It may speak of "Bhutans Hauptstadt" without naming Thimphu.
- Facts follow the [knowledge PRD's editorial rules](prd-quiz-knowledge.md#editorial-rules).
  They also avoid politics, conflicts and rankings that change yearly, such as "the largest population".
- A landmark may be a religious building. Its fact then speaks of the building, not the faith.

## Testing Decisions

- Importer:
  - the validation failures above join the table of `TestImporterRejects`;
  - a table test beside it pins the resolution: a limited phrase set replaces the unlimited one only for its countries;
  - `make data-check` diffs the generated artefact.
- Quiz core, a table test of the selection like `chosen_test.go`:
  - a target with one fact gets that fact; a target with one phrase set gets that set;
  - over a fixed set of run ids, every candidate of a two-candidate target is picked at least once;
  - over 100 fixed run ids, a target with one fact and ten phrase sets shows the fact 35 to 65 times;
  - the same run id gives the same non-nil pick twice;
  - a completed run gets no card, though its last target has a fact.
- Contract:
  - the `run-finished` and `run-timeout` goldens carry `didYouKnow`;
  - both pin a question about DE, so the goldens need one DE fact. That fact ships with the first content;
  - the pick varies with the run id. The golden's edit hook fixes it after checking its shape, as the leaderboard golden fixes its first row;
  - `pinQuestion` gains a target;
  - a `run-phrases` golden pins a miss whose target the test chooses with the selection function and this run's id.
    The served card is then a phrase set;
  - the frontend contract test gains its row.
- Frontend, in `play.test.tsx` with `FakeApi`: a fact card with its source link, and a phrase grid with `lang` and `dir` on each word.
- Absent card: none, covered by the quiz-core test and the optional field.

## Out of Scope

- Audio pronunciation.
- A web font for non-Latin scripts.
- Facts during the run or on correct answers.
- Avoiding a card the player saw in an earlier run.
- Facts about regional languages, and phrase sets for them.
- User-submitted facts or corrections in the app; issues on GitHub suffice.

## Further Notes

- It reads no question attribute ids, so it does not wait for the question-kinds plan.
- The facts on the design screens (Djenné, Thimphu, the Hungarian words) are examples and still need checking against their sources.
- The Thimphu fact of screen 07 drops the capital's name under the editorial rule.
- Documents this PRD changes when it lands:

| Document | Change |
| --- | --- |
| `docs/UBIQUITOUS_LANGUAGE.md` | Did-you-know card, Did-you-know fact and Phrase set move from the follow-up table into the main table |
| `docs/game-rules.md` | The result paragraph adds the did-you-know card after the learning card |
| `docs/prds/prd-redesign.md` | Result rows 2–10 list the card after the learning card; Out of Scope drops it |
| `docs/redesign/screens.md` | Screens 06, 06b and 07 describe the card instead of "absent until that PRD ships" |
| `docs/redesign/design-system.md` | The `info-surface-2` token; the `DidYouKnowCard` row's `<dl>` tiles and transliteration |
| `docs/redesign/copy.md` | The "Did you know" rows move from Follow-ups into the result section |
| `docs/redesign/tools/annotations.json` | Screen 07's Thimphu note follows the editorial rule |
| `data/SOURCES.md`, `NOTICE` | The two files, their sources and their licence |
