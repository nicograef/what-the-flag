import { screen, within } from "@testing-library/react";
import { expect, it } from "vitest";
import { unknownPlayer } from "@/features/play/fake-run";
import { FakeApi } from "@/test/fake-api";
import { renderRoute } from "@/test/render";

it("credits: the page lists the six data sources", async () => {
  renderRoute("/credits", {
    api: new FakeApi().respond("GET /api/me", unknownPlayer),
  });

  expect(
    screen.getByRole("heading", { level: 1, name: "Daten & Lizenzen" }),
  ).toBeInTheDocument();
  const sources = within(
    screen.getByRole("region", { name: "Quellen" }),
  ).getAllByRole("listitem");
  expect(sources.map((li) => li.textContent)).toEqual([
    "mledoze/countriesLänderdatenODbL 1.0",
    "WikidataHauptstädte und GeografieCC0 1.0",
    "Unicode CLDRNamen von Ländern und SprachenUnicode 3.0",
    "WikipediaFaktenCC BY-SA 4.0",
    "WiktionaryWörterCC BY-SA 4.0",
    "flag-iconsFlaggenMIT",
  ]);
  expect(
    sources.map((li) => within(li).getByRole("link").getAttribute("href")),
  ).toEqual([
    "https://github.com/mledoze/countries",
    "https://www.wikidata.org",
    "https://github.com/unicode-org/cldr-json",
    "https://www.wikipedia.org",
    "https://en.wiktionary.org",
    "https://github.com/lipis/flag-icons",
  ]);
  expect(
    screen.getByRole("link", { name: "Alle Angaben im Detail" }),
  ).toHaveAttribute("href", expect.stringMatching(/\/NOTICE$/));
});
