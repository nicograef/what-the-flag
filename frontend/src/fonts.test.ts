/// <reference types="node" />
import { readFileSync } from "node:fs";
import { expect, it } from "vitest";
import { z } from "zod/mini";

// Vitest empties CSS imports, ?raw included, so the files are read from disk.
const read = (path: string) =>
  readFileSync(new URL(path, import.meta.url), "utf8");

const phraseSetSchema = z.object({
  lang: z.string(),
  words: z.array(
    z.object({ word: z.string(), transliteration: z.optional(z.string()) }),
  ),
});
type PhraseSet = z.infer<typeof phraseSetSchema>;

const datasetSchema = z.object({
  countries: z.array(z.object({ phraseSets: z.array(phraseSetSchema) })),
});

type Range = [number, number];

/** The first capture group of pattern in text; throws when pattern does not match. */
function capture(text: string, pattern: RegExp): string {
  const group = pattern.exec(text)?.[1];
  if (group === undefined) throw new Error(`no match for ${String(pattern)}`);
  return group;
}

/** The [first, last] code point ranges of every unicode-range in css. */
function ranges(css: string): Range[] {
  return Array.from(
    css.matchAll(/unicode-range:([^;]+);/gu),
    (m) => m[1],
  ).flatMap((list) =>
    list.split(",").map((part): Range => {
      const [from, to = from] = part.trim().slice(2).split("-");
      return [
        Number.parseInt(from.replaceAll("?", "0"), 16),
        Number.parseInt(to.replaceAll("?", "f"), 16),
      ];
    }),
  );
}

/** The ranges of the faces css declares itself and through its Fontsource imports. */
function declaredRanges(...files: string[]): Range[] {
  const sheets = files.map((file) => read(file));
  const imported = sheets.flatMap((css) =>
    Array.from(css.matchAll(/@import "(@fontsource\/[^"]+)";/gu), (m) =>
      read(`../node_modules/${m[1]}`),
    ),
  );
  return sheets.concat(imported).flatMap((css) => ranges(css));
}

// No Fontsource Latin subset holds the combining ring above (dv) or cedilla (mh), so the system font draws them.
const systemRendered = new Set([0x030a, 0x0327]);

const cjkLanguages = new Set(["ja", "zh", "ko"]);

/** The code points of a phrase set's words and transliterations, as `U+XXXX c` labels, that no face in its ranges covers. */
function uncoveredIn(set: PhraseSet, base: Range[], cjk: Range[]): string[] {
  const declared = cjkLanguages.has(set.lang.split("-")[0]) ? cjk : base;
  const text = set.words
    .map((w) => w.word + (w.transliteration ?? ""))
    .join("")
    .replaceAll(/\s/gu, "");
  return Array.from(text).flatMap((char) => {
    const point = char.codePointAt(0);
    if (
      point === undefined ||
      systemRendered.has(point) ||
      declared.some(([from, to]) => from <= point && point <= to)
    )
      return [];
    return [`U+${point.toString(16).toUpperCase()} ${char}`];
  });
}

it("declares a font face for every code point of every phrase word", () => {
  const base = declaredRanges("./index.css", "./fonts.css");
  // noto-cjk.css loads only with a Japanese, Chinese or Korean card.
  const cjk = [...base, ...declaredRanges("./noto-cjk.css")];
  const { countries } = datasetSchema.parse(
    JSON.parse(read("../../backend/internal/country/dataset/countries.json")),
  );
  const uncovered = countries
    .flatMap((c) => c.phraseSets)
    .flatMap((set) => uncoveredIn(set, base, cjk));
  expect([...new Set(uncovered)]).toEqual([]);
});

it("declares every script face at one weight", () => {
  // A browser looks a family's glyphs up only in the faces of the weight it picked.
  const weights = Array.from(
    read("./fonts.css").matchAll(
      /font-family: "WTF Scripts";[^}]*font-weight: ([^;]+);/gu,
    ),
    (m) => m[1],
  );
  expect(new Set(weights)).toEqual(new Set(["700"]));
});

it("lists the script faces before any local-only face", () => {
  // A local() face has no unicode-range, so the system font behind it would take every script.
  const css = read("./index.css") + read("./fonts.css");
  const stack = capture(css, /--font-sans:([^;]+);/u)
    .split(",")
    .map((family) => family.trim().replaceAll('"', ""));
  const localOnly = Array.from(
    css.matchAll(/@font-face\s*\{([^}]*)\}/gu),
    (m) => m[1],
  )
    .filter((body) => !body.includes("url("))
    .map((body) => capture(body, /font-family: "([^"]+)"/u));
  expect(localOnly).not.toEqual([]);
  for (const family of localOnly)
    expect(stack.indexOf("WTF Scripts")).toBeLessThan(stack.indexOf(family));
  expect(stack.indexOf("WTF Scripts")).toBeLessThan(
    stack.indexOf("var(--font-cjk)"),
  );
});
