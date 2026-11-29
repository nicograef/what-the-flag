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
  { dare: 1, target: 2, link: 1 },
  { dare: 2, target: 2, link: 1 },
  { dare: 2, target: 2, link: 2 },
] as const)(
  "story layout fits $dare dare, $target target and $link link lines",
  (lines) => {
    const layout = storyLayout(lines);

    expect(layout.dare).toHaveLength(lines.dare);
    expect(layout.target).toHaveLength(lines.target);
    expect(layout.link).toHaveLength(lines.link);

    const stack = [
      layout.wordmark,
      ...layout.dare,
      layout.medallion,
      ...layout.target,
      ...layout.link,
    ];
    const band = { x: 0, y: 250, w: 1080, h: 1420 };
    stack.forEach((box, i) => {
      expect(inside(box, band)).toBe(true);
      const previous = stack[i - 1];
      if (previous)
        expect(box.y).toBeGreaterThanOrEqual(previous.y + previous.h);
    });

    expect(inside(layout.score, layout.medallion)).toBe(true);
    expect(inside(layout.inARow, layout.medallion)).toBe(true);
    expect(layout.inARow.y).toBeGreaterThanOrEqual(
      layout.score.y + layout.score.h,
    );
  },
);
