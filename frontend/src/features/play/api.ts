import { queryOptions, type QueryClient } from "@tanstack/react-query";
import { z } from "zod/mini";
import type { ApiClient } from "@/lib/api";

export const questionTypes = [
  "flag_name",
  "name_flag",
  "name_region",
  "name_capital",
  "capital_name",
  "flag_region",
  "name_currency",
  "flag_capital",
  "capital_flag",
  "name_language",
  "capital_region",
  "name_calling_code",
  "calling_code_name",
  "flag_currency",
  "flag_language",
  "capital_currency",
  "capital_language",
  "regional_language_name",
  "region_not_name",
  "name_neighbour",
  "name_not_neighbour",
  "capital_neighbour",
  "capital_not_neighbour",
  "calling_code_capital",
  "calling_code_neighbour",
  "calling_code_not_neighbour",
  "currency_name",
  "currency_not_name",
  "name_not_language",
] as const;

export type QuestionType = (typeof questionTypes)[number];

const labelSchema = z.object({ de: z.string(), en: z.string() });

export type Label = z.infer<typeof labelSchema>;

/** A prompt or an option: a flag travels as its flag key, everything else as a label. */
const itemSchema = z.discriminatedUnion("kind", [
  z.object({ kind: z.literal("flag"), flagKey: z.string() }),
  z.object({ kind: z.literal("text"), text: labelSchema }),
]);

export type Item = z.infer<typeof itemSchema>;

export function flagSrc(flagKey: string): string {
  return `/flags/${flagKey}.svg`;
}

const optionIndexSchema = z.int().check(z.minimum(0), z.maximum(3));

const questionSchema = z.object({
  position: z.int().check(z.minimum(0)),
  type: z.enum(questionTypes),
  prompt: itemSchema,
  options: z.tuple([itemSchema, itemSchema, itemSchema, itemSchema]),
  deadline: z.iso.datetime({ offset: true }),
  limitMs: z.int().check(z.positive()),
  graceMs: z.int().check(z.positive()),
});

export type Question = z.infer<typeof questionSchema>;

/** A question's ms left when its state arrived, on the server's clock. */
export function leftAtArrivalMs(deadline: string, serverNow: string): number {
  return Date.parse(deadline) - Date.parse(serverNow);
}

const missedSchema = z.extend(
  z.omit(questionSchema, { deadline: true, limitMs: true, graceMs: true }),
  {
    correctOption: optionIndexSchema,
    chosenOption: z.nullable(optionIndexSchema),
  },
);

export type Missed = z.infer<typeof missedSchema>;

/** The player's best over all their ended runs; `previous` is the best before this run, null on a first. */
const bestSchema = z.object({
  score: z.int().check(z.minimum(0)),
  isNew: z.boolean(),
  previous: z.nullable(z.int().check(z.minimum(0))),
});

/**
 * The learning card's facts about a missed question's target. `callingCode` is null for a country
 * excluded from calling-code questions; `neighbours` are its land neighbours. `chosenCountry` is
 * the country of the picked option and `chosenFlag` its flag key, both null when no single country
 * holds it. `correctFlag` is the correct option's flag key where that option is a country other than
 * the target, as a neighbour answer is, else null. `holders`, the countries where the prompt's language is
 * official or regional, come with a regional-language prompt only.
 */
const factSchema = z.object({
  name: labelSchema,
  flag: z.string(),
  capital: labelSchema,
  region: labelSchema,
  languages: z.array(labelSchema),
  currencies: z.array(labelSchema),
  callingCode: z.nullable(z.string()),
  neighbours: z.array(labelSchema),
  chosenCountry: z.nullable(labelSchema),
  chosenFlag: z.nullable(z.string()),
  correctFlag: z.nullable(z.string()),
  holders: z.optional(z.array(labelSchema)),
});

export type Fact = z.infer<typeof factSchema>;

/** A content card's source; only an https URL reaches a link's href. */
const sourceSchema = z.object({
  name: z.string(),
  url: z.url({ protocol: /^https$/u }),
});

const factCardSchema = z.object({
  kind: z.literal("fact"),
  text: labelSchema,
  source: sourceSchema,
});

/** Up to five everyday words in one official or regional language of the country; `lang` is a BCP 47 tag. */
const phrasesCardSchema = z.object({
  kind: z.literal("phrases"),
  language: labelSchema,
  lang: z.string(),
  dir: z.enum(["ltr", "rtl"]),
  words: z.array(
    z.object({
      key: z.enum(["hello", "thanks", "bye", "yes", "no"]),
      word: z.string(),
      transliteration: z.optional(z.string()),
    }),
  ),
  source: sourceSchema,
});

/** The did-you-know card about the missed question's target: one shipped fact or one phrase set. */
const didYouKnowSchema = z.discriminatedUnion("kind", [
  factCardSchema,
  phrasesCardSchema,
]);

export type DidYouKnowCardData = z.infer<typeof didYouKnowSchema>;

const resultSchema = z.object({
  score: z.int().check(z.minimum(0)),
  endReason: z.enum(["wrong", "timeout"]),
  last: missedSchema,
  fact: factSchema,
  /** Present when the target has shipped content. */
  didYouKnow: z.optional(didYouKnowSchema),
  globalRank: z.int().check(z.minimum(1)),
  best: bestSchema,
  /** The run's public id, which its share link carries. */
  shareId: z.uuid(),
});

export type RunResultData = z.infer<typeof resultSchema>;

const runStateSchema = z.object({
  id: z.uuid(),
  name: z.string(),
  status: z.enum(["playing", "finished"]),
  score: z.int().check(z.minimum(0)),
  serverNow: z.iso.datetime({ offset: true }),
  question: z.nullable(questionSchema),
  result: z.nullable(resultSchema),
});

export type RunState = z.infer<typeof runStateSchema>;

const outcomeSchema = z.object({
  position: z.int().check(z.minimum(0)),
  correct: z.boolean(),
  timedOut: z.boolean(),
  chosenOption: z.nullable(optionIndexSchema),
  correctOption: optionIndexSchema,
  finished: z.boolean(),
  score: z.int().check(z.minimum(0)),
});

export type Outcome = z.infer<typeof outcomeSchema>;

/** Whether a wrong answer picked the correct option: the server counts a pick within 300 ms as wrong. */
export function isTooFast(answer: {
  correctOption: number;
  chosenOption: number | null;
}): boolean {
  return answer.chosenOption === answer.correctOption;
}

const startedSchema = z.object({ runId: z.uuid() });

type Started = z.infer<typeof startedSchema>;

/** `fromShare` marks a run started from a share page. */
export function startRun(
  api: ApiClient,
  body: { name: string; fromShare?: boolean },
): Promise<Started> {
  return api.post("/api/runs", startedSchema, body);
}

export function getRun(api: ApiClient, runId: string): Promise<RunState> {
  return api.get(`/api/runs/${encodeURIComponent(runId)}`, runStateSchema);
}

/** `option` null answers nothing, which ends the run as a timeout. */
export function answerQuestion(
  api: ApiClient,
  runId: string,
  body: { position: number; option: number | null },
): Promise<Outcome> {
  return api.post(
    `/api/runs/${encodeURIComponent(runId)}/answers`,
    outcomeSchema,
    body,
  );
}

/** What the server knows of the requester's player; every field is null for an unknown one. */
const meSchema = z.object({
  lastName: z.nullable(z.string()),
  best: z.nullable(z.int().check(z.minimum(0))),
  worldRank: z.nullable(z.int().check(z.minimum(1))),
  worldBest: z.nullable(z.int().check(z.minimum(0))),
});

export type Me = z.infer<typeof meSchema>;

export function fetchMe(api: ApiClient): Promise<Me> {
  return api.get("/api/me", meSchema);
}

export const meKey = ["me"] as const;

/** The requester's player; starting or finishing a run marks it stale. */
export function meQuery(api: ApiClient) {
  return queryOptions({ queryKey: meKey, queryFn: () => fetchMe(api) });
}

/** Marks the player stale without refetching it now. */
export function markMeStale(queryClient: QueryClient): Promise<void> {
  return queryClient.invalidateQueries({
    queryKey: meKey,
    refetchType: "none",
  });
}
