# Programme: simple sharing and content follow-ups

Plans and their slugs:
- [plan-simple-sharing.md](plan-simple-sharing.md): `simple-sharing`;
- [plan-story-share-image.md](plan-story-share-image.md): `story-share-image`;
- [plan-installable-app.md](plan-installable-app.md): `installable-app`;
- [plan-generated-content.md](plan-generated-content.md): `generated-content`;
- [plan-did-you-know.md](plan-did-you-know.md): `did-you-know`;
- [plan-memory-hooks.md](plan-memory-hooks.md): `memory-hooks`.

The lead is the orchestrating session. A lane is one plan phase. It lives in `../what-the-flag-wt/w<wave>/<lane>/repo` on branch `lane/<lane>`.

## Waves

At most 2 lanes run at once, because the host has 2 vCPUs. Lanes within a wave share no file in their Context or What to build. They land in the listed order.

| Wave | Lanes | Gate notes |
| --- | --- | --- |
| 1 | ss1 (simple-sharing 1) | Migration 000008; D17 |
| 2 | ss2 (simple-sharing 2), mh1 (memory-hooks 1) | D18 |
| 3 | gc1 (generated-content 1) | D19 |
| 4 | story1 (story-share-image 1), gc2 | |
| 5 | inst1 (installable-app 1), gc3 | |
| 6 | gc4 | |
| 7 | inst2, gc5 | D20 |
| 8 | inst3, gc6 | |
| 9 | gc7 | No paid batch inside a criterion |
| 10 | dyk1 (did-you-know 1), gc8 | Owner gate: an accepted DE fact |
| 11 | mh2 | Owner gate: a written `hook.DE.flag` |
| 12 | dyk2 | Owner gate: an accepted `phrases.hu` |

- The glossary, `docs/redesign/*`, `prd-redesign.md` and `game-rules.md` change in many phases. Waves keep those phases in sequence.
- Every lane starts from the main tip at its wave's dispatch.
- The lead rebases, re-gates and lands. Lanes never rebase.

## File ownership

Each lane owns the files that its phase's Context and What to build name. A lane needing another file commits it separately as `<phase>: needs <file>`.

## Stores

Each lane uses its own database `wtf_<lane>` in the dev Postgres container `what-the-flag-dev-postgres-1`. The lead creates and migrates it before dispatch.

Every make call passes `POSTGRES_DB=wtf_<lane>` on the command line, because make's `.env` include overrides exported variables. Every gate runs under `flock /tmp/wtf-gate.lock`.

## Migrations

| Number | Lane |
| --- | --- |
| 000008 | ss1 (questions per run; drops quizzes) |

## Spend

`generated-content` drafts with a Claude model. Each `SPEND=1` batch runs only after the owner approves its dry-run token count. No acceptance criterion spends.

## Owner gates

Curated judgements are the owner's:
- dyk1 needs an accepted DE fact;
- mh2 needs a written `hook.DE.flag`;
- dyk2 needs an accepted `phrases.hu`.

The lead asks for each one when its wave comes up.

## Releases

- One release per landed wave that changes behaviour, deployed from `/opt/what-the-flag`.
- ss1 and ss2 ship together, because the share page completes the sharing change.

## Status

| Phase | Lane | Status | Note |
| --- | --- | --- | --- |
| simple-sharing 1 | ss1 | landed | a6cd4bd; migration 000008 |
| simple-sharing 2 | ss2 | running | |
| memory-hooks 1 | mh1 | landed | 08f941f |
| generated-content 1 | gc1 | waiting | wave 2 lands |
| story-share-image 1 | story1 | waiting | gc1 lands |
| generated-content 2 | gc2 | waiting | gc1 lands |
| installable-app 1 | inst1 | waiting | wave 4 lands |
| generated-content 3 | gc3 | waiting | wave 4 lands |
| generated-content 4 | gc4 | waiting | wave 5 lands |
| installable-app 2 | inst2 | waiting | wave 6 lands |
| generated-content 5 | gc5 | waiting | wave 6 lands |
| installable-app 3 | inst3 | waiting | wave 7 lands |
| generated-content 6 | gc6 | waiting | wave 7 lands |
| generated-content 7 | gc7 | waiting | wave 8 lands |
| did-you-know 1 | dyk1 | waiting | wave 9 lands; owner gate |
| generated-content 8 | gc8 | waiting | wave 9 lands |
| memory-hooks 2 | mh2 | waiting | wave 10 lands; owner gate |
| did-you-know 2 | dyk2 | waiting | wave 11 lands; owner gate |
