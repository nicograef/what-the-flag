import type { ComponentProps, MouseEvent, ReactNode } from "react";
import { cn } from "cn";

type Variant = "primary" | "secondary";

const variants: Record<Variant, string> = {
  primary:
    "min-h-[72px] border-transparent bg-action px-5 text-[28px] font-black font-stretch-[80%] text-action-ink",
  secondary:
    "min-h-14 border-outline bg-transparent px-4 text-[22px] font-extrabold font-stretch-[80%] text-foreground",
};

/** The classes of a button, for a link that looks like one. */
export function buttonClass(variant: Variant = "primary"): string {
  return cn(
    "relative inline-flex items-center justify-center gap-2 rounded border-2 text-center leading-tight select-none [&_svg]:size-6 [&_svg]:shrink-0",
    "transition-opacity duration-100 active:opacity-90 motion-reduce:transition-none",
    "aria-disabled:cursor-default aria-disabled:opacity-40 aria-disabled:active:opacity-40",
    variants[variant],
  );
}

/**
 * A `<button>`. A guarded button is `aria-disabled`, ignores activation, keeps its label and
 * fades in, so a late tap from the previous screen does nothing.
 */
export function Button({
  variant = "primary",
  guarded = false,
  className,
  onClick,
  type = "button",
  ...props
}: ComponentProps<"button"> & {
  variant?: Variant;
  guarded?: boolean;
}): ReactNode {
  function click(event: MouseEvent<HTMLButtonElement>): void {
    if (guarded) {
      event.preventDefault();
      return;
    }
    onClick?.(event);
  }

  return (
    <button
      data-pressable=""
      type={type}
      aria-disabled={guarded || undefined}
      className={cn(buttonClass(variant), className)}
      onClick={click}
      {...props}
    />
  );
}
