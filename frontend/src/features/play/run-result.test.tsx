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
import type { QuestionType } from "@/features/play/api";
import { sampleQuestions, type FakeQuestion } from "@/features/play/fake-run";
import { answer, press } from "@/test/answer";
import {
  advance,
  armed,
  clock,
  routeCalls,
  slow,
  startPlaying,
} from "@/test/play";
import type { renderRoute } from "@/test/render";

// Fake timers make every wait exact: arming, reveals, guards and the clock move only as the test,
// waitFor, findBy and user-event advance them.
beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
});

/** The learning card, found by its accessible name. */
async function learningCard(): Promise<HTMLElement> {
  return screen.findByRole("region", { name: "Die verpasste Frage" }, slow);
}

function buttonLabels(): (string | null)[] {
  return screen.getAllByRole("button").map((b) => b.textContent);
}

describe("result layout", () => {
  it("shows the record layout for a new best", async () => {
    const { user } = await startPlaying(sampleQuestions, {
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
    const { user } = await startPlaying(sampleQuestions, {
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
    const { user } = await startPlaying(sampleQuestions, {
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
function variant(type: QuestionType): FakeQuestion {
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
    const { user } = await startPlaying([variant(type)]);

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
    const { user } = await startPlaying([variant(type)]);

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
  const { user } = await startPlaying([variant("name_neighbour")]);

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
    const { user } = await startPlaying(sampleQuestions, { tooFast: true });

    await answer(user, "Deutschland");

    const card = await learningCard();
    expect(within(card).getByRole("img", { name: "Richtig" })).toBeVisible();
    expect(
      within(card).queryByRole("img", { name: "Deine Wahl" }),
    ).not.toBeInTheDocument();
  });
});

it("did-you-know fact: shows the sentence and its source link", async () => {
  const { user } = await startPlaying([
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
    const { user } = await startPlaying([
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

it("plays again under the same name on a fresh run", async () => {
  const { api, user } = await startPlaying(sampleQuestions, { name: "Bea" });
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

it("ignores result buttons for 1000 ms and keeps their labels", async () => {
  const { api } = await startPlaying(sampleQuestions, { name: "Bea" });
  fireEvent.click(await armed("Deutschland"));
  await advance(650);
  await screen.findByRole("button", { name: "Kyoto" });
  fireEvent.click(await armed("Kyoto"));
  await advance(1300);
  const again = await screen.findByRole("button", { name: "Nochmal" });
  const share = screen.getByRole("button", { name: "Wer schafft mehr als 1?" });
  const starts = (): number => routeCalls(api, "POST /api/runs");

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
