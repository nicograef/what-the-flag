import { describe, expect, it } from "vitest";
import indexHtml from "../../../index.html?raw";
import manifestJson from "../../../public/manifest.webmanifest?raw";

const pngs: Record<string, string> = import.meta.glob(
  "../../../public/**/*.png",
  {
    eager: true,
    query: "?inline",
    import: "default",
  },
);

interface Manifest {
  description: string;
  theme_color: string;
  background_color: string;
  icons: { src: string; sizes: string }[];
}

const manifest = JSON.parse(manifestJson) as Manifest;
const shell = new DOMParser().parseFromString(indexHtml, "text/html");

/** The width x height a PNG's IHDR chunk states, read from bytes 16 to 23. */
function pngSize(publicPath: string): string {
  const dataUrl = pngs[`../../../public${publicPath}`];
  if (dataUrl === undefined) throw new Error(`no file public${publicPath}`);
  const bytes = Uint8Array.from(atob(dataUrl.split(",")[1] ?? ""), (c) =>
    c.charCodeAt(0),
  );
  const view = new DataView(bytes.buffer);
  return `${view.getUint32(16)}x${view.getUint32(20)}`;
}

function meta(name: string): string | null | undefined {
  return shell.querySelector(`meta[name="${name}"]`)?.getAttribute("content");
}

describe("manifest", () => {
  it("icons match their sizes", () => {
    for (const icon of manifest.icons) {
      expect(pngSize(icon.src), icon.src).toBe(icon.sizes);
    }
    const touchIcon = shell
      .querySelector('link[rel="apple-touch-icon"]')
      ?.getAttribute("href");
    expect(touchIcon).toBe("/apple-touch-icon.png");
    expect(pngSize(touchIcon ?? "")).toBe("180x180");
  });

  it("colours and description match index.html", () => {
    const dark = shell
      .querySelector('meta[name="theme-color"][media*="dark"]')
      ?.getAttribute("content");
    expect(dark).toBe("#0E1020");
    expect(manifest.theme_color).toBe(dark);
    expect(manifest.background_color).toBe(dark);
    expect(manifest.description).toBe(meta("description"));
  });
});
