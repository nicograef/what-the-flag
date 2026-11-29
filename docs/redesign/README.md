# Design handoff ("A+")

The design reference of the shipped UI. [prd-redesign.md](../prds/prd-redesign.md) states its behaviour.

| File | Holds |
| --- | --- |
| [screens.md](screens.md) | Every screen with its screenshot and numbered specs |
| [design-system.md](design-system.md) | Tokens, type, layout, components, timings, motion, accessibility |
| [copy.md](copy.md) | Every UI string in German and English |
| `screens/*.png` | Screenshots of the final design, 2× |

- Where a screenshot differs from the specs, the specs win; `screens.md` names the differences.
- Names, scores and ranks in the screenshots are sample data. Flags are CSS stripes standing in for the flag-icons SVGs.
- Facts on the screens (Djenné, Thimphu, the Hungarian words) are examples. They ship only as judged items.

## Where the pieces live

| Piece | Place |
| --- | --- |
| Tokens and font | `frontend/src/index.css`, `@fontsource-variable/baloo-2` |
| `color-scheme: dark` and `theme-color` | `frontend/index.html` |
| `Button`, `HoldButton`, `Sheet`, `Banner`, `EmptyState` | `frontend/src/components/ui/` |
| `AnswerOption`, `NotPill`, `StreakPill`, `GapPill`, `TimerBar`, `Toast`, `LearningCard`, `DidYouKnowCard`, share sheet, story row | `frontend/src/features/play/` |
| Reveal flow, commit latch, answer retry, resume flag | `frontend/src/features/play/use-run.ts`; reveal durations in `play-page.tsx` |
| `Podium`, `RankRow` | `frontend/src/features/leaderboard/leaderboard-page.tsx` |
| `SharePage`, `Medallion` | `frontend/src/features/share/share-page.tsx` |
| `InstallRow` and the iOS sheet | `frontend/src/features/install/` |
| Header per route, credit line, no header while playing | `frontend/src/app/layout.tsx`, `navbar.tsx`, `footer.tsx` |
