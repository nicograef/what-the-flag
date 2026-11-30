import { messages } from "@/features/play/messages";
import type { Locale } from "@/lib/i18n/locale";

/** The score a share dares its visitor to reach: one more than the sharer. */
export function dareTarget(score: number): number {
  return score + 1;
}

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

/**
 * What the share button hands `navigator.share`: the story image with the text where the browser
 * shares both, else the text alone. The link rides inside `text`, never in `url`.
 */
export function buildShareData(
  text: string,
  file: File | null,
  canShare: ((data: ShareData) => boolean) | undefined,
): ShareData {
  if (file && canShare?.({ files: [file], text })) {
    return { files: [file], text };
  }
  return { text };
}
