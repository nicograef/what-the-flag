import { Check, X } from "lucide-react";
import type { ReactNode } from "react";
import { cn } from "cn";
import { Glyph, type Kind } from "@/components/ui/glyphs";
import { isTooFast, type RunResultData } from "@/features/play/api";
import { typeKinds } from "@/features/play/kinds";
import { messages } from "@/features/play/messages";
import { useLocale, type Locale } from "@/lib/i18n/locale";
import { useMessages } from "@/lib/i18n/messages";

type Missed = NonNullable<RunResultData["last"]>;
type Fact = NonNullable<RunResultData["fact"]>;

/** The target's neighbours in the reader's locale, sorted by name. */
function neighbourNames(fact: Fact, locale: Locale): string[] {
  return fact.neighbours
    .map((n) => n[locale])
    .sort(new Intl.Collator(locale).compare);
}

/** A 4:3 flag with square corners and the hairline outline; decorative, as a name stands beside it. */
function FlagImage({
  flagKey,
  size,
}: {
  flagKey: string;
  size: "row" | "target";
}): ReactNode {
  const [width, height] = size === "row" ? [64, 48] : [44, 33];
  return (
    <img
      src={`/flags/${flagKey}.svg`}
      alt=""
      width={width}
      height={height}
      draggable={false}
      className="shrink-0 object-cover outline-1 outline-flag-hairline"
      style={{ width, height }}
    />
  );
}

/** One answer row: the correct option with a check, or the pick with a cross. */
function AnswerRow({
  correct,
  flagKey,
  text,
  country,
}: {
  correct: boolean;
  flagKey: string | null;
  text: string;
  /** The country one pool country holds for a value pick, in small muted text. */
  country?: string | null;
}): ReactNode {
  const t = useMessages(messages);
  const Icon = correct ? Check : X;
  return (
    <li className="flex min-h-12 items-center gap-3">
      {flagKey !== null && <FlagImage flagKey={flagKey} size="row" />}
      <span
        className={cn(
          "flex min-w-0 flex-1 flex-wrap items-baseline gap-x-2.5 text-[26px] leading-tight font-stretch-[80%] [overflow-wrap:anywhere] hyphens-auto",
          correct ? "font-black" : "font-semibold text-foreground-muted",
        )}
      >
        {text}
        {country && (
          <span className="text-base font-stretch-[100%]">{country}</span>
        )}
      </span>
      <span
        role="img"
        aria-label={correct ? t.learnCorrect : t.learnPick}
        className="shrink-0"
      >
        <Icon
          aria-hidden="true"
          className={cn(
            "size-[26px] shrink-0",
            correct ? "text-success" : "text-danger",
          )}
          strokeWidth={3}
        />
      </span>
    </li>
  );
}

interface FactRow {
  kind: Kind;
  label: string;
  value: string;
  wide?: boolean;
}

/** The fact rows of the target that have a value. */
function factRows(
  fact: Fact,
  locale: Locale,
  kinds: (typeof messages)[Locale]["kinds"],
): FactRow[] {
  const rows: FactRow[] = [
    { kind: "capital", label: kinds.capital(1), value: fact.capital[locale] },
    { kind: "region", label: kinds.region(1), value: fact.region[locale] },
  ];
  const lists: [Kind, { de: string; en: string }[]][] = [
    ["language", fact.languages],
    ["currency", fact.currencies],
  ];
  for (const [kind, list] of lists) {
    if (list.length > 0) {
      rows.push({
        kind,
        label: kinds[kind](list.length),
        value: list.map((l) => l[locale]).join(", "),
      });
    }
  }
  if (fact.callingCode !== null) {
    rows.push({
      kind: "calling_code",
      label: kinds.calling_code(1),
      value: fact.callingCode,
    });
  }
  if (fact.neighbours.length > 0) {
    rows.push({
      kind: "neighbour",
      label: kinds.neighbour(fact.neighbours.length),
      value: neighbourNames(fact, locale).join(", "),
      wide: true,
    });
  }
  return rows;
}

/**
 * What to remember from the missed question: answer rows, the target line where the correct option
 * is not the target itself, and the target's facts with the linking one emphasised.
 * A timeout and a too-fast pick, which chose the correct option, show the correct row only.
 */
export function LearningCard({
  missed,
  fact,
}: {
  missed: Missed;
  fact: Fact;
}): ReactNode {
  const t = useMessages(messages);
  const { locale } = useLocale();
  const { prompt, answer } = typeKinds[missed.type];
  const pick =
    missed.chosenOption !== null && !isTooFast(missed)
      ? missed.chosenOption
      : null;

  function row(option: number, correct: boolean): ReactNode {
    const item = missed.options[option];
    const country = correct ? fact.name : fact.chosenCountry;
    if (item.kind === "flag") {
      return (
        <AnswerRow
          key={option}
          correct={correct}
          flagKey={item.flagKey}
          text={country?.[locale] ?? ""}
        />
      );
    }
    const text = item.text[locale];
    if (answer === "name" || answer === "neighbour") {
      const correctFlag = answer === "name" ? fact.flag : fact.correctFlag;
      return (
        <AnswerRow
          key={option}
          correct={correct}
          flagKey={correct ? correctFlag : fact.chosenFlag}
          text={text}
        />
      );
    }
    return (
      <AnswerRow
        key={option}
        correct={correct}
        flagKey={null}
        text={text}
        country={correct ? null : fact.chosenCountry?.[locale]}
      />
    );
  }

  // The answer's kind links prompt and answer; a country or flag answer leaves it to the prompt.
  const linked: Kind = answer === "name" || answer === "flag" ? prompt : answer;
  const facts: FactRow[] =
    prompt === "regional_language"
      ? [
          {
            kind: "regional_language",
            label: t.kinds.regional_language(1),
            value: (fact.spokenIn ?? []).map((c) => c[locale]).join(", "),
            wide: true,
          },
        ]
      : factRows(fact, locale, t.kinds);
  const targetLine = answer !== "name" && answer !== "flag";

  return (
    <section
      aria-label={t.missedLabel}
      className="flex flex-col gap-3.5 rounded bg-surface p-4"
    >
      <ul className="flex flex-col gap-2.5">
        {row(missed.correctOption, true)}
        {pick !== null && row(pick, false)}
      </ul>
      {targetLine && (
        <p className="flex items-center gap-3 border-t-2 border-rule pt-3.5 text-[22px] leading-tight font-black font-stretch-[80%]">
          <FlagImage flagKey={fact.flag} size="target" />
          {fact.name[locale]}
        </p>
      )}
      <ul
        className={cn(
          "grid grid-cols-2 gap-x-3 gap-y-2.5 text-lg font-semibold",
          !targetLine && "border-t-2 border-rule pt-3.5",
        )}
      >
        {facts.map((f) => {
          const emphasised = f.kind === linked;
          return (
            <li
              key={f.kind}
              className={cn(
                "flex min-w-0 items-center gap-2 [overflow-wrap:anywhere]",
                f.wide && "col-span-2",
              )}
            >
              <Glyph
                kind={f.kind}
                label={f.label}
                className={cn(
                  "size-[22px] shrink-0",
                  emphasised ? "text-emphasis" : "text-foreground-muted",
                )}
              />
              {emphasised ? (
                <strong className="font-black text-emphasis">{f.value}</strong>
              ) : (
                f.value
              )}
            </li>
          );
        })}
      </ul>
    </section>
  );
}
