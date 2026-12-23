import { z } from "zod/mini";
import type { Item, Label, QuestionType } from "@/features/play/api";
import { StatusReply, type FakeApi, type Json } from "@/test/fake-api";

const startBody = z.object({ name: z.string() });
const answerBody = z.object({
  position: z.number(),
  option: z.nullable(z.number()),
});

type FakeCountry = { name: Label; flag: string };

/**
 * The target's facts a miss sends, without `chosenCountry`, `chosenFlag` and `correctFlag`, which the fake derives
 * from the pick and the correct option.
 */
interface FakeFact {
  name: Label;
  flag: string;
  capital: Label;
  region: Label;
  languages: Label[];
  currencies: Label[];
  callingCode: string | null;
  neighbours: Label[];
  holders?: Label[];
}

export interface FakeQuestion {
  type: QuestionType;
  prompt: Item;
  options: [Item, Item, Item, Item];
  correctOption: number;
  fact: FakeFact;
  /** The one pool country that holds each option, null where none or several do. */
  countries: [
    FakeCountry | null,
    FakeCountry | null,
    FakeCountry | null,
    FakeCountry | null,
  ];
  /** The did-you-know card a miss of this question sends; none by default. */
  didYouKnow?: Json | undefined;
}

export interface FakeRunOptions {
  name?: string;
  /** The time left on a served question when it is read. */
  remainingMs?: number;
  /** The first run's score so far: it starts at this position. */
  score?: number;
  globalRank?: number;
  /** The result's `best`; by default the run's own score, not new, without a previous best. */
  best?: { score: number; isNew: boolean; previous: number | null };
  /** Every answer arrives within the minimum answer time, so even the correct option is wrong. */
  tooFast?: boolean;
  /** The `GET /api/me` body; an unknown player by default. */
  me?: Json;
}

interface RunRecord {
  id: string;
  name: string;
  score: number;
  ended: {
    reason: "wrong" | "timeout";
    chosen: number | null;
  } | null;
  /** Each resolved position's outcome, which a repeated answer gets back, as the server does. */
  outcomes: Map<number, { [key: string]: Json }>;
  /** The open question's position and the `performance.now()` instant of its first read. */
  served: { position: number; at: number } | null;
}

/** The `GET /api/me` body for a visitor the server does not know. */
export const unknownPlayer: { [key: string]: Json } = {
  lastName: null,
  best: null,
  worldRank: null,
  worldBest: null,
};

const fakeShareId = "00000000-0000-4000-8000-0000000000aa";
const servedAt = Date.parse("2026-01-01T12:00:00Z");
const graceMs = 2000;

function runId(n: number): string {
  return `00000000-0000-4000-8000-${String(n).padStart(12, "0")}`;
}

/**
 * A stateful run server on `FakeApi`: the first run exists at once, and each
 * `POST /api/runs` creates the next one over the same questions, which a run asks in a loop.
 * It also answers `GET /api/me`. Every finished run carries the same share id.
 */
export function fakeRun(
  api: FakeApi,
  questions: FakeQuestion[],
  options: FakeRunOptions = {},
): { runId: string; shareId: string } {
  const { remainingMs = 15_000, globalRank = 1, tooFast = false } = options;
  const runs: RunRecord[] = [];
  const deadline = new Date(servedAt + remainingMs).toISOString();

  function at(position: number): FakeQuestion {
    const question = questions[position % questions.length];
    if (question === undefined) throw new Error("fakeRun needs a question");
    return question;
  }

  function wire(q: FakeQuestion): { [key: string]: Json } {
    return { type: q.type, prompt: q.prompt, options: q.options };
  }

  /** The time since the open question's first read; past the grace it ends the run, as the server does. */
  function clockRun(run: RunRecord): number {
    if (run.served?.position !== run.score) {
      run.served = { position: run.score, at: performance.now() };
    }
    const elapsed = performance.now() - run.served.at;
    if (elapsed > remainingMs + graceMs) {
      run.ended ??= { reason: "timeout", chosen: null };
    }
    return elapsed;
  }

  function state(run: RunRecord): Json {
    const elapsed = clockRun(run);
    const base = {
      id: run.id,
      name: run.name,
      score: run.score,
      serverNow: new Date(servedAt + elapsed).toISOString(),
    };
    if (!run.ended) {
      return {
        ...base,
        status: "playing",
        question: {
          ...wire(at(run.score)),
          position: run.score,
          deadline,
          limitMs: 15_000,
          graceMs,
        },
        result: null,
      };
    }
    const missed = at(run.score);
    const chosen = run.ended.chosen;
    // As the server: no pick, or a too-fast pick of the correct option, names no country.
    const chosenCountry =
      chosen === null || chosen === missed.correctOption
        ? null
        : missed.countries[chosen];
    return {
      ...base,
      status: "finished",
      question: null,
      result: {
        score: run.score,
        endReason: run.ended.reason,
        last: {
          ...wire(missed),
          position: run.score,
          correctOption: missed.correctOption,
          chosenOption: run.ended.chosen,
        },
        fact: {
          ...missed.fact,
          chosenCountry: chosenCountry?.name ?? null,
          chosenFlag: chosenCountry?.flag ?? null,
          // As the server: only a neighbour answer's correct option is a country other than the target.
          correctFlag: missed.type.endsWith("neighbour")
            ? (missed.countries[missed.correctOption]?.flag ?? null)
            : null,
        },
        ...(missed.didYouKnow === undefined
          ? {}
          : { didYouKnow: missed.didYouKnow }),
        globalRank,
        best: options.best ?? {
          score: run.score,
          isNew: false,
          previous: null,
        },
        shareId: fakeShareId,
      },
    };
  }

  function answer(run: RunRecord, body: unknown): Json | StatusReply {
    const { position, option } = answerBody.parse(body);
    const stored = run.outcomes.get(position);
    if (stored) {
      return { ...stored, finished: run.ended !== null, score: run.score };
    }
    if (run.ended || position !== run.score) {
      return new StatusReply(409, {
        error: { code: "not_current_question", message: "fake" },
      });
    }
    const q = at(position);
    const correct = !tooFast && option === q.correctOption;
    if (correct) {
      run.score += 1;
    } else {
      run.ended = {
        reason: option === null ? "timeout" : "wrong",
        chosen: option,
      };
    }
    const outcome: { [key: string]: Json } = {
      position,
      correct,
      timedOut: option === null,
      chosenOption: option,
      correctOption: q.correctOption,
      finished: run.ended !== null,
      score: run.score,
    };
    run.outcomes.set(position, outcome);
    return outcome;
  }

  function create(name: string): RunRecord {
    const run: RunRecord = {
      id: runId(runs.length + 1),
      name,
      score: 0,
      ended: null,
      outcomes: new Map(),
      served: null,
    };
    runs.push(run);
    api.respond(`GET /api/runs/${run.id}`, () => state(run));
    api.respond(`POST /api/runs/${run.id}/answers`, (call) =>
      answer(run, call.body),
    );
    return run;
  }

  api.respond("GET /api/me", options.me ?? unknownPlayer);
  const first = create(options.name ?? "Ada");
  first.score = options.score ?? 0;
  api.respond(
    "POST /api/runs",
    (call) => ({ runId: create(startBody.parse(call.body).name).id }),
    201,
  );
  return { runId: first.id, shareId: fakeShareId };
}

function text(de: string, en: string): Item {
  return { kind: "text", text: { de, en } };
}

function flag(flagKey: string): Item {
  return { kind: "flag", flagKey };
}

function label(de: string, en: string): Label {
  return { de, en };
}

function country(de: string, en: string, flagKey: string): FakeCountry {
  return { name: { de, en }, flag: flagKey };
}

const europe = label("Europa", "Europe");
const euro = label("Euro", "Euro");

/** Three questions: a flag prompt, a text prompt, flag options. */
export const sampleQuestions: [FakeQuestion, FakeQuestion, FakeQuestion] = [
  {
    type: "flag_name",
    prompt: flag("0000000001"),
    options: [
      text("Frankreich", "France"),
      text("Deutschland", "Germany"),
      text("Italien", "Italy"),
      text("Spanien", "Spain"),
    ],
    correctOption: 1,
    fact: {
      name: label("Deutschland", "Germany"),
      flag: "0000000001",
      capital: label("Berlin", "Berlin"),
      region: europe,
      languages: [label("Deutsch", "German")],
      currencies: [euro],
      callingCode: "+49",
      neighbours: [label("Polen", "Poland"), label("Österreich", "Austria")],
    },
    countries: [
      country("Frankreich", "France", "0000000004"),
      country("Deutschland", "Germany", "0000000001"),
      country("Italien", "Italy", "0000000003"),
      country("Spanien", "Spain", "0000000007"),
    ],
  },
  {
    type: "name_capital",
    prompt: text("Japan", "Japan"),
    options: [
      text("Tokio", "Tokyo"),
      text("Kyoto", "Kyoto"),
      text("Osaka", "Osaka"),
      text("Seoul", "Seoul"),
    ],
    correctOption: 0,
    fact: {
      name: label("Japan", "Japan"),
      flag: "0000000006",
      capital: label("Tokio", "Tokyo"),
      region: label("Asien", "Asia"),
      languages: [label("Japanisch", "Japanese")],
      currencies: [label("Yen", "Yen")],
      callingCode: "+81",
      neighbours: [],
    },
    countries: [
      country("Japan", "Japan", "0000000006"),
      null,
      null,
      country("Südkorea", "South Korea", "0000000008"),
    ],
  },
  {
    type: "capital_flag",
    prompt: text("Paris", "Paris"),
    options: [
      flag("0000000002"),
      flag("0000000003"),
      flag("0000000004"),
      flag("0000000005"),
    ],
    correctOption: 2,
    fact: {
      name: label("Frankreich", "France"),
      flag: "0000000004",
      capital: label("Paris", "Paris"),
      region: europe,
      languages: [label("Französisch", "French")],
      currencies: [euro],
      callingCode: "+33",
      neighbours: [label("Belgien", "Belgium"), label("Spanien", "Spain")],
    },
    countries: [
      country("Belgien", "Belgium", "0000000002"),
      country("Italien", "Italy", "0000000003"),
      country("Frankreich", "France", "0000000004"),
      country("Irland", "Ireland", "0000000005"),
    ],
  },
];
