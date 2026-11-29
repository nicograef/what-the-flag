# Screens

- The numbered notes are the spec. Where an image differs from a note or from the PRD, the note and the PRD win.
- Names, scores, ranks and share ids are sample data. Flags are CSS stripes standing in for the flag-icons SVGs.
- Facts and phrase sets on the result screens are shipped content from `data/`.
- Each screen links its annotated image, its clean image and its prototype.

Flows:

- **First run:** 01 → 04 to 08 → 11, 12 or 13
- **Returning player:** 02 → 04 → …
- **Friend with a share link:** link → 03 → 04 → result
- **Sharing:** 11 or 13 → 14

## 01 · Home, first visit

![01 · Home, first visit](screens/annotated/Home-first.png)

Clean: [screens/Home-first.png](screens/Home-first.png) · Light: [screens/Light-home.png](screens/Light-home.png) · Prototype: [prototypes/Home-first.dc.html](prototypes/Home-first.dc.html)

Route `/`. `/api/me` has no `lastName`. One job: get a name and start. The flag grid is the only decoration.

1. Header: wordmark, leaderboard link, language switch. Every control is 44 px or more.
2. Flag grid: twelve flat 4:3 tiles without gaps, `aria-hidden`. The last tile is a question mark. At 640 px of height or less the grid hides.
3. The one headline, 60 px. It keeps today's string `headline`.
4. One rule sentence replaces the three rule lines.
5. Name field, 56 px, maxlength 20, autocomplete nickname. The hint that the name is public sits on the label row.
6. HoldButton as today: a touch holds 200 ms, a click, Enter or Space starts at once.
7. Footer on home and the share page only: the owner's site and the credits page.

## 02 · Home, returning

![02 · Home, returning](screens/annotated/Home-returning.png)

Clean: [screens/Home-returning.png](screens/Home-returning.png) · Light: [screens/Light-returning.png](screens/Light-returning.png) · Prototype: [prototypes/Home-returning.dc.html](prototypes/Home-returning.dc.html)

Route `/`. `/api/me` has a `lastName`. The same screen in its second state. Record and rank take the place of the rule sentence.

1. Stat pair. Record: `me.best` with the trophy. Rank: `me.worldRank` with the podium; the whole cell links to the leaderboard. A player without an ended run sees no pair.
2. The name field is always visible and holds `me.lastName`. No separate change-name control.
3. A plain button, one press. The install row keeps its place between this button and the footer.

## 03 · Share page

![03 · Share page](screens/annotated/Share.png)

Clean: [screens/Share.png](screens/Share.png) · Prototype: [prototypes/Share.dc.html](prototypes/Share.dc.html)

Route `/s/:shareId`. The share lookup found a visible, ended run. The home layout with a dare. An unknown link shows screen 01 or 02 unchanged.

1. Heading from `challengedBy`, 44 px, with the sharer's name in the emphasis colour.
2. Stat pair: the sharer's score, and `dareTarget(score)` as the visitor's target. It replaces the medallion and the dare sentence.
3. The rule sentence stays: many visitors land here first.
4. HoldButton with the label `accept`. The name field is pre-filled for a known player.

## 04 · Play, flag prompt

![04 · Play, flag prompt](screens/annotated/Main.png)

Clean: [screens/Main.png](screens/Main.png) · Light: [screens/Light-play.png](screens/Light-play.png) · Prototype: [prototypes/Main.dc.html](prototypes/Main.dc.html)

Route `/play/:runId`. An open question whose prompt is a flag. Five things: timer, score with record, prompt, ask, options. No site header.

1. Timer: a 10 px bar on the top edge, full width. One colour for the whole 15 s, no number. It keeps `aria-valuetext` with the seconds.
2. Score, 48 px. Beside it the trophy and the record from `/api/me`. A first run shows no trophy.
3. Flag prompt, 264 × 198 px, square corners, a hairline so black and white stripes keep their edge.
4. The ask: a 44 px tile with the glyph of the answer kind, and one word. It always sits directly above the options and is the page's `h1`.
5. Text options: 64 px rows, 8 px apart, flat, 4 px radius. Hold to answer and arming behave as today.

## 05 · Play, word prompt

![05 · Play, word prompt](screens/annotated/Play-capital.png)

Clean: [screens/Play-capital.png](screens/Play-capital.png) · Light: [screens/Light-capital.png](screens/Light-capital.png) · Prototype: [prototypes/Play-capital.dc.html](prototypes/Play-capital.dc.html)

Route `/play/:runId`. An open question whose prompt is a word. A word prompt names its kind with a small glyph, so two-step questions need no sentence.

1. Prompt glyph: the kind of the prompt, 34 px, muted. Here a capital. A flag prompt has none.
2. Prompt word, 64 px in the emphasis colour. It shrinks 2 px per letter beyond 8, down to 40 px, then wraps.
3. The ask names what to find. Capital plus currency glyph reads as: the currency of the country with this capital.

## 06 · Play, flag options

![06 · Play, flag options](screens/annotated/Play-flags.png)

Clean: [screens/Play-flags.png](screens/Play-flags.png) · Light: [screens/Light-flags.png](screens/Light-flags.png) · Prototype: [prototypes/Play-flags.dc.html](prototypes/Play-flags.dc.html)

Route `/play/:runId`. An open question whose options are flags. Flag options form a 2 × 2 grid as tall as four text rows, so the ask never moves.

1. The ask sits at the same height as on every other play screen.
2. Flag tile, 136 px tall, 8 px padding. The grid is 280 px tall, like four text options with their gaps.

## 07 · Play, NOT question

![07 · Play, NOT question](screens/annotated/Play-not.png)

Clean: [screens/Play-not.png](screens/Play-not.png) · Prototype: [prototypes/Play-not.dc.html](prototypes/Play-not.dc.html)

Route `/play/:runId`. A question type whose id contains `_not_`. The whole screen turns violet. It looks the same in the light and the dark theme.

1. NOT ground `#5B3FD6`. The prompt word stays gold, the prompt glyph and the record use the muted violet text.
2. The ask keeps its normal glyph on a white tile and gains a pill: KEIN, KEINE or NICHT. Four phrases cover the six NOT types, see copy.md.
3. Options on the NOT option colour `#4530B0`.
4. A beaten record: the score turns gold. No toast, no confetti during play.

## 08 · Play, miss revealed

![08 · Play, miss revealed](screens/annotated/Play-reveal.png)

Clean: [screens/Play-reveal.png](screens/Play-reveal.png) · Light: [screens/Light-reveal.png](screens/Light-reveal.png) · Prototype: [prototypes/Play-reveal.dc.html](prototypes/Play-reveal.dc.html)

Route `/play/:runId`. The reveal after a wrong pick, 1300 ms. Colour and a mark carry the outcome. No banner covers the prompt.

1. The pick: a 3 px danger outline, danger text and a cross. No strike-through.
2. The correct option: success fill with a check. After a correct answer only this shows, for 650 ms.
3. The other options dim to 35 %.
4. The timer stops and keeps its colour.

## 09 · Play, time ran out

![09 · Play, time ran out](screens/annotated/Play-timeout.png)

Clean: [screens/Play-timeout.png](screens/Play-timeout.png) · Prototype: [prototypes/Play-timeout.dc.html](prototypes/Play-timeout.dc.html)

Route `/play/:runId`. The reveal after the clock ran out. No pick exists, so the ask slot says what happened.

1. The ask slot swaps to a danger tile with a clock and the string `timedOut`. It stays for the length of the reveal.
2. Only the correct option is marked. The timer bar is empty.

## 10 · Play, answered too fast

![10 · Play, answered too fast](screens/annotated/Play-toofast.png)

Clean: [screens/Play-toofast.png](screens/Play-toofast.png) · Prototype: [prototypes/Play-toofast.dc.html](prototypes/Play-toofast.dc.html)

Route `/play/:runId`. The reveal after an answer within 300 ms. The same slot as the timeout, with its own glyph and word.

1. Danger tile with a double chevron and the new string `tooFastShort`. The pick is not marked, as it may be the correct option.

## 11 · Result, miss with a fact

![11 · Result, miss with a fact](screens/annotated/Result-miss.png)

Clean: [screens/Result-miss.png](screens/Result-miss.png) · Light: [screens/Light-result.png](screens/Light-result.png) · Prototype: [prototypes/Result-miss.dc.html](prototypes/Result-miss.dc.html)

Route `/play/:runId`. A run ended by a wrong pick or a timeout, without a new record. The score, two numbers, two cards, two actions. The page scrolls; the actions stick to the bottom.

1. Run score, 168 px, the page's `h1`. No headline: no Vorbei, no So knapp, no Zeit abgelaufen.
2. Stat pair under a rule: the record and the world rank. The rank cell links to the leaderboard. There is no gap bar.
3. Learning card, answer rows: the correct option with a check, the pick with a cross. A country option shows its flag.
4. Learning card, facts: capital, continent, official languages, currencies, calling code, neighbours. Glyphs replace the labels and carry them as accessible names. The neighbours span the full width.
5. Did-you-know card, fact kind: heading, the sentence, the source link with a 44 px target. Same card colour as the learning card.
6. Primary action. The result guard of 1000 ms stays.
7. Secondary action, outlined, with the string `shareRun`. It opens the share sheet.

## 12 · Result, miss with phrases

![12 · Result, miss with phrases](screens/annotated/Result-phrases.png)

Clean: [screens/Result-phrases.png](screens/Result-phrases.png) · Light: [screens/Light-phrases.png](screens/Light-phrases.png) · Prototype: [prototypes/Result-phrases.dc.html](prototypes/Result-phrases.dc.html)

Route `/play/:runId`. As screen 11, when the did-you-know card is a phrase set. The phrase set is a vocabulary list. The language name is its heading.

1. Heading: the language glyph and the language label. It replaces the title sentence and the language line.
2. One row per word. Left: the word at 24 px with the set's `lang` and `dir`. Right: the meaning. A transliteration sits under a non-Latin word.
3. The source link, as on the fact kind.

## 13 · Result, new record

![13 · Result, new record](screens/annotated/Result-record.png)

Clean: [screens/Result-record.png](screens/Result-record.png) · Prototype: [prototypes/Result-record.dc.html](prototypes/Result-record.dc.html)

Route `/play/:runId`. `best.isNew` is true, on a first run too. The screen turns gold, in both themes. This mock also shows the learning card for a value answer.

1. The only result headline, 22 px, above the score at 200 px. Confetti plays once.
2. Stat pair: the previous record and the new world rank. A first record shows the rank alone.
3. Answer rows for a value answer: the option texts, without flags. A pick that one country holds names that country in small text.
4. Target line: flag and name. It shows only when the correct option is not the target itself.
5. The fact that links prompt and answer is emphasised, here the currency.
6. Sharing is the primary action on a record; Nochmal is secondary.

## 14 · Share sheet

![14 · Share sheet](screens/annotated/Share-sheet.png)

Clean: [screens/Share-sheet.png](screens/Share-sheet.png) · Prototype: [prototypes/Share-sheet.dc.html](prototypes/Share-sheet.dc.html)

Route `/play/:runId`. A share action on a result was pressed. A bottom sheet over the dimmed result. The message is plain text.

1. Sheet title and a close button. The explaining sentence under the title is gone.
2. The message and its link as plain text on the ground colour. No chat bubble, no preview image.
3. Native share, when the browser has it. Without it, copy becomes the primary action.
4. Copy. It confirms with `copied` in the success colour.
5. Story row: the painted story image, its share button, and saving as a text link.

## 15 · Leaderboard

![15 · Leaderboard](screens/annotated/Leaderboard.png)

Clean: [screens/Leaderboard.png](screens/Leaderboard.png) · Light: [screens/Light-leaderboard.png](screens/Light-leaderboard.png) · Prototype: [prototypes/Leaderboard.dc.html](prototypes/Leaderboard.dc.html)

Route `/leaderboard`. Always. Your own numbers first, then the list, then one action.

1. Stat pair from `/api/me`: `worldBest` and `worldRank`. It replaces the pinned row. A player without an ended run sees no pair.
2. Rows of one height: rank, name, score. Ranks 1 to 3 sit on a gold square. No podium, no subtitle.
3. Equal scores share a rank. The own row inside the top 100 gets a 2 px emphasis outline (not drawn).
4. One sticky action that starts a run with the last name. Without a known name it links to home.

## 16 · Daten & Lizenzen

![16 · Daten & Lizenzen](screens/annotated/Credits.png)

Clean: [screens/Credits.png](screens/Credits.png) · Prototype: [prototypes/Credits.dc.html](prototypes/Credits.dc.html)

Route `/credits`. Always. A new route. The data credits move from the footer line to their own page.

1. One row per source of NOTICE: name, what it provides, licence. Each name links to the source.
2. The licence of the game data and of the code, and a link to NOTICE on GitHub.
3. Placeholder. The owner supplies the imprint and privacy text before the public launch.

## Light theme

The light screens follow [design-system.md](design-system.md#colour-tokens) and carry no notes of their own.

| Screen | Image | Prototype |
| --- | --- | --- |
| Home, first visit | [screens/Light-home.png](screens/Light-home.png) | [prototypes/Light-home.dc.html](prototypes/Light-home.dc.html) |
| Home, returning | [screens/Light-returning.png](screens/Light-returning.png) | [prototypes/Light-returning.dc.html](prototypes/Light-returning.dc.html) |
| Play, flag prompt | [screens/Light-play.png](screens/Light-play.png) | [prototypes/Light-play.dc.html](prototypes/Light-play.dc.html) |
| Play, word prompt | [screens/Light-capital.png](screens/Light-capital.png) | [prototypes/Light-capital.dc.html](prototypes/Light-capital.dc.html) |
| Play, flag options | [screens/Light-flags.png](screens/Light-flags.png) | [prototypes/Light-flags.dc.html](prototypes/Light-flags.dc.html) |
| Play, miss revealed | [screens/Light-reveal.png](screens/Light-reveal.png) | [prototypes/Light-reveal.dc.html](prototypes/Light-reveal.dc.html) |
| Result, miss with a fact | [screens/Light-result.png](screens/Light-result.png) | [prototypes/Light-result.dc.html](prototypes/Light-result.dc.html) |
| Result, miss with phrases | [screens/Light-phrases.png](screens/Light-phrases.png) | [prototypes/Light-phrases.dc.html](prototypes/Light-phrases.dc.html) |
| Leaderboard | [screens/Light-leaderboard.png](screens/Light-leaderboard.png) | [prototypes/Light-leaderboard.dc.html](prototypes/Light-leaderboard.dc.html) |

## Reference sheets

| Sheet | Image | Prototype |
| --- | --- | --- |
| Mode language | [screens/Legend.png](screens/Legend.png) | [prototypes/Legend.dc.html](prototypes/Legend.dc.html) |
| Palette | [screens/Palette.png](screens/Palette.png) | [prototypes/Palette.dc.html](prototypes/Palette.dc.html) |
| Did-you-know card | [screens/Dyk.png](screens/Dyk.png) | [prototypes/Dyk.dc.html](prototypes/Dyk.dc.html) |
