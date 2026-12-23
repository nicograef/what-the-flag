import { fireEvent, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { fakeRun, sampleQuestions, unknownPlayer } from "@/test/fake-run";
import { FakeApi, type Json } from "@/test/fake-api";
import { routeCalls } from "@/test/play";
import { renderRoute } from "@/test/render";

function server(top: Json[], me: Json = unknownPlayer): FakeApi {
  return new FakeApi()
    .respond("GET /api/me", me)
    .respond("GET /api/leaderboard", { top });
}

const returning = { lastName: "Kim", best: 3, worldRank: 150, worldBest: 3 };

function entries(): Promise<HTMLElement[]> {
  return screen.findAllByRole("listitem");
}

it("shows the global list in equal rows", async () => {
  renderRoute("/leaderboard", {
    api: server([
      { rank: 1, name: "Ada", score: 12 },
      { rank: 1, name: "Bea", score: 12 },
      { rank: 3, name: "Cem", score: 9 },
      { rank: 4, name: "Ada", score: 4 },
    ]),
  });

  const shown = await entries();
  expect(shown.map((r) => r.textContent)).toEqual([
    "1Ada12",
    "1Bea12",
    "3Cem9",
    "4Ada4",
  ]);
  expect(shown.some((r) => r.hasAttribute("aria-current"))).toBe(false);
});

it("marks the own row the server marks inside the list", async () => {
  renderRoute("/leaderboard", {
    api: server([
      { rank: 1, name: "Ada", score: 12 },
      { rank: 2, name: "Bea", score: 9 },
      { rank: 3, name: "Cem", score: 8 },
      { rank: 4, name: "Dan", score: 5, own: true },
    ]),
  });

  const shown = await entries();
  expect(shown.map((r) => r.getAttribute("aria-current"))).toEqual([
    null,
    null,
    null,
    "true",
  ]);
  expect(shown[3]).toHaveTextContent("4Dan(du)5");
});

it("shows the own record and rank from /api/me", async () => {
  renderRoute("/leaderboard", {
    api: server([{ rank: 1, name: "Ada", score: 12 }], returning),
  });

  const record = await screen.findByText("Dein Rekord");
  expect(record.nextElementSibling).toHaveTextContent("3");
  expect(screen.getByText("Dein Platz").nextElementSibling).toHaveTextContent(
    "150",
  );
});

it("shows no own numbers before a first ended run", async () => {
  renderRoute("/leaderboard", {
    api: server([{ rank: 1, name: "Ada", score: 12 }]),
  });

  await entries();
  expect(screen.queryByText("Dein Rekord")).not.toBeInTheDocument();
  expect(screen.queryByText("Dein Platz")).not.toBeInTheDocument();
});

it("starts a run under the last name from the sticky action", async () => {
  const api = new FakeApi().respond("GET /api/leaderboard", { top: [] });
  fakeRun(api, sampleQuestions, { me: returning });
  const { user } = renderRoute("/leaderboard", { api });

  await user.click(await screen.findByRole("button", { name: "Spielen" }));

  await screen.findByRole("heading", {
    name: "Welches Land hat diese Flagge?",
  });
  const start = api.calls.find((c) => c.route === "POST /api/runs");
  expect(start?.body).toEqual({ name: "Kim" });
});

it("links home from the sticky action without a last name", async () => {
  const { user } = renderRoute("/leaderboard", { api: server([]) });

  await user.click(await screen.findByRole("link", { name: "Spielen" }));

  expect(
    await screen.findByRole("heading", { name: "Wie weit kommst du?" }),
  ).toBeInTheDocument();
});

it("hints at an empty list", async () => {
  renderRoute("/leaderboard", { api: server([]) });

  expect(
    await screen.findByText(
      "Noch niemand auf der Liste. Spiel eine Runde und steh ganz oben.",
    ),
  ).toBeInTheDocument();
  expect(screen.queryByRole("listitem")).not.toBeInTheDocument();
});

it("keeps the focus on the page while a failed first load retries", async () => {
  const api = server([{ rank: 1, name: "Ada", score: 12 }]);
  api.failOnce("GET /api/leaderboard", 404, "not_found");
  const { user } = renderRoute("/leaderboard", { api });

  await user.click(
    await screen.findByRole("button", { name: "Erneut versuchen" }),
  );

  expect(screen.getByRole("heading", { name: "Rangliste" })).toHaveFocus();
  expect(await entries()).toHaveLength(1);
});

it("refetches a failed list once however often the retry is tapped", async () => {
  const api = server([{ rank: 1, name: "Ada", score: 12 }]);
  const { user } = renderRoute("/leaderboard", { api });
  await entries();
  // A refetch that fails keeps the cached list, so the failure shows with data in the cache.
  api
    .failOnce("GET /api/leaderboard", 404, "not_found")
    .delayOnce("GET /api/leaderboard", 200);
  await user.click(screen.getByRole("link", { name: "What The Flag" }));
  await user.click(await screen.findByRole("link", { name: "Rangliste" }));

  await user.click(
    await screen.findByRole("button", { name: "Erneut versuchen" }),
  );
  fireEvent.click(screen.getByRole("button", { name: "Erneut versuchen" }));

  expect(
    screen.getByRole("button", { name: "Erneut versuchen" }),
  ).toHaveAttribute("aria-disabled", "true");
  expect(await entries()).toHaveLength(1);
  expect(routeCalls(api, "GET /api/leaderboard")).toBe(3);
});

it("is reached through the header link", async () => {
  const api = server([{ rank: 1, name: "Ada", score: 12 }]);
  const { user } = renderRoute("/", { api });

  await user.click(await screen.findByRole("link", { name: "Rangliste" }));

  expect(
    await screen.findByRole("heading", { name: "Rangliste" }),
  ).toBeInTheDocument();
  expect(await entries()).toHaveLength(1);
  expect(
    screen.queryByRole("link", { name: "Rangliste" }),
  ).not.toBeInTheDocument();
});
