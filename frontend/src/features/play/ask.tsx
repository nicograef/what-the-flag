import { Clock } from "lucide-react";
import type { ReactNode, Ref } from "react";
import { cn } from "cn";
import { Glyph } from "@/components/ui/glyphs";
import type { Question } from "@/features/play/api";
import { isNot, typeKinds } from "@/features/play/kinds";
import { messages } from "@/features/play/messages";
import { useLocale } from "@/lib/i18n/locale";
import { useMessages } from "@/lib/i18n/messages";

/** What ended a question without a pick to mark; the ask slot names it. */
export type AskStatus = "timedOut" | "tooFast" | null;

/**
 * The play page's heading: a tile with the answer's kind and one ask word, named by the full
 * question sentence. A NOT question puts its pill before the word; a timeout or a too-fast answer
 * swaps the slot for a danger tile and the status word.
 */
export function Ask({
  question,
  status,
  describedBy,
  ref,
}: {
  question: Pick<Question, "type" | "prompt">;
  status: AskStatus;
  /** The id of the prompt, which the question sentence only points at. */
  describedBy: string;
  ref: Ref<HTMLHeadingElement>;
}): ReactNode {
  const t = useMessages(messages);
  const { locale } = useLocale();
  const { type, prompt } = question;

  let tile: ReactNode;
  let word: ReactNode;
  if (status === null) {
    tile = <Glyph kind={typeKinds[type].answer} className="size-7" />;
    if (isNot(type)) {
      const { pill, rest } = t.notAsk[type];
      word = (
        <span className="flex flex-wrap items-center gap-x-2 gap-y-1">
          <span className="bg-action px-2 py-1.5 text-action-ink">{pill}</span>
          {rest(prompt.kind === "text" ? prompt.text[locale] : "")}
        </span>
      );
    } else {
      word = t.ask[typeKinds[type].answer];
    }
  } else {
    tile =
      status === "timedOut" ? (
        <Clock aria-hidden="true" className="size-7" strokeWidth={2.4} />
      ) : (
        <Glyph kind="too_fast" className="size-7" />
      );
    word = status === "timedOut" ? t.timedOut : t.tooFastShort;
  }

  return (
    <h1
      ref={ref}
      tabIndex={-1}
      aria-label={t.questions[type]}
      aria-describedby={describedBy}
      className="flex items-center gap-3 text-[32px] leading-none font-extrabold font-stretch-[80%] outline-none"
    >
      <span
        className={cn(
          "flex size-11 shrink-0 items-center justify-center",
          status === null
            ? "bg-action text-action-ink"
            : "bg-danger text-danger-ink",
        )}
      >
        {tile}
      </span>
      {word}
    </h1>
  );
}
