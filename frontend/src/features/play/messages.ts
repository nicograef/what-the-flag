import type { QuestionType } from "@/features/play/api";
import { ApiError } from "@/lib/api";
import { errorMessage } from "@/lib/i18n/error-messages";
import { genitive, type Locale } from "@/lib/i18n/locale";
import { defineMessages } from "@/lib/i18n/messages";

/** The values a learning sentence fills in; see copy.md, Learning sentences. */
export interface SentenceVars {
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
  lastQuiz: string;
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
  loading: string;
  retry: string;
  questions: Record<QuestionType, string>;
  /** The pill a NOT question shows on its prompt. */
  notPill: string;
  flag: string;
  flagOption: (n: number) => string;
  timeLeft: string;
  seconds: (s: number) => string;
  secondsShort: (s: number) => string;
  correct: string;
  wrong: string;
  timedOut: string;
  tooFast: string;
  /** The rank name of each level, 1 to 10. */
  ranks: readonly [
    string,
    string,
    string,
    string,
    string,
    string,
    string,
    string,
    string,
    string,
  ];
  level: (n: number, rank: string) => string;
  levelPosition: (k: number) => string;
  toastLevel: (n: number, rank: string) => string;
  streak: (n: number) => string;
  recordIn: (n: number) => string;
  recordTied: string;
  recordNew: string;
  creatorIn: (name: string, n: number) => string;
  creatorTied: (name: string) => string;
  creatorBeaten: (name: string) => string;
  holdHint: string;
  holding: string;
  revealHint: string;
  resultSoon: string;
  nextSoon: string;
  toastRecord: string;
  toastRecordBody: (n: number) => string;
  toastCreator: (name: string) => string;
  resumed: (s: number) => string;
  offline: string;
  offlineRetry: string;
  offlineClock: string;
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
  /** One learning sentence per type id; `pick` is null where the pick is a country. */
  sentences: Record<
    QuestionType,
    {
      pick: ((v: SentenceVars) => string) | null;
      target: (v: SentenceVars) => string;
    }
  >;
  headCompleted: string;
  headFirst: string;
  headRecord: string;
  headTied: string;
  headNearMiss: string;
  headTimeout: string;
  headOver: string;
  headBehind: (n: number, name: string) => string;
  wonTitle: (name: string) => string;
  tiedTitle: (name: string) => string;
  scoreLine: (level: number) => string;
  scoreWorldRank: (rank: number) => string;
  scoreBestRank: (rank: number) => string;
  recordLine: (old: number, level: number) => string;
  quizRankLine: (rank: number, name: string) => string;
  recordBadge: (old: number) => string;
  recordBadgeFirst: string;
  gapToRecord: (n: number) => string;
  runStripWrong: (n: number) => string;
  runStripTimeout: (n: number) => string;
  runStripCompleted: (n: number) => string;
  challengeNote: string;
  playAgain: string;
  shareRun: (n: number) => string;
  shareRecord: string;
  shareCompleted: string;
  tellCreator: (name: string) => string;
  ownGameWorld: string;
  sheetTitle: string;
  sheetBody: string;
  previewCaption: string;
  shareNative: string;
  copy: string;
  copied: string;
  close: string;
  shareText: (n: number, level: number, strip: string, url: string) => string;
  shareTextWon: (n: number, creator: string, url: string) => string;
  headToHead: (a: number, name: string, b: number) => string;
  errors: Record<
    "invalid_name" | "run_not_found" | "not_current_question",
    string
  >;
}>({
  de: {
    headline: "Wie weit kommst du?",
    rule1: "15 Sekunden pro Frage",
    rule2: "Alle 5 Fragen ein Level schwerer, bis Level 10",
    rule3: "Ein Fehler und es ist vorbei",
    yourRecord: "Dein Rekord",
    worldRankMeta: (rank) => `Dein bester Platz: ${rank} weltweit`,
    lastQuiz: "Dein letztes Quiz",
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
    loading: "Wird geladen …",
    retry: "Erneut versuchen",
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
    notPill: "NICHT",
    flag: "Flagge",
    flagOption: (n) => `Flagge ${n}`,
    timeLeft: "Verbleibende Zeit",
    seconds: (s) => `${s} Sekunden`,
    secondsShort: (s) => `${s} s`,
    correct: "Richtig!",
    wrong: "Leider falsch",
    timedOut: "Zeit abgelaufen",
    tooFast: "Zu schnell geantwortet.",
    ranks: [
      "Neuling",
      "Tourist:in",
      "Wanderer:in",
      "Pfadfinder:in",
      "Entdecker:in",
      "Abenteurer:in",
      "Weltenbummler:in",
      "Navigator:in",
      "Kartograf:in",
      "Legende",
    ],
    level: (n, rank) => `Level ${n} · ${rank}`,
    levelPosition: (k) => `Frage ${k} von 5`,
    toastLevel: (n, rank) => `Level ${n} erreicht: ${rank}`,
    streak: (n) => `${n} richtig`,
    recordIn: (n) => `Rekord in ${n}`,
    recordTied: "Rekord eingestellt",
    recordNew: "Neuer Rekord",
    creatorIn: (name, n) => `${name} in ${n}`,
    creatorTied: (name) => `${name} eingeholt`,
    creatorBeaten: (name) => `${name} geschlagen`,
    holdHint: "Antwort halten, bis der Balken voll ist",
    holding: "Festhalten …",
    revealHint: "Die richtige Antwort trägt einen Haken.",
    resultSoon: "Gleich siehst du dein Ergebnis …",
    nextSoon: "Nächste Frage kommt …",
    toastRecord: "Neuer Rekord!",
    toastRecordBody: (n) => `Du hast deine ${n} geknackt. Weiter so.`,
    toastCreator: (name) => `Du hast ${name} überholt!`,
    resumed: (s) =>
      s === 1
        ? "Willkommen zurück. Die Uhr lief weiter: noch 1 Sekunde."
        : `Willkommen zurück. Die Uhr lief weiter: noch ${s} Sekunden.`,
    offline:
      "Keine Verbindung. Deine Antwort ist gespeichert, wir senden sie gleich nochmal.",
    offlineRetry: "Jetzt senden",
    offlineClock: "Achtung: Die Uhr auf dem Server läuft weiter.",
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
        pick: (v) => `Deine Flagge gehört zu: ${v.chosen}.`,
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
        pick: (v) => `Deine Flagge gehört zu: ${v.chosen}.`,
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
    headCompleted: "Du hast die Welt durchgespielt",
    headFirst: "Dein erster Rekord!",
    headRecord: "Neuer Rekord!",
    headTied: "Rekord eingestellt!",
    headNearMiss: "So knapp!",
    headTimeout: "Zeit abgelaufen",
    headOver: "Vorbei!",
    headBehind: (n, name) => `Noch ${n}, um ${name} zu schlagen`,
    wonTitle: (name) => `Du hast ${name} geschlagen!`,
    tiedTitle: (name) => `Gleichstand mit ${name}`,
    scoreLine: (level) => `richtig in Folge · Level ${level}`,
    scoreWorldRank: (rank) => `Platz ${rank} weltweit`,
    scoreBestRank: (rank) => `dein bester Platz: ${rank} weltweit`,
    recordLine: (old, level) => `vorher ${old} · Level ${level}`,
    quizRankLine: (rank, name) => `Platz ${rank} in ${genitive(name)} Quiz`,
    recordBadge: (old) => `Neuer Rekord · vorher ${old}`,
    recordBadgeFirst: "Dein erster Rekord",
    gapToRecord: (n) => `Noch ${n} bis zum neuen Rekord`,
    runStripWrong: (n) => `Dein Lauf: ${n} richtig, dann ein Fehler`,
    runStripTimeout: (n) => `Dein Lauf: ${n} richtig, dann lief die Zeit ab`,
    runStripCompleted: (n) => `Dein Lauf: alle ${n} richtig`,
    challengeNote:
      "Herausforderungen zählen nur in diesem Quiz. Für die Weltrangliste startest du ein eigenes Spiel.",
    playAgain: "Nochmal",
    shareRun: (n) => `Wer schafft mehr als ${n}?`,
    shareRecord: "Rekord teilen",
    shareCompleted: "Das muss jeder wissen",
    tellCreator: (name) => `${name} Bescheid geben`,
    ownGameWorld: "Eigenes Spiel für die Weltrangliste",
    sheetTitle: "Fordere jemanden heraus",
    sheetBody:
      "Wer den Link öffnet, spielt genau deine Fragen. Nichts wird verraten.",
    previewCaption: "So sieht es im Chat aus",
    shareNative: "Teilen …",
    copy: "Text und Link kopieren",
    copied: "Kopiert!",
    close: "Schließen",
    shareText: (n, level, strip, url) =>
      `What The Flag: ${n} in Folge, Level ${level}\n${strip}\nGleiche Fragen. Schaffst du mehr?\n${url}`,
    shareTextWon: (n, creator, url) =>
      `Ich habe ${n} in ${genitive(creator)} Quiz geschafft. Holst du es dir zurück?\n${url}`,
    headToHead: (a, name, b) => `Du: ${a}, ${name}: ${b}`,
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
    rule2: "One level harder every 5 questions, up to level 10",
    rule3: "One miss and it's over",
    yourRecord: "Your record",
    worldRankMeta: (rank) => `Your best rank: ${rank} worldwide`,
    lastQuiz: "Your latest quiz",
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
    loading: "Loading …",
    retry: "Try again",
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
    notPill: "NOT",
    flag: "Flag",
    flagOption: (n) => `Flag ${n}`,
    timeLeft: "Time left",
    seconds: (s) => `${s} seconds`,
    secondsShort: (s) => `${s} s`,
    correct: "Correct!",
    wrong: "Not quite",
    timedOut: "Time's up",
    tooFast: "Answered too fast.",
    ranks: [
      "Newcomer",
      "Tourist",
      "Wanderer",
      "Pathfinder",
      "Explorer",
      "Adventurer",
      "Globetrotter",
      "Navigator",
      "Cartographer",
      "Legend",
    ],
    level: (n, rank) => `Level ${n} · ${rank}`,
    levelPosition: (k) => `Question ${k} of 5`,
    toastLevel: (n, rank) => `Level ${n} reached: ${rank}`,
    streak: (n) => `${n} correct`,
    recordIn: (n) => `Record in ${n}`,
    recordTied: "Record tied",
    recordNew: "New record",
    creatorIn: (name, n) => `${name} in ${n}`,
    creatorTied: (name) => `Level with ${name}`,
    creatorBeaten: (name) => `${name} beaten`,
    holdHint: "Hold your answer until the bar fills",
    holding: "Keep holding …",
    revealHint: "The correct answer has a check mark.",
    resultSoon: "Your result is coming …",
    nextSoon: "Next question …",
    toastRecord: "New record!",
    toastRecordBody: (n) => `You beat your ${n}. Keep going.`,
    toastCreator: (name) => `You passed ${name}!`,
    resumed: (s) =>
      s === 1
        ? "Welcome back. The clock kept running: 1 second left."
        : `Welcome back. The clock kept running: ${s} seconds left.`,
    offline: "No connection. Your answer is kept; we'll send it again shortly.",
    offlineRetry: "Send now",
    offlineClock: "Note: the clock on the server keeps running.",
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
        pick: (v) => `Your flag belongs to: ${v.chosen}.`,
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
        pick: (v) => `Your flag belongs to: ${v.chosen}.`,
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
    headCompleted: "You've played the whole world",
    headFirst: "Your first record!",
    headRecord: "New record!",
    headTied: "Record tied!",
    headNearMiss: "So close!",
    headTimeout: "Time's up",
    headOver: "Game over",
    headBehind: (n, name) => `${n} more to beat ${name}`,
    wonTitle: (name) => `You beat ${name}!`,
    tiedTitle: (name) => `Tied with ${name}`,
    scoreLine: (level) => `in a row · level ${level}`,
    scoreWorldRank: (rank) => `rank ${rank} worldwide`,
    scoreBestRank: (rank) => `your best rank: ${rank} worldwide`,
    recordLine: (old, level) => `before ${old} · level ${level}`,
    quizRankLine: (rank, name) => `Rank ${rank} in ${name}'s quiz`,
    recordBadge: (old) => `New record · before ${old}`,
    recordBadgeFirst: "Your first record",
    gapToRecord: (n) => `${n} more for a new record`,
    runStripWrong: (n) => `Your run: ${n} correct, then a miss`,
    runStripTimeout: (n) => `Your run: ${n} correct, then time ran out`,
    runStripCompleted: (n) => `Your run: all ${n} correct`,
    challengeNote:
      "Challenges count only in this quiz. Start your own game for the world leaderboard.",
    playAgain: "Play again",
    shareRun: (n) => `Who can beat ${n}?`,
    shareRecord: "Share your record",
    shareCompleted: "Everyone needs to see this",
    tellCreator: (name) => `Tell ${name}`,
    ownGameWorld: "Own game for the world leaderboard",
    sheetTitle: "Challenge someone",
    sheetBody:
      "Whoever opens the link plays exactly your questions. Nothing is spoiled.",
    previewCaption: "This is how it looks in the chat",
    shareNative: "Share …",
    copy: "Copy text and link",
    copied: "Copied!",
    close: "Close",
    shareText: (n, level, strip, url) =>
      `What The Flag: ${n} in a row, level ${level}\n${strip}\nSame questions. Can you beat it?\n${url}`,
    shareTextWon: (n, creator, url) =>
      `I got ${n} in ${creator}'s quiz. Want it back?\n${url}`,
    headToHead: (a, name, b) => `You: ${a}, ${name}: ${b}`,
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
