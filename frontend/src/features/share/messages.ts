import { defineMessages } from "@/lib/i18n/messages";

export const messages = defineMessages<{
  sharedScore: string;
  yourTarget: string;
}>({
  de: {
    sharedScore: "Geschafft",
    yourTarget: "Dein Ziel",
  },
  en: {
    sharedScore: "Reached",
    yourTarget: "Your target",
  },
});
