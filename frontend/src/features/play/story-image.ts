import { dareTarget } from "@/features/play/share-text";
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

/**
 * Paints the story image of a run and encodes it as a PNG. Any missing browser capability
 * returns null, so jsdom and old browsers show the message card instead.
 */
export async function paintStory(
  run: StoryRun,
  strings: StoryStrings,
): Promise<StoryImage | null> {
  // jsdom has no font loading API, so the painter stops here before touching a canvas.
  if (typeof document.fonts === "undefined") return null;
  const [before = "", after = ""] = strings.dare("\u0000").split("\u0000");
  const dare = before + run.name + after;
  const nameStart = before.length;
  const nameEnd = nameStart + run.name.length;
  const n = dareTarget(run.score);
  const target = strings.target(n);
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
  try {
    const faces = await Promise.all([
      document.fonts.load(`700 64px ${primary}`, sample),
      document.fonts.load(`800 64px ${primary}`, sample),
    ]);
    if (faces.some((loaded) => loaded.length === 0)) return null;
  } catch {
    return null;
  }

  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const ctx = canvas.getContext("2d");
  if (!ctx) return null;
  const colour = (token: keyof typeof palette): string => palette[token];

  const font = (weight: 700 | 800, size: number): void => {
    ctx.font = `${weight} ${size}px ${family}`;
  };
  const measure = (text: string): number => ctx.measureText(text).width;
  const fits = (text: string): boolean => measure(text) <= textWidth;
  /** One line if it fits, else the split at the space that makes the wider line narrowest. */
  const breakLines = (text: string): Line[] => {
    let best: Line[] = [{ text, start: 0 }];
    if (fits(text)) return best;
    let bestWidth = Infinity;
    for (let i = text.indexOf(" "); i !== -1; i = text.indexOf(" ", i + 1)) {
      const first = text.slice(0, i);
      const second = text.slice(i + 1);
      const wider = Math.max(measure(first), measure(second));
      if (wider < bestWidth) {
        bestWidth = wider;
        best = [
          { text: first, start: 0 },
          { text: second, start: i + 1 },
        ];
      }
    }
    return best;
  };

  font(800, 64);
  const dareLines = breakLines(dare);
  let dareSize = 64;
  while (dareSize > 40 && !dareLines.every((line) => fits(line.text))) {
    dareSize -= 1;
    font(800, dareSize);
  }
  font(700, 56);
  const targetLines = breakLines(target);
  let linkSize = 32;
  font(700, linkSize);
  while (linkSize > linkFloor && !fits(run.link)) {
    linkSize -= 1;
    font(700, linkSize);
  }
  // Below the floor the link breaks after `/s/`, so the share id keeps a line of its own.
  const cut = run.link.indexOf("/s/") + "/s/".length;
  const linkLines =
    fits(run.link) || cut < "/s/".length
      ? [run.link]
      : [run.link.slice(0, cut), run.link.slice(cut)];

  const layout = storyLayout({
    dare: dareLines.length === 1 ? 1 : 2,
    target: targetLines.length === 1 ? 1 : 2,
    link: linkLines.length === 1 ? 1 : 2,
  });
  const centreX = width / 2;
  ctx.textBaseline = "middle";
  ctx.fillStyle = colour("background");
  ctx.fillRect(0, 0, width, height);

  // The wordmark: the 64 px mark, a 20 px gap and the brand, centred together.
  font(800, 64);
  const markSize = 64;
  const markGap = 20;
  const pairWidth = markSize + markGap + measure(strings.brand);
  const markX = centreX - pairWidth / 2;
  const wordmarkY = centreY(layout.wordmark);
  ctx.save();
  ctx.translate(markX, wordmarkY - markSize / 2);
  ctx.scale(markSize / 32, markSize / 32);
  ctx.fillStyle = colour("foreground-muted");
  ctx.fill(new Path2D(brandMark.pole));
  ctx.fillStyle = colour("accent");
  ctx.fill(new Path2D(brandMark.pennant));
  ctx.restore();
  ctx.textAlign = "left";
  ctx.fillStyle = colour("foreground-muted");
  ctx.fillText(strings.brand, markX + markSize + markGap, wordmarkY);

  // The dare draws as runs of one colour, the name's characters in accent.
  font(800, dareSize);
  dareLines.forEach((line, i) => {
    const box = layout.dare[i];
    if (!box) return;
    const end = line.start + line.text.length;
    const cuts = [line.start, nameStart, nameEnd, end]
      .map((cut) => Math.min(Math.max(cut, line.start), end))
      .sort((a, b) => a - b);
    let x = centreX - measure(line.text) / 2;
    for (let c = 0; c < cuts.length - 1; c++) {
      const from = cuts[c] ?? end;
      const to = cuts[c + 1] ?? end;
      if (from === to) continue;
      const text = dare.slice(from, to);
      ctx.fillStyle =
        from >= nameStart && to <= nameEnd
          ? colour("accent")
          : colour("foreground");
      ctx.fillText(text, x, centreY(box));
      x += measure(text);
    }
  });

  const discY = centreY(layout.medallion);
  for (const [radius, token] of [
    [278, "rule"],
    [272, "surface"],
    [240, "accent"],
  ] as const) {
    ctx.beginPath();
    ctx.arc(centreX, discY, radius, 0, 2 * Math.PI);
    ctx.fillStyle = colour(token);
    ctx.fill();
  }

  ctx.textAlign = "center";
  ctx.fillStyle = colour("accent-ink");
  font(800, 233);
  ctx.fillText(String(run.score), centreX, centreY(layout.score));
  font(700, 48);
  ctx.fillText(strings.inARow, centreX, centreY(layout.inARow));

  ctx.fillStyle = colour("foreground-muted");
  font(700, 56);
  targetLines.forEach((line, i) => {
    const box = layout.target[i];
    if (box) ctx.fillText(line.text, centreX, centreY(box));
  });

  ctx.fillStyle = colour("accent");
  font(700, linkSize);
  linkLines.forEach((line, i) => {
    const box = layout.link[i];
    if (box) ctx.fillText(line, centreX, centreY(box));
  });

  const blob = await new Promise<Blob | null>((resolve) =>
    canvas.toBlob(resolve, "image/png"),
  );
  if (!blob) return null;
  return {
    canvas,
    file: new File([blob], `what-the-flag-${run.score}.png`, {
      type: "image/png",
    }),
  };
}
