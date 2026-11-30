import { afterEach, expect, it, vi } from "vitest";
import { detectLocale } from "@/lib/i18n/locale";

afterEach(() => {
  vi.restoreAllMocks();
});

it("detectLocale: stored value wins", () => {
  localStorage.setItem("wtf.locale", "en");
  vi.spyOn(navigator, "language", "get").mockReturnValue("de-DE");

  expect(detectLocale()).toBe("en");
});

it.each([
  { name: "de-AT is German", language: "de-AT", want: "de" },
  { name: "fr falls back to English", language: "fr", want: "en" },
])("detectLocale: $name", ({ language, want }) => {
  vi.spyOn(navigator, "language", "get").mockReturnValue(language);

  expect(detectLocale()).toBe(want);
});
