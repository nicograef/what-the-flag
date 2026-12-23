import type { ReactNode } from "react";
import { playError } from "@/app/messages";
import { useLocale } from "@/lib/i18n/locale";

export function PlayErrorAlert({
  error,
  id,
}: {
  error: Error;
  id?: string;
}): ReactNode {
  const { locale } = useLocale();
  return (
    <p id={id} role="alert" className="text-[15px] text-danger">
      {playError(error, locale)}
    </p>
  );
}
