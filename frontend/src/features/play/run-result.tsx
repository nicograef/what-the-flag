import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Crown, Globe, RotateCcw, Share2 } from "lucide-react";
import { useEffect, useId, useRef, useState, type ReactNode } from "react";
import { Link, useNavigate } from "react-router";
import { cn } from "cn";
import { Button } from "@/components/ui/button";
import {
  meKey,
  startRun,
  type RunResultData,
  type RunState,
} from "@/features/play/api";
import { messages as boardMessages } from "@/features/leaderboard/messages";
import { Confetti } from "@/features/play/confetti";
import { LearningCard } from "@/features/play/learning-card";
import { messages, playError } from "@/features/play/messages";
import {
  selectHead,
  type HeadKey,
  type ResultAction,
  type ResultCreator,
} from "@/features/play/result-head";
import { RunStrip } from "@/features/play/run-strip";
import { ShareSheet } from "@/features/play/share-sheet";
import { buildShareText } from "@/features/play/share-text";
import { runCells } from "@/features/play/strip";
import { useApiClient } from "@/lib/api";
import { useLocale } from "@/lib/i18n/locale";
import { useMessages } from "@/lib/i18n/messages";

/** How long after the result renders its buttons ignore activation. */
const resultGuardMs = 1000;

/** The quiz's creator with the name the challenge rows show. */
export type Creator = ResultCreator & { name: string };

/** One gold square per country of a completed run. */
function CompletedSquares({ score }: { score: number }): ReactNode {
  const t = useMessages(messages);
  return (
    <div
      role="img"
      aria-label={t.runStripCompleted(score)}
      className="flex flex-wrap justify-center gap-[3px] rounded-[18px] bg-surface p-3.5"
    >
      {Array.from({ length: score }, (_, i) => (
        <span
          key={i}
          data-square="correct"
          className="size-2.5 rounded-[2px] bg-accent"
        />
      ))}
    </div>
  );
}

/** How far the run came toward a new record: the gap and a bar to the best before it. */
function GapBar({
  previous,
  score,
}: {
  previous: number;
  score: number;
}): ReactNode {
  const t = useMessages(messages);
  const labelId = useId();
  const target = previous + 1;
  return (
    <div className="flex flex-col gap-1.5 rounded-[18px] bg-surface px-4 py-3.5">
      <p className="flex justify-between text-[17px] font-bold">
        <span id={labelId}>{t.gapToRecord(target - score)}</span>
        <span aria-hidden="true" className="text-foreground-muted tabular-nums">
          {previous}
        </span>
      </p>
      <div
        role="progressbar"
        aria-labelledby={labelId}
        aria-valuemin={0}
        aria-valuemax={target}
        aria-valuenow={score}
        className="h-3 overflow-hidden rounded-full bg-surface-2"
      >
        <div
          className="h-full rounded-full bg-accent"
          style={{ width: `${Math.round((score / target) * 100)}%` }}
        />
      </div>
    </div>
  );
}

/** A message with the creator's name set gold, wherever the locale puts it. */
function GoldName({
  format,
  name,
}: {
  format: (name: string) => string;
  name: string;
}): ReactNode {
  const [before = "", after = ""] = format("\u0000").split("\u0000");
  return (
    <>
      {before}
      <span className="text-accent">{name}</span>
      {after}
    </>
  );
}

/** The player's score against the creator's, as two bars; the higher one wears the crown. */
function HeadToHead({
  name,
  score,
  creator,
}: {
  name: string;
  score: number;
  creator: Creator;
}): ReactNode {
  const t = useMessages(messages);
  const board = useMessages(boardMessages);
  const bar =
    "flex w-full flex-col items-center justify-center rounded-[22px_22px_8px_8px]";
  return (
    <div
      role="img"
      aria-label={t.headToHead(score, creator.name, creator.score)}
      className="grid grid-cols-2 items-end gap-2.5"
    >
      <div className="flex flex-col items-center gap-1.5">
        {score > creator.score && (
          <Crown
            aria-hidden="true"
            className="size-[34px] fill-accent text-accent"
          />
        )}
        <div className={cn(bar, "h-[190px] bg-accent text-accent-ink")}>
          <span className="text-[84px] leading-[0.85] font-extrabold tabular-nums">
            {score}
          </span>
          <span className="flex max-w-full gap-1 px-2 text-lg font-extrabold">
            <span className="truncate">{name}</span>
            <span className="shrink-0">{board.youSuffix}</span>
          </span>
        </div>
      </div>
      <div
        className={cn(
          bar,
          score > creator.score ? "h-[160px]" : "h-[190px]",
          "bg-surface shadow-[inset_0_0_0_2px_var(--color-border)]",
        )}
      >
        <span className="text-[64px] leading-[0.85] font-extrabold text-foreground-soft tabular-nums">
          {creator.score}
        </span>
        <span className="max-w-full truncate px-2 text-lg font-bold text-foreground-muted">
          {creator.name}
        </span>
      </div>
    </div>
  );
}

/**
 * The end of a run: the head of the result table's first matching row, its sections, and its
 * two actions in a sticky bar that ignores activation for the first second.
 */
export function RunResult({
  run,
  result,
  creator,
}: {
  run: RunState;
  result: RunResultData;
  creator: Creator | null;
}): ReactNode {
  const t = useMessages(messages);
  const { locale } = useLocale();
  const api = useApiClient();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const headingRef = useRef<HTMLHeadingElement>(null);
  const [guarded, setGuarded] = useState(true);
  /** The open share sheet: its message (the run, or the news for a caught or beaten creator) and its opener. */
  const [sharing, setSharing] = useState<{
    message: "run" | "won";
    opener: HTMLElement;
  } | null>(null);
  const { best, score } = result;
  const layout = selectHead(result, creator);
  const record = layout.head === "headFirst" || layout.head === "headRecord";
  const headToHead = layout.sections.includes("headToHead");
  const again = useMutation({
    mutationFn: () => startRun(api, { name: run.name }),
    onSuccess: async ({ runId }) => {
      void queryClient.invalidateQueries({
        queryKey: meKey,
        refetchType: "none",
      });
      await navigate(`/play/${runId}`);
    },
  });

  // The run's end unmounts the focused option, so the result takes focus and gets read out.
  useEffect(() => {
    headingRef.current?.focus();
    const timer = setTimeout(() => setGuarded(false), resultGuardMs);
    return () => clearTimeout(timer);
  }, []);

  useEffect(() => {
    void queryClient.invalidateQueries({
      queryKey: meKey,
      refetchType: "none",
    });
  }, [queryClient]);

  const creatorName = creator?.name ?? "";
  const heads: Record<HeadKey, ReactNode> = {
    headCompleted: t.headCompleted,
    wonTitle: <GoldName format={t.wonTitle} name={creatorName} />,
    tiedTitle: <GoldName format={t.tiedTitle} name={creatorName} />,
    headBehind: t.headBehind((creator?.score ?? 0) + 1 - score, creatorName),
    headFirst: t.headFirst,
    headRecord: t.headRecord,
    headTied: t.headTied,
    headNearMiss: t.headNearMiss,
    headTimeout: t.headTimeout,
    headOver: t.headOver,
  };

  // The separator stays outside the link, so only the rank is underlined.
  const worldRank = result.globalRank !== null && (
    <>
      {" · "}
      <Link
        to="/leaderboard"
        className="font-bold text-accent underline underline-offset-2"
      >
        {best.isNew
          ? t.scoreWorldRank(result.globalRank)
          : t.scoreBestRank(result.globalRank)}
      </Link>
    </>
  );
  let subline: ReactNode;
  if (layout.subline === "quizRankLine") {
    subline = t.quizRankLine(result.quizRank, creatorName);
  } else if (layout.subline === "recordLine" && best.previous !== null) {
    subline = (
      <>
        {t.recordLine(best.previous, result.level)}
        {worldRank}
      </>
    );
  } else {
    subline = (
      <>
        {t.scoreLine(result.level)}
        {worldRank}
      </>
    );
  }

  const cells = runCells(result);
  const stripLabel =
    result.endReason === "timeout"
      ? t.runStripTimeout(score)
      : t.runStripWrong(score);

  function action(kind: ResultAction, primary: boolean): ReactNode {
    const variant = primary ? "primary" : "secondary";
    const size = primary ? "min-h-[72px] w-full text-[26px]" : "w-full";
    switch (kind) {
      case "playAgain":
      case "ownGameWorld":
        return (
          <Button
            variant={variant}
            guarded={guarded || again.isPending}
            className={size}
            onClick={() => again.mutate()}
          >
            {kind === "playAgain" && <RotateCcw aria-hidden="true" />}
            {kind === "playAgain" ? t.playAgain : t.ownGameWorld}
          </Button>
        );
      case "shareRun":
      case "shareRecord":
      case "shareCompleted":
      case "tellCreator": {
        const labels = {
          shareRun: t.shareRun(score),
          shareRecord: t.shareRecord,
          shareCompleted: t.shareCompleted,
          tellCreator: t.tellCreator(creatorName),
        };
        return (
          <Button
            variant={variant}
            guarded={guarded}
            className={size}
            onClick={(event) =>
              setSharing({
                message: kind === "tellCreator" ? "won" : "run",
                opener: event.currentTarget,
              })
            }
          >
            <Share2 aria-hidden="true" />
            {labels[kind]}
          </Button>
        );
      }
    }
  }

  return (
    <section className="relative flex flex-1 flex-col gap-3.5 pt-2 motion-safe:animate-enter">
      {record && (
        <>
          {/* The glow is wider than the column; its frame clips it, so the scrolling main gains no width. */}
          <div
            aria-hidden="true"
            className="pointer-events-none absolute -inset-x-4 top-0 h-[400px] overflow-hidden"
          >
            <div className="absolute top-[-120px] left-1/2 -ml-[260px] size-[520px] rounded-full bg-[radial-gradient(circle,rgb(255_201_60/0.22),rgb(255_201_60/0)_65%)]" />
          </div>
          <Confetti />
        </>
      )}
      <header className="relative flex flex-col items-center text-center">
        {record && (
          <Crown
            aria-hidden="true"
            className="size-11 fill-accent text-accent"
          />
        )}
        {layout.head === "headCompleted" && (
          <Globe aria-hidden="true" className="size-12 text-accent" />
        )}
        <h1
          ref={headingRef}
          tabIndex={-1}
          className={cn(
            "outline-none",
            record
              ? "text-[26px] font-extrabold text-accent"
              : layout.head === "headCompleted" || headToHead
                ? "mt-1 text-[30px] leading-[1.05] font-extrabold"
                : "text-xl font-bold text-foreground-muted",
          )}
        >
          {heads[layout.head]}
        </h1>
        {/* Head-to-head bars carry both scores, so the hero would repeat one. */}
        {!headToHead && (
          <p
            className={cn(
              "leading-[0.9] font-extrabold tabular-nums",
              layout.head === "headCompleted"
                ? "text-[104px] text-accent"
                : record
                  ? "text-[96px]"
                  : "text-[84px]",
            )}
          >
            {score}
          </p>
        )}
        <p className="text-[17px] text-foreground-soft">{subline}</p>
        {layout.subline === "quizRankLine" && best.isNew && (
          <p className="mt-2 rounded-full bg-accent px-3.5 py-1 text-[15px] font-extrabold text-accent-ink">
            {best.previous === null
              ? t.recordBadgeFirst
              : t.recordBadge(best.previous)}
          </p>
        )}
      </header>
      {layout.sections.map((section) => {
        switch (section) {
          case "completedSquares":
            return <CompletedSquares key={section} score={score} />;
          case "runStrip":
            return <RunStrip key={section} cells={cells} label={stripLabel} />;
          case "learningCard":
            return (
              // Only the miss rows list the card, and only a miss sends `last` and `fact`.
              result.last &&
              result.fact && (
                <LearningCard
                  key={section}
                  missed={result.last}
                  fact={result.fact}
                  end={result.endReason === "timeout" ? "timeout" : "wrong"}
                />
              )
            );
          case "gapBar":
            return (
              best.previous !== null && (
                <GapBar key={section} previous={best.previous} score={score} />
              )
            );
          case "challengeNote":
            return (
              <p
                key={section}
                className="text-center text-base text-foreground-soft"
              >
                {t.challengeNote}
              </p>
            );
          case "headToHead":
            return (
              creator && (
                <HeadToHead
                  key={section}
                  name={run.name}
                  score={score}
                  creator={creator}
                />
              )
            );
        }
      })}
      {/* Below 600 px of height a sticky bar would cover too much of the result, so it scrolls with it. */}
      <div className="-mx-4 mt-auto flex flex-col gap-3 bg-background/90 px-4 pt-3 pb-[max(1.25rem,env(safe-area-inset-bottom))] backdrop-blur-md [@media(min-height:600px)]:sticky [@media(min-height:600px)]:bottom-0">
        {again.isError && (
          <p role="alert" className="text-[15px] text-danger">
            {playError(again.error, locale)}
          </p>
        )}
        {action(layout.primary, true)}
        {layout.secondary && action(layout.secondary, false)}
      </div>
      <ShareSheet
        opener={sharing?.opener ?? null}
        text={buildShareText(locale, {
          score,
          level: result.level,
          cells,
          url: `${window.location.origin}/q/${run.quizId}`,
          wonOver: sharing?.message === "won" ? creatorName : undefined,
        })}
        onClose={() => setSharing(null)}
      />
    </section>
  );
}
