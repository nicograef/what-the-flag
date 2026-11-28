import { useQuery } from "@tanstack/react-query";
import { CircleAlert, Timer, WifiOff } from "lucide-react";
import {
  useCallback,
  useLayoutEffect,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { useParams } from "react-router";
import { Banner } from "@/components/ui/banner";
import { Button } from "@/components/ui/button";
import { EmptyState } from "@/components/ui/empty-state";
import { useCoarsePointer } from "@/components/ui/hold-button";
import { challengeQuery } from "@/features/challenge/api";
import { isTooFast, meQuery, type Outcome } from "@/features/play/api";
import { passedTarget, type GapTarget } from "@/features/play/gap";
import { Confetti } from "@/features/play/confetti";
import { GapPill } from "@/features/play/gap-pill";
import { LevelPips } from "@/features/play/level-pips";
import { messages, playError } from "@/features/play/messages";
import { QuestionCard } from "@/features/play/question-card";
import { RunResult } from "@/features/play/run-result";
import { StreakPill } from "@/features/play/streak-pill";
import { TimerBar } from "@/features/play/timer-bar";
import { Toast } from "@/features/play/toast";
import { useRun } from "@/features/play/use-run";
import { useApiClient } from "@/lib/api";
import { useLocale } from "@/lib/i18n/locale";
import { useMessages } from "@/lib/i18n/messages";

/** Whether a correct answer leads to a question of a higher level than the answered one's. */
function levelsUp(current: number | null, outcome: Outcome): boolean {
  return (
    current !== null && outcome.level !== undefined && outcome.level > current
  );
}

/** How long an outcome shows: a correct answer, one with a toast, a miss. */
const revealMs = 650;
const toastRevealMs = 1100;
const missRevealMs = 1300;

function RunLoading(): ReactNode {
  const t = useMessages(messages);
  const block = "rounded-option bg-surface motion-safe:animate-pulse";
  return (
    <div className="flex flex-1 flex-col">
      <p role="status" className="sr-only">
        {t.loading}
      </p>
      <div aria-hidden="true" className="flex flex-1 flex-col">
        <div className="flex h-12 items-center justify-between">
          <div className={`h-2 w-[180px] ${block}`} />
          <div className={`h-10 w-20 rounded-full ${block}`} />
        </div>
        <div className={`mt-2.5 h-3 rounded-full ${block}`} />
        <div className="flex flex-1 items-center justify-center">
          <div className={`aspect-4/3 w-[232px] ${block}`} />
        </div>
        <div className="grid gap-3">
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
  const t = useMessages(messages);
  const { locale } = useLocale();
  const alert = (
    <p role="alert" className={banner ? "flex-1 text-sm" : "text-danger"}>
      {playError(error, locale)}
    </p>
  );
  if (!banner) {
    return (
      <EmptyState icon={<CircleAlert />}>
        {alert}
        <Button
          variant="secondary"
          className="w-full"
          disabled={retrying}
          onClick={onRetry}
        >
          {t.retry}
        </Button>
      </EmptyState>
    );
  }
  return (
    <div className="mb-3 flex items-center gap-3 rounded-xl bg-danger/10 p-3">
      <CircleAlert aria-hidden="true" className="shrink-0 text-danger" />
      {alert}
      <Button variant="secondary" disabled={retrying} onClick={onRetry}>
        {t.retry}
      </Button>
    </div>
  );
}

function Run({ runId }: { runId: string }): ReactNode {
  const t = useMessages(messages);
  const { locale } = useLocale();
  const api = useApiClient();
  const coarse = useCoarsePointer();
  // Read once at mount: the record stays the run's target even when the player beats it.
  const me = useQuery({
    ...meQuery(api),
    staleTime: Infinity,
    refetchOnWindowFocus: false,
  });
  const best = me.data?.best ?? null;
  const [holding, setHolding] = useState(false);
  /** The gap pill's target and the question's level as the last render saw them; the reveal delay reads them. */
  const targetRef = useRef<GapTarget | null>(null);
  const levelRef = useRef<number | null>(null);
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
  } = useRun(runId, (outcome) => {
    if (!outcome.correct) return missRevealMs;
    const toasted =
      passedTarget(targetRef.current, outcome.score) ||
      levelsUp(levelRef.current, outcome);
    return toasted ? toastRevealMs : revealMs;
  });
  // Read once the run names its quiz, under the challenge page's key: a challenge run counts to its creator.
  const quizId = query.data?.state.quizId;
  const quiz = useQuery({
    ...challengeQuery(api, quizId ?? ""),
    enabled: quizId !== undefined,
    staleTime: Infinity,
    refetchOnWindowFocus: false,
  });
  const creator = quiz.data?.creator ?? null;
  const rival = creator && !creator.own ? creator : null;
  const target: GapTarget | null = rival
    ? { kind: "creator", name: rival.name, score: rival.score }
    : best === null
      ? null
      : { kind: "record", score: best };
  useLayoutEffect(() => {
    targetRef.current = target;
  });
  const served = query.data?.state.question ?? null;
  useLayoutEffect(() => {
    levelRef.current = served?.level ?? null;
  });
  // The confetti of a live record pass outlives its reveal, so it is keyed to the pass, not the reveal.
  const [celebrated, setCelebrated] = useState<number | null>(null);
  const passing =
    reveal?.correct &&
    target?.kind === "record" &&
    passedTarget(target, reveal.score)
      ? reveal.position
      : null;
  if (passing !== null && celebrated !== passing) setCelebrated(passing);
  const onHoldChange = useCallback(
    (active: boolean) => {
      setHolding(active);
      holdChange(active);
    },
    [holdChange],
  );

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
  if (state.result) {
    // The head depends on the creator, so the result waits for the quiz and picks it once.
    // A failed quiz read leaves the creator unknown: the result then shows the own-run rows.
    if (quiz.isPending) return <RunLoading />;
    return (
      <RunResult
        run={state}
        result={state.result}
        creator={
          creator && {
            name: creator.name,
            score: creator.score,
            own: creator.own,
          }
        }
      />
    );
  }
  const question = state.question;
  if (!question) return null;

  // A refetch can land before the reveal clears; marks belong to their own position only.
  const shown = reveal?.position === question.position ? reveal : null;
  const score = shown?.score ?? state.score;
  // A first run is one whose player had no ended run; a failed /api/me counts as one.
  const firstRun = !me.isPending && best === null;

  const rank = (level: number): string => t.ranks[level - 1] ?? "";
  let outcome: ReactNode = null;
  let hint = "";
  if (shown?.correct) {
    outcome = (
      <>
        <span className="sr-only">{t.correct}</span>
        {passedTarget(target, shown.score) &&
          (target?.kind === "creator" ? (
            <Toast title={t.toastCreator(target.name)} />
          ) : (
            best !== null && (
              <Toast title={t.toastRecord} body={t.toastRecordBody(best)} />
            )
          ))}
        {shown.level !== undefined && levelsUp(question.level, shown) && (
          <Toast title={t.toastLevel(shown.level, rank(shown.level))} />
        )}
      </>
    );
    // Only a slow network earns the hint; a quick load would flash it.
    if (slowNext) hint = shown.finished ? t.resultSoon : t.nextSoon;
  } else if (shown) {
    const title = shown.timedOut
      ? t.timedOut
      : isTooFast(shown)
        ? t.tooFast
        : t.wrong;
    outcome = (
      <div className="flex flex-col items-center gap-0.5 rounded-card border-2 border-danger bg-[#2B1F3F] px-5 py-3">
        <strong className="text-[22px] text-[#FF8A96]">{title}</strong>
        <span className="text-base text-foreground-soft">{t.revealHint}</span>
      </div>
    );
    hint = t.resultSoon;
  } else {
    if (isRetrying) hint = t.offlineClock;
    else if (coarse && firstRun && question.position < 3) {
      hint = holding ? t.holding : t.holdHint;
    }
  }

  return (
    <section className="flex min-h-full flex-1 flex-col pb-[max(1.25rem,env(safe-area-inset-bottom))]">
      {celebrated !== null && <Confetti key={celebrated} />}
      {failure}
      {isRetrying && (
        <div className="mb-3">
          <Banner
            tone="danger"
            icon={<WifiOff aria-hidden="true" />}
            action={{ label: t.offlineRetry, onClick: retryNow }}
          >
            {t.offline}
          </Banner>
        </div>
      )}
      <h1 className="sr-only">{state.name}</h1>
      <div className="flex min-h-12 items-center justify-between gap-3 pr-[env(safe-area-inset-right)] pl-[env(safe-area-inset-left)]">
        <div className="flex flex-col gap-1">
          <p className="text-sm font-bold text-foreground-muted">
            {t.level(question.level, rank(question.level))}
            <span className="sr-only">
              , {t.levelPosition((question.position % 5) + 1)}
            </span>
          </p>
          <LevelPips
            position={question.position}
            answered={shown?.correct ?? false}
            missed={shown !== null && !shown.correct}
          />
        </div>
        <div className="flex flex-col items-end gap-0.5">
          <StreakPill
            score={score}
            passed={target !== null && score > target.score}
            pop={shown?.correct ?? false}
          />
          {target && <GapPill target={target} score={score} />}
        </div>
      </div>
      <TimerBar
        key={`timer-${question.position}`}
        deadline={question.deadline}
        limitMs={question.limitMs}
        serverNow={state.serverNow}
        receivedAt={receivedAt}
        paused={busy}
        onExpire={expire}
      />
      {resumed?.position === question.position && !shown && (
        <div className="mt-3.5">
          <Banner tone="warning" icon={<Timer aria-hidden="true" />}>
            {t.resumed(resumed.secondsLeft)}
          </Banner>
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
        outcome={outcome}
        hint={hint}
        disabled={busy}
        onAnswer={answer}
        onHoldChange={onHoldChange}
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
