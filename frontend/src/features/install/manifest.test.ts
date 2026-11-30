/// <reference types="node" />
import { describe, expect, it } from "vitest";
import { z } from "zod/mini";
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

const manifestSchema = z.object({
  description: z.string(),
  theme_color: z.string(),
  background_color: z.string(),
  icons: z.array(z.object({ src: z.string(), sizes: z.string() })),
});

const manifest = manifestSchema.parse(JSON.parse(manifestJson));
const shell = new DOMParser().parseFromString(indexHtml, "text/html");

/** The width x height a PNG's IHDR chunk states, read from bytes 16 to 23. */
function pngSize(publicPath: string): string {
  const dataUrl = pngs[`../../../public${publicPath}`];
  if (dataUrl === undefined) throw new Error(`no file public${publicPath}`);
  const bytes = Buffer.from(dataUrl.split(",")[1] ?? "", "base64");
  return `${bytes.readUInt32BE(16)}x${bytes.readUInt32BE(20)}`;
}

function meta(name: string): string | null | undefined {
  return shell.querySelector(`meta[name="${name}"]`)?.getAttribute("content");
}

describe("manifest", () => {
  it("icons match their sizes", () => {
    expect(manifest.icons.map((icon) => [icon.src, pngSize(icon.src)])).toEqual(
      manifest.icons.map((icon) => [icon.src, icon.sizes]),
    );
    const touchIcon = shell
      .querySelector('link[rel="apple-touch-icon"]')
      ?.getAttribute("href");
    expect(touchIcon).toBe("/apple-touch-icon.png");
    expect(pngSize("/apple-touch-icon.png")).toBe("180x180");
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
