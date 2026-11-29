# PRD: Sharing

## Problem Statement

A player who finishes a run wants to dare friends with a share that looks like the game.
A share has three parts: the story image, the share text and the share link.
Chat apps and stories each drop some part: one keeps only the image, another only the text.
A recipient meets the share in a chat first, so the link alone must show who dares, the score and the target.

## Solution

- One share carries everything: the story image, the share text and the share link go out in one call wherever the browser shares files.
- Every share link has its own link preview in the story design: the sharer's name, the score and the target.
  A chat that drops the image from a share still shows the design through the preview.
- The story image carries the share link painted in, so a target that drops the text, such as an Instagram story, keeps the link.
- The share sheet shows the story image as its centre, with one primary action below it, and copy and save as secondary actions.

## User Stories

1. As a player with a score above 0, I tap the share action on the result and see my story image large in the sheet, so I know what friends get.
2. As a player on Android, one tap on "Teilen" sends the image, the text and the link to the chat I pick.
3. As a player on iOS, one tap on "Teilen" sends the image with the text and link; where iOS drops one part, the link preview or the painted link carries the rest.
4. As a player whose browser shares no files, "Teilen" sends the text and link, and the chat shows the story design as the link preview.
5. As a player on desktop Firefox, "Text kopieren" is the primary action and "Bild speichern" downloads the image.
6. As a player posting to an Instagram story, the image shows the share link, so viewers can type or Live-Text it.
7. As a player who taps before the image is ready, the share still goes out at once, with text and link only.
8. As a player whose share or copy fails, the sheet tells me so and points me to the other action.
9. As a recipient, the link in my chat shows who dares me, their score and my target in the game's dark look.
10. As a recipient whose chat app asks in English, the preview speaks English; otherwise it speaks German.
11. As a recipient, tapping the link opens the share page and lets me start my own run.
12. As the owner, hiding a player removes their preview and image from the server at once.
13. As the owner, a crawler storm cannot starve players' reads or exhaust the 2-vCPU host.
14. As a screen reader user, the image has an accessible name, and copy and failure messages are announced.
15. As a player in the light theme, the sheet follows the theme while the image keeps its fixed dark palette.

## Implementation Decisions

### Forks

| Fork | Options weighed | Pick | Why |
| --- | --- | --- | --- |
| How the preview HTML reaches crawlers | Backend HTML for `/s/:shareId` for every client; edge templating of `index.html` with a sub-request to the API; edge routing of known crawler user agents to a backend page | Crawler user agents on `/s/<uuid>` go to a backend preview page; every other client gets the SPA shell | The backend has no built shell: serving it to everyone couples the backend image to the frontend build and risks asset skew between deploys. Edge templating relies on unverified sub-request behaviour (status, client address, template injection through names) and fails as a 500 for humans. User-agent routing fails soft: a missed crawler gets the generic preview. It is one edge matcher, reversible in one change |
| How the preview image is rendered | Go drawing with embedded static font files; storing the PNG the client painted; a headless browser | Go drawing with two embedded static Archivo faces, pure Go | A client upload lets anyone host arbitrary images under the domain and breaks D18. A headless browser costs hundreds of MB and seconds of CPU on a 2-vCPU host. Go drawing is milliseconds, cgo-free and testable in the gate |
| One image for story and preview, or two layouts | One portrait image everywhere; two layouts of one design | Two layouts of one design: the 1080×1920 story the browser paints, and a 1200×630 preview the server renders | Chats show a portrait preview as a small thumbnail (Discord documented, others reported); X, LinkedIn and Facebook ask for about 1.91:1. The browser paints the story, as it shapes every script with the loaded faces at no server cost |
| What the primary share sends | The file alone; text alone; file with text and link | The file with one text that ends in the link, where `canShare` accepts both; else the text alone | Android passes text and link as one caption beside the file. Where a target drops the file, the link preview shows the design; where it drops the text, the painted link remains |
| The `url` share member | Text plus `url`; link inside `text` only | Link inside `text`, no `url`, no `title` | Android drops `url` beside files, and some targets show a link twice when both carry it |
| Copy | Text only; one clipboard item with the image and the text | Text only | A paste target picks one format, often the image, which loses the link. The link's preview brings the image back |
| What the story PNG carries | Dare, score and target alone; those plus the literal share text; those plus the share link with a size floor | The dare with the player's name, the score and the target, which are the share text's content, plus the share link with a size floor | The literal text would repeat the dare. A floor keeps the link legible on a long host. A posted image escapes the owner's hide, as a sent share text does |
| How the story image carries the link | A QR code; the domain only; the full link as text | The full link as text | A viewer cannot scan a story on the same phone, and the domain alone loses the share page. Live Text or Lens copies the link |
| Preview locale | The sharer's locale in the link; `Accept-Language`; always German | `Accept-Language`: English when its first supported tag is English, else German | The link stays short and identical to the painted one. WhatsApp fetches on the sender's device, which mostly matches the sharer's language (inference) |
| Preview strings | Shared from the frontend's messages; a backend table | A German and English table inside the preview module | Go cannot read the frontend's message modules. The table holds six strings, pinned by a literal Go test |

### Modules

- **Preview** (backend, pure): run data and a locale in; the preview PNG, the preview page's fields and the page HTML out.
  It imports no HTTP or database code; the depguard rule for pure cores lists it.
  It embeds Archivo Bold (700) and ExtraBold (800) as static TrueType files with their OFL licence.
  It exposes a pure layout, a glyph coverage check for names, the localised strings and the renderer.
- **Share routes** (quiz HTTP adapter): two reads beside `GET /api/shares/{id}`, both through the `Share` port and its finished-and-visible filter.
- **Edge routing**: one matcher sends known crawler user agents on `/s/<uuid>` to the preview page; `/s/*` answers vary by user agent.
- **Share data builder** (frontend, pure): the share text, an optional image and the browser's `canShare` in; the exact share data out.
- **Story painter** (frontend): a pure layout, run data in, every box out; and a painter, layout and localised strings in, a canvas and a PNG `File` out.
- **Story image hook** (frontend): paints when the sheet opens and holds the image, its object URL and the paint state.
- **Share sheet** (frontend): the layout below.

### Contracts

| Route | Answer |
| --- | --- |
| `GET /api/shares/{id}/preview` | 200 `text/html; charset=utf-8`, `Cache-Control: no-cache`: the preview page. An unparsable, unknown, unfinished or hidden share answers 404 with the generic page |
| `GET /api/shares/{id}/preview.png?l=de\|en&v=<n>` | 200 `image/png`, 1200×630, under 300 000 bytes, `Cache-Control: public, max-age=3600`. An unparsable, unknown, unfinished or hidden share answers 404 `share_not_found`; a full render queue 503 `preview_busy`. `l` defaults to `de`; the route ignores `v` |

- Both routes never read or set the player cookie and answer a refused token with 429 `rate_limited`.
- Both answer 400 `invalid_host` when the `Host` name is empty or longer than 253 bytes.
- The edge rewrites a crawler's `/s/<uuid>` to the preview page; humans and the service worker never see it.
- The crawler list: `facebookexternalhit`, `Facebot`, `WhatsApp`, `Twitterbot`, `TelegramBot`, `Slackbot`, `Discordbot`, `LinkedInBot`, `SkypeUriPreview`, `redditbot`, `Applebot`, `vkShare`, `Mastodon`, `Bluesky`, `Iframely`, `Embedly`.
  iMessage sends `facebookexternalhit` and `Twitterbot`; Signal sends `WhatsApp`.
  No entry matches an in-app browser: Pinterest's app sends `Pinterest/`, so its crawler stays off the list.
- The page escapes every field through `html/template`; names admit no markup characters anyway.

### Preview page

- `lang` is the preview locale. The page holds `title`, `description`, a canonical link to the share link, `og:type` `website`, `og:site_name`, `og:title`, `og:description`, `og:url`, `og:locale`, `og:image`, `og:image:type`, `og:image:width`, `og:image:height`, `og:image:alt`, `twitter:card` `summary_large_image`, `twitter:title`, `twitter:description`, `twitter:image`, and `robots` `noindex`, which keeps names out of search indexes such as Applebot's.
- Absolute URLs use `https://` and the request's host, so staging previews point at staging.
- `og:url` is the share link; `og:image` is the image route with `l` and the renderer's version `v`.
- The body holds the title as a heading and a link to the share link.

| String | German | English |
| --- | --- | --- |
| Title | `{name} fordert dich heraus: {n} in Folge` | `{name} challenges you: {n} in a row` |
| Description | `Eigenes Spiel, gleiche Regeln. Schaffst du {n+1}?` | `Your own game, same rules. Can you get {n+1}?` |
| Dare | `{name} fordert dich heraus` | `{name} challenges you` |
| Dare without a name | `Du wirst herausgefordert` | `You are challenged` |
| In a row | `in Folge` | `in a row` |
| Alt | `{name} mit {n} in Folge bei What The Flag` | `{name} with {n} in a row on What The Flag` |

- The generic page carries the site's fixed metas and the static `og.png`.

### Preview image layout

- 1200×630 on the dark `background`, with the story image's palette, fixed in the renderer.
- Left: the medallion centred at (330, 315): a 400 px `accent` disc, a 27 px `surface` ring and a 5 px `rule` ring.
  The score at 194 px, weight 800, `accent-ink`, shrinking to fit 340 px; `inARow` below at 40 px, weight 700.
- Right column from x 600 to x 1140, its stack centred vertically, 28 px gaps:
  - the wordmark: the 40 px flag mark and "What The Flag" at 40 px, weight 800, `foreground-muted`;
  - the dare at 56 px, weight 800, `foreground`, the name in `accent`, at most two lines;
  - the target, the description string, at 36 px, weight 700, `foreground-muted`, at most two lines;
  - the host at 30 px, weight 700, `accent`, shrinking to fit the column.
- The dare and the target break at the space that leaves the narrowest wider line, then shrink until each line fits.
- A name with a rune the embedded faces lack paints the dare without a name; the title still names the player.
- The image shows only name, score, target and host: nothing about levels, ranks or questions.

### Guards

- A separate preview bucket per client key: a burst of 240, then one token every 250 ms, four times that per IPv6 /48. Crawlers cannot drain players' reads.
- Each request first resolves the share through the `Share` port, so a hide takes effect at once.
- The renderer caches encoded PNGs by card and locale, 256 entries, least recently used first.
- One render runs at a time, so a render storm leaves the host's second core to Postgres and the game.
  At most 8 requests wait for it, each up to 2 s; the rest get 503 `preview_busy` with `Retry-After`.
- Inputs are bounded: a name of at most 20 runes, a host name of at most 253 bytes, painted lowercased without its port and trailing dot, a fixed canvas, fixed fonts.
- The image URL carries the renderer version, so a design change gets a new URL in every crawler cache.
- Crawler and chat caches keep a fetched preview for up to an hour, Telegram longer. A posted image escapes a hide, as a sent text does.

### Story image

- A 1080×1920 PNG on the dark `background`, with the dark theme's colours fixed in the painter.
- Content stays in the band from y 250 to y 1670, as stories cover the top and bottom with their controls.
- A text box is its start size × 1.2 high. Top to bottom, centred in the band, 60 px side margins, 40 px gaps:
  - the wordmark: the 64 px flag mark in `foreground-muted` and `accent`, then "What The Flag" at 64 px, weight 800, `foreground-muted`;
  - the dare, `challengedBy`, at 64 px, weight 800, `foreground`, the name in `accent`;
  - the medallion: a 480 px `accent` disc, a 32 px `surface` ring and a 6 px `rule` ring, 556 px in all;
    the score at 233 px, line height 0.85, weight 800, `accent-ink`; `inARow` below at 48 px, weight 700, `accent-ink`;
  - the target, `target` with n = score + 1, at 56 px, weight 700, `foreground-muted`;
  - the link, the host and `/s/<shareId>` without the scheme, at 32 px, weight 700, `accent`.
- The dare and the target each wrap at spaces into at most two lines. The dare then shrinks to fit 960 px, down to 40 px.
- The link shrinks to fit 960 px, down to a floor of 24 px. Below the floor it breaks after `/s/` into two 24 px lines.
- The image holds only what a finished run never changes: no level, world rank or personal best.
- The font is the page's first family, "Archivo Variable". Painting waits until weights 700 and 800 have loaded.
- The painter checks the font loading API, then the 2D context, then the blob; any one missing fails the paint without an error.
- The browser paints it when the sheet opens, in the UI locale, before any tap. The file is `what-the-flag-<score>.png`.

### Share data

| Platform state when tapped | Share data |
| --- | --- |
| Image painted, `canShare({ files, text })` true | `{ files: [png], text: message + "\n" + link }` |
| `navigator.share` present otherwise | `{ text: message + "\n" + link }` |
| No `navigator.share` | No share button; copy is primary |

- The tap calls `share` synchronously, with no await before it.
- `AbortError` is silent. Any other rejection shows `shareFailed`.
- Copy writes the same text with `writeText`. A rejection shows `copyFailed`.

### Share sheet

- The title row: `sheetTitle` and the close button.
- The story frame, centred: height `min(17rem, 36svh)`, width 9/16 of it, rounded, a 2 px `rule` ring, the painter's canvas scaled inside.
  It is `role="img"` with `storyAlt` as its name.
- While painting, the frame shows a `background` box with a reduced-motion-safe pulse and `aria-busy`, named `storyPainting`.
- If painting fails, a message card replaces the frame and the message below it: the message, then the link on one truncated line.
- Under the frame: the message, at most two lines, 15 px, `foreground-muted`, centred.
- The primary button, full width: "Teilen" / "Share". Focus starts on the close button.
- A row of two secondary buttons, equal width: "Text kopieren" / "Copy text" and "Bild speichern" / "Save image".
  Save is a download link to the image's object URL, revoked when the sheet closes; it shows only once the image exists.
- Without `navigator.share`, "Text kopieren" is the full-width primary button and save sits alone below it.
- A status line of fixed height 1.5 rem with `role="status"`: `copied` in `success` for 2000 ms, `shareFailed` or `copyFailed` in `danger`.
- The page shows the image only as the canvas element: no `blob:` or `data:` URL in an `img`, so the CSP (D12) stays.
- At 375×667 the sheet fits without scrolling in both themes.

| Key | German | English |
| --- | --- | --- |
| `shareNative` | Teilen | Share |
| `copy` | Text kopieren | Copy text |
| `copied` | Kopiert! | Copied! |
| `copyFailed` | Kopieren hat nicht geklappt. | Copying failed. |
| `shareFailed` | Teilen hat nicht geklappt. Kopiere den Text. | Sharing failed. Copy the text instead. |
| `storySave` | Bild speichern | Save image |
| `storyPainting` | Bild entsteht | Drawing the image |
| `sheetTitle` | Fordere jemanden heraus | Challenge someone |
| `shareText` | `{name} schafft {n} in Folge bei What The Flag. Und du?` | `{name} got {n} in a row on What The Flag. Can you beat that?` |
| `storyAlt` | `Story-Bild: {name} mit {n} in Folge` | `Story image: {name} with {n} in a row` |

## Testing Decisions

- A test pins only behaviour a caller depends on, through public interfaces, with literal expectations.
- Backend, pure: the preview layout keeps every box inside 1200×630 for one and two dare and target lines; coverage rejects an Arabic and a Chinese name and accepts "Zoë" and "Złoty"; the strings match the literal table.
- Backend, contract: the image route answers 200 `image/png` at 1200×630, under 300 000 bytes, with the cache header and no cookie.
  It answers 404 for an unparsable, unknown, playing and hidden share, and 404 after a hide that follows a cached render.
  The preview bucket refuses with 429 while share reads still pass.
- Backend, contract: the page route answers with the German and English title, an absolute `og:image` and `og:url`, and 404 with the generic page for an unparsable, playing and hidden share.
  The page route draws from the preview bucket.
- Frontend, pure: the share data builder returns each row of the share data table.
- Frontend, pure: the story layout fits with a two-line link.
- Frontend, feature: share sends `{ text }` without an image; a rejected share shows `shareFailed`; `AbortError` shows nothing; a rejected copy shows `copyFailed`; without native share, copy is primary.
- Edge: the smoke script fetches the share link with a WhatsApp user agent and finds the personal title and image; with curl's own agent it finds the SPA root.
- Visual: the screen harness shoots the sheet with and without native share; a contract test hook writes preview PNGs to a directory for review.
- No CI test covers the painter or the file share: jsdom has no font API or canvas.
- A device check before release: WhatsApp, Telegram, Signal, iMessage and an Instagram story on iOS and Android; the save link on desktop Firefox and Chrome.

## Out of Scope

- Accounts, editing a shared run, and a share for a score of 0.
- A server-rendered story image; the browser paints it.
- Instagram's link sticker and native story APIs; the web cannot reach them.
- Copying the image to the clipboard.
- A personalised preview for the home page or the leaderboard.
- Video, animated images and formats other than 9:16 and 1.91:1.
- Record variants of the story image or the preview; one layout serves every run.
- Purging chat and crawler caches after a hide.

## Further Notes

- Unverified: whether iOS 18 and later still drop the file when `text` is set (WebKit bug 251500). The link preview covers it either way.
- Unverified: which Android targets use the text as the image caption. A device check settles it.
- The static `og.png` remains the preview of every page other than a visible share.
- The preview's six strings live in the backend; the frontend keeps the sheet's and the story image's strings.
  The Go table repeats three frontend share strings, and no test checks that they agree, so a rewording touches both.
- Related: D12 (CSP), D16 (fonts), D18 (share id), D20 (service worker).
