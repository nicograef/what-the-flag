# Decisions

Durable architecture decisions. A replaced line gets `replaced by DNN`.

- D01: The Origin check compares the `Origin` host and port with the `Host` header; there is no allow-list. Caddy and the Vite proxy keep `Host`, so no setting is needed.
- D02: The flag key is a reversible hash of the country code, obfuscation only. The server clock is the anti-cheat, so a cheap scheme suffices.
- D03: UI texts are typed `{de, en}` message objects; there is no i18n library. Two fixed languages and a few hundred strings need no extraction or ICU tooling.
- D04: The API sends `{de, en}` texts and never negotiates language. A switch re-renders without a request, and query keys carry no locale.
- D05: Contract tests are Go HTTP tests on the real handler chain; there is no OpenAPI document. The only client ships in the same release, so a document has no reader.
- D06: Each domain has its own sqlc package inside its internal tree. Go's internal rule stops one module from calling another module's queries.
- D07: A store that opens transactions takes sqlc's DBTX plus Begin, a read-only store only DBTX, never a pool; integration tests never truncate. Aggregate tests run in a rolled-back transaction, so parallel packages share one database.
- D08: A method that takes a transaction rejects a nil one. A silent second transaction would break the caller's atomicity. replaced by D23
- D09: Questions are generated when first served and stored per quiz. A shared quiz stays identical, and stored questions show where people fail. replaced by D17
- D10: The client key is the last `X-Forwarded-For` hop, IPv6 per /64. Caddy sets that hop from the client connection, and one home or school network holds one /64.
- D11: The e2e stack runs `docker-compose.prod.yml` with Caddy local certificates, not the dev stack. It tests the real site blocks and the Origin check with a port.
- D12: The edge's Content-Security-Policy allows only same-origin files plus `data:` images and fonts, without `'unsafe-inline'`. Vite emits no inline script or style, and React `style` props bypass `style-src`.
- D13: The catalogue is an embedded artefact built by the importer; Postgres holds only what play produces. Catalogue tables would add a seed path, a migration per data edit and a second source of truth.
- D14: A player is identified by a random key in a server-set HttpOnly cookie, stored only as its SHA-256. Safari deletes script-writable storage (localStorage, IndexedDB, `document.cookie`) after 7 days without interaction; cookies the site's own server sets are exempt, which holds while `/api` stays on the page's host.
- D15: The UI has a dark and a light theme, chosen by `prefers-color-scheme` with no switch, from semantic CSS variables in `frontend/src/index.css`. The device setting already says what the player wants, and a stored choice would need state, a control and a flash before hydration.
- D16: The UI font is Archivo, self-hosted from `@fontsource-variable/archivo` with its width axis and the latin, latin-ext and vietnamese subsets. D12 allows only same-origin fonts; the width axis keeps long words large, latin-ext covers names such as Chișinău and Złoty, vietnamese the phrase set words. Other scripts use "WTF Scripts", self-hosted static Noto faces that load on demand through their `unicode-range`. The Noto Sans JP, SC and KR CSS loads only with a Japanese, Chinese or Korean card. The offline precache leaves out every Noto file.
- D17: Questions are drawn when first served and stored per run. Stored questions show where people fail.
- D18: A share link carries a public share id the server resolves, never the run id or the name and score. The server then owns forgery, hiding and any personal preview.
- D19: Content comes from two committed build-time layers, derived and drafted. A curator judges each item by id and hash, and the judgement wins. Nothing is generated at runtime.
- D20: The service worker answers navigations network first and caches only the shell `/` and the build's `/assets/` files, never `/api` or `public/`. A deploy reaches every client at once, and the player cookie and every answer stay live.
- D21: Targets are drawn uniformly from the eligible pool at every level; difficulty grows only through question types. A level asks up to five tiers ending at it, weighted toward its own tier, so a tier first appears at the level of its number; the endless level 10 weighs its window evenly, as its own-tier weights gave calling codes half its questions. Players met the same famous countries at the start of every run, and a level 1 window beyond tier 1 asked chains and neighbours from the first question.
- D22: A question type's tier is the higher difficulty rank of its two subjects, plus 2 for a chain and 1 for NOT, up to tier 10; the type window is cut off at tier 1. The subject drives difficulty: calling codes are hard in any form and start at level 7; chains and neighbours start at level 3; regional languages start at level 8. Players met calling codes and other hard types from the first question.
- D23: The repository opens, commits and rolls back every transaction itself; no method takes one from its caller. The core sees a transaction only as the unit of work `InRun` hands it.
- D24: Every one of the catalogue's 240 languages gets a phrase set, German and English included, where a reliable source confirms at least four of its words; a language without confirmed words ships none. The card then teaches words on every country where a language is official or regional, and never an unconfirmed one.
