import type { RunResultData } from "@/features/play/api";

export type HeadKey =
  | "headFirst"
  | "headRecord"
  | "headTied"
  | "headNearMiss"
  | "headTimeout"
  | "headOver";

type SublineKey = "scoreLine" | "recordLine";

type Section = "learningCard" | "didYouKnow" | "gapBar";

export type ResultAction = "shareRecord" | "shareRun" | "playAgain";

interface ResultHead {
  head: HeadKey;
  subline: SublineKey;
  sections: Section[];
  primary: ResultAction;
  secondary: ResultAction | null;
}

const shares = new Set<ResultAction>(["shareRecord", "shareRun"]);

/** Whether the run ended near the best before it: a gap of at most 3, or of at most 15 % of that best. */
export function isNear(previous: number, score: number): boolean {
  const gap = previous + 1 - score;
  return gap <= 3 || gap <= 0.15 * previous;
}

function row(
  head: HeadKey,
  subline: SublineKey,
  sections: Section[],
  primary: ResultAction,
  secondary: ResultAction,
): ResultHead {
  return { head, subline, sections, primary, secondary };
}

function firstMatch(
  result: Pick<RunResultData, "endReason" | "score" | "best">,
): ResultHead {
  const { endReason, score, best } = result;
  const learned: Section[] = ["learningCard", "didYouKnow"];

  if (best.isNew && best.previous === null) {
    return row("headFirst", "scoreLine", learned, "shareRecord", "playAgain");
  }
  if (best.isNew) {
    return row("headRecord", "recordLine", learned, "shareRecord", "playAgain");
  }
  if (best.previous !== null && score === best.previous) {
    return row(
      "headTied",
      "scoreLine",
      ["gapBar", ...learned],
      "playAgain",
      "shareRun",
    );
  }
  if (best.previous !== null && isNear(best.previous, score)) {
    return row(
      "headNearMiss",
      "scoreLine",
      ["gapBar", ...learned],
      "playAgain",
      "shareRun",
    );
  }
  if (endReason === "timeout") {
    return row("headTimeout", "scoreLine", learned, "playAgain", "shareRun");
  }
  return row("headOver", "scoreLine", learned, "playAgain", "shareRun");
}

/**
 * The result screen's layout: the first row of the PRD's result table whose condition holds.
 * A score of 0 has nothing to share, so its share actions drop.
 */
export function selectHead(
  result: Pick<RunResultData, "endReason" | "score" | "best">,
): ResultHead {
  const head = firstMatch(result);
  if (result.score > 0) return head;
  const actions = [head.primary, head.secondary].filter(
    (a): a is ResultAction => a !== null && !shares.has(a),
  );
  return {
    ...head,
    primary: actions[0] ?? "playAgain",
    secondary: actions[1] ?? null,
  };
}
