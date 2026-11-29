import { useQuery } from "@tanstack/react-query";
import { WifiOff } from "lucide-react";
import { useRef, type ReactNode } from "react";
import { messages as appMessages } from "@/app/messages";
import { Banner } from "@/components/ui/banner";
import { InstallRow } from "@/features/install/install-row";
import { meQuery, type Me } from "@/features/play/api";
import { messages } from "@/features/play/messages";
import { NameForm } from "@/features/play/name-form";
import { useApiClient } from "@/lib/api";
import { errorMessage } from "@/lib/i18n/error-messages";
import { useLocale } from "@/lib/i18n/locale";
import { useMessages } from "@/lib/i18n/messages";

/** Three tilted flags in CSS stripes; decoration only. */
function FlagCollage(): ReactNode {
  const card =
    "absolute flex overflow-hidden rounded-lg shadow-[0_8px_24px_rgb(0_0_0/0.4)]";
  return (
    <div
      aria-hidden="true"
      className="relative h-[140px] w-[240px] short:hidden"
    >
      <div className={`${card} top-6 left-0 h-[84px] w-28 -rotate-12 flex-col`}>
        <div className="flex-1 bg-black" />
        <div className="flex-1 bg-[#DD0000]" />
        <div className="flex-1 bg-[#FFCE00]" />
      </div>
      <div className={`${card} top-6 right-0 h-[84px] w-28 rotate-12`}>
        <div className="flex-1 bg-[#002B7F]" />
        <div className="flex-1 bg-[#FCD116]" />
        <div className="flex-1 bg-[#CE1126]" />
      </div>
      <div
        className={`${card} top-0 left-[54px] h-[99px] w-[132px] shadow-[0_12px_32px_rgb(0_0_0/0.5)] outline-3 outline-foreground`}
      >
        <div className="flex-1 bg-[#169B62]" />
        <div className="flex-1 bg-white" />
        <div className="flex-1 bg-[#FF883E]" />
      </div>
    </div>
  );
}

function FirstVisit(): ReactNode {
  const t = useMessages(messages);
  const rules = [t.rule1, t.rule2, t.rule3];

  return (
    <section className="flex flex-1 flex-col gap-6 short:gap-4">
      <div className="flex flex-1 flex-col items-center justify-center gap-[18px] text-center">
        <FlagCollage />
        <h1 className="max-w-[11ch] text-[44px] leading-none font-extrabold text-balance short:text-[34px]">
          {t.headline}
        </h1>
        <ul className="flex flex-col gap-1 text-[17px] text-foreground-soft">
          {rules.map((rule) => (
            <li key={rule}>{rule}</li>
          ))}
        </ul>
      </div>
      <NameForm lastName={null} action="start" />
    </section>
  );
}

function Returning({ me }: { me: Me }): ReactNode {
  const t = useMessages(messages);
  const playRef = useRef<HTMLButtonElement>(null);

  return (
    <section className="flex flex-1 flex-col gap-3.5">
      <div className="flex flex-1 flex-col items-center justify-center gap-1 text-center">
        {me.best === null ? (
          <h1 className="sr-only">{t.headline}</h1>
        ) : (
          <>
            <h1 className="text-[17px] text-foreground-muted">
              {t.yourRecord}
            </h1>
            <p className="text-[96px] leading-[0.9] font-extrabold tabular-nums">
              {me.best}
            </p>
          </>
        )}
        {me.worldRank !== null && (
          <p className="mt-1.5 text-[15px] text-foreground-soft">
            {t.worldRankMeta(me.worldRank)}
          </p>
        )}
      </div>
      <NameForm lastName={me.lastName} action="play" playRef={playRef} />
      <InstallRow onGone={() => playRef.current?.focus()} />
    </section>
  );
}

/**
 * The start page: the first-visit layout while the server knows no name, a danger banner while
 * `/api/me` fails, and the returning layout with the record and a one-press Play otherwise.
 */
export function HomePage(): ReactNode {
  const api = useApiClient();
  const me = useQuery(meQuery(api));
  const app = useMessages(appMessages);
  const { locale } = useLocale();

  if (me.isPending) return null;
  if (me.isError) {
    return (
      <Banner
        tone="danger"
        icon={<WifiOff aria-hidden="true" />}
        action={{ label: app.retry, onClick: () => void me.refetch() }}
      >
        {errorMessage(me.error, locale)}
      </Banner>
    );
  }
  if (!me.data.lastName) return <FirstVisit />;
  return <Returning me={me.data} />;
}
