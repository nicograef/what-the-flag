# PRD: Story share image

How a run becomes an image for Instagram and WhatsApp stories.
The share sheet is in [prd-ui-refinement.md](prd-ui-refinement.md#sharing). Builds on D12, D16 and the share link (D18).

## Summary

The share sheet offers a story image of the run: a tall image in the game's look with the share page's content.
It shows who dares, the score, the target and the share link, and names no question, option or country.
The player can always save the image. Where the browser shares files, one more button hands it to the system share sheet.
The story row shows a small copy of the image before sharing.

## Decisions

| Decision | Alternatives weighed | Why |
| --- | --- | --- |
| The browser draws the image on a canvas from the result it holds | A Go story route; sharing the static `og.png` | No request, no server cost; the browser shapes every script with the loaded Archivo and Noto faces. `og.png` is landscape and nameless |
| The image names the player | Score and dare only | A share is name and score (D18). A posted image escapes the owner's hide, as a sent share text does |
| The full share link as text | A QR code; the domain only | A viewer cannot scan a story on the same phone; the domain loses the share page. Live Text or Lens copies the link |
| The story row below the text actions | Above the chat preview | Keeps the chat preview next to its own buttons |

## Content

| Element | Source |
| --- | --- |
| Wordmark | The navbar's flag mark and `brand` |
| Dare | `challengedBy` with the run's `name` in `accent` |
| Score | `result.score` with `inARow`, inside the medallion |
| Target | `target` with n = score + 1 |
| Share link | The page's host and `/s/<shareId>`, without the scheme |

- The image holds only what a finished run never changes: no level, world rank or personal best.
- Every result row with a share action offers the image. A score of 0 has no share action, so no image.

## Layout

- A 1080×1920 PNG on the dark `background`. Content stays in the band from y 250 to y 1670; stories cover the top and bottom with their controls.
- A text box is its font size × 1.2 high.
- Top to bottom, centred in the band, 60 px side margins, 40 px between elements:
  - the wordmark: the 64 px mark in `foreground-muted` and `accent`, then "What The Flag" at 64 px, weight 800, `foreground-muted`;
  - the dare at 64 px, weight 800, `foreground`, the name in `accent`;
  - the medallion: an `accent` disc of 480 px, a 32 px `surface` ring and a 6 px `rule` ring, 556 px in all;
    the score at 233 px, line height 0.85, weight 800, `accent-ink`; `inARow` below it at 48 px, weight 700, `accent-ink`;
  - the target at 56 px, weight 700, `foreground-muted`;
  - the link at 32 px, weight 700, `accent`, on one line.
- The dare and the target each wrap at spaces into at most two lines. The dare then shrinks to fit 960 px, down to 40 px.
- The link shrinks to fit 960 px, with no line break and no floor.
- Colours are the dark theme's values, fixed in the painter, so the image looks the same in either theme.
- The font is the page's first family, "Archivo Variable", at width 100. Painting waits until weights 700 and 800 have loaded.

## Module

`frontend/src/features/play/story-image.ts` has two parts:

- a pure layout: run data in, the position and size of every element out;
- a painter: the layout and the localised strings in, a canvas and a PNG `File` named `what-the-flag-<score>.png` out.

The painter measures text for the shrink-to-fit and the line breaks.
It checks the font loading API, then the 2D context, then the blob; any of them missing means no story row and no error.

## Share sheet

- The story row shows the painter's canvas scaled to 72×128 px beside the story actions, once the file exists.
  No `blob:` or `data:` URL reaches an `img`, so the CSP (D12) stays unchanged.
- The sheet paints when it opens, before any tap, so no await sits between the tap and the share call. Safari requires that user activation (inference).
- `storySave` always shows: a download link to the image's object URL, revoked when the sheet closes.
- `storyShare` joins it where the browser can share the file. It sends the file alone, as some targets drop an image that comes with text.
- The image uses the UI locale at the moment the sheet opens. `storyAlt` is the thumbnail's accessible name.

## Testing

- A pure layout test keeps every box inside the canvas and the band: a one-line dare with two target lines, and two dare and two target lines.
- The painter and the share branch have no CI test; jsdom has no font loading API.
- A device check before a release that changes the image: an Instagram story and a WhatsApp status on iOS and Android, the save link on desktop browsers, and long and Cyrillic names.

## Out of Scope

- A server-rendered story image.
- Record variants; one layout serves every run.
- Formats other than 9:16, video and animated images.
- Automating Instagram's link sticker.
