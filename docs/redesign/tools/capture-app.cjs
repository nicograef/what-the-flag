// Captures the built app in the states of the reference screens, with /api mocked per state.
// Usage: node docs/redesign/tools/capture-app.cjs --out <dir> [--viewports 390x844,320x568]
// Needs a built frontend/dist and Playwright whose version matches the cached Chromium build
// (NODE_PATH may point at a scratch install). On a host without Chromium's system libraries, run
// `playwright install-deps` or point LD_LIBRARY_PATH at them; Chromium also needs fonts through
// fontconfig (FONTCONFIG_FILE on a host without them).
// At 390x844 it writes <dir>/F-<screen>.png; other viewports add -<w>x<h>. Any horizontal scroll,
// of the page or of a scrolling element such as the play main, fails.

const http = require("http");
const fs = require("fs");
const path = require("path");
const { chromium } = require("playwright");

const dist = path.resolve(__dirname, "../../../frontend/dist");
const types = {
  ".html": "text/html",
  ".js": "text/javascript",
  ".css": "text/css",
  ".svg": "image/svg+xml",
  ".png": "image/png",
  ".woff2": "font/woff2",
};

function serve() {
  const server = http.createServer((req, res) => {
    let file = path.join(dist, decodeURIComponent(new URL(req.url, "http://x").pathname));
    // The SPA fallback: every unknown path is the app.
    if (!file.startsWith(dist) || !fs.existsSync(file) || fs.statSync(file).isDirectory()) {
      file = path.join(dist, "index.html");
    }
    res.writeHead(200, { "content-type": types[path.extname(file)] || "application/octet-stream" });
    fs.createReadStream(file).pipe(res);
  });
  return new Promise((resolve) => server.listen(0, () => resolve(server)));
}

// Sample data from the reference screens.
const L = (de, en = de) => ({ de, en });
const text = (de, en = de) => ({ kind: "text", text: L(de, en) });
const flag = (flagKey) => ({ kind: "flag", flagKey });
const flags = {
  BE: "5964f0a157", DE: "b7720d2173", UG: "ab32c6e81c", AO: "d9cc2194a5", ML: "e74133adcf",
  GN: "1c7d6e24f9", SN: "e4fc97502c", CM: "9d5cf6d0dc", PL: "7762d8267e", BT: "ebbaa9874a",
};
const runId = "00000000-0000-4000-8000-000000000001";
const shareId = "00000000-0000-4000-8000-0000000000aa";
const serverNow = "2026-11-28T12:00:00.000Z";
const unknown = { lastName: null, best: null, worldRank: null, worldBest: null };
const nico = { lastName: "Nico", best: 24, worldRank: 38, worldBest: 24 };

const questions = {
  belgium: {
    type: "flag_name",
    prompt: flag(flags.BE),
    options: [text("Deutschland", "Germany"), text("Belgien", "Belgium"), text("Uganda"), text("Angola")],
    correct: 1,
  },
  poland: {
    type: "name_currency",
    prompt: text("Polen", "Poland"),
    options: [text("Złoty"), text("Forint"), text("Krone", "Krone"), text("Lew", "Lev")],
    correct: 0,
  },
  mali: {
    type: "name_flag",
    prompt: text("Mali"),
    options: [flag(flags.ML), flag(flags.SN), flag(flags.GN), flag(flags.CM)],
    correct: 0,
  },
  canada: {
    type: "name_capital",
    prompt: text("Kanada", "Canada"),
    options: [text("Washington"), text("Mexiko-Stadt", "Mexico City"), text("Ottawa"), text("Havanna", "Havana")],
    correct: 2,
  },
  hungary: {
    type: "name_currency",
    prompt: text("Ungarn", "Hungary"),
    options: [text("Forint"), text("Złoty"), text("Krone", "Krone"), text("Lew", "Lev")],
    correct: 0,
  },
  bhutan: {
    type: "name_capital",
    prompt: text("Bhutan"),
    options: [text("Thimphu"), text("Kathmandu"), text("Dhaka"), text("Lhasa")],
    correct: 0,
  },
};

const facts = {
  mali: {
    name: L("Mali"), flag: flags.ML, capital: L("Bamako"), region: L("Afrika", "Africa"),
    languages: [L("Bambara")], currencies: [L("CFA-Franc BCEAO", "West African CFA franc")],
    chosenCountry: L("Guinea"), callingCode: "+223", neighbours: [L("Algerien", "Algeria"), L("Niger"), L("Senegal")],
  },
  hungary: {
    name: L("Ungarn", "Hungary"), flag: "a85bdb3771", capital: L("Budapest"), region: L("Europa", "Europe"),
    languages: [L("Ungarisch", "Hungarian")], currencies: [L("Forint")], chosenCountry: L("Polen", "Poland"), callingCode: "+36", neighbours: [L("Österreich", "Austria"), L("Slowakei", "Slovakia")],
  },
  bhutan: {
    name: L("Bhutan"), flag: flags.BT, capital: L("Thimphu"), region: L("Asien", "Asia"),
    languages: [L("Dzongkha")], currencies: [L("Ngultrum"), L("Indische Rupie", "Indian rupee")],
    chosenCountry: L("Nepal"), callingCode: "+975", neighbours: [L("China"), L("Indien", "India")],
  },
};

// Example did-you-know cards; real facts ship only as judged items.
const didYouKnow = {
  mali: {
    kind: "fact",
    text: L("In Mali steht die Große Moschee von Djenné, das größte Lehmgebäude der Welt.", "Mali is home to the Great Mosque of Djenné, the largest mud-brick building in the world."),
    source: { name: "Wikipedia", url: "https://de.wikipedia.org/wiki/Gro%C3%9Fe_Moschee_von_Djenn%C3%A9" },
  },
  bhutan: {
    kind: "fact",
    text: L("In Bhutans Hauptstadt gibt es keine Ampel. Den Verkehr an der Hauptkreuzung regelt ein Polizist von Hand.", "Bhutan's capital has no traffic lights. A police officer directs the traffic at its main junction by hand."),
    source: { name: "Wikipedia", url: "https://de.wikipedia.org/wiki/Thimphu" },
  },
  // The shipped phrases.hu.
  hungary: {
    kind: "phrases",
    language: L("Ungarisch", "Hungarian"),
    lang: "hu",
    dir: "ltr",
    words: [
      { key: "hello", word: "szia" },
      { key: "thanks", word: "köszönöm" },
      { key: "bye", word: "viszlát" },
      { key: "yes", word: "igen" },
      { key: "no", word: "nem" },
    ],
    source: { name: "Wiktionary", url: "https://en.wiktionary.org/wiki/hello" },
  },
};

function level(position) {
  return Math.min(10, 1 + Math.floor(position / 5));
}

function playing({ name = "Nico", position, question, remainingMs = 14000 }) {
  return {
    id: runId, name, status: "playing", score: position, serverNow,
    question: {
      position, level: level(position), type: question.type, prompt: question.prompt, options: question.options,
      deadline: new Date(Date.parse(serverNow) + remainingMs).toISOString(), limitMs: 15000,
    },
    result: null,
  };
}

function finished({ name = "Nico", score, endReason = "wrong", question, chosen, fact, card, best, globalRank = 1 }) {
  const result = {
    score, level: level(endReason === "completed" ? score - 1 : score), endReason,
    last: question
      ? { position: score, type: question.type, prompt: question.prompt, options: question.options, correctOption: question.correct, chosenOption: chosen }
      : null,
    globalRank, best, shareId,
  };
  if (fact) result.fact = fact;
  if (card) result.didYouKnow = card;
  return { id: runId, name, status: "finished", score, serverNow, question: null, result };
}

function outcome(state, option) {
  const q = state.question;
  const correct = option === correctOf(q);
  return {
    position: q.position, correct, timedOut: false, chosenOption: option,
    correctOption: correctOf(q), finished: !correct, score: q.position + (correct ? 1 : 0),
  };
}

function correctOf(q) {
  return Object.values(questions).find((x) => x.type === q.type && x.prompt === q.prompt).correct;
}

/** Waits until the options are armed, then presses Enter on the option named `name`. */
async function answer(page, name) {
  await page.waitForSelector("button[data-option]:not([aria-disabled])");
  await page.getByRole("button", { name, exact: true }).press("Enter");
}

async function press(page, name) {
  const button = page.getByRole("button", { name });
  await page.waitForFunction((el) => !el.hasAttribute("aria-disabled"), await button.elementHandle());
  await button.click();
}

const screens = {
  "F-HomeFirst": { path: "/", me: unknown },
  "F-Home": { path: "/", me: nico },
  "F-Question": {
    path: `/play/${runId}`, me: { ...nico, best: 22 },
    // A fresh question arrives with its whole limit left; less would read as a reload.
    run: [playing({ position: 21, question: questions.belgium, remainingMs: 15000 })],
    drive: (page) => page.waitForSelector("button[data-option]:not([aria-disabled])"),
  },
  "F-Correct": {
    path: `/play/${runId}`, me: { ...nico, best: 23 },
    run: [playing({ position: 23, question: questions.poland, remainingMs: 10000 })],
    answer: true,
    drive: async (page) => {
      await answer(page, "Złoty");
      await page.getByText("Neuer Rekord!").waitFor();
      await page.waitForTimeout(500);
    },
  },
  "F-Wrong": {
    path: `/play/${runId}`, me: { ...nico, best: 22 },
    run: [playing({ position: 18, question: questions.mali, remainingMs: 7000 })],
    answer: true,
    drive: async (page) => {
      await answer(page, "Flagge 3");
      await page.getByText("Leider falsch").waitFor();
      await page.waitForTimeout(500);
    },
  },
  "F-GameOver": {
    path: `/play/${runId}`, me: nico,
    run: [finished({ score: 21, question: questions.mali, chosen: 2, fact: facts.mali, card: didYouKnow.mali, best: { score: 23, isNew: false, previous: 23 }, globalRank: 412 })],
    drive: (page) => page.waitForTimeout(1300),
  },
  "F-GameOverPhrases": {
    path: `/play/${runId}`, me: nico,
    run: [finished({ score: 18, question: questions.hungary, chosen: 1, fact: facts.hungary, card: didYouKnow.hungary, best: { score: 23, isNew: false, previous: 23 }, globalRank: 412 })],
    drive: (page) => page.waitForTimeout(1300),
  },
  "F-Record": {
    path: `/play/${runId}`, me: nico,
    run: [finished({ score: 27, question: questions.bhutan, chosen: 1, fact: facts.bhutan, card: didYouKnow.bhutan, best: { score: 27, isNew: true, previous: 23 }, globalRank: 96 })],
    drive: (page) => page.waitForTimeout(2000),
  },
  "F-Share": {
    path: `/play/${runId}`, me: nico,
    run: [finished({ score: 27, question: questions.bhutan, chosen: 1, fact: facts.bhutan, card: didYouKnow.bhutan, best: { score: 27, isNew: true, previous: 23 }, globalRank: 96 })],
    drive: async (page) => {
      await press(page, "Rekord teilen");
      await page.getByRole("dialog").waitFor();
      await page.waitForTimeout(2000);
    },
  },
  "F-SharePage": {
    path: `/s/${shareId}`, me: unknown,
    share: { name: "Nico", score: 27 },
    drive: (page) => page.getByText("fordert dich heraus").waitFor(),
  },
  "F-Leaderboard": {
    path: "/leaderboard", me: { ...nico, worldRank: 412, worldBest: 18 },
    leaderboard: {
      top: [
        ["Mara", 64], ["Jonas", 58], ["Lena", 51], ["Tariq", 47], ["Sofia", 45], ["Ben", 41], ["Aiko", 39], ["Emil", 36],
      ].map(([name, score], i) => ({ rank: i + 1, name, score })),
    },
  },
  "F-Resume": {
    path: `/play/${runId}`, me: { ...nico, best: 15 },
    run: [playing({ position: 11, question: questions.canada, remainingMs: 4000 })],
    drive: (page) => page.waitForSelector("button[data-option]:not([aria-disabled])"),
  },
  "F-Offline": {
    path: `/play/${runId}`, me: { ...nico, best: 15 },
    run: [playing({ position: 11, question: questions.canada, remainingMs: 15000 })],
    abortAnswers: true,
    drive: async (page) => {
      await answer(page, "Ottawa");
      await page.getByRole("alert").waitFor();
    },
  },
  "F-Completed": {
    path: `/play/${runId}`, me: nico,
    run: [finished({ score: 197, endReason: "completed", best: { score: 197, isNew: true, previous: 64 }, globalRank: 1 })],
    drive: (page) => page.waitForTimeout(2000),
  },
};

function json(route, body, status = 200) {
  return route.fulfill({ status, contentType: "application/json", body: JSON.stringify(body) });
}

/** Mocks /api for one screen. A run state is served once; later reads hang, so a reveal stays on screen. */
async function mock(page, screen) {
  let runReads = 0;
  await page.route("**/api/**", (route) => {
    const req = route.request();
    const url = new URL(req.url());
    const key = `${req.method()} ${url.pathname}`;
    if (key === "GET /api/me") return json(route, screen.me);
    if (key === "GET /api/leaderboard") return json(route, screen.leaderboard ?? { top: [] });
    if (key === `GET /api/shares/${shareId}` && screen.share) return json(route, screen.share);
    if (key === `GET /api/runs/${runId}`) {
      const state = screen.run?.[runReads++];
      return state ? json(route, state) : undefined;
    }
    if (key === `POST /api/runs/${runId}/answers`) {
      if (screen.abortAnswers) return route.abort("internetdisconnected");
      const body = JSON.parse(req.postData() ?? "{}");
      return json(route, outcome(screen.run[0], body.option));
    }
    return json(route, { error: { code: "not_found", message: key } }, 404);
  });
}

(async () => {
  const outIndex = process.argv.indexOf("--out");
  if (outIndex < 0) throw new Error("usage: capture-app.cjs --out <dir> [--viewports 390x844,…]");
  const out = path.resolve(process.argv[outIndex + 1]);
  const vpIndex = process.argv.indexOf("--viewports");
  const viewports = (vpIndex > 0 ? process.argv[vpIndex + 1] : "390x844")
    .split(",")
    .map((v) => v.split("x").map(Number));
  fs.mkdirSync(out, { recursive: true });

  const server = await serve();
  const base = `http://localhost:${server.address().port}`;
  const browser = await chromium.launch();
  const overflow = [];

  for (const [width, height] of viewports) {
    for (const [id, screen] of Object.entries(screens)) {
      const context = await browser.newContext({
        viewport: { width, height },
        deviceScaleFactor: 2,
        isMobile: true,
        hasTouch: true,
        locale: "de-DE",
      });
      await context.addInitScript(() => localStorage.setItem("wtf.locale", "de"));
      const page = await context.newPage();
      await mock(page, screen);
      await page.goto(base + screen.path);
      await page.waitForSelector("main > *");
      await page.evaluate(() => document.fonts.ready);
      if (screen.drive) await screen.drive(page);
      await page.waitForTimeout(300);
      const scrolls = await page.evaluate(() => {
        if (document.documentElement.scrollWidth > window.innerWidth) return true;
        // A scrolling element hides its overflow from the page's width, so each is checked on its own.
        return [...document.querySelectorAll("*")].some((el) => {
          const { overflowX } = getComputedStyle(el);
          return (overflowX === "auto" || overflowX === "scroll") && el.scrollWidth > el.clientWidth;
        });
      });
      if (scrolls) overflow.push(`${id} at ${width}x${height}`);
      const name = width === 390 && height === 844 ? id : `${id}-${width}x${height}`;
      await page.screenshot({ path: path.join(out, `${name}.png`) });
      await context.close();
      console.log("captured", name);
    }
  }

  await browser.close();
  server.close();
  if (overflow.length > 0) {
    throw new Error(`horizontal scroll: ${overflow.join(", ")}`);
  }
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
