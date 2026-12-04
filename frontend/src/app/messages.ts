import { ApiError } from "@/lib/api";
import { errorMessage } from "@/lib/i18n/error-messages";
import type { Locale } from "@/lib/i18n/locale";
import { defineMessages } from "@/lib/i18n/messages";

export const messages = defineMessages({
  de: {
    brand: "What The Flag",
    leaderboard: "Rangliste",
    switchLocale: "English",
    switchLocaleShort: "EN",
    owner: "Nico Gräf",
    creditsLink: "Daten & Lizenzen",
    privacyLink: "Datenschutz",
    notFound: "Diese Seite gibt es nicht.",
    backHome: "Zur Startseite",
    loading: "Wird geladen …",
    retry: "Erneut versuchen",
    close: "Schließen",
    play: "Spielen",
    errors: {
      invalid_name:
        "Erlaubt sind 1 bis 20 Zeichen mit mindestens einem Buchstaben oder einer Ziffer: Buchstaben, Ziffern, Leerzeichen, _, - und Punkt.",
      run_not_found: "Dieses Spiel gibt es nicht.",
    },
  },
  en: {
    brand: "What The Flag",
    leaderboard: "Leaderboard",
    switchLocale: "Deutsch",
    switchLocaleShort: "DE",
    owner: "Nico Gräf",
    creditsLink: "Data & licences",
    privacyLink: "Privacy",
    notFound: "This page does not exist.",
    backHome: "Back to home",
    loading: "Loading …",
    retry: "Try again",
    close: "Close",
    play: "Play",
    errors: {
      invalid_name:
        "Use 1 to 20 characters with at least one letter or digit: letters, digits, spaces, _, - and full stops.",
      run_not_found: "This game does not exist.",
    },
  },
});

type ErrorCode = keyof (typeof messages)["de"]["errors"];

function isErrorCode(code: string): code is ErrorCode {
  return Object.hasOwn(messages.de.errors, code);
}

/** The text for an error: a run's codes first, then the generic ones. */
export function playError(err: unknown, locale: Locale): string {
  if (err instanceof ApiError && isErrorCode(err.code)) {
    return messages[locale].errors[err.code];
  }
  return errorMessage(err, locale);
}
