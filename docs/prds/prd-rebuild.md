# PRD: What The Flag rebuild

## Problem Statement

What The Flag is a quiz about flags, countries and capitals for `what-the-flag.de`.
The old app was a duel game: nobody could play without an account and a second registered player.
Its timer ran in the browser, its flag URLs revealed the answer, and all text was English.

The owner wants a casual game that anyone plays within seconds and wants to play again.
It should spread through people sharing their score, without accounts, logins, friends lists or duels.

## Solution

A visitor enters a name and starts a run at once. Questions follow one after another, from easy to hard.
A run lasts until the first wrong or late answer. Its score is the number of correct answers.

Every run is its own game with freshly drawn questions, and every run lands on the global all-time leaderboard.
Sharing the result sends the player's name, the score, a daring line and a link: "Nico schafft 34 in Folge bei What The Flag. Und du?"
A friend who opens it starts a fresh run of their own.

The server serves one question at a time, starts its clock and checks every answer.
The interface speaks German and English, looks clean and minimal, and works on a phone first.

## User Stories

Visitor:

- As a visitor, I want to type any name and start at once, so that I play without signing up.
- As a visitor, I want easy questions first and harder ones later, so that I get into the game before it gets tough.
- As a visitor, I want questions about flags, capitals, continents, languages and currencies, so that the game stays varied.
- As a visitor, I want each question to run against a fair clock, so that nobody gains time by cheating.
- As a visitor, I want to see the correct answer when I miss, so that I learn from the mistake.
- As a visitor, I want to resume a run after a reload, so that a lost connection costs nothing.
- As a visitor, I want my score, my rank and my personal best, so that I know how I did.
- As a visitor, I want to play again with one tap, so that a new run starts at once.
- As a visitor, I want to share my name and score with a daring line, so that friends try to beat me.
- As a visitor, I want every run on one global leaderboard, so that I compare myself with everyone.
- As a visitor, I want the interface in German or English, so that I read country names in my language.

Owner:

- As the owner, I want no data kept beyond the chosen name, answers and times, so that the site holds no personal data.
- As the owner, I want rate limits and a minimum answer time, so that floods and naive bots fail.
- As the owner, I want to hide a player's runs from the leaderboards and share links with one command, given a run or a share link, so that I can remove abuse.
- As the owner, I want usage and anomaly statistics from one command, so that the beta shows whether the game works.
- As the owner, I want all country data checked in with sources and licences, so that nothing loads at runtime.
- As the owner, I want one command that rebuilds the dataset from the vendored sources, so that fixes are reproducible.
- As the owner, I want `make check` and CI to gate every change, so that it matches my handbook projects.
- As the owner, I want a tagged release to produce deployable images, so that deployment follows the handbook runbook.

## Implementation Decisions

### Approach

How a run holds its questions was weighed three ways:

| Approach | Effort | Risk | Pick |
| --- | --- | --- | --- |
| Generate every question at random when first served and store it with the run | Low | One stored row per served question | Yes |
| Store a seed and recompute questions on demand | Low | A data update changes old runs; the seed must never leak | No |
| Pre-generate a whole run at its start | Low | Many stored questions are never served | No |

Stored questions keep a reload on the same question and show which questions people miss.

### Stack

| Area | Decision |
| --- | --- |
| Layout | Handbook Go + React row: `backend/`, `frontend/`, `database/`, `reverse-proxy/` |
| Backend | Go, standard `net/http` mux, `log/slog`, pgx v5, sqlc, golang-migrate |
| Database | PostgreSQL 19. The handbook runs every backend on Postgres, so SQLite is out |
| Frontend | Vite, React, TypeScript 7, Tailwind, TanStack Query, React Router, Zod |
| Edge | Caddy image with the SPA baked in; `/api/*` proxied to the backend on port 8080 |
| Look | One dark game theme in navy and gold with the Baloo 2 typeface, set by [prd-redesign.md](prd-redesign.md) (D15, D16) |
| Languages | German and English UI. Repository files are English |
| Toolchain | Latest stable Go and the Active LTS Node at scaffold time, pinned as the handbook says |

### Data

| Need | Source | Licence |
| --- | --- | --- |
| Country, language and currency codes, English country names, regions, subregions | mledoze/countries, pinned commit | ODbL-1.0 |
| German country names; German and English language names; language status per territory | Unicode CLDR `de` and `en`, pinned release | Unicode-3.0 |
| German and English currency unit names and currency families | Curated in the repository | ODbL-1.0 |
| Regional, minority, creole and indigenous languages and the countries they are spoken in | Curated in the repository | ODbL-1.0 |
| Capital names in German and English; each country's German Wikipedia article | Wikidata SPARQL exports, checked in | CC0 |
| Fame: German Wikipedia user pageviews over 12 months | Wikimedia pageviews, pinned by end month | CC0 |
| Flags as 4:3 SVG | lipis/flag-icons v7.6.0 | MIT |

- The raw sources are committed unchanged. An importer command builds the generated files from them.
- A gate step fails when the generated files differ from the importer's output.
- A curated override file fixes what the sources get wrong: primary capitals, spellings, missing labels.
- The quiz pool holds 197 countries: the 193 UN members, Vatican City, Palestine, Kosovo and Taiwan.
- Each entry has a code, both names, a primary capital, a continent and subregion, official, regional and blocked languages, currencies, a fame tier, a flag key and its look-alikes.
- Every attribute value carries a German and an English label.
- The derived dataset is licensed ODbL-1.0; the code stays MIT. A notice file credits every source.
- The backend loads the dataset into memory at start. The database stores country codes and attribute values only.
- Flag files carry an opaque key instead of the ISO code. It hides the code from casual inspection.

### Domain modules

| Module | Owns |
| --- | --- |
| country | The in-memory catalogue: the quiz pool and its attributes in both languages |
| quiz | Runs, question generation, the clock, answer checking, the leaderboard |

- `quiz` and `country` are pure domain cores: they import neither HTTP nor database code. A lint rule enforces the boundary.
- The `quiz` core holds entities, rules and the run state machine. Its ports are a repository, the leaderboards, the catalogue, a clock and a random source.
- A Postgres adapter implements the repository; an HTTP adapter maps routes to the core.
- An application service runs each use case's writes in at most one transaction. Leaderboard reads, such as a run's global rank, run outside it.
- The leaderboards are read queries over runs. They have no tables of their own.

### Game rules

[game-rules.md](../game-rules.md) is the single source for the rules of questions, runs and the leaderboard.
The PRD adds what those rules leave to the implementation:

- A run has a private, unguessable id, which is its only credential, and a public, unguessable share id.
- An answer names the question's position and an option. The response reveals the correct option.
- A run whose open question has expired counts as ended everywhere, even before it is written. The next read or answer writes the timeout.
- Runs and their questions are kept; nothing is deleted automatically.
- No response carries a run id other than the requester's own.
- The API sends every label in both languages as `{"de": "…", "en": "…"}`. The client shows one.
- The name field says that the name appears publicly on the leaderboards.
- The server remembers the last name and the personal best per player key. The browser keeps only the locale and whether the install row is hidden.

### Sharing

- The result offers a share button: the system share sheet on phones, else a copy to the clipboard.
- The text names the player's name, the score, a dare and the share link `/s/<shareId>`, nothing that spoils a question.
- `index.html` carries fixed Open Graph tags and a static image, so a shared link shows a preview.
- The share sheet also offers a story image for Instagram and WhatsApp stories: a 1080×1920 PNG with the name, the score, the dare and the share link, drawn by the browser.
- The share link opens a share page: the sharer's name and score with a dare, or the start page's headline when the server names nobody. Its one button starts a fresh, independent run.

### Abuse protection

- Run starts are rate limited per client address, generous enough for a school class behind one address.
- Leaderboard and share reads are rate limited per client address as well, from one bucket.
- IPv6 addresses count per /64 network, and each /48 has four times that limit. A global cap per minute stops floods.
- Client addresses live only in process memory and are never stored.
- The owner hides every run of a player with `make prod-hide`, given a run id or a share id, and reads anomalies with `make prod-stats`.
- `make prod-stats` reports runs per day, the share-start share, the replay rate, the median score and the fastest runs.
- It also shows where runs end: ended runs by final position, and misses by question type.
- The PRD accepts that a determined bot with a lookup table can still post a high score.

### HTTP contract

All routes sit under `/api` and speak JSON. An error is `{"error": {"code", "message", "field"?}}` with a fitting status.
`message` is a short English text for developers. Clients map `code` to user text.
No route negotiates language. There is no authentication. State-changing requests must carry JSON and a matching `Origin`.

| Route | Purpose |
| --- | --- |
| `GET /health` | Liveness, used by the image healthcheck |
| `POST /runs` | Start a run with a name and whether it came from a share page; returns the run id; rate limited |
| `GET /runs/{id}` | Run state: the current question without its answer, or the result with the global rank and the share id |
| `POST /runs/{id}/answers` | Answer the current question; returns correctness, the correct option and the score |
| `GET /leaderboard` | The global top 100 players; rate limited |
| `GET /me` | The requester's player: the last name, the best score, and the world rank with its score |
| `GET /shares/{id}` | A share link's name and score of a finished, visible run, else 404; never reads or sets the player cookie; rate limited |

### Frontend

| Route | Content |
| --- | --- |
| `/` | Name form that starts a fresh run |
| `/play/:runId` | The run, then its result: score, the missed question, world rank, personal best, share, play again |
| `/leaderboard` | The global list |
| `/s/:shareId` | The share page: the sharer's name, score and dare, then a start of a fresh run |

- The navbar links to the leaderboard and holds the language switch.
- The language follows the browser, with a switch that is remembered on the device. It refetches nothing.
- Code is organised by feature, and components reach the server only through their feature's API functions.
- The layout is mobile first and usable with keyboard and screen reader.

### Operations

- The repository is scaffolded with the handbook's new-project guide; its `make check` and CI are the gate.
- The health endpoint, port, environment variable names and image names follow the handbook templates.
- Migrations are forward-only. A deploy applies them through a one-shot migrate service before the backend starts.
- The domain stays `what-the-flag.de`. A `vX.Y.Z` tag builds the release images.
- `v0.1.0` is the first release and goes to a silent beta with friends. A public launch follows when `make prod-stats` shows that people replay and share.

## Testing Decisions

- Tests follow the handbook's global test rule: the cheapest level that can fail for the defect.
- The domain core is tested without a database: an in-memory repository, a fixed clock and a fixed random source.
- Question generation tests pin the question rules for every attribute pair over many random draws on the real pool.
- Name rules are a pure function. A table pins length, characters and collapsing.
- The importer's test is the gate step that compares its output with the committed files; its validation enforces the pool invariants.
- The Postgres adapter and the leaderboard queries run against a real Postgres under the `integration` build tag.
- Leaderboard tests insert their own runs with scores no other test reaches, and assert only those.
- A contract suite pins the HTTP API with Go black-box HTTP tests on the real handler chain and a real Postgres.
- Strict decoding pins the wire shape. Every route lands with one happy path plus each route-specific error code.
- Contract tests may read and write the database to learn a question's correct option, pin a question, age a serving time or hide a run.
- Middleware rules and the rate limiter are tested in unit tests.
- Frontend tests render features with a real query client and a faked API client.
- A smoke script sends HTTP requests to the production stack behind the real edge.
- Prior art: the foundation's contract harness, `FakeApi` and `renderRoute()`.

## Out of Scope

- Accounts, logins, profiles, avatars, friends and duels. An anonymous player key recognises a returning browser without either.
- Features after the rebuild. Each has its own PRD in the [docs index](../README.md).
- A word filter for names; the owner hides abusive runs.
- Captchas from third parties, stored IP addresses, per-run flag URLs and client obfuscation.
- Monetisation and languages beyond German and English.
- Imprint and privacy pages. The owner supplies their text before the public launch.
- Provisioning the server and deploying. The handbook runbooks cover both.
- An admin interface.

## Further Notes

Later, each after the beta shows the need:

- Further attributes and question types: [prd-quiz-knowledge.md](prd-quiz-knowledge.md) and [prd-question-engine.md](prd-question-engine.md) rank them.
- Self-hosted proof of work before a global top-100 entry, if bots show up in the beta.
- A report button on leaderboard entries, and a Playwright browser test.

Before the public launch:

- An offsite copy of the verified backups; today they share the database's disk.
- A least-privilege database role for the backend, which today connects as the superuser. It lands in the handbook templates first.

Tuning after the beta, read off `make prod-stats`:

- The positions where harder question and fame tiers unlock, and the fame tiers' pageview-rank cut-offs, are guesses.
- mledoze does not tell official from widely used languages. The languages override fixes the wrong entries the beta reports.

Other notes:

- The game rules state that the data comes from open sources and implies no political position.
- Terms are defined in [UBIQUITOUS_LANGUAGE.md](../UBIQUITOUS_LANGUAGE.md).
