import { defineMessages } from "@/lib/i18n/messages";

export const messages = defineMessages<{
  subWorld: string;
  rank: (n: number) => string;
  youSuffix: string;
  pinnedYou: string;
  empty: string;
}>({
  de: {
    subWorld: "Bestes Spiel je Spieler, aller Zeiten",
    rank: (n) => `Platz ${n}`,
    youSuffix: "(du)",
    pinnedYou: "Du",
    empty: "Noch niemand auf der Liste. Spiel eine Runde und steh ganz oben.",
  },
  en: {
    subWorld: "Each player's best game, all time",
    rank: (n) => `Rank ${n}`,
    youSuffix: "(you)",
    pinnedYou: "You",
    empty:
      "Nobody is on the leaderboard yet. Start a quiz and take the top spot.",
  },
});
