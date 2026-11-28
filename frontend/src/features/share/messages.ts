import { defineMessages } from "@/lib/i18n/messages";

export const messages = defineMessages<{
  challengedBy: (name: string) => string;
  inARow: string;
  target: (n: number) => string;
}>({
  de: {
    challengedBy: (name) => `${name} fordert dich heraus`,
    inARow: "in Folge",
    target: (n) => `Eigenes Spiel, gleiche Regeln. Schaffst du ${n}?`,
  },
  en: {
    challengedBy: (name) => `${name} challenges you`,
    inARow: "in a row",
    target: (n) => `Your own game, same rules. Can you get ${n}?`,
  },
});
