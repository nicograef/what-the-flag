/// <reference types="vitest/config" />
import { createHash } from "node:crypto";
import { fileURLToPath } from "node:url";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig, type Plugin } from "vite";

/** Bakes the build's /assets/ paths and their content hash into the service worker as its precache and cache name. */
function serviceWorker(): Plugin {
  return {
    name: "service-worker",
    apply: "build",
    generateBundle(_options, bundle) {
      const precache = Object.keys(bundle)
        .filter((file) => file.startsWith("assets/"))
        .sort()
        .map((file) => `/${file}`);
      const hash = createHash("sha256");
      for (const path of precache) {
        const out = bundle[path.slice(1)]!;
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
    environment: "jsdom",
    setupFiles: "./src/test/setup.ts",
  },
});
