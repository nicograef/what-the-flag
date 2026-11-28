/** The questions to beat the record: record + 1 − score; 1 at the tie, 0 or less above it. */
export function gapCount(record: number, score: number): number {
  return record + 1 - score;
}

/** Whether a correct answer that reached `score` just passed the record; null is no record yet. */
export function passedTarget(record: number | null, score: number): boolean {
  return record !== null && score === record + 1;
}
