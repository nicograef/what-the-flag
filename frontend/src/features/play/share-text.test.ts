import { expect, it } from "vitest";
import { buildShareText } from "@/features/play/share-text";

it("dares with name, score and share link", () => {
  const shareId = "00000000-0000-4000-8000-0000000000aa";

  expect(buildShareText("de", { name: "Nico", score: 27, shareId })).toEqual({
    message: "Nico schafft 27 in Folge bei What The Flag. Und du?",
    url: `${window.location.origin}/s/${shareId}`,
  });
});
