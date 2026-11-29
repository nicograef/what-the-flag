/// <reference types="node" />
import { readFileSync } from "node:fs";
import { expect, it } from "vitest";

// Vitest empties CSS imports, ?raw included, so the files are read from disk.
const read = (path: string) =>
  readFileSync(new URL(path, import.meta.url), "utf8");

interface Dataset {
  countries: {
    phraseSets: { words: { word: string; transliteration?: string }[] }[];
  }[];
}

/** The [first, last] code point ranges of every unicode-range in css. */
function ranges(css: string): [number, number][] {
  return [...css.matchAll(/unicode-range:([^;]+);/g)].flatMap((m) =>
    m[1]!.split(",").map((part): [number, number] => {
      const [from, to = from] = part.trim().slice(2).split("-");
      return [
        parseInt(from!.replaceAll("?", "0"), 16),
        parseInt(to!.replaceAll("?", "f"), 16),
      ];
    }),
  );
}

it("declares a font face for every code point of every phrase word", () => {
  const css = ["./index.css", "./fonts.css", "./noto-cjk.css"].map(read);
  const packageCss = css.flatMap((file) =>
    [...file.matchAll(/@import "(@fontsource\/[^"]+)";/g)].map((m) =>
      read(`../node_modules/${m[1]}`),
    ),
  );
  const declared = [...css, ...packageCss].flatMap(ranges);
  const { countries } = JSON.parse(
    read("../../backend/internal/country/dataset/countries.json"),
  ) as Dataset;
  const texts = countries.flatMap((c) =>
    c.phraseSets.flatMap((s) =>
      s.words.flatMap((w) => [w.word, w.transliteration ?? ""]),
    ),
  );
  const uncovered = new Set<string>();
  for (const text of texts) {
    for (const char of text.replace(/\s/g, "")) {
      const point = char.codePointAt(0)!;
      if (!declared.some(([from, to]) => from <= point && point <= to))
        uncovered.add(`U+${point.toString(16).toUpperCase()} ${char}`);
    }
  }
  expect([...uncovered]).toEqual([]);
});

it("declares every script face at one weight", () => {
  // A browser looks a family's glyphs up only in the faces of the weight it picked.
  const weights = [
    ...read("./fonts.css").matchAll(
      /font-family: "WTF Scripts";[^}]*font-weight: ([^;]+);/g,
    ),
  ].map((m) => m[1]);
  expect(new Set(weights)).toEqual(new Set(["700"]));
});

it("lists the script faces before any local-only face", () => {
  // A local() face has no unicode-range, so the system font behind it would take every script.
  const css = read("./index.css") + read("./fonts.css");
  const stack = css
    .match(/--font-sans:([^;]+);/)![1]!
    .split(",")
    .map((family) => family.trim().replaceAll('"', ""));
  const localOnly = [...css.matchAll(/@font-face\s*{([^}]*)}/g)]
    .filter(([, body]) => !/url\(/.test(body!))
    .map(([, body]) => body!.match(/font-family: "([^"]+)"/)![1]!);
  expect(localOnly).not.toEqual([]);
  for (const family of localOnly)
    expect(stack.indexOf("WTF Scripts")).toBeLessThan(stack.indexOf(family));
  expect(stack.indexOf("WTF Scripts")).toBeLessThan(
    stack.indexOf("var(--font-cjk)"),
  );
});
