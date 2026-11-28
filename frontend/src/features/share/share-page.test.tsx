import { screen } from "@testing-library/react";
import { expect, it } from "vitest";
import {
  fakeRun,
  sampleQuestions,
  unknownPlayer,
} from "@/features/play/fake-run";
import { FakeApi } from "@/test/fake-api";
import { renderRoute } from "@/test/render";

const shareId = "00000000-0000-4000-8000-0000000000bb";

function server(): FakeApi {
  return new FakeApi().respond("GET /api/me", unknownPlayer);
}

it("share page names the sharer and dares one more", async () => {
  const api = server().respond(`GET /api/shares/${shareId}`, {
    name: "Nico",
    score: 27,
  });

  renderRoute(`/s/${shareId}`, { api });

  expect(
    await screen.findByRole("heading", { name: "Nico fordert dich heraus" }),
  ).toBeInTheDocument();
  expect(screen.getByText("Nico")).toHaveClass("text-accent");
  expect(screen.getByText("27")).toBeInTheDocument();
  expect(
    screen.getByText("Eigenes Spiel, gleiche Regeln. Schaffst du 28?"),
  ).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Annehmen" })).toBeInTheDocument();
});

it("share page dares 197 after a completed run", async () => {
  const api = server().respond(`GET /api/shares/${shareId}`, {
    name: "Nico",
    score: 197,
  });

  renderRoute(`/s/${shareId}`, { api });

  expect(
    await screen.findByText("Eigenes Spiel, gleiche Regeln. Schaffst du 197?"),
  ).toBeInTheDocument();
});

it("share page without a found share offers a start", async () => {
  const api = server().fail(
    `GET /api/shares/${shareId}`,
    404,
    "share_not_found",
  );

  renderRoute(`/s/${shareId}`, { api });

  expect(
    await screen.findByRole("heading", { name: "Wie weit kommst du?" }),
  ).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Starten" })).toBeInTheDocument();
  expect(screen.queryByRole("alert")).not.toBeInTheDocument();
});

it("share page starts a fresh run from the share", async () => {
  const api = new FakeApi().respond(`GET /api/shares/${shareId}`, {
    name: "Nico",
    score: 27,
  });
  fakeRun(api, sampleQuestions);
  const { user } = renderRoute(`/s/${shareId}`, { api });

  await screen.findByRole("heading", { name: "Nico fordert dich heraus" });
  await user.type(screen.getByLabelText("Dein Name"), "Kim");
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

  await user.type(await screen.findByLabelText("Dein Name"), "Kim");
  await user.click(screen.getByRole("button", { name: "Starten" }));

  expect(
    await screen.findByRole("heading", {
      name: "Welches Land hat diese Flagge?",
    }),
  ).toBeInTheDocument();
  const start = api.calls.find((c) => c.route === "POST /api/runs");
  expect(start?.body).toEqual({ name: "Kim", fromShare: true });
});
