import { defineMessages } from "@/lib/i18n/messages";

/** The contact address for privacy requests, the same in both languages. */
export const contactEmail = "graef.nico@gmail.com";

interface PrivacySection {
  title: string;
  paragraphs: string[];
}

export const messages = defineMessages<{
  intro: string;
  contactLabel: string;
  sections: PrivacySection[];
}>({
  de: {
    intro:
      "What The Flag kommt ohne Konto, ohne Werbung und ohne Tracking aus. Hier steht, welche Daten trotzdem anfallen.",
    contactLabel: "Kontakt",
    sections: [
      {
        title: "Verantwortlich",
        paragraphs: [
          "Verantwortlich für diese Seite ist Nico Gräf. Fragen und Anträge zum Datenschutz gehen an die Adresse unter Kontakt.",
        ],
      },
      {
        title: "Aufruf der Seite",
        paragraphs: [
          "Der Server steht bei der netcup GmbH, Daimlerstraße 25, 76185 Karlsruhe. Um die Seite auszuliefern, verarbeitet er deine IP-Adresse.",
          "Die IP-Adresse begrenzt außerdem die Zahl der Anfragen pro Anschluss und schützt so vor Missbrauch. Sie bleibt dafür nur kurz im Arbeitsspeicher und steht in keiner Datenbank.",
          "Das Server-Protokoll hält je Anfrage Zeitpunkt, Methode, Pfad, Statuscode und Dauer fest. Schlägt eine Anfrage am Server fehl, steht dort auch die IP-Adresse. Das Protokoll ist auf wenige Megabyte begrenzt und überschreibt sich laufend.",
          "Rechtsgrundlage ist das berechtigte Interesse an einem sicheren und stabilen Betrieb (Art. 6 Abs. 1 lit. f DSGVO).",
        ],
      },
      {
        title: "Spiel und Rangliste",
        paragraphs: [
          "Wenn du spielst, speichert der Server den Namen, den du eingibst, deine Fragen und Antworten mit ihren Zeitpunkten, die Punktzahl und das Ende des Laufs.",
          "Name und Punktzahl erscheinen öffentlich in der Rangliste und auf Seiten, deren Link du teilst. Wähle deshalb einen Namen, der dich nicht erkennbar macht.",
          "Die Daten bleiben gespeichert, solange es die Rangliste gibt oder bis du die Löschung verlangst. Sicherungen der Datenbank werden nach spätestens 16 Tagen gelöscht.",
          "Rechtsgrundlage ist die Bereitstellung des Spiels, das du aufrufst (Art. 6 Abs. 1 lit. b DSGVO).",
        ],
      },
      {
        title: "Cookie",
        paragraphs: [
          "Beim ersten Lauf setzt der Server das Cookie „wtf_player“. Es enthält einen zufälligen Schlüssel und sonst nichts. Der Server speichert davon nur einen Hashwert.",
          "Das Cookie ordnet deine Läufe deinem Browser zu: für deinen Rekord und deinen Platz in der Rangliste. Es gilt 400 Tage ab deinem letzten Besuch, und Skripte können es nicht lesen.",
          "Es ist für diese Funktion unbedingt erforderlich und braucht deshalb keine Einwilligung (§ 25 Abs. 2 Nr. 2 TDDDG). Löschst du es, beginnst du als neue Spielerin oder neuer Spieler.",
        ],
      },
      {
        title: "Speicher im Browser",
        paragraphs: [
          "Dein Browser merkt sich die gewählte Sprache und ob du den Installationshinweis ausgeblendet hast. Für den schnellen Start legt er außerdem die Dateien der App ab.",
          "Diese Daten bleiben auf deinem Gerät und werden nicht an den Server gesendet.",
        ],
      },
      {
        title: "Teilen und Links",
        paragraphs: [
          "Teilen öffnet das Teilen-Menü deines Geräts. Bild, Text und Link gehen an die App, die du dort auswählst; für sie gelten deren Regeln.",
          "Die Seite bindet keine Inhalte Dritter ein: keine Analyse, keine Werbung, keine externen Schriften. Links zu anderen Seiten übertragen erst beim Anklicken Daten dorthin.",
        ],
      },
      {
        title: "Deine Rechte",
        paragraphs: [
          "Du hast das Recht auf Auskunft, Berichtigung, Löschung, Einschränkung der Verarbeitung, Datenübertragbarkeit und Widerspruch.",
          "Schreib dafür an die Adresse unter Kontakt und nenne Namen und Punktzahl oder einen geteilten Link, damit sich dein Lauf finden lässt.",
          "Du kannst dich außerdem bei einer Datenschutz-Aufsichtsbehörde beschweren, etwa an deinem Wohnort.",
        ],
      },
    ],
  },
  en: {
    intro:
      "What The Flag works without an account, without ads and without tracking. This page says which data it still handles.",
    contactLabel: "Contact",
    sections: [
      {
        title: "Controller",
        paragraphs: [
          "Nico Gräf is responsible for this site. Privacy questions and requests go to the address under Contact.",
        ],
      },
      {
        title: "Visiting the site",
        paragraphs: [
          "The server is hosted by netcup GmbH, Daimlerstraße 25, 76185 Karlsruhe, Germany. It processes your IP address to deliver the site.",
          "The IP address also limits the number of requests per connection, which protects against abuse. For that it stays in memory for a short time and is written to no database.",
          "The server log records the time, method, path, status code and duration of each request. If a request fails on the server, the entry also holds the IP address. The log is capped at a few megabytes and overwrites itself.",
          "The legal basis is the legitimate interest in a secure and stable service (Art. 6(1)(f) GDPR).",
        ],
      },
      {
        title: "Game and leaderboard",
        paragraphs: [
          "When you play, the server stores the name you enter, your questions and answers with their times, the score and how the run ended.",
          "Name and score appear publicly on the leaderboard and on pages whose link you share. So choose a name that does not identify you.",
          "The data stays stored as long as the leaderboard exists or until you ask for deletion. Database backups are deleted within 16 days.",
          "The legal basis is providing the game you open (Art. 6(1)(b) GDPR).",
        ],
      },
      {
        title: "Cookie",
        paragraphs: [
          "On your first run the server sets the cookie “wtf_player”. It holds a random key and nothing else. The server stores only a hash of it.",
          "The cookie links your runs to your browser: for your record and your place on the leaderboard. It lasts 400 days from your last visit, and scripts cannot read it.",
          "It is strictly necessary for this feature and therefore needs no consent (Section 25(2) no. 2 TDDDG). If you delete it, you start as a new player.",
        ],
      },
      {
        title: "Browser storage",
        paragraphs: [
          "Your browser remembers the chosen language and whether you hid the install hint. For a fast start it also keeps the app's files.",
          "This data stays on your device and is not sent to the server.",
        ],
      },
      {
        title: "Sharing and links",
        paragraphs: [
          "Sharing opens your device's share menu. Image, text and link go to the app you pick there; its rules apply.",
          "The site embeds no third-party content: no analytics, no ads, no external fonts. Links to other sites send data there only when you follow them.",
        ],
      },
      {
        title: "Your rights",
        paragraphs: [
          "You have the right to access, rectification, erasure, restriction of processing, data portability and objection.",
          "Write to the address under Contact and name your name and score or a shared link, so your run can be found.",
          "You may also complain to a data protection authority, for example where you live.",
        ],
      },
    ],
  },
});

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

interface DataSource {
  name: string;
  url: string;
  licence: string;
  provides: string;
}

function sources(
  provides: Record<(typeof dataSources)[number]["name"], string>,
): DataSource[] {
  return dataSources.map(({ name, url, licence }) => ({
    name,
    url,
    licence,
    provides: provides[name],
  }));
}

export const creditsMessages = defineMessages({
  de: {
    creditsIntro:
      "What The Flag baut auf offenen Daten auf. Danke an alle, die sie pflegen.",
    sourcesTitle: "Quellen",
    licenceTitle: "Lizenz",
    licenceText:
      "Die Spieldaten stehen unter der ODbL 1.0, die Wörter aus Wiktionary unter CC BY-SA 4.0, der Code unter der MIT-Lizenz.",
    noticeLink: "Alle Angaben im Detail",
    sources: sources({
      "mledoze/countries": "Länderdaten",
      Wikidata: "Hauptstädte und Geografie",
      "Unicode CLDR": "Namen von Ländern und Sprachen",
      Wikipedia: "Fakten",
      Wiktionary: "Wörter",
      "flag-icons": "Flaggen",
    }),
  },
  en: {
    creditsIntro:
      "What The Flag is built on open data. Thanks to everyone who maintains it.",
    sourcesTitle: "Sources",
    licenceTitle: "Licence",
    licenceText:
      "The game data is under the ODbL 1.0, the words from Wiktionary under CC BY-SA 4.0, the code under the MIT licence.",
    noticeLink: "All details",
    sources: sources({
      "mledoze/countries": "Country data",
      Wikidata: "Capitals and geography",
      "Unicode CLDR": "Names of countries and languages",
      Wikipedia: "Facts",
      Wiktionary: "Words",
      "flag-icons": "Flags",
    }),
  },
});
