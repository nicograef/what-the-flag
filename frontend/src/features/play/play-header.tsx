import { Trophy } from "lucide-react";
import type { ReactNode } from "react";
import { cn } from "cn";
import { messages } from "@/features/play/messages";
import { useMessages } from "@/lib/i18n/messages";

/**
 * The run's score and, from the player's earlier runs, their record. A beaten record turns the score
 * gold; in the light theme off the NOT ground it sits on a navy chip, since gold never sits on the light ground.
 */
export function PlayHeader({
  score,
  record,
  pop,
  not,
}: {
  score: number;
  /** Null on a first run: no trophy then. */
  record: number | null;
  /** A correct answer just raised the score. */
  pop: boolean;
  not: boolean;
}): ReactNode {
  const t = useMessages(messages);
  const beaten = record !== null && score > record;

  return (
    <p className="flex items-baseline gap-3 pt-4">
      <span
        className={cn(
          "text-5xl leading-none font-black font-stretch-[75%] tabular-nums",
          beaten && "text-accent",
          beaten &&
            !not &&
            "[@media(prefers-color-scheme:light)]:bg-action [@media(prefers-color-scheme:light)]:px-2 [@media(prefers-color-scheme:light)]:py-1",
        )}
      >
        <span
          key={score}
          aria-hidden="true"
          className={cn("inline-block", pop && "motion-safe:animate-score-pop")}
        >
          {score}
        </span>
        <span className="sr-only">{t.streak(score)}</span>
      </span>
      {record !== null && (
        <span className="flex items-center gap-1 text-xl font-semibold text-foreground-muted tabular-nums">
          <Trophy
            role="img"
            aria-label={t.record}
            aria-hidden={false}
            className="size-[18px]"
            strokeWidth={2.4}
          />
          {record}
        </span>
      )}
    </p>
  );
}
