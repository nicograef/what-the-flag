import { expect, it } from "vitest";
import { storyLayout, type Box } from "@/features/play/story-image";

function inside(inner: Box, outer: Box): boolean {
  return (
    inner.x >= outer.x &&
    inner.y >= outer.y &&
    inner.x + inner.w <= outer.x + outer.w &&
    inner.y + inner.h <= outer.y + outer.h
  );
}

it.each([
  {
    name: "story layout of a 7 with one-line dare and two-line target",
    score: 7,
    lines: { dare: 1, target: 2 } as const,
    n: 8,
  },
  {
    name: "story layout fits two dare and two target lines",
    score: 22,
    lines: { dare: 2, target: 2 } as const,
    n: 23,
  },
  {
    name: "story layout of a completed 197 dares 197",
    score: 197,
    lines: { dare: 2, target: 2 } as const,
    n: 197,
  },
])("$name", ({ score, lines, n }) => {
  const layout = storyLayout(score, lines);

  expect(layout.dare).toHaveLength(lines.dare);
  expect(layout.target.lines).toHaveLength(lines.target);
  expect(layout.target.n).toBe(n);

  const stack = [
    layout.wordmark,
    ...layout.dare,
    layout.medallion,
    ...layout.target.lines,
    layout.link,
  ];
  const band = { x: 0, y: 250, w: 1080, h: 1420 };
  stack.forEach((box, i) => {
    expect(inside(box, band)).toBe(true);
    const previous = stack[i - 1];
    if (previous) expect(box.y).toBeGreaterThanOrEqual(previous.y + previous.h);
  });

  expect(inside(layout.score, layout.medallion)).toBe(true);
  expect(inside(layout.inARow, layout.medallion)).toBe(true);
  expect(layout.inARow.y).toBeGreaterThanOrEqual(
    layout.score.y + layout.score.h,
  );
});
