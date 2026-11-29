import { Copy, Share2 } from "lucide-react";
import { useEffect, useState, type ReactNode } from "react";
import { messages as appMessages } from "@/app/messages";
import { Button } from "@/components/ui/button";
import { Sheet } from "@/components/ui/sheet";
import { messages } from "@/features/play/messages";
import type { StoryRun } from "@/features/play/story-image";
import { StoryRow } from "@/features/play/story-row";
import { useMessages } from "@/lib/i18n/messages";

const copiedMs = 2000;

/**
 * Shows the message friends receive as plain text, then hands it to the system share sheet where
 * the browser has one, or copies it. Below, the story row offers the run as a story image.
 */
export function ShareSheet({
  opener,
  text,
  story,
  onClose,
}: {
  /** The share button that opened the sheet; null while it is closed. */
  opener: HTMLElement | null;
  /** The whole message, link included. */
  text: string;
  story: StoryRun;
  onClose: () => void;
}): ReactNode {
  const t = useMessages(messages);
  const app = useMessages(appMessages);
  const [copied, setCopied] = useState(false);
  const native = typeof navigator.share === "function";
  const cut = text.lastIndexOf("\n");
  const message = text.slice(0, cut);
  const link = text.slice(cut + 1);

  useEffect(() => {
    if (!copied) return;
    const timer = setTimeout(() => setCopied(false), copiedMs);
    return () => clearTimeout(timer);
  }, [copied]);

  async function share(): Promise<void> {
    try {
      await navigator.share({ text });
    } catch {
      // The player closed the system share sheet.
    }
  }

  async function copy(): Promise<void> {
    try {
      await navigator.clipboard.writeText(text);
      setCopied(true);
    } catch {
      // Clipboard access was denied; the button stays as it is.
    }
  }

  return (
    <Sheet
      opener={opener}
      title={t.sheetTitle}
      closeLabel={app.close}
      onClose={onClose}
    >
      <p className="rounded bg-background px-4 py-3.5 text-[17px] leading-[1.4] font-semibold [overflow-wrap:anywhere]">
        {message}
        <br />
        <span className="text-foreground-muted">{link}</span>
      </p>
      {native && (
        <Button onClick={() => void share()} className="w-full">
          <Share2 aria-hidden="true" />
          {t.shareNative}
        </Button>
      )}
      <Button
        variant={native ? "secondary" : "primary"}
        onClick={() => void copy()}
        className="w-full"
      >
        {!native && <Copy aria-hidden="true" />}
        {t.copy}
      </Button>
      <p
        role="status"
        className="text-center text-[15px] font-bold text-success empty:absolute"
      >
        {copied ? t.copied : ""}
      </p>
      <StoryRow run={story} />
    </Sheet>
  );
}
