import { useQuery } from "@tanstack/react-query";
import { WifiOff } from "lucide-react";
import { useRef, type ReactNode } from "react";
import { cn } from "cn";
import { Loading } from "@/app/loading";
import { messages as appMessages } from "@/app/messages";
import { Banner } from "@/components/ui/banner";
import { StatPair, type StatCell } from "@/components/ui/stat-pair";
import { InstallRow } from "@/features/play/install-row";
import { messages } from "@/features/play/messages";
import { NameForm } from "@/features/play/name-form";
import { useApiClient } from "@/lib/api";
import { errorMessage } from "@/lib/i18n/error-messages";
import { useLocale } from "@/lib/i18n/locale";
import { useMessages } from "@/lib/i18n/messages";
import { meQuery, type Me } from "@/lib/player";

/** Stripe colours, top to bottom or left to right, by country code; "disc" is Japan's red disc on white. */
const gridFlags: {
  code: string;
  stripes: string[];
  vertical?: boolean;
  disc?: string;
}[] = [
  { code: "de", stripes: ["#000000", "#DD0000", "#FFCE00"] },
  { code: "fr", stripes: ["#0055A4", "#FFFFFF", "#EF4135"], vertical: true },
  { code: "jp", stripes: ["#FFFFFF"], disc: "#BC002D" },
  { code: "ua", stripes: ["#0057B7", "#FFD700"] },
  { code: "it", stripes: ["#009246", "#FFFFFF", "#CE2B37"], vertical: true },
  { code: "ee", stripes: ["#0072CE", "#000000", "#FFFFFF"] },
  { code: "at", stripes: ["#C8102E", "#FFFFFF", "#C8102E"] },
  { code: "ng", stripes: ["#008751", "#FFFFFF", "#008751"], vertical: true },
  { code: "lt", stripes: ["#FDB913", "#006A44", "#C1272D"] },
  { code: "be", stripes: ["#000000", "#FAE042", "#ED2939"], vertical: true },
  { code: "pl", stripes: ["#FFFFFF", "#DC143C"] },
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
          key={flag.code}
          className={cn(
            "relative flex aspect-[4/3] items-center justify-center",
            flag.vertical !== true && "flex-col",
            i >= 7 && "compact:hidden",
          )}
        >
          {flag.stripes.map((colour, j) => (
            <div
              // oxlint-disable-next-line react/no-array-index-key -- A stripe is its position; colours repeat and the list never reorders.
              key={j}
              className="self-stretch"
              style={{ background: colour, flex: 1 }}
            />
          ))}
          {flag.disc !== undefined && (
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

/** The one home screen: record and rank once the player has an ended run, else a rule sentence. */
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
 * The start page: a danger banner when `/api/me` fails without earlier data, else the home screen in the state the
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
  const pageRef = useRef<HTMLDivElement>(null);

  let page: ReactNode;
  if (me.isPending) page = <Loading />;
  else if (me.data === undefined) {
    page = (
      <Banner
        tone="danger"
        icon={<WifiOff aria-hidden="true" />}
        action={{
          label: app.retry,
          onClick: () => {
            // The retry unmounts its own button; the page takes the focus.
            pageRef.current?.focus();
            void me.refetch();
          },
        }}
      >
        {errorMessage(me.error, locale)}
      </Banner>
    );
  } else page = <Home me={me.data} fromShare={fromShare} />;

  return (
    <div
      ref={pageRef}
      tabIndex={-1}
      className="flex flex-1 flex-col outline-none"
    >
      {page}
    </div>
  );
}
