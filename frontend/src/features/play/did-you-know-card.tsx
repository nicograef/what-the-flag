import { Globe, MessageCircle } from "lucide-react";
import { useEffect, useId, type ReactNode } from "react";
import type { DidYouKnowCardData } from "@/features/play/api";
import { messages } from "@/features/play/messages";
import { useLocale } from "@/lib/i18n/locale";
import { useMessages } from "@/lib/i18n/messages";

const cjk = new Set(["ja", "zh", "ko"]);

/**
 * One shipped fact or one phrase set about the missed question's target, with a link to its source.
 * `country` is the target's name in the reader's locale.
 */
export function DidYouKnowCard({
  card,
  country,
}: {
  card: DidYouKnowCardData;
  country: string;
}): ReactNode {
  const t = useMessages(messages);
  const { locale } = useLocale();
  const titleId = useId();
  const Icon = card.kind === "fact" ? Globe : MessageCircle;
  const lang = card.kind === "phrases" ? card.lang.split("-")[0]! : "";
  useEffect(() => {
    // Offline or after a deploy the fetch can fail; the words then stay in the system font.
    if (cjk.has(lang)) import("@/noto-cjk.css").catch(() => undefined);
  }, [lang]);
  const meanings = {
    hello: t.phraseHello,
    thanks: t.phraseThanks,
    bye: t.phraseBye,
    yes: t.phraseYes,
    no: t.phraseNo,
  };
  return (
    <aside
      aria-labelledby={titleId}
      className="flex gap-3 rounded-card bg-info-surface px-4 py-3.5"
    >
      <Icon aria-hidden="true" className="mt-0.5 size-6 shrink-0 text-info" />
      <div className="flex min-w-0 flex-1 flex-col gap-0.5">
        <h2 id={titleId} className="text-[15px] font-extrabold text-info">
          {card.kind === "fact" ? t.dykTitle : t.phrasesTitle(country)}
        </h2>
        {card.kind === "fact" ? (
          <p className="text-base leading-snug">{card.text[locale]}</p>
        ) : (
          <>
            <dl className="mt-1.5 grid grid-cols-[repeat(auto-fill,minmax(4.5rem,1fr))] gap-1.5 text-center">
              {card.words.map((w) => (
                <div
                  key={w.key}
                  className="flex flex-col-reverse justify-end rounded-xl bg-info-surface-2 px-1 py-2"
                >
                  <dt className="text-[13px] text-foreground-muted">
                    {meanings[w.key]}
                  </dt>
                  <dd
                    lang={card.lang}
                    dir={card.dir}
                    className="text-[17px] leading-snug font-extrabold [overflow-wrap:anywhere] text-foreground"
                  >
                    {w.word}
                    {w.transliteration && (
                      <span
                        aria-hidden="true"
                        lang={`${card.lang}-Latn`}
                        dir="ltr"
                        className="block text-[13px] font-normal text-foreground-muted"
                      >
                        {w.transliteration}
                      </span>
                    )}
                  </dd>
                </div>
              ))}
            </dl>
            <p className="mt-1.5 text-[13px] text-foreground-muted">
              {t.phrasesLanguage(card.language[locale])}
            </p>
          </>
        )}
        {/* Same tab, so Back returns to this result. */}
        <a
          href={card.source.url}
          className="inline-flex min-h-11 items-center self-start text-[13px] font-semibold text-foreground-muted underline underline-offset-2"
        >
          {t.source(card.source.name)}
        </a>
      </div>
    </aside>
  );
}
