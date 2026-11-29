import { useQuery } from "@tanstack/react-query";
import { WifiOff } from "lucide-react";
import { useRef, type ReactNode } from "react";
import { cn } from "cn";
import { messages as appMessages } from "@/app/messages";
import { Banner } from "@/components/ui/banner";
import { StatPair, type StatCell } from "@/components/ui/stat-pair";
import { InstallRow } from "@/features/install/install-row";
import { meQuery, type Me } from "@/features/play/api";
import { messages } from "@/features/play/messages";
import { NameForm } from "@/features/play/name-form";
import { useApiClient } from "@/lib/api";
import { errorMessage } from "@/lib/i18n/error-messages";
import { useLocale } from "@/lib/i18n/locale";
import { useMessages } from "@/lib/i18n/messages";

/** Stripe colours, top to bottom or left to right; "disc" is Japan's red disc on white. */
const gridFlags: { stripes: string[]; vertical?: boolean; disc?: string }[] = [
  { stripes: ["#000000", "#DD0000", "#FFCE00"] },
  { stripes: ["#0055A4", "#FFFFFF", "#EF4135"], vertical: true },
  { stripes: ["#FFFFFF"], disc: "#BC002D" },
  { stripes: ["#0057B7", "#FFD700"] },
  { stripes: ["#009246", "#FFFFFF", "#CE2B37"], vertical: true },
  { stripes: ["#0072CE", "#000000", "#FFFFFF"] },
  { stripes: ["#C8102E", "#FFFFFF", "#C8102E"] },
  { stripes: ["#008751", "#FFFFFF", "#008751"], vertical: true },
  { stripes: ["#FDB913", "#006A44", "#C1272D"] },
  { stripes: ["#000000", "#FAE042", "#ED2939"], vertical: true },
  { stripes: ["#FFFFFF", "#DC143C"] },
];

/** Eleven CSS-striped flags and a question mark; decoration only. Up to 700 px of height it drops the third row of
 * flags, so the question mark closes the second; up to 640 px it hides. */
export function FlagGrid(): ReactNode {
  return (
    <div
      aria-hidden="true"
      className="grid grid-cols-4 outline-flag-hairline short:hidden [@media(prefers-color-scheme:light)]:outline-1"
    >
      {gridFlags.map((flag, i) => (
        <div
          key={i}
          className={cn(
            "relative flex aspect-[4/3] items-center justify-center",
            !flag.vertical && "flex-col",
            i >= 7 && "compact:hidden",
          )}
        >
          {flag.stripes.map((colour, j) => (
            <div
              key={j}
              className="self-stretch"
              style={{ background: colour, flex: 1 }}
            />
          ))}
          {flag.disc && (
            <div
              className="absolute aspect-square h-[58%] rounded-full"
              style={{ background: flag.disc }}
            />
          )}
        </div>
      ))}
      <div className="flex aspect-[4/3] items-center justify-center bg-tile">
        <span className="text-[44px] font-black text-accent font-stretch-[75%]">
          ?
        </span>
      </div>
    </div>
  );
}

const headline =
  "text-[60px] leading-[0.95] font-black text-balance font-stretch-[70%]";

/** The one home screen: a rule sentence for an unknown player, record and rank for a known one. */
function Home({ me, fromShare }: { me: Me; fromShare: boolean }): ReactNode {
  const t = useMessages(messages);
  const playRef = useRef<HTMLButtonElement>(null);
  const known = me.lastName !== null;
  const cells: StatCell[] = [];
  if (me.best !== null) {
    cells.push({ label: t.record, value: me.best, glyph: "trophy" });
    if (me.worldRank !== null) {
      cells.push({
        label: t.rank,
        value: me.worldRank,
        glyph: "podium",
        to: "/leaderboard",
        emphasis: true,
      });
    }
  }

  return (
    <section className="flex flex-1 flex-col gap-3">
      <FlagGrid />
      <div className="flex flex-1 flex-col justify-center gap-2.5">
        <h1 className={headline}>{t.headline}</h1>
        {known && cells.length > 0 ? (
          <StatPair cells={cells} />
        ) : (
          <p className="text-lg leading-[1.35] text-foreground-muted">
            {t.rules}
          </p>
        )}
      </div>
      <NameForm
        lastName={me.lastName}
        action={known ? "play" : "start"}
        playRef={playRef}
        fromShare={fromShare}
      />
      {known && <InstallRow onGone={() => playRef.current?.focus()} />}
    </section>
  );
}

/**
 * The start page: a danger banner while `/api/me` fails, else the home screen in the state the
 * player's last name picks. The share page renders it for a share it cannot find.
 */
export function HomePage({
  fromShare = false,
}: {
  fromShare?: boolean;
}): ReactNode {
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
  return <Home me={me.data} fromShare={fromShare} />;
}
