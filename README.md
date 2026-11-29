# What The Flag

An endless quiz about flags, countries and capitals, in German and English.
Enter a name, answer until the first miss, and land on the leaderboard.
[docs/game-rules.md](docs/game-rules.md) states the rules.

## Quick start

The repository follows the handbook's [new-project guide](https://github.com/nicograef/handbook/blob/main/guides/new-project.md), Go + React row.
Copy `.env.example` to `.env` and set a password.
`make db`, `make db-migrate`, `make be` and `make fe` start the local stack; `make check` runs CI's gate.
[AGENTS.md](AGENTS.md) describes the project, and `make help` lists every target.

## Deploy

The server follows the handbook's [deploy guide](https://github.com/nicograef/handbook/blob/main/guides/deploy.md) and [backup and restore guide](https://github.com/nicograef/handbook/blob/main/guides/backup-restore.md).
`make prod-ship VERSION=X.Y.Z DOMAIN=what-the-flag.de` releases and deploys from `PROD_DIR` (default `/opt/what-the-flag`).
`make help` lists the single production steps.

## Licence

Code: MIT (`LICENSE`). Data: ODbL-1.0 (`data/LICENSE`). Credits: `NOTICE`.
