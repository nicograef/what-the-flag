import {
  queryOptions,
  useMutation,
  useQuery,
  type UseQueryResult,
} from "@tanstack/react-query";
import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import {
  answerQuestion,
  getRun,
  leftAtArrivalMs,
  type Outcome,
  type RunState,
} from "@/features/play/api";
import { ApiError, useApiClient, type ApiClient } from "@/lib/api";

/** A run state with the `performance.now()` instant it arrived, the base of the countdown. */
interface LoadedRun {
  state: RunState;
  receivedAt: number;
}

/** How long an outcome shows: a correct answer, a miss. */
const revealMs = 650;
const missRevealMs = 1300;
/** How long the next state may load after a reveal before the screen says it is coming. */
const slowNextMs = 500;
/** The waits between retries of an answer lost to the network. */
const backoffMs = [500, 1000, 2000];
/** How long past the grace a failed timeout reads the run. */
const graceMarginMs = 100;

function runQueryOptions(api: ApiClient, runId: string, enabled: boolean) {
  return queryOptions({
    queryKey: ["run", runId],
    queryFn: async (): Promise<LoadedRun> => {
      const state = await getRun(api, runId);
      return { state, receivedAt: performance.now() };
    },
    staleTime: Infinity,
    refetchOnWindowFocus: false,
    enabled,
  });
}

function isNetwork(err: unknown): boolean {
  return err instanceof ApiError && err.code === "network";
}

/** The position of the first state's question after mount, when its clock had already run. */
function resumedOf(first: LoadedRun | null): number | null {
  const served = first?.state.question;
  if (!first || !served) return null;
  return leftAtArrivalMs(served.deadline, first.state.serverNow) <
    served.limitMs
    ? served.position
    : null;
}

/** The first state after mount tells whether this mount resumed a question whose clock ran. */
function useResumedPosition(data: LoadedRun | undefined): number | null {
  const [first, setFirst] = useState<LoadedRun | null>(null);
  if (first === null && data) setFirst(data);
  return resumedOf(first);
}

/** A refetch can land before the reveal clears; an outcome belongs to its own position only. */
function outcomeAt(
  reveal: Outcome | null,
  position: number | undefined,
): Outcome | null {
  return reveal?.position === position ? reveal : null;
}

/** An answer's error as it shows: a 409 only says the server has an answer, which the refetch shows. */
function shownError(error: Error | null): Error | null {
  return error instanceof ApiError && error.code === "not_current_question"
    ? null
    : error;
}

export interface UseRun {
  query: UseQueryResult<LoadedRun>;
  /** The outcome of the current question's answer while it shows; the query is disabled meanwhile. */
  reveal: Outcome | null;
  /** True once the state after a reveal has loaded for longer than `slowNextMs`. */
  slowNext: boolean;
  /** True while an answer is in flight or its outcome shows; the question takes no answer meanwhile. */
  busy: boolean;
  /** The option a lost answer retries; null otherwise. */
  sending: number | null;
  /** True while the question's clock holds: an answer is in flight or shows, but not while it retries. */
  clockPaused: boolean;
  /** True while a lost answer waits for its next try. */
  isRetrying: boolean;
  /** Ends the current wait, so the lost answer goes out now. */
  retryNow: () => void;
  /** True while the current question is one a reload landed on after its clock ran, and no outcome shows. */
  resumed: boolean;
  answerError: Error | null;
  /** Answers the current question; only the first answer per position goes out. */
  answer: (option: number) => void;
  /** The clock reached 0: answers nothing, unless a hold runs, which then decides. */
  expire: () => void;
  holdChange: (holding: boolean) => void;
}

/**
 * One run. An answer lost to the network retries with back-off until the deadline plus the
 * server's grace.
 */
export function useRun(runId: string): UseRun {
  const api = useApiClient();
  const [reveal, setReveal] = useState<Outcome | null>(null);
  const [isRetrying, setRetrying] = useState(false);
  const [slowNext, setSlowNext] = useState(false);
  const query = useQuery(runQueryOptions(api, runId, reveal === null));
  const { refetch } = query;
  /** The position an answer went out for: a hold, a click, a key and the expiry share it. */
  const latch = useRef<number | null>(null);
  const holding = useRef(false);
  /** The clock reached 0 during a hold; a hold that ends without a commit then sends the timeout. */
  const expiredInHold = useRef(false);
  /** The `performance.now()` instant after which the server takes no answer to this question. */
  const cutoff = useRef(Infinity);
  /** Ends the running back-off wait early. */
  const wake = useRef<(() => void) | null>(null);
  /** The refetch after a failed timeout, which waits for the grace to end. */
  const lateRefetch = useRef<ReturnType<typeof setTimeout> | undefined>(
    undefined,
  );
  /** Set once the run screen unmounts: a lost answer then stops retrying. */
  const unmounted = useRef(false);
  useEffect(() => {
    unmounted.current = false;
    return () => {
      unmounted.current = true;
      wake.current?.();
      clearTimeout(lateRefetch.current);
    };
  }, []);

  const mutation = useMutation({
    mutationFn: async (body: { position: number; option: number | null }) => {
      try {
        for (let attempt = 0; ; attempt++) {
          try {
            // oxlint-disable-next-line no-await-in-loop -- Each retry waits for the attempt before it.
            return await answerQuestion(api, runId, body);
          } catch (err) {
            if (
              !isNetwork(err) ||
              unmounted.current ||
              performance.now() >= cutoff.current
            ) {
              throw err;
            }
          }
          setRetrying(true);
          // oxlint-disable-next-line no-await-in-loop -- The back-off sits between two attempts.
          await new Promise<void>((resolve) => {
            const timer = setTimeout(
              resolve,
              backoffMs[Math.min(attempt, backoffMs.length - 1)],
            );
            wake.current = () => {
              clearTimeout(timer);
              resolve();
            };
          });
          wake.current = null;
          if (unmounted.current) throw new Error("the run screen closed");
        }
      } finally {
        setRetrying(false);
      }
    },
    onSuccess: setReveal,
    onError: (_err, { position, option }) => {
      // The answer did not count, so the question takes another one.
      if (latch.current === position) latch.current = null;
      if (option !== null) {
        // A 409 means the server has an answer already: a lost response or another tab. The fresh state shows it.
        void refetch();
        return;
      }
      if (unmounted.current) return;
      // The server ends a run only after the grace, so an earlier read still shows the open question.
      lateRefetch.current = setTimeout(
        () => {
          if (latch.current === null) void refetch();
        },
        Math.max(0, cutoff.current - performance.now() + graceMarginMs),
      );
    },
  });

  useEffect(() => {
    if (reveal === null) {
      return;
    }
    const delay = reveal.correct ? revealMs : missRevealMs;
    let slow: ReturnType<typeof setTimeout> | undefined;
    const timer = setTimeout(() => {
      slow = setTimeout(() => setSlowNext(true), slowNextMs);
      void refetch().finally(() => {
        clearTimeout(slow);
        setSlowNext(false);
        setReveal(null);
      });
    }, delay);
    return () => {
      clearTimeout(timer);
      clearTimeout(slow);
    };
  }, [reveal, refetch]);

  const question = query.data?.state.question;
  const position = useRef<number | null>(null);
  useLayoutEffect(() => {
    position.current = question?.position ?? null;
    const data = query.data;
    if (!data || !question) return;
    cutoff.current =
      data.receivedAt +
      leftAtArrivalMs(question.deadline, data.state.serverNow) +
      question.graceMs;
  });

  const shownAt = question?.position;
  const shown = outcomeAt(reveal, shownAt);
  const resumed = useResumedPosition(query.data) === shownAt && shown === null;

  // A question the server already answered takes nothing more, also when the refetch after its reveal failed.
  const answered =
    mutation.isSuccess && mutation.variables.position === shownAt;
  const busy = reveal !== null || mutation.isPending || answered;
  const { mutate } = mutation;

  const send = useCallback(
    (option: number | null) => {
      const at = position.current;
      if (at === null || latch.current === at) return;
      latch.current = at;
      expiredInHold.current = false;
      mutate({ position: at, option });
    },
    [mutate],
  );

  const expire = useCallback(() => {
    if (holding.current) {
      expiredInHold.current = true;
      return;
    }
    send(null);
  }, [send]);

  const holdChange = useCallback(
    (active: boolean) => {
      holding.current = active;
      if (!active && expiredInHold.current) send(null);
    },
    [send],
  );

  const retryNow = useCallback(() => wake.current?.(), []);

  const { error, variables } = mutation;
  // An error belongs to the question it answered; a refetch that moves on drops it.
  return {
    query,
    reveal: shown,
    slowNext,
    busy,
    sending:
      isRetrying && mutation.isPending ? (variables?.option ?? null) : null,
    // The server's clock runs on while a lost answer retries; an expiry then finds the answer latched.
    clockPaused: busy && !isRetrying,
    isRetrying,
    retryNow,
    resumed,
    answerError: variables?.position === shownAt ? shownError(error) : null,
    answer: send,
    expire,
    holdChange,
  };
}
