# Design system

The look and the parts of the UI refinement. Values are exact; the [prototypes](prototypes/) carry them as inline styles.

## Theme

- The app follows `prefers-color-scheme`. It has a dark and a light theme and no switch.
- `color-scheme` is `dark light`. `theme-color` is the theme's `background`.
- Two screens look the same in both themes: the NOT question and the new-record result.
- Everything is flat: no shadow, no gradient, no glow. Corners are square or 4 px.
- Gold never sits on the light ground. In the light theme it sits on navy.

## Colour tokens

[assets/tokens.css](assets/tokens.css) holds these as custom properties. [screens/Palette.png](screens/Palette.png) shows them.

| Token | Dark | Light | Use |
| --- | --- | --- | --- |
| `background` | `#0E1020` | `#F3F4F2` | Page ground |
| `surface` | `#171A2E` | `#FFFFFF` | Cards, the name field, the sheet |
| `option` | `#1F2238` | `#FFFFFF` | Answer options |
| `rule` | `#1F2238` | `#D0D2D0` | Hairlines and 2 px rules |
| `foreground` | `#FFFFFF` | `#0E1020` | Text |
| `foreground-muted` | `#A6AAC0` | `#585C68` | Labels, captions, the record in play, prompt glyphs |
| `emphasis` | `#FFC93C` | `#0E1020` | Prompt word, rank link, emphasised fact, did-you-know heading |
| `action` | `#FFC93C` | `#0E1020` | Primary button, ask tile, top-three square |
| `action-ink` | `#0E1020` | `#FFC93C` | Text and glyph on `action` |
| `outline` | `#A6AAC0` | `#0E1020` | Secondary button and name field border, 2 px |
| `timer-track` | `#1F2238` | `#0E1020` | Timer bar track |
| `timer-fill` | `#FFC93C` | `#FFC93C` | Timer bar fill |
| `success` | `#34D399` | `#0B7A4B` | Correct option fill, check |
| `success-ink` | `#0E1020` | `#FFFFFF` | Text on `success` |
| `danger` | `#FF6B7A` | `#B3261E` | Wrong pick outline, text and cross; timeout tile |
| `danger-ink` | `#0E1020` | `#FFFFFF` | Glyph on the timeout tile |
| `flag-hairline` | white 35 % | `#0E1020` 30 % | 1 px outline of every flag |

The same in both themes:

| Token | Value | Use |
| --- | --- | --- |
| `accent` | `#FFC93C` | Gold |
| `accent-ink` | `#0E1020` | Text on gold |
| `not-background` | `#5B3FD6` | Ground of a NOT question |
| `not-option` | `#4530B0` | Options of a NOT question |
| `not-foreground` | `#FFFFFF` | Text, ask tile and pill of a NOT question |
| `not-muted` | `#E1DBFF` | Prompt glyph and record of a NOT question |
| `not-ink` | `#2E1F8A` | Timer track, tile glyph and pill text of a NOT question |
| `record-background` | `#FFC93C` | Ground of the new-record result |
| `record-ink` | `#0E1020` | Its text, rule, primary button and secondary outline |

- On the record result the cards keep the dark theme's `surface` and text. The primary button is `record-ink` with gold text.
- Dimmed options have 35 % opacity.

### Contrast

| Pair | Dark | Light |
| --- | --- | --- |
| `foreground` on `background` | 18.9:1 | 17.1:1 |
| `foreground` on `option` | 15.6:1 | 18.9:1 |
| `foreground-muted` on `background` | 8.2:1 | 6.1:1 |
| `foreground-muted` on `surface` | 7.5:1 | 6.7:1 |
| `action-ink` on `action` | 12.3:1 | 12.3:1 |
| `danger` text on `option` | 5.7:1 | 6.5:1 |
| `success-ink` on `success` | 9.8:1 | 5.4:1 |
| `danger-ink` on `danger` | 6.9:1 | 6.5:1 |
| `emphasis` on `background` | 12.3:1 | 17.1:1 |
| White on `not-background` | 6.7:1 | 6.7:1 |
| Gold on `not-background` | 4.4:1, large text only | the same |
| White on `not-option` | 9.1:1 | 9.1:1 |
| `not-muted` on `not-background` | 5.0:1 | 5.0:1 |

The NOT ground differs from the page ground by 2.8:1 in dark and 6.1:1 in light.

## Typography

- One family: Archivo variable, weights 400 to 900, widths 62 to 125.
- Self-hosted from `@fontsource-variable/archivo`: the `wdth` files of the `latin`, `latin-ext` and `vietnamese` subsets.
- A metric-matched local fallback keeps the swap from shifting layout, as `Baloo 2 Fallback` does today.
- Words in other scripts use "WTF Scripts": self-hosted Noto faces, loaded on demand and kept out of the offline precache.
- Numbers that change use tabular figures.

| Role | Size | Weight | Width |
| --- | --- | --- | --- |
| Result score | 168 px; 200 px on a record | 900 | 70 |
| Home headline | 60 px | 900 | 70 |
| Leaderboard and credits title | 48 px | 900 | 70 |
| Share page heading | 44 px | 900 | 70 |
| Prompt word | 64 px, minus 2 px per letter beyond 8, at least 40 px | 900 | 70 |
| Play score | 48 px | 900 | 75 |
| Ask | 32 px | 800 | 80 |
| Stat value | 32 px | 900 | 75 |
| Primary button | 28 px | 900 | 80 |
| Learning card answer rows | 26 px | 900; 600 for the pick | 80 |
| Phrase word | 24 px | 900 | 80 |
| Secondary button, option | 22 px | 800; 700 for an option | 80; 100 for an option |
| Record headline | 22 px | 800 | 100 |
| Body, facts | 17 to 18 px | 400 to 600 | 100 |
| Label, caption, source link | 14 to 16 px | 600 to 800 | 100 |

## Layout

- One column, at most 448 px wide, 20 px side padding.
- Play fills the viewport. The timer sits on the top edge, the ask and the options at the bottom.
- The prompt is centred in the space between.
- The options block is 280 px tall for text and for flags, so the ask sits at one height.
- Home, share page, leaderboard and credits have the site header, 56 px.
- A result scrolls. Its two actions stick to the bottom from 600 px of height, as today.
- At 640 px of height or less the home flag grid hides.

## Kind glyphs

A kind is what a prompt or an answer is. Eight glyphs cover all 29 question types.
[screens/Legend.png](screens/Legend.png) shows them; [assets/glyphs/](assets/glyphs/) holds the SVGs.

| Kind | Glyph file | Attribute id in a type id | Ask, German | Ask, English |
| --- | --- | --- | --- | --- |
| Flag | `flag.svg` | `flag` | Flagge? | Flag? |
| Country | `country.svg` | `name` | Land? | Country? |
| Capital | `capital.svg` | `capital` | Hauptstadt? | Capital? |
| Continent | `continent.svg` | `region` | Kontinent? | Continent? |
| Currency | `currency.svg` | `currency` | Währung? | Currency? |
| Language | `language.svg` | `language`, `regional_language` | Amtssprache? | Official language? |

No type asks for a regional language, so it has no ask. Its prompt glyph is named "Sprache", "Language".
| Calling code | `calling-code.svg` | `calling_code` | Vorwahl? | Calling code? |
| Neighbour | `neighbour.svg` | `neighbour` | Nachbar? | Neighbour? |

- A type id is `<prompt>_<answer>`, with `_not_` between them for a NOT question.
- The prompt glyph shows the prompt's kind above a word prompt. A flag prompt has none.
- The ask shows the answer's kind in its tile, then the ask word.
- The same glyphs head the facts of the learning card and the phrases of the did-you-know card.

## Components

| Component | Spec | States |
| --- | --- | --- |
| Timer bar | 10 px, full width, on the top edge, `timer-fill` on `timer-track` | Running; stopped on a reveal; empty on a timeout. Never changes colour |
| Play header | Score 48 px, then trophy and record 20 px in `foreground-muted` | No trophy on a first run. A beaten record turns the score `accent`; in light it sits on an `action` chip |
| Prompt | Flag 264 × 198 px with a hairline; or the prompt glyph 34 px over the prompt word | Enters with the 200 ms fade of today |
| Ask | 44 px tile on `action` with the glyph 28 px in `action-ink`, 12 px gap, ask word. It is the `h1` | NOT: white tile, `not-ink` glyph, pill before the word. Timeout and too fast: `danger` tile, status word |
| NOT pill | White on violet, `not-ink` text, 6 × 8 px padding, same size as the ask | KEIN, KEINE or NICHT; NOT in English |
| Answer option, text | 64 px, `option`, 4 px radius, 18 px side padding, 8 px gap | Arming 30 %; holding: `accent` fill at 32 % and a 3 px inset `accent` line; correct; pick; dimmed; sending |
| Answer option, flag | 2 × 2 grid, tiles 136 px, 8 px padding, flag fills the tile | As the text option; marks sit top right on a `foreground` disc |
| Stat pair | 2 px rule, then two cells: label 15 px, value 32 px with a 22 px glyph | The rank cell is a link with a chevron and a 44 px target |
| Learning card | `surface`, 4 px radius, 16 px padding: answer rows, target line, facts | See [Learning card](#learning-card) |
| Did-you-know card | `surface`, 12 px under the learning card | Fact or phrases, see [Did-you-know card](#did-you-know-card) |
| Primary button | 72 px, `action`, 4 px radius | Pressed: 90 % opacity. Guarded: ignores activation, looks the same |
| Secondary button | 56 px, 2 px `outline`, transparent | As primary |
| Name field | 56 px, `surface`, 2 px `outline`, label row with the public hint | Invalid: `danger` border and the error under it |
| Flag grid | 4 × 3 flat 4:3 flags without gaps; the last tile is `option` with a `?` in `accent` | Hidden on short screens |
| Leaderboard row | 46 px, hairline under it: rank 28 px wide, name, score 24 px | Ranks 1 to 3 on an `action` square. Own row: 2 px `emphasis` outline and the `(du)` suffix |
| Sheet | `surface`, 4 px top radius, over a dimmed page | Opens and closes as today |
| Banner | `surface`, 4 px radius, icon, text, optional action | Danger and warning tones by icon colour |

### Learning card

It teaches the missed question. It has up to three parts.

1. **Answer rows.** The correct option with a check in `success`, then the pick with a cross in `danger`.
   - An option shows as it did in play: a flag, or its text.
   - A country option shows flag and name. The target's flag is `fact.flag`; the pick's is the new `fact.chosenFlag`.
   - A value pick that one country holds names that country after it in small muted text.
   - A timeout and a too-fast answer show the correct option only.
2. **Target line.** Flag and name of the target, above the facts.
   It shows only when the correct option is not the target's own name or flag.
3. **Facts.** Two columns: capital, continent, official languages, currencies, calling code, neighbours.
   - After a regional-language question the facts are one emphasised row instead: the language glyph and `fact.spokenIn`.
   - Each fact has its kind glyph in `foreground-muted`; the glyph's accessible name is the label.
   - The neighbours span both columns. A fact without a value is left out.
   - One fact is emphasised in `emphasis` at weight 900: the answer's kind.
     When the answer is a country or a flag, it is the prompt's kind. A flag prompt emphasises none.

The card has no title and no sentence.

### Did-you-know card

[screens/Dyk.png](screens/Dyk.png) shows the hard cases with shipped content.

- **Fact:** the heading "Wusstest du?" at 15 px in `emphasis`, the sentence at 18 px, the source link.
- **Phrases:** the language glyph and the language label as heading, 22 px in `emphasis`. Then one row per word.
  - A row is at least 46 px tall with a hairline above it.
  - Left: the word at 24 px with the set's `lang` and `dir`, left-aligned in every script.
  - Under a non-Latin word: its transliteration at 14 px in `foreground-muted`, `aria-hidden`.
  - Right: the meaning at 16 px in `foreground-muted`.
  - A long word wraps inside its row. A set of four words shows four rows.
- **Source link:** "Quelle: {name}" at 14 px with the `external` glyph, a 44 px target, no underline.

## Interaction timings

Unchanged from the shipped app:

| Timing | Value |
| --- | --- |
| Hold to answer, touch and pen | 200 ms |
| Arming | 400 ms |
| Reveal after a correct answer | 650 ms |
| Reveal after a miss, a timeout or a too-fast answer | 1300 ms |
| Result guard | 1000 ms |
| Slow-network line | after 500 ms of loading |

The 1100 ms reveal of a record toast is gone with the toast.

## Motion

- A new question fades in over 200 ms.
- A correct answer pops the score once.
- The hold fill runs left to right on a text option and bottom up on a flag tile.
- Confetti plays once on the new-record result.
- No toast, no shake, no glow.
- Reduced motion removes the fade, the pop and the confetti. The hold fill stays, because it is feedback.

## Accessibility

- The ask is the page's `h1` on play. Its accessible name is the full question sentence of today's `questions` strings.
- Prompt glyphs and fact glyphs carry their label as accessible name. Decorative glyphs are `aria-hidden`.
- Outcomes never rest on colour alone: fill against outline, check against cross, a status word on a timeout.
- The persistent `role=status` region of play keeps announcing each outcome, a beaten record included.
- Every target is at least 44 px. The focus ring is a 3 px `accent` outline with a 2 px offset.
- The timer keeps `role=progressbar` with the seconds in `aria-valuetext`.
- A phrase word carries `lang` and `dir`; its transliteration is hidden from screen readers.
- Forced colours: options, the hold fill and the top-three squares keep a visible border.

## Iconography

- The eight kind glyphs, the podium and the too-fast chevrons are the SVGs of [assets/glyphs/](assets/glyphs/).
- Generic icons may come from the icon library the app uses: trophy, share, check, cross, chevron, external, clock.
- Glyphs sit on a 24 px grid with a 2 px stroke and square joins. Only the fills in the files are filled.
- No emoji and no flame, crown, lightbulb or medal.

## Flags

- Every flag is 4:3 with square corners and a 1 px `flag-hairline` outline.
- Sizes: prompt 264 × 198 px, learning card 64 × 48 px, target line 44 × 33 px. An option flag fills its tile.
