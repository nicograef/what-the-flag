import { defineMessages } from "@/lib/i18n/messages";

export const messages = defineMessages<{
  yourRecord: string;
  yourRank: string;
  youSuffix: string;
  empty: string;
}>({
  de: {
    yourRecord: "Dein Rekord",
    yourRank: "Dein Platz",
    youSuffix: "(du)",
    empty: "Noch niemand auf der Liste. Spiel eine Runde und steh ganz oben.",
  },
  en: {
    yourRecord: "Your record",
    yourRank: "Your rank",
    youSuffix: "(you)",
    empty:
      "Nobody is on the leaderboard yet. Start a quiz and take the top spot.",
  },
});
