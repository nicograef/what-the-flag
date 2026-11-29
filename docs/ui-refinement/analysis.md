# Analysis

Why the UI refinement looks as it does: the review of the shipped UI, the options weighed and every decision.
The spec is [design-system.md](design-system.md), [screens.md](screens.md) and the [PRD](../prds/prd-ui-refinement.md).

## 1. Brief

The owner asked five things of the shipped UI:

- review it through several personas;
- make it look less like a generated template;
- reduce the visuals and components on each screen;
- remove text;
- let a player recognise the question mode at a glance, without reading.

## 2. Review of the shipped UI

### What a play screen holds

| Shipped | Refined |
| --- | --- |
| Streak pill with a flame | Score |
| Record-gap line | Record beside the score |
| Timer bar and seconds | Timer bar |
| A question sentence of up to eleven words | The ask: one glyph, one word |
| NOT pill on the prompt | Violet screen and a pill in the ask |
| Prompt | Prompt |
| Four options | Four options |
| Hint line | None; a slow-network line appears only when needed |

The shipped screen asks the player to read a sentence under a 15 second clock.
The sentence differs for each of the 29 question types, and its last words carry the mode.

### Personas

| Persona | Problem | Change |
| --- | --- | --- |
| First-time visitor | Headline, three rule lines, a label, a hint and a hold hint before the first tap | One headline, one rule sentence, one field, one button |
| Speed player | Must read to tell "capital of this flag" from "currency of this flag" | A fixed ask slot directly above the thumbs |
| Record chaser | The record is split over a pill, a gap line and a progress card | The record beside the score, everywhere |
| Learner after a miss | Title, two chips, a sentence and six labelled rows | Two answer rows and glyph-led facts |
| Low vision, colour-blind | Correct and wrong differ mainly by hue | Fill against outline, check against cross |

### What read as a template

- A navy ground with gold, a rounded display face and chunky buttons with a 3D edge.
- Pills everywhere, with a flame, a crown, a lightbulb and medal discs.
- Confetti, a radial glow and a tilted flag collage with drop shadows.
- A podium for three players.

None of these is tied to flags. Flags are flat colour fields with hard edges; the refined look takes that.

## 3. The mode language

- A question type pairs a prompt kind with an answer kind. There are eight kinds.
- The prompt mostly shows its own kind: a flag is a flag, "+49" is a calling code.
- The answer kind is what a player must learn fast, so it gets the ask slot.
- Country names, capitals and neighbours look alike as words. The glyph tells them apart.
- A two-step question needs no sentence: a capital glyph over "Canberra" and the ask "Währung?" say it.

A NOT question is the one exception that changes how to answer. It gets the strongest signal: the whole ground.

| Option for the NOT signal | Verdict |
| --- | --- |
| A pill on the prompt, as shipped | Read last, easy to miss |
| A slashed glyph | Rejected by the owner: the slash hides the glyph |
| A dark screen in a light app | Impossible once both themes exist |
| A tinted ground per theme | Too weak: 1.3:1 against the page ground |
| One saturated violet in both themes | Chosen: 2.8:1 in dark, 6.1:1 in light, plus the pill |

## 4. Look

### Five mixes

Two drafts stood against each other: a light, flat "flag chart", and the shipped navy with its game elements.
Five mixes varied ground, typeface, button style and header. The owner picked A.

| Mix | Ground | Typeface | Buttons | Header |
| --- | --- | --- | --- | --- |
| **A** | navy | condensed Archivo | flat | timer on the edge, score and record |
| B | light | Baloo 2 | chunky | pips and flame |
| C | navy | condensed Archivo | chunky | pips and flame |
| D | light | condensed Archivo | chunky | timer on the edge, score and record |
| E | navy | Baloo 2 | flat | timer on the edge, score and record |

Archivo's width axis keeps long German words large. Baloo 2 needed a shrink rule from 46 px down to 28 px.

### Themes

The owner then asked for a light and a dark theme by device setting, and for other palettes to compare.
Three constraints narrow the choice:

- Flags carry red, blue, green, yellow, black and white. The ground must stay quiet.
- Green and red mean correct and wrong.
- The accent and the NOT colour must differ from both, and from each other.

| Theme | Idea | Strength | Weakness |
| --- | --- | --- | --- |
| Navy & Gold, shipped | Today's brand | Familiar, strong in dark | Gold on light grey has no edge, 1.3:1 |
| Atlas | Sea chart, buoy orange | Closest to the subject | Orange sits near the red of a wrong answer |
| Signal | Black, white, cobalt, yellow | Accent strong in both themes | Coolest, furthest from the brand |
| Chalkboard | Board green, chalk yellow | Most character | Green ground fights green flags and "correct" |

The owner kept Navy & Gold and moved it towards Signal. Three lessons of Signal went in:

- untinted grounds, so flags show their own colours;
- an accent that only sits where it has contrast: gold on navy in the light theme;
- one state colour for both themes, for NOT and for the record.

## 5. Review of the first drafts

Each finding below changed the design.

| Lens | Finding | Outcome |
| --- | --- | --- |
| Visual design | Grey, black and orange with a grotesque is its own template | The brand colours came back |
| Game design | No reward feedback was left | A gold score on a beaten record, a gold record screen, confetti once |
| Interaction | "17 / 23" reads as 17 of 23 questions | A trophy marks the record |
| Accessibility | A light-to-dark flip for NOT is a harsh jump | One violet, backed by glyph and pill |
| Colour semantics | Orange meant "time runs out" and "record" | The timer keeps one colour |
| Copy | "Nicht hier?" pointed at nothing | The ask names the prompt: "KEIN Euro-Land?" |
| Rendering | The ask sat 24 px higher on flag options | Flag tiles are as tall as four text rows |
| Rendering | Gold tiles vanished on the light ground | Navy tiles with gold glyphs |
| Data model | The learning card assumed the answer is the country | Target line and emphasised fact for value answers |

## 6. Decisions

Decisions by the owner:

| Topic | Decision |
| --- | --- |
| Mode | A glyph and one word; the word stays |
| Level | No level and no rank names anywhere in the UI |
| Look | Mix A; Navy & Gold, refined; light and dark by device, no switch |
| NOT ask | The normal glyph and a pill, no slash; "KEIN Euro-Land?" and "NICHT in Afrika?" |
| Timer | No seconds number, one colour; a gold bar on a navy track in light too |
| Marks | No strike-through on a wrong answer or a beaten record |
| Links | No underline |
| Hold | No hold hint; the fill teaches it |
| Home | Headline and rule sentence stay as drawn; the name field is always visible |
| Footer | The owner's name linking to nicograef.de, and a credits page |
| Result | One learning card design; no gap signal; no headline except the new record |
| Phrases | The language name is the heading |
| Completed run | No screen; runs are endless |

Decisions by the designer, open to challenge:

| Topic | Decision | Why |
| --- | --- | --- |
| Stat pair | Record and rank under a rule, on home, share page, result and leaderboard | One pattern for three numbers |
| Result actions | Two stacked, labelled buttons | The share dare needs its words |
| Learning card | Answer rows, target line, facts with one emphasised | Works for all 29 types without a sentence |
| Pick's flag | The API sends the picked country's flag | Two flags side by side are the lesson |
| Timeout, too fast | The ask slot turns red and names it | No pick is marked, and no result headline says it |
| Record in play | The score turns gold; no toast, no confetti | Nothing covers the prompt |
| Did-you-know card | The learning card's colours; phrases as rows | No extra colour; long words and other scripts fit |
| Share page | The home layout with a stat pair | One layout to learn |
| Share sheet | The message as plain text | No imitation of a chat app |
| Leaderboard | Own numbers first; equal rows; gold squares for three | No podium, no pinned row |
| Text on gold | The navy text colour | One ink less |

## 7. Risks

| Risk | Mitigation |
| --- | --- |
| A player misreads a glyph and loses the run | The word stays beside every glyph; the full sentence stays for screen readers |
| Without a hold hint a first run ends on the timer | The fill starts on touch down; watch the share of first runs with score 0 after release |
| A timed-out player does not see why the run ended | The red ask slot shows for 1300 ms; add a result headline if players report confusion |
| The violet NOT screen feels too loud | One token, `not-background`, tunes it |
| Navy buttons in light and gold in dark read as two apps | Both follow one rule: gold never sits on a light ground |
| Archivo has no glyphs for other scripts | Phrase words use the self-hosted Noto faces of the "WTF Scripts" family |
| The credits page weakens the ODbL attribution | The owner confirms it before release; the footer link is on every home and share page |
