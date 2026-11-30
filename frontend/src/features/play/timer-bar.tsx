import { useEffect, useRef, useState, type ReactNode } from "react";
import { messages } from "@/features/play/messages";
import { useMessages } from "@/lib/i18n/messages";

const tickMs = 100;

/**
 * The milliseconds left until `deadline`. It counts from the server's clock at arrival and the
 * monotonic `performance.now()` since, so a wrong device clock changes nothing.
 */
function remainingMs(
  deadline: string,
  serverNow: string,
  receivedAt: number,
): number {
  const atArrival = Date.parse(deadline) - Date.parse(serverNow);
  return Math.max(0, atArrival - (performance.now() - receivedAt));
}

/**
 * The question's clock: a 10 px bar along the play page's top edge, one colour throughout. While
 * paused it holds its width; the seconds go to screen readers only.
 */
export function TimerBar({
  deadline,
  limitMs,
  serverNow,
  receivedAt,
  paused,
  onExpire,
}: {
  deadline: string;
  limitMs: number;
  serverNow: string;
  receivedAt: number;
  paused: boolean;
  onExpire: () => void;
}): ReactNode {
  const t = useMessages(messages);
  const [remaining, setRemaining] = useState(() =>
    remainingMs(deadline, serverNow, receivedAt),
  );
  const expired = useRef(false);

  useEffect(() => {
    expired.current = false;
    // oxlint-disable-next-line react/exhaustive-effect-dependencies -- The deps are the trigger: a new clock resets the latch.
  }, [deadline, serverNow, receivedAt]);

  useEffect(() => {
    if (paused) {
      // oxlint-disable-next-line unicorn/no-useless-undefined -- consistent-return needs a value beside the cleanup.
      return undefined;
    }
    const update = (): void =>
      setRemaining(remainingMs(deadline, serverNow, receivedAt));
    update();
    const timer = setInterval(update, tickMs);
    return () => clearInterval(timer);
  }, [deadline, serverNow, receivedAt, paused]);

  useEffect(() => {
    if (remaining > 0 || paused || expired.current) return;
    expired.current = true;
    onExpire();
  }, [remaining, paused, onExpire]);

  const seconds = Math.ceil(remaining / 1000);
  const percent = Math.round((remaining / limitMs) * 100);
  return (
    <div
      data-timer-track=""
      role="progressbar"
      aria-label={t.timeLeft}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={percent}
      aria-valuetext={t.seconds(seconds)}
      // The play main pads its top by max(1rem, inset); the bar starts right under the inset.
      className="-mx-5 mt-[calc(env(safe-area-inset-top)_-_max(1rem,env(safe-area-inset-top)))] h-2.5 shrink-0 bg-timer-track"
    >
      <div
        data-timer-fill=""
        className="h-full bg-timer-fill transition-[width] duration-100 ease-linear motion-reduce:transition-none"
        style={{ width: `${percent}%` }}
      />
    </div>
  );
}
