import type { ReactNode } from "react";
import { cn } from "cn";
import { gapCount } from "@/features/play/gap";
import { messages } from "@/features/play/messages";
import { useMessages } from "@/lib/i18n/messages";

/** The line under the streak pill: the questions to the record, the tie, then the record beaten. */
export function GapPill({
  record,
  score,
}: {
  record: number;
  score: number;
}): ReactNode {
  const t = useMessages(messages);
  const n = gapCount(record, score);
  const text = n > 1 ? t.recordIn(n) : n === 1 ? t.recordTied : t.recordNew;

  return (
    <p
      className={cn(
        "text-[13px] font-bold",
        n <= 0 ? "text-emphasis" : "text-foreground-muted",
      )}
    >
      {text}
    </p>
  );
}
