import type { ReactNode } from "react";
import { messages } from "@/app/messages";
import { useMessages } from "@/lib/i18n/messages";

/** For screen readers only: a visible line would flash on every quick load. */
export function Loading(): ReactNode {
  const t = useMessages(messages);
  return (
    <p role="status" className="sr-only">
      {t.loading}
    </p>
  );
}
