import type { ReactNode } from "react";
import { ArrowUpRight } from "lucide-react";
import { messages } from "@/app/messages";
import { useMessages } from "@/lib/i18n/messages";

const noticeUrl = "https://github.com/nicograef/what-the-flag/blob/main/NOTICE";

const sectionTitle = "text-[15px] font-extrabold text-emphasis";

/** The data sources and licences the data licence requires, and the reserved legal section. */
export function CreditsPage(): ReactNode {
  const t = useMessages(messages);

  return (
    <div className="flex flex-col gap-5 pt-1">
      <div className="flex flex-col gap-2.5">
        <h1 className="text-5xl leading-none font-black font-stretch-[70%]">
          {t.creditsLink}
        </h1>
        <p className="text-[17px] leading-[1.4] text-foreground-muted">
          {t.creditsIntro}
        </p>
      </div>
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
      <section aria-labelledby="legal">
        <h2 id="legal" className={sectionTitle}>
          {t.legalTitle}
        </h2>
      </section>
    </div>
  );
}
