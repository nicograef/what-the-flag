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

/** Whether a feature's file may import path; its tests may also use the test helpers and files outside src/. */
function allowed(file: string, path: string): boolean {
  if (!path.startsWith("/") || path.endsWith(".css")) return true;
  if (/^\/src\/(?:app|components|lib)\//u.test(path)) return true;
  if (/\.test\.tsx?$/u.test(file) && /^\/(?!src\/)|^\/src\/test\//u.test(path))
    return true;
  return featureOf(`${path}/`) === featureOf(file);
}

/** The imports of file outside its allow-list, as `<file> imports <specifier>`. */
function forbiddenImports(file: string, text: string): string[] {
  return [...text.matchAll(SPECIFIER)]
    .map((match) => match[1] ?? "")
    .filter((specifier) => !allowed(file, target(file, specifier)))
    .map((specifier) => `${file} imports ${specifier}`);
}

test("a feature imports only app/, components/, lib/ and itself", () => {
  const offenders = Object.entries(sources).flatMap(([file, text]) =>
    forbiddenImports(file, text),
  );
  expect(offenders).toEqual([]);
});
