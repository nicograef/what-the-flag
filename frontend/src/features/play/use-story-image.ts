import { useEffect, useState } from "react";
import { messages as appMessages } from "@/app/messages";
import {
  paintStory,
  type StoryImage,
  type StoryRun,
} from "@/features/play/story-image";
import { messages as shareMessages } from "@/features/share/messages";
import { useLocale } from "@/lib/i18n/locale";

export type StoryImageState =
  | { state: "painting"; image: null; url: null }
  | { state: "ready"; image: StoryImage; url: string }
  | { state: "failed"; image: null; url: null };

/**
 * Paints the run's story image on mount, in the UI locale, so a share can send it within the tap.
 * The image's object URL lives until unmount.
 */
export function useStoryImage(run: StoryRun): StoryImageState {
  const { locale } = useLocale();
  const { name, score, link } = run;
  const [story, setStory] = useState<StoryImageState>({
    state: "painting",
    image: null,
    url: null,
  });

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
      // A paint that throws fails as a missing capability does.
      .catch(() => null)
      .then((image) => {
        if (!live) return;
        if (!image) {
          setStory({ state: "failed", image: null, url: null });
          return;
        }
        url = URL.createObjectURL(image.file);
        setStory({ state: "ready", image, url });
      });
    return () => {
      live = false;
      if (url) URL.revokeObjectURL(url);
    };
  }, [name, score, link, locale]);

  return story;
}
