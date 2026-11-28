import { messages } from "@/features/play/messages";
import type { Locale } from "@/lib/i18n/locale";

/** The share link of a run, on the page's origin; the one place that forms it. */
export function shareUrl(shareId: string): string {
  return `${window.location.origin}/s/${shareId}`;
}

/** The message a share sends: name, score, a daring line and the share link. It names no question, option or country. */
export function buildShareText(
  locale: Locale,
  run: { name: string; score: number; shareId: string },
): string {
  return messages[locale].shareText(run.name, run.score, shareUrl(run.shareId));
}
