import type { ReactNode } from "react";
import { cn } from "cn";

/**
 * An inline notice with an icon and at most one action, which wraps to its own line when narrow.
 * A warning is a `role=status`, a danger a `role=alert`.
 */
export function Banner({
  tone,
  icon,
  children,
  action,
}: {
  tone: "warning" | "danger";
  icon: ReactNode;
  children: ReactNode;
  action?: { label: string; onClick: () => void };
}): ReactNode {
  return (
    <div
      role={tone === "danger" ? "alert" : "status"}
      className={cn(
        "flex flex-wrap items-center gap-2.5 rounded bg-surface py-2.5 pr-2.5 pl-3.5 [&>svg]:size-[22px] [&>svg]:shrink-0",
        tone === "danger" ? "[&>svg]:text-danger" : "[&>svg]:text-emphasis",
      )}
    >
      {icon}
      <span className="flex-1 basis-40 text-[15px] leading-snug">
        {children}
      </span>
      {action && (
        <button
          type="button"
          onClick={action.onClick}
          className="ml-auto min-h-11 shrink-0 rounded bg-action px-3 text-[15px] font-extrabold text-action-ink"
        >
          {action.label}
        </button>
      )}
    </div>
  );
}
