import { Share2 } from "lucide-react";
import { useEffect, useState, type ReactNode } from "react";
import { messages as appMessages } from "@/app/messages";
import { Button, buttonClass } from "@/components/ui/button";
import { Sheet } from "@/components/ui/sheet";
import { messages } from "@/features/play/messages";
import {
  buildShareData,
  buildShareText,
  shareLink,
} from "@/features/play/share-text";
import type { StoryRun } from "@/features/play/story-image";
import { useStoryImage } from "@/features/play/use-story-image";
import { useLocale } from "@/lib/i18n/locale";
import { useMessages } from "@/lib/i18n/messages";
import { cn } from "cn";

const copiedMs = 2000;

type Status = "copied" | "copyFailed" | "shareFailed";

/**
 * The share sheet around the run's story image: one share that sends the image with the text and
 * link where the browser allows, and copy and save beside it.
 */
export function ShareSheet({
  opener,
  run,
  onClose,
}: {
  /** The share button that opened the sheet; null while it is closed. */
  opener: HTMLElement | null;
  run: { name: string; score: number; shareId: string };
  onClose: () => void;
}): ReactNode {
  const t = useMessages(messages);
  const app = useMessages(appMessages);
  const { locale } = useLocale();
  const { message, url } = buildShareText(locale, run);
  const story = {
    name: run.name,
    score: run.score,
    link: shareLink(run.shareId),
  };

  return (
    <Sheet
      opener={opener}
      title={t.sheetTitle}
      closeLabel={app.close}
      onClose={onClose}
    >
      <ShareBody message={message} url={url} story={story} />
    </Sheet>
  );
}

/** The sheet's content; it mounts with the open sheet, so the image paints on open and its URL goes on close. */
function ShareBody({
  message,
  url,
  story,
}: {
  message: string;
  url: string;
  story: StoryRun;
}): ReactNode {
  const t = useMessages(messages);
  const image = useStoryImage(story);
  const [status, setStatus] = useState<Status | null>(null);
  const native = typeof navigator.share === "function";
  const text = `${message}\n${url}`;

  useEffect(() => {
    const timer =
      status === "copied"
        ? setTimeout(() => setStatus(null), copiedMs)
        : undefined;
    return () => clearTimeout(timer);
  }, [status]);

  // No await before navigator.share: the browser grants it only inside the tap's activation.
  function share(): void {
    setStatus(null);
    const data = buildShareData(
      text,
      image.image?.file ?? null,
      typeof navigator.canShare === "function"
        ? (candidate) => navigator.canShare(candidate)
        : undefined,
    );
    navigator.share(data).catch((err: unknown) => {
      if (err instanceof DOMException && err.name === "AbortError") return;
      setStatus("shareFailed");
    });
  }

  async function copy(): Promise<void> {
    setStatus(null);
    try {
      await navigator.clipboard.writeText(text);
      setStatus("copied");
    } catch {
      setStatus("copyFailed");
    }
  }

  const save = image.state === "ready" && (
    <a
      href={image.url}
      download={image.image.file.name}
      className={cn(buttonClass("secondary"), "flex-1 basis-0")}
    >
      {t.storySave}
    </a>
  );

  return (
    <>
      {image.state === "failed" ? (
        <p className="rounded bg-background px-4 py-3.5 text-[17px] leading-[1.4] font-semibold [overflow-wrap:anywhere]">
          {message}
          <span className="block truncate text-foreground-muted">{url}</span>
        </p>
      ) : (
        <>
          <div
            role="img"
            aria-label={
              image.state === "ready"
                ? t.storyAlt(story.name, story.score)
                : t.storyPainting
            }
            aria-busy={image.state === "painting" || undefined}
            ref={(element) => {
              if (image.state === "ready") element?.append(image.image.canvas);
            }}
            // theme-dark: the placeholder takes the image's fixed dark palette, so no light box flashes dark.
            className={cn(
              "theme-dark aspect-[9/16] h-[min(17rem,36svh)] self-center overflow-hidden rounded bg-background ring-2 ring-rule [&>canvas]:size-full",
              image.state === "painting" && "motion-safe:animate-pulse",
            )}
          />
          <p className="line-clamp-2 text-center text-[15px] leading-[1.4] text-foreground-muted [overflow-wrap:anywhere]">
            {message}
          </p>
        </>
      )}
      {native ? (
        <>
          <Button onClick={share} className="w-full">
            <Share2 aria-hidden="true" />
            {t.shareNative}
          </Button>
          <div className="flex gap-2.5">
            <Button
              variant="secondary"
              onClick={() => void copy()}
              className="flex-1 basis-0"
            >
              {t.copy}
            </Button>
            {save}
          </div>
        </>
      ) : (
        <>
          <Button onClick={() => void copy()} className="w-full">
            {t.copy}
          </Button>
          {image.state === "ready" && <div className="flex">{save}</div>}
        </>
      )}
      <p
        role="status"
        className={cn(
          "h-6 text-center text-[15px] leading-6 font-bold",
          status === "copied" ? "text-success" : "text-danger",
        )}
      >
        {status !== null && t[status]}
      </p>
    </>
  );
}
