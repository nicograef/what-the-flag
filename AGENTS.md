# Agents

What The Flag is an endless quiz about flags, countries and capitals for `what-the-flag.de`, with a public leaderboard and no accounts.
A Go backend on Postgres serves a React SPA through a Caddy edge.

- Game rules: [docs/game-rules.md](docs/game-rules.md).
- Domain terms: [docs/UBIQUITOUS_LANGUAGE.md](docs/UBIQUITOUS_LANGUAGE.md).

## Make targets

Local stack in start order: `make db`, `make db-migrate`, `make be`, `make fe`. `make help` lists every target.
Run `make hooks` once per clone.

Gate: `make check` runs the areas `scripts/areas` selects for the change; the pre-push hook runs it before a push to `main`.
`make check-all` runs every area and the audits, for a critical change.

## Layout

| Path             | Holds                                                                                |
| ---------------- | ------------------------------------------------------------------------------------ |
| `backend/`       | The Go module: `cmd/` binaries, `internal/` domains, sqlc config and queries         |
| `frontend/`      | The React SPA                                                                        |
| `database/`      | Migrations, `stats.sql` and the `migrate` image                                      |
| `reverse-proxy/` | The Caddyfile and the edge image, which bakes in the SPA                             |
| `data/`          | Vendored country sources, curated data files, generated content and the data licence |
| `scripts/`       | Deploy, backup, e2e stack, smoke, data-fetch and gate scripts, and the area map      |
| `docs/`          | Game rules and glossary                                                              |

## Rules

### Language

- The UI speaks German and English.
- UI strings live only in a `messages.ts` built with `defineMessages`: a feature's, or `src/app/messages.ts`.
- The link preview's strings live in `backend/internal/preview`.
  Its dare, "in a row" and target repeat the play feature's story strings; a rewording touches both.
- A feature maps its own error codes there. Generic codes map in `src/lib/i18n/error-messages.ts`.

### Frontend

- Code lives in `features/<name>/`. File names are kebab-case.
- A feature imports `app/`, `components/`, `lib/` and itself; `components/` and `lib/` import no feature.
- Components reach the server only through API functions over `ApiClient`: a feature's `api.ts` or `src/lib/player.ts`.
- Feature tests fake the server only via `FakeApi` and `renderRoute()`.
- Visual changes have no snapshot tests. The screenshot harness shoots every screen in both themes:
  `node scripts/shoot-screens.cjs <out-dir> [ids…]` in `frontend/` writes to `/tmp/wtf-ui/<out-dir>`.
  It needs Playwright on `NODE_PATH` and a Chromium with its system libraries and fonts.
- The CSP allows only same-origin files plus `data:` images and fonts.
  No `<style>` element, HTML style attribute, Google Fonts or Radix Dialog.
- `frontend/scripts/script-sample.html`, served with a build, shows one word per script; a missing glyph shows as a box.

### Backend

- A domain (`quiz`, `country`) is a pure core in `internal/<domain>/`; its adapters, where it has any, sit in `internal/<domain>/postgres` and `internal/<domain>/httpapi`.
  A `depguard` rule in `backend/.golangci.yml` keeps HTTP and database imports out of every domain core; an infrastructure package joins its exception list.
- `internal/content` is pure; only the importer, the review dump and the draft tool import it. Only the draft tool imports the Anthropic SDK.
- `internal/preview` is pure; only the quiz HTTP adapter imports it.
- `internal/health` is infrastructure, not a domain: its handler serves `GET /api/health` over a database `Pinger`.
- Wiring lives in `internal/app/app.go`.
- Each domain with tables has one sqlc block and `sqlc/queries/<domain>.sql`. Generated code is regenerated, never edited.
- A store that opens transactions takes `DB` (`DBTX` plus `Begin`); a read-only store such as Leaderboards takes `db.DBTX`. The core sees a transaction only through `InRun`.
- Integration tests carry the `integration` tag, are named `*_integration_test.go` and never truncate; aggregate tests run in `postgres.TestTx`.
- A route lands with `internal/contract/<domain>*_integration_test.go`; there is no OpenAPI document.
- The error envelope's `message` is English developer text.
- The Origin check compares `Origin` with `Host`, with no allow-list; Caddy and the Vite proxy keep `Host`.
- The flag key only obfuscates the country code; the server clock is the anti-cheat.

### Content

- A data change: edit `data/`, `make data`, read its CLDR diff and `make data-review`, commit.
- The CLDR diff only warns, as CLDR counts diaspora languages; the curator decides each.
- A fact round: `make content-export`, agents write `<CC>.json` replies into `DIR`, `make content-ingest`, `make data-review`, `make content-judge`.
- Rounds repeat over the codes `make content-count` lists.
- `make content-draft SPEND=1` runs only after the owner approves that batch's dry run.

### Release

- `make prod-ship VERSION=X.Y.Z DOMAIN=<host>` tags, waits for the images, pins, deploys `PROD_DIR` and polls health.
- `DRY_RUN=1` runs its checks and prints the changes. A failed stage prints how to resume by hand.

### Database

- Migrations are forward-only `.up.sql` files, each wrapped in `BEGIN; … COMMIT;`.
- Enumerations are `text` with a `CHECK`, never `ENUM`.
- Postgres holds only what play produces; the importer embeds the catalogue.
