import { defineMessages } from "@/lib/i18n/messages";

export const messages = defineMessages<{
  challengedBy: (name: string) => string;
  inARow: string;
  target: (n: number) => string;
  sharedScore: string;
  yourTarget: string;
}>({
  de: {
    challengedBy: (name) => `${name} fordert dich heraus`,
    inARow: "in Folge",
    target: (n) => `Eigenes Spiel, gleiche Regeln. Schaffst du ${n}?`,
    sharedScore: "Geschafft",
    yourTarget: "Dein Ziel",
  },
  en: {
    challengedBy: (name) => `${name} challenges you`,
    inARow: "in a row",
    target: (n) => `Your own game, same rules. Can you get ${n}?`,
    sharedScore: "Reached",
    yourTarget: "Your target",
  },
});
