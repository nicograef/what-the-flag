import { Check, Lightbulb, X } from "lucide-react";
import { useId, type ReactNode } from "react";
import { cn } from "cn";
import { isTooFast, type RunResultData } from "@/features/play/api";
import {
  learningSentence,
  neighbourNames,
} from "@/features/play/learning-sentence";
import { messages } from "@/features/play/messages";
import { useLocale } from "@/lib/i18n/locale";
import { useMessages } from "@/lib/i18n/messages";

type Missed = NonNullable<RunResultData["last"]>;
type Fact = NonNullable<RunResultData["fact"]>;

/** One side of the comparison: a flag with its country, or a chip with the option's label. */
function Choice({
  missed,
  option,
  correct,
  country,
}: {
  missed: Missed;
  option: number;
  correct: boolean;
  /** The flag's country, captioned under a flag option. */
  country: string;
}): ReactNode {
  const t = useMessages(messages);
  const { locale } = useLocale();
  const item = missed.options[option];
  const Icon = correct ? Check : X;
  const label = correct ? t.learnCorrect : t.learnPick;

  if (item.kind === "flag") {
    return (
      <div className="flex flex-col items-center gap-1.5">
        <span className="sr-only">{label}</span>
        <img
          src={`/flags/${item.flagKey}.svg`}
          alt={country}
          width={112}
          height={84}
          draggable={false}
          className={cn(
            "h-[84px] w-28 rounded-lg object-cover",
            correct
              ? "shadow-[0_0_0_3px_var(--color-success)]"
              : "shadow-[0_0_0_3px_var(--color-danger)]",
          )}
        />
        <span
          aria-hidden="true"
          className="flex items-center gap-1 text-[17px] font-extrabold"
        >
          <Icon
            className={cn(
              "size-[18px]",
              correct ? "text-success" : "text-danger",
            )}
            strokeWidth={3.2}
          />
          {country}
        </span>
      </div>
    );
  }
  return (
    <div className="flex min-w-0 flex-auto flex-col">
      <span className="sr-only">{label}</span>
      <span
        className={cn(
          "flex min-h-11 items-center gap-1.5 rounded-chip px-3 text-base font-extrabold hyphens-auto [overflow-wrap:break-word]",
          correct ? "bg-success text-success-ink" : "bg-danger text-danger-ink",
        )}
      >
        <Icon
          aria-hidden="true"
          className="size-[18px] shrink-0"
          strokeWidth={3.2}
        />
        {item.text[locale]}
      </span>
    </div>
  );
}

/**
 * What to remember from the missed question: the correct option beside the pick, one sentence
 * and the target's facts. A too-fast pick, which chose the correct option, shows that one only.
 */
export function LearningCard({
  missed,
  fact,
  end,
}: {
  missed: Missed;
  fact: Fact;
  end: "wrong" | "timeout";
}): ReactNode {
  const t = useMessages(messages);
  const { locale } = useLocale();
  const titleId = useId();
  const pick =
    missed.chosenOption !== null && !isTooFast(missed)
      ? missed.chosenOption
      : null;
  const flags = missed.options[0].kind === "flag";
  // Flag captions already name the pick's country, which is all a flag pick sentence says.
  const sentence =
    flags && end === "wrong" && pick !== null && fact.chosenCountry !== null
      ? null
      : learningSentence(locale, missed, fact, end);
  const facts: [string, string][] = [
    [t.factCapital, fact.capital[locale]],
    [t.factRegion, fact.region[locale]],
    [
      t.factLanguages(fact.languages.length),
      fact.languages.map((l) => l[locale]).join(", "),
    ],
    [
      t.factCurrencies(fact.currencies.length),
      fact.currencies.map((c) => c[locale]).join(", "),
    ],
  ];
  if (fact.callingCode !== null) {
    facts.push([t.factCallingCode, fact.callingCode]);
  }
  if (fact.neighbours.length > 0) {
    facts.push([
      t.factNeighbours(fact.neighbours.length),
      neighbourNames(fact, locale).join(", "),
    ]);
  }

  return (
    <section
      aria-labelledby={titleId}
      className="flex flex-col gap-3 rounded-card bg-surface p-4"
    >
      <h2
        id={titleId}
        className="flex items-center gap-2 text-[15px] font-extrabold text-accent"
      >
        <Lightbulb aria-hidden="true" className="size-5" />
        {t.learnTitle}
      </h2>
      {/* Chips take their content width and stack only when both names do not fit side by side. */}
      <div className={cn("flex flex-wrap gap-2.5", flags && "justify-around")}>
        <Choice
          missed={missed}
          option={missed.correctOption}
          correct
          country={fact.name[locale]}
        />
        {pick !== null && (
          <Choice
            missed={missed}
            option={pick}
            correct={false}
            country={fact.chosenCountry?.[locale] ?? ""}
          />
        )}
      </div>
      {sentence !== null && (
        <p className="text-[17px] leading-snug">{sentence}</p>
      )}
      <div className="flex flex-col gap-1.5 border-t-2 border-surface-2 pt-3">
        <p className="flex items-center gap-2 text-[17px] font-extrabold">
          <img
            src={`/flags/${fact.flag}.svg`}
            alt=""
            width={32}
            height={24}
            draggable={false}
            className="h-6 w-8 rounded-sm object-cover ring-1 ring-black/40"
          />
          {fact.name[locale]}
        </p>
        <dl className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-0.5 text-[15px]">
          {facts.map(([term, value]) => (
            <div key={term} className="contents">
              <dt className="text-foreground-muted">{term}</dt>
              <dd className="font-semibold">{value}</dd>
            </div>
          ))}
        </dl>
      </div>
    </section>
  );
}
