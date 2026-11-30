/// <reference types="vitest/config" />
import { createHash } from "node:crypto";
import { fileURLToPath } from "node:url";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig, type Plugin } from "vite";

/** Bakes the build's /assets/ paths, Noto faces aside, into the service worker as its precache, and their and the shell's content hash as its cache name. */
function serviceWorker(): Plugin {
  return {
    name: "service-worker",
    apply: "build",
    // Vite's HTML plugin emits index.html in its own generateBundle, so the shell is in the bundle only from here.
    enforce: "post",
    generateBundle(_options, bundle) {
      const precache = Object.keys(bundle)
        // Noto faces load on demand: Caddy serves /assets/ immutable, so the browser cache keeps them.
        .filter((file) => file.startsWith("assets/") && !file.includes("noto-"))
        .toSorted()
        .map((file) => `/${file}`);
      const shell = bundle["index.html"];
      if (shell?.type !== "asset") throw new Error("index.html asset missing");
      const hash = createHash("sha256").update(shell.source);
      for (const path of precache) {
        const out = bundle[path.slice(1)];
        hash.update(out.type === "chunk" ? out.code : out.source);
      }
      const worker = bundle["sw.js"];
      if (worker?.type !== "chunk") throw new Error("sw.js chunk missing");
      worker.code = worker.code
        .replaceAll(
          "__BUILD_ID__",
          JSON.stringify(hash.digest("hex").slice(0, 16)),
        )
        .replaceAll("__PRECACHE__", JSON.stringify(precache));
    },
  };
}

/** Drops the woff sources Fontsource lists after each woff2, which every supported browser reads, so the build emits no .woff. */
const woff2Only = {
  postcssPlugin: "woff2-only",
  Declaration: {
    src(decl: { value: string }) {
      decl.value = decl.value
        .split(/,(?=\s*url\()/u)
        .filter((source) => !/format\(["']woff["']\)/u.test(source))
        .join(",");
    },
  },
};

// A .ts test runs in Node unless it is listed here as needing the DOM.
const domTsTests = [
  "src/features/install/manifest.test.ts",
  "src/features/play/share-text.test.ts",
  "src/lib/i18n/locale.test.ts",
];

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), tailwindcss(), serviceWorker()],
  build: {
    rolldownOptions: {
      input: {
        index: fileURLToPath(new URL("./index.html", import.meta.url)),
        sw: fileURLToPath(new URL("./src/sw/worker.ts", import.meta.url)),
      },
      output: {
        entryFileNames: (chunk) =>
          chunk.name === "sw" ? "sw.js" : "assets/[name]-[hash].js",
      },
    },
  },
  css: { postcss: { plugins: [woff2Only] } },
  resolve: {
    alias: {
      "@": fileURLToPath(new URL("./src", import.meta.url)),
    },
  },
  server: {
    proxy: {
      // The string shorthand turns changeOrigin on; the backend's Origin check needs the browser's Host.
      "/api": { target: "http://localhost:8080", changeOrigin: false },
    },
  },
  test: {
    projects: [
      {
        extends: true,
        test: {
          name: "dom",
          environment: "jsdom",
          setupFiles: "./src/test/setup.ts",
          include: ["src/**/*.test.tsx", ...domTsTests],
        },
      },
      {
        extends: true,
        test: {
          name: "node",
          environment: "node",
          include: ["src/**/*.test.ts"],
          exclude: domTsTests,
        },
      },
    ],
  },
});
