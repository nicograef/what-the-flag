import { dareParts, dareTarget } from "@/features/play/share-text";
import { brandMark } from "@/lib/brand-mark";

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

/** The image's texts, already localised. */
interface StoryStrings {
  brand: string;
  dare: (name: string) => string;
  inARow: string;
  target: (n: number) => string;
}

export interface StoryImage {
  canvas: HTMLCanvasElement;
  /** An `image/png` named `what-the-flag-<score>.png`. */
  file: File;
}

interface StoryLayout {
  wordmark: Box;
  dare: Box[];
  medallion: Box;
  score: Box;
  inARow: Box;
  target: Box[];
  link: Box[];
}

const width = 1080;
const height = 1920;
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
/** The smallest link size in px that stays legible in a story; below it the link takes two lines. */
const linkFloor = 24;
/** The score's 233 px at line height 0.85, and `inARow`'s 48 px × 1.2. */
const scoreHeight = 198;
const inARowHeight = 58;
const discSize = 480;

/** The boxes of the story image for the line counts its texts broke into. */
export function storyLayout(lines: {
  dare: 1 | 2;
  target: 1 | 2;
  link: 1 | 2;
}): StoryLayout {
  const stackHeight =
    wordmarkHeight +
    lines.dare * dareHeight +
    medallionSize +
    lines.target * targetHeight +
    lines.link * linkHeight +
    4 * gap;
  let y = bandTop + Math.floor((bandHeight - stackHeight) / 2);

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
  const link = Array.from({ length: lines.link }, () => text(linkHeight));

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
    target,
    link,
  };
}

/** One line of a broken text: its characters and their offset in the whole text. */
interface Line {
  text: string;
  start: number;
}

function centreY(box: Box): number {
  return box.y + box.h / 2;
}

/** The dark theme's values, fixed: the image looks the same whichever theme the page shows. */
const palette = {
  background: "#0e1020",
  surface: "#171a2e",
  rule: "#1f2238",
  foreground: "#ffffff",
  "foreground-muted": "#a6aac0",
  accent: "#ffc93c",
  "accent-ink": "#0e1020",
} as const;

function setFont(
  ctx: CanvasRenderingContext2D,
  family: string,
  weight: 700 | 800,
  size: number,
): void {
  ctx.font = `${weight} ${size}px ${family}`;
}

function measure(ctx: CanvasRenderingContext2D, text: string): number {
  return ctx.measureText(text).width;
}

function fits(ctx: CanvasRenderingContext2D, text: string): boolean {
  return measure(ctx, text) <= textWidth;
}

/** One line if it fits in the current font, else the split at the space that makes the wider line narrowest. */
function breakLines(ctx: CanvasRenderingContext2D, text: string): Line[] {
  let best: Line[] = [{ text, start: 0 }];
  if (fits(ctx, text)) return best;
  let bestWidth = Infinity;
  for (let i = text.indexOf(" "); i !== -1; i = text.indexOf(" ", i + 1)) {
    const first = text.slice(0, i);
    const second = text.slice(i + 1);
    const wider = Math.max(measure(ctx, first), measure(ctx, second));
    if (wider < bestWidth) {
      bestWidth = wider;
      best = [
        { text: first, start: 0 },
        { text: second, start: i + 1 },
      ];
    }
  }
  return best;
}

/** Whether both weights of the primary face load; a rejected or empty load means no image. */
async function loadFaces(primary: string, sample: string): Promise<boolean> {
  try {
    const faces = await Promise.all([
      document.fonts.load(`700 64px ${primary}`, sample),
      document.fonts.load(`800 64px ${primary}`, sample),
    ]);
    return faces.every((loaded) => loaded.length > 0);
  } catch {
    return false;
  }
}

/** The dare broken at 64 px, then shrunk down to 40 px until every line fits. */
function fitDare(
  ctx: CanvasRenderingContext2D,
  family: string,
  dare: string,
): { lines: Line[]; size: number } {
  setFont(ctx, family, 800, 64);
  const lines = breakLines(ctx, dare);
  let size = 64;
  while (size > 40 && !lines.every((line) => fits(ctx, line.text))) {
    size -= 1;
    setFont(ctx, family, 800, size);
  }
  return { lines, size };
}

/** The link shrunk from 32 px down to `linkFloor`; below the floor it breaks after `/s/`, so the share id keeps a line of its own. */
function fitLink(
  ctx: CanvasRenderingContext2D,
  family: string,
  link: string,
): { lines: string[]; size: number } {
  let size = 32;
  setFont(ctx, family, 700, size);
  while (size > linkFloor && !fits(ctx, link)) {
    size -= 1;
    setFont(ctx, family, 700, size);
  }
  const cut = link.indexOf("/s/") + "/s/".length;
  const lines =
    fits(ctx, link) || cut < "/s/".length
      ? [link]
      : [link.slice(0, cut), link.slice(cut)];
  return { lines, size };
}

/** The wordmark: the 64 px mark, a 20 px gap and the brand, centred together. */
function drawWordmark(
  ctx: CanvasRenderingContext2D,
  family: string,
  box: Box,
  brand: string,
): void {
  setFont(ctx, family, 800, 64);
  const markSize = 64;
  const markGap = 20;
  const pairWidth = markSize + markGap + measure(ctx, brand);
  const markX = width / 2 - pairWidth / 2;
  const y = centreY(box);
  ctx.save();
  ctx.translate(markX, y - markSize / 2);
  ctx.scale(markSize / 32, markSize / 32);
  ctx.fillStyle = palette["foreground-muted"];
  // oxlint-disable-next-line unicorn/no-array-fill-with-reference-type -- A canvas fill, not Array#fill.
  ctx.fill(new Path2D(brandMark.pole));
  ctx.fillStyle = palette.accent;
  // oxlint-disable-next-line unicorn/no-array-fill-with-reference-type -- A canvas fill, not Array#fill.
  ctx.fill(new Path2D(brandMark.pennant));
  ctx.restore();
  ctx.textAlign = "left";
  ctx.fillStyle = palette["foreground-muted"];
  ctx.fillText(brand, markX + markSize + markGap, y);
}

/** The dare's text and the span of the name inside it. */
interface Dare {
  text: string;
  nameStart: number;
  nameEnd: number;
}

/** The dare in runs of one colour, the characters from `nameStart` to `nameEnd` in accent. */
function drawDare(
  ctx: CanvasRenderingContext2D,
  boxes: Box[],
  lines: Line[],
  { text: dare, nameStart, nameEnd }: Dare,
): void {
  lines.forEach((line, i) => {
    const box = boxes.at(i);
    if (box === undefined) return;
    const end = line.start + line.text.length;
    const cuts = [line.start, nameStart, nameEnd, end]
      .map((cut) => Math.min(Math.max(cut, line.start), end))
      .toSorted((a, b) => a - b);
    let x = width / 2 - measure(ctx, line.text) / 2;
    for (let c = 0; c < cuts.length - 1; c++) {
      const from = cuts[c] ?? end;
      const to = cuts[c + 1] ?? end;
      if (from === to) continue;
      const text = dare.slice(from, to);
      ctx.fillStyle =
        from >= nameStart && to <= nameEnd
          ? palette.accent
          : palette.foreground;
      ctx.fillText(text, x, centreY(box));
      x += measure(ctx, text);
    }
  });
}

/** The medallion's three discs with the score and `inARow` on top. */
function drawMedallion(
  ctx: CanvasRenderingContext2D,
  family: string,
  layout: StoryLayout,
  { score, inARow }: { score: number; inARow: string },
): void {
  const discY = centreY(layout.medallion);
  for (const [radius, token] of [
    [278, "rule"],
    [272, "surface"],
    [240, "accent"],
  ] as const) {
    ctx.beginPath();
    ctx.arc(width / 2, discY, radius, 0, 2 * Math.PI);
    ctx.fillStyle = palette[token];
    ctx.fill();
  }
  ctx.textAlign = "center";
  ctx.fillStyle = palette["accent-ink"];
  setFont(ctx, family, 800, 233);
  ctx.fillText(String(score), width / 2, centreY(layout.score));
  setFont(ctx, family, 700, 48);
  ctx.fillText(inARow, width / 2, centreY(layout.inARow));
}

/** Centred lines in the current font and fill, one per box. */
function drawLines(
  ctx: CanvasRenderingContext2D,
  lines: string[],
  boxes: Box[],
): void {
  lines.forEach((line, i) => {
    const box = boxes.at(i);
    if (box !== undefined) ctx.fillText(line, width / 2, centreY(box));
  });
}

/**
 * Paints the story image of a run and encodes it as a PNG. Any missing browser capability
 * returns null, so jsdom and old browsers show the message card instead.
 */
export async function paintStory(
  run: StoryRun,
  strings: StoryStrings,
): Promise<StoryImage | null> {
  // jsdom has no font loading API, so the painter stops here before touching a canvas.
  if (document.fonts === undefined) return null;
  const [before, after] = dareParts(strings.dare);
  const dare = before + run.name + after;
  const nameStart = before.length;
  const nameEnd = nameStart + run.name.length;
  const target = strings.target(dareTarget(run.score));
  const family = getComputedStyle(document.body).fontFamily;
  // Only the first family must load: a fallback face with no local font rejects the whole load.
  const primary = family.split(",")[0] ?? family;
  // Every string as sample text, so the latin-ext subset loads when a name needs it.
  const sample = [
    strings.brand,
    dare,
    String(run.score),
    strings.inARow,
    target,
    run.link,
  ].join(" ");
  if (!(await loadFaces(primary, sample))) return null;

  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const ctx = canvas.getContext("2d");
  if (!ctx) return null;

  const dareFit = fitDare(ctx, family, dare);
  setFont(ctx, family, 700, 56);
  const targetLines = breakLines(ctx, target).map((line) => line.text);
  const linkFit = fitLink(ctx, family, run.link);
  const layout = storyLayout({
    dare: dareFit.lines.length === 1 ? 1 : 2,
    target: targetLines.length === 1 ? 1 : 2,
    link: linkFit.lines.length === 1 ? 1 : 2,
  });

  ctx.textBaseline = "middle";
  ctx.fillStyle = palette.background;
  ctx.fillRect(0, 0, width, height);
  drawWordmark(ctx, family, layout.wordmark, strings.brand);
  setFont(ctx, family, 800, dareFit.size);
  drawDare(ctx, layout.dare, dareFit.lines, { text: dare, nameStart, nameEnd });
  drawMedallion(ctx, family, layout, {
    score: run.score,
    inARow: strings.inARow,
  });
  ctx.fillStyle = palette["foreground-muted"];
  setFont(ctx, family, 700, 56);
  drawLines(ctx, targetLines, layout.target);
  ctx.fillStyle = palette.accent;
  setFont(ctx, family, 700, linkFit.size);
  drawLines(ctx, linkFit.lines, layout.link);

  const blob = await new Promise<Blob | null>((resolve) => {
    canvas.toBlob(resolve, "image/png");
  });
  if (!blob) return null;
  return {
    canvas,
    file: new File([blob], `what-the-flag-${run.score}.png`, {
      type: "image/png",
    }),
  };
}
