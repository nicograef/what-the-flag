import type { ReactNode } from "react";
import { cn } from "cn";
import { Button } from "@/components/ui/button";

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
  /** A guarded action ignores activation, such as a retry while its request runs. */
  action?: { label: string; onClick: () => void; guarded?: boolean };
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
        <Button
          guarded={action.guarded}
          onClick={action.onClick}
          className="ml-auto min-h-11 shrink-0 border-0 px-3 text-[15px] font-extrabold font-stretch-[100%]"
        >
          {action.label}
        </Button>
      )}
    </div>
  );
}
