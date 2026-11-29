import { defineMessages } from "@/lib/i18n/messages";

/** The data sources of NOTICE; names, links and licences read the same in both languages. */
const dataSources = [
  {
    name: "mledoze/countries",
    url: "https://github.com/mledoze/countries",
    licence: "ODbL 1.0",
  },
  { name: "Wikidata", url: "https://www.wikidata.org", licence: "CC0 1.0" },
  {
    name: "Unicode CLDR",
    url: "https://github.com/unicode-org/cldr-json",
    licence: "Unicode 3.0",
  },
  {
    name: "Wikipedia",
    url: "https://www.wikipedia.org",
    licence: "CC BY-SA 4.0",
  },
  {
    name: "Wiktionary",
    url: "https://en.wiktionary.org",
    licence: "CC BY-SA 4.0",
  },
  {
    name: "flag-icons",
    url: "https://github.com/lipis/flag-icons",
    licence: "MIT",
  },
] as const;

export interface DataSource {
  name: string;
  url: string;
  licence: string;
  provides: string;
}

function sources(
  provides: Record<(typeof dataSources)[number]["name"], string>,
): DataSource[] {
  return dataSources.map((s) => ({ ...s, provides: provides[s.name] }));
}

export const messages = defineMessages({
  de: {
    brand: "What The Flag",
    leaderboard: "Rangliste",
    switchLocale: "English",
    switchLocaleShort: "EN",
    owner: "Nico Gräf",
    creditsLink: "Daten & Lizenzen",
    creditsIntro:
      "What The Flag baut auf offenen Daten auf. Danke an alle, die sie pflegen.",
    sourcesTitle: "Quellen",
    licenceTitle: "Lizenz",
    licenceText:
      "Die Spieldaten stehen unter der ODbL 1.0, der Code unter der MIT-Lizenz.",
    noticeLink: "Alle Angaben im Detail",
    legalTitle: "Impressum und Datenschutz",
    sources: sources({
      "mledoze/countries": "Länderdaten",
      Wikidata: "Hauptstädte und Geografie",
      "Unicode CLDR": "Namen von Ländern und Sprachen",
      Wikipedia: "Fakten",
      Wiktionary: "Wörter",
      "flag-icons": "Flaggen",
    }),
    notFound: "Diese Seite gibt es nicht.",
    backHome: "Zur Startseite",
    loading: "Wird geladen …",
    retry: "Erneut versuchen",
    close: "Schließen",
  },
  en: {
    brand: "What The Flag",
    leaderboard: "Leaderboard",
    switchLocale: "Deutsch",
    switchLocaleShort: "DE",
    owner: "Nico Gräf",
    creditsLink: "Data & licences",
    creditsIntro:
      "What The Flag is built on open data. Thanks to everyone who maintains it.",
    sourcesTitle: "Sources",
    licenceTitle: "Licence",
    licenceText:
      "The game data is under the ODbL 1.0, the code under the MIT licence.",
    noticeLink: "All details",
    legalTitle: "Imprint and privacy",
    sources: sources({
      "mledoze/countries": "Country data",
      Wikidata: "Capitals and geography",
      "Unicode CLDR": "Names of countries and languages",
      Wikipedia: "Facts",
      Wiktionary: "Words",
      "flag-icons": "Flags",
    }),
    notFound: "This page does not exist.",
    backHome: "Back to home",
    loading: "Loading …",
    retry: "Try again",
    close: "Close",
  },
});
