# PRD: Memory hooks

> Follow-up of the redesign; see [prd-redesign.md](prd-redesign.md). Screen: game over, near miss (06) in [docs/redesign/screens.md](../redesign/screens.md).
> Its data follows the editorial rules of [prd-quiz-knowledge.md](prd-quiz-knowledge.md#editorial-rules).

## Problem Statement

A miss ends the run, and the learning card explains it.
The card states the answer in one template sentence, such as "Deine Flagge gehört zu: Guinea."
That sentence says what is true, but not how to remember it.
A player who confused Mali with Guinea learns which flag was right, not how to recognise it.
The next time Mali comes up, the player guesses again.

## Solution

Under the template sentence, the learning card shows one memory hook where one is written.
A memory hook is a short, hand-written trick to remember one fact about the missed country.
It is a contrast, a picture or a word link.
An example for Germany: "Schwarz, Rot, Gold: von oben nach unten wird die Flagge heller."
The same hook shows whatever the player picked, and after a timeout.
Where no hook is written, the card looks as it does now.
Hooks come from a curated data file, checked in and reviewed like the country data.
Writing starts with the targets and pairs players miss most, read from the owner statistics.

## User Stories

- As a player who missed a flag, I want a trick to recognise it, so that I pick right next time.
- As a player who missed a capital, I want a link between country and capital, so that the pair sticks.
- As a player after a timeout, I want the same hook, so that I still learn something.
- As a player reading in English, I want an English hook that works in English, so that it is no clumsy translation.
- As a player whose miss has no hook, I want the usual card, so that nothing looks missing.
- As the owner, I want every hook reviewed in the repository, so that the game never teaches a wrong trick.
- As the owner, I want a list of the most-missed targets and pairs, so that hooks go where players fail.

## Implementation Decisions

### Boundaries

| Text | Source | Per | States the asked answer | Where |
| --- | --- | --- | --- | --- |
| Learning sentence | Template in the play feature's messages | Question type | Always | Learning card, every miss |
| Memory hook | Curated data file | Target and attribute | Yes, as a trick to remember it | Learning card, under the sentence, where written |
| Did-you-know fact | Curated data file ([prd-did-you-know.md](prd-did-you-know.md)) | Country | Never | Own card under the learning card |

- A hook states only its target's name and the target's values of its own attribute.
  - A flag hook describes the flag; a neighbour hook names neighbours; a capital hook names the capital.
  - The review checks it.
- A did-you-know fact names none of the values the learning card lists, the flag's look included.
- So a hook and a fact share at most the country's name. A phrase set may name the language a language hook names.

### Approach

What a hook is keyed by:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| Target and attribute | Low | A hook must read well for every type over its attribute and after any pick | High: a versus field can join the file later | **Yes**: one flag hook serves `flag_name`, `name_flag`, `capital_flag` and every other flag type |
| Target, attribute and an optional versus country, shown only after a pick of that country | Medium | Many versus hooks can never show, see below; neighbour picks need a new rule | High | No: the card already shows the correct and the picked choice side by side |
| Question type and target | Medium | The same trick written once per type: up to seven copies for one flag | High | No |
| Type, target and distractor, as the lure-share rows | High | No hook after a timeout or for an unlisted distractor; tiny reuse | High | No, but those rows feed the coverage worklist |

Why versus hooks often cannot show:

- A flag type never offers a target's look-alike, so a look-alike versus hook is dead data.
- A value several countries hold, such as a continent or the Euro, has no pick country.
- A neighbour answer's pick has several holders under the current pick rule.

Where hooks live:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| A curated file the importer validates and writes into each country of the embedded catalogue | Low | None beyond the importer's checks | High | **Yes**: no new port; `Catalogue.Pool()` already carries them, like `Lookalikes` |
| A separate embedded artefact with a new `quiz.Catalogue` lookup | Medium | Every catalogue fake grows a method | High | No: hooks are own words and take the catalogue's ODbL |
| A map in the play feature's messages | Medium | The wire carries no country code, so the client has no key; the review dump cannot read it | Medium | No |

Where the hook shows:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| A second paragraph under the template sentence | Low | The card grows by up to four lines on a phone | High | **Yes**: the pick sentence, the timeout and too-fast prefixes stay as they are |
| Replacing the template sentence, as screen 06 shows | Low | The hook loses the pick sentence's country; every hook must read well after a timeout | High | No |
| Its own card | Medium | Two cards say "remember this" | High | No |

### Data

- One curated file, `memory-hooks.json`, beside the existing curated files. It maps a pool country code to its hooks.
- A hook has:
  - its attribute: `flag`, `capital`, `region`, `currency`, `language`, `calling_code` or `neighbour`;
  - German and English text of at most 140 characters each;
  - optionally a source: the https URL of a published mnemonic the text adapts.
- `name` is no hook attribute: every question type has another attribute, and the hook covers that one.
- `regional_language` is no hook attribute: such a trick is about the language, not the target country.
- A target has at most one hook per attribute.
- The importer writes each hook's attribute and text into the dataset as `Country.Hooks`, sorted by attribute.
- The source stays in the curated file. Nothing reads it at runtime.
- The file joins NOTICE's ODbL path list with the other curated files. Hooks are own words and hold no third-party text.
- The importer keeps its own list of the seven hook attribute ids, because it imports only the country package.
- The importer fails the gate on:
  - an unknown target;
  - an attribute outside its list;
  - two hooks with the same target and attribute;
  - a missing de or en text, or a text over 140 characters;
  - a source that is not an https URL.
- A hook no question can reach fails the real-catalogue test, see Testing Decisions.
  This covers a target without a value for the attribute, such as `neighbour` for an island state.
  It also pins the importer's id list against `quiz.Attr`.
- No migration: nothing is stored per run, and the hook is recomputed on every read.
- A hook edit changes the card of an old run on reload. The learning card's facts already read the current catalogue.

### Selection

- A pure function in the quiz core, `quiz.MemoryHook`, beside `quiz.ChosenCountry`. It takes the pool and the missed question.
- The question's hook attributes are its answer attribute, then its prompt attribute, each without `name` and `regional_language`.
  - `capital_region` gives `region`, then `capital`; `flag_name` gives `flag`.
  - A NOT type uses its own prompt and answer attributes; polarity changes none.
  - `region_not_name` gives `region`; `name_not_neighbour` gives `neighbour`.
- The function returns the target's hook for the first hook attribute that has one, else none.
- The pick plays no part. A wrong pick, a timeout and a too-fast pick get the same hook.
- The pick is deterministic. One question gives one hook, so a reload shows the same card.
- Only a finished run with a missed question has one, like `result.fact`. A completed run has none.

### API

- `GET /api/runs/{id}` gains `result.fact.hook: {de, en}`. It is absent when no hook matches, like `spokenIn`.
- The attribute and the source stay off the wire.
- The presenter's `fact` maps `quiz.MemoryHook`. No new route, no new port.

### Frontend

- The play feature's `fact` schema gains an optional `hook`.
- `LearningCard` renders the hook in the reader's language as its own paragraph right under the learning sentence.
- The paragraph takes the sentence's style.
- It shows wherever the sentence shows: after a wrong pick, a timeout and a too-fast pick.
- No new UI string: the card's title "Merk dir das" / "Remember this" already frames the hook.
- Hook text is plain. No markup, no emphasis.

### Coverage

- Coverage is a worklist, not a goal. The importer prints no gap list: 197 targets times seven attributes is no target.
- `stats.sql` gains one query: misses by question type and target, for n ≥ 10.
  It lists answers, misses and miss share.
- The existing "Distractor lure shares" query lists type, target and distractor per row.
- Order of work:
  1. Lure rows over the engine PRD's review threshold: lure share above 50 % with n ≥ 10.
     - The curator first checks defensibility. An unfair pair gets a rule or data fix, not a hook.
     - A pair that meets the look-alike rule gets the look-alike entry.
     - A fair pair gets a plain hook on the target over the type's answer attribute.
  2. The most-missed (type, target) rows, by miss share, get a plain hook on the type's answer attribute.
  3. Two seeds:
     - Mali's flag, from the redesign's example, rewritten as a plain hook. Mali and Guinea pass step 1's look-alike check first.
     - Germany's flag, which the `run-timeout` golden shows.
- The first batch holds every qualifying row of steps 1 and 2, and the two seeds.
- Later batches follow `make prod-stats` after each release.

### Content workflow

- Drafts may come from a person or from an LLM. A person checks every hook against the catalogue and the flag before merge.
- `make data-review` appends one section per hook, headed `## hook <target> <attribute>`, like the case headings. It lists:
  - both texts;
  - the target's value for the attribute, rendered as the case sections render it;
  - the question types the hook can show on: those over its attribute whose cases include the target.
- The reviewer reads the source in the curated file's diff.
- Editorial rules, beyond the knowledge PRD's:
  - The de and en texts are written for their language. A rhyme or pun may differ between them.
  - A hook names no country but its target, except a neighbour hook's neighbours.
  - Countries carry their catalogue name in that language. The template article rule does not bind hand-written text.
  - Flag positions read from the hoist, as the game shows the flag: "links" is at the mast.
  - A flag hook never rests on telling red from green alone.
  - No politics, stereotypes or jokes about people.

## Testing Decisions

- Importer: each failure above joins the table of `TestImporterRejects`. `make data-check` diffs the generated dataset.
- Quiz core, a table test of `MemoryHook` over a small pool, like `chosen_test.go`:
  - the answer attribute's hook beats the prompt attribute's;
  - the prompt attribute's hook shows when the answer attribute has none;
  - a NOT type matches the hooks of its prompt and answer attributes;
  - `regional_language_name` gets none, and a target without hooks gets none.
- Quiz core over the real catalogue, beside `TestQuestionSpace`:
  - every curated hook is reachable through at least one case of `Cases()` over its attribute;
  - such a case has the hook's target as its target, and the hook's attribute as its prompt or answer.
  - This catches a hook on a target less famous than the calling-code types' fame cap.
  - It also catches a target without a value for the attribute, and an attribute id `quiz.Attr` lacks.
- Contract:
  - The `run-timeout` golden, a timed-out `flag_name` on DE, carries `fact.hook` from the DE flag hook.
  - `hook` joins the golden's pinned values, so a text edit does not churn the golden.
  - The `run-finished` golden, a `regional_language_name` miss, stays without `hook`.
- Frontend, in `play.test.tsx` with `FakeApi`: a result whose `fact` carries a hook shows it under the sentence.
- Absent hook in the UI: none, covered by the optional schema, the `run-finished` golden and the frontend's golden parse test.
- The pick's independence: none, covered by the signature, which takes no pick.
- The review dump and the new `stats.sql` query: none. People read their output.

## Out of Scope

- Versus hooks that contrast the target with the picked country.
- Markup or emphasis in hook text, such as the bold phrase on screen 06.
- More than one hook per card, and random choice among hooks.
- Hooks on `name` or on `regional_language`.
- Hooks during play, on a correct answer, or in the 1.3 s reveal of screen 05.
- Hooks that vary by level.
- Images or drawings as hooks.
- An author per hook; git records who wrote it.
- The source in the UI.
- Hook submissions in the app; issues on GitHub suffice.
- Measuring a hook's effect per player. No hook is stored per run.

## Further Notes

- It is planned after the question-kinds plan lands, because `calling_code`, `neighbour` and the NOT types come from it.
- Its quiz-core function joins the question-engine context; its data joins the knowledge context.
- `stats.sql` cannot see hooks: the catalogue has no table (D13). The curator compares a hooked target's miss share across releases by hand.
- The hook paragraph under the sentence, unbolded, changes the A+ look of screen 06. It needs the owner's confirmation.
- Documents this PRD changes when it lands:

| Document | Change |
| --- | --- |
| `docs/UBIQUITOUS_LANGUAGE.md` | Memory hook moves from the follow-up table into the main table; the Learning card row names the hook |
| `docs/game-rules.md` | The result paragraph adds "and, where one is written, a memory hook" |
| `docs/prds/prd-redesign.md` | Out of Scope drops curated memory hooks |
| `docs/prds/prd-question-engine.md` | Learning card lists `hook`; Measuring question quality lists the miss query per type and target |
| `docs/prds/prd-quiz-knowledge.md` | Curated files and Protections name the hook file and its checks; the duplication table gains the hook attribute ids |
| `docs/redesign/screens.md` | 06 item 4 describes the hook under the sentence; the intro's follow-up list drops it |
| `docs/redesign/design-system.md` | The `LearningCard` row adds the hook paragraph |
| `docs/redesign/copy.md` | Learning sentences: a hook, when present, follows the sentence |
| `data/SOURCES.md`, `NOTICE` | The curated-file table and the ODbL path list gain the hook file |

The duplication-table row for the knowledge PRD:

| Duplication | Decision |
| --- | --- |
| Hook attribute ids in the importer and `quiz.Attr` | Keep. The importer imports only the country package; the real-catalogue test fails on a hook no case reaches |
