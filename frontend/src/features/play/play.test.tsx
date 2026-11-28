import {
  act,
  fireEvent,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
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
  // The level-up reveal lasts 1100 ms; the hint waits 500 ms more of loading.
  await advance(1400);
  expect(screen.queryByText("Nächste Frage kommt …")).not.toBeInTheDocument();
  await advance(400);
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
  const reads = api.calls.length;

  await answer(user, "Erneut versuchen");

  await waitFor(() => {
    expect(api.calls.slice(reads).map((c) => c.route)).toContain(
      `GET /api/runs/${ids.runId}`,
    );
  });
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
    "Keine Verbindung. Deine Antwort ist gespeichert.",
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

it("shows the result head after a wrong answer", async () => {
  const { user } = await startPlaying({ globalRank: 12 });

  await answer(user, "Frankreich");

  expect(await screen.findByText("Leider falsch")).toBeInTheDocument();
  expect(
    screen.getByRole("button", { name: /^Deutschland\s*, richtige Antwort$/ }),
  ).toHaveAttribute("aria-disabled", "true");
  expect(
    screen.getByRole("button", { name: /^Frankreich\s*, deine Antwort$/ }),
  ).toHaveAttribute("aria-disabled", "true");
  expect(
    await screen.findByRole("heading", { name: "Vorbei!" }, slow),
  ).toHaveFocus();
  expect(screen.getByText(/^richtig in Folge/)).toHaveTextContent(
    "richtig in Folge · Level 1 · bester Platz 12",
  );
  expect(
    screen.queryByRole("button", { name: /Wer schafft mehr/ }),
  ).not.toBeInTheDocument();
});

/** The learning card section, found by its title. */
async function learningCard(): Promise<HTMLElement> {
  return screen.findByRole("region", { name: "Merk dir das" }, slow);
}

it("shows the learning card with the correct option, the pick and the sentence", async () => {
  const { user } = await startPlaying();

  await answer(user, "Frankreich");

  const card = await learningCard();
  expect(card).toHaveTextContent(
    "RichtigDeutschlandDeine WahlFrankreichDiese Flagge gehört zu: Deutschland.",
  );
  expect([...card.querySelectorAll("dt")].map((d) => d.textContent)).toEqual([
    "Hauptstadt",
    "Kontinent",
    "Amtssprache",
    "Währung",
    "Landesvorwahl",
    "Nachbarländer",
  ]);
  expect([...card.querySelectorAll("dd")].map((d) => d.textContent)).toEqual([
    "Berlin",
    "Europa",
    "Deutsch",
    "Euro",
    "+49",
    "Österreich, Polen",
  ]);
  expect(screen.getAllByRole("region", { name: "Merk dir das" })).toHaveLength(
    1,
  );
});

it("leaves out the pick sentence its flag captions already say", async () => {
  const { user } = await startPlaying();
  await answer(user, "Deutschland");
  await screen.findByRole(
    "heading",
    { name: "Was ist die Hauptstadt dieses Landes?" },
    slow,
  );
  await answer(user, "Tokio");
  await screen.findByRole(
    "heading",
    { name: "Welche Flagge hat das Land mit dieser Hauptstadt?" },
    slow,
  );

  await answer(user, "Flagge 1");

  expect(await learningCard()).toHaveTextContent(
    "RichtigFrankreichDeine WahlBelgienFrankreichHauptstadt",
  );
});

it("shows the NICHT pill on a NOT question", async () => {
  const api = new FakeApi();
  const ids = fakeRun(api, [
    {
      ...sampleQuestions[0],
      type: "region_not_name",
      prompt: { kind: "text", text: { de: "Afrika", en: "Africa" } },
    },
    sampleQuestions[1],
  ]);
  const { user } = renderRoute(`/play/${ids.runId}`, { api });
  await screen.findByRole("heading", {
    name: "Welches Land liegt NICHT auf diesem Kontinent?",
  });

  expect(screen.getByText("NICHT")).toBeInTheDocument();

  await answer(user, "Deutschland");
  await screen.findByRole(
    "heading",
    { name: "Was ist die Hauptstadt dieses Landes?" },
    slow,
  );
  expect(screen.queryByText("NICHT")).not.toBeInTheDocument();
});

it("shows only the correct option after a too-fast pick", async () => {
  const { user } = await startPlaying({ tooFast: true });

  await answer(user, "Deutschland");

  const card = await learningCard();
  expect(within(card).queryByText("Deine Wahl")).not.toBeInTheDocument();
  expect(card).toHaveTextContent(
    "RichtigDeutschlandUnter 0,3 Sekunden zählt eine Antwort als falsch. Diese Flagge gehört zu: Deutschland.",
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
    await screen.findByRole("heading", { name: "Zeit abgelaufen" }, slow),
  ).toBeInTheDocument();
});

it("shows the resume banner on a reload mid-question", async () => {
  const setNow = clock(1_000);
  await startPlaying({ remainingMs: 5_000 });

  expect(screen.getByText("5 s")).toBeInTheDocument();
  expect(
    screen.getByText("Willkommen zurück. Die Uhr lief weiter.").parentElement,
  ).toHaveAttribute("role", "status");
  expect(
    screen.getByRole("progressbar", { name: "Verbleibende Zeit" }),
  ).toHaveAttribute("aria-valuetext", "5 Sekunden");

  setNow(3_000);

  expect(await screen.findByText("3 s")).toBeInTheDocument();
});

it("shows the record head with the previous best", async () => {
  const { user } = await startPlaying({
    globalRank: null,
    best: { score: 2, isNew: true, previous: 1 },
  });

  await answer(user, "Deutschland");
  await screen.findByRole(
    "heading",
    { name: "Was ist die Hauptstadt dieses Landes?" },
    slow,
  );
  await answer(user, "Tokio");
  await screen.findByRole(
    "heading",
    { name: "Welche Flagge hat das Land mit dieser Hauptstadt?" },
    slow,
  );
  await answer(user, "Flagge 1");

  expect(
    await screen.findByRole("heading", { name: "Neuer Rekord!" }, slow),
  ).toHaveFocus();
  expect(screen.getByText("vorher 1 · Level 2")).toBeInTheDocument();
  expect(
    screen.getByRole("button", { name: "Rekord teilen" }),
  ).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Nochmal" })).toBeInTheDocument();
});

it("shows the gap bar after a near miss", async () => {
  const { user } = await startPlaying({
    best: { score: 3, isNew: false, previous: 3 },
  });

  await answer(user, "Deutschland");
  await screen.findByRole(
    "heading",
    { name: "Was ist die Hauptstadt dieses Landes?" },
    slow,
  );
  await answer(user, "Kyoto");

  expect(
    await screen.findByRole("heading", { name: "So knapp!" }, slow),
  ).toBeInTheDocument();
  expect(
    screen.getByRole("progressbar", { name: "Noch 3 bis zum neuen Rekord" }),
  ).toHaveAttribute("aria-valuenow", "1");
  expect(screen.getAllByRole("button").map((b) => b.textContent)).toEqual([
    "Nochmal",
    "Wer schafft mehr als 1?",
  ]);
});

it("plays again under the same name on a fresh quiz", async () => {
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

const sharedText = (quizId: string): string =>
  `What The Flag: 1 in Folge, Level 2\n🟩🟥\nGleiche Fragen. Schaffst du mehr?\n${window.location.origin}/q/${quizId}`;

it("shares the run through the system share sheet", async () => {
  const share = vi.fn<(data: ShareData) => Promise<void>>();
  share.mockResolvedValue(undefined);
  Object.defineProperty(navigator, "share", {
    value: share,
    configurable: true,
  });
  try {
    const { ids, user } = await startPlaying();
    await shareAfterOne(user);

    await user.click(screen.getByRole("button", { name: "Teilen …" }));

    expect(share).toHaveBeenCalledWith({ text: sharedText(ids.quizId) });
  } finally {
    Reflect.deleteProperty(navigator, "share");
  }
});

it("copies text and link without a system share sheet", async () => {
  const { ids, user } = await startPlaying();
  const write = vi.spyOn(navigator.clipboard, "writeText");
  await shareAfterOne(user);

  const sheet = screen.getByRole("dialog", { name: "Fordere jemanden heraus" });
  expect(sheet).toHaveTextContent(
    "Wer den Link öffnet, spielt genau deine Fragen. Nichts wird verraten.",
  );
  expect(
    screen.queryByRole("button", { name: "Teilen …" }),
  ).not.toBeInTheDocument();
  await user.click(
    screen.getByRole("button", { name: "Text und Link kopieren" }),
  );

  expect(write).toHaveBeenCalledWith(sharedText(ids.quizId));
  expect(await screen.findByText("Kopiert!")).toBeInTheDocument();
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

it("labels the level with its rank name from the server", async () => {
  const { user } = await startPlaying();

  expect(screen.getByText(/^Level 1 ·/)).toHaveTextContent(
    "Level 1 · Neuling, Frage 1 von 5",
  );
  await answer(user, "Deutschland");
  await screen.findByRole(
    "heading",
    { name: "Was ist die Hauptstadt dieses Landes?" },
    slow,
  );

  expect(screen.getByText(/^Level 2 ·/)).toHaveTextContent(
    "Level 2 · Tourist:in, Frage 2 von 5",
  );
});

it("toasts a level up only when the level rises", async () => {
  const { user } = await startPlaying();
  const toast = "Level 2 erreicht: Tourist:in";

  await answer(user, "Deutschland");
  // The reveal of the answer before the higher level carries the toast.
  expect(await screen.findByText(toast)).toBeInTheDocument();
  expect(
    screen.getByRole("heading", { name: "Welches Land hat diese Flagge?" }),
  ).toBeInTheDocument();
  await screen.findByRole(
    "heading",
    { name: "Was ist die Hauptstadt dieses Landes?" },
    slow,
  );
  expect(screen.queryByText(/erreicht/)).not.toBeInTheDocument();

  await answer(user, "Tokio");
  expect(await screen.findByText("Richtig!")).toBeInTheDocument();
  expect(screen.queryByText(/erreicht/)).not.toBeInTheDocument();
});

it("counts the gap pill to the record from /api/me", async () => {
  const { user } = await startPlaying({ me: { ...unknownPlayer, best: 1 } });

  expect(screen.getByText("Rekord in 2")).toBeInTheDocument();
  await answer(user, "Deutschland");
  expect(await screen.findByText("Rekord eingestellt")).toBeInTheDocument();
  await screen.findByRole(
    "heading",
    { name: "Was ist die Hauptstadt dieses Landes?" },
    slow,
  );
  await answer(user, "Tokio");
  expect(await screen.findByText("Neuer Rekord")).toBeInTheDocument();
});

it("shows no gap pill on a first run", async () => {
  const { user } = await startPlaying();

  await answer(user, "Deutschland");

  expect(await screen.findByText("1 richtig")).toBeInTheDocument();
  expect(screen.queryByText(/^Rekord/)).not.toBeInTheDocument();
  expect(screen.queryByText("Neuer Rekord")).not.toBeInTheDocument();
});

it("toasts a new record when the score passes the best", async () => {
  const { user } = await startPlaying({ me: { ...unknownPlayer, best: 1 } });
  const outcome = (): HTMLElement =>
    screen.getAllByRole("status").find((s) => s.textContent !== "")!;

  await answer(user, "Deutschland");
  await screen.findByText("Rekord eingestellt");
  expect(screen.queryByText("Neuer Rekord!")).not.toBeInTheDocument();
  await screen.findByRole(
    "heading",
    { name: "Was ist die Hauptstadt dieses Landes?" },
    slow,
  );
  await answer(user, "Tokio");

  expect(await screen.findByText("Neuer Rekord!")).toBeInTheDocument();
  expect(outcome()).toHaveTextContent("Richtig!Neuer Rekord!");
});

it("shows only the record toast when a level up comes with it", async () => {
  const { user } = await startPlaying({ me: { ...unknownPlayer, best: 0 } });

  await answer(user, "Deutschland");

  expect(await screen.findByText("Neuer Rekord!")).toBeInTheDocument();
  expect(screen.queryByText(/erreicht/)).not.toBeInTheDocument();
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
  it("a 300 ms touch hold answers", async () => {
    const { api } = await startPlaying();
    const option = await armed("Deutschland");

    fireEvent.pointerDown(option, touch);
    await advance(200);
    expect(answers(api)).toEqual([]);
    await advance(100);
    fireEvent.pointerUp(option, touch);
    fireEvent.click(option);

    await waitFor(() => {
      expect(answers(api)).toEqual([{ position: 0, option: 1 }]);
    });
  });

  it("a touch release at 200 ms answers nothing", async () => {
    const { api } = await startPlaying();
    const option = await armed("Deutschland");

    fireEvent.pointerDown(option, touch);
    await advance(200);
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
    await advance(100);
    setNow(15_000);
    await advance(100);
    expect(screen.getByText("0 s")).toBeInTheDocument();
    expect(answers(api)).toEqual([]);
    await advance(100);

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
    await user.type(await screen.findByLabelText("Dein Name"), "Bea");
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
  await advance(200);
  expect(answers(api)).toEqual([]);
  fireEvent.pointerUp(option, touch);

  await waitFor(() => {
    expect(answers(api)).toEqual([{ position: 0, option: null }]);
  });
});

it("holds the reveal 650 ms after a correct answer and 1300 ms after a wrong one", async () => {
  // Positions 1 and 2 share level 2, so no level toast lengthens the correct reveal.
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

it("fills the pips by the position in the block of five", async () => {
  const api = new FakeApi();
  const ids = fakeRun(
    api,
    [...sampleQuestions, ...sampleQuestions, ...sampleQuestions],
    { score: 5 },
  );
  const { container, user } = renderRoute(`/play/${ids.runId}`, { api });
  const pips = (): (string | null)[] =>
    [...container.querySelectorAll("[data-pip]")].map((p) =>
      p.getAttribute("data-pip"),
    );
  await screen.findByRole("heading", {
    name: "Welche Flagge hat das Land mit dieser Hauptstadt?",
  });

  expect(pips()).toEqual(["current", "open", "open", "open", "open"]);
  await answer(user, "Flagge 3");
  await screen.findByText("Richtig!");
  expect(pips()).toEqual(["done", "open", "open", "open", "open"]);

  await screen.findByRole(
    "heading",
    { name: "Welches Land hat diese Flagge?" },
    slow,
  );
  expect(pips()).toEqual(["done", "current", "open", "open", "open"]);
  await answer(user, "Frankreich");
  await screen.findByText("Leider falsch");
  expect(pips()).toEqual(["done", "miss", "open", "open", "open"]);
});

it("ignores result buttons for 1000 ms and keeps their labels", async () => {
  const { api } = await startPlaying({ name: "Bea" });
  fireEvent.click(await armed("Frankreich"));
  await advance(1300);
  const again = await screen.findByRole("button", { name: "Nochmal" });
  const starts = (): number =>
    api.calls.filter((c) => c.route === "POST /api/runs").length;

  expect(again).toHaveAttribute("aria-disabled", "true");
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

const rival = { name: "Nico", score: 1, ended: true, own: false };

it("counts the gap pill to the creator in a challenge run", async () => {
  const { user } = await startPlaying({
    creator: rival,
    me: { ...unknownPlayer, best: 9 },
  });

  expect(await screen.findByText("Nico in 2")).toBeInTheDocument();
  await answer(user, "Deutschland");
  expect(await screen.findByText("Nico eingeholt")).toBeInTheDocument();
  await screen.findByRole(
    "heading",
    { name: "Was ist die Hauptstadt dieses Landes?" },
    slow,
  );
  await answer(user, "Tokio");
  expect(await screen.findByText("Nico geschlagen")).toBeInTheDocument();
  expect(screen.getByText("Du hast Nico überholt!")).toBeInTheDocument();
});

it("shows head-to-head after a won challenge", async () => {
  const share = vi.fn<(data: ShareData) => Promise<void>>();
  share.mockResolvedValue(undefined);
  Object.defineProperty(navigator, "share", {
    value: share,
    configurable: true,
  });
  try {
    const api = new FakeApi();
    const ids = fakeRun(api, sampleQuestions, {
      name: "Kim",
      score: 1,
      creator: rival,
      quizRank: 1,
      globalRank: null,
    });
    const { user } = renderRoute(`/play/${ids.runId}`, { api });
    await answer(user, "Tokio");
    await screen.findByRole(
      "heading",
      { name: "Welche Flagge hat das Land mit dieser Hauptstadt?" },
      slow,
    );
    await answer(user, "Flagge 1");

    expect(
      await screen.findByRole(
        "heading",
        { name: "Du hast Nico geschlagen!" },
        slow,
      ),
    ).toHaveFocus();
    expect(
      screen.getByRole("img", { name: "Du: 2, Nico: 1" }),
    ).toBeInTheDocument();
    expect(screen.getByText("Platz 1 in Nicos Quiz")).toBeInTheDocument();
    expect(
      screen.getByText(
        "Herausforderungen zählen nur in diesem Quiz. Für die Weltrangliste startest du ein eigenes Spiel.",
      ),
    ).toBeInTheDocument();
    expect(
      screen.getByRole("button", {
        name: "Eigenes Spiel für die Weltrangliste",
      }),
    ).toBeInTheDocument();

    await press(user, "Nico Bescheid geben");
    await user.click(screen.getByRole("button", { name: "Teilen …" }));

    expect(share).toHaveBeenCalledWith({
      text: `Ich habe 2 in Nicos Quiz geschafft. Holst du es dir zurück?\n${window.location.origin}/q/${ids.quizId}`,
    });
  } finally {
    Reflect.deleteProperty(navigator, "share");
  }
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
