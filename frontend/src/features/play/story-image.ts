import { dareTarget } from "@/features/share/dare";

/** What the story image shows of a run; `link` is the share link without its scheme. */
export interface StoryRun {
  name: string;
  score: number;
  link: string;
}

/** A rectangle in px on the 1080×1920 canvas. */
export interface Box {
  x: number;
  y: number;
  w: number;
  h: number;
}

export interface StoryLayout {
  wordmark: Box;
  dare: Box[];
  medallion: Box;
  score: Box;
  inARow: Box;
  target: { n: number; lines: Box[] };
  link: Box;
}

const width = 1080;
/** Stories cover the top and bottom with their own controls, so content stays in this band. */
const bandTop = 250;
const bandHeight = 1420;
const gap = 40;
const textX = 60;
const textWidth = 960;
const medallionSize = 556;
/** A line's box is its start size × 1.2, rounded; a shrunk line keeps it. */
const wordmarkHeight = 77;
const dareHeight = 77;
const targetHeight = 67;
const linkHeight = 38;
/** The score's 233 px at line height 0.85, and `inARow`'s 48 px × 1.2. */
const scoreHeight = 198;
const inARowHeight = 58;
const discSize = 480;

/** The boxes of the story image for a score and the line counts its texts broke into. */
export function storyLayout(
  score: number,
  lines: { dare: 1 | 2; target: 1 | 2 },
): StoryLayout {
  const height =
    wordmarkHeight +
    lines.dare * dareHeight +
    medallionSize +
    lines.target * targetHeight +
    linkHeight +
    4 * gap;
  let y = bandTop + Math.floor((bandHeight - height) / 2);

  function text(h: number): Box {
    const box = { x: textX, y, w: textWidth, h };
    y += h;
    return box;
  }

  const wordmark = text(wordmarkHeight);
  y += gap;
  const dare = Array.from({ length: lines.dare }, () => text(dareHeight));
  y += gap;
  const medallion = {
    x: (width - medallionSize) / 2,
    y,
    w: medallionSize,
    h: medallionSize,
  };
  y += medallionSize + gap;
  const target = Array.from({ length: lines.target }, () => text(targetHeight));
  y += gap;
  const link = text(linkHeight);

  const discX = (width - discSize) / 2;
  const stackTop =
    medallion.y + (medallionSize - scoreHeight - inARowHeight) / 2;
  return {
    wordmark,
    dare,
    medallion,
    score: { x: discX, y: stackTop, w: discSize, h: scoreHeight },
    inARow: {
      x: discX,
      y: stackTop + scoreHeight,
      w: discSize,
      h: inARowHeight,
    },
    target: { n: dareTarget(score), lines: target },
    link,
  };
}
