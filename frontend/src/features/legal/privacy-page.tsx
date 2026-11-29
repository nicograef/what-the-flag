import type { ReactNode } from "react";
import { contactEmail, messages } from "@/features/legal/messages";
import { useMessages } from "@/lib/i18n/messages";

const sectionTitle = "text-[15px] font-extrabold text-emphasis";

/** The privacy notice: what the site processes, why, and how to reach the owner. */
export function PrivacyPage(): ReactNode {
  const t = useMessages(messages);

  return (
    <div className="flex flex-col gap-5 pt-1">
      <div className="flex flex-col gap-2.5">
        <h1 className="text-5xl leading-none font-black font-stretch-[70%]">
          {t.title}
        </h1>
        <p className="text-[17px] leading-[1.4] text-foreground-muted">
          {t.intro}
        </p>
      </div>
      {t.sections.map((section) => (
        <section
          key={section.title}
          aria-label={section.title}
          className="flex flex-col gap-1.5"
        >
          <h2 className={sectionTitle}>{section.title}</h2>
          {section.paragraphs.map((paragraph) => (
            <p key={paragraph} className="text-[17px] leading-[1.4]">
              {paragraph}
            </p>
          ))}
        </section>
      ))}
      <section aria-label={t.contactLabel} className="flex flex-col gap-1.5">
        <h2 className={sectionTitle}>{t.contactLabel}</h2>
        <a
          href={`mailto:${contactEmail}`}
          className="inline-flex min-h-11 w-fit items-center font-bold text-emphasis"
        >
          {contactEmail}
        </a>
      </section>
    </div>
  );
}
