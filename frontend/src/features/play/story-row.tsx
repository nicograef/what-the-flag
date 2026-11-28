import { Download, Share2 } from "lucide-react";
import { useEffect, useState, type ReactNode } from "react";
import { messages as appMessages } from "@/app/messages";
import { Button, buttonClass } from "@/components/ui/button";
import { messages } from "@/features/play/messages";
import {
  paintStory,
  type StoryImage,
  type StoryRun,
} from "@/features/play/story-image";
import { messages as shareMessages } from "@/features/share/messages";
import { useLocale } from "@/lib/i18n/locale";
import { useMessages } from "@/lib/i18n/messages";

/**
 * The share sheet's story row: a thumbnail of the story image beside its save link, and a story
 * share where the browser can share the file. It paints on mount, so the share runs in the tap,
 * and renders nothing until the image exists.
 */
export function StoryRow({ run }: { run: StoryRun }): ReactNode {
  const t = useMessages(messages);
  const { locale } = useLocale();
  const { name, score, link } = run;
  const [story, setStory] = useState<{ image: StoryImage; url: string } | null>(
    null,
  );

  useEffect(() => {
    let live = true;
    let url: string | null = null;
    void paintStory(
      { name, score, link },
      {
        brand: appMessages[locale].brand,
        dare: shareMessages[locale].challengedBy,
        inARow: shareMessages[locale].inARow,
        target: shareMessages[locale].target,
      },
    )
      // A paint that throws shows no row, as a missing capability does.
      .catch(() => null)
      .then((image) => {
        if (!live || !image) return;
        url = URL.createObjectURL(image.file);
        setStory({ image, url });
      });
    return () => {
      live = false;
      if (url) URL.revokeObjectURL(url);
    };
  }, [name, score, link, locale]);

  if (!story) return null;
  const { canvas, file } = story.image;
  const shareable =
    typeof navigator.canShare === "function" &&
    navigator.canShare({ files: [file] });

  async function share(): Promise<void> {
    try {
      await navigator.share({ files: [file] });
    } catch {
      // The player closed the system share sheet.
    }
  }

  return (
    <div className="flex items-center gap-3">
      <div
        role="img"
        aria-label={t.storyAlt(name, score)}
        ref={(element) => {
          element?.append(canvas);
        }}
        className="h-32 w-[72px] shrink-0 overflow-hidden rounded-chip [&>canvas]:size-full"
      />
      <div className="flex flex-1 flex-col gap-2">
        {shareable && (
          <Button
            variant="secondary"
            onClick={() => void share()}
            className="w-full"
          >
            <Share2 aria-hidden="true" />
            {t.storyShare}
          </Button>
        )}
        <a
          href={story.url}
          download={file.name}
          className={buttonClass("secondary")}
        >
          <Download aria-hidden="true" />
          {t.storySave}
        </a>
      </div>
    </div>
  );
}
