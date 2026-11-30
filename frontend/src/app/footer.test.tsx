import { screen } from "@testing-library/react";
import { expect, it } from "vitest";
import {
  fakeRun,
  sampleQuestions,
  unknownPlayer,
} from "@/features/play/fake-run";
import { FakeApi } from "@/test/fake-api";
import { renderRoute } from "@/test/render";

it("credits and privacy: the links show on home and the share page only", async () => {
  const api = new FakeApi()
    .respond("GET /api/me", unknownPlayer)
    .respond("GET /api/leaderboard", { top: [] })
    .fail("GET /api/shares/x", 404, "share_not_found");
  const { runId } = fakeRun(api, sampleQuestions);

  for (const path of ["/", "/s/x"]) {
    const { unmount } = renderRoute(path, { api });
    expect(
      screen.getByRole("link", { name: "Daten & Lizenzen" }),
    ).toHaveAttribute("href", "/credits");
    expect(screen.getByRole("link", { name: "Datenschutz" })).toHaveAttribute(
      "href",
      "/privacy",
    );
    unmount();
  }
  for (const path of ["/leaderboard", "/nope", "/credits", "/privacy"]) {
    const { unmount } = renderRoute(path, { api });
    expect(
      screen.queryByRole("link", { name: "Daten & Lizenzen" }),
    ).not.toBeInTheDocument();
    unmount();
  }

  renderRoute(`/play/${runId}`, { api });
  await screen.findByRole("heading", {
    name: "Welches Land hat diese Flagge?",
  });
  expect(
    screen.queryByRole("link", { name: "Daten & Lizenzen" }),
  ).not.toBeInTheDocument();
});
