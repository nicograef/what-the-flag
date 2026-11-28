import type { RunResultData } from "@/features/play/api";
import { isTooFast } from "@/features/play/api";
import { messages } from "@/features/play/messages";
import type { Locale } from "@/lib/i18n/locale";

type Missed = NonNullable<RunResultData["last"]>;
type Fact = NonNullable<RunResultData["fact"]>;

/** The target's neighbours in the reader's locale, sorted by name. */
export function neighbourNames(fact: Fact, locale: Locale): string[] {
  return fact.neighbours
    .map((n) => n[locale])
    .sort(new Intl.Collator(locale).compare);
}

/**
 * The learning card's one sentence, per copy.md: the pick sentence when the pick is wrong and one
 * country holds it, else the target sentence, which a timeout or a too-fast pick prefixes.
 * A flag pick gets none, as the flag captions already name its country.
 */
export function learningSentence(
  locale: Locale,
  missed: Missed,
  fact: Fact,
  end: "wrong" | "timeout",
): string | null {
  const t = messages[locale];
  const label = (i: number | null): string => {
    const item = i === null ? undefined : missed.options[i];
    return item?.kind === "text" ? item.text[locale] : "";
  };
  const format = (names: string[]): string =>
    new Intl.ListFormat(locale, { type: "conjunction" }).format(names);
  const list = (labels: { de: string; en: string }[]): string =>
    format(labels.map((label) => label[locale]));
  const vars = {
    target: fact.name[locale],
    chosen: fact.chosenCountry?.[locale] ?? "",
    correct: label(missed.correctOption),
    pick: label(missed.chosenOption),
    prompt: missed.prompt.kind === "text" ? missed.prompt.text[locale] : "",
    region: fact.region[locale],
    spokenIn: list(fact.spokenIn ?? []),
    neighbours: format(neighbourNames(fact, locale)),
    currencies: list(fact.currencies),
    languages: list(fact.languages),
  };
  const row = t.sentences[missed.type];
  const tooFast = end === "wrong" && isTooFast(missed);
  if (end === "wrong" && !tooFast && fact.chosenCountry !== null) {
    if (missed.options[0].kind === "flag") return null;
    if (row.pick !== null) return row.pick(vars);
  }
  const target = row.target(vars);
  if (end === "timeout") return `${t.learnTimeout} ${target}`;
  if (tooFast) return `${t.learnTooFast} ${target}`;
  return target;
}
