# PRD: Public launch

What stands between the beta and the public launch, and what follows on evidence.
The site runs as a beta. The public launch follows when `make prod-stats` shows that people replay and share.

## Before the launch

- Imprint and privacy pages; the owner supplies their text. `/credits` reserves their heading.
  The privacy page names the `wtf_player` cookie (D14).
- An offsite copy of the verified backups, which share the database's disk.
- A least-privilege database role for the backend, which connects as the superuser. It lands in the handbook templates first.
- Stable stored questions: one final database reset, then each stored question also stores its displayed texts, so a data edit never changes an old run.
  Until then, a data edit that removes a code also resets the database.
- A decision on a question report button.

## After the beta, on evidence

- Self-hosted proof of work before a top-100 entry, if bots show up. The 300 ms rule stops no bot with a lookup table.
- A report button on leaderboard entries.

## Not planned

- Accounts, logins, profiles, friends and duels. The player key recognises a returning browser without them.
- A word filter for names; the owner hides abusive runs.
- Third-party captchas, stored IP addresses, per-run flag URLs and client obfuscation.
- Monetisation, languages beyond German and English, and an admin interface.
