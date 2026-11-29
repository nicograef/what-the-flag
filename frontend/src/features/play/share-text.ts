import { messages } from "@/features/play/messages";
import type { Locale } from "@/lib/i18n/locale";

/** The share link of a run, on the page's origin; the one place that forms it. */
export function shareUrl(shareId: string): string {
  return `${window.location.origin}/s/${shareId}`;
}

/** What a share sends: a daring line with name and score, and the share link. It names no question, option or country. */
export function buildShareText(
  locale: Locale,
  run: { name: string; score: number; shareId: string },
): { message: string; url: string } {
  return {
    message: messages[locale].shareText(run.name, run.score),
    url: shareUrl(run.shareId),
  };
}
