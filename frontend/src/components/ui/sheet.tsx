import { X } from "lucide-react";
import { useEffect, useId, useRef, type ReactNode } from "react";

/**
 * A bottom sheet on a native `<dialog>` opened with `showModal()`, so the page behind is inert.
 * It is open while `opener` is set; Escape, the close button and a tap on the backdrop close it,
 * and focus returns to `opener`. Passed in, because Safari does not focus a button on click.
 */
export function Sheet({
  opener,
  title,
  closeLabel,
  onClose,
  children,
}: {
  /** The control that opened the sheet; null while it is closed. */
  opener: HTMLElement | null;
  title: string;
  /** The close button's accessible name. */
  closeLabel: string;
  onClose: () => void;
  children: ReactNode;
}): ReactNode {
  const ref = useRef<HTMLDialogElement>(null);
  /** Whether the last press began on the backdrop; a selection dragged out of the sheet ends there too. */
  const pressedBackdrop = useRef(false);
  const titleId = useId();
  const open = opener !== null;

  useEffect(() => {
    const dialog = ref.current;
    if (!dialog || !opener) {
      // oxlint-disable-next-line unicorn/no-useless-undefined -- consistent-return needs a value beside the cleanup.
      return undefined;
    }
    dialog.showModal();
    return () => {
      dialog.close();
      opener.focus();
    };
  }, [opener]);

  return (
    // oxlint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-noninteractive-element-interactions -- Escape closes through the native cancel; the click serves only backdrop taps.
    <dialog
      ref={ref}
      aria-labelledby={titleId}
      onCancel={(event) => {
        event.preventDefault();
        onClose();
      }}
      onPointerDown={(event) => {
        pressedBackdrop.current = event.target === event.currentTarget;
      }}
      onClick={(event) => {
        // A backdrop tap targets the dialog itself, at a point outside its box.
        if (!pressedBackdrop.current || event.target !== event.currentTarget)
          return;
        const box = event.currentTarget.getBoundingClientRect();
        const inside =
          event.clientX >= box.left &&
          event.clientX <= box.right &&
          event.clientY >= box.top &&
          event.clientY <= box.bottom;
        if (!inside) onClose();
      }}
      className="fixed inset-x-0 top-auto bottom-0 mx-auto mb-0 w-full max-w-md rounded-t bg-surface px-5 pt-5 pb-[max(1.5rem,env(safe-area-inset-bottom))] text-foreground backdrop:bg-[rgb(8_9_22/0.68)] open:motion-safe:animate-rise"
    >
      {open && (
        <div className="flex flex-col gap-3.5">
          <div className="flex items-center justify-between gap-3">
            <h2
              id={titleId}
              className="text-[32px] leading-none font-black font-stretch-[75%]"
            >
              {title}
            </h2>
            <button
              type="button"
              aria-label={closeLabel}
              className="-mr-2 flex size-11 shrink-0 items-center justify-center rounded"
              onClick={onClose}
            >
              <X aria-hidden="true" className="size-[26px]" strokeWidth={3} />
            </button>
          </div>
          {children}
        </div>
      )}
    </dialog>
  );
}
