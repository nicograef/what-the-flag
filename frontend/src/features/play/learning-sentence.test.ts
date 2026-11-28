import { expect, it } from "vitest";
import type { Item, RunResultData } from "@/features/play/api";
import { learningSentence } from "@/features/play/learning-sentence";

type Fact = NonNullable<RunResultData["fact"]>;

function text(de: string): Item {
  return { kind: "text", text: { de, en: de } };
}

function label(de: string): { de: string; en: string } {
  return { de, en: de };
}

const poland: Fact = {
  name: label("Polen"),
  flag: "0000000007",
  capital: label("Warschau"),
  region: label("Europa"),
  languages: [label("Polnisch")],
  currencies: [label("Złoty")],
  callingCode: "+48",
  neighbours: [label("Deutschland")],
  chosenCountry: label("Ungarn"),
};

it("uses the pick sentence when one country holds the pick", () => {
  const missed = {
    position: 4,
    type: "name_currency" as const,
    prompt: text("Polen"),
    options: [text("Złoty"), text("Forint"), text("Krone"), text("Lew")] as [
      Item,
      Item,
      Item,
      Item,
    ],
    correctOption: 0,
    chosenOption: 1,
  };

  expect(learningSentence("de", missed, poland, "wrong")).toBe(
    "Ungarn – Währung: Forint.",
  );
  expect(
    learningSentence("de", missed, { ...poland, chosenCountry: null }, "wrong"),
  ).toBe("Polen – Währung: Złoty.");
});

it("prefixes the timeout to the target sentence", () => {
  const missed = {
    position: 2,
    type: "capital_name" as const,
    prompt: text("Tokio"),
    options: [text("China"), text("Japan"), text("Korea"), text("Vietnam")] as [
      Item,
      Item,
      Item,
      Item,
    ],
    correctOption: 1,
    chosenOption: null,
  };
  const japan: Fact = {
    ...poland,
    name: label("Japan"),
    chosenCountry: null,
  };

  expect(learningSentence("de", missed, japan, "timeout")).toBe(
    "Zeit abgelaufen. Japan – Hauptstadt: Tokio.",
  );
});

it("names the calling code and, after a NOT miss, the border the pick holds", () => {
  const options = [
    text("Österreich"),
    text("Ukraine"),
    text("Polen"),
    text("Frankreich"),
  ] as [Item, Item, Item, Item];
  const germany: Fact = {
    ...poland,
    name: label("Deutschland"),
    callingCode: "+49",
    neighbours: [label("Polen"), label("Österreich")],
    chosenCountry: label("Österreich"),
  };
  const missed = {
    position: 30,
    type: "name_not_neighbour" as const,
    prompt: text("Deutschland"),
    options,
    correctOption: 1,
    chosenOption: 0,
  };

  expect(learningSentence("de", missed, germany, "wrong")).toBe(
    "Österreich – grenzt an: Deutschland.",
  );
  expect(learningSentence("de", missed, germany, "timeout")).toBe(
    "Zeit abgelaufen. Deutschland – grenzt an: Österreich und Polen.",
  );
  expect(
    learningSentence(
      "de",
      { ...missed, type: "calling_code_name", prompt: text("+49") },
      germany,
      "timeout",
    ),
  ).toBe("Zeit abgelaufen. Deutschland – Landesvorwahl: +49.");
});

it("leaves a flag pick to the flag captions", () => {
  const flag = (flagKey: string): Item => ({ kind: "flag", flagKey });
  const missed = {
    position: 6,
    type: "capital_flag" as const,
    prompt: text("Warschau"),
    options: [flag("a"), flag("b"), flag("c"), flag("d")] as [
      Item,
      Item,
      Item,
      Item,
    ],
    correctOption: 0,
    chosenOption: 1,
  };

  expect(learningSentence("de", missed, poland, "wrong")).toBeNull();
});
