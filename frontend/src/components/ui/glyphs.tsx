import type { ReactNode } from "react";

/** What a prompt or an answer is. `regional_language` draws the language glyph. */
export type Kind =
  | "flag"
  | "name"
  | "capital"
  | "region"
  | "currency"
  | "language"
  | "regional_language"
  | "calling_code"
  | "neighbour";

type GlyphName = Kind | "podium" | "too_fast";

const language = <path d="M4 5h16v11H11l-5 4v-4H4z" />;

/** The paths of each glyph on a 24 px grid, from the handoff's SVGs. */
const paths: Record<GlyphName, ReactNode> = {
  flag: (
    <>
      <path d="M5 3v18" />
      <path d="M5 4h13l-3 4.5 3 4.5H5" />
    </>
  ),
  name: <path d="M6 4l8-1 5 5-2 6 2 5-7 2-7-4 2-6z" />,
  capital: (
    <>
      <circle cx="12" cy="12" r="9" />
      <path
        d="M12 6.5l1.6 3.6 3.9.4-2.9 2.6.8 3.9-3.4-2-3.4 2 .8-3.9-2.9-2.6 3.9-.4z"
        fill="currentColor"
        stroke="none"
      />
    </>
  ),
  region: (
    <>
      <circle cx="12" cy="12" r="9" />
      <path d="M3 12h18" />
      <path d="M12 3c3 3 3 15 0 18c-3-3-3-15 0-18z" />
    </>
  ),
  currency: (
    <>
      <ellipse cx="12" cy="7" rx="7" ry="3" />
      <path d="M5 7v5c0 1.7 3.1 3 7 3s7-1.3 7-3V7" />
      <path d="M5 12v5c0 1.7 3.1 3 7 3s7-1.3 7-3v-5" />
    </>
  ),
  language,
  regional_language: language,
  calling_code: (
    <>
      <rect x="7" y="2.5" width="10" height="19" rx="2" />
      <path d="M11 18h2" />
    </>
  ),
  neighbour: (
    <>
      <path d="M3 6h9v12H3z" />
      <path d="M12 6h9v12h-9z" fill="currentColor" />
    </>
  ),
  podium: <path d="M3 20v-7h6v7M9 20V6h6v14M15 20V10h6v10M2 20h20" />,
  too_fast: <path d="M5 6l6 6-6 6M13 6l6 6-6 6" />,
};

/**
 * A kind glyph, the podium or the too-fast mark in `currentColor`. With a label it is an image of
 * that name, else decorative.
 */
export function Glyph({
  kind,
  label,
  className,
}: {
  kind: GlyphName;
  label?: string;
  className?: string;
}): ReactNode {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={2}
      strokeLinejoin="round"
      className={className}
      {...(label === undefined
        ? { "aria-hidden": true }
        : { role: "img", "aria-label": label })}
    >
      {paths[kind]}
    </svg>
  );
}
