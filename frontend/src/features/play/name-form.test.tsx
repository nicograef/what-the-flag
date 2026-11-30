import { fireEvent, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { FakeApi } from "@/test/fake-api";
import { renderRoute } from "@/test/render";

/** Renders the home page with the last name in the field and the caret after its first letter. */
async function renderField(lastName: string) {
  const api = new FakeApi().respond("GET /api/me", {
    lastName,
    best: null,
    worldRank: null,
    worldBest: null,
  });
  const { user } = renderRoute("/", { api });
  const input = await screen.findByLabelText<HTMLInputElement>("Name");
  await user.click(input);
  input.setSelectionRange(1, 1);
  return { user, input };
}

it.each([
  {
    edit: "a letter typed at the cap",
    act: "keyboard" as const,
    text: "X",
    lastName: "abcdefghijklmnopqrst",
    want: "abcdefghijklmnopqrst",
    caret: 1,
  },
  {
    edit: "a paste one letter below the cap",
    act: "paste" as const,
    text: "Bea",
    lastName: "abcdefghijklmnopqrs",
    want: "aBbcdefghijklmnopqrs",
    caret: 2,
  },
])(
  "name field: $edit mid-field keeps the tail and the caret",
  async ({ act, text, lastName, want, caret }) => {
    const { user, input } = await renderField(lastName);

    await user[act](text);

    expect(input).toHaveValue(want);
    expect(input.selectionStart).toBe(caret);
  },
);

it("name field: a composition runs past the cap until it commits", async () => {
  const { input } = await renderField("abcdefghijklmnopqrs");

  fireEvent.compositionStart(input);
  fireEvent.change(input, { target: { value: "abcdefghijklmnopqrsにほ" } });
  expect(input).toHaveValue("abcdefghijklmnopqrsにほ");
  fireEvent.compositionEnd(input);

  expect(input).toHaveValue("abcdefghijklmnopqrsに");
});
