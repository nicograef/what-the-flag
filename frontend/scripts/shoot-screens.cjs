// Usage: node scripts/shoot-screens.cjs <out-dir> [ids…]; writes /tmp/wtf-ui/<out-dir>/<id>-<theme>-<w>x<h>.png per theme and phone size.
// Playwright comes through NODE_PATH, which only CommonJS honours.
const fs = require("node:fs");
const path = require("node:path");
const { inspect } = require("node:util");
const { chromium } = require("playwright");

const sizes = [
  { width: 375, height: 667 },
  { width: 390, height: 844 },
];
const themes = ["dark", "light"];

/** Hold off until the options leave their 400 ms arming. */
async function armed(page, name) {
  await page.getByRole("button", { name, exact: true }).waitFor();
  await page.waitForTimeout(700);
}

async function pick(page, name) {
  await armed(page, name);
  await page.getByRole("button", { name, exact: true }).click();
}

async function result(page, wrong) {
  await pick(page, wrong);
  await page.getByRole("button", { name: "Nochmal" }).waitFor({
    timeout: 10_000,
  });
  // Past the 1000 ms result guard and the confetti.
  await page.waitForTimeout(1800);
}

/** Scrolls the result to its end, where the sticky actions no longer cover the did-you-know card. */
async function toEnd(page) {
  await page.evaluate(() => {
    const scroller = document.querySelector("main");
    if (scroller) scroller.scrollTop = scroller.scrollHeight;
  });
  await page.waitForTimeout(100);
}

function nativeShare(outcome) {
  return outcome === "resolve"
    ? () => {
        Object.defineProperty(navigator, "share", { value: async () => {} });
        Object.defineProperty(navigator, "canShare", { value: () => true });
      }
    : () => {
        Object.defineProperty(navigator, "share", {
          value: () =>
            Promise.reject(new DOMException("denied", "NotAllowedError")),
        });
        Object.defineProperty(navigator, "canShare", { value: () => true });
      };
}

/**
 * Opens the record's share sheet after `prepare` ran in the page, past the paint and the rise.
 * @param {() => void} [prepare]
 */
async function shareSheet(page, prepare) {
  await result(page, "Forint");
  if (prepare) await page.evaluate(prepare);
  await page.getByRole("button", { name: "Rekord teilen" }).click();
  await page.waitForTimeout(600);
}

/** Each screen's steps before the shot, keyed on option labels and the result's button names. */
const steps = {
  legend: async () => {},
  "home-first": async () => {},
  "home-returning": async () => {},
  share: async () => {},
  "not-found": async () => {},
  "play-flag": (page) => armed(page, "Frankreich"),
  "play-capital": (page) => armed(page, "Euro"),
  "play-flags": (page) => page.waitForTimeout(900),
  "play-flags-reveal": async (page) => {
    await page.waitForTimeout(900);
    await page.locator("main button").first().click();
    await page.waitForTimeout(300);
  },
  "play-not": (page) => armed(page, "USA"),
  "play-not-error": async (page) => {
    await pick(page, "USA");
    await page.getByRole("alert").waitFor();
    await page.waitForTimeout(300);
  },
  "play-reveal": async (page) => {
    await pick(page, "Frankreich");
    await page.waitForTimeout(300);
  },
  "play-timeout": async (page) => {
    await page
      .getByText("Zeit abgelaufen")
      .first()
      .waitFor({ state: "attached", timeout: 5000 });
    await page.waitForTimeout(200);
  },
  "play-toofast": async (page) => {
    await pick(page, "Deutschland");
    await page.waitForTimeout(300);
  },
  "result-miss": async (page) => {
    await result(page, "Frankreich");
    await toEnd(page);
  },
  "result-phrases": async (page) => {
    await result(page, "Belarus");
    await toEnd(page);
  },
  "result-neighbour": async (page) => {
    await result(page, "Italien");
    await toEnd(page);
  },
  "result-record": (page) => result(page, "Forint"),
  "share-sheet": (page) => shareSheet(page),
  "share-sheet-native": (page) => shareSheet(page, nativeShare("resolve")),
  "share-sheet-painting": (page) =>
    shareSheet(page, () => {
      document.fonts.load = () => new Promise(() => {});
    }),
  "share-sheet-paint-failed": (page) =>
    shareSheet(page, () => {
      HTMLCanvasElement.prototype.toBlob = (done) => {
        done(null);
      };
    }),
  "share-sheet-copied": async (page) => {
    await shareSheet(page, () => {
      Object.defineProperty(navigator.clipboard, "writeText", {
        value: async () => {},
      });
    });
    await page.getByRole("button", { name: "Text kopieren" }).click();
    await page.waitForTimeout(200);
  },
  "share-sheet-failed": async (page) => {
    await shareSheet(page, nativeShare("reject"));
    await page.getByRole("button", { name: "Teilen", exact: true }).click();
    await page.waitForTimeout(200);
  },
  leaderboard: async () => {},
  credits: async () => {},
  privacy: async () => {},
};

/**
 * Shoots one screen in one theme and size into `file`, throwing on a page error.
 * @param {string} base
 * @param {{ id: string, theme: string, size: { width: number, height: number } }} shot
 * @param {string} file
 */
async function shoot(browser, base, shot, file) {
  const { id, theme, size } = shot;
  const page = await browser.newPage({ viewport: size });
  const errors = [];
  page.on("pageerror", (error) => errors.push(error.message));
  try {
    await page.emulateMedia({ colorScheme: theme });
    await page.goto(`${base}scripts/screens.html?screen=${id}`);
    await page.locator("#root > *").first().waitFor({ timeout: 10_000 });
    await steps[id](page);
    await page.evaluate(() => document.fonts.ready);
    await page.waitForTimeout(150);
    if (errors.length > 0) throw new Error(errors.join("; "));
    await page.screenshot({ path: file, fullPage: true });
    if (!fs.existsSync(file)) throw new Error("no PNG written");
  } finally {
    await page.close();
  }
}

async function main() {
  const [outName, ...only] = process.argv.slice(2);
  if (!outName) throw new Error("usage: shoot-screens.cjs <out-dir> [ids…]");
  const unknown = only.filter((id) => !(id in steps));
  if (unknown.length > 0) throw new Error(`unknown ids: ${unknown.join(" ")}`);
  const ids = only.length > 0 ? only : Object.keys(steps);
  const shots = ids.flatMap((id) =>
    themes.flatMap((theme) => sizes.map((size) => ({ id, theme, size }))),
  );
  const outDir = path.join("/tmp/wtf-ui", outName);
  fs.mkdirSync(outDir, { recursive: true });

  const root = path.resolve(__dirname, "..");
  const { createServer } = await import("vite");
  const server = await createServer({
    root,
    configFile: path.join(root, "vite.config.ts"),
    logLevel: "error",
    server: { port: 5199, strictPort: false },
  });
  await server.listen();
  const base = server.resolvedUrls.local[0];
  const failures = [];
  const written = [];
  let browser;
  try {
    browser = await chromium.launch();
    for (const shot of shots) {
      const { id, theme, size } = shot;
      const file = path.join(
        outDir,
        `${id}-${theme}-${size.width}x${size.height}.png`,
      );
      try {
        // oxlint-disable-next-line no-await-in-loop -- one page at a time keeps the shots' timings steady.
        await shoot(browser, base, shot, file);
        written.push(file);
      } catch (error) {
        failures.push(`${path.basename(file)}: ${error.message}`);
      }
    }
  } finally {
    await browser?.close();
    await server.close();
  }
  process.stdout.write(`${written.length} PNGs in ${outDir}\n`);
  if (failures.length > 0) {
    process.stderr.write(`${failures.join("\n")}\n`);
    process.exitCode = 1;
  }
}

// oxlint-disable-next-line unicorn/prefer-top-level-await -- CommonJS has no top-level await.
main().catch((error) => {
  process.stderr.write(`${inspect(error)}\n`);
  process.exitCode = 1;
});
