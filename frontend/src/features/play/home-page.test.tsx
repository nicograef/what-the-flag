import { onlineManager } from "@tanstack/react-query";
import {
  act,
  cleanup,
  fireEvent,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { afterEach, beforeAll, expect, it, vi } from "vitest";
import {
  listenForInstallPrompt,
  resetInstallStore,
} from "@/features/play/install-offer";
import { fakeRun, sampleQuestions, unknownPlayer } from "@/test/fake-run";
import { FakeApi } from "@/test/fake-api";
import { setMedia } from "@/test/media";
import { advance, refocus, routeCalls, touch } from "@/test/play";
import { renderRoute } from "@/test/render";

beforeAll(() => {
  listenForInstallPrompt();
});

afterEach(() => {
  vi.useRealTimers();
  resetInstallStore();
  onlineManager.setOnline(true);
  Reflect.deleteProperty(navigator, "standalone");
});

function server(): FakeApi {
  return new FakeApi().respond("GET /api/me", unknownPlayer);
}

const returning = {
  lastName: "Ada",
  best: 24,
  worldRank: 38,
  worldBest: 24,
};

it("rule sentence: an unknown visitor sees the rules and an empty field", async () => {
  const api = server();
  fakeRun(api, sampleQuestions);
  const { user } = renderRoute("/", { api });

  expect(
    await screen.findByRole("heading", { name: "Wie weit kommst du?" }),
  ).toBeInTheDocument();
  expect(
    screen.getByText("15 Sekunden pro Frage. Ein Fehler beendet das Spiel."),
  ).toBeInTheDocument();
  expect(screen.queryByRole("term")).not.toBeInTheDocument();
  const field = screen.getByLabelText("Name");
  expect(field).toHaveValue("");
  expect(field).toHaveAccessibleDescription(
    "steht öffentlich in der Rangliste",
  );

  await user.type(field, "Bea");
  await user.click(screen.getByRole("button", { name: "Starten" }));

  expect(
    await screen.findByRole("heading", {
      name: "Welches Land hat diese Flagge?",
    }),
  ).toBeInTheDocument();
  expect(api.calls.map((c) => c.route)).toEqual([
    "GET /api/me",
    "POST /api/runs",
    // The play screen reads the player afresh: the start changed its last name.
    "GET /api/me",
    "GET /api/runs/00000000-0000-4000-8000-000000000002",
  ]);
  expect(api.calls[1]?.body).toEqual({ name: "Bea" });
});

it("shows the error banner while /api/me fails", async () => {
  const api = new FakeApi()
    .reject("GET /api/me")
    .reject("GET /api/me")
    .reject("GET /api/me")
    .delayOnce("GET /api/me", 50)
    .respond("GET /api/me", returning);
  const { user } = renderRoute("/", { api });

  expect(await screen.findByRole("alert")).toHaveTextContent(
    "Der Server ist nicht erreichbar. Prüfe deine Verbindung.",
  );
  expect(screen.queryByLabelText("Name")).not.toBeInTheDocument();

  await user.click(screen.getByRole("button", { name: "Erneut versuchen" }));

  expect(await screen.findByRole("status")).toHaveTextContent("Wird geladen …");
  expect(
    (await screen.findAllByRole("term")).map((dt) => dt.textContent),
  ).toEqual(["Rekord", "Platz"]);
  expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  expect(document.body).not.toHaveFocus();
});

it("keeps the typed name when a background refetch of /api/me fails", async () => {
  vi.useFakeTimers();
  const api = server();
  const { user } = renderRoute("/", { api });
  await user.type(await screen.findByLabelText("Name"), "Bea");
  api.fail("GET /api/me", 429, "rate_limited");

  await refocus();

  expect(routeCalls(api, "GET /api/me")).toBe(2);
  expect(screen.getByLabelText("Name")).toHaveValue("Bea");
});

it("a start while the browser is offline fails at once", async () => {
  const api = server().reject("POST /api/runs");
  const { user } = renderRoute("/", { api });
  await user.type(await screen.findByLabelText("Name"), "Bea");
  act(() => onlineManager.setOnline(false));

  await user.click(screen.getByRole("button", { name: "Starten" }));

  expect(await screen.findByRole("alert")).toHaveTextContent(
    "Der Server ist nicht erreichbar. Prüfe deine Verbindung.",
  );
});

it("stat pair: a known player sees record and rank, the rank linked", async () => {
  renderRoute("/", { api: new FakeApi().respond("GET /api/me", returning) });

  const terms = await screen.findAllByRole("term");
  expect(terms.map((dt) => dt.textContent)).toEqual(["Rekord", "Platz"]);
  expect(screen.getAllByRole("definition").map((dd) => dd.textContent)).toEqual(
    ["24", "38"],
  );
  expect(screen.getByRole("link", { name: "38" })).toHaveAttribute(
    "href",
    "/leaderboard",
  );
  expect(
    screen.queryByText("15 Sekunden pro Frage. Ein Fehler beendet das Spiel."),
  ).not.toBeInTheDocument();
});

it("stat pair: a known player without an ended run sees the rules", async () => {
  renderRoute("/", {
    api: new FakeApi().respond("GET /api/me", {
      lastName: "Ada",
      best: null,
      worldRank: null,
      worldBest: null,
    }),
  });

  expect(
    await screen.findByText(
      "15 Sekunden pro Frage. Ein Fehler beendet das Spiel.",
    ),
  ).toBeInTheDocument();
  expect(screen.queryByRole("term")).not.toBeInTheDocument();
});

it("name field holds the last name, and a new name starts the run", async () => {
  const api = new FakeApi();
  fakeRun(api, sampleQuestions, { me: returning });
  const { user } = renderRoute("/", { api });

  const field = await screen.findByLabelText("Name");
  expect(field).toHaveValue("Ada");
  await user.clear(field);
  await user.type(field, "Ben");
  await user.click(screen.getByRole("button", { name: "Spielen" }));

  await screen.findByRole("heading", {
    name: "Welches Land hat diese Flagge?",
  });
  const start = api.calls.find((c) => c.route === "POST /api/runs");
  expect(start?.body).toEqual({ name: "Ben" });
});

it("starts a returning player's run with one press", async () => {
  const api = new FakeApi();
  fakeRun(api, sampleQuestions, { me: returning });
  const { user } = renderRoute("/", { api });

  await user.click(await screen.findByRole("button", { name: "Spielen" }));

  expect(
    await screen.findByRole("heading", {
      name: "Welches Land hat diese Flagge?",
    }),
  ).toBeInTheDocument();
  const start = api.calls.find((c) => c.route === "POST /api/runs");
  expect(start?.body).toEqual({ name: "Ada" });
});

it.each([
  {
    code: "invalid_name",
    status: 400,
    field: "name",
    text: "Erlaubt sind 1 bis 20 Zeichen mit mindestens einem Buchstaben oder einer Ziffer: Buchstaben, Ziffern, Leerzeichen, _, - und Punkt.",
    invalid: "true",
    description:
      "Erlaubt sind 1 bis 20 Zeichen mit mindestens einem Buchstaben oder einer Ziffer: Buchstaben, Ziffern, Leerzeichen, _, - und Punkt. steht öffentlich in der Rangliste",
  },
  {
    code: "rate_limited",
    status: 429,
    field: undefined,
    text: "Zu viele Anfragen auf einmal. Warte kurz und versuch es noch einmal.",
    invalid: "false",
    description: "steht öffentlich in der Rangliste",
  },
])(
  "shows $code",
  async ({ code, status, field, text, invalid, description }) => {
    const api = server().fail("POST /api/runs", status, code, field);
    const { user } = renderRoute("/", { api });
    const input = await screen.findByLabelText("Name");

    await user.type(input, "Bea");
    await user.click(screen.getByRole("button", { name: "Starten" }));

    expect(await screen.findByRole("alert")).toHaveTextContent(text);
    expect(input).toHaveAttribute("aria-invalid", invalid);
    expect(input).toHaveAccessibleDescription(description);
  },
);

it("a touch tap on the start button starts nothing", async () => {
  vi.useFakeTimers();
  const api = server();
  fakeRun(api, sampleQuestions);
  const { user } = renderRoute("/", { api });
  await user.type(await screen.findByLabelText("Name"), "Bea");
  const start = screen.getByRole("button", { name: "Starten" });
  const starts = (): number => routeCalls(api, "POST /api/runs");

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

it("shows the not-found page on an unknown path", async () => {
  renderRoute("/nope", { api: new FakeApi() });

  expect(
    await screen.findByText("Diese Seite gibt es nicht."),
  ).toBeInTheDocument();
});

it("switches the language without a request", async () => {
  const api = server();
  const { user } = renderRoute("/", { api });
  await screen.findByLabelText("Name");
  const requests = api.calls.length;

  await user.click(screen.getByRole("button", { name: "English" }));

  expect(
    screen.getByText("shows publicly on the leaderboard"),
  ).toBeInTheDocument();
  expect(document.documentElement.lang).toBe("en");
  expect(api.calls).toHaveLength(requests);
});

/** Fires a fake `beforeinstallprompt`, as Chrome does once the app is installable. */
function offerInstall(): Event & { prompt: () => Promise<void> } {
  const event = Object.assign(
    new Event("beforeinstallprompt", { cancelable: true }),
    { prompt: vi.fn<() => Promise<void>>(() => Promise.resolve()) },
  );
  act(() => {
    window.dispatchEvent(event);
  });
  return event;
}

function setIosStandalone(value: boolean): void {
  Object.defineProperty(navigator, "standalone", { value, configurable: true });
}

it("offers the install row to a returning player and prompts on press", async () => {
  const { user } = renderRoute("/", {
    api: new FakeApi().respond("GET /api/me", returning),
  });
  const event = offerInstall();

  await user.click(
    await screen.findByRole("button", { name: "Als App installieren" }),
  );

  expect(event.defaultPrevented).toBe(true);
  expect(event.prompt).toHaveBeenCalledOnce();
  expect(
    screen.queryByRole("button", { name: "Als App installieren" }),
  ).not.toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Spielen" })).toHaveFocus();
});

it("opens the install steps on iOS", async () => {
  setIosStandalone(false);
  const { user } = renderRoute("/", {
    api: new FakeApi().respond("GET /api/me", returning),
  });

  await user.click(
    await screen.findByRole("button", { name: "Als App installieren" }),
  );

  const sheet = screen.getByRole("dialog", { name: "Zum Home-Bildschirm" });
  expect(
    within(sheet)
      .getAllByRole("listitem")
      .map((li) => li.textContent),
  ).toEqual([
    "Öffne das Teilen-Menü des Browsers.",
    "Wähle „Zum Home-Bildschirm“.",
    "Tippe auf „Hinzufügen“.",
  ]);
});

it("hides the install row for good", async () => {
  const api = new FakeApi().respond("GET /api/me", returning);
  const { user } = renderRoute("/", { api });
  offerInstall();

  await user.click(await screen.findByRole("button", { name: "Ausblenden" }));
  expect(
    screen.queryByRole("button", { name: "Als App installieren" }),
  ).not.toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Spielen" })).toHaveFocus();

  cleanup();
  resetInstallStore();
  renderRoute("/", { api });
  offerInstall();

  await screen.findAllByRole("term");
  expect(
    screen.queryByRole("button", { name: "Als App installieren" }),
  ).not.toBeInTheDocument();
});

it.each([
  { case: "absent on a first visit", me: unknownPlayer, standalone: false },
  { case: "absent in the installed app", me: returning, standalone: true },
])("install row $case", async ({ me, standalone }) => {
  setMedia({ standalone });
  renderRoute("/", { api: new FakeApi().respond("GET /api/me", me) });
  offerInstall();

  await screen.findByRole("button", { name: /^(Spielen|Starten)$/u });
  expect(
    screen.queryByRole("button", { name: "Als App installieren" }),
  ).not.toBeInTheDocument();
});

it("install row absent without an install event outside iOS", async () => {
  setMedia({ standalone: false });
  renderRoute("/", { api: new FakeApi().respond("GET /api/me", returning) });

  await screen.findByRole("button", { name: "Spielen" });
  expect(
    screen.queryByRole("button", { name: "Als App installieren" }),
  ).not.toBeInTheDocument();
});
