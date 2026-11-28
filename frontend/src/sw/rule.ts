export type Rule = "bypass" | "network-first" | "cache-first";

/** How the service worker answers a request: only navigations and the build's `/assets/` files are its own. */
export function requestRule(
  request: { method: string; url: string; mode: string },
  origin: string,
): Rule {
  const url = new URL(request.url, origin);
  if (request.method !== "GET" || url.origin !== origin) return "bypass";
  if (url.pathname.startsWith("/api/")) return "bypass";
  if (request.mode === "navigate") return "network-first";
  if (url.pathname.startsWith("/assets/")) return "cache-first";
  return "bypass";
}
