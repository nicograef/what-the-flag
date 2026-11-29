import type { ReactNode } from "react";
import { Link } from "react-router";
import { messages } from "@/app/messages";
import { useMessages } from "@/lib/i18n/messages";

/** The footer of home and the share page. */
export function Footer(): ReactNode {
  const t = useMessages(messages);

  return (
    <footer className="mx-auto w-full max-w-md px-4 pb-[max(0.5rem,env(safe-area-inset-bottom))] text-center text-[13px] text-foreground-muted">
      <Link
        to="/credits"
        className="inline-flex min-h-11 items-center rounded underline decoration-foreground-muted/40 underline-offset-2"
      >
        {t.creditsLink}
      </Link>
    </footer>
  );
}
