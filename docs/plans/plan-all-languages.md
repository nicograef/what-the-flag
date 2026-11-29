# Plan: Vocabulary for every catalogue language

> Source PRD: [prd-did-you-know.md](../prds/prd-did-you-know.md) (phrase sets), [prd-generated-content.md](../prds/prd-generated-content.md) (pipeline)

## Goal

Every one of the catalogue's 240 languages ships a phrase set: 126 official, 148 regional, 34 of them both. German and English are included. The card shows a set on every country where its language is official or regional. Every script a set uses renders in a self-hosted font on any device.

Owner rulings (2026-11-29):
- The scope is the catalogue's 240 languages. The catalogue itself does not grow.
- German and English get phrase sets too.
- Non-Latin scripts use self-hosted Noto fonts, loaded on demand and kept out of the offline precache.

## Architectural decisions

- **Eligibility.**
  - A phrase set's language must be official or regional in at least one pool country.
  - A set limited to a country (`phrases.<lang>.<CC>`) needs its language official or regional there.
  - `content.UILanguage` goes away.
- **Card.**
  - A country's sets cover its official and regional languages, sorted by id. `quiz.PickDidYouKnow` stays unchanged.
  - The wire, title and copy stay unchanged. The card already shows "Sprache: {language}" under the words.
- **Content.**
  - Derived sets come from the vendored Wiktionary tables for every catalogue language.
  - A curated `wiktionaryCodes` entry maps a language Wiktionary lists under another code or script.
  - A language without a usable row gets a `written` set from a cited source. Only judged items ship.
- **Fonts.**
  - Static `@fontsource/noto-*` packages (OFL-1.1) at weight 700. Vai and Tifinagh exist only at 400.
  - Tibetan uses `noto-serif-tibetan`, since no Noto Sans Tibetan exists. Devanagari reuses Baloo 2's own Devanagari subset from the installed package.
  - Each face goes into `fonts.css` with its package's `unicode-range`, one face per Fontsource subset the script needs. Examples: cyrillic and cyrillic-ext, greek and greek-ext.
  - The family is "WTF Scripts", after Baloo 2 in `--font-sans`.
  - Japanese, Chinese and Korean are sliced and overlap on Han. `fonts.css` imports their packages' `700.css`, and `:lang(ja)`, `:lang(zh)` and `:lang(ko)` pick the family; the card sets `lang` on each word.
  - The service worker's precache leaves out every file whose name holds `noto-`. Caddy serves `/assets/*` as immutable, so the browser cache keeps them; the card needs the API anyway, so it has no offline use.
  - CSP stays same-origin (D12).
- **Decision record.** Phase 3 writes both decisions: D23 records the scope and the German and English inclusion, and D16 names the Noto faces.

## Inventory

- `backend/internal/content/phrases.go — CheckPhraseSet(), PhraseSetsFor(), UILanguage()`: the eligibility rules. `UILanguage` has three callers, all in this plan.
- `backend/cmd/importdata/wiktionary.go — phraseLanguages(), derivePhraseSets(), checkWiktionaryCodes()`: which languages get a derived set, and the "no Wiktionary row" warning.
- `backend/cmd/importdata/main.go`: the second `phraseLanguages` caller and the "ship no phrase set" warning.
- `backend/internal/quiz/didyouknow.go — PickDidYouKnow()`: a uniform pick between fact and phrases, then within them.
- `backend/internal/contract/quiz_integration_test.go — pinFactCard`: pins DE runs to a fact card.
- `frontend/src/index.css`: the Baloo 2 faces (latin, latin-ext, vietnamese) and `--font-sans`.
- `frontend/vite.config.ts — serviceWorker()`: the precache list.
- `frontend/src/sw/worker.ts — cacheFirst()`: matches the cache, else fetches, and stores nothing.
- `data/phrase-sets.json`: judgements, `wiktionaryCodes` and written sets.
- `/home/nico/r/what-the-flag-wt/apply-judgements.py`: merges verdict files into the curated files.
- The review workflow script: `/home/nico/.claude/projects/-home-nico-r-what-the-flag/3c6c08e1-f8e2-4b63-9b16-42d2a9f0c724/workflows/scripts/wtf-draft-review-wf_fbe5a3f8-9a0.js`, args `{file, out, slices}`.
- Scripts of the 240 languages, from CLDR likely subtags (`data/sources/cldr/supplemental/likelySubtags.json`):
  - Latn 180, Cyrl 16, Arab 10, Deva 5, Ethi 3, Cans 3, Tibt 2, Tfng 2.
  - One language each: Beng, Cher, Thaa, Grek, Hebr, Armn, Jpan, Geor, Khmr, Kore, Laoo, Mymr, Guru, Sinh, Taml, Telu, Thai, Vaii, Hans.

## Open questions / Risks

- **Fontsource (checked against npm and api.fontsource.org).**
  - Every script has a static package; Vai and Tifinagh ship only weight 400.
  - File names hold `noto-`, e.g. `noto-sans-vai-vai-400-normal.woff2`. Vite emits them as `assets/<name>-<hash>.woff2`, above its 4 KiB inline limit.
- **Script drift.** Without a `wiktionaryCodes` script, `phraseWords` takes the first term in any script. ks, pa, sd, shi and tig may derive words in a script outside the likely one. The font test flags this, and phase 3 then adds the face or pins the script.
- **Wiktionary rows.** English likely has none, since the source page is the English entry. Many regional languages will need written sets. A language whose five words no reliable source confirms stays without a set; its reason goes in the phase 3 commit body.
- **Duplicates.** For a player in German or English, those sets' words repeat the meanings under them. The owner accepted this.
- **Coverage is not glyph presence.** The font test proves `unicode-range` coverage only. The render check proves the glyphs.
- **Run state, 2026-11-29.**
  - Lane `vocab` (`../what-the-flag-wt/w14/vocab/repo`) writes sets for 31 official languages. Its `4cfc3c8` adds Baloo 2's Vietnamese subset.
  - Lane `endless` changes runs and the contract tests.
  - Both land before this plan starts.

## Phase 1: Self-hosted fonts for every script

**Depends on**: none

### Context

- `frontend/src/index.css`: `--font-sans` and the Baloo 2 faces.
- `frontend/vite.config.ts — serviceWorker()`: the precache list.
- `frontend/package.json`, `frontend/pnpm-lock.yaml`: the Fontsource packages.
- `NOTICE`: third-party notices.
- `docs/redesign/design-system.md`: the type section.

### What to build

- Install the static Noto packages with `pnpm add`.
- Add `frontend/src/fonts.css`, imported by `index.css`. It declares "WTF Scripts" with one `@font-face` per needed Fontsource subset, and imports the JP, SC and KR `700.css` files with `:lang()` rules.
- Add Baloo 2's Devanagari subset to `index.css`.
- Put "WTF Scripts" after Baloo 2 in `--font-sans`.
- `serviceWorker()` leaves out every asset whose name holds `noto-`.
- `NOTICE` gains a Fonts entry naming Baloo 2 and Noto under the OFL-1.1.
- The design system names the faces and the on-demand rule.
- Add `frontend/src/fonts.test.ts`. It reads `backend/internal/country/dataset/countries.json` and collects every phrase word and transliteration. It parses the `unicode-range` of every face in `index.css`, `fonts.css` and the imported CJK CSS. It asserts that every non-whitespace code point falls in a range.
- Add a render check page, `frontend/scripts/script-sample.html`. It uses the built CSS and shows one shipped word per script. A headless Chromium screenshot of it goes to the lead. This host has no system fonts, so a missing glyph shows as a box.

### Acceptance criteria

- [ ] Every non-whitespace code point of every shipped phrase word and transliteration falls in a declared `unicode-range`: `cd frontend && pnpm vitest run src/fonts.test.ts`.
- [ ] The precache holds no Noto file: `cd frontend && pnpm build && grep -c noto- dist/sw.js` prints 0.
- [ ] The build emits every subset, and the loop prints nothing: `for s in cyrillic greek arabic ethiopic canadian-aboriginal tibetan tifinagh bengali cherokee thaana hebrew armenian georgian khmer lao myanmar gurmukhi sinhala tamil telugu thai vai; do ls frontend/dist/assets | grep -q "^noto-.*$s" || echo $s; done`.
- [ ] The screenshot shows every sample word without a box. It runs under `flock /tmp/wtf-gate.lock` with `LD_LIBRARY_PATH=/tmp/wtf-ux/libs/usr/lib/x86_64-linux-gnu FONTCONFIG_FILE=/tmp/wtf-ux/fc/fonts.conf NODE_PATH=/tmp/wtf-ui-pw/node_modules`. It serves `frontend/dist` with the sample page and saves `/tmp/wtf-scripts.png` for the lead to read.
- [ ] The full gate passes: `make check`.

## Phase 2: Phrase-set rules for every catalogue language

**Depends on**: none

### Context

- `backend/internal/content/phrases.go — CheckPhraseSet(), PhraseSetsFor(), UILanguage()`.
- `backend/internal/content/phrases_test.go — TestCheckPhraseSet, TestPhraseSetsFor`.
- `backend/internal/content/guard_test.go — testCatalogue()`: needs a regional language, e.g. DE `["hsb"]` and its label.
- `backend/cmd/importdata/wiktionary.go — phraseLanguages(), checkWiktionaryCodes()` and `wiktionary_test.go`, which asserts the warning text.
- `backend/cmd/importdata/main.go`: the "ship no phrase set" warning.
- `backend/internal/country/schema.go`: the phrase-set comments that say "official language".
- `backend/internal/contract/quiz_integration_test.go — pinFactCard`.
- Docs:
  - `docs/game-rules.md`: the did-you-know paragraph.
  - `docs/prds/prd-did-you-know.md`: the phrase-set rules, the language count and the contract-test note.
  - `docs/prds/prd-generated-content.md`: the phrase-set count and rules.
  - `docs/UBIQUITOUS_LANGUAGE.md`: Phrase set.

### What to build

- `CheckPhraseSet` accepts a language that is official or regional in a pool country. A limited set needs its language official or regional in its country. Drop the UI-language rule and `UILanguage`.
- `PhraseSetsFor` returns the sets of the country's official and regional languages, sorted by id.
- `phraseLanguages` returns every official and regional language. Both warnings, their tests and the code comments say "language", not "official language".
- `make data` regenerates the derived file and `countries.json`. New derived sets stay unjudged. Already shipped sets now also attach to countries where their language is regional, e.g. ga for GB and ht for the US; DE and HU stay unchanged.
- `quiz_integration_test.go` retries `startRun` until `quiz.PickDidYouKnow` gives DE a fact card, as `TestDidYouKnowPhrases` does. Phase 3 can then ship German sets without random failures.
- The docs carry the new rules.

### Acceptance criteria

- [ ] Table rows pin the new eligibility: `cd backend && go test ./internal/content/ -run 'TestCheckPhraseSet|TestPhraseSetsFor'`.
  - A regional-only language is accepted.
  - `de` is accepted.
  - A language neither official nor regional anywhere is rejected.
  - A set limited to a country where its language is regional is accepted.
- [ ] Derived sets exist for Welsh and Basque (regional-only) and German, and the command prints True: `python3 -I -c "import json;ids={i['id'] for i in json.load(open('data/generated/phrase-sets.derived.json'))['items']};print({'phrases.cy','phrases.eu','phrases.de'}<=ids)"`.
- [ ] The importer tests pass with the new warnings: `cd backend && go test ./cmd/importdata/`.
- [ ] No doc keeps the official-only or UI-language rule, and the command prints nothing: `grep -rnE "other than German and English|get no phrase set|is a UI language|124 official languages|in an official language" docs --exclude-dir=plans`.
- [ ] The full gate passes: `make check` and `make be-integration`.

## Phase 3: Judge and fill every language

**Depends on**: 1, 2

### Context

- `data/phrase-sets.json`: judgements, `wiktionaryCodes` and written sets.
- `data/generated/phrase-sets.derived.json`: the derived sets awaiting judgement.
- `/home/nico/r/what-the-flag-wt/apply-judgements.py` and the review workflow script named in the Inventory.
- `frontend/src/fonts.css`: gains a face when a set brings a new script.
- `docs/decisions.md`: D16 and the new D23. Phases 1 and 2 leave this shared file alone.

### What to build

- Opus curators judge every unjudged derived set, five words each, against the cited table. Wrong or formal-only words are edited; unusable sets are rejected with a reason.
- For each language still without a shipped set, an agent adds a `wiktionaryCodes` entry where Wiktionary lists the language under another code or script. Otherwise it writes a `written` set from a cited reliable source: a Wiktionary entry, a university or institute phrasebook, or Omniglot.
- A language whose five words no source confirms stays without a set. The commit body lists it with its reason.
- When the font test flags a new script, add its face to `fonts.css` or pin the likely script in `wiktionaryCodes`.
- D16 names the Noto faces and the on-demand rule. D23 records the scope (the 240 catalogue languages) and the German and English inclusion.
- The run stays on the subscription: Claude Code agents only, never the paid API.

### Acceptance criteria

- [ ] `make data` and `make data-check` exit 0.
- [ ] The importer's "ship no phrase set" warning names only languages listed with a reason in the commit body: `make data 2>&1 | grep "phrase set"`.
- [ ] Every country without a phrase set is listed with its reason in the commit body; today 39 are empty: `python3 -I -c "import json;print(' '.join(c['code'] for c in json.load(open('backend/internal/country/dataset/countries.json'))['countries'] if not c['phraseSets']))"`.
- [ ] The font test passes with the new words: `cd frontend && pnpm vitest run src/fonts.test.ts`.
- [ ] D16 and D23 hold the font and scope rulings: `grep -nE "^- D23|Noto" docs/decisions.md`.
- [ ] The full gate passes: `make check` and `make be-integration`.
