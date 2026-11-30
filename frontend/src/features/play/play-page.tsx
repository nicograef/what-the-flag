import { useQuery } from "@tanstack/react-query";
import { CircleAlert, Timer, WifiOff } from "lucide-react";
import type { CSSProperties, ReactNode } from "react";
import { Link, useParams } from "react-router";
import { cn } from "cn";
import { messages as appMessages } from "@/app/messages";
import { Banner } from "@/components/ui/banner";
import { Button, buttonClass } from "@/components/ui/button";
import { EmptyState } from "@/components/ui/empty-state";
import { isTooFast, meQuery, type Outcome } from "@/features/play/api";
import type { AskStatus } from "@/features/play/ask";
import { isNot } from "@/features/play/kinds";
import { messages, playError } from "@/features/play/messages";
import { PlayHeader } from "@/features/play/play-header";
import { QuestionCard } from "@/features/play/question-card";
import { RunResult } from "@/features/play/run-result";
import { TimerBar } from "@/features/play/timer-bar";
import { useRun } from "@/features/play/use-run";
import { ApiError, useApiClient } from "@/lib/api";
import { useLocale, type Locale } from "@/lib/i18n/locale";
import { useMessages } from "@/lib/i18n/messages";

/** How long an outcome shows: a correct answer, a miss. */
const revealMs = 650;
const missRevealMs = 1300;

/** Whether a correct answer that reached `score` just passed the record; null is no record yet. */
function passedTarget(record: number | null, score: number): boolean {
  return record !== null && score === record + 1;
}

/** The reveal's spoken outcome, its option status and the slow-network hint; empty while nothing shows. */
function revealText(
  shown: Outcome | null,
  best: number | null,
  slowNext: boolean,
  t: (typeof messages)[Locale],
): { outcome: string; status: AskStatus; hint: string } {
  let outcome = "";
  let status: AskStatus = null;
  // Only a slow network earns the line; a quick load would flash it.
  let hint = "";
  if (shown?.correct) {
    outcome = passedTarget(best, shown.score)
      ? `${t.correct} ${t.toastRecord}`
      : t.correct;
    if (slowNext) hint = shown.finished ? t.resultSoon : t.nextSoon;
  } else if (shown) {
    if (shown.timedOut) status = "timedOut";
    else if (isTooFast(shown)) status = "tooFast";
    outcome = status === null ? t.wrong : t[status];
    if (slowNext) hint = t.resultSoon;
  }
  return { outcome, status, hint };
}

/** A NOT question repaints the dark tokens violet, so it looks the same in both themes. */
const notTokens = {
  "--surface": "var(--not-ink)",
  "--option": "var(--not-option)",
  "--foreground": "var(--not-foreground)",
  "--foreground-muted": "var(--not-muted)",
  "--outline": "var(--not-muted)",
  "--emphasis": "var(--accent)",
  "--action": "var(--not-foreground)",
  "--action-ink": "var(--not-ink)",
  "--timer-track": "var(--not-ink)",
} as CSSProperties;

function RunLoading(): ReactNode {
  const app = useMessages(appMessages);
  const block = "rounded bg-option motion-safe:animate-pulse";
  return (
    <div className="flex flex-1 flex-col px-1 pb-[max(1.5rem,env(safe-area-inset-bottom))]">
      <p role="status" className="sr-only">
        {app.loading}
      </p>
      <div aria-hidden="true" className="flex flex-1 flex-col">
        <div className={`h-12 w-20 ${block}`} />
        <div className="flex flex-1 items-center justify-center py-4">
          <div className={`aspect-4/3 w-[264px] max-w-full ${block}`} />
        </div>
        <div className={`mb-3.5 h-11 w-48 ${block}`} />
        <div className="grid gap-2">
          {[0, 1, 2, 3].map((i) => (
            <div key={i} className={`h-16 ${block}`} />
          ))}
        </div>
      </div>
    </div>
  );
}

function RunError({
  error,
  retrying,
  onRetry,
  banner,
}: {
  error: Error;
  retrying: boolean;
  onRetry: () => void;
  /** Over a live run the error is a banner; without a run it fills the page. */
  banner: boolean;
}): ReactNode {
  const app = useMessages(appMessages);
  const { locale } = useLocale();
  if (!banner) {
    // The play route has no navbar, so the page itself leads home; a missing run has no retry.
    const gone = error instanceof ApiError && error.code === "run_not_found";
    return (
      <EmptyState icon={<CircleAlert />}>
        <p role="alert" className="text-xl font-bold text-balance">
          {playError(error, locale)}
        </p>
        {gone ? (
          <Link to="/" className={`${buttonClass()} w-full`}>
            {app.backHome}
          </Link>
        ) : (
          <>
            <Button className="w-full" guarded={retrying} onClick={onRetry}>
              {app.retry}
            </Button>
            <Link
              to="/"
              className="inline-flex min-h-11 items-center rounded font-bold text-foreground underline underline-offset-2"
            >
              {app.backHome}
            </Link>
          </>
        )}
      </EmptyState>
    );
  }
  return (
    <Banner
      tone="danger"
      icon={<CircleAlert aria-hidden="true" />}
      action={{ label: app.retry, onClick: onRetry, guarded: retrying }}
    >
      {playError(error, locale)}
    </Banner>
  );
}

function Run({ runId }: { runId: string }): ReactNode {
  const t = useMessages(messages);
  const { locale } = useLocale();
  const api = useApiClient();
  // Read once at mount: the record stays the run's target even when the player beats it.
  const me = useQuery({
    ...meQuery(api),
    staleTime: Infinity,
    refetchOnWindowFocus: false,
  });
  const best = me.data?.best ?? null;
  const {
    query,
    reveal,
    slowNext,
    busy,
    sending,
    isRetrying,
    retryNow,
    resumed,
    answerError,
    answer,
    expire,
    holdChange,
  } = useRun(runId, (outcome) => (outcome.correct ? revealMs : missRevealMs));

  if (query.isPending) return <RunLoading />;
  // A failed refetch keeps the last state, so the run stays playable under the error.
  const failure = query.isError && (
    <RunError
      error={query.error}
      retrying={query.isFetching}
      onRetry={() => void query.refetch()}
      banner={query.data !== undefined}
    />
  );
  if (!query.data) return failure;

  const { state, receivedAt } = query.data;
  if (state.result)
    return <RunResult name={state.name} result={state.result} />;
  const question = state.question;
  if (!question) return null;

  // A refetch can land before the reveal clears; marks belong to their own position only.
  const shown = reveal?.position === question.position ? reveal : null;
  const score = shown?.score ?? state.score;
  const not = isNot(question.type);

  const resumedHere = resumed?.position === question.position && !shown;
  const { outcome, status, hint } = revealText(shown, best, slowNext, t);

  return (
    <section
      className={cn(
        "flex min-h-full flex-1 flex-col px-1 pb-[max(1.5rem,env(safe-area-inset-bottom))] text-foreground",
        not && "theme-dark [&_:focus-visible]:outline-not-foreground",
      )}
      style={not ? notTokens : undefined}
    >
      {not && (
        <div
          aria-hidden="true"
          className="fixed inset-0 -z-10 bg-not-background"
        />
      )}
      <TimerBar
        key={`timer-${question.position}`}
        deadline={question.deadline}
        limitMs={question.limitMs}
        serverNow={state.serverNow}
        receivedAt={receivedAt}
        // The server's clock runs on while a lost answer retries; an expiry then finds the answer latched.
        paused={busy && !isRetrying}
        onExpire={expire}
      />
      <PlayHeader
        score={score}
        record={best}
        pop={shown?.correct ?? false}
        not={not}
      />
      {(failure || isRetrying || resumedHere) && (
        <div className="mt-3 flex flex-col gap-2">
          {failure}
          {isRetrying && (
            <Banner
              tone="danger"
              icon={<WifiOff aria-hidden="true" />}
              action={{ label: t.offlineRetry, onClick: retryNow }}
            >
              {t.offline}
            </Banner>
          )}
          {resumedHere && (
            <Banner tone="warning" icon={<Timer aria-hidden="true" />}>
              {t.resumed}
            </Banner>
          )}
        </div>
      )}
      <QuestionCard
        question={question}
        marks={
          shown
            ? { correct: shown.correctOption, chosen: shown.chosenOption }
            : null
        }
        sending={isRetrying ? sending : null}
        status={status}
        outcome={outcome}
        hint={hint}
        disabled={busy}
        onAnswer={answer}
        onHoldChange={holdChange}
      />
      {answerError && (
        <p role="alert" className="mt-3 text-[15px] text-danger">
          {playError(answerError, locale)}
        </p>
      )}
    </section>
  );
}

export function PlayPage(): ReactNode {
  const { runId = "" } = useParams();
  // A new run id starts from fresh state, not the previous run's reveal.
  return <Run key={runId} runId={runId} />;
}
