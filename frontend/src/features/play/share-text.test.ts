import { expect, it } from "vitest";
import { buildShareData, buildShareText } from "@/features/play/share-text";

it("dares with name, score and share link", () => {
  const shareId = "00000000-0000-4000-8000-0000000000aa";

  expect(buildShareText("de", { name: "Nico", score: 27, shareId })).toEqual({
    message: "Nico schafft 27 in Folge bei What The Flag. Und du?",
    url: `${window.location.origin}/s/${shareId}`,
  });
});

const text =
  "Nico schafft 27 in Folge bei What The Flag. Und du?\nhttps://what-the-flag.de/s/x";
const file = new File(["png"], "what-the-flag-27.png", { type: "image/png" });

it.each([
  { row: "image and canShare true", file, canShare: true, files: [file] },
  { row: "image and canShare false", file, canShare: false, files: undefined },
  { row: "no image", file: null, canShare: true, files: undefined },
])("share data: $row", ({ file, canShare, files }) => {
  const data = buildShareData(
    text,
    file,
    (probe) => canShare && probe.text === text && probe.files?.[0] === file,
  );

  expect(data).toEqual(files ? { files, text } : { text });
});
