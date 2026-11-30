/** The server's cap on a player name, in code points after NFKC with whitespace trimmed and collapsed. */
const maxNameLength = 20;

function nameLength(raw: string): number {
  return Array.from(raw.normalize("NFKC").trim().replaceAll(/\s+/gu, " "))
    .length;
}

/**
 * The edit from `before` to `after`, with the inserted text cut to its longest code-point prefix that keeps the name,
 * counted as the server counts it, within the cap. The text around the insertion stays, as with a native `maxLength`.
 */
export function fitName(before: string, after: string): string {
  if (nameLength(after) <= maxNameLength) return after;
  const old = Array.from(before);
  const now = Array.from(after);
  let head = 0;
  while (head < old.length && head < now.length && old[head] === now[head])
    head++;
  let tail = 0;
  while (
    tail < old.length - head &&
    tail < now.length - head &&
    old[old.length - 1 - tail] === now[now.length - 1 - tail]
  )
    tail++;
  const start = now.slice(0, head).join("");
  const end = now.slice(now.length - tail).join("");
  const inserted = now.slice(head, now.length - tail);
  // The length grows with the inserted prefix, so `fits` always fits or is 0, and `over` never fits.
  let fits = 0;
  let over = inserted.length;
  while (over - fits > 1) {
    const mid = Math.floor((fits + over) / 2);
    if (
      nameLength(start + inserted.slice(0, mid).join("") + end) <= maxNameLength
    )
      fits = mid;
    else over = mid;
  }
  return start + inserted.slice(0, fits).join("") + end;
}
