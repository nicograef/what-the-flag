import { screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { fakeRun, sampleQuestions, unknownPlayer } from "@/test/fake-run";
import { FakeApi } from "@/test/fake-api";
import { refocus, routeCalls } from "@/test/play";
import { renderRoute } from "@/test/render";

const shareId = "00000000-0000-4000-8000-0000000000bb";

afterEach(() => {
  vi.useRealTimers();
});

function server(): FakeApi {
  return new FakeApi().respond("GET /api/me", unknownPlayer);
}

it("share page names the sharer and shows score and target", async () => {
  const api = server().respond(`GET /api/shares/${shareId}`, {
    name: "Nico",
    score: 27,
  });

  renderRoute(`/s/${shareId}`, { api });

  expect(
    await screen.findByRole("heading", { name: "Nico fordert dich heraus" }),
  ).toBeInTheDocument();
  expect(screen.getByText("Nico")).toHaveClass("text-emphasis");
  expect(screen.getAllByRole("term").map((dt) => dt.textContent)).toEqual([
    "Geschafft",
    "Dein Ziel",
  ]);
  expect(screen.getAllByRole("definition").map((dd) => dd.textContent)).toEqual(
    ["27", "28"],
  );
  expect(
    screen.getByText("15 Sekunden pro Frage. Ein Fehler beendet das Spiel."),
  ).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Annehmen" })).toBeInTheDocument();
});

it("keeps the challenge and the typed name when a background refetch fails", async () => {
  vi.useFakeTimers();
  const api = server().respond(`GET /api/shares/${shareId}`, {
    name: "Nico",
    score: 27,
  });
  const { user } = renderRoute(`/s/${shareId}`, { api });
  await screen.findByRole("heading", { name: "Nico fordert dich heraus" });
  await user.type(screen.getByLabelText("Name"), "Kim");
  api.fail(`GET /api/shares/${shareId}`, 429, "rate_limited");

  await refocus();

  expect(routeCalls(api, `GET /api/shares/${shareId}`)).toBe(2);
  expect(
    screen.getByRole("heading", { name: "Nico fordert dich heraus" }),
  ).toBeInTheDocument();
  expect(screen.getByLabelText("Name")).toHaveValue("Kim");
});

it.each([
  {
    player: "an unknown visitor",
    me: unknownPlayer,
    terms: [],
    values: [],
    button: "Starten",
  },
  {
    player: "a known player",
    me: { lastName: "Ada", best: 24, worldRank: 38, worldBest: 24 },
    terms: ["Rekord", "Platz"],
    values: ["24", "38"],
    button: "Spielen",
  },
])(
  "share page shows home unchanged to $player when the share is not found",
  async ({ me, terms, values, button }) => {
    const api = new FakeApi()
      .respond("GET /api/me", me)
      .fail(`GET /api/shares/${shareId}`, 404, "share_not_found");

    renderRoute(`/s/${shareId}`, { api });

    expect(
      await screen.findByRole("heading", { name: "Wie weit kommst du?" }),
    ).toBeInTheDocument();
    expect(screen.getByRole("button", { name: button })).toBeInTheDocument();
    expect(screen.queryAllByRole("term").map((dt) => dt.textContent)).toEqual(
      terms,
    );
    expect(
      screen.queryAllByRole("definition").map((dd) => dd.textContent),
    ).toEqual(values);
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  },
);

it("share page starts a fresh run from the share", async () => {
  const api = new FakeApi().respond(`GET /api/shares/${shareId}`, {
    name: "Nico",
    score: 27,
  });
  fakeRun(api, sampleQuestions);
  const { user } = renderRoute(`/s/${shareId}`, { api });

  await screen.findByRole("heading", { name: "Nico fordert dich heraus" });
  await user.type(screen.getByLabelText("Name"), "Kim");
  await user.click(screen.getByRole("button", { name: "Annehmen" }));

  expect(
    await screen.findByRole("heading", {
      name: "Welches Land hat diese Flagge?",
    }),
  ).toBeInTheDocument();
  const start = api.calls.find((c) => c.route === "POST /api/runs");
  expect(start?.body).toEqual({ name: "Kim", fromShare: true });
});

it("a start never waits for the share lookup", async () => {
  const api = new FakeApi()
    .respond(`GET /api/shares/${shareId}`, { name: "Nico", score: 27 })
    .delayOnce(`GET /api/shares/${shareId}`, 60_000);
  fakeRun(api, sampleQuestions);
  const { user } = renderRoute(`/s/${shareId}`, { api });

  await user.type(await screen.findByLabelText("Name"), "Kim");
  await user.click(screen.getByRole("button", { name: "Starten" }));

  expect(
    await screen.findByRole("heading", {
      name: "Welches Land hat diese Flagge?",
    }),
  ).toBeInTheDocument();
  const start = api.calls.find((c) => c.route === "POST /api/runs");
  expect(start?.body).toEqual({ name: "Kim", fromShare: true });
});
