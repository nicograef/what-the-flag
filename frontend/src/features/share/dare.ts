/** The pool's 197 countries cap a run's score, so a dare never asks for more. */
const poolSize = 197;

/** The score a share dares its visitor to reach: one more than the sharer, at most the pool. */
export function dareTarget(score: number): number {
  return Math.min(score + 1, poolSize);
}
