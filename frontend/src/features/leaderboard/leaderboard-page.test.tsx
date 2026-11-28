import { screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { unknownPlayer } from "@/features/play/fake-run";
import { FakeApi, type Json } from "@/test/fake-api";
import { renderRoute } from "@/test/render";

function server(top: Json[], me: Json = unknownPlayer): FakeApi {
  return new FakeApi()
    .respond("GET /api/me", me)
    .respond("GET /api/leaderboard", { top });
}

function entries(): Promise<HTMLElement[]> {
  return screen.findAllByRole("listitem");
}

it("shows the global list on a podium, then in rows", async () => {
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
    "Ada12Platz 1",
    "Bea12Platz 1",
    "Cem9Platz 3",
    "4Ada4",
  ]);
  expect(shown.some((r) => r.hasAttribute("aria-current"))).toBe(false);
  expect(
    screen.getByText("Bestes Spiel je Spieler, aller Zeiten"),
  ).toBeInTheDocument();
});

it("highlights the own row the server marks", async () => {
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

it("pins the own row from /api/me when it is outside the list", async () => {
  renderRoute("/leaderboard", {
    api: server([{ rank: 1, name: "Ada", score: 12 }], {
      lastName: "Kim",
      best: 3,
      worldRank: 150,
      worldBest: 3,
    }),
  });

  const pinned = await screen.findByText("Du");
  expect(pinned.parentElement).toHaveAttribute("aria-current", "true");
  expect(pinned.parentElement).toHaveTextContent("150Du3Spielen");
  expect(screen.getByRole("button", { name: "Spielen" })).toBeInTheDocument();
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
