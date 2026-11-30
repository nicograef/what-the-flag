import { ArrowUpRight } from "lucide-react";
import { useEffect, useId, type ReactNode } from "react";
import { Glyph } from "@/components/ui/glyphs";
import type { DidYouKnowCardData } from "@/features/play/api";
import { messages } from "@/features/play/messages";
import { useLocale } from "@/lib/i18n/locale";
import { useMessages } from "@/lib/i18n/messages";

const cjk = new Set(["ja", "zh", "ko"]);

/** One shipped fact or one phrase set about the missed question's target, with a link to its source. */
export function DidYouKnowCard({
  card,
}: {
  card: DidYouKnowCardData;
}): ReactNode {
  const t = useMessages(messages);
  const { locale } = useLocale();
  const titleId = useId();
  const lang = card.kind === "phrases" ? card.lang.split("-")[0] : "";
  useEffect(() => {
    // Offline or after a deploy the fetch can fail; the words then stay in the system font.
    if (cjk.has(lang)) import("@/noto-cjk.css").catch(() => {});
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
      className="flex flex-col gap-1.5 rounded bg-surface px-4 pt-4 pb-1"
    >
      {card.kind === "fact" ? (
        <>
          <h2 id={titleId} className="text-[15px] font-extrabold text-emphasis">
            {t.dykTitle}
          </h2>
          <p className="text-lg leading-[1.35] font-semibold">
            {card.text[locale]}
          </p>
        </>
      ) : (
        <>
          <h2
            id={titleId}
            aria-label={t.phrasesLabel(card.language[locale])}
            className="mb-1 flex items-center gap-2 text-[22px] leading-none font-black font-stretch-[80%] text-emphasis"
          >
            <Glyph kind="language" className="size-[22px] shrink-0" />
            {card.language[locale]}
          </h2>
          <dl className="flex flex-col">
            {card.words.map((w) => (
              <div
                key={w.key}
                className="flex min-h-[46px] flex-row-reverse items-center justify-between gap-3 border-t border-rule py-[7px]"
              >
                <dt className="shrink-0 text-base text-foreground-muted">
                  {meanings[w.key]}
                </dt>
                <dd
                  lang={card.lang}
                  dir={card.dir}
                  className="flex min-w-0 flex-col gap-0.5 text-left text-2xl leading-[1.15] font-black font-stretch-[80%] [overflow-wrap:anywhere]"
                >
                  {w.word}
                  {w.transliteration !== undefined && (
                    <span
                      aria-hidden="true"
                      lang={`${card.lang.split("-")[0]}-Latn`}
                      dir="ltr"
                      className="text-sm leading-[1.2] font-medium font-stretch-[100%] text-foreground-muted"
                    >
                      {w.transliteration}
                    </span>
                  )}
                </dd>
              </div>
            ))}
          </dl>
        </>
      )}
      {/* Same tab, so Back returns to this result. */}
      <a
        href={card.source.url}
        className="inline-flex min-h-11 items-center gap-1.5 self-start text-sm font-semibold text-foreground-muted"
      >
        {t.source(card.source.name)}
        <ArrowUpRight
          aria-hidden="true"
          className="size-3.5 shrink-0"
          strokeWidth={3}
        />
      </a>
    </aside>
  );
}
