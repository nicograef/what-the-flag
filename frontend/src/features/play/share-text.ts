import { messages } from "@/features/play/messages";
import type { Locale } from "@/lib/i18n/locale";

/** The score a share dares its visitor to reach: one more than the sharer. */
export function dareTarget(score: number): number {
  return score + 1;
}

/** The dare's text before and after the name, wherever the locale puts it. */
export function dareParts(
  template: (name: string) => string,
): [before: string, after: string] {
  const [before = "", after = ""] = template("\u0000").split("\u0000");
  return [before, after];
}

/** The share link of a run on the page's host, without the scheme; the one place that forms it. */
export function shareLink(shareId: string): string {
  return `${window.location.host}/s/${shareId}`;
}

/** What a share sends: a daring line with name and score, and the share link. It names no question, option or country. */
export function buildShareText(
  locale: Locale,
  run: { name: string; score: number; shareId: string },
): { message: string; url: string } {
  return {
    message: messages[locale].shareText(run.name, run.score),
    url: `${window.location.protocol}//${shareLink(run.shareId)}`,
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
  if (file !== null && canShare?.({ files: [file], text }) === true) {
    return { files: [file], text };
  }
  return { text };
}
