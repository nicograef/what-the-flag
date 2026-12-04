import { expect, test } from "vitest";

const sources = import.meta.glob<string>("/src/features/**/*.{ts,tsx}", {
  query: "?raw",
  import: "default",
  eager: true,
});

const SPECIFIER = /(?:from|import)\s*\(?\s*['"]([^'"]+)['"]/gu;

function featureOf(path: string): string | undefined {
  return /^\/src\/features\/([^/]+)\//u.exec(path)?.[1];
}

function target(file: string, specifier: string): string {
  if (specifier.startsWith("@/")) return `/src/${specifier.slice(2)}`;
  if (specifier.startsWith("."))
    return new URL(specifier, `file://${file}`).pathname;
  return specifier;
}

/** The imports of file that resolve into another feature, as `<file> imports <specifier>`. */
function siblingImports(file: string, text: string): string[] {
  return [...text.matchAll(SPECIFIER)]
    .map((match) => match[1] ?? "")
    .filter((specifier) => {
      const other = featureOf(`${target(file, specifier)}/`);
      return other !== undefined && other !== featureOf(file);
    })
    .map((specifier) => `${file} imports ${specifier}`);
}

test("no feature imports a sibling feature", () => {
  const offenders = Object.entries(sources).flatMap(([file, text]) =>
    siblingImports(file, text),
  );
  expect(offenders).toEqual([]);
});
