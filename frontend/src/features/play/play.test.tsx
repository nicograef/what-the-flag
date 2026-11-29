import {
  act,
  fireEvent,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import {
  afterEach,
  beforeEach,
  describe,
  expect,
  it,
  vi,
  type Mock,
} from "vitest";
import {
  fakeRun,
  sampleQuestions,
  unknownPlayer,
} from "@/features/play/fake-run";
import { FakeApi } from "@/test/fake-api";
import { answer, press } from "@/test/answer";
import { renderRoute } from "@/test/render";

// Fake timers make every wait exact: arming, reveals, guards and the clock move only as the test,
// waitFor, findBy and user-event advance them.
beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
});

const slow = { timeout: 2000 };

function answers(api: FakeApi): unknown[] {
  return api.calls
    .filter((c) => c.route.endsWith("/answers"))
    .map((c) => c.body);
}

/** Pins `performance.now()`; the returned setter moves it. */
function clock(start = 0): (ms: number) => void {
  let now = start;
  vi.spyOn(performance, "now").mockImplementation(() => now);
  return (ms) => {
    now = ms;
  };
}

async function startPlaying(
  options?: Parameters<typeof fakeRun>[2],
): Promise<
  { api: FakeApi; ids: ReturnType<typeof fakeRun> } & ReturnType<
    typeof renderRoute
  >
> {
  const api = new FakeApi();
  const ids = fakeRun(api, sampleQuestions, options);
  const rendered = renderRoute(`/play/${ids.runId}`, { api });
  await screen.findByRole("heading", {
    name: "Welches Land hat diese Flagge?",
  });
  return { api, ids, ...rendered };
}

it("says the next question is coming only when it loads slowly", async () => {
  const { api, ids, user } = await startPlaying();
  api.delayOnce(`GET /api/runs/${ids.runId}`, 2000);

  await answer(user, "Deutschland");
  expect(await screen.findByText("Richtig!")).toBeInTheDocument();
  // The reveal lasts 650 ms; the hint waits 500 ms more of loading.
  await advance(1050);
  expect(screen.queryByText("Nächste Frage kommt …")).not.toBeInTheDocument();
  await advance(200);
  expect(screen.getByText("Nächste Frage kommt …")).toBeInTheDocument();
});

it("reveals a correct answer, then shows the next question", async () => {
  const { api, user } = await startPlaying();
  expect(screen.queryByText(/Willkommen zurück/)).not.toBeInTheDocument();

  await answer(user, "Deutschland");

  expect(await screen.findByText("Richtig!")).toBeInTheDocument();
  expect(
    screen.getByRole("button", { name: /^Deutschland\s*, richtige Antwort$/ }),
  ).toHaveAttribute("aria-disabled", "true");
  expect(
    await screen.findByRole(
      "heading",
      { name: "Was ist die Hauptstadt dieses Landes?" },
      slow,
    ),
  ).toHaveFocus();
  expect(screen.getByText("1 richtig")).toBeInTheDocument();
  // The timer and the card share a position; equal sibling keys left old timers mounted.
  expect(screen.getAllByRole("progressbar")).toHaveLength(1);
  expect(answers(api)).toEqual([{ position: 0, option: 1 }]);
});

it("keeps the question under a failed refetch and retries it", async () => {
  const { api, ids, user } = await startPlaying();
  api.fail(`GET /api/runs/${ids.runId}`, 503, "database_unavailable");

  await answer(user, "Deutschland");

  expect(await screen.findByRole("alert", {}, slow)).toHaveTextContent(
    "Die Datenbank ist gerade nicht erreichbar.",
  );
  expect(
    screen.getByRole("heading", { name: "Welches Land hat diese Flagge?" }),
  ).toBeInTheDocument();
  // The query's own retries end before the banner's retry takes a tap.
  await advance(4000);
  const reads = api.calls.length;
  api.delayOnce(`GET /api/runs/${ids.runId}`, 1000);

  await answer(user, "Erneut versuchen");
  // Taps while the refetch runs start no second one.
  fireEvent.click(screen.getByRole("button", { name: "Erneut versuchen" }));
  await advance(500);

  expect(
    screen.getByRole("button", { name: "Erneut versuchen" }),
  ).toHaveAttribute("aria-disabled", "true");
  expect(api.calls.slice(reads).map((c) => c.route)).toEqual([
    `GET /api/runs/${ids.runId}`,
  ]);
});

/** Lets the promises a click set off settle without moving the fake clock. */
async function settle(): Promise<void> {
  await act(() => vi.advanceTimersByTimeAsync(0));
}

it("shows the stored outcome after a lost response", async () => {
  const { api, ids, user } = await startPlaying();
  // The server takes the answer, but its response never arrives; the retry gets the stored outcome.
  api.reject(`POST /api/runs/${ids.runId}/answers`, { delivered: true });

  await answer(user, "Deutschland");
  const retry = await screen.findByRole("button", { name: "Jetzt senden" });
  expect(answers(api)).toHaveLength(1);
  await user.click(retry);
  await settle();
  expect(answers(api)).toHaveLength(2);

  expect(await screen.findByText("Richtig!")).toBeInTheDocument();
  expect(
    await screen.findByRole(
      "heading",
      { name: "Was ist die Hauptstadt dieses Landes?" },
      slow,
    ),
  ).toBeInTheDocument();
  expect(screen.queryByRole("alert")).not.toBeInTheDocument();
});

it("refetches without an alert after a 409 for a position the server never served", async () => {
  const { api, ids, user } = await startPlaying();
  api.failOnce(
    `POST /api/runs/${ids.runId}/answers`,
    409,
    "not_current_question",
  );
  const reads = (): number =>
    api.calls.filter((c) => c.route === `GET /api/runs/${ids.runId}`).length;

  await answer(user, "Deutschland");
  await waitFor(() => {
    expect(reads()).toBe(2);
  });
  expect(screen.queryByRole("alert")).not.toBeInTheDocument();

  await answer(user, "Deutschland");
  expect(await screen.findByText("Richtig!")).toBeInTheDocument();
});

it("answers again with the same option after a failed answer", async () => {
  const { api, ids, user } = await startPlaying();
  api.failOnce(
    `POST /api/runs/${ids.runId}/answers`,
    503,
    "database_unavailable",
  );

  await answer(user, "Deutschland");
  expect(await screen.findByRole("alert")).toHaveTextContent(
    "Die Datenbank ist gerade nicht erreichbar.",
  );
  await answer(user, "Deutschland");

  expect(await screen.findByText("Richtig!")).toBeInTheDocument();
  expect(answers(api)).toEqual([
    { position: 0, option: 1 },
    { position: 0, option: 1 },
  ]);
});

it("keeps the pick and retries after a network error", async () => {
  const { api, ids, user } = await startPlaying();
  api
    .reject(`POST /api/runs/${ids.runId}/answers`)
    .reject(`POST /api/runs/${ids.runId}/answers`);

  await answer(user, "Deutschland");

  expect(await screen.findByRole("alert")).toHaveTextContent(
    "Keine Verbindung. Wir senden deine Antwort gleich.",
  );
  expect(
    screen.getByRole("button", { name: /^Deutschland\s*, wird gesendet$/ }),
  ).toHaveAttribute("aria-disabled", "true");
  expect(screen.getByRole("button", { name: "Frankreich" })).toHaveAttribute(
    "aria-disabled",
    "true",
  );
  expect(screen.queryByText("Leider falsch")).not.toBeInTheDocument();

  // Each press sends at once, before any back-off wait ends.
  expect(answers(api)).toHaveLength(1);
  await user.click(screen.getByRole("button", { name: "Jetzt senden" }));
  await settle();
  expect(answers(api)).toHaveLength(2);
  expect(screen.getByRole("alert")).toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Jetzt senden" }));
  await settle();
  expect(answers(api)).toHaveLength(3);

  expect(await screen.findByText("Richtig!")).toBeInTheDocument();
  expect(screen.queryByRole("alert")).not.toBeInTheDocument();
});

/** A fake run over `questions`, opened on its first question. */
async function playOn(
  questions: Parameters<typeof fakeRun>[1],
  options?: Parameters<typeof fakeRun>[2],
): Promise<ReturnType<typeof renderRoute>> {
  const api = new FakeApi();
  const ids = fakeRun(api, questions, options);
  const rendered = renderRoute(`/play/${ids.runId}`, { api });
  await screen.findByRole("heading", { level: 1 });
  return rendered;
}

/** The learning card, found by its accessible name. */
async function learningCard(): Promise<HTMLElement> {
  return screen.findByRole("region", { name: "Die verpasste Frage" }, slow);
}

function buttonLabels(): (string | null)[] {
  return screen.getAllByRole("button").map((b) => b.textContent);
}

describe("result layout", () => {
  it("shows the record layout for a new best", async () => {
    const { user } = await startPlaying({
      globalRank: 7,
      best: { score: 2, isNew: true, previous: 1 },
    });

    await answer(user, "Deutschland");
    await answer(user, "Tokio");
    await answer(user, "Flagge 1");

    expect(
      await screen.findByRole(
        "heading",
        { name: "Neuer Rekord 2 richtig in Folge" },
        slow,
      ),
    ).toHaveFocus();
    expect(screen.getByText("Vorher").parentElement).toHaveTextContent(
      "Vorher1",
    );
    expect(screen.getByRole("link", { name: "7" })).toHaveAttribute(
      "href",
      "/leaderboard",
    );
    expect(buttonLabels()).toEqual(["Rekord teilen", "Nochmal"]);

    await press(user, "Rekord teilen");
    const scope = screen.getByText("Neuer Rekord").closest("[style]");
    expect(scope).not.toBeNull();
    expect(scope).not.toContainElement(
      screen.getByRole("dialog", { name: "Fordere jemanden heraus" }),
    );
  });

  it("shows the rank cell alone on a first record", async () => {
    const { user } = await startPlaying({
      globalRank: 9,
      best: { score: 1, isNew: true, previous: null },
    });

    await answer(user, "Deutschland");
    await answer(user, "Kyoto");

    await screen.findByRole(
      "heading",
      { name: "Neuer Rekord 1 richtig in Folge" },
      slow,
    );
    expect(screen.getAllByRole("term").map((dt) => dt.textContent)).toEqual([
      "Platz",
    ]);
    expect(screen.getByRole("link", { name: "9" })).toHaveAttribute(
      "href",
      "/leaderboard",
    );
  });

  it("shows the plain layout otherwise", async () => {
    const { user } = await startPlaying({
      globalRank: 12,
      best: { score: 5, isNew: false, previous: 5 },
    });

    await answer(user, "Deutschland");
    await answer(user, "Kyoto");

    expect(
      await screen.findByRole("heading", { name: "1 richtig in Folge" }, slow),
    ).toHaveFocus();
    expect(screen.queryByText("Neuer Rekord")).not.toBeInTheDocument();
    expect(screen.getByText("Rekord").parentElement).toHaveTextContent(
      "Rekord5",
    );
    expect(screen.getByRole("link", { name: "12" })).toHaveAttribute(
      "href",
      "/leaderboard",
    );
    expect(buttonLabels()).toEqual(["Nochmal", "Wer schafft mehr als 1?"]);
  });

  it("drops the share action at a score of 0", async () => {
    const { user } = await startPlaying();

    await answer(user, "Frankreich");

    await screen.findByRole("heading", { name: "0 richtig in Folge" }, slow);
    expect(buttonLabels()).toEqual(["Nochmal"]);
  });
});

const germanyFirst = sampleQuestions[0];
const yen = { name: { de: "Japan", en: "Japan" }, flag: "0000000006" };

/** A miss of `type` over the first sample question, its options replaced where the kind needs it. */
function variant(
  type: Parameters<typeof fakeRun>[1][number]["type"],
): Parameters<typeof fakeRun>[1][number] {
  switch (type) {
    case "flag_currency":
      return {
        ...germanyFirst,
        type,
        options: [
          { kind: "text", text: { de: "Euro", en: "Euro" } },
          { kind: "text", text: { de: "Yen", en: "Yen" } },
          { kind: "text", text: { de: "Dollar", en: "Dollar" } },
          { kind: "text", text: { de: "Pfund", en: "Pound" } },
        ],
        correctOption: 0,
        countries: [null, yen, null, null],
      };
    case "name_flag":
      return {
        ...sampleQuestions[2],
        type,
        prompt: { kind: "text", text: { de: "Frankreich", en: "France" } },
      };
    case "name_neighbour":
      return {
        ...germanyFirst,
        type,
        prompt: { kind: "text", text: { de: "Deutschland", en: "Germany" } },
        options: [
          { kind: "text", text: { de: "Spanien", en: "Spain" } },
          { kind: "text", text: { de: "Polen", en: "Poland" } },
          { kind: "text", text: { de: "Italien", en: "Italy" } },
          { kind: "text", text: { de: "Portugal", en: "Portugal" } },
        ],
        correctOption: 1,
        countries: [
          { name: { de: "Spanien", en: "Spain" }, flag: "0000000007" },
          { name: { de: "Polen", en: "Poland" }, flag: "0000000008" },
          { name: { de: "Italien", en: "Italy" }, flag: "0000000003" },
          { name: { de: "Portugal", en: "Portugal" }, flag: "0000000009" },
        ],
      };
    case "regional_language_name":
      return {
        ...germanyFirst,
        type,
        prompt: { kind: "text", text: { de: "Deutsch", en: "German" } },
        fact: {
          ...germanyFirst.fact,
          spokenIn: [
            { de: "Deutschland", en: "Germany" },
            { de: "Österreich", en: "Austria" },
          ],
        },
      };
    default:
      return {
        ...germanyFirst,
        type,
        prompt: { kind: "text", text: { de: "Berlin", en: "Berlin" } },
      };
  }
}

describe("learning card target line", () => {
  it.each([
    [
      "flag_currency",
      "Yen",
      "EuroYenJapanDeutschlandBerlinEuropaDeutschEuro+49Österreich, Polen",
    ],
    [
      "flag_name",
      "Frankreich",
      "DeutschlandFrankreichBerlinEuropaDeutschEuro+49Österreich, Polen",
    ],
  ] as const)("of %s", async (type, pick, text) => {
    const { user } = await playOn([variant(type)]);

    await answer(user, pick);

    expect((await learningCard()).textContent).toBe(text);
  });
});

describe("learning card emphasis", () => {
  it.each([
    ["flag_currency", "Yen", ["Euro"]],
    ["capital_name", "Frankreich", ["Berlin"]],
    ["name_flag", "Flagge 1", []],
    ["regional_language_name", "Frankreich", ["Deutschland, Österreich"]],
  ] as const)("of %s", async (type, pick, strong) => {
    const { user } = await playOn([variant(type)]);

    await answer(user, pick);

    const card = await learningCard();
    expect(
      [...card.querySelectorAll("strong")].map((s) => s.textContent),
    ).toEqual(strong);
  });
});

it("learning card pick flag: shows the pick's flag from chosenFlag", async () => {
  const { user } = await startPlaying();

  await answer(user, "Frankreich");

  const card = await learningCard();
  expect(
    [...card.querySelectorAll("img")].map((img) => img.getAttribute("src")),
  ).toEqual(["/flags/0000000001.svg", "/flags/0000000004.svg"]);
  expect(within(card).getByRole("img", { name: "Deine Wahl" })).toBeVisible();
});

it("learning card neighbour flags: shows the correct option's and the pick's flag", async () => {
  const { user } = await playOn([variant("name_neighbour")]);

  await answer(user, "Italien");

  const card = await learningCard();
  expect(
    [...card.querySelectorAll("img")].map((img) => img.getAttribute("src")),
  ).toEqual([
    "/flags/0000000008.svg",
    "/flags/0000000003.svg",
    "/flags/0000000001.svg",
  ]);
  expect(card.textContent).toMatch(/^PolenItalienDeutschland/);
});

describe("learning card after a timeout", () => {
  it("shows the correct row only", async () => {
    const setNow = clock();
    await startPlaying();

    setNow(15_000);

    const card = await learningCard();
    expect(within(card).getByRole("img", { name: "Richtig" })).toBeVisible();
    expect(
      within(card).queryByRole("img", { name: "Deine Wahl" }),
    ).not.toBeInTheDocument();
  });

  it("shows the correct row only after a too-fast pick", async () => {
    const { user } = await startPlaying({ tooFast: true });

    await answer(user, "Deutschland");

    const card = await learningCard();
    expect(within(card).getByRole("img", { name: "Richtig" })).toBeVisible();
    expect(
      within(card).queryByRole("img", { name: "Deine Wahl" }),
    ).not.toBeInTheDocument();
  });
});

it("did-you-know fact: shows the sentence and its source link", async () => {
  const { user } = await playOn([
    {
      ...germanyFirst,
      didYouKnow: {
        kind: "fact",
        text: {
          de: "Deutschland – höchster Punkt: Zugspitze, 2.962 m.",
          en: "Germany – highest point: Zugspitze, 2,962 m.",
        },
        source: {
          name: "Wikidata",
          url: "https://www.wikidata.org/wiki/Q3375",
        },
      },
    },
  ]);

  await answer(user, "Frankreich");

  const learning = await learningCard();
  const card = screen.getByRole("complementary", { name: "Wusstest du?" });
  expect(
    learning.compareDocumentPosition(card) & Node.DOCUMENT_POSITION_FOLLOWING,
  ).toBeTruthy();
  expect(card).toHaveTextContent(
    "Deutschland – höchster Punkt: Zugspitze, 2.962 m.",
  );
  expect(
    within(card).getByRole("link", { name: "Quelle: Wikidata" }),
  ).toHaveAttribute("href", "https://www.wikidata.org/wiki/Q3375");
});

it.each([
  { lang: "ru", latin: "ru-Latn" },
  { lang: "zh-Hant", latin: "zh-Latn" },
])(
  "did-you-know phrases: one row per word with lang, dir and meaning ($lang)",
  async ({ lang, latin }) => {
    const { user } = await playOn([
      {
        ...germanyFirst,
        didYouKnow: {
          kind: "phrases",
          language: { de: "Russisch", en: "Russian" },
          lang,
          dir: "ltr",
          words: [
            { key: "hello", word: "Привет", transliteration: "Privet" },
            { key: "thanks", word: "Спасибо", transliteration: "Spasibo" },
            { key: "yes", word: "Да", transliteration: "Da" },
            { key: "no", word: "Нет", transliteration: "Net" },
          ],
          source: {
            name: "Wiktionary",
            url: "https://en.wiktionary.org/wiki/hello",
          },
        },
      },
    ]);

    await answer(user, "Frankreich");

    const card = await screen.findByRole(
      "complementary",
      { name: "Wörter auf Russisch" },
      slow,
    );
    const words = within(card).getAllByRole("definition");
    expect(words.map((dd) => dd.textContent)).toEqual([
      "ПриветPrivet",
      "СпасибоSpasibo",
      "ДаDa",
      "НетNet",
    ]);
    for (const dd of words) {
      expect(dd).toHaveAttribute("lang", lang);
      expect(dd).toHaveAttribute("dir", "ltr");
      expect(dd.lastElementChild).toHaveAttribute("aria-hidden", "true");
      expect(dd.lastElementChild).toHaveAttribute("lang", latin);
    }
    expect(
      within(card)
        .getAllByRole("term")
        .map((dt) => dt.textContent),
    ).toEqual(["Hallo", "Danke", "Ja", "Nein"]);
    expect(
      within(card).getByRole("link", { name: "Quelle: Wiktionary" }),
    ).toHaveAttribute("href", "https://en.wiktionary.org/wiki/hello");
  },
);

describe("ask and prompt kind", () => {
  // A word prompt reads "Dollar"; a flag prompt has no kind glyph, so its only image is the flag.
  it.each([
    ["flag_name", "Land?", null],
    ["name_flag", "Flagge?", "Land"],
    ["name_region", "Kontinent?", "Land"],
    ["name_capital", "Hauptstadt?", "Land"],
    ["capital_name", "Land?", "Hauptstadt"],
    ["flag_region", "Kontinent?", null],
    ["name_currency", "Währung?", "Land"],
    ["flag_capital", "Hauptstadt?", null],
    ["capital_flag", "Flagge?", "Hauptstadt"],
    ["name_language", "Amtssprache?", "Land"],
    ["capital_region", "Kontinent?", "Hauptstadt"],
    ["name_calling_code", "Vorwahl?", "Land"],
    ["calling_code_name", "Land?", "Landesvorwahl"],
    ["flag_currency", "Währung?", null],
    ["flag_language", "Amtssprache?", null],
    ["capital_currency", "Währung?", "Hauptstadt"],
    ["capital_language", "Amtssprache?", "Hauptstadt"],
    ["regional_language_name", "Land?", "Sprache"],
    ["region_not_name", "NICHTin Dollar?", "Kontinent"],
    ["name_neighbour", "Nachbar?", "Land"],
    ["name_not_neighbour", "KEINNachbar?", "Land"],
    ["capital_neighbour", "Nachbar?", "Hauptstadt"],
    ["capital_not_neighbour", "KEINNachbar?", "Hauptstadt"],
    ["calling_code_capital", "Hauptstadt?", "Landesvorwahl"],
    ["calling_code_neighbour", "Nachbar?", "Landesvorwahl"],
    ["calling_code_not_neighbour", "KEINNachbar?", "Landesvorwahl"],
    ["currency_name", "Land?", "Währung"],
    ["currency_not_name", "KEINDollar-Land?", "Währung"],
    ["name_not_language", "KEINEAmtssprache?", "Land"],
  ] as const)("of %s", async (type, ask, promptKind) => {
    const api = new FakeApi();
    const ids = fakeRun(api, [
      {
        ...sampleQuestions[0],
        type,
        prompt:
          promptKind === null
            ? sampleQuestions[0].prompt
            : { kind: "text", text: { de: "Dollar", en: "Dollar" } },
      },
    ]);
    renderRoute(`/play/${ids.runId}`, { api });

    expect((await screen.findByRole("heading", { level: 1 })).textContent).toBe(
      ask,
    );
    expect(screen.getAllByRole("img")).toEqual([
      screen.getByRole("img", { name: promptKind ?? "Flagge" }),
    ]);
  });
});

describe("NOT ask", () => {
  it.each([
    ["currency_not_name", "Dollar", "KEIN", "Dollar-Land?"],
    ["region_not_name", "Afrika", "NICHT", "in Afrika?"],
  ] as const)(
    "%s with prompt %s shows %s and %s",
    async (type, prompt, pill, rest) => {
      const api = new FakeApi();
      const ids = fakeRun(api, [
        {
          ...sampleQuestions[0],
          type,
          prompt: { kind: "text", text: { de: prompt, en: prompt } },
        },
        sampleQuestions[1],
      ]);
      const { user } = renderRoute(`/play/${ids.runId}`, { api });
      const ask = await screen.findByRole("heading", { level: 1 });

      expect(within(ask).getByText(pill)).toBeInTheDocument();
      expect(ask).toHaveTextContent(`${pill}${rest}`);

      await answer(user, "Deutschland");
      await screen.findByRole(
        "heading",
        { name: "Was ist die Hauptstadt dieses Landes?" },
        slow,
      );
      expect(screen.queryByText(pill)).not.toBeInTheDocument();
    },
  );
});

it("sends no timeout while a lost answer retries past the clock", async () => {
  const setNow = clock();
  const { api, ids, user } = await startPlaying();
  api
    .reject(`POST /api/runs/${ids.runId}/answers`)
    .reject(`POST /api/runs/${ids.runId}/answers`);

  await answer(user, "Deutschland");
  await screen.findByRole("alert");
  setNow(15_000);
  await advance(200);

  expect(answers(api)).not.toContainEqual({ position: 0, option: null });
});

it("answers nothing when the time runs out", async () => {
  const setNow = clock();
  const { api } = await startPlaying();

  setNow(15_000);

  await waitFor(() => {
    expect(answers(api)).toEqual([{ position: 0, option: null }]);
  });
  expect(
    await screen.findByRole("heading", { name: "0 richtig in Folge" }, slow),
  ).toBeInTheDocument();
});

it("shows the resume banner on a reload mid-question", async () => {
  const setNow = clock(1_000);
  await startPlaying({ remainingMs: 5_000 });

  expect(
    screen.getByText("Willkommen zurück. Die Uhr lief weiter.").parentElement,
  ).toHaveAttribute("role", "status");
  expect(
    screen.getByRole("progressbar", { name: "Verbleibende Zeit" }),
  ).toHaveAttribute("aria-valuetext", "5 Sekunden");

  setNow(3_000);

  await waitFor(() => {
    expect(
      screen.getByRole("progressbar", { name: "Verbleibende Zeit" }),
    ).toHaveAttribute("aria-valuetext", "3 Sekunden");
  });
});

it("plays again under the same name on a fresh run", async () => {
  const { api, user } = await startPlaying({ name: "Bea" });
  await answer(user, "Frankreich");

  await press(user, "Nochmal");

  expect(
    await screen.findByRole("heading", {
      name: "Welches Land hat diese Flagge?",
    }),
  ).toBeInTheDocument();
  const starts = api.calls.filter((c) => c.route === "POST /api/runs");
  expect(starts.map((c) => c.body)).toEqual([{ name: "Bea" }]);
  expect(api.calls.at(-1)?.route).toBe(
    "GET /api/runs/00000000-0000-4000-8000-000000000002",
  );
});

/** Plays one correct answer and one miss, then opens the share sheet from the result. */
async function shareAfterOne(
  user: ReturnType<typeof renderRoute>["user"],
): Promise<void> {
  await answer(user, "Deutschland");
  await answer(user, "Kyoto");
  await press(user, "Wer schafft mehr als 1?");
}

const sharedText = (shareId: string): string =>
  `Ada schafft 1 in Folge bei What The Flag. Und du?\n${window.location.origin}/s/${shareId}`;

/** Installs a system share sheet that settles with `outcome`, for the length of `body`. */
async function withShare(
  outcome: () => Promise<void>,
  body: (share: Mock<(data: ShareData) => Promise<void>>) => Promise<void>,
): Promise<void> {
  const share = vi.fn<(data: ShareData) => Promise<void>>(outcome);
  Object.defineProperty(navigator, "share", {
    value: share,
    configurable: true,
  });
  try {
    await body(share);
  } finally {
    Reflect.deleteProperty(navigator, "share");
  }
}

it("shares the run through the system share sheet", async () => {
  await withShare(
    () => Promise.resolve(),
    async (share) => {
      const { ids, user } = await startPlaying();
      await shareAfterOne(user);

      await user.click(screen.getByRole("button", { name: "Teilen" }));

      expect(share).toHaveBeenCalledWith({ text: sharedText(ids.shareId) });
    },
  );
});

it("copies text and link without a system share sheet", async () => {
  const { ids, user } = await startPlaying();
  const write = vi.spyOn(navigator.clipboard, "writeText");
  await shareAfterOne(user);

  screen.getByRole("dialog", { name: "Fordere jemanden heraus" });
  expect(
    screen.queryByRole("button", { name: "Teilen" }),
  ).not.toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Text kopieren" }));

  expect(write).toHaveBeenCalledWith(sharedText(ids.shareId));
  expect(await screen.findByText("Kopiert!")).toBeInTheDocument();
});

it("share feedback: a failed share shows the error", async () => {
  await withShare(
    () => Promise.reject(new DOMException("denied", "NotAllowedError")),
    async () => {
      const { user } = await startPlaying();
      await shareAfterOne(user);

      await user.click(screen.getByRole("button", { name: "Teilen" }));

      expect(
        await screen.findByText("Teilen hat nicht geklappt. Kopiere den Text."),
      ).toHaveAttribute("role", "status");
    },
  );
});

it("share feedback: a cancelled share shows nothing", async () => {
  await withShare(
    () => Promise.reject(new DOMException("cancelled", "AbortError")),
    async (share) => {
      const { user } = await startPlaying();
      await shareAfterOne(user);

      await user.click(screen.getByRole("button", { name: "Teilen" }));
      expect(share).toHaveBeenCalledOnce();
      // Lets the rejection settle before the status is read.
      await act(async () => {});

      expect(screen.getByRole("status")).toBeEmptyDOMElement();
    },
  );
});

it("share feedback: a failed copy shows the error", async () => {
  const { user } = await startPlaying();
  vi.spyOn(navigator.clipboard, "writeText").mockRejectedValue(
    new DOMException("denied", "NotAllowedError"),
  );
  await shareAfterOne(user);

  await user.click(screen.getByRole("button", { name: "Text kopieren" }));

  expect(
    await screen.findByText("Kopieren hat nicht geklappt."),
  ).toHaveAttribute("role", "status");
});

it("closes the share sheet on Escape and returns focus to its trigger", async () => {
  const { user } = await startPlaying();
  await shareAfterOne(user);
  const sheet = screen.getByRole("dialog", { name: "Fordere jemanden heraus" });
  expect(sheet).toHaveAttribute("open");
  expect(screen.getByRole("button", { name: "Schließen" })).toHaveFocus();

  await user.keyboard("{Escape}");

  expect(sheet).not.toHaveAttribute("open");
  expect(
    screen.getByRole("button", { name: "Wer schafft mehr als 1?" }),
  ).toHaveFocus();
});

it("closes the share sheet on a tap on its backdrop", async () => {
  const { user } = await startPlaying();
  await shareAfterOne(user);
  const sheet = screen.getByRole("dialog", { name: "Fordere jemanden heraus" });

  // jsdom lays nothing out, so the dialog's box is empty and any other point is backdrop.
  fireEvent.pointerDown(sheet, { clientX: 20, clientY: 20 });
  fireEvent.click(sheet, { clientX: 20, clientY: 20 });

  expect(sheet).not.toHaveAttribute("open");
});

it("keeps the share sheet open when a selection ends on its backdrop", async () => {
  const { user } = await startPlaying();
  await shareAfterOne(user);
  const sheet = screen.getByRole("dialog", { name: "Fordere jemanden heraus" });

  fireEvent.pointerDown(
    screen.getByRole("heading", { name: "Fordere jemanden heraus" }),
  );
  fireEvent.click(sheet, { clientX: 20, clientY: 20 });

  expect(sheet).toHaveAttribute("open");
});

describe("play header", () => {
  it("shows the record from /api/me", async () => {
    await startPlaying({ me: { ...unknownPlayer, best: 23 } });

    expect(
      screen.getByRole("img", { name: "Rekord" }).parentElement,
    ).toHaveTextContent("23");
  });

  it("shows no record on a first run", async () => {
    const { user } = await startPlaying();

    await answer(user, "Deutschland");

    expect(await screen.findByText("1 richtig")).toBeInTheDocument();
    expect(
      screen.queryByRole("img", { name: "Rekord" }),
    ).not.toBeInTheDocument();
  });

  it("announces the beaten record once", async () => {
    const { user } = await startPlaying({ me: { ...unknownPlayer, best: 1 } });
    const outcome = (): HTMLElement =>
      screen.getAllByRole("status").find((s) => s.textContent !== "")!;

    await answer(user, "Deutschland");
    await screen.findByText("Richtig!");
    expect(outcome()).toHaveTextContent(/^Richtig!$/);
    await screen.findByRole(
      "heading",
      { name: "Was ist die Hauptstadt dieses Landes?" },
      slow,
    );
    await answer(user, "Tokio");
    await screen.findByText(/Neuer Rekord!/);
    expect(outcome()).toHaveTextContent("Richtig! Neuer Rekord!");
    await screen.findByRole(
      "heading",
      { name: "Welche Flagge hat das Land mit dieser Hauptstadt?" },
      slow,
    );
    await answer(user, "Flagge 3");
    await screen.findByText("3 richtig");
    expect(outcome()).toHaveTextContent(/^Richtig!$/);
  });
});

describe("ask slot", () => {
  it("shows the timeout in the ask and marks no pick", async () => {
    const setNow = clock();
    await startPlaying();

    setNow(15_000);

    const ask = screen.getByRole("heading", { level: 1 });
    await waitFor(() => {
      expect(ask).toHaveTextContent("Zeit abgelaufen");
    });
    expect(
      screen.getByRole("button", {
        name: /^Deutschland\s*, richtige Antwort$/,
      }),
    ).toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: /deine Antwort/ }),
    ).not.toBeInTheDocument();
  });

  it("shows a too-fast answer in the ask and marks no pick", async () => {
    const { user } = await startPlaying({ tooFast: true });

    await answer(user, "Deutschland");

    const ask = screen.getByRole("heading", { level: 1 });
    await waitFor(() => {
      expect(ask).toHaveTextContent("Zu schnell");
    });
    expect(
      screen.getByRole("button", {
        name: /^Deutschland\s*, richtige Antwort$/,
      }),
    ).toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: /deine Antwort/ }),
    ).not.toBeInTheDocument();
  });
});

/** Moves the fake timers by `ms` and lets React render what they set off. */
async function advance(ms: number): Promise<void> {
  await act(() => vi.advanceTimersByTimeAsync(ms));
}

const touch = { pointerType: "touch", clientX: 50, clientY: 20 };

/** The option named `name` once arming has ended. */
async function armed(name: string): Promise<HTMLElement> {
  const option = screen.getByRole("button", { name });
  await advance(400);
  expect(option).not.toHaveAttribute("aria-disabled");
  return option;
}

describe("hold to answer", () => {
  it("a 200 ms touch hold answers", async () => {
    const { api } = await startPlaying();
    const option = await armed("Deutschland");

    fireEvent.pointerDown(option, touch);
    await advance(150);
    expect(answers(api)).toEqual([]);
    await advance(50);
    fireEvent.pointerUp(option, touch);
    fireEvent.click(option);

    await waitFor(() => {
      expect(answers(api)).toEqual([{ position: 0, option: 1 }]);
    });
  });

  it("a touch release at 150 ms answers nothing", async () => {
    const { api } = await startPlaying();
    const option = await armed("Deutschland");

    fireEvent.pointerDown(option, touch);
    await advance(150);
    fireEvent.pointerUp(option, touch);
    fireEvent.click(option);
    await advance(1000);
    expect(answers(api)).toEqual([]);

    fireEvent.pointerDown(option, touch);
    await advance(400);
    await waitFor(() => {
      expect(answers(api)).toEqual([{ position: 0, option: 1 }]);
    });
  });

  it("a touch slide off the option answers nothing", async () => {
    const { api } = await startPlaying();
    const option = await armed("Deutschland");
    vi.spyOn(option, "getBoundingClientRect").mockReturnValue(
      DOMRect.fromRect({ x: 0, y: 0, width: 300, height: 64 }),
    );

    fireEvent.pointerDown(option, touch);
    fireEvent.pointerMove(option, { ...touch, clientY: 70 });
    await advance(100);
    fireEvent.pointerMove(option, { ...touch, clientY: 90 });
    await advance(1000);
    fireEvent.pointerUp(option, { ...touch, clientY: 90 });
    expect(answers(api)).toEqual([]);

    fireEvent.pointerDown(option, touch);
    await advance(400);
    await waitFor(() => {
      expect(answers(api)).toEqual([{ position: 0, option: 1 }]);
    });
  });

  it("a touch hold started at 14.8 s answers when the clock reaches 0", async () => {
    const setNow = clock();
    const { api } = await startPlaying();
    const option = await armed("Deutschland");

    setNow(14_800);
    await advance(100);
    fireEvent.pointerDown(option, touch);
    await advance(50);
    setNow(15_000);
    await advance(100);
    expect(
      screen.getByRole("progressbar", { name: "Verbleibende Zeit" }),
    ).toHaveAttribute("aria-valuetext", "0 Sekunden");
    expect(answers(api)).toEqual([]);
    await advance(50);

    await waitFor(() => {
      expect(answers(api)).toEqual([{ position: 0, option: 1 }]);
    });
  });

  it("a hold and the expiry together send one answer", async () => {
    const setNow = clock();
    const { api } = await startPlaying();
    const option = await armed("Deutschland");

    setNow(14_600);
    await advance(100);
    fireEvent.pointerDown(option, touch);
    setNow(15_000);
    await advance(400);
    await advance(1000);

    expect(answers(api)).toEqual([{ position: 0, option: 1 }]);
  });

  it("a click without a preceding pointer down answers at once", async () => {
    const { api } = await startPlaying();
    const option = await armed("Deutschland");

    fireEvent.click(option);

    await waitFor(() => {
      expect(answers(api)).toEqual([{ position: 0, option: 1 }]);
    });
  });

  it("options ignore activation during arming and stay reachable by Tab", async () => {
    const { api, user } = await startPlaying();
    const option = screen.getByRole("button", { name: "Frankreich" });

    expect(option).toHaveAttribute("aria-disabled", "true");
    fireEvent.click(option);
    await user.tab();
    expect(option).toHaveFocus();
    await user.keyboard("{Enter}");
    expect(answers(api)).toEqual([]);

    await advance(400);
    await user.keyboard("{Enter}");
    await waitFor(() => {
      expect(answers(api)).toEqual([{ position: 0, option: 0 }]);
    });
  });

  it("a touch tap on the start button starts nothing", async () => {
    const api = new FakeApi().respond("GET /api/me", unknownPlayer);
    fakeRun(api, sampleQuestions);
    const { user } = renderRoute("/", { api });
    await user.type(await screen.findByLabelText("Name"), "Bea");
    const start = screen.getByRole("button", { name: "Starten" });
    const starts = (): number =>
      api.calls.filter((c) => c.route === "POST /api/runs").length;

    fireEvent.pointerDown(start, touch);
    await advance(100);
    fireEvent.pointerUp(start, touch);
    fireEvent.click(start);
    await advance(1000);
    expect(starts()).toBe(0);

    fireEvent.pointerDown(start, touch);
    await advance(400);
    await waitFor(() => {
      expect(starts()).toBe(1);
    });
  });
});

it("sends the timeout when a hold that outlived the clock is released", async () => {
  const setNow = clock();
  const { api } = await startPlaying();
  const option = await armed("Deutschland");

  setNow(14_900);
  await advance(100);
  fireEvent.pointerDown(option, touch);
  setNow(15_000);
  await advance(150);
  expect(answers(api)).toEqual([]);
  fireEvent.pointerUp(option, touch);

  await waitFor(() => {
    expect(answers(api)).toEqual([{ position: 0, option: null }]);
  });
});

it("holds the reveal 650 ms after a correct answer and 1300 ms after a wrong one", async () => {
  const api = new FakeApi();
  const ids = fakeRun(api, sampleQuestions, { score: 1 });
  renderRoute(`/play/${ids.runId}`, { api });
  await screen.findByRole("heading", {
    name: "Was ist die Hauptstadt dieses Landes?",
  });
  const reads = (): number =>
    api.calls.filter((c) => c.route === `GET /api/runs/${ids.runId}`).length;

  fireEvent.click(await armed("Tokio"));
  await screen.findByText("Richtig!");
  const afterCorrect = reads();
  await advance(500);
  expect(reads()).toBe(afterCorrect);
  await advance(200);
  expect(reads()).toBe(afterCorrect + 1);

  await screen.findByRole("heading", {
    name: "Welche Flagge hat das Land mit dieser Hauptstadt?",
  });
  fireEvent.click(await armed("Flagge 1"));
  await screen.findByText("Leider falsch");
  const afterWrong = reads();
  await advance(1150);
  expect(reads()).toBe(afterWrong);
  await advance(200);
  expect(reads()).toBe(afterWrong + 1);
});

it("ignores result buttons for 1000 ms and keeps their labels", async () => {
  const { api } = await startPlaying({ name: "Bea" });
  fireEvent.click(await armed("Deutschland"));
  await advance(650);
  await screen.findByRole("button", { name: "Kyoto" });
  fireEvent.click(await armed("Kyoto"));
  await advance(1300);
  const again = await screen.findByRole("button", { name: "Nochmal" });
  const share = screen.getByRole("button", { name: "Wer schafft mehr als 1?" });
  const starts = (): number =>
    api.calls.filter((c) => c.route === "POST /api/runs").length;

  expect(again).toHaveAttribute("aria-disabled", "true");
  expect(share).toHaveAttribute("aria-disabled", "true");
  fireEvent.click(share);
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  fireEvent.click(again);
  await advance(800);
  expect(starts()).toBe(0);
  expect(again).toHaveTextContent("Nochmal");

  await advance(300);
  expect(again).not.toHaveAttribute("aria-disabled");
  expect(again).toHaveTextContent("Nochmal");
  fireEvent.click(again);
  await waitFor(() => {
    expect(starts()).toBe(1);
  });
});

it("leads home from a run that does not exist", async () => {
  const api = new FakeApi()
    .respond("GET /api/me", unknownPlayer)
    .fail("GET /api/runs/missing", 404, "run_not_found");
  renderRoute("/play/missing", { api });

  expect(await screen.findByRole("alert")).toHaveTextContent(
    "Dieses Spiel gibt es nicht.",
  );
  expect(screen.getByRole("link", { name: "Zur Startseite" })).toHaveAttribute(
    "href",
    "/",
  );
  expect(
    screen.queryByRole("button", { name: "Erneut versuchen" }),
  ).not.toBeInTheDocument();
});
