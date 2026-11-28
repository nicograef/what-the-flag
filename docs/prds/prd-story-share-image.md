# PRD: Story share image

> Follow-up of the redesign; see [prd-redesign.md](prd-redesign.md). Screen: share sheet (08) in [docs/redesign/screens.md](../redesign/screens.md).
> Builds on D12, D15 and D16.

## Problem Statement

Players share a run as a text with emoji squares and a link. That works in a chat.
Instagram and WhatsApp stories take images, not text. A screenshot of the result is the only way there.
A screenshot carries the navbar, the buttons and the learning card, which names the missed country.
It has no link, so a viewer cannot find the game, let alone the same quiz.
So the biggest audience a player has sees no link to the game.

## Solution

The share sheet offers a story image of the run.
It is a tall image in the game's look: the score, the level with its rank name, the run strip and the challenge link.
The player can always save the image.
On a phone, one more button hands the image to the system share sheet, which offers Instagram and WhatsApp.
The sheet shows a small copy of the image, so the player sees it before sharing.
The image names no player, question, option or country.

## User Stories

- As a player, I want to post my run to my Instagram or WhatsApp story, so that everyone who follows me sees it.
- As a player, I want the image to look like the game, so that my story looks good without editing.
- As a player, I want to see the image before I share it, so that I know what I post.
- As a player, I want to save the image, so that I can post it from another app.
- As a player, I want the image in my UI language, so that it reads naturally to my followers.
- As a story viewer, I want to see the link and the score to beat, so that I can try the same quiz.
- As a story viewer, I want the image to spoil no question, so that the challenge stays fair.
- As a player, I want my name kept off the image, so that it never spreads beyond my own post.
- As the owner, I want story images to cost the server nothing, so that a viral story does not load it.

## Implementation Decisions

### Approach

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| The browser draws the image on a canvas from the result it already holds | Medium | Canvas fonts and the share gesture differ per browser | High: one module and one sheet row | **Yes** |
| A backend story route reuses the challenge preview's Go renderer | High | A second Go layout at 1080×1920; de and en copy in a backend that serves only de; waits for the preview renderer; server CPU per share | Medium | No |
| Share the challenge preview's 1200×630 image as the file | Low | Landscape in a 9:16 story; names the creator | High | No |

The canvas wins on effort and reversibility, and only it fits a story:

- It needs no request, so it works on a flaky network and costs the server nothing.
- The browser shapes text, so both locales and every rank name render without a font conversion.
- The page has already loaded Baloo 2 for the result screen (D16), so the canvas draws with it.
- It does not depend on the challenge preview's renderer landing first.

The two renderers share the look, not code: the wordmark, the score medallion and the colour tokens.

### Content

| Element | Source | Shown |
| --- | --- | --- |
| Wordmark | The navbar's flag mark and `brand` | Always |
| Score | `result.score` | Always, inside the medallion |
| Level and rank name | `result.level` and the play messages' `ranks` | Always, as `level(n, rank)`: "Level 7 · Weltenbummler:in" |
| Run strip | The run's cells, folded as in the share text | After a `wrong` or `timeout` end |
| Completed squares | `score` gold squares, 197 for a completed run | After a `completed` end |
| Challenge line | `challengeLine` | Always |
| Challenge link | The page's host and `/q/<quizId>`, without the scheme | Always |

- The image holds only facts a finished run never changes. So it omits the world rank, the quiz rank and the personal best.
- It never names a player. The story already shows who posted it, and an image escapes the owner's hide.
- So a `tellCreator` share draws the player's own run, not the creator's name.
- It never shows the learning card. The share text follows the same rule: no question, option or country.
- The quiz id is public, as in the share text. The run id never appears.
- Every row with a share action offers the image. A score of 0 has no share action, so no image.

### Layout

No A+ screen exists for the story image.
The layout scales screen 09 and the challenge page's Medallion to 9:16.
The owner approves the look on the device check.

- A 1080×1920 PNG on `background`. Content stays between y 250 and y 1670, a band of 1420 px.
  Instagram and WhatsApp cover the top and bottom with their own controls.
- A text box is its font size × 1.2 high.
- Top to bottom, centred on both axes of the band, 60 px side margins, 40 px between elements:
  - the wordmark: the 64 px mark in `foreground-muted` and `accent`, then "What The Flag" at 64 px, weight 800, `foreground-muted`;
  - the medallion, the in-app Medallion scaled by 480/148:
    - an `accent` disc of 480 px, a 32 px `surface` ring and a 6 px `border` ring outside it, 556 px in all;
    - the score at 233 px, line height 0.85, weight 800, tabular digits, `accent-ink`;
    - `inARow` below it at 48 px, weight 700, `accent-ink`;
  - the level line at 64 px, weight 800, `foreground`;
  - after a `wrong` or `timeout` end, the run strip:
    - 40 px squares, 10 px apart in a block, 28 px between blocks, two blocks per row;
    - correct squares are `success`; a miss is `danger` with a cross, a timeout `danger` with a clock, both in `danger-ink`;
    - more than 10 answers put a fold line above the row: a 40 px `success` square, then "×k" at 48 px, `foreground-soft`;
  - after a `completed` end, `score` `accent` squares instead: 28 px, 8 px apart, 20 per row;
  - the challenge line at 56 px, weight 700, `foreground-soft`;
  - the link at 32 px, weight 700, `accent`, on one line.
- The level line shrinks to fit 960 px, down to 28 px.
- The link shrinks to fit 960 px, down to 24 px. Still too wide, it breaks after `/q/` into two centred lines.
- The link has 55 characters in production. At about 0.55 em per glyph it fits at about 31 px. This is an estimate, not a measurement.
- A completed run sets the vertical budget: 77 + 556 + 77 + 352 + 67 + 58 (two link lines at 24 px) + 5 × 40 = 1387 px ≤ 1420 px.
- Colours come from the CSS variables on the root element, so the tokens of D15 stay the one source.
- The mark is drawn from the navbar's two SVG paths.
- The font is the app's `Baloo 2 Variable` family. Painting waits until the weights 700 and 800 have loaded.
- Every glyph on the image lies in Baloo's latin and latin-ext subsets. The fold line draws its square, not a "■" character.

| Link on the image | Effort | Risk | Pick |
| --- | --- | --- | --- |
| The full challenge link as text | Low | Small type; nobody types a UUID | **Yes** |
| A QR code of the link | Medium, a new dependency | A viewer cannot scan a story on the same phone | No |
| The domain only | Low | Loses the same-quiz challenge | No |

The full link wins because a viewer can copy it from a screenshot with Live Text or Lens.
With it, "Same questions" on the image stays true. The domain still reads at a glance.

### Module

- The play feature gains a story image module with two parts:
  - a pure layout: run data in, positions and sizes of every element out;
  - a painter: the layout and the localised strings in, a canvas and a PNG `File` out.
- The text's shrink-to-fit and the link's line break happen in the painter, which measures with the canvas.
- The file name is `what-the-flag-<score>.png`.
- The painter checks the browser's font loading API first, then the 2D context, then the blob.
  Any of them missing: no story row, no error.
- No new dependency.

### Share sheet

- The sheet gains a story row below its text actions: the image scaled to 72×128 px beside the story actions.
- The row appears once the file exists. Until then the sheet shows no row.
- The painter's canvas element itself is the thumbnail. No `blob:` or `data:` URL reaches an `img`.
- The sheet paints when it opens, before any tap.
  An await between tap and the share call can lose the user activation Safari requires. This is an inference.
- The story actions:
  - `storySave` always shows. It is a download link to the image's object URL, revoked when the sheet closes.
  - `storyShare` joins it where the browser reports it can share the file. It hands the file to the system share sheet.
- The share sends the file alone, without text or URL.
  Some targets drop the image when text comes along; the link is on the image. This is an inference.
- A cancelled system sheet changes nothing, as the text share does today.
- The row sits below the text actions, so the chat preview stays next to its own buttons, as on screen 08.

| Story row position | Risk | Pick |
| --- | --- | --- |
| Below the text actions, thumbnail 72×128 | May push the story actions below the fold on a small phone | **Yes** |
| Above the chat preview | Splits the chat preview from its buttons and reorders screen 08 | No |

### CSP

- D12 stays unchanged:
  - canvas drawing needs no directive;
  - the font is same-origin;
  - the thumbnail is a canvas, not an image URL;
  - no CSP directive governs a download link's target.

### Copy

| Key | de | en |
| --- | --- | --- |
| storyShare | Als Story teilen | Share to your story |
| storySave | Story-Bild speichern | Save story image |
| challengeLine | Gleiche Fragen. Schaffst du mehr? | Same questions. Can you beat it? |
| storyAlt | Story-Bild: {n} in Folge, Level {level} | Story image: {n} in a row, level {level} |

- These keys go into the play feature's `messages.ts`.
- `shareText` builds its third line from `challengeLine`, so the text and the image keep one copy.
- The medallion reads `inARow` from the challenge feature's messages, as the result already reads the leaderboard's.
- The image uses the UI locale at the moment the sheet opens.
- `storyAlt` is the thumbnail's accessible name.

## Testing Decisions

- A pure test of the layout, beside the share text test. Every box stays inside 1080×1920 and between y 250 and 1670:
  - a score of 7 ending `wrong`: 8 squares in one row of two blocks, no fold line;
  - a score of 22 ending `wrong`: a fold line with ×15, then one row of two blocks;
  - a completed run of 197: 10 rows of 20 squares, the last with 17;
  - a completed run with the link on two lines still fits the band.
- Copy: none, covered by the message typing that requires both locales. The share text test pins `challengeLine` inside `shareText`.
- Painter and share branch: none in CI.
  jsdom has no font loading API, so the painter stops before the canvas. The existing sheet tests pass unchanged and log nothing.
- Before release, a device check like prd-redesign's matrix:
  - iOS Safari and Android Chrome: the image reaches an Instagram story and a WhatsApp status;
  - desktop Firefox, Chrome and Safari: the save link downloads the PNG;
  - at 390×844, the story actions show without scrolling;
  - Baloo 2 renders; "Level 7 · Weltenbummler:in" and the link fit; a score of 197 fits the medallion;
  - the owner approves the look.

## Out of Scope

- A server-rendered story image and a story route.
- Player names, creator names, ranks and personal bests on the image.
- Record, challenge-won or completed variants of the head; one layout serves every run.
- A date line for a daily run.
- Feed formats other than 9:16, video and animated images.
- Automating Instagram's link sticker. The player can add it by hand.

## Further Notes

- Documents this PRD changes when it lands:

| Document | Change |
| --- | --- |
| `docs/redesign/README.md` | Follow-up PRDs drop this PRD |
| `docs/redesign/screens.md` | Screen 08 lists the story row |
| `docs/redesign/copy.md` | The four keys move from Follow-ups to Share; `shareText` names `challengeLine` as its third line |
| `docs/UBIQUITOUS_LANGUAGE.md` | Story image moves from the follow-up table into the main table; Run strip names the story image beside the result and the share text |
| `docs/prds/prd-redesign.md` | Sharing names the story row beside the two actions; Out of Scope drops the story image |
| `docs/prds/prd-rebuild.md` | Sharing names the story image |

- Browser support for file shares is uneven; the save link covers every browser.
- A new question type or level changes nothing here: the image draws only score, level and strip.
