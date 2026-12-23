import { useEffect, useId, useRef, useState, type ReactNode } from "react";
import { cn } from "cn";
import { Glyph } from "@/components/ui/glyphs";
import { AnswerOption, type Mark } from "@/features/play/answer-option";
import type { Question } from "@/features/play/api";
import { Ask, type AskStatus } from "@/features/play/ask";
import { ItemView } from "@/features/play/item-view";
import { typeKinds } from "@/features/play/kinds";
import { messages } from "@/features/play/messages";
import { useLocale } from "@/lib/i18n/locale";
import { useMessages } from "@/lib/i18n/messages";

/** How long after a question renders its options ignore activation. */
const armingMs = 400;

/** The revealed options: the correct one and the player's pick, null for no pick. */
export interface Marks {
  correct: number;
  chosen: number | null;
}

function markOf(marks: Marks | null, sending: number | null, i: number): Mark {
  if (sending !== null) return sending === i ? "sending" : "dimmed";
  if (!marks) return null;
  if (marks.correct === i) return "correct";
  if (marks.chosen === i) return "chosen";
  return "dimmed";
}

/** In px: 64 for a short word, 2 less per letter beyond 8, down to 40; longer words wrap. */
function promptSize(text: string): number {
  return Math.max(40, Math.min(64, 64 - (text.length - 8) * 2));
}

function Prompt({
  question,
}: {
  question: Pick<Question, "type" | "prompt">;
}): ReactNode {
  const t = useMessages(messages);
  const { locale } = useLocale();
  const { prompt } = question;
  if (prompt.kind === "flag") {
    return (
      <ItemView
        item={prompt}
        alt={t.flag}
        width={264}
        height={198}
        className="aspect-4/3 h-auto w-[264px] max-w-full object-cover outline-1 outline-flag-hairline short:h-[min(198px,calc(100svh-450px))] short:w-auto"
      />
    );
  }
  const kind = typeKinds[question.type].prompt;
  const text = prompt.text[locale];
  return (
    <>
      <Glyph
        kind={kind}
        label={t.kinds[kind](1)}
        className="size-[34px] shrink-0 text-foreground-muted"
      />
      <p
        className="leading-none font-black font-stretch-[70%] text-balance text-emphasis hyphens-auto [overflow-wrap:anywhere]"
        style={{ fontSize: `${promptSize(text)}px` }}
      >
        {text}
      </p>
    </>
  );
}

/**
 * A question: its prompt, the ask, the options, the outcome region and a line for what comes next.
 * The outcome region and the line stay mounted across questions, so screen readers hear each
 * change; the options arm afresh for each position.
 */
export function QuestionCard({
  question,
  marks,
  sending,
  status,
  outcome,
  hint,
  disabled,
  onAnswer,
  onHoldChange,
}: {
  question: Pick<Question, "position" | "type" | "prompt" | "options">;
  marks: Marks | null;
  /** The pick a lost connection holds back; the others dim meanwhile. */
  sending: number | null;
  status: AskStatus;
  /** The content of the persistent `role=status` region. */
  outcome: string;
  /** What comes next on a slow network; empty otherwise. */
  hint: string;
  disabled: boolean;
  onAnswer: (option: number) => void;
  onHoldChange: (holding: boolean) => void;
}): ReactNode {
  const t = useMessages(messages);
  const headingRef = useRef<HTMLHeadingElement>(null);
  const promptId = useId();
  const howId = useId();
  const { position } = question;
  const [armedAt, setArmedAt] = useState<number | null>(null);
  const armed = armedAt === position;
  const flagOptions = question.options[0].kind === "flag";

  // A new question takes focus, so a screen reader reads it and Tab reaches its options.
  useEffect(() => {
    headingRef.current?.focus();
    const timer = setTimeout(() => setArmedAt(position), armingMs);
    return () => clearTimeout(timer);
  }, [position]);

  return (
    <>
      <div role="status" className="sr-only">
        {outcome}
      </div>
      <div
        key={position}
        id={promptId}
        className="flex min-h-0 flex-1 flex-col items-center justify-center gap-2.5 py-4 text-center motion-safe:animate-enter short:py-2"
      >
        <Prompt question={question} />
      </div>
      <div className="flex flex-col gap-3.5">
        <Ask
          ref={headingRef}
          question={question}
          status={status}
          describedBy={promptId}
        />
        <p id={howId} className="sr-only">
          {t.answerHow}
        </p>
        <ol
          className={cn(
            "grid min-h-[280px] content-start gap-2",
            flagOptions ? "grid-cols-2" : "grid-cols-1",
          )}
        >
          {question.options.map((option, i) => (
            // oxlint-disable-next-line react/no-array-index-key -- An option is its index; the answer sends that index.
            <li key={`${position}-${i}`}>
              <AnswerOption
                item={option}
                index={i}
                armed={armed}
                answerable={!disabled}
                mark={markOf(marks, sending, i)}
                describedBy={howId}
                onAnswer={onAnswer}
                onHoldChange={onHoldChange}
              />
            </li>
          ))}
        </ol>
      </div>
      <p
        aria-live="polite"
        className="mt-2 text-center text-sm font-semibold text-foreground-muted empty:mt-0"
      >
        {hint}
      </p>
    </>
  );
}
