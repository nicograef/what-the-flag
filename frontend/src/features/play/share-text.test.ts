import { expect, it } from "vitest";
import { buildShareData } from "@/features/play/share-text";

const text =
  "Nico schafft 27 in Folge bei What The Flag. Und du?\nhttps://what-the-flag.de/s/x";
const image = new File(["png"], "what-the-flag-27.png", { type: "image/png" });

function sharesImage(data: ShareData): boolean {
  return data.text === text && data.files?.[0] === image;
}

it.each([
  {
    row: "image and canShare true",
    file: image,
    canShare: sharesImage,
    expected: { files: [image], text },
  },
  {
    row: "image and canShare false",
    file: image,
    canShare: (): boolean => false,
    expected: { text },
  },
  { row: "no image", file: null, canShare: sharesImage, expected: { text } },
])("share data: $row", ({ file, canShare, expected }) => {
  expect(buildShareData(text, file, canShare)).toEqual(expected);
});
