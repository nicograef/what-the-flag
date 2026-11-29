import { Globe } from "lucide-react";
import { useId, type ReactNode } from "react";
import type { DidYouKnowCardData } from "@/features/play/api";
import { messages } from "@/features/play/messages";
import { useLocale } from "@/lib/i18n/locale";
import { useMessages } from "@/lib/i18n/messages";

/** One shipped fact about the missed question's target, with a link to its source. */
export function DidYouKnowCard({
  card,
}: {
  card: DidYouKnowCardData;
}): ReactNode {
  const t = useMessages(messages);
  const { locale } = useLocale();
  const titleId = useId();
  return (
    <aside
      aria-labelledby={titleId}
      className="flex gap-3 rounded-card bg-info-surface px-4 py-3.5"
    >
      <Globe aria-hidden="true" className="mt-0.5 size-6 shrink-0 text-info" />
      <div className="flex flex-col gap-0.5">
        <h2 id={titleId} className="text-[15px] font-extrabold text-info">
          {t.dykTitle}
        </h2>
        <p className="text-base leading-snug">{card.text[locale]}</p>
        {/* Same tab, so Back returns to this result. */}
        <a
          href={card.source.url}
          className="inline-flex min-h-11 items-center self-start text-[15px] font-semibold text-foreground-muted underline underline-offset-2"
        >
          {t.source(card.source.name)}
        </a>
      </div>
    </aside>
  );
}
