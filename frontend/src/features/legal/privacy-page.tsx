import type { ReactNode } from "react";
import { messages as appMessages } from "@/app/messages";
import { LegalPage, sectionTitle } from "@/features/legal/legal-page";
import { contactEmail, messages } from "@/features/legal/messages";
import { useMessages } from "@/lib/i18n/messages";

export function PrivacyPage(): ReactNode {
  const app = useMessages(appMessages);
  const t = useMessages(messages);

  return (
    <LegalPage title={app.privacyLink} intro={t.intro}>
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
    </LegalPage>
  );
}
