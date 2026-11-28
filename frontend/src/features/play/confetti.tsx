import type { ReactNode } from "react";
import { useMedia } from "@/components/ui/hold-button";

const confettiColours = ["#FFC93C", "#34D399", "#FF6B7A", "#7DD3FC", "#FF9F43"];

/** Pieces that fall once over a record; none under reduced motion. */
export function Confetti(): ReactNode {
  const reduced = useMedia("(prefers-reduced-motion: reduce)");
  if (reduced) return null;
  return (
    <div
      aria-hidden="true"
      className="pointer-events-none fixed inset-0 overflow-hidden"
    >
      {Array.from({ length: 18 }, (_, i) => (
        <span
          key={i}
          data-motion=""
          className="absolute -top-4 h-4 w-2.5 animate-confetti rounded-[2px]"
          style={{
            left: `${(i * 37) % 100}%`,
            background: confettiColours[i % confettiColours.length],
            animationDelay: `${(i % 6) * 120}ms`,
          }}
        />
      ))}
    </div>
  );
}
