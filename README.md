# What The Flag

An endless quiz about flags, countries and capitals, in German and English.
Enter a name, answer until the first miss, and land on the leaderboard.
[docs/game-rules.md](docs/game-rules.md) states the rules.

## Quick start

The repository follows the handbook's [new-project guide](https://github.com/nicograef/handbook/blob/main/guides/new-project.md), Go + React row.
Copy `.env.example` to `.env` and set a password.
`make db`, `make db-migrate`, `make be` and `make fe` start the local stack; `make check` runs CI's gate.
[AGENTS.md](AGENTS.md#make-targets) describes the targets, and `make help` lists every one.

## Deploy

The server follows the handbook's [deploy guide](https://github.com/nicograef/handbook/blob/main/guides/deploy.md) and [backup and restore guide](https://github.com/nicograef/handbook/blob/main/guides/backup-restore.md).
`make prod-release VERSION=X.Y.Z` tags a main commit whose CI passed, and the tag builds the images.
`docker-compose.prod.yml` pins one tag for all three images.
`make prod-ship VERSION=X.Y.Z DOMAIN=what-the-flag.de` runs the release, the pin and the deploy from `PROD_DIR` (default `/opt/what-the-flag`) in one go.

| Command | Does |
| --- | --- |
| `DOMAIN=what-the-flag.de make prod-deploy` | Refuses a downgrade, backs up, pulls the pinned images, migrates, starts the stack and polls its health and HTTPS |
| `make prod-migrate ARGS=version` | Prints the production migration version; without `ARGS` it applies pending migrations |
| `make prod-stats` | Prints the owner statistics |
| `make prod-hide RUN=<run or share id>` | Hides every run of that run's player from every leaderboard and share link |

## Licence

Code: MIT (`LICENSE`). Data: ODbL-1.0 (`data/LICENSE`). Credits: `NOTICE`.
