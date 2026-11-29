import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Share } from "lucide-react";
import {
  useEffect,
  useRef,
  useState,
  type CSSProperties,
  type ReactNode,
} from "react";
import { useNavigate } from "react-router";
import { cn } from "cn";
import { Button } from "@/components/ui/button";
import { StatPair, type StatCell } from "@/components/ui/stat-pair";
import {
  meKey,
  startRun,
  type RunResultData,
  type RunState,
} from "@/features/play/api";
import { Confetti } from "@/features/play/confetti";
import { DidYouKnowCard } from "@/features/play/did-you-know-card";
import { LearningCard } from "@/features/play/learning-card";
import { messages, playError } from "@/features/play/messages";
import { ShareSheet } from "@/features/play/share-sheet";
import { buildShareText, shareUrl } from "@/features/play/share-text";
import { useApiClient } from "@/lib/api";
import { useLocale } from "@/lib/i18n/locale";
import { useMessages } from "@/lib/i18n/messages";

/** How long after the result renders its buttons ignore activation. */
const resultGuardMs = 1000;

/** The gold record ground: ink on gold, its cards stay dark through `.theme-dark`. */
const recordTokens = {
  "--background": "var(--record-background)",
  "--foreground": "var(--record-ink)",
  "--foreground-muted": "var(--record-ink)",
  "--emphasis": "var(--record-ink)",
  "--action": "var(--record-ink)",
  "--action-ink": "var(--record-background)",
  "--outline": "var(--record-ink)",
  "--rule": "var(--record-ink)",
  "--danger": "var(--record-ink)",
} as CSSProperties;

type ResultAction = "shareRecord" | "shareRun" | "playAgain";

/**
 * The end of a run: the score, a stat pair, the learning and did-you-know cards, and two actions in
 * a sticky bar that ignores activation for the first second. A new record turns the screen gold.
 */
export function RunResult({
  run,
  result,
}: {
  run: RunState;
  result: RunResultData;
}): ReactNode {
  const t = useMessages(messages);
  const { locale } = useLocale();
  const api = useApiClient();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const headingRef = useRef<HTMLHeadingElement>(null);
  const [guarded, setGuarded] = useState(true);
  /** The share button that opened the share sheet; null while it is closed. */
  const [opener, setOpener] = useState<HTMLElement | null>(null);
  const { best, score } = result;
  const record = best.isNew;
  // A score of 0 has nothing to share.
  const actions = (
    record
      ? (["shareRecord", "playAgain"] as const)
      : (["playAgain", "shareRun"] as const)
  ).filter((a: ResultAction) => score > 0 || a === "playAgain");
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

  const rank: StatCell = {
    label: t.rank,
    value: result.globalRank,
    glyph: "podium",
    to: "/leaderboard",
    emphasis: true,
  };
  const cells: StatCell[] = record
    ? [
        ...(best.previous === null
          ? []
          : [
              {
                label: t.before,
                value: best.previous,
                glyph: "trophy" as const,
              },
            ]),
        rank,
      ]
    : [{ label: t.record, value: best.score, glyph: "trophy" }, rank];

  function action(kind: ResultAction, primary: boolean): ReactNode {
    const share = kind !== "playAgain";
    return (
      <Button
        key={kind}
        variant={primary ? "primary" : "secondary"}
        guarded={guarded || (!share && again.isPending)}
        className="w-full"
        onClick={
          share
            ? (event) => setOpener(event.currentTarget)
            : () => again.mutate()
        }
      >
        {share && <Share aria-hidden="true" />}
        {kind === "playAgain"
          ? t.playAgain
          : kind === "shareRun"
            ? t.shareRun(score)
            : t.shareRecord}
      </Button>
    );
  }

  return (
    <section className="flex flex-1 flex-col">
      {/* The sheet stays outside the record scope: a top-layer dialog still inherits its tokens. */}
      <div
        className="flex flex-1 flex-col px-1 pt-3 text-foreground"
        style={record ? recordTokens : undefined}
      >
        {record && (
          <>
            <div
              aria-hidden="true"
              className="fixed inset-0 -z-10 bg-record-background"
            />
            <Confetti />
          </>
        )}
        <header className={cn("flex flex-col", record ? "gap-2.5" : "gap-4")}>
          <h1
            ref={headingRef}
            tabIndex={-1}
            className="flex flex-col outline-none"
          >
            {record && (
              <span className="text-[22px] font-extrabold">{t.headRecord}</span>
            )}{" "}
            <span className="sr-only">{t.scoreSpoken(score)}</span>
            <span
              aria-hidden="true"
              className={cn(
                "font-black font-stretch-[70%] tabular-nums",
                record
                  ? "text-[200px]/[0.85] tracking-[-4px]"
                  : "text-[168px]/[0.85] tracking-[-3px]",
              )}
            >
              {score}
            </span>
          </h1>
          <StatPair cells={cells} tone={record ? "record" : undefined} />
        </header>
        <div className={cn("mt-6 flex flex-col gap-3", record && "theme-dark")}>
          <LearningCard missed={result.last} fact={result.fact} />
          {result.didYouKnow && <DidYouKnowCard card={result.didYouKnow} />}
        </div>
        {/* Below 600 px of height a sticky bar would cover too much of the result, so it scrolls with it. */}
        <div className="-mx-5 mt-auto flex flex-col gap-2 bg-background px-5 pt-6 pb-[max(1.25rem,env(safe-area-inset-bottom))] [@media(min-height:600px)]:sticky [@media(min-height:600px)]:bottom-0">
          {again.isError && (
            <p role="alert" className="text-[15px] text-danger">
              {playError(again.error, locale)}
            </p>
          )}
          {actions.map((kind, i) => action(kind, i === 0))}
        </div>
      </div>
      <ShareSheet
        opener={opener}
        text={buildShareText(locale, {
          name: run.name,
          score,
          shareId: result.shareId,
        })}
        story={{
          name: run.name,
          score,
          link: shareUrl(result.shareId).replace(/^https?:\/\//, ""),
        }}
        onClose={() => setOpener(null)}
      />
    </section>
  );
}
