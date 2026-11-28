/** Registers the offline shell's worker once the page has loaded, where the browser has service workers. */
export function registerServiceWorker(): void {
  if (!("serviceWorker" in navigator)) return;
  window.addEventListener("load", () => {
    // A refused registration, as in a private window, leaves the site running without the offline shell.
    navigator.serviceWorker.register("/sw.js", { scope: "/" }).catch(() => {});
  });
}
