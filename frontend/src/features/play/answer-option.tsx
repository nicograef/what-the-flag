import { Check, LoaderCircle, X } from "lucide-react";
import type { ReactNode } from "react";
import { cn } from "cn";
import { HoldFill, holdSurface, useHold } from "@/components/ui/hold-button";
import type { Item } from "@/features/play/api";
import { ItemView } from "@/features/play/item-view";
import { messages } from "@/features/play/messages";
import { useMessages } from "@/lib/i18n/messages";

/** How an option shows: revealed, or on its way to the server; null otherwise. */
export type Mark = "correct" | "chosen" | "dimmed" | "sending" | null;

/** The reveal's check or cross: inline after a text option, on a disc at a flag tile's top right. */
function MarkIcon({
  mark,
  flag,
}: {
  mark: "correct" | "chosen";
  flag: boolean;
}): ReactNode {
  const Icon = mark === "correct" ? Check : X;
  if (!flag) {
    return (
      <Icon
        aria-hidden="true"
        className={cn(
          "size-[26px] shrink-0",
          mark === "chosen" && "text-danger",
        )}
        strokeWidth={3}
        strokeLinecap="square"
      />
    );
  }
  return (
    <span
      aria-hidden="true"
      className="absolute top-2 right-2 flex size-[30px] items-center justify-center rounded-full bg-foreground"
    >
      <Icon
        className={cn(
          "size-5",
          mark === "correct" ? "text-success" : "text-danger",
        )}
        strokeWidth={3}
        strokeLinecap="square"
      />
    </span>
  );
}

/**
 * One answer. A touch or pen holds it for 200 ms; a click, Enter or Space answers at once.
 * While `armed` is false, or once answered, it is `aria-disabled` and ignores activation.
 */
export function AnswerOption({
  item,
  index,
  armed,
  answerable,
  mark,
  describedBy,
  onAnswer,
  onHoldChange,
}: {
  item: Item;
  index: number;
  armed: boolean;
  answerable: boolean;
  mark: Mark;
  describedBy: string;
  onAnswer: (option: number) => void;
  onHoldChange: (holding: boolean) => void;
}): ReactNode {
  const t = useMessages(messages);
  const ready = armed && answerable;
  const { holding, handlers } = useHold({
    ready,
    onCommit: () => onAnswer(index),
    onHoldChange,
  });
  const flag = item.kind === "flag";

  return (
    <button
      type="button"
      data-option=""
      aria-disabled={!ready || undefined}
      aria-describedby={describedBy}
      className={cn(
        "relative flex w-full items-center overflow-hidden rounded border-3 border-transparent text-left transition-opacity duration-200 motion-reduce:transition-none",
        holdSurface,
        flag
          ? "h-[136px] p-[5px]"
          : "min-h-16 justify-between gap-3 px-[15px] py-2 text-[22px] leading-tight font-bold hyphens-auto [overflow-wrap:anywhere]",
        mark === "correct"
          ? "bg-success font-extrabold text-success-ink"
          : "bg-option text-foreground",
        mark === "chosen" && "border-danger text-danger",
        mark === "dimmed" && "opacity-35",
        (mark === "sending" || holding) && "border-emphasis",
        !armed && "opacity-30",
      )}
      {...handlers}
    >
      {holding && <HoldFill up={flag} className="bg-emphasis/32" />}
      <span
        className={cn(
          "relative flex min-w-0 items-center",
          flag && "size-full",
        )}
      >
        <ItemView
          item={item}
          alt={t.flagOption(index + 1)}
          width={160}
          height={120}
          className="size-full object-cover outline-1 outline-flag-hairline"
        />
      </span>
      {mark === "correct" && (
        <>
          <MarkIcon mark="correct" flag={flag} />
          <span className="sr-only">, {t.correctAnswer}</span>
        </>
      )}
      {mark === "sending" && (
        <>
          <LoaderCircle
            aria-hidden="true"
            className="size-6 shrink-0 text-foreground motion-safe:animate-spin"
            strokeWidth={3}
          />
          <span className="sr-only">, {t.sending}</span>
        </>
      )}
      {mark === "chosen" && (
        <>
          <MarkIcon mark="chosen" flag={flag} />
          <span className="sr-only">, {t.yourAnswer}</span>
        </>
      )}
    </button>
  );
}
