# PRD: Story share image

> Follow-up of the redesign; see [prd-redesign.md](prd-redesign.md). Screen: share sheet (08) in [docs/redesign/screens.md](../redesign/screens.md).
> Builds on D12, D15 and D16, and on the share link of [prd-simple-sharing.md](prd-simple-sharing.md).

## Problem Statement

Players share a run as a text with their name, score and a link. That works in a chat.
Instagram and WhatsApp stories take images, not text. A screenshot of the result is the only way there.
A screenshot carries the navbar, the buttons and the learning card, which names the missed country.
It has no link, so a viewer cannot find the game.
So the biggest audience a player has sees no link to the game.

## Solution

The share sheet offers a story image of the run.
It is a tall image in the game's look, with the share page's content: who dares, the score, the target and the share link.
The player can always save the image.
On a phone, one more button hands the image to the system share sheet, which offers Instagram and WhatsApp.
The sheet shows a small copy of the image, so the player sees it before sharing.
The image names no question, option or country.

## User Stories

- As a player, I want to post my score to my Instagram or WhatsApp story, so that everyone who follows me sees it.
- As a player, I want the image to look like the game, so that my story looks good without editing.
- As a player, I want to see the image before I share it, so that I know what I post.
- As a player, I want to save the image, so that I can post it from another app.
- As a player, I want the image in my UI language, so that it reads naturally to my followers.
- As a story viewer, I want to see who dares me, the score and the link, so that I can start my own game.
- As a story viewer, I want the image to spoil no question, so that the dare stays fair.
- As the owner, I want story images to cost the server nothing, so that a viral story does not load it.

## Implementation Decisions

### Approach

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| The browser draws the image on a canvas from the result it already holds | Medium | Canvas fonts and the share gesture differ per browser | High: one module and one sheet row | **Yes** |
| A backend story route draws it in Go | High | A 1080×1920 layout without a shaping engine; vendored fonts; de and en copy in a backend that serves only de; server CPU per share | Medium | No |
| Share the static `og.png` as the file | Low | Landscape in a 9:16 story; no name or score | High | No |

The canvas wins on effort and reversibility, and only it fits a story:

- It needs no request, so it works on a flaky network and costs the server nothing.
- The browser shapes text, so both locales and names in every script render without a font conversion.
- The page has already loaded Baloo 2 for the result screen (D16), so the canvas draws with it.

### Content

[prd-simple-sharing.md](prd-simple-sharing.md) limits a share to the sharer's name, the score and a daring line.
The image follows that ruling and mirrors the share page.

| Element | Source | Shown |
| --- | --- | --- |
| Wordmark | The navbar's flag mark and `brand` | Always |
| Dare | `challengedBy` with the run's `name` in `accent` | Always |
| Score | `result.score` with `inARow` | Always, inside the medallion |
| Target | `target` with n = min(score + 1, 197) | Always |
| Share link | The page's host and `/s/<shareId>`, without the scheme | Always |

- No run scores more than the 197 pool countries, so a completed run dares 197, not 198.
- The image holds only facts a finished run never changes. So it omits the level, the world rank and the personal best.
- It never shows the learning card. The share text follows the same rule: no question, option or country.
- The share id is public, as in the share text. The run id never appears.
- Every row with a share action offers the image. A score of 0 has no share action, so no image.

Whether the image names the player:

| Approach | Risk | Pick |
| --- | --- | --- |
| The name, as the share text and the share page show it | A posted image escapes the owner's hide, as a sent share text does | **Yes**: the ruling defines a share as name and score |
| No name, only score and daring line | The image differs from every other share | No |

### Layout

No A+ screen exists for the story image.
The layout scales the share page's head and medallion to 9:16.
The owner approves the look on the device check.

- A 1080×1920 PNG on `background`. Content stays between y 250 and y 1670, a band of 1420 px.
  Instagram and WhatsApp cover the top and bottom with their own controls.
- A text box is its font size × 1.2 high.
- Top to bottom, centred on both axes of the band, 60 px side margins, 40 px between elements:
  - the wordmark: the 64 px mark in `foreground-muted` and `accent`, then "What The Flag" at 64 px, weight 800, `foreground-muted`;
  - the dare at 64 px, weight 800, `foreground`, the name in `accent`;
  - the medallion, the in-app medallion scaled by 480/148:
    - an `accent` disc of 480 px, a 32 px `surface` ring and a 6 px `border` ring outside it, 556 px in all;
    - the score at 233 px, line height 0.85, weight 800, tabular digits, `accent-ink`;
    - `inARow` below it at 48 px, weight 700, `accent-ink`;
  - the target at 56 px, weight 700, `foreground-soft`;
  - the link at 32 px, weight 700, `accent`, on one line.
- The dare and the target each wrap at spaces into at most two lines. The dare then shrinks to fit 960 px, down to 40 px.
- A 20-rune name, the maximum, fits 960 px at 40 px without a space (estimate).
- The link shrinks to fit 960 px, down to 24 px. Still too wide, it breaks after `/s/` into two centred lines.
- The link has 55 characters in production. At about 0.55 em per glyph it fits at about 31 px. This is an estimate, not a measurement.
- The longest content sets the vertical budget: 77 + 154 (two dare lines) + 556 + 134 (two target lines) + 58 (two link lines at 24 px) + 4 × 40 = 1139 px ≤ 1420 px.
- Colours come from the CSS variables on the root element, so the tokens of D15 stay the one source.
- The mark is drawn from the navbar's two SVG paths.
- The font is the app's `Baloo 2 Variable` family. Painting waits until the weights 700 and 800 have loaded.
- A name rune outside Baloo's subsets falls back to a system font, as it does on the page.

| Link on the image | Effort | Risk | Pick |
| --- | --- | --- | --- |
| The full share link as text | Low | Small type; nobody types a UUID | **Yes** |
| A QR code of the link | Medium, a new dependency | A viewer cannot scan a story on the same phone | No |
| The domain only | Low | The share page with the name and score is lost | No |

The full link wins because a viewer can copy it from a screenshot with Live Text or Lens. The domain still reads at a glance.

### Module

- The play feature gains a story image module with two parts:
  - a pure layout: run data in, positions and sizes of every element out;
  - a painter: the layout and the localised strings in, a canvas and a PNG `File` out.
- The text's shrink-to-fit and the line breaks happen in the painter, which measures with the canvas.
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
| storyAlt | Story-Bild: {name} mit {n} in Folge | Story image: {name} with {n} in a row |

- These keys go into the play feature's `messages.ts`.
- The image reuses the share page's `challengedBy`, `inARow` and `target`. So the page and the image keep one copy.
- The image uses the UI locale at the moment the sheet opens.
- `storyAlt` is the thumbnail's accessible name.

## Testing Decisions

- A pure test of the layout, beside the share text test. Every box stays inside 1080×1920 and between y 250 and 1670:
  - a score of 7 with one-line dare and target;
  - two dare lines, two target lines and two link lines together still fit the band;
  - a completed run of 197 dares 197.
- Copy: none, covered by the message typing that requires both locales.
- Painter and share branch: none in CI.
  jsdom has no font loading API, so the painter stops before the canvas. The existing sheet tests pass unchanged and log nothing.
- Before release, a device check like prd-redesign's matrix:
  - iOS Safari and Android Chrome: the image reaches an Instagram story and a WhatsApp status;
  - desktop Firefox, Chrome and Safari: the save link downloads the PNG;
  - at 390×844, the story actions show without scrolling;
  - Baloo 2 renders; a 20-rune name, a Cyrillic name and the link fit; a score of 197 fits the medallion;
  - the owner approves the look.

## Out of Scope

- A server-rendered story image and a story route.
- Levels, rank names, ranks and personal bests on the image: the ruling limits a share to name, score and dare.
- Record or completed variants of the head; one layout serves every run.
- Feed formats other than 9:16, video and animated images.
- Automating Instagram's link sticker. The player can add it by hand.

## Further Notes

- Documents this PRD changes when it lands:

| Document | Change |
| --- | --- |
| `docs/redesign/README.md` | Follow-up PRDs drop this PRD |
| `docs/redesign/screens.md` | Screen 08 lists the story row |
| `docs/redesign/copy.md` | The three keys move from Follow-ups to Share |
| `docs/UBIQUITOUS_LANGUAGE.md` | Story image moves from the follow-up table into the main table |
| `docs/prds/prd-redesign.md` | Sharing names the story row beside the two actions; Out of Scope drops the story image |
| `docs/prds/prd-rebuild.md` | Sharing names the story image |

- Browser support for file shares is uneven; the save link covers every browser.
- A new question type or level changes nothing here: the image draws only name, score and link.
