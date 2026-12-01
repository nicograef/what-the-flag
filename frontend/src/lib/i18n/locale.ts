import { useSyncExternalStore } from "react";
import { createListeners } from "@/lib/listeners";
import { readItem, writeItem } from "@/lib/storage";

export type Locale = "de" | "en";

const storageKey = "wtf.locale";

let current: Locale | null = null;
const { subscribe, notify } = createListeners();

function isLocale(value: unknown): value is Locale {
  return value === "de" || value === "en";
}

/** The stored choice, else German for a German browser, else English. */
export function detectLocale(): Locale {
  const stored = readItem(storageKey);
  if (isLocale(stored)) return stored;
  return navigator.language.toLowerCase().startsWith("de") ? "de" : "en";
}

function getLocale(): Locale {
  current ??= detectLocale();
  return current;
}

export function setLocale(locale: Locale): void {
  current = locale;
  writeItem(storageKey, locale);
  notify();
}

/** Forgets the in-memory choice, so the next read detects again. Test setup only. */
export function resetLocaleStore(): void {
  current = null;
  notify();
}

export function useLocale(): {
  locale: Locale;
  setLocale: (locale: Locale) => void;
} {
  const locale = useSyncExternalStore(subscribe, getLocale);
  return { locale, setLocale };
}
