import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { sampleQuestions, unknownPlayer } from "@/test/fake-run";
import { FakeApi } from "@/test/fake-api";
import { answer } from "@/test/answer";
import {
  advance,
  answers,
  armed,
  clock,
  routeCalls,
  settle,
  slow,
  startPlaying,
  touch,
} from "@/test/play";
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

function outcome(): HTMLElement {
  const shown = screen.getAllByRole("status").find((s) => s.textContent !== "");
  if (shown === undefined) throw new Error("no status announces an outcome");
  return shown;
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
  expect(screen.queryByText(/Willkommen zurück/u)).not.toBeInTheDocument();

  await answer(user, "Deutschland");

  expect(await screen.findByText("Richtig!")).toBeInTheDocument();
  expect(
    screen.getByRole("button", { name: /^Deutschland\s*, richtige Antwort$/u }),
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
  api.fail(`GET /api/runs/${ids.runId}`, 500, "internal");

  await answer(user, "Deutschland");

  expect(await screen.findByRole("alert", {}, slow)).toHaveTextContent(
    "Auf dem Server ist ein Fehler aufgetreten.",
  );
  expect(
    screen.getByRole("heading", { name: "Welches Land hat diese Flagge?" }),
  ).toBeInTheDocument();
  // The query's own retries end before the banner's retry takes a tap.
  await advance(4000);
  const reads = api.calls.length;
  api.delayOnce(`GET /api/runs/${ids.runId}`, 1000);

  await answer(user, "Erneut versuchen");
  fireEvent.click(screen.getByRole("button", { name: "Erneut versuchen" }));
  await advance(500);

  expect(
    screen.getByRole("button", { name: "Erneut versuchen" }),
  ).toHaveAttribute("aria-disabled", "true");
  expect(api.calls.slice(reads).map((c) => c.route)).toEqual([
    `GET /api/runs/${ids.runId}`,
  ]);
});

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
  const reads = (): number => routeCalls(api, `GET /api/runs/${ids.runId}`);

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
  api.failOnce(`POST /api/runs/${ids.runId}/answers`, 500, "internal");

  await answer(user, "Deutschland");
  expect(await screen.findByRole("alert")).toHaveTextContent(
    "Auf dem Server ist ein Fehler aufgetreten.",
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
    screen.getByRole("button", { name: /^Deutschland\s*, wird gesendet$/u }),
  ).toHaveAttribute("aria-disabled", "true");
  expect(screen.getByRole("button", { name: "Frankreich" })).toHaveAttribute(
    "aria-disabled",
    "true",
  );
  expect(screen.queryByText("Leider falsch")).not.toBeInTheDocument();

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

describe("ask and prompt kind", () => {
  // A word prompt reads "Dollar"; a flag prompt has no kind glyph, so its only image is the flag.
  const dollar = {
    kind: "text",
    text: { de: "Dollar", en: "Dollar" },
  } as const;

  it.each([
    {
      type: "flag_name",
      ask: "Land?",
      prompt: sampleQuestions[0].prompt,
      image: "Flagge",
      subject: "Flagge",
    },
    {
      type: "capital_name",
      ask: "Land?",
      prompt: dollar,
      image: "Hauptstadt",
      subject: "Dollar",
    },
    {
      type: "name_not_neighbour",
      ask: "KEINNachbar?",
      prompt: dollar,
      image: "Land",
      subject: "Dollar",
    },
  ] as const)("of $type", async ({ type, ask, prompt, image, subject }) => {
    await startPlaying([{ ...sampleQuestions[0], type, prompt }]);

    const heading = screen.getByRole("heading", { level: 1 });
    expect(heading.textContent).toBe(ask);
    expect(heading).toHaveAccessibleDescription(subject);
    expect(screen.getAllByRole("img")).toEqual([
      screen.getByRole("img", { name: image }),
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
      const { user } = await startPlaying([
        {
          ...sampleQuestions[0],
          type,
          prompt: { kind: "text", text: { de: prompt, en: prompt } },
        },
        sampleQuestions[1],
      ]);
      const ask = screen.getByRole("heading", { level: 1 });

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

it("shows the result once the grace is over after a failed timeout answer", async () => {
  const { api, ids } = await startPlaying();
  api.failOnce(`POST /api/runs/${ids.runId}/answers`, 500, "internal");

  await advance(15_000);
  await advance(100);
  expect(screen.getByRole("alert")).toHaveTextContent(
    "Auf dem Server ist ein Fehler aufgetreten.",
  );
  await advance(2500);

  expect(
    screen.getByRole("heading", { name: "0 richtig in Folge" }),
  ).toBeInTheDocument();
  expect(answers(api)).toEqual([{ position: 0, option: null }]);
});

it("holds the full reveal of an answer given inside the grace", async () => {
  const { api, ids } = await startPlaying();
  api.failOnce(`POST /api/runs/${ids.runId}/answers`, 500, "internal");
  await advance(15_000);
  await advance(1800);

  fireEvent.click(screen.getByRole("button", { name: "Deutschland" }));
  await advance(500);

  expect(screen.getByText("Richtig!")).toBeInTheDocument();
  expect(routeCalls(api, `GET /api/runs/${ids.runId}`)).toBe(1);
});

it("shows the resume banner on a reload mid-question", async () => {
  const setNow = clock(1_000);
  await startPlaying(sampleQuestions, { remainingMs: 5_000 });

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

describe("play header", () => {
  it("shows the record from /api/me", async () => {
    await startPlaying(sampleQuestions, { me: { ...unknownPlayer, best: 23 } });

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
    const { user } = await startPlaying(sampleQuestions, {
      me: { ...unknownPlayer, best: 1 },
    });

    await answer(user, "Deutschland");
    await screen.findByText("Richtig!");
    expect(outcome()).toHaveTextContent(/^Richtig!$/u);
    await screen.findByRole(
      "heading",
      { name: "Was ist die Hauptstadt dieses Landes?" },
      slow,
    );
    await answer(user, "Tokio");
    await screen.findByText(/Neuer Rekord!/u);
    expect(outcome()).toHaveTextContent("Richtig! Neuer Rekord!");
    await screen.findByRole(
      "heading",
      { name: "Welche Flagge hat das Land mit dieser Hauptstadt?" },
      slow,
    );
    await answer(user, "Flagge 3");
    await screen.findByText("3 richtig");
    expect(outcome()).toHaveTextContent(/^Richtig!$/u);
  });
});

it.each([
  {
    case: "timeout",
    text: "Zeit abgelaufen",
    end: async () => {
      const setNow = clock();
      await startPlaying();
      setNow(15_000);
    },
  },
  {
    case: "too-fast answer",
    text: "Zu schnell",
    end: async () => {
      const { user } = await startPlaying(sampleQuestions, { tooFast: true });
      await answer(user, "Deutschland");
    },
  },
])(
  "ask slot: shows a $case in the ask and marks no pick",
  async ({ text, end }) => {
    await end();

    const ask = screen.getByRole("heading", { level: 1 });
    await waitFor(() => {
      expect(ask).toHaveTextContent(text);
    });
    expect(
      screen.getByRole("button", {
        name: /^Deutschland\s*, richtige Antwort$/u,
      }),
    ).toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: /deine Antwort/u }),
    ).not.toBeInTheDocument();
  },
);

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
  const { api, ids } = await startPlaying(sampleQuestions, { score: 1 });
  const reads = (): number => routeCalls(api, `GET /api/runs/${ids.runId}`);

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
