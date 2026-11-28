# PRD: Challenge link preview

> Part of the redesign; see [prd-redesign.md](prd-redesign.md). Screen: link preview image (09) in [docs/redesign/screens.md](../redesign/screens.md).

## Problem Statement

A shared challenge link is the game's growth engine. But in a chat every link looks the same: the site's static preview image and title.
The friend sees an ad for a quiz, not a challenge from a person with a score to beat. So fewer friends tap it.
The share sheet shows the same static image, so the sharer cannot see the challenge either.

## Solution

Each challenge link gets its own preview once the creator's run has ended.
An image and a title name the creator and the score, such as "Nico schafft 27. Und du?".
While the creator still plays, or when the creator run is hidden, the link keeps the static preview.
The share sheet shows the image the friend will get.

## User Stories

- As a player who shares a challenge, I want the link preview to show my name and score, so that friends see a personal challenge.
- As a player who shares, I want the share sheet to show the real preview, so that I know what friends receive.
- As a friend who gets a link, I want to see the score to beat before I open it, so that I know what I'm signing up for.
- As the owner, I want hidden runs to drop out of previews, so that abuse doesn't spread through chats.
- As the owner, I want preview images cheap to serve, so that a link going viral doesn't load the server.
- As a visitor, I want a challenge page to load even when its preview fails, so that a broken preview never blocks play.

## Implementation Decisions

### Approach

Link crawlers don't run JavaScript, and the edge serves the SPA as static files. So crawlers need per-quiz tags in the HTML.

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| The edge renders `/q/<id>` from a template copy of the shell that includes a meta block from the backend | Medium | A second shell file to keep in step | High: drop the template route | **Yes** |
| The backend serves the HTML shell for `/q/<id>` | Medium | The backend must know the built SPA's asset names | Medium | No |
| Prerender a page per quiz | High | A build step per quiz | Low | No |

How the image is made:

| Approach | Effort | Risk | Reversibility | Pick |
| --- | --- | --- | --- | --- |
| The backend draws it in Go with embedded Baloo 2 TTFs (OFL) and simple shapes | Medium | Text layout by hand; no shaping engine | High: one package and one route | **Yes** |
| A headless browser service renders the prototype's HTML | High | A new heavy service in the stack | Medium | No |
| A JavaScript renderer (SVG to PNG) in a new service | Medium | A second runtime in the backend stack | Medium | No |

### Domain

- The quiz service gains `Preview(quiz)`. It returns the creator's name and score, or nothing.
- It returns them only when the creator run has ended and is visible.
- A playing, hidden or missing creator returns nothing, and so does an unknown quiz.
- It reads the existing `Leaderboards.Creator` port with no requesting player. That port already returns nil for a hidden creator.
- [prd-daily-quiz.md](prd-daily-quiz.md) renames the port `Leaderboards.QuizHead`. `Preview` then reads its creator view, which is nil for a daily quiz.
- The lookup uses the unique index of a quiz's creator run. No migration and no new query are needed.

### Image

- 1200×630 PNG on `background` `#12142B`, the layout of screen 09:
  - the wordmark: the flag mark in `foreground-muted` and `accent`, and "What The Flag" in `foreground-muted`;
  - the title "{name} schafft {score}. Und du?", the score in `accent`;
  - the rules line, `ogDescription` of the copy table below, in `foreground-soft`;
  - the score medallion: `accent` disc, `surface` ring, the score and "in Folge" in `accent-ink`;
  - two tilted three-stripe cards behind the medallion.
- The stripe cards use token colours that form no national flag.
  The prototype draws Mali and Estonia; any pool flag can be a question of an endless quiz.
- Crawlers send no language, so the image is German, the site's main audience. The score is the main element.
- The title wraps at spaces into at most three lines. It shrinks from 96 px to 56 px until it fits.
- A name too wide for one line at 56 px breaks at any rune.
- The medallion shrinks its number for a three-digit score; a completed run scores 197.
- The name rules admit letters of every script, but Go's text drawing has no shaping engine.
  So the image draws a name only when every rune is Latin-script, an ASCII digit, a space, `_`, `-` or `.`.
  The embedded ExtraBold face must also have a glyph for each rune.
- For a name the renderer cannot draw:
  - `og:image` and `twitter:image` point at `/og.png`, and `og:image:alt` is the static alt of `index.html`;
  - the title and description stay personal.
- A creator with score 0 gets a personal preview too. It tells the truth, and such a run is rarely shared.

### Font

- The app's `@fontsource-variable/baloo-2` ships only woff2. Go's `opentype` package reads TTF and OTF.
- So the backend embeds two static TTFs: Medium (500) for the rules line and ExtraBold (800) for everything else.
  The design system sets body text at 500, and the prototype's rules line is not bold.
- fontTools' `instancer` cuts both from Google Fonts' variable Baloo 2, which NOTICE names. Its OFL names no reserved font name.
- The TTFs and their OFL licence are vendored, and NOTICE credits them.
- Drawing uses `golang.org/x/image`, a new backend dependency.

### Renderer

- A package of the quiz domain, beside its adapters, owns the fonts and turns a name and a score into PNG bytes.
- It has two parts:
  - a pure layout: name and score in; font sizes, lines and rectangles out;
  - a painter that draws a layout into the PNG.
- The layout reports when a name has a rune it cannot draw. The meta writer asks it before it picks `og:image`.
- The renderer keeps no cache:

| Image cache | Effort | Risk | Pick |
| --- | --- | --- | --- |
| None; `max-age=600` and the per-address read limits bound repeats | Low | Each crawler fetch past its HTTP cache renders again | **Yes** |
| An in-process LRU keyed on the quiz id | Low | A cache to bound and test before a render time calls for it | No |
| Render once at run end and store the PNG | Medium | Storage for every creator run, and a hide must delete it | No |

- WhatsApp and iMessage build a preview on the sender's device. So image fetches scale with shares, not with views (inference).

### Routes

| Route | Answers | Rate limit |
| --- | --- | --- |
| `GET /api/quizzes/{id}/preview.png` | 200 PNG with `Cache-Control: public, max-age=600`; else a 302 to `/og.png` | The existing per-address read limits |
| `GET /api/quizzes/{id}/meta` | 200 with the personal meta block; else 204 with no body | A global bucket of 600 and one more every 100 ms |

- Both routes call `Preview` on every request, so a hidden run drops out at once.
- The meta block holds:
  - `og:type`, `og:site_name`, `og:title`, `og:description`;
  - `og:image`, `og:image:width`, `og:image:height`, `og:image:alt`;
  - `twitter:card` `summary_large_image`, `twitter:title`, `twitter:description`, `twitter:image`.
- `og:image` is absolute: `https://`, the request's `Host` and the quiz's image route.
  The Caddyfile sends only the `what-the-flag.de` site to the backend, so `Host` is that host; e2e adds the port.
- `html/template` writes the block, so every value is escaped.
- The meta route answers 204 for an unparsable id, an unknown quiz, a store error and an empty bucket. It logs a store error.
  Caddy's `httpInclude` fails the whole page on a status of 400 or more.
- The meta lookup runs under a 1 s deadline; on expiry it answers 204 and logs.
  Without it a slow lookup holds the page until the backend's 15 s write timeout.
- Caddy evaluates the included block as a template. The name rules admit no `{`, and the fixed strings hold none.
- Neither route reads or re-sets the player cookie (D14). A public, cacheable response carries no `Set-Cookie`.
- The image route redirects to `/og.png` rather than embed a copy, so the static image keeps one source.
  The redirect also covers a hide between the crawler's meta and image fetches.

| Static fallback of the image route | Effort | Risk | Pick |
| --- | --- | --- | --- |
| 302 to `/og.png` | Low | One extra hop for a crawler | **Yes** |
| Embed a copy of `og.png` in the backend | Low | Two copies drift | No |
| Draw a generic card in Go | Medium | A second static design to keep | No |

- The CSP stays unchanged: the image is same-origin, and crawlers ignore CSP.

### Rate limit of the meta route

Caddy's `httpInclude` sends its sub-request with the remote address `127.0.0.1:10000`.
The `reverse_proxy` then sets `X-Forwarded-For` from that address. So every visitor reaches the backend as one client.
The backend's pool holds max(4, NumCPU) connections, 4 on the 2-vCPU host, and every play route shares them.

| Approach | Effort | Risk | Pick |
| --- | --- | --- | --- |
| No limit on the meta route | Low | One client can hold every pool conn and stall play | No |
| A global bucket, sized far above normal traffic, that answers 204 when empty | Low | Personal previews fall back to static only under abnormal load; play keeps its pool | **Yes** |
| Pass the client address in the include's URL | Medium | A client could forge it on the public route | No |

- The bucket matches the global run-start bucket: 600, and one more every 100 ms.
- Blocking `/meta` at the edge gains nothing: `/q/<uuid>` itself triggers the lookup.
- The page's own challenge request stays under the per-address read limits.

### Edge

- `index.html` marks its Open Graph and Twitter tags with an opening and a closing comment.
- The edge image build derives `q.html` from `index.html`. It replaces the marked block with:
  - the meta route's response when it has a body;
  - else the marked block unchanged.
- So the static tags keep one source, `index.html`, and the meta route never repeats them.
- The build fails when the markers are missing or `index.html` holds `{{`, which `templates` would evaluate.
- `q.html` lives outside the file server's root, so `/q.html` falls back to `index.html` like any unknown path.
- A `path_regexp` matcher sends only `/q/<uuid>` to `q.html` through Caddy's `templates`. The template passes the matched id to the include.
- Every other route, an odd `/q/` path included, serves `index.html` unchanged, so no other page carries template syntax.
- A `handle_errors` block for the `/q/<uuid>` matcher serves `index.html` unchanged with status 200.
  So a failed include, such as a 502 while the backend restarts, still loads the SPA with the static tags.
- `q.html` gets the same `Cache-Control: no-cache` as `index.html`.

### Share sheet

- The sheet's preview image loads the quiz's image route instead of `/og.png`.
- A play API function builds the route from the quiz id, so the component holds no API path.
- A creator's share shows their own card. A challenger's share shows the creator's card, which is what the friend gets.
- The route answers every state, through the redirect, so the sheet needs no fallback of its own.

### Copy

| Key | de |
| --- | --- |
| ogTitle | {name} schafft {score}. Und du? |
| ogDescription | Gleiche Fragen. 15 Sekunden pro Frage. Ein Fehler und es ist vorbei. |
| inARow | in Folge |

- These strings live in the backend's renderer and meta writer, not in a `messages.ts`. The backend serves only de.
- `ogTitle` is also the image's `og:image:alt` when the image is personal.

## Testing Decisions

- Pure test of the layout:
  - a 20 × `W` name stays inside the title column, and a score of 197 inside the medallion;
  - a Cyrillic name reports the static fallback;
  - a Latin-script rune the face lacks reports the static fallback.
- Pure test of the painter: the painted PNG decodes at 1200×630.
- Contract cases in the quiz domain's existing contract test file, beside `TestChallenge`:
  - playing creator: meta 204, image 302 to `/og.png`;
  - ended creator: meta 200 with `og:image` at the quiz's image route; image 200 `image/png` with its cache header;
  - after `make hide`'s update: meta 204, image 302;
  - unparsable id and unknown quiz: meta 204;
  - after a burst of 600 meta requests, an ended creator's meta answers 204;
  - with a known player's cookie, no response of either route carries `Set-Cookie`.
- `Preview` itself: none, covered by the contract cases through the public interface.
- Escaping: none, covered by `html/template`. The name rules reject `<`, `"` and `&`, so no request reaches it.
- `scripts/smoke.sh` ends its run with a timeout answer (option null). These checks run before the `xff` check, which drains the read bucket:
  - `/q/<quizId>` carries `og:image` at the quiz's image route, and that route answers `image/png`;
  - `/q/not-a-uuid` serves the SPA with the static tags.
- The `handle_errors` fallback: none; the smoke runs against a live backend and cannot stop it mid-run.
- Share sheet: none, covered by the smoke's image route; the component change is one URL.

## Out of Scope

- Previews for the home page, the leaderboard or a daily quiz.
- Redrawing the static `og.png` in the A+ look.
- Non-Latin names in the image; their tags stay personal.
- Story-format share images (9:16) and download of the image from the result screen: [prd-story-share-image.md](prd-story-share-image.md).
- Localised previews by crawler language.

## Further Notes

- Messaging apps cache previews per URL. A preview fetched while the creator still played keeps the static image in that chat.
  The share sheet opens only from the result, after the run has ended, which makes this rare.
- Chats may keep a personal preview they fetched before a hide. `max-age=600` bounds HTTP caches, not a chat's stored preview.
- A crawler that exceeds the per-address read limit gets a 429 and shows no image.
- Documents this PRD changes when it lands:

| Document | Change |
| --- | --- |
| `docs/redesign/screens.md` | Screen 08 item 2 and the 09 intro drop "until it ships"; the intro's list of follow-up features drops the per-quiz preview |
| `docs/redesign/README.md` | Follow-up PRDs drop this PRD |
| `docs/prds/prd-redesign.md` | Sharing: the preview shows the quiz's image, without "until … ships" |
| `docs/prds/prd-rebuild.md` | Sharing: `/q/<quizId>` carries a personal preview once the creator run has ended; the static tags cover every other page |
| `docs/UBIQUITOUS_LANGUAGE.md` | Challenge preview and Static preview move from the follow-up table into the main table |
| `docs/redesign/copy.md` | The Challenge preview rows leave Follow-ups and live only in the backend |
| `NOTICE` | Baloo 2 under OFL-1.1, with the Google Fonts source path `ofl/baloo2/Baloo2[wght].ttf` and the vendored licence |
| `docs/decisions.md` | A D-entry for the template route, its 204 contract, its `handle_errors` fallback and the meta route's global bucket |
