import type { ReactNode } from "react";
import { ArrowUpRight } from "lucide-react";
import { messages as appMessages } from "@/app/messages";
import { creditsMessages } from "@/features/legal/messages";
import { LegalPage, sectionTitle } from "@/features/legal/legal-page";
import { useMessages } from "@/lib/i18n/messages";

const noticeUrl = "https://github.com/nicograef/what-the-flag/blob/main/NOTICE";

/** The data sources and licences the data licence requires. */
export function CreditsPage(): ReactNode {
  const app = useMessages(appMessages);
  const t = useMessages(creditsMessages);

  return (
    <LegalPage title={app.creditsLink} intro={t.creditsIntro}>
      <section aria-labelledby="sources" className="flex flex-col gap-1.5">
        <h2 id="sources" className={sectionTitle}>
          {t.sourcesTitle}
        </h2>
        <ul className="flex flex-col border-b border-rule">
          {t.sources.map((source) => (
            <li
              key={source.name}
              className="flex min-h-14 items-center justify-between gap-3 border-t border-rule py-2"
            >
              <span className="flex min-w-0 flex-col gap-0.5">
                <a
                  href={source.url}
                  className="inline-flex min-h-11 w-fit items-center text-[19px] font-extrabold hover:text-emphasis"
                >
                  {source.name}
                </a>
                <span className="text-[15px] text-foreground-muted">
                  {source.provides}
                </span>
              </span>
              <span className="shrink-0 text-[15px] font-bold text-foreground-muted">
                {source.licence}
              </span>
            </li>
          ))}
        </ul>
      </section>
      <section aria-labelledby="licence" className="flex flex-col gap-1.5">
        <h2 id="licence" className={sectionTitle}>
          {t.licenceTitle}
        </h2>
        <p className="text-[17px] leading-[1.4]">{t.licenceText}</p>
        <a
          href={noticeUrl}
          className="inline-flex min-h-11 w-fit items-center gap-1.5 font-bold text-emphasis"
        >
          {t.noticeLink}
          <ArrowUpRight aria-hidden="true" className="size-4" strokeWidth={3} />
        </a>
      </section>
    </LegalPage>
  );
}
