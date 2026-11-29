import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CircleAlert, Trophy } from "lucide-react";
import type { ReactNode } from "react";
import { Link, useNavigate } from "react-router";
import { cn } from "cn";
import { messages as appMessages } from "@/app/messages";
import { Button, buttonClass } from "@/components/ui/button";
import { EmptyState } from "@/components/ui/empty-state";
import { StatPair } from "@/components/ui/stat-pair";
import { getLeaderboard, type Entry } from "@/features/leaderboard/api";
import { messages } from "@/features/leaderboard/messages";
import { meKey, meQuery, startRun, type Me } from "@/features/play/api";
import { messages as playMessages, playError } from "@/features/play/messages";
import { useApiClient } from "@/lib/api";
import { errorMessage } from "@/lib/i18n/error-messages";
import { useLocale } from "@/lib/i18n/locale";
import { useMessages } from "@/lib/i18n/messages";

/** A ranked player: rank, name and score; ranks 1 to 3 sit on a square, the own row is outlined and current. */
function RankRow({ entry }: { entry: Entry }): ReactNode {
  const t = useMessages(messages);
  const topThree = entry.rank <= 3;
  return (
    <li
      aria-current={entry.own ? "true" : undefined}
      className={cn(
        "flex min-h-[46px] items-center gap-3 border-b border-rule px-5 last:border-b-0",
        entry.own && "outline-2 -outline-offset-2 outline-emphasis",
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
        {entry.own && (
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
        // Names repeat and ranks tie; the position is the entry's identity.
        <RankRow key={i} entry={entry} />
      ))}
    </ol>
  );
}

/** The sticky action: a run under the last name, or home to pick one. */
function PlayAction({ me }: { me: Me | undefined }): ReactNode {
  const play = useMessages(playMessages);
  const { locale } = useLocale();
  const api = useApiClient();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const lastName = me?.lastName ?? null;
  const start = useMutation({
    mutationFn: (name: string) => startRun(api, { name }),
    onSuccess: async ({ runId }) => {
      void queryClient.invalidateQueries({
        queryKey: meKey,
        refetchType: "none",
      });
      await navigate(`/play/${runId}`);
    },
  });

  return (
    <div className="sticky bottom-0 -mx-5 mt-auto -mb-6 flex flex-col gap-2 border-t-2 border-rule bg-background px-5 pt-3 pb-[max(1.25rem,env(safe-area-inset-bottom))]">
      {start.isError && (
        <p role="alert" className="text-[15px] text-danger">
          {playError(start.error, locale)}
        </p>
      )}
      {lastName === null ? (
        <Link to="/" className={cn(buttonClass(), "w-full")}>
          {play.play}
        </Link>
      ) : (
        <Button
          guarded={start.isPending}
          className="w-full"
          onClick={() => start.mutate(lastName)}
        >
          {play.play}
        </Button>
      )}
    </div>
  );
}

function Failure({
  error,
  onRetry,
}: {
  error: Error;
  onRetry: () => void;
}): ReactNode {
  const app = useMessages(appMessages);
  const { locale } = useLocale();
  return (
    <EmptyState icon={<CircleAlert />}>
      <p role="alert" className="text-xl font-bold text-balance">
        {errorMessage(error, locale)}
      </p>
      <Button className="w-full" onClick={onRetry}>
        {app.retry}
      </Button>
    </EmptyState>
  );
}

function Loading(): ReactNode {
  const app = useMessages(appMessages);
  return (
    <p role="status" className="sr-only">
      {app.loading}
    </p>
  );
}

/** The world board under the own record and rank, with one action to play. */
export function LeaderboardPage(): ReactNode {
  const t = useMessages(messages);
  const app = useMessages(appMessages);
  const api = useApiClient();
  const me = useQuery(meQuery(api));
  const world = useQuery({
    queryKey: ["leaderboard"],
    queryFn: () => getLeaderboard(api),
  });

  let body: ReactNode;
  if (world.isPending) body = <Loading />;
  else if (world.isError) {
    body = <Failure error={world.error} onRetry={() => void world.refetch()} />;
  } else body = <Board entries={world.data.top} />;

  const own = me.data;
  return (
    <section className="flex flex-1 flex-col">
      <div className="flex flex-col gap-3 pt-1">
        <h1 className="text-5xl leading-none font-black font-stretch-[70%]">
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
