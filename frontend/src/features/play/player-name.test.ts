import { expect, it } from "vitest";
import { clampName } from "@/features/play/player-name";

const adlam = "\u{1E900}";

it.each([
  { name: "20 ASCII letters stay", raw: "a".repeat(20), want: "a".repeat(20) },
  { name: "a 21st letter goes", raw: "a".repeat(21), want: "a".repeat(20) },
  {
    name: "20 astral letters stay",
    raw: adlam.repeat(20),
    want: adlam.repeat(20),
  },
  {
    name: "a 21st astral letter goes",
    raw: adlam.repeat(21),
    want: adlam.repeat(20),
  },
  {
    name: "spaces the server trims and collapses do not count",
    raw: `  ${"a".repeat(10)}   ${"b".repeat(9)}  `,
    want: `  ${"a".repeat(10)}   ${"b".repeat(9)}  `,
  },
  {
    name: "a mark that composes with its letter counts once",
    raw: "é".repeat(20),
    want: "é".repeat(20),
  },
])("clampName: $name", ({ raw, want }) => {
  expect(clampName(raw)).toBe(want);
});
