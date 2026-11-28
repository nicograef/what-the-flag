import type { ReactNode } from "react";
import { messages } from "@/features/play/messages";
import { useMessages } from "@/lib/i18n/messages";

/**
 * NICHT / NOT on the top edge of a NOT question's prompt. The question sentence carries the word too,
 * so screen readers skip the pill.
 */
export function NotPill(): ReactNode {
  const t = useMessages(messages);

  return (
    <span
      aria-hidden="true"
      className="rounded-full bg-negation px-3 py-0.5 text-[13px] font-extrabold tracking-wide text-negation-ink"
    >
      {t.notPill}
    </span>
  );
}
