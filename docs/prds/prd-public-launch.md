# PRD: Public launch

The site runs as a beta. The public launch follows when `make prod-stats` shows that people replay and share.
Open before it:

- Imprint and privacy pages, with the owner's text. `/credits` reserves their heading; the privacy page names the `wtf_player` cookie.
- An offsite copy of the verified backups, which share the database's disk.
- A least-privilege database role for the backend, landing in the handbook templates first.
- Stable stored questions: one final database reset, then each stored question also stores its displayed texts.
  Until then, a data edit that removes a code also resets the database.
- A question report button, revisited before the launch.

After the beta, on evidence:

- Proof of work before a top-100 entry, if bots appear.
- A report button on leaderboard entries.

Unverified, device checks before the launch:

- Whether iOS copies Safari's cookies into a home-screen app at install; else the installed app starts as a new player (D14).
- Whether iOS 18+ drops the shared file when `text` is set (WebKit bug 251500).
- Which Android targets use the text as the image caption.
