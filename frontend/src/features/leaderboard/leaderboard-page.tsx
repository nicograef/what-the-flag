import { useQuery } from "@tanstack/react-query";
import { CircleAlert, Trophy } from "lucide-react";
import { useRef, type ReactNode } from "react";
import { Link } from "react-router";
import { cn } from "cn";
import { Loading } from "@/app/loading";
import { messages as appMessages } from "@/app/messages";
import { PlayErrorAlert } from "@/app/play-error-alert";
import { Button, buttonClass } from "@/components/ui/button";
import { EmptyState } from "@/components/ui/empty-state";
import { pageTitle } from "@/components/ui/page-title";
import { StatPair } from "@/components/ui/stat-pair";
import { getLeaderboard, type Entry } from "@/features/leaderboard/api";
import { messages } from "@/features/leaderboard/messages";
import { useApiClient } from "@/lib/api";
import { errorMessage } from "@/lib/i18n/error-messages";
import { useLocale } from "@/lib/i18n/locale";
import { useMessages } from "@/lib/i18n/messages";
import { meQuery, type Me } from "@/lib/player";
import { useStartRun } from "@/lib/use-start-run";

function RankRow({ entry }: { entry: Entry }): ReactNode {
  const t = useMessages(messages);
  const topThree = entry.rank <= 3;
  return (
    <li
      aria-current={entry.own === true ? "true" : undefined}
      className={cn(
        "flex min-h-[46px] items-center gap-3 border-b border-rule px-5 last:border-b-0",
        entry.own === true && "outline-2 -outline-offset-2 outline-emphasis",
      )}
    >
      <span
        data-top-three={topThree ? "" : undefined}
        className={cn(
          "flex w-7 shrink-0 items-center justify-center text-[17px] tabular-nums",
          topThree
            ? "size-7 bg-action font-black text-action-ink"
            : "font-extrabold text-foreground-muted",
        )}
      >
        {entry.rank}
      </span>
      <span className="flex min-w-0 flex-1 items-center gap-1.5">
        <span
          className={cn(
            "truncate",
            topThree ? "font-extrabold" : "font-semibold",
          )}
        >
          {entry.name}
        </span>
        {entry.own === true && (
          <span className="shrink-0 text-[15px] font-medium text-foreground-muted">
            {t.youSuffix}
          </span>
        )}
      </span>
      <span className="text-2xl font-black font-stretch-[75%] tabular-nums">
        {entry.score}
      </span>
    </li>
  );
}

function Board({ entries }: { entries: Entry[] }): ReactNode {
  const t = useMessages(messages);
  if (entries.length === 0) {
    return (
      <EmptyState icon={<Trophy />}>
        <p className="text-foreground-muted">{t.empty}</p>
      </EmptyState>
    );
  }
  return (
    <ol className="-mx-5 mt-3.5 flex flex-col border-t-2 border-rule text-[19px]">
      {entries.map((entry, i) => (
        // oxlint-disable-next-line react/no-array-index-key -- names repeat and ranks tie; the position is the entry's identity.
        <RankRow key={i} entry={entry} />
      ))}
    </ol>
  );
}

/** The sticky action: a run under the last name, or home to pick one. */
function PlayAction({ me }: { me: Me | undefined }): ReactNode {
  const app = useMessages(appMessages);
  const lastName = me?.lastName ?? null;
  const start = useStartRun();

  return (
    <div className="sticky bottom-0 -mx-5 mt-auto -mb-6 flex flex-col gap-2 border-t-2 border-rule bg-background px-5 pt-3 pb-[max(1.25rem,env(safe-area-inset-bottom))]">
      {start.isError && <PlayErrorAlert error={start.error} />}
      {lastName === null ? (
        <Link to="/" className={cn(buttonClass(), "w-full")}>
          {app.play}
        </Link>
      ) : (
        <Button
          guarded={start.isPending}
          className="w-full"
          onClick={() => start.mutate(lastName)}
        >
          {app.play}
        </Button>
      )}
    </div>
  );
}

function Failure({
  error,
  retrying,
  onRetry,
}: {
  error: Error;
  retrying: boolean;
  onRetry: () => void;
}): ReactNode {
  const app = useMessages(appMessages);
  const { locale } = useLocale();
  return (
    <EmptyState icon={<CircleAlert />}>
      <p role="alert" className="text-xl font-bold text-balance">
        {errorMessage(error, locale)}
      </p>
      <Button className="w-full" guarded={retrying} onClick={onRetry}>
        {app.retry}
      </Button>
    </EmptyState>
  );
}

export function LeaderboardPage(): ReactNode {
  const t = useMessages(messages);
  const app = useMessages(appMessages);
  const api = useApiClient();
  const me = useQuery(meQuery(api));
  const world = useQuery({
    queryKey: ["leaderboard"],
    queryFn: () => getLeaderboard(api),
  });

  const headingRef = useRef<HTMLHeadingElement>(null);

  let body: ReactNode;
  if (world.isPending) body = <Loading />;
  else if (world.isError) {
    body = (
      <Failure
        error={world.error}
        retrying={world.isFetching}
        onRetry={() => {
          // The retry unmounts its own button; the heading takes the focus.
          headingRef.current?.focus();
          void world.refetch();
        }}
      />
    );
  } else body = <Board entries={world.data.top} />;

  const own = me.data;
  return (
    <section className="flex flex-1 flex-col">
      <div className="flex flex-col gap-3 pt-1">
        <h1
          ref={headingRef}
          tabIndex={-1}
          className={cn(pageTitle, "outline-none")}
        >
          {app.leaderboard}
        </h1>
        {own && own.worldRank !== null && own.worldBest !== null && (
          <StatPair
            cells={[
              { label: t.yourRecord, value: own.worldBest, glyph: "trophy" },
              {
                label: t.yourRank,
                value: own.worldRank,
                glyph: "podium",
                emphasis: true,
              },
            ]}
          />
        )}
      </div>
      {body}
      {!me.isPending && <PlayAction me={own} />}
    </section>
  );
}
