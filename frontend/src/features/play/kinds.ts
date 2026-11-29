import type { Kind } from "@/components/ui/glyphs";
import type { QuestionType } from "@/features/play/api";

/** What an answer can be: no type asks for a regional language. */
export type AnswerKind = Exclude<Kind, "regional_language">;

/** A NOT question: its options hold one that lacks the prompt's link. */
export type NotType = Extract<QuestionType, `${string}_not_${string}`>;

export function isNot(type: QuestionType): type is NotType {
  return type.includes("_not_");
}

/** The kind of each type's prompt and answer. */
export const typeKinds: Record<
  QuestionType,
  { prompt: Kind; answer: AnswerKind }
> = {
  flag_name: { prompt: "flag", answer: "name" },
  name_flag: { prompt: "name", answer: "flag" },
  name_region: { prompt: "name", answer: "region" },
  name_capital: { prompt: "name", answer: "capital" },
  capital_name: { prompt: "capital", answer: "name" },
  flag_region: { prompt: "flag", answer: "region" },
  name_currency: { prompt: "name", answer: "currency" },
  flag_capital: { prompt: "flag", answer: "capital" },
  capital_flag: { prompt: "capital", answer: "flag" },
  name_language: { prompt: "name", answer: "language" },
  capital_region: { prompt: "capital", answer: "region" },
  name_calling_code: { prompt: "name", answer: "calling_code" },
  calling_code_name: { prompt: "calling_code", answer: "name" },
  flag_currency: { prompt: "flag", answer: "currency" },
  flag_language: { prompt: "flag", answer: "language" },
  capital_currency: { prompt: "capital", answer: "currency" },
  capital_language: { prompt: "capital", answer: "language" },
  regional_language_name: { prompt: "regional_language", answer: "name" },
  region_not_name: { prompt: "region", answer: "name" },
  name_neighbour: { prompt: "name", answer: "neighbour" },
  name_not_neighbour: { prompt: "name", answer: "neighbour" },
  capital_neighbour: { prompt: "capital", answer: "neighbour" },
  capital_not_neighbour: { prompt: "capital", answer: "neighbour" },
  calling_code_capital: { prompt: "calling_code", answer: "capital" },
  calling_code_neighbour: { prompt: "calling_code", answer: "neighbour" },
  calling_code_not_neighbour: { prompt: "calling_code", answer: "neighbour" },
  currency_name: { prompt: "currency", answer: "name" },
  currency_not_name: { prompt: "currency", answer: "name" },
  name_not_language: { prompt: "name", answer: "language" },
};
