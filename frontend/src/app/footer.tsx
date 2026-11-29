import type { ReactNode } from "react";
import { Link } from "react-router";
import { messages } from "@/app/messages";
import { useMessages } from "@/lib/i18n/messages";

const link = "inline-flex min-h-11 items-center rounded";

/** The footer of home and the share page: the owner's site, then the credits page. */
export function Footer(): ReactNode {
  const t = useMessages(messages);

  return (
    <footer className="mx-auto flex w-full max-w-md justify-center gap-6 px-5 pt-1 pb-[max(0.5rem,env(safe-area-inset-bottom))] text-sm text-foreground-muted">
      <a href="https://nicograef.de" className={link}>
        {t.owner}
      </a>
      <Link to="/credits" className={link}>
        {t.creditsLink}
      </Link>
    </footer>
  );
}
