# Agents

What The Flag is an endless quiz about flags, countries and capitals for `what-the-flag.de`, with a public leaderboard and no accounts.
A Go backend on Postgres serves a React SPA through a Caddy edge.

- Game rules: [docs/game-rules.md](docs/game-rules.md).
- What is still to build: [docs/prds/prd-public-launch.md](docs/prds/prd-public-launch.md) and [docs/prds/prd-question-roadmap.md](docs/prds/prd-question-roadmap.md).
- Domain terms: [docs/UBIQUITOUS_LANGUAGE.md](docs/UBIQUITOUS_LANGUAGE.md).
- Architecture decisions: [docs/decisions.md](docs/decisions.md).

## Make targets

| Target | Does |
| --- | --- |
| `make db` | Starts the Postgres container |
| `make db-migrate` | Applies pending migrations to the `make db` database |
| `make be` | Starts the backend on :8080 |
| `make fe` | Starts the Vite dev server, which proxies `/api` to :8080 |
| `make check` | Runs the steps of CI's backend and frontend jobs |
| `make be-integration` | Runs CI's integration tests against the `make db` database |
| `make content-judge` | Stamps judgements into a curated file: `STATUS=accepted\|rejected\|edited IDS=<id or glob>` |
| `make content-draft` | Dry-runs a fact draft batch, printing its calls and their tokens: `SCOPE=<country codes>` |
| `make content-export` | Writes each fact draft call's request for Claude Code agents: `SCOPE=<country codes> DIR=<path>`; `REDRAFT=1` re-asks unchanged countries |
| `make content-ingest` | Runs the agents' `<CC>.json` replies in `DIR` through the batch checks: `SCOPE=<country codes> DIR=<path>`, `REDRAFT` as exported |
| `make content-count` | Prints each pool country's shipped facts, fewest first, and the codes below `MIN` (default 3) |
| `make e2e` | Runs CI's e2e job: builds the production stack, serves it with local TLS and runs `scripts/smoke.sh` |
| `make help` | Lists every target, the production ones included |

## Layout

| Path | Holds |
| --- | --- |
| `backend/` | The Go module: `cmd/` binaries, `internal/` domains, sqlc config and queries |
| `frontend/` | The React SPA |
| `database/` | Migrations, `stats.sql` and the `migrate` image |
| `reverse-proxy/` | The Caddyfile and the edge image, which bakes in the SPA |
| `data/` | Vendored country sources, curated data files, generated content and the data licence |
| `scripts/` | Deploy, backup, e2e stack, smoke and data-fetch scripts |
| `docs/` | Game rules, glossary, decisions and the PRDs of open scope |

## Rules

### Language

- The UI speaks German and English. Repository files are English.
- UI strings live only in a `messages.ts` built with `defineMessages`: a feature's, or `src/app/messages.ts`.
- The link preview's strings live in `backend/internal/preview`.
  Its dare, "in a row" and target repeat the share feature's strings; a rewording touches both.
- A feature maps its own error codes there. Generic codes map in `src/lib/i18n/error-messages.ts`.

### Frontend

- Code lives in `features/<name>/`. File names are kebab-case.
- Components reach the server only through feature API functions over `ApiClient`.
- Feature tests fake the server only via `FakeApi` and `renderRoute()`.
- Visual changes have no snapshot tests. The screenshot harness shoots every screen in both themes:
  `node scripts/shoot-screens.cjs <out-dir> [ids…]` in `frontend/` writes to `/tmp/wtf-ui/<out-dir>`.
  It needs Playwright on `NODE_PATH` and a Chromium with its system libraries and fonts.
- `frontend/scripts/script-sample.html`, served with a build, shows one word per script; a missing glyph shows as a box.

### Backend

- A domain (`quiz`, `country`) is a pure core in `internal/<domain>/`; its adapters, where it has any, sit in `internal/<domain>/postgres` and `internal/<domain>/httpapi`.
  A `depguard` rule in `backend/.golangci.yml` keeps HTTP and database imports out of every domain core; a new domain joins its file list.
- `internal/content` is pure; only the importer, the review dump and the draft tool import it. Only the draft tool imports the Anthropic SDK.
- `internal/preview` is pure; only the quiz HTTP adapter and the wiring import it.
- `internal/health` is infrastructure, not a domain: its handler serves `GET /api/health` over a database `Pinger`.
- Wiring lives in `internal/app/app.go`.
- Each domain with tables has one sqlc block and `sqlc/queries/<domain>.sql`. Generated code is regenerated, never edited.
- A store that opens transactions takes `DB` (`DBTX` plus `Begin`); a read-only store such as Leaderboards takes `db.DBTX`.
- Integration tests carry the `integration` tag, are named `*_integration_test.go` and never truncate.
- A route lands with `internal/contract/<domain>_integration_test.go`.
- The error envelope's `message` is English developer text.

### Content

- A data change: edit `data/`, `make data`, read its CLDR diff and `make data-review`, commit.
- The CLDR diff only warns, as CLDR counts diaspora languages; the curator decides each.
- A fact round: `make content-export`, agents write `<CC>.json` replies into `DIR`, `make content-ingest`, `make data-review`, `make content-judge`.
- Rounds repeat over the codes `make content-count` lists.
- `make content-draft SPEND=1` runs only after the owner approves that batch's dry run; this file grants no standing spend approval.

### Release

- `make prod-ship VERSION=X.Y.Z DOMAIN=<host>` tags, waits for the images, pins, deploys `PROD_DIR` and polls health.
- `DRY_RUN=1` runs its checks and prints the changes. A failed stage prints how to resume by hand.

### Database

- Migrations are forward-only `.up.sql` files, each wrapped in `BEGIN; … COMMIT;`.
- Enumerations are `text` with a `CHECK`, never `ENUM`.
