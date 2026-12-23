import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { createMemoryRouter } from "react-router";
import { RouterProvider } from "react-router/dom";
import { Providers } from "@/app/providers";
import { routes } from "@/app/router";
import { Legend } from "@/dev/legend";
import type { Item } from "@/features/play/api";
import {
  fakeRun,
  type FakeQuestion,
  type FakeRunOptions,
  unknownPlayer,
} from "@/test/fake-run";
import { createApiClient } from "@/lib/api";
import { setLocale } from "@/lib/i18n/locale";
import { createQueryClient } from "@/lib/query-client";
import { FakeApi, type Json } from "@/test/fake-api";
import "../index.css";

// The screenshot harness: `scripts/shoot-screens.cjs` opens `/scripts/screens.html?screen=<id>`.

type Questions = FakeQuestion[];
type Label = { de: string; en: string };

function label(de: string, en: string): Label {
  return { de, en };
}

function text(de: string, en: string): Item {
  return { kind: "text", text: { de, en } };
}

/** Real flag keys, the importer's `flagKey` of the alpha-2 code, so the flags render. */
const flags = {
  DE: "b7720d2173",
  FR: "3bcc2e1ca0",
  IT: "b92086d16b",
  ES: "cd188a6f0f",
  BE: "5964f0a157",
  IE: "2401dbfeeb",
  AT: "ce1cbf6d87",
  RU: "b5764cf4be",
  HU: "a85bdb3771",
  US: "ab56c8dd72",
  EC: "45eaadb895",
  PA: "f01128263a",
  BY: "585622f44f",
  UA: "12d335d348",
  KZ: "d679a3be3d",
};

function flag(code: keyof typeof flags): Item {
  return { kind: "flag", flagKey: flags[code] };
}

function country(code: keyof typeof flags, de: string, en: string) {
  return { name: label(de, en), flag: flags[code] };
}

const europe = label("Europa", "Europe");
const euro = label("Euro", "Euro");

const germany = {
  name: label("Deutschland", "Germany"),
  flag: flags.DE,
  capital: label("Berlin", "Berlin"),
  region: europe,
  languages: [label("Deutsch", "German")],
  currencies: [euro],
  callingCode: "+49",
  neighbours: [
    label("Polen", "Poland"),
    label("Österreich", "Austria"),
    label("Frankreich", "France"),
    label("Schweiz", "Switzerland"),
  ],
};

const flagName: Questions[number] = {
  type: "flag_name",
  prompt: flag("DE"),
  options: [
    text("Frankreich", "France"),
    text("Deutschland", "Germany"),
    text("Italien", "Italy"),
    text("Spanien", "Spain"),
  ],
  correctOption: 1,
  fact: germany,
  countries: [
    country("FR", "Frankreich", "France"),
    country("DE", "Deutschland", "Germany"),
    country("IT", "Italien", "Italy"),
    country("ES", "Spanien", "Spain"),
  ],
  didYouKnow: {
    kind: "fact",
    text: {
      de: "Deutschland – höchster Punkt: Zugspitze, 2.962 m.",
      en: "Germany – highest point: Zugspitze, 2,962 m.",
    },
    source: { name: "Wikidata", url: "https://www.wikidata.org/wiki/Q3375" },
  },
};

const nameNeighbour: Questions[number] = {
  type: "name_neighbour",
  prompt: text("Deutschland", "Germany"),
  options: [
    text("Spanien", "Spain"),
    text("Österreich", "Austria"),
    text("Italien", "Italy"),
    text("Irland", "Ireland"),
  ],
  correctOption: 1,
  fact: germany,
  countries: [
    country("ES", "Spanien", "Spain"),
    country("AT", "Österreich", "Austria"),
    country("IT", "Italien", "Italy"),
    country("IE", "Irland", "Ireland"),
  ],
};

const capitalCurrency: Questions[number] = {
  type: "capital_currency",
  prompt: text("Wien", "Vienna"),
  options: [
    text("Euro", "Euro"),
    text("Franken", "Franc"),
    text("Forint", "Forint"),
    text("Krone", "Krone"),
  ],
  correctOption: 0,
  fact: {
    name: label("Österreich", "Austria"),
    flag: flags.AT,
    capital: label("Wien", "Vienna"),
    region: europe,
    languages: [label("Deutsch", "German")],
    currencies: [euro],
    callingCode: "+43",
    neighbours: [label("Deutschland", "Germany"), label("Ungarn", "Hungary")],
  },
  countries: [null, null, country("HU", "Ungarn", "Hungary"), null],
};

const capitalFlag: Questions[number] = {
  type: "capital_flag",
  prompt: text("Paris", "Paris"),
  options: [flag("BE"), flag("IT"), flag("FR"), flag("IE")],
  correctOption: 2,
  fact: {
    name: label("Frankreich", "France"),
    flag: flags.FR,
    capital: label("Paris", "Paris"),
    region: europe,
    languages: [label("Französisch", "French")],
    currencies: [euro],
    callingCode: "+33",
    neighbours: [label("Belgien", "Belgium"), label("Spanien", "Spain")],
  },
  countries: [
    country("BE", "Belgien", "Belgium"),
    country("IT", "Italien", "Italy"),
    country("FR", "Frankreich", "France"),
    country("IE", "Irland", "Ireland"),
  ],
};

const currencyNotName: Questions[number] = {
  type: "currency_not_name",
  prompt: text("Dollar", "Dollar"),
  options: [
    text("USA", "United States"),
    text("Ecuador", "Ecuador"),
    text("Deutschland", "Germany"),
    text("Panama", "Panama"),
  ],
  correctOption: 2,
  fact: germany,
  countries: [
    country("US", "USA", "United States"),
    country("EC", "Ecuador", "Ecuador"),
    country("DE", "Deutschland", "Germany"),
    country("PA", "Panama", "Panama"),
  ],
};

const phrases: Questions[number] = {
  type: "flag_name",
  prompt: flag("RU"),
  options: [
    text("Belarus", "Belarus"),
    text("Russland", "Russia"),
    text("Ukraine", "Ukraine"),
    text("Kasachstan", "Kazakhstan"),
  ],
  correctOption: 1,
  fact: {
    name: label("Russland", "Russia"),
    flag: flags.RU,
    capital: label("Moskau", "Moscow"),
    region: europe,
    languages: [label("Russisch", "Russian")],
    currencies: [label("Rubel", "Ruble")],
    callingCode: "+7",
    neighbours: [label("Ukraine", "Ukraine"), label("Finnland", "Finland")],
  },
  countries: [
    country("BY", "Belarus", "Belarus"),
    country("RU", "Russland", "Russia"),
    country("UA", "Ukraine", "Ukraine"),
    country("KZ", "Kasachstan", "Kazakhstan"),
  ],
  didYouKnow: {
    kind: "phrases",
    language: label("Russisch", "Russian"),
    lang: "ru",
    dir: "ltr",
    words: [
      { key: "hello", word: "Здравствуйте", transliteration: "Zdravstvuyte" },
      { key: "thanks", word: "Спасибо", transliteration: "Spasibo" },
      { key: "bye", word: "До свидания", transliteration: "Do svidaniya" },
      { key: "yes", word: "Да", transliteration: "Da" },
      { key: "no", word: "Нет", transliteration: "Net" },
    ],
    source: {
      name: "Wiktionary",
      url: "https://de.wiktionary.org/wiki/%D1%81%D0%BF%D0%B0%D1%81%D0%B8%D0%B1%D0%BE",
    },
  },
};

const returning: Json = {
  lastName: "Nico",
  best: 23,
  worldRank: 148,
  worldBest: 23,
};

/** A page screen: a returning player opens `path`. */
function page(path: string): (api: FakeApi) => string {
  return (api) => {
    api.respond("GET /api/me", returning);
    return path;
  };
}

/** A run screen: the fake run over `questions`, opened on its first question. */
function run(
  questions: Questions,
  options: FakeRunOptions = {},
): (api: FakeApi) => string {
  return (api) => {
    const ids = fakeRun(api, questions, {
      name: "Nico",
      score: 7,
      globalRank: 148,
      best: { score: 23, isNew: false, previous: null },
      me: returning,
      ...options,
    });
    return `/play/${ids.runId}`;
  };
}

// A value answer with a target line; a three-digit score shows the widest record number.
const record = run([{ ...capitalCurrency, didYouKnow: flagName.didYouKnow }], {
  score: 208,
  globalRank: 12,
  best: { score: 208, isNew: true, previous: 197 },
});

/** Each screen sets up its fake server and returns the path it opens. */
const screens: Record<string, (api: FakeApi) => string> = {
  "home-first": (api) => {
    api.respond("GET /api/me", unknownPlayer);
    return "/";
  },
  "home-returning": page("/"),
  share: (api) => {
    api.respond("GET /api/me", returning);
    api.respond("GET /api/shares/demo", { name: "Kim", score: 27 });
    return "/s/demo";
  },
  "not-found": page("/gibt-es-nicht"),
  "play-flag": run([flagName]),
  "play-capital": run([capitalCurrency]),
  "play-flags": run([capitalFlag]),
  "play-flags-reveal": run([capitalFlag]),
  "play-not": run([currencyNotName]),
  "play-not-error": (api) => {
    const path = run([currencyNotName])(api);
    api.fail(
      `POST /api/runs/${path.slice("/play/".length)}/answers`,
      500,
      "internal",
    );
    return path;
  },
  "play-reveal": run([flagName]),
  "play-timeout": run([flagName], { remainingMs: 1500 }),
  "play-toofast": run([flagName], { tooFast: true }),
  "result-miss": run([flagName], { score: 12 }),
  "result-phrases": run([phrases], { score: 12 }),
  "result-neighbour": run([nameNeighbour], { score: 12 }),
  "result-record": record,
  "share-sheet": record,
  "share-sheet-native": record,
  "share-sheet-painting": record,
  "share-sheet-paint-failed": record,
  "share-sheet-copied": record,
  "share-sheet-failed": record,
  leaderboard: (api) => {
    api.respond("GET /api/me", { ...returning, worldRank: 8 });
    const names = ["Mia", "Jonas", "Lea", "Ben", "Emma", "Paul", "Lina"];
    const top: Json[] = names.map((name, i) => ({
      rank: i + 1,
      name,
      score: 60 - i * 4,
    }));
    top.push({ rank: 8, name: "Nico", score: 23, own: true });
    for (const [i, name] of ["Finn", "Ida", "Noah", "Ella"].entries()) {
      top.push({ rank: 9 + i, name, score: 21 - i * 2 });
    }
    api.respond("GET /api/leaderboard", { top });
    return "/leaderboard";
  },
  credits: page("/credits"),
  privacy: page("/privacy"),
};

const id = new URLSearchParams(location.search).get("screen") ?? "legend";
setLocale("de");
const api = new FakeApi();
const container = document.querySelector("#root");
if (container === null) throw new Error("no #root element");
const root = createRoot(container);

// The legend's rank link needs a router too.
const path = id === "legend" ? "/" : screens[id]?.(api);
if (path === undefined) throw new Error(`unknown screen ${id}`);
const router = createMemoryRouter(
  id === "legend" ? [{ path: "*", element: <Legend /> }] : routes,
  { initialEntries: [path] },
);
root.render(
  <StrictMode>
    <Providers
      api={createApiClient({ fetch: api.fetch })}
      queryClient={createQueryClient()}
    >
      <RouterProvider router={router} />
    </Providers>
  </StrictMode>,
);
