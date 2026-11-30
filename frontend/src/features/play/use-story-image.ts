import { useEffect, useState } from "react";
import { messages as appMessages } from "@/app/messages";
import { messages } from "@/features/play/messages";
import {
  paintStory,
  type StoryImage,
  type StoryRun,
} from "@/features/play/story-image";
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
    async function paint(): Promise<void> {
      const image = await paintStory(
        { name, score, link },
        {
          brand: appMessages[locale].brand,
          dare: messages[locale].challengedBy,
          inARow: messages[locale].inARow,
          target: messages[locale].target,
        },
      )
        // A paint that throws fails as a missing capability does.
        .catch(() => null);
      if (!live) return;
      if (image === null) {
        setStory({ state: "failed", image: null, url: null });
        return;
      }
      url = URL.createObjectURL(image.file);
      setStory({ state: "ready", image, url });
    }
    void paint();
    return () => {
      live = false;
      if (url !== null) URL.revokeObjectURL(url);
    };
  }, [name, score, link, locale]);

  return story;
}
