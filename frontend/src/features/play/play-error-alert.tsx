import type { ReactNode } from "react";
import { cn } from "cn";
import { playError } from "@/features/play/messages";
import { useLocale } from "@/lib/i18n/locale";

export function PlayErrorAlert({
  error,
  id,
  className,
}: {
  error: Error;
  id?: string;
  className?: string;
}): ReactNode {
  const { locale } = useLocale();
  return (
    <p
      id={id}
      role="alert"
      className={cn("text-[15px] text-danger", className)}
    >
      {playError(error, locale)}
    </p>
  );
}
