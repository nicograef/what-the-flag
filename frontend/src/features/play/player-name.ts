/** The server's cap on a player name, in code points after NFKC with whitespace trimmed and collapsed. */
const maxNameLength = 20;

function nameLength(raw: string): number {
  return Array.from(raw.normalize("NFKC").trim().replace(/\s+/g, " ")).length;
}

/** The longest code-point prefix of `raw` whose length, counted as the server counts it, fits the cap. */
export function clampName(raw: string): string {
  if (nameLength(raw) <= maxNameLength) return raw;
  const chars = Array.from(raw);
  // The length grows with the prefix, so `fits` always fits and `over` never does.
  let fits = 0;
  let over = chars.length;
  while (over - fits > 1) {
    const mid = Math.floor((fits + over) / 2);
    if (nameLength(chars.slice(0, mid).join("")) <= maxNameLength) fits = mid;
    else over = mid;
  }
  return chars.slice(0, fits).join("");
}
