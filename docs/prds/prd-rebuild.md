# PRD: What The Flag

What the game does and how it is built. [game-rules.md](../game-rules.md) states the rules; this file adds what they leave to the implementation.

## Solution

A visitor enters a name and starts a run at once. Questions follow one at a time and get harder.
A run lasts until the first wrong or late answer. Its score is the number of correct answers.

Every run is its own game with freshly drawn questions, and every run lands on the global all-time leaderboard.
A share sends the name, the score, a dare and a link; a friend who opens it starts a fresh run.
The server serves each question, starts its clock and checks every answer.
The interface speaks German and English and works on a phone first.

## Stack

| Area | Decision |
| --- | --- |
| Layout | Handbook Go + React row: `backend/`, `frontend/`, `database/`, `reverse-proxy/` |
| Backend | Go, standard `net/http` mux, `log/slog`, pgx v5, sqlc, golang-migrate |
| Database | PostgreSQL 19 |
| Frontend | Vite, React, TypeScript 7, Tailwind, TanStack Query, React Router, Zod |
| Edge | Caddy image with the SPA baked in; `/api/*` proxied to the backend on port 8080 |
| Look | A dark and a light theme by device setting, Archivo (D15, D16); [prd-ui-refinement.md](prd-ui-refinement.md) owns it |

## Data

- [data/SOURCES.md](../../data/SOURCES.md) lists the vendored sources and the curated files; [prd-quiz-knowledge.md](prd-quiz-knowledge.md) owns the dataset.
- The importer builds the embedded catalogue from them. A gate step fails when the committed output differs.
- The backend loads the catalogue into memory at start (D13). Postgres stores runs, their questions and answers as codes.
- Flag files carry an opaque flag key instead of the ISO code (D02).

## Domain modules

| Module | Owns |
| --- | --- |
| `country` | The in-memory catalogue: the quiz pool and its attributes in both languages |
| `quiz` | Runs, question generation, the clock, answer checking, the leaderboard |

- Both are pure cores; depguard keeps HTTP and database code out of them.
- The `quiz` core's ports are a repository, the leaderboards, the catalogue, a clock and a random source.
- A Postgres adapter implements the repository; an HTTP adapter maps routes to the core.
- Each use case writes in at most one transaction. Leaderboard reads, such as a run's global rank, run outside it.
- The leaderboards are read queries over runs, without tables of their own.

## Runs

- A run has a private, unguessable id, its only credential, and a public, unguessable share id (D18).
- An answer names the question's position and an option. The response reveals the correct option.
- A run whose open question has expired counts as ended everywhere. The next read or answer writes the timeout.
- Runs and their questions are kept; nothing is deleted automatically.
- No response carries a run id other than the requester's own.
- The API sends every label as `{"de": "…", "en": "…"}` (D04). The client shows one.
- The server remembers the last name and the personal best per player key (D14).
- The browser keeps only the locale and whether the install row is hidden.

## Sharing

- The share text holds the name, the score, a dare and the share link `/s/<shareId>`. It names no question, option or country.
- A known link-preview crawler on a share link gets a personal link preview: the sharer's name, score and target.
  Every other page keeps the fixed Open Graph tags of `index.html` and the static `og.png`.
- The share sheet, the story image and the link preview are in [prd-sharing.md](prd-sharing.md).
- `GET /api/shares/{id}` answers an unparsable, unknown, hidden or unfinished share alike, with 404 `share_not_found`.
- `fromShare` on a run start is a client claim. It feeds one statistic and changes no rule.

## Abuse protection and owner tools

- Run starts are rate limited per client address, generous enough for a school class behind one address, plus one global bucket.
- Leaderboard and share reads share one per-address bucket. The two preview routes take a separate preview bucket.
- The client key is the last `X-Forwarded-For` hop, IPv6 per /64 (D10). Each IPv6 /48 has four times the per-client limit.
- Client addresses live only in process memory.
- An answer within 300 ms counts as wrong. A determined bot with a lookup table can still post a high score.
- `make prod-hide RUN=<run or share id>` hides every run the player has at that moment. A later run is visible again.
- `make prod-stats` runs `database/stats.sql`: runs per day, share-start share, replay share, median score, fastest runs, where runs end, misses by question type and the question-quality queries.

## HTTP contract

All routes sit under `/api` and speak JSON. An error is `{"error": {"code", "message", "field"?}}` with a fitting status.
`message` is English developer text; clients map `code` to user text.
No route negotiates language or authenticates. State-changing requests must carry JSON and a matching `Origin` (D01).
The contract goldens in `backend/internal/contract/testdata/` pin every response shape (D05).

| Route | Purpose |
| --- | --- |
| `GET /health` | Liveness for the image healthcheck |
| `POST /runs` | Start a run from `{ name, fromShare? }`; returns `{ runId }`; rate limited |
| `GET /runs/{id}` | Run state: the current question without its answer, or the result with the global rank and the share id |
| `POST /runs/{id}/answers` | Answer the current question; returns correctness, the correct option and the score |
| `GET /leaderboard` | The global top 100 players; rate limited |
| `GET /me` | The requester's player: `{ lastName, best, worldRank, worldBest }` |
| `GET /shares/{id}` | `{ name, score }` of an ended, visible run; never reads or sets the player cookie; rate limited |
| `GET /shares/{id}/preview` | The link preview page a crawler gets for a share link; never reads or sets the player cookie; rate limited |
| `GET /shares/{id}/preview.png` | The link preview's 1200×630 image; never reads or sets the player cookie; rate limited |

## Frontend

| Route | Content |
| --- | --- |
| `/` | Name form that starts a fresh run |
| `/play/:runId` | The run, then its result |
| `/leaderboard` | The global list |
| `/s/:shareId` | The share page: the sharer's name, score and dare, then a start of a fresh run |
| `/credits` | The data sources and their licences |

- The language follows the browser, with a switch remembered on the device. A switch refetches nothing.
- [prd-ui-refinement.md](prd-ui-refinement.md) owns screens, interaction and copy.

## Operations

- Migrations are forward-only. A deploy applies them through a one-shot migrate service before the backend starts.
- A `vX.Y.Z` tag builds the release images; the README lists the deploy commands.
- The site runs as a beta. A public launch follows when `make prod-stats` shows that people replay and share.

## Out of Scope

- Accounts, logins, profiles, friends and duels. The player key recognises a returning browser without them.
- A word filter for names; the owner hides abusive runs.
- Third-party captchas, stored IP addresses, per-run flag URLs and client obfuscation.
- Monetisation and languages beyond German and English.
- An admin interface.

## Open items

Before the public launch:

- Imprint and privacy pages; the owner supplies their text.
- An offsite copy of the verified backups, which share the database's disk.
- A least-privilege database role for the backend, which connects as the superuser. It lands in the handbook templates first.
- Stable stored questions: [prd-quiz-knowledge.md](prd-quiz-knowledge.md) K5.

After the beta, on evidence:

- Self-hosted proof of work before a top-100 entry, if bots show up.
- A report button on leaderboard entries.
