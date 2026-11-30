import {
  useId,
  useRef,
  useState,
  type ReactNode,
  type Ref,
  type SubmitEvent,
} from "react";
import { Button } from "@/components/ui/button";
import { HoldButton } from "@/components/ui/hold-button";
import { messages, playError } from "@/features/play/messages";
import { fitName } from "@/features/play/player-name";
import { useStartRun } from "@/features/play/use-start-run";
import { ApiError } from "@/lib/api";
import { useLocale } from "@/lib/i18n/locale";
import { useMessages } from "@/lib/i18n/messages";

/** The start: a hold to start a fresh run, the share page's hold to accept a dare, or a plain Play button. */
type StartAction = "start" | "accept" | "play";

/** Starts a fresh run under the name in the field, which holds the player's last name. */
export function NameForm({
  lastName,
  action,
  fromShare = false,
  playRef,
}: {
  /** The player's last name from `/api/me`; null leaves the field empty. */
  lastName: string | null;
  action: StartAction;
  /** Marks the run as started from a share page. */
  fromShare?: boolean;
  /** The plain Play button of `action` "play". */
  playRef?: Ref<HTMLButtonElement>;
}): ReactNode {
  const t = useMessages(messages);
  const { locale } = useLocale();
  const [typed, setTyped] = useState<string | null>(null);
  const name = typed ?? lastName ?? "";
  const inputId = useId();
  const hintId = useId();
  const errorId = useId();
  const start = useStartRun(fromShare);
  // The value before an IME composition, which may run past the cap until it commits; null outside one.
  const beforeComposition = useRef<string | null>(null);

  function fit(input: HTMLInputElement, before: string): void {
    const fitted = fitName(before, input.value);
    if (fitted !== input.value) {
      // Writing the value here keeps React from writing it back, which would move the caret to the end.
      const fromEnd =
        input.value.length - (input.selectionEnd ?? input.value.length);
      input.value = fitted;
      const caret = Math.max(0, fitted.length - fromEnd);
      input.setSelectionRange(caret, caret);
    }
    setTyped(fitted);
  }

  const fieldError =
    start.error instanceof ApiError && start.error.field === "name";

  function submit(event: SubmitEvent<HTMLFormElement>): void {
    event.preventDefault();
    if (start.isPending) return;
    start.mutate(name);
  }

  return (
    <form onSubmit={submit} noValidate className="flex flex-col gap-2">
      <div className="flex items-baseline justify-between gap-3">
        <label htmlFor={inputId} className="text-base font-extrabold">
          {t.nameLabel}
        </label>
        <span id={hintId} className="text-sm text-foreground-muted">
          {t.namePublic}
        </span>
      </div>
      <input
        id={inputId}
        name="name"
        // oxlint-disable-next-line jsx-a11y/autocomplete-valid -- "nickname" is a WHATWG autofill field name.
        autoComplete="nickname"
        placeholder={t.namePlaceholder}
        value={name}
        onChange={(e) => {
          if (beforeComposition.current === null) fit(e.target, name);
          else setTyped(e.target.value);
        }}
        onCompositionStart={() => {
          beforeComposition.current = name;
        }}
        onCompositionEnd={(e) => {
          const before = beforeComposition.current ?? name;
          beforeComposition.current = null;
          fit(e.currentTarget, before);
        }}
        aria-invalid={fieldError}
        aria-describedby={fieldError ? `${errorId} ${hintId}` : hintId}
        autoCapitalize="none"
        autoCorrect="off"
        spellCheck={false}
        enterKeyHint="go"
        className="h-14 w-full min-w-0 rounded border-2 border-outline bg-surface px-4 text-xl font-semibold placeholder:text-foreground-muted aria-invalid:border-danger"
      />
      {start.isError && (
        <p id={errorId} role="alert" className="text-[15px] text-danger">
          {playError(start.error, locale)}
        </p>
      )}
      {action === "play" ? (
        <Button
          ref={playRef}
          type="submit"
          guarded={start.isPending}
          className="w-full"
        >
          {t.play}
        </Button>
      ) : (
        <HoldButton
          label={action === "accept" ? t.accept : t.start}
          holdLabel={action === "accept" ? t.holdToAccept : t.holdToStart}
          guarded={start.isPending}
          className="w-full"
          onCommit={(button) => button.form?.requestSubmit()}
        />
      )}
    </form>
  );
}
