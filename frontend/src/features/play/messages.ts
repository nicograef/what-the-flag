import type { Kind } from "@/components/ui/glyphs";
import type { QuestionType } from "@/features/play/api";
import type { AnswerKind, NotType } from "@/features/play/kinds";
import { ApiError } from "@/lib/api";
import { errorMessage } from "@/lib/i18n/error-messages";
import type { Locale } from "@/lib/i18n/locale";
import { defineMessages } from "@/lib/i18n/messages";

/** The values a learning sentence fills in; see copy.md, Learning sentences. */
interface SentenceVars {
  target: string;
  chosen: string;
  correct: string;
  pick: string;
  prompt: string;
  spokenIn: string;
  region: string;
  neighbours: string;
  currencies: string;
  languages: string;
}

export const messages = defineMessages<{
  headline: string;
  rule1: string;
  rule2: string;
  rule3: string;
  yourRecord: string;
  worldRankMeta: (rank: number) => string;
  play: string;
  nameLabel: string;
  namePublic: string;
  namePlaceholder: string;
  changeName: string;
  playingAs: (name: string) => string;
  holdHintStart: string;
  holdToStart: string;
  start: string;
  holdToAccept: string;
  accept: string;
  answerHow: string;
  questions: Record<QuestionType, string>;
  /** The visible ask: one word for the answer's kind. */
  ask: Record<AnswerKind, string>;
  /** A NOT question's ask: the pill, then the rest around the prompt's label. */
  notAsk: Record<NotType, { pill: string; rest: (prompt: string) => string }>;
  /** Accessible names of the kind glyphs; `n` picks the plural where a fact lists several. */
  kinds: Record<Kind, (n: number) => string>;
  flag: string;
  flagOption: (n: number) => string;
  timeLeft: string;
  seconds: (s: number) => string;
  correct: string;
  wrong: string;
  timedOut: string;
  tooFast: string;
  tooFastShort: string;
  record: string;
  streak: (n: number) => string;
  resultSoon: string;
  nextSoon: string;
  toastRecord: string;
  resumed: string;
  offline: string;
  offlineRetry: string;
  sending: string;
  correctAnswer: string;
  yourAnswer: string;
  learnTitle: string;
  learnCorrect: string;
  learnPick: string;
  factCapital: string;
  factRegion: string;
  factLanguages: (n: number) => string;
  factCurrencies: (n: number) => string;
  factCallingCode: string;
  factNeighbours: (n: number) => string;
  learnTimeout: string;
  learnTooFast: string;
  /** One learning sentence per type id; `pick` is null where the pick is a country or a flag. */
  sentences: Record<
    QuestionType,
    {
      pick: ((v: SentenceVars) => string) | null;
      target: (v: SentenceVars) => string;
    }
  >;
  headFirst: string;
  headRecord: string;
  headTied: string;
  headNearMiss: string;
  headTimeout: string;
  headOver: string;
  scoreLine: string;
  scoreWorldRank: (rank: number) => string;
  scoreBestRank: (rank: number) => string;
  recordLine: (old: number) => string;
  gapToRecord: (n: number) => string;
  dykTitle: string;
  source: (source: string) => string;
  phrasesTitle: (country: string) => string;
  phraseHello: string;
  phraseThanks: string;
  phraseBye: string;
  phraseYes: string;
  phraseNo: string;
  phrasesLanguage: (language: string) => string;
  playAgain: string;
  shareRun: (n: number) => string;
  shareRecord: string;
  sheetTitle: string;
  sheetBody: string;
  shareNative: string;
  copy: string;
  copied: string;
  shareText: (name: string, n: number, url: string) => string;
  storyShare: string;
  storySave: string;
  storyAlt: (name: string, n: number) => string;
  errors: Record<
    "invalid_name" | "run_not_found" | "not_current_question",
    string
  >;
}>({
  de: {
    headline: "Wie weit kommst du?",
    rule1: "15 Sekunden pro Frage",
    rule2: "Alle 5 Fragen wird es schwerer",
    rule3: "Ein Fehler und es ist vorbei",
    yourRecord: "Dein Rekord",
    worldRankMeta: (rank) => `Dein bester Platz: ${rank} weltweit`,
    play: "Spielen",
    nameLabel: "Dein Name",
    namePublic: "Erscheint öffentlich in der Rangliste.",
    namePlaceholder: "z. B. Kim",
    changeName: "Name ändern",
    playingAs: (name) => `als ${name}`,
    holdHintStart: "So antwortest du auch: halten, bis der Balken voll ist.",
    holdToStart: "Halten zum Starten",
    start: "Starten",
    holdToAccept: "Halten zum Annehmen",
    accept: "Annehmen",
    answerHow: "Auf dem Touchscreen halten, sonst klicken oder Enter drücken.",
    questions: {
      flag_name: "Welches Land hat diese Flagge?",
      name_flag: "Welche Flagge hat dieses Land?",
      name_region: "Auf welchem Kontinent liegt dieses Land?",
      name_capital: "Was ist die Hauptstadt dieses Landes?",
      capital_name: "Von welchem Land ist das die Hauptstadt?",
      flag_region: "Auf welchem Kontinent liegt das Land mit dieser Flagge?",
      name_currency: "Welche Währung gilt in diesem Land?",
      flag_capital: "Was ist die Hauptstadt des Landes mit dieser Flagge?",
      capital_flag: "Welche Flagge hat das Land mit dieser Hauptstadt?",
      name_language: "Welche Sprache ist in diesem Land Amtssprache?",
      capital_region: "Auf welchem Kontinent liegt diese Hauptstadt?",
      flag_currency: "Welche Währung gilt im Land mit dieser Flagge?",
      flag_language:
        "Welche Sprache ist im Land mit dieser Flagge Amtssprache?",
      capital_currency: "Welche Währung gilt im Land mit dieser Hauptstadt?",
      capital_language:
        "Welche Sprache ist im Land mit dieser Hauptstadt Amtssprache?",
      regional_language_name: "In welchem Land wird diese Sprache gesprochen?",
      name_calling_code: "Welche Landesvorwahl hat dieses Land?",
      calling_code_name:
        "Aus welchem Land kommt ein Anruf mit dieser Landesvorwahl?",
      region_not_name: "Welches Land liegt NICHT auf diesem Kontinent?",
      name_neighbour: "Welches Land grenzt an dieses Land?",
      name_not_neighbour: "Welches Land grenzt NICHT an dieses Land?",
      capital_neighbour:
        "Welches Land grenzt an das Land mit dieser Hauptstadt?",
      capital_not_neighbour:
        "Welches Land grenzt NICHT an das Land mit dieser Hauptstadt?",
      calling_code_capital:
        "Welche Hauptstadt hat das Land mit dieser Landesvorwahl?",
      calling_code_neighbour:
        "Welches Land grenzt an das Land mit dieser Landesvorwahl?",
      calling_code_not_neighbour:
        "Welches Land grenzt NICHT an das Land mit dieser Landesvorwahl?",
      currency_name: "In welchem Land zahlt man mit dieser Währung?",
      currency_not_name: "In welchem Land zahlt man NICHT mit dieser Währung?",
      name_not_language: "Welche Sprache ist NICHT Amtssprache dieses Landes?",
    },
    ask: {
      flag: "Flagge?",
      name: "Land?",
      capital: "Hauptstadt?",
      region: "Kontinent?",
      currency: "Währung?",
      language: "Amtssprache?",
      calling_code: "Vorwahl?",
      neighbour: "Nachbar?",
    },
    notAsk: {
      name_not_neighbour: { pill: "KEIN", rest: () => "Nachbar?" },
      capital_not_neighbour: { pill: "KEIN", rest: () => "Nachbar?" },
      calling_code_not_neighbour: { pill: "KEIN", rest: () => "Nachbar?" },
      name_not_language: { pill: "KEINE", rest: () => "Amtssprache?" },
      currency_not_name: { pill: "KEIN", rest: (prompt) => `${prompt}-Land?` },
      region_not_name: { pill: "NICHT", rest: (prompt) => `in ${prompt}?` },
    },
    kinds: {
      flag: () => "Flagge",
      name: () => "Land",
      capital: () => "Hauptstadt",
      region: () => "Kontinent",
      currency: (n) => (n === 1 ? "Währung" : "Währungen"),
      language: (n) => (n === 1 ? "Amtssprache" : "Amtssprachen"),
      regional_language: () => "Sprache",
      calling_code: () => "Landesvorwahl",
      neighbour: (n) => (n === 1 ? "Nachbarland" : "Nachbarländer"),
    },
    flag: "Flagge",
    flagOption: (n) => `Flagge ${n}`,
    timeLeft: "Verbleibende Zeit",
    seconds: (s) => `${s} Sekunden`,
    correct: "Richtig!",
    wrong: "Leider falsch",
    timedOut: "Zeit abgelaufen",
    tooFast: "Zu schnell geantwortet.",
    tooFastShort: "Zu schnell",
    record: "Rekord",
    streak: (n) => `${n} richtig`,
    resultSoon: "Gleich siehst du dein Ergebnis …",
    nextSoon: "Nächste Frage kommt …",
    toastRecord: "Neuer Rekord!",
    resumed: "Willkommen zurück. Die Uhr lief weiter.",
    offline: "Keine Verbindung. Wir senden deine Antwort gleich.",
    offlineRetry: "Jetzt senden",
    sending: "wird gesendet",
    correctAnswer: "richtige Antwort",
    yourAnswer: "deine Antwort",
    learnTitle: "Merk dir das",
    learnCorrect: "Richtig",
    learnPick: "Deine Wahl",
    factCapital: "Hauptstadt",
    factRegion: "Kontinent",
    factLanguages: (n) => (n === 1 ? "Amtssprache" : "Amtssprachen"),
    factCurrencies: (n) => (n === 1 ? "Währung" : "Währungen"),
    factCallingCode: "Landesvorwahl",
    factNeighbours: (n) => (n === 1 ? "Nachbarland" : "Nachbarländer"),
    learnTimeout: "Zeit abgelaufen.",
    learnTooFast: "Unter 0,3 Sekunden zählt eine Antwort als falsch.",
    sentences: {
      flag_name: {
        pick: null,
        target: (v) => `Diese Flagge gehört zu: ${v.target}.`,
      },
      name_flag: {
        pick: null,
        target: (v) => `Die richtige Flagge gehört zu: ${v.target}.`,
      },
      name_region: {
        pick: null,
        target: (v) => `${v.target} – Kontinent: ${v.correct}.`,
      },
      name_capital: {
        pick: (v) => `${v.chosen} – Hauptstadt: ${v.pick}.`,
        target: (v) => `${v.target} – Hauptstadt: ${v.correct}.`,
      },
      capital_name: {
        pick: null,
        target: (v) => `${v.target} – Hauptstadt: ${v.prompt}.`,
      },
      flag_region: {
        pick: null,
        target: (v) => `${v.target} – Kontinent: ${v.correct}.`,
      },
      name_currency: {
        pick: (v) => `${v.chosen} – Währung: ${v.pick}.`,
        target: (v) => `${v.target} – Währung: ${v.correct}.`,
      },
      flag_capital: {
        pick: (v) => `${v.chosen} – Hauptstadt: ${v.pick}.`,
        target: (v) => `${v.target} – Hauptstadt: ${v.correct}.`,
      },
      capital_flag: {
        pick: null,
        target: (v) => `${v.target} – Hauptstadt: ${v.prompt}.`,
      },
      name_language: {
        pick: (v) => `${v.chosen} – Amtssprache: ${v.pick}.`,
        target: (v) => `${v.target} – Amtssprache: ${v.correct}.`,
      },
      capital_region: {
        pick: null,
        target: (v) =>
          `${v.target} – Hauptstadt: ${v.prompt}, Kontinent: ${v.correct}.`,
      },
      flag_currency: {
        pick: (v) => `${v.chosen} – Währung: ${v.pick}.`,
        target: (v) => `${v.target} – Währung: ${v.correct}.`,
      },
      flag_language: {
        pick: (v) => `${v.chosen} – Amtssprache: ${v.pick}.`,
        target: (v) => `${v.target} – Amtssprache: ${v.correct}.`,
      },
      capital_currency: {
        pick: (v) => `${v.chosen} – Währung: ${v.pick}.`,
        target: (v) =>
          `${v.target} – Hauptstadt: ${v.prompt}, Währung: ${v.correct}.`,
      },
      capital_language: {
        pick: (v) => `${v.chosen} – Amtssprache: ${v.pick}.`,
        target: (v) =>
          `${v.target} – Hauptstadt: ${v.prompt}, Amtssprache: ${v.correct}.`,
      },
      regional_language_name: {
        pick: null,
        target: (v) => `${v.prompt} – gesprochen in: ${v.spokenIn}.`,
      },
      name_calling_code: {
        pick: (v) => `${v.chosen} – Landesvorwahl: ${v.pick}.`,
        target: (v) => `${v.target} – Landesvorwahl: ${v.correct}.`,
      },
      calling_code_name: {
        pick: null,
        target: (v) => `${v.target} – Landesvorwahl: ${v.prompt}.`,
      },
      region_not_name: {
        pick: (v) => `${v.chosen} – Kontinent: ${v.prompt}.`,
        target: (v) => `${v.target} – Kontinent: ${v.region}.`,
      },
      name_neighbour: {
        pick: null,
        target: (v) => `${v.target} – grenzt an: ${v.neighbours}.`,
      },
      name_not_neighbour: {
        pick: (v) => `${v.chosen} – grenzt an: ${v.target}.`,
        target: (v) => `${v.target} – grenzt an: ${v.neighbours}.`,
      },
      capital_neighbour: {
        pick: null,
        target: (v) =>
          `${v.target} – Hauptstadt: ${v.prompt}, grenzt an: ${v.neighbours}.`,
      },
      capital_not_neighbour: {
        pick: (v) => `${v.chosen} – grenzt an: ${v.target}.`,
        target: (v) =>
          `${v.target} – Hauptstadt: ${v.prompt}, grenzt an: ${v.neighbours}.`,
      },
      calling_code_capital: {
        pick: (v) => `${v.chosen} – Hauptstadt: ${v.pick}.`,
        target: (v) =>
          `${v.target} – Landesvorwahl: ${v.prompt}, Hauptstadt: ${v.correct}.`,
      },
      calling_code_neighbour: {
        pick: null,
        target: (v) =>
          `${v.target} – Landesvorwahl: ${v.prompt}, grenzt an: ${v.neighbours}.`,
      },
      calling_code_not_neighbour: {
        pick: (v) => `${v.chosen} – grenzt an: ${v.target}.`,
        target: (v) =>
          `${v.target} – Landesvorwahl: ${v.prompt}, grenzt an: ${v.neighbours}.`,
      },
      currency_name: {
        pick: null,
        target: (v) => `${v.target} – Währung: ${v.prompt}.`,
      },
      currency_not_name: {
        pick: (v) => `${v.chosen} – Währung: ${v.prompt}.`,
        target: (v) => `${v.target} – Währung: ${v.currencies}.`,
      },
      name_not_language: {
        pick: null,
        target: (v) => `${v.target} – Amtssprachen: ${v.languages}.`,
      },
    },
    headFirst: "Dein erster Rekord!",
    headRecord: "Neuer Rekord!",
    headTied: "Rekord eingestellt!",
    headNearMiss: "So knapp!",
    headTimeout: "Zeit abgelaufen",
    headOver: "Vorbei!",
    scoreLine: "richtig in Folge",
    scoreWorldRank: (rank) => `Platz ${rank} weltweit`,
    scoreBestRank: (rank) => `bester Platz ${rank}`,
    recordLine: (old) => `vorher ${old}`,
    gapToRecord: (n) => `Noch ${n} bis zum neuen Rekord`,
    dykTitle: "Wusstest du?",
    source: (source) => `Quelle: ${source}`,
    phrasesTitle: (country) => `Wusstest du? So spricht man in: ${country}`,
    phraseHello: "Hallo",
    phraseThanks: "Danke",
    phraseBye: "Tschüss",
    phraseYes: "Ja",
    phraseNo: "Nein",
    phrasesLanguage: (language) => `Sprache: ${language}`,
    playAgain: "Nochmal",
    shareRun: (n) => `Wer schafft mehr als ${n}?`,
    shareRecord: "Rekord teilen",
    sheetTitle: "Fordere jemanden heraus",
    sheetBody:
      "Der Link zeigt deinen Namen und dein Ergebnis. Wer ihn öffnet, startet ein eigenes Spiel.",
    shareNative: "Teilen …",
    copy: "Text und Link kopieren",
    copied: "Kopiert!",
    shareText: (name, n, url) =>
      `${name} schafft ${n} in Folge bei What The Flag. Und du?\n${url}`,
    storyShare: "Als Story teilen",
    storySave: "Story-Bild speichern",
    storyAlt: (name, n) => `Story-Bild: ${name} mit ${n} in Folge`,
    errors: {
      invalid_name:
        "Erlaubt sind 1 bis 20 Zeichen mit mindestens einem Buchstaben oder einer Ziffer: Buchstaben, Ziffern, Leerzeichen, _, - und Punkt.",
      run_not_found: "Dieses Spiel gibt es nicht.",
      not_current_question: "Diese Frage ist schon beantwortet.",
    },
  },
  en: {
    headline: "How far can you get?",
    rule1: "15 seconds per question",
    rule2: "Harder every 5 questions",
    rule3: "One miss and it's over",
    yourRecord: "Your record",
    worldRankMeta: (rank) => `Your best rank: ${rank} worldwide`,
    play: "Play",
    nameLabel: "Your name",
    namePublic: "Appears publicly on the leaderboard.",
    namePlaceholder: "e.g. Kim",
    changeName: "Change name",
    playingAs: (name) => `as ${name}`,
    holdHintStart: "That's how you answer too: hold until the bar fills.",
    holdToStart: "Hold to start",
    start: "Start",
    holdToAccept: "Hold to accept",
    accept: "Accept",
    answerHow: "Hold on a touch screen; otherwise click or press Enter.",
    questions: {
      flag_name: "Which country has this flag?",
      name_flag: "Which flag does this country have?",
      name_region: "On which continent is this country?",
      name_capital: "What is the capital of this country?",
      capital_name: "Which country has this capital?",
      flag_region: "On which continent is the country with this flag?",
      name_currency: "Which currency is used in this country?",
      flag_capital: "What is the capital of the country with this flag?",
      capital_flag: "Which flag does the country with this capital have?",
      name_language: "Which language is official in this country?",
      capital_region: "On which continent is this capital?",
      flag_currency: "Which currency is used in the country with this flag?",
      flag_language:
        "Which language is official in the country with this flag?",
      capital_currency:
        "Which currency is used in the country with this capital?",
      capital_language:
        "Which language is official in the country with this capital?",
      regional_language_name: "In which country is this language spoken?",
      name_calling_code: "Which country calling code does this country have?",
      calling_code_name:
        "Which country does a call with this country calling code come from?",
      region_not_name: "Which country is NOT on this continent?",
      name_neighbour: "Which country borders this country?",
      name_not_neighbour: "Which country does NOT border this country?",
      capital_neighbour: "Which country borders the country with this capital?",
      capital_not_neighbour:
        "Which country does NOT border the country with this capital?",
      calling_code_capital:
        "What is the capital of the country with this country calling code?",
      calling_code_neighbour:
        "Which country borders the country with this country calling code?",
      calling_code_not_neighbour:
        "Which country does NOT border the country with this country calling code?",
      currency_name: "In which country do people pay with this currency?",
      currency_not_name:
        "In which country do people NOT pay with this currency?",
      name_not_language:
        "Which language is NOT an official language of this country?",
    },
    ask: {
      flag: "Flag?",
      name: "Country?",
      capital: "Capital?",
      region: "Continent?",
      currency: "Currency?",
      language: "Official language?",
      calling_code: "Calling code?",
      neighbour: "Neighbour?",
    },
    notAsk: {
      name_not_neighbour: { pill: "NOT", rest: () => "a neighbour?" },
      capital_not_neighbour: { pill: "NOT", rest: () => "a neighbour?" },
      calling_code_not_neighbour: { pill: "NOT", rest: () => "a neighbour?" },
      name_not_language: { pill: "NOT", rest: () => "an official language?" },
      currency_not_name: {
        pill: "NOT",
        rest: (prompt) => `a ${prompt} country?`,
      },
      region_not_name: { pill: "NOT", rest: (prompt) => `in ${prompt}?` },
    },
    kinds: {
      flag: () => "Flag",
      name: () => "Country",
      capital: () => "Capital",
      region: () => "Continent",
      currency: (n) => (n === 1 ? "Currency" : "Currencies"),
      language: (n) => (n === 1 ? "Official language" : "Official languages"),
      regional_language: () => "Language",
      calling_code: () => "Country calling code",
      neighbour: (n) => (n === 1 ? "Neighbour" : "Neighbours"),
    },
    flag: "Flag",
    flagOption: (n) => `Flag ${n}`,
    timeLeft: "Time left",
    seconds: (s) => `${s} seconds`,
    correct: "Correct!",
    wrong: "Not quite",
    timedOut: "Time's up",
    tooFast: "Answered too fast.",
    tooFastShort: "Too fast",
    record: "Record",
    streak: (n) => `${n} correct`,
    resultSoon: "Your result is coming …",
    nextSoon: "Next question …",
    toastRecord: "New record!",
    resumed: "Welcome back. The clock kept running.",
    offline: "No connection. We'll send your answer shortly.",
    offlineRetry: "Send now",
    sending: "sending",
    correctAnswer: "correct answer",
    yourAnswer: "your answer",
    learnTitle: "Remember this",
    learnCorrect: "Correct",
    learnPick: "Your pick",
    factCapital: "Capital",
    factRegion: "Continent",
    factLanguages: (n) =>
      n === 1 ? "Official language" : "Official languages",
    factCurrencies: (n) => (n === 1 ? "Currency" : "Currencies"),
    factCallingCode: "Calling code",
    factNeighbours: (n) => (n === 1 ? "Neighbour" : "Neighbours"),
    learnTimeout: "Time ran out.",
    learnTooFast: "An answer under 0.3 seconds counts as wrong.",
    sentences: {
      flag_name: {
        pick: null,
        target: (v) => `This flag belongs to: ${v.target}.`,
      },
      name_flag: {
        pick: null,
        target: (v) => `The correct flag belongs to: ${v.target}.`,
      },
      name_region: {
        pick: null,
        target: (v) => `${v.target} – continent: ${v.correct}.`,
      },
      name_capital: {
        pick: (v) => `${v.chosen} – capital: ${v.pick}.`,
        target: (v) => `${v.target} – capital: ${v.correct}.`,
      },
      capital_name: {
        pick: null,
        target: (v) => `${v.target} – capital: ${v.prompt}.`,
      },
      flag_region: {
        pick: null,
        target: (v) => `${v.target} – continent: ${v.correct}.`,
      },
      name_currency: {
        pick: (v) => `${v.chosen} – currency: ${v.pick}.`,
        target: (v) => `${v.target} – currency: ${v.correct}.`,
      },
      flag_capital: {
        pick: (v) => `${v.chosen} – capital: ${v.pick}.`,
        target: (v) => `${v.target} – capital: ${v.correct}.`,
      },
      capital_flag: {
        pick: null,
        target: (v) => `${v.target} – capital: ${v.prompt}.`,
      },
      name_language: {
        pick: (v) => `${v.chosen} – official language: ${v.pick}.`,
        target: (v) => `${v.target} – official language: ${v.correct}.`,
      },
      capital_region: {
        pick: null,
        target: (v) =>
          `${v.target} – capital: ${v.prompt}, continent: ${v.correct}.`,
      },
      flag_currency: {
        pick: (v) => `${v.chosen} – currency: ${v.pick}.`,
        target: (v) => `${v.target} – currency: ${v.correct}.`,
      },
      flag_language: {
        pick: (v) => `${v.chosen} – official language: ${v.pick}.`,
        target: (v) => `${v.target} – official language: ${v.correct}.`,
      },
      capital_currency: {
        pick: (v) => `${v.chosen} – currency: ${v.pick}.`,
        target: (v) =>
          `${v.target} – capital: ${v.prompt}, currency: ${v.correct}.`,
      },
      capital_language: {
        pick: (v) => `${v.chosen} – official language: ${v.pick}.`,
        target: (v) =>
          `${v.target} – capital: ${v.prompt}, official language: ${v.correct}.`,
      },
      regional_language_name: {
        pick: null,
        target: (v) => `${v.prompt} – spoken in: ${v.spokenIn}.`,
      },
      name_calling_code: {
        pick: (v) => `${v.chosen} – calling code: ${v.pick}.`,
        target: (v) => `${v.target} – calling code: ${v.correct}.`,
      },
      calling_code_name: {
        pick: null,
        target: (v) => `${v.target} – calling code: ${v.prompt}.`,
      },
      region_not_name: {
        pick: (v) => `${v.chosen} – continent: ${v.prompt}.`,
        target: (v) => `${v.target} – continent: ${v.region}.`,
      },
      name_neighbour: {
        pick: null,
        target: (v) => `${v.target} – borders: ${v.neighbours}.`,
      },
      name_not_neighbour: {
        pick: (v) => `${v.chosen} – borders: ${v.target}.`,
        target: (v) => `${v.target} – borders: ${v.neighbours}.`,
      },
      capital_neighbour: {
        pick: null,
        target: (v) =>
          `${v.target} – capital: ${v.prompt}, borders: ${v.neighbours}.`,
      },
      capital_not_neighbour: {
        pick: (v) => `${v.chosen} – borders: ${v.target}.`,
        target: (v) =>
          `${v.target} – capital: ${v.prompt}, borders: ${v.neighbours}.`,
      },
      calling_code_capital: {
        pick: (v) => `${v.chosen} – capital: ${v.pick}.`,
        target: (v) =>
          `${v.target} – calling code: ${v.prompt}, capital: ${v.correct}.`,
      },
      calling_code_neighbour: {
        pick: null,
        target: (v) =>
          `${v.target} – calling code: ${v.prompt}, borders: ${v.neighbours}.`,
      },
      calling_code_not_neighbour: {
        pick: (v) => `${v.chosen} – borders: ${v.target}.`,
        target: (v) =>
          `${v.target} – calling code: ${v.prompt}, borders: ${v.neighbours}.`,
      },
      currency_name: {
        pick: null,
        target: (v) => `${v.target} – currency: ${v.prompt}.`,
      },
      currency_not_name: {
        pick: (v) => `${v.chosen} – currency: ${v.prompt}.`,
        target: (v) => `${v.target} – currency: ${v.currencies}.`,
      },
      name_not_language: {
        pick: null,
        target: (v) => `${v.target} – official languages: ${v.languages}.`,
      },
    },
    headFirst: "Your first record!",
    headRecord: "New record!",
    headTied: "Record tied!",
    headNearMiss: "So close!",
    headTimeout: "Time's up",
    headOver: "Game over",
    scoreLine: "in a row",
    scoreWorldRank: (rank) => `rank ${rank} worldwide`,
    scoreBestRank: (rank) => `best rank ${rank}`,
    recordLine: (old) => `before ${old}`,
    gapToRecord: (n) => `${n} more for a new record`,
    dykTitle: "Did you know?",
    source: (source) => `Source: ${source}`,
    phrasesTitle: (country) =>
      `Did you know? This is how they talk in: ${country}`,
    phraseHello: "Hello",
    phraseThanks: "Thank you",
    phraseBye: "Goodbye",
    phraseYes: "Yes",
    phraseNo: "No",
    phrasesLanguage: (language) => `Language: ${language}`,
    playAgain: "Play again",
    shareRun: (n) => `Who can beat ${n}?`,
    shareRecord: "Share your record",
    sheetTitle: "Challenge someone",
    sheetBody:
      "The link shows your name and score. Whoever opens it starts a game of their own.",
    shareNative: "Share …",
    copy: "Copy text and link",
    copied: "Copied!",
    shareText: (name, n, url) =>
      `${name} got ${n} in a row on What The Flag. Can you beat that?\n${url}`,
    storyShare: "Share to your story",
    storySave: "Save story image",
    storyAlt: (name, n) => `Story image: ${name} with ${n} in a row`,
    errors: {
      invalid_name:
        "Use 1 to 20 characters with at least one letter or digit: letters, digits, spaces, _, - and full stops.",
      run_not_found: "This game does not exist.",
      not_current_question: "This question is already answered.",
    },
  },
});

type ErrorCode = keyof (typeof messages)["de"]["errors"];

function isErrorCode(code: string): code is ErrorCode {
  return Object.hasOwn(messages.de.errors, code);
}

/** The text for an error: this feature's codes first, then the generic ones. */
export function playError(err: unknown, locale: Locale): string {
  if (err instanceof ApiError && isErrorCode(err.code)) {
    return messages[locale].errors[err.code];
  }
  return errorMessage(err, locale);
}
