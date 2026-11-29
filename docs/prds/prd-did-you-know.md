# PRD: Did you know? (facts and phrases)

Which fact or phrase set a missed run's result shows, and how.
Its content comes from the pipeline of [prd-generated-content.md](prd-generated-content.md), which owns production, judgement, sources and licences.
Screens: game over (06, 06b) and new record (07) in [screens.md](../redesign/screens.md).

## Summary

Under the learning card, the result shows one "Wusstest du?" card about the missed question's country.
It tells something the learning card does not, in one of two kinds, each half the time when the country has both:

- a short fact with its source, such as "Mali – Binnenstaat: kein Zugang zum offenen Meer.";
- five basic words in an official or regional language of the country: hello, thank you, goodbye, yes, no.

Only judged items ship. This PRD picks, shows and words the card, and sets the rules a shipped item must meet.

## Decisions

- The pick is a pure function in the quiz core, `quiz.PickDidYouKnow`, which the HTTP presenter maps. It reads the run's target and id, which the core owns.
- A fact names none of the values the learning card lists; an editorial rule plus the card-value guard enforce it, not tags per fact.
- Shipped items land in the catalogue artefact: each country carries its `Facts` and `PhraseSets` under the dataset's ODbL (owner ruling). No new port is needed.

## Data

- A fact is the pipeline's fact item. The pool code in its id `fact.<CC>.<key>` is its subject.
- A phrase set has:
  - an id `phrases.<lang>`, or `phrases.<lang>.<CC>` for a national variant limited to that pool country;
  - the catalogue code of a language official or regional in a pool country;
  - its BCP 47 tag `lang`: the language code, or that code plus subtags, such as `zh-Hant` for Taiwan;
  - its writing direction `dir`, `ltr` or `rtl`;
  - the words, keyed `hello`, `thanks`, `bye`, `yes`, `no`; a word with no plain equivalent may be left out;
  - a Latin transliteration for each word not written in Latin script, and none for a Latin word;
  - a source name and an https URL.
- The importer resolves each country's phrase sets: per official or regional language, the set limited to that country, else the unlimited set, sorted by id.
- The importer fails when a shipped item:
  - is a fact whose pool code is unknown;
  - is a phrase set of a language neither official nor regional in a pool country, or limited to a country where its language is neither;
  - is a phrase set with fewer than four words;
  - has a `dir` other than `ltr` or `rtl`, or a `lang` that is not the set's language code or that code plus subtags;
  - has a non-Latin word without a transliteration, or a Latin word with one.
- The importer's report lists the pool countries without a shipped fact and the languages without a shipped phrase set.
- Nothing is stored per run; the pick is recomputed on every read.

## Coverage

- Goal: at least three shipped facts for each of the 197 pool countries; `make content-count` lists the gaps.
- Goal: a shipped phrase set for each of the catalogue's official and regional languages, German and English included.
- Coverage is a goal, not a release gate. The card is absent for a target without shipped content.

## Selection

- Only for a finished run, which always ends on a missed question (end reason `wrong` or `timeout`).
- Candidates: the target's shipped facts and resolved phrase sets, each in id order. Derived, drafted and written facts form one list.
- A hash of the run id seeds the draw, so a reload shows the same card.
- The seed first draws the kind, fact or phrases, each half when both have candidates; then one candidate of that kind, uniformly.
- A content change may change an old run's card on reload, as the learning card also reads the current catalogue.

## API

`GET /api/runs/{id}` carries `result.didYouKnow` beside `result.fact`. It is absent when there is no card, else one of:

- `{kind: "fact", text: {de, en}, source: {name, url}}`;
- `{kind: "phrases", language: {de, en}, lang, dir, words: [{key, word, transliteration?}], source: {name, url}}`.

`language` is the catalogue's label. `lang` is the one language tag on the wire; it may carry a region subtag, as Dari's `fa-AF` does.
Item ids stay off the wire.

## Frontend

- `DidYouKnowCard` as in [design-system.md](../redesign/design-system.md): an `<aside>` on `info-surface`, heading and icon in `info`.
- A globe icon marks a fact, a speech bubble a phrase set.
- The result lists it right after the learning card.
- The source is a link with a 44 px target. Back returns to the same result, because the pick is stable.
- Phrases form a `<dl>`:
  - each tile is a `<div>` holding a `<dt>` meaning, then a `<dd>` word; CSS shows the word above the meaning;
  - each word carries the set's `lang` and `dir`;
  - the transliteration sits under the word, `aria-hidden`, so no screen reader reads it in the foreign voice.
- Tiles wrap; a word never clips. A line under the grid names the language, then the source.
- Non-Latin words render in the system fallback of `--font-sans`; no web font is added (D12, D16).
  A device without a font for a script still shows the transliteration.
- A fact's text is catalogue content, not a UI string, so it stays out of `messages.ts`. The card's copy is in [copy.md](../redesign/copy.md#result).

## Editorial rules

The draft tool's prompt contract quotes these rules, and the curator applies them when judging.

- A fact names none of the learning card's values for its country: the flag's look, capital, continent, languages, currencies, calling code and neighbours.
  - It may speak of "Bhutans Hauptstadt" without naming Thimphu.
  - The card-value guard checks the labels of every shipped fact. The flag's look has no label, so the curator catches it.
  - An attribute the learning card gains joins this rule.
- Facts follow the [knowledge PRD's editorial rules](prd-quiz-knowledge.md#editorial-rules).
  They also avoid politics, conflicts and rankings that change yearly, such as "the largest population".
- A landmark may be a religious building. Its fact then speaks of the building, not the faith.

## Testing

- `TestCheckPhraseSet` and `TestResolve` hold this PRD's importer checks; `TestPhraseSetsFor` pins the resolution.
- A table test of the selection beside `chosen_test.go` pins the pick, its balance over fixed run ids and its stability.
- The `run-finished`, `run-timeout` and `run-phrases` contract goldens pin both card shapes.
  The DE runs behind the fact goldens restart until the pick gives a fact, so a German phrase set cannot flip them.
- `play.test.tsx` renders a fact card with its source link and a phrase grid with `lang` and `dir` on each word.

## Out of Scope

- Audio pronunciation and a web font for non-Latin scripts.
- Facts during the run or on correct answers.
- Avoiding a card the player saw in an earlier run.
- Facts about regional languages.
- User-submitted facts or corrections in the app; GitHub issues suffice.
