import { useMutation, useQueryClient } from "@tanstack/react-query";
import {
  useId,
  useState,
  type FormEvent,
  type ReactNode,
  type Ref,
} from "react";
import { useNavigate } from "react-router";
import { Button } from "@/components/ui/button";
import { HoldButton } from "@/components/ui/hold-button";
import { meKey, startRun, type Me } from "@/features/play/api";
import { messages, playError } from "@/features/play/messages";
import { ApiError, useApiClient } from "@/lib/api";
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
  const api = useApiClient();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [typed, setTyped] = useState<string | null>(null);
  const name = typed ?? lastName ?? "";
  const inputId = useId();
  const hintId = useId();
  const errorId = useId();
  const start = useMutation({
    mutationFn: (body: { name: string }) =>
      startRun(api, fromShare ? { ...body, fromShare } : body),
    onSuccess: async ({ runId }, { name: started }) => {
      // The cached name stands in until the refetch, so the home page never shows the previous one.
      queryClient.setQueryData<Me>(
        meKey,
        (old) => old && { ...old, lastName: started },
      );
      void queryClient.invalidateQueries({
        queryKey: meKey,
        refetchType: "none",
      });
      await navigate(`/play/${runId}`);
    },
  });

  const fieldError =
    start.error instanceof ApiError && start.error.field === "name";

  function submit(event: FormEvent<HTMLFormElement>): void {
    event.preventDefault();
    if (start.isPending) return;
    start.mutate({ name });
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
        autoComplete="nickname"
        placeholder={t.namePlaceholder}
        value={name}
        onChange={(e) => setTyped(e.target.value)}
        aria-invalid={fieldError}
        aria-describedby={fieldError ? `${errorId} ${hintId}` : hintId}
        maxLength={20}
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
          className="mt-1 w-full"
        >
          {t.play}
        </Button>
      ) : (
        <HoldButton
          label={action === "accept" ? t.accept : t.start}
          holdLabel={action === "accept" ? t.holdToAccept : t.holdToStart}
          guarded={start.isPending}
          className="mt-1 w-full"
          onCommit={(button) => button.form?.requestSubmit()}
        />
      )}
    </form>
  );
}
