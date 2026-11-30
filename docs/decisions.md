# Decisions

Decisions that still constrain the code, each with its reason. Numbers are stable; gaps are dropped decisions.

- D01: The Origin check compares `Origin` with the `Host` header, with no allow-list. Caddy and the Vite proxy keep `Host`.
- D02: The flag key is a reversible hash of the country code, obfuscation only. The server clock is the anti-cheat.
- D04: The JSON API sends `{de, en}` texts and never negotiates language; only the crawler's preview page reads `Accept-Language`. A language switch then needs no request.
- D05: Contract tests run Go HTTP tests on the real handler chain; there is no OpenAPI document. The only client ships in the same release.
- D07: Integration tests never truncate; aggregate tests run in a rolled-back transaction. Parallel packages share one database.
- D10: The client key is the last `X-Forwarded-For` hop, IPv6 per /64. Caddy sets that hop, and one home network holds one /64.
- D11: The e2e stack runs `docker-compose.prod.yml` with Caddy local certificates. It tests the real site blocks and the Origin check.
- D12: The CSP allows only same-origin files plus `data:` images and fonts, without `'unsafe-inline'`. So no `<style>` element or HTML style attribute (React `style` props set the CSSOM and pass), no Google Fonts, no Radix Dialog.
- D13: The catalogue is an embedded artefact the importer builds; Postgres holds only what play produces. Tables would add a seed path and a second truth.
- D14: A player is a random key in a server-set HttpOnly cookie, stored as its SHA-256. Safari keeps server-set cookies, unlike script storage, while `/api` stays on the page's host.
- D15: Two themes follow `prefers-color-scheme`, with no switch. The device setting already says what the player wants.
- D16: The UI font is self-hosted Archivo with its width axis; other scripts load "WTF Scripts" Noto faces on demand. D12 allows only same-origin fonts.
- D17: Questions are drawn when first served and stored per run. Stored questions show where people fail.
- D18: A share link carries a public share id, never the run id, name or score. The server then owns forgery, hiding and the preview.
- D19: Content comes from two committed build-time layers, derived and drafted; a curator judges each item by id and hash. Nothing is generated at runtime.
- D20: The service worker serves navigations network first and caches only `/` and `/assets/`. A deploy reaches every client at once.
- D21: Targets are uniform at every level; difficulty grows only through question types. Fame tiers showed the same countries at every run's start.
- D22: A type's tier derives from its subjects' ranks, plus 2 for a referring prompt and 1 for NOT. Hard subjects then start late in any form.
- D23: The repository opens, commits and rolls back every transaction itself. The core sees a transaction only through `InRun`.
- D24: Every catalogue language gets a phrase set where a reliable source confirms at least four words. An unconfirmed word never ships.
- D25: Link-preview crawlers on a share link get a backend page and a Go-rendered image; others get the SPA shell. A missed crawler only loses the preview.
- D26: Wrong options come from ordered candidate groups, not similarity weights or a difficulty model. Groups are explainable and testable.
- D27: An arguable language, border or calling code is blocked, never dropped. A dropped pair would count as false, and NOT would make it correct.
