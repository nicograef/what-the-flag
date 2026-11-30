import type { ReactNode } from "react";
import { Link } from "react-router";
import { ChevronRight, Trophy } from "lucide-react";
import { cn } from "cn";
import { Glyph } from "@/components/ui/glyphs";

export interface StatCell {
  label: string;
  value: number | string;
  glyph?: "trophy" | "podium";
  /** Makes the value a link with a chevron, such as the rank to the leaderboard. */
  to?: string;
  /** Draws value and glyph in `emphasis`, as the player's own rank. */
  emphasis?: boolean;
}

/** The value's colour: the record ground's ink, the emphasis, or muted glyphs on a plain value. */
function valueTone(cell: StatCell, record: boolean): string | false {
  if (record) return "text-record-ink";
  if (cell.emphasis === true) return "text-emphasis";
  return cell.to === undefined && "[&>svg]:text-foreground-muted";
}

/** One or two labelled numbers under a 2 px rule. `record` draws it on the gold record ground. */
export function StatPair({
  cells,
  tone,
  label,
}: {
  cells: StatCell[];
  tone?: "record";
  /** The list's accessible name, where the page has more than one. */
  label?: string;
}): ReactNode {
  const record = tone === "record";
  return (
    <dl
      role={label === undefined ? undefined : "group"}
      aria-label={label}
      className={cn(
        "grid grid-cols-2 gap-3 border-t-2 pt-2.5",
        record ? "border-record-ink text-record-ink" : "border-rule",
      )}
    >
      {cells.map((cell) => {
        const value = (
          <>
            {cell.glyph === "trophy" && (
              <Trophy aria-hidden="true" className="size-[22px] shrink-0" />
            )}
            {cell.glyph === "podium" && (
              <Glyph kind="podium" className="size-[22px] shrink-0" />
            )}
            <span className="tabular-nums">{cell.value}</span>
          </>
        );
        const valueClass = cn(
          "flex min-h-11 items-center gap-2 text-[32px] leading-none font-black font-stretch-[75%]",
          valueTone(cell, record),
        );
        return (
          <div key={cell.label} className="flex min-w-0 flex-col">
            <dt
              className={cn(
                "text-[15px] font-semibold",
                record ? "text-record-ink" : "text-foreground-muted",
              )}
            >
              {cell.label}
            </dt>
            <dd className="m-0">
              {cell.to === undefined ? (
                <span className={valueClass}>{value}</span>
              ) : (
                <Link to={cell.to} className={cn(valueClass, "w-fit")}>
                  {value}
                  <ChevronRight
                    aria-hidden="true"
                    className="size-[18px] shrink-0"
                    strokeWidth={3}
                  />
                </Link>
              )}
            </dd>
          </div>
        );
      })}
    </dl>
  );
}
