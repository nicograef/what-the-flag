import { defineMessages } from "@/lib/i18n/messages";

export const messages = defineMessages<{
  installRow: string;
  installHide: string;
  installSheetTitle: string;
  installSheetBody: string;
  installStep1: string;
  installStep2: string;
  installStep3: string;
}>({
  de: {
    installRow: "Als App installieren",
    installHide: "Ausblenden",
    installSheetTitle: "Zum Home-Bildschirm",
    installSheetBody:
      "Dann startet What The Flag wie eine App, ohne Browserleiste.",
    installStep1: "Öffne das Teilen-Menü des Browsers.",
    installStep2: "Wähle „Zum Home-Bildschirm“.",
    installStep3: "Tippe auf „Hinzufügen“.",
  },
  en: {
    installRow: "Install as an app",
    installHide: "Hide",
    installSheetTitle: "Add to Home Screen",
    installSheetBody:
      "What The Flag then opens like an app, without the browser bar.",
    installStep1: "Open the browser's share menu.",
    installStep2: 'Choose "Add to Home Screen".',
    installStep3: 'Tap "Add".',
  },
});
