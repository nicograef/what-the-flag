import { Smartphone, X } from "lucide-react";
import { useState, type ReactNode } from "react";
import { Sheet } from "@/components/ui/sheet";
import { useInstallOffer } from "@/features/install/install-offer";
import { messages } from "@/features/install/messages";
import { messages as playMessages } from "@/features/play/messages";
import { useMessages } from "@/lib/i18n/messages";

/**
 * The offer to install the app: the browser's dialog, or the iOS steps in a sheet; absent without an offer.
 * `onGone` runs when a press removes the row, so focus can move to a control that stays.
 */
export function InstallRow({ onGone }: { onGone: () => void }): ReactNode {
  const t = useMessages(messages);
  const { close } = useMessages(playMessages);
  const { offer, install, hide } = useInstallOffer();
  const [opener, setOpener] = useState<HTMLElement | null>(null);

  if (offer === null) return null;

  return (
    <div className="flex items-center">
      <button
        type="button"
        className="flex min-h-11 flex-1 items-center justify-center gap-2 rounded-chip text-[15px] text-foreground-soft"
        onClick={(event) => {
          if (offer === "steps") {
            setOpener(event.currentTarget);
            return;
          }
          void install();
          onGone();
        }}
      >
        <Smartphone aria-hidden="true" className="size-[18px]" />
        {t.installRow}
      </button>
      <button
        type="button"
        aria-label={t.installHide}
        className="flex size-11 shrink-0 items-center justify-center rounded-chip text-foreground-muted"
        onClick={() => {
          hide();
          onGone();
        }}
      >
        <X aria-hidden="true" className="size-5" />
      </button>
      <Sheet
        opener={opener}
        title={t.installSheetTitle}
        closeLabel={close}
        onClose={() => setOpener(null)}
      >
        <p className="-mt-2 text-[15px] text-foreground-muted">
          {t.installSheetBody}
        </p>
        <ol className="flex list-decimal flex-col gap-2 pl-6 text-[17px]">
          <li>{t.installStep1}</li>
          <li>{t.installStep2}</li>
          <li>{t.installStep3}</li>
        </ol>
      </Sheet>
    </div>
  );
}
