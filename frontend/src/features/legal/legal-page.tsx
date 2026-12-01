import type { ReactNode } from "react";
import { pageTitle } from "@/components/ui/page-title";

export const sectionTitle = "text-[15px] font-extrabold text-emphasis";

/** A legal page's head, its title and intro, over its sections. */
export function LegalPage({
  title,
  intro,
  children,
}: {
  title: string;
  intro: string;
  children: ReactNode;
}): ReactNode {
  return (
    <div className="flex flex-col gap-5 pt-1">
      <div className="flex flex-col gap-2.5">
        <h1 className={pageTitle}>{title}</h1>
        <p className="text-[17px] leading-[1.4] text-foreground-muted">
          {intro}
        </p>
      </div>
      {children}
    </div>
  );
}
